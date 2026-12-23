"""Update just the running Hub of a plugin-enabled Compose installation."""
import argparse
import fcntl
import hashlib
import http.client
import json
import os
from pathlib import Path
import ssl
import subprocess
import sys
import tempfile
import time
from zipfile import BadZipFile, ZipFile

IMAGE = Path("image")


def docker(*args, capture=False):
    result = subprocess.run(["docker", *args], check=True, text=True,
                            env=dict(os.environ, COMPOSE_REMOVE_ORPHANS="false"),
                            stdout=subprocess.PIPE if capture else None)
    return result.stdout.strip() if capture else None


def compose(*args):
    return docker("compose", *args, capture=True)


def check_file(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError(f"请检查部署目录中的 {path}")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def preflight():
    for path in (IMAGE, Path("data"), Path("plugins")):
        if path.is_symlink() or not path.is_dir():
            raise ValueError(f"请在已有插件入口的 Hub-Docker 目录运行，检查 {path}")
    for path in (".env", "compose.yaml", "data/hub.json", "data/dashboard.json", "image/Dockerfile"):
        check_file(Path(path))
    cfg = json.loads(compose("config", "--format", "json"))
    services = cfg["services"]
    hub = services["hub"]
    build = hub["build"]
    name = hub["image"]
    arch = build["args"]["HUB_ARCH"]
    if (arch not in ("amd64", "arm64") or Path(build["context"]).resolve() != IMAGE.resolve()
            or build.get("dockerfile", "Dockerfile") != "Dockerfile"
            or hub["environment"].get("PULSE_PLUGIN_DIR") != "/plugins"
            or any(s.get("image") == name for k, s in services.items() if k not in ("hub", "init-data"))):
        raise ValueError("当前部署不是独立构建镜像的插件版 Hub，已停止")
    layer = IMAGE / f"hub-{arch}.tar.gz"
    check_file(layer)
    ids = compose("ps", "-q", "hub").split()
    if len(ids) != 1:
        raise ValueError("需要一台正在运行的 Hub")
    old = json.loads(docker("inspect", ids[0], capture=True))[0]
    labels = old["Config"]["Labels"]
    if (not old["State"]["Running"] or labels["com.docker.compose.project"] != cfg["name"]
            or labels["com.docker.compose.service"] != "hub"
            or labels["com.docker.compose.config-hash"] != compose("config", "--hash", "hub").split()[-1]):
        raise ValueError("运行中的 Hub 与现有 Compose 配置不一致，请先核对项目、配置和 Compose 版本")
    for folder in ("data", "plugins"):
        if not any(m["Type"] == "bind" and m["Destination"] == "/" + folder
                   and Path(m["Source"]).resolve() == Path(folder).resolve() for m in old["Mounts"]):
            raise ValueError(f"Hub 当前挂载的 {folder} 与本目录不一致")
    host = hub["environment"]["PULSE_ADMIN_IP"]
    ports = old["NetworkSettings"]["Ports"]["8080/tcp"]
    port = next((int(p["HostPort"]) for p in ports if p["HostIp"] in (host, "0.0.0.0")), None)
    if not port:
        raise ValueError("当前管理端口未直接映射到 Hub，请核对部署")
    print("项目", cfg["name"], "仅更新 hub，架构", arch, "程序文件", layer)
    print("保留插件目录", ", ".join(sorted(p.parent.name for p in Path("plugins").glob("*/plugin.json"))) or "暂无插件")
    return layer, name, old["Image"], (host, port)


def probe(address):
    cert = json.loads(Path("data/dashboard.json").read_bytes())["Cert"]
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    ctx.load_verify_locations(cadata=cert)
    conn = http.client.HTTPSConnection(*address, context=ctx, timeout=3)
    try:
        conn.connect()
        expires = ssl.cert_time_to_seconds(conn.sock.getpeercert()["notAfter"])
        if expires - time.time() < 25 * 3600:
            raise ValueError("管理证书即将到期，需先处理插件证书同步")
        conn.request("GET", "/style.css")
        response = conn.getresponse()
        if response.status != 200 or b"#plugins" not in response.read():
            raise OSError("未收到 Hub 管理页面样式")
    finally:
        conn.close()


def activate(address):
    docker("compose", "up", "-d", "--no-deps", "--no-build", "--pull", "never",
           "--force-recreate", "hub")
    for _ in range(15):
        try:
            probe(address)
            return
        except (OSError, http.client.HTTPException):
            time.sleep(1)
    raise ValueError("Hub 管理页面未就绪")


def replace(layer, data):
    with tempfile.NamedTemporaryFile(dir=IMAGE, delete=False) as f:
        tmp = Path(f.name)
        try:
            f.write(data)
            os.fchmod(f.fileno(), layer.stat().st_mode & 0o777)
            os.fchown(f.fileno(), layer.stat().st_uid, layer.stat().st_gid)
            f.flush()
            os.fsync(f.fileno())
        except BaseException:
            tmp.unlink()
            raise
    try:
        os.replace(tmp, layer)
    finally:
        if tmp.exists():
            tmp.unlink()


def restore(backup, layer, name, address, restart=True):
    state = json.loads((backup / "backup.json").read_bytes())
    saved = (backup / layer.name).read_bytes()
    if (state["name"] != name or digest(saved) != state["sha256"]
            or not state["image"].startswith("sha256:")):
        raise ValueError("备份不匹配")
    docker("image", "tag", state["image"], name)
    replace(layer, saved)
    if restart:
        activate(address)
    print("已恢复更新前的 Hub。")


def main(action):
    layer, name, old_id, address = preflight()
    current = layer.read_bytes()
    if action == "rollback":
        backups = sorted((p for p in Path(".").glob("hub-backup-*")
                          if p.is_dir() and not p.is_symlink() and (p / "backup.json").is_file()),
                         key=lambda p: p.stat().st_mtime_ns)
        if not backups:
            raise ValueError("当前目录没有 Hub 专用更新备份")
        backup = backups[-1]
        if json.loads((backup / "backup.json").read_bytes())["installed"] != digest(current):
            raise ValueError("当前程序与最近一次更新不符，已停止回退")
        print("使用备份", backup)
        restore(backup, layer, name, address)
        return
    with ZipFile(sys.argv[0]) as archive:
        key = "payload/" + layer.name
        data = archive.read(key)
        if digest(data) + "  " + key not in archive.read("SHA256SUMS").decode().splitlines():
            raise ValueError("更新文件校验失败")
    probe(address)
    print("预检通过。保留 Compose 配置、.env、data 和 plugins。")
    if action == "check":
        return
    if current == data:
        print("本地程序文件已相同，跳过更新。")
        return
    backup = Path(tempfile.mkdtemp(prefix="hub-backup-", dir="."))
    (backup / layer.name).write_bytes(current)
    docker("image", "tag", old_id, "pulsehub-rollback:" + backup.name)
    (backup / "backup.json").write_text(json.dumps(dict(
        sha256=digest(current), installed=digest(data), image=old_id, name=name)))
    print("旧版程序备份", backup, flush=True)
    activating = False
    try:
        replace(layer, data)
        docker("compose", "build", "hub")
        activating = True
        activate(address)
    except BaseException:
        print("更新失败，正在恢复原程序和镜像", file=sys.stderr)
        restore(backup, layer, name, address, activating)
        raise
    print("Hub 管理页面已就绪。请刷新并在插件管理中核对连接状态。")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="只更新 Hub，保留现有插件与 Compose 配置")
    parser.add_argument("action", choices=["check", "update", "rollback"])
    args = parser.parse_args()
    try:
        lock = os.open(".", os.O_RDONLY)
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        main(args.action)
    except (OSError, ValueError, KeyError, IndexError, BadZipFile, http.client.HTTPException,
            subprocess.CalledProcessError) as exc:
        sys.exit(f"Hub 操作未完成，{exc}")
