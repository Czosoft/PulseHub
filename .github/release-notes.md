Linux x64 采集端支持原位安装。把压缩包解压到固定目录，例如 `/data/PulseHub-Agent`，把本机的 `agent.json` 放在程序旁边，进入该目录后选择一种运行方式。

- **临时运行**　执行 `sh start-agent.sh`，按 Ctrl+C 停止。只测一次可用 `sh start-agent.sh -once`。
- **安装服务**　停止前台程序后执行 `sudo sh install-agent.sh`。服务立即启动并随开机运行。需要 systemd 247 或更高版本，请使用不含空格、服务账户可进入的路径，避开家目录和临时目录。

程序和配置保留在原目录。修改 `agent.json` 后，执行 `sudo systemctl restart pulse-agent`，用 `sudo journalctl -u pulse-agent -n 10` 查看上报结果。

已有服务不会被覆盖。旧版如需改为原位运行，请先保留本机配置，卸载原服务后再安装。现有 Hub 和 Windows 客户端无需为此升级。

| 使用场景 | 下载文件 |
| --- | --- |
| 完整部署，包含 Hub、两个采集端和离线预览 | `PulseHub-x64.zip` |
| 升级现有 Hub，包内不含 `.env` 和 `data/` | `PulseHub-Hub-Update.zip` |
| 新装 Docker Hub，支持 amd64 和 arm64 | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |
