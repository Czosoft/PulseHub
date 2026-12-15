# PulseHub

可自托管的服务器监控面板。Windows 和 Linux 客户端通过双向 TLS 加密上报，集中查看设备在线状态、资源用量和 24 小时趋势。Hub 支持 Docker Compose 部署。

## 选择部署包

从 [GitHub Releases](https://github.com/Czosoft/PulseHub/releases/latest) 下载所需的压缩包，也可以按文末说明从源码构建。每台被监控的机器只需对应系统的客户端和 Hub 签发的专属配置。

| 部署对象 | 压缩包 |
| --- | --- |
| Linux 上的 Docker 服务端（amd64、arm64） | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |

## 用配置文件部署服务端

在安装了 Docker 和 Compose v2 的 Linux 主机上将服务端包解压到空目录。编辑包内的 `.env`，将 `HUB_IP` 从本机回环地址改为服务器的内网 IPv4。ARM64 主机将 `HUB_ARCH` 改为 `arm64`。公网接入可选，默认关闭。可参考[发行包配置模板](deploy/hub/.env.example)。

在 compose.yaml 所在目录执行以下命令，核对浏览器证书的 SHA-256 指纹后用管理密钥登录。

~~~sh
docker compose config
docker compose up -d --build
docker compose exec hub /hub fingerprint
docker compose exec hub /hub token
~~~

管理页为 `https://<内网IP>:18443/` 。登录后点「添加服务器」，按被监控主机所在的网络选择上报地址。Windows 和 Linux 都使用同一套规则。

| 采集端网络 | 上报地址 | 网络配置 |
| --- | --- | --- |
| 内网（默认） | `https://<内网IP>:19443` | 直连 Hub |
| 外网 | `https://<公网IP>:19443` | 网关将公网 TCP 19443 直通转发到 `<内网IP>:19443`，保留双向 TLS |

HUB_IP 是 Docker 宿主机的内网地址。HUB_ADMIN_PORT 和 HUB_REPORT_PORT 分别是管理和上报端口。公网入口由 HUB_PUBLIC_IP 和 HUB_PUBLIC_PORT 控制，网关单独配置 TCP 转发。仅内网部署将 HUB_PUBLIC_IP 留空。不同 Hub 共用同一公网 IP 时，各用不同的外部端口。只需转发上报端口。管理端口留在内网。

每台独立 Hub 复制一份干净的发行包，单独编辑 .env。同一 Docker 主机上要使用不同目录、不同的 COMPOSE_PROJECT_NAME 和不冲突的地址或端口。每个实例在当前目录的 data/ 里保存凭据和历史。首次启动时 Compose 自动创建目录，init-data 为新目录设置 0700 权限和 UID/GID 10001 后退出。Hub 以普通用户运行。Docker 镜像、网络和容器日志由 Docker 自己管理。

升级时保留 .env 和 data/，替换 compose.yaml 和 image 后执行 `docker compose up -d --build`。仅修改端口时执行 `docker compose up -d`。旧版 Docker 命名卷不会自动导入，空 data/ 将生成新密钥和证书。备份前用 `docker compose stop` 停止写入，备份 .env 和 data/ 并保留属主权限，备份后执行 `docker compose start`。

登录默认显示真实设备和 12 台带标记的示例设备。真实设备在前。混合模式的统计、图表、异常和矩阵均包含示例。将鼠标悬停在右上角细条并选择「只看真实设备」可过滤示例。手机直接点细条。浏览器会记住选择。示例只存在于页面，服务器数据库和接口只包含真实设备。

Hub 运行在 Docker 里。每台 Windows 或 Linux 主机主动向 Hub 发起 TLS 1.3 双向认证连接。节点不需要开放入站端口。浏览器端 15 秒刷新一次。首页优先展示离线和告警，状态矩阵按服务和区域分别汇总，可以点击定位主机。

## 接入一台服务器

已接入的设备可在「服务器」中点击设备名称，选择「编辑信息」，修改服务器名称、所属服务或区域并保存。列表和状态矩阵会同步更新，客户端证书和历史记录仍对应原设备。

1. 登录后点「添加服务器」。填写唯一名称、所属服务、区域。上报地址填采集端可访问的地址，例如 https://10.0.0.5:19443 ，不要添加路径。远程主机不能填写 127.0.0.1。
2. 生成并下载 agent.json。配置内含该节点的证书、私钥和 Hub CA。通过安全渠道传到目标主机，只允许管理员和采集账户读取。每台机器单独生成，勿复用。下载完成后删除多余副本。
3. 选择对应系统的压缩包，解压后将 agent.json 放在启动脚本旁边。先以 -once 验证一次。看到 Hub accepted report 后在面板确认数据。去掉 -once 即可常驻。相邻上报至少间隔 20 秒，测试后立即启动可能先遇到一次 429。

Windows x64，在 PowerShell 执行

~~~powershell
.\pulse-agent-windows-amd64.exe -config .\agent.json -once
.\pulse-agent-windows-amd64.exe -config .\agent.json
~~~

如需开机运行，停止前台程序。把 Install-Agent.ps1 与 exe、agent.json 放到同一目录，在管理员 PowerShell 中执行 .\Install-Agent.ps1。脚本将文件复制到受限的 ProgramData\PulseHub 目录，并注册名为 PulseHub Agent 的启动任务。

Linux x64，执行

~~~sh
chmod 600 agent.json
chmod +x pulse-agent-linux-amd64
./pulse-agent-linux-amd64 -config agent.json -once
./pulse-agent-linux-amd64 -config agent.json
~~~

如需开机运行，停止前台程序。在支持 LoadCredential 的 systemd 主机上，在包含 agent.json 的客户端解压目录执行

~~~sh
sudo sh install-agent.sh
sudo journalctl -u pulse-agent -n 10
~~~

## 指标与限制

- 每 30 秒采集一次，CPU 为约 1 秒采样，内存按系统可用量计算。开机时长取自最后一次采样。没有采集进程、文件或账户列表。
- Windows 自动采集带盘符的本地固定卷，如 C:、D:、E:。Linux 采集根目录及可访问的本地独立挂载点，如 `/data`、`/backup`，按设备号去重。普通目录、网络共享、临时文件系统和 Docker 的 overlay 挂载不会单独列出。采集的是文件系统容量，不包含硬盘健康诊断。每次采集重新发现，仅上报可读取且容量有效的卷，最多保留使用率最高的 64 个。未挂载或无权访问的卷可能不显示，缺盘本身不会触发容量告警。
- 服务器列表将「系统盘」和「综合业务区」分列。Linux 的根目录和 Windows 的系统盘单独显示，其他盘符或挂载点各占一行，按名称排列。点击服务器可查看每个盘最近上报的总容量与可用空间。没有业务盘数据时显示「—」。
- 使用率按 1 减去采集账户可用量与总量之比计算，Linux 保留空间会计入已占用。告警和单机趋势使用每次采样中最高的磁盘使用率，总览按主机平均。
- 从 v1.1.0 升级通常只需更新 Hub。v1.1.0 Windows 采集端没有标记系统盘，Hub 默认按 C 盘显示。若系统装在其他盘，请在升级 Hub 后更新 Windows 采集端，保留原有 `agent.json`。v1.0.0 采集端只有系统盘读数。
- 任一使用率达到 90% 即告警。首次上报前为待接入，距上次接收达到 90 秒即离线。离线可能由网络或采集程序导致。这里的健康度来自主机心跳和资源，未做 HTTP、端口或业务事务探测。
- 趋势每个区间先按主机求平均，再对有数据的主机等权平均。图例展示当前在线主机均值。每格历史代表一小时，告警优先。绿色表示有正常采样且未发生采样告警，短时断报可能不会变色。首次观测前为灰色。按小时色块不能直接计算 SLA。
- 单实例、小规模部署。最近 24 小时趋势与最新状态由发行包的 ./data 目录持久化。每次写入会替换该节点的历史快照，断报时保留最后一份快照，历史窗口只显示最近 24 小时。暂未实现多人分权、推送通知和长期报表。
- data/ 包含 CA 私钥、管理密钥、节点注册信息和历史。请加密备份，升级时保留 data/。上报链路加密，数据文件未做应用层加密。重启可用 docker compose restart hub。
- 每个 Hub 独立 CA，采集端只信任配置中的 CA 及固定 TLS 身份 pulsehub.internal，无需外部 DNS 证书。Hub 服务证书在启动时签发。节点证书和服务证书有效期两年，CA 十年。到期前重启 Hub 更新服务证书，并通过新节点配置轮换采集凭据。节点丢失或泄露时点详情「撤销凭据并移除」，该操作同时移除历史。没有自动续签。
- 管理密钥泄露时停止 Hub，在受控环境中将 data/hub.json 的 Token 换成新的 32 字节随机数的小写十六进制表示，保留文件属主和权限，重新启动并检查已有注册。

## 从 v1.0.0 升级

先更新 Hub，保留原来的 `.env` 和 `data/`。更新后再按系统替换客户端程序，保留每台机器原有的 `agent.json`。旧 Hub 会拒绝包含多盘明细的新上报。前台运行的客户端先按 Ctrl+C 停止，替换程序后重新启动。已安装为系统服务或计划任务的客户端请按新版包内「先读我.txt」的升级步骤操作。

## 从源代码构建

需要 Go 1.23 或更高版本和 Python 3。下列命令在项目根目录执行。打包后，`dist/` 中有三个部署包，`build/` 中包含本地预览和构建产物。离线预览直接打开 `build/preview.html`。

源码根目录的 `compose.yaml` 和 `.env.example` 用于本机开发。发行包从 `deploy/hub/.env.example` 创建配置。真实的 `.env`、`agent.json` 和 `data/` 只保存在各自部署的机器上。

~~~sh
go test ./...
mkdir -p build
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/pulse-hub-linux-amd64 ./cmd/hub
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o build/pulse-hub-linux-arm64 ./cmd/hub
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/pulse-agent-linux-amd64 ./cmd/agent
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o build/pulse-agent-windows-amd64.exe ./cmd/agent
python3 deploy/package.py
~~~
