# PulseHub

可自托管的服务器监控面板。Windows 和 Linux 客户端通过双向 TLS 加密上报，集中查看设备在线状态、资源用量和 24 小时趋势。Hub 支持 Docker Compose 部署，各 Hub 可以独立运行，也可以按设备互相共享状态。

## 选择部署包

从 [GitHub Releases](https://github.com/Czosoft/PulseHub/releases/latest) 下载所需的压缩包，也可以按文末说明从源码构建。每台被监控的机器只需对应系统的客户端和 Hub 签发的专属配置。

| 部署对象 | 压缩包 |
| --- | --- |
| 完整部署包（Docker Hub、Windows 和 Linux x64 采集端、离线预览） | `PulseHub-x64.zip` |
| Linux 上的 Docker 服务端（amd64、arm64） | `PulseHub-Hub-Docker.zip` |
| 已有统一插件入口，仅更新主程序 | `PulseHub-Hub-Only.zip` |
| 需要迁移部署配置的 Docker 服务端升级 | `PulseHub-Hub-Update.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |

完整包解压后，服务端使用 `Hub-Docker/`，被监控设备按系统选择 `Agent-Windows-x64/` 或 `Agent-Linux-x64/`。双击 `preview.html` 可查看示例数据。已有 Hub 请使用专用更新包，保留原有 `.env` 和 `data/`。

## 可选插件

Docker 发行包由 Hub 统一提供管理入口。登录后打开「插件」，可进入已运行的「通知中心」或「授时设备」。两个插件独立安装、升级和保存数据，可以只装其中一个。分别下载[授时设备](https://github.com/Czosoft/PulseHub-Clock/releases/latest)和[通知中心](https://github.com/Czosoft/PulseHub-Notify/releases/latest)，安装步骤见各插件的 README。旧版 Clock 占用管理端口，升级前请先阅读更新包中的「先读我.txt」。

Hub 在刷新时读取 `plugins/<id>/plugin.json`。容器接入 Hub 默认网络，无需发布管理端口。以下清单将通知中心挂到 `/plugins/notify/`。

~~~json
{"id":"notify","name":"通知中心","version":"0.6.2","service":"notify","port":8443,"enabled":true}
~~~

插件使用 Hub 管理证书提供 HTTPS 服务。`GET /healthz` 返回 204 并带有 `X-Pulse-Plugin: notify` 时显示快捷入口。页面从相对路径加载资源和 `api/` 接口。插件 API 需要现有 Hub 管理密钥。声明 `"overview":true` 的插件还需提供 `widget.js`、`widget.css`，并在收到 `pulse-unmount-<id>` 事件时清理面板及定时器。插件脚本与 Hub 同源，可读取当前标签页的管理凭据，只安装可信插件。

「插件管理」可查看版本和连接状态。关闭入口后 Hub 阻止访问并隐藏概览组件，设置保存在 `data/disabled-plugins.json`。后台采集和推送仍继续。暂停推送请在通知中心关闭「启用推送」，停用整个插件请停止对应容器。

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

已有插件入口时，按下方「更新已有 Docker Hub」仅更新主程序。仅修改端口时执行 `docker compose up -d`。旧版 Docker 命名卷不会自动导入，空 data/ 将生成新密钥和证书。备份前用 `docker compose stop` 停止写入，备份 .env 和 data/ 并保留属主权限，备份后执行 `docker compose start`。

界面默认跟随手机或电脑的系统主题。点击右上角的半黑半白圆形按钮，选择「跟随系统」「浅色」或「深色」。当前浏览器会记住选择，手机和电脑可分别设置。

登录默认显示真实设备和 12 台带标记的示例设备。真实设备在前。混合模式的统计、图表、异常和矩阵均包含示例。将鼠标悬停在右上角细条并选择「只看真实设备」可过滤示例。手机直接点细条。浏览器会记住选择。示例只存在于页面，服务器数据库和接口只包含真实设备。

Hub 运行在 Docker 里。每台 Windows 或 Linux 主机主动向 Hub 发起 TLS 1.3 双向认证连接。节点不需要开放入站端口。浏览器端 15 秒刷新一次。首页优先展示离线和告警，状态矩阵按服务和区域分别汇总，可以点击定位主机。

## 上报链路与身份认证

从 v1.2.0 起，Hub 之间可以按方向登记。每个 Hub 都能发送和接收，没有固定主从角色。箭头指向接收数据的一方。每条连接都要求双方验证证书。

```mermaid
flowchart BT
    W1["Windows A"] -->|mTLS · TLS 1.3| H1["Hub 1 · 上海"]
    L1["Linux A"] -->|mTLS · TLS 1.3| H1
    L2["Linux B"] -->|mTLS · TLS 1.3| H1
    W2["Windows B"] -->|mTLS · TLS 1.3| H2["Hub 2 · 北京"]
    L3["Linux C"] -->|mTLS · TLS 1.3| H2
    W3["Windows C"] -->|mTLS · TLS 1.3| H3["Hub 3 · 总部"]
    H1 -->|mTLS · TLS 1.3| H3
    H2 -->|mTLS · TLS 1.3| H3
```

设备通过 TLS 1.3 双向认证（mTLS）向所属 Hub 上报。每台设备使用独立证书，验证 Hub 的 CA 和服务身份。Hub 验证设备证书，并按证书中的节点 ID 检查设备是否仍在本域登记。内外网使用相同的认证规则。

联邦方案采用逐跳认证。来源 Hub 验证本域设备，再用独立的联邦证书连接目标 Hub。目标 Hub 根据已验证的联邦证书确认来源域，按来源域和节点 ID 区分设备。目标 Hub 直接验证的是来源 Hub，设备身份由来源 Hub 担保。设备私钥和本域 CA 私钥留在原处。

## Hub1 只把选中的设备发给 Hub3

1. 两台 Hub 都升级到 v1.2.0 或更高版本。Hub1 能访问 Hub3 的上报端口即可，默认 TCP 19443。管理端口 18443 留在内网。
2. 登录 Hub3，打开「Hub 互联 → 入站连接 → 授权入站连接」。「来源 Hub 名称」填 Hub1，「本机的接收地址」填 Hub1 能访问的 Hub3 地址，例如 https://10.0.0.3:19443 。跨网时填写 Hub3 的公网入口，也可使用域名或 DDNS，例如 https://hub3.example.com:19443 ，不加路径。
3. 点「生成登记文件」，下载 federation.json，通过安全渠道交给 Hub1。文件含专属私钥，只交给一个来源 Hub，不要放进 Git。导入后删除多余副本。
4. 登录 Hub1，打开「Hub 互联 → 出站连接 → 添加出站连接」。「目标 Hub 名称」填 Hub3，导入文件，核对目标，勾选要共享的本地设备，点「开始共享」。单向共享时，Hub1 无需配置「入站连接」。
5. 回到 Hub3 刷新，看到「同步正常」后点「查看来源设备」。接收的设备标明来源，只读且不能再转发。反向共享时交换双方，另做一次登记。

每条登记只授权一个方向。要让 Hub2 也发给 Hub3，请在 Hub3 为 Hub2 单独生成一份文件。无需在 `.env` 设置角色或全局接收开关。控制台将登记和选择保存在各自的 `data/federation.json`，接收快照在 `data/peer-*.json`。下载的登记文件是导入凭据，不要用它覆盖服务器的数据文件。

- 本机可为每个目标 Hub 最多选择 64 台本域真实设备。示例和其他 Hub 发来的设备不能勾选。新增设备默认不共享。
- 建立连接后立即尝试发送最新快照，随后每 30 秒同步名称、服务、区域、采样时间、资源指标和最新磁盘明细。按原采样时间补发共享期间最近 24 小时的趋势。请保持两端系统时间同步。
- 90 秒没有收到来源 Hub 的同步时，目标 Hub 显示「来源失联」，避免把整批设备误判为离线。来源恢复后自动刷新。
- Hub1 在「选择共享设备」中取消勾选并保存，下次成功同步时 Hub3 会删除对应设备和历史。直接「断开」仅停止发送，Hub3 可能保留最后一份快照。Hub3 点「撤销」立即使该登记失效，并移除本机保存的该来源数据。凭据泄露或到期时请撤销旧登记，在两端重新登记。

## 接入一台服务器

已接入的设备可在「服务器」中点击设备名称，选择「编辑信息」，修改服务器名称、所属服务或区域并保存。列表和状态矩阵会同步更新，客户端证书和历史记录仍对应原设备。

1. 登录后点「添加服务器」。填写唯一名称、所属服务、区域。上报地址填采集端可访问的地址，例如 https://10.0.0.5:19443 ，不要添加路径。远程主机不能填写 127.0.0.1。
2. 生成并下载 agent.json。配置内含该节点的证书、私钥和 Hub CA。通过安全渠道传到目标主机，只允许管理员和采集账户读取。每台机器单独生成，勿复用。下载完成后删除多余副本。
3. 选择对应系统的压缩包，解压后将 agent.json 放在启动脚本旁边。先以 -once 验证一次。看到 Hub accepted report 后在面板确认数据。去掉 -once 即可常驻。相邻上报至少间隔 20 秒，测试后立即启动可能先遇到一次 429。

把 Windows 包解压到固定目录，例如 `D:\PulseHub`，把本机的 `agent.json` 放到 `agent.exe` 旁边。按需要选择一种运行方式。

- **临时运行**　双击 `Start-Agent.cmd`。窗口中显示上报结果，按 Ctrl+C 停止。
- **安装服务**　右键 `Install-Agent.cmd`，选择「以管理员身份运行」。服务立即启动，开机自动运行，直接使用当前目录的程序和配置。

如果先试用了前台运行，请按 Ctrl+C 停止后再安装服务。修改同目录的 `agent.json` 后，在 `services.msc` 中重启 **PulseHub Agent**。

也可以在程序目录执行 `.\agent.exe start` 或用管理员权限执行 `.\agent.exe install`。服务名为 `PulseHubAgent`。卸载时以管理员权限执行 `.\agent.exe uninstall`，程序和配置会保留。详见[Windows 说明](deploy/windows.txt)。

把 Linux x64 包解压到固定目录，例如 `/data/PulseHub-Agent`，把本机的 `agent.json` 放在程序旁边。进入该目录，选择一种运行方式。

- **临时运行**　执行 `sh start-agent.sh`。按 Ctrl+C 停止。只测一次可执行 `sh start-agent.sh -once`。
- **安装服务**　使用 systemd 247 或更高版本，先停止前台程序，执行 `sudo sh install-agent.sh`。服务立即启动并随开机运行。用 `sudo journalctl -u pulse-agent -n 10` 查看上报结果。

服务直接运行原目录的程序。systemd 每次启动从同目录的 `agent.json` 读取凭据，采集进程以低权限运行。请使用不带空格的固定路径，避开家目录和临时目录。服务账户需要能进入该目录，仅受信任的管理员可写。修改配置后执行 `sudo systemctl restart pulse-agent`。升级、卸载或移动目录见 [Linux 说明](deploy/linux.txt)。

## 指标与限制

- 点击服务器名称后，在「资源趋势」右侧切换近 1、6 或 24 小时。打开详情时沿用概览的时间范围，单独切换不会改变概览。下方状态条始终显示近 24 小时。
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

## 更新已有 Docker Hub

已有插件入口时，将 `PulseHub-Hub-Only.zip` 放到原 Hub-Docker 目录，无需解压。运行以下命令。第一条只读检查，第二条只构建和重建 `hub`。

~~~sh
sudo python3 PulseHub-Hub-Only.zip check
sudo python3 PulseHub-Hub-Only.zip update
~~~

原 Compose 配置、`.env`、`data/` 和 `plugins/` 保留。重建期间管理入口和上报短暂中断。刷新管理页并核对插件状态。保留当前目录的 `hub-backup-*` 和本地备份镜像，可用 `sudo python3 PulseHub-Hub-Only.zip rollback` 回退最近一次更新。详细说明见[主程序专用更新](deploy/hub-only.txt)。

**需要迁移部署配置时**，先备份原目录的 `.env` 和 `data/`。将 `PulseHub-Hub-Update.zip` 中的 `compose.yaml` 和 `image/` 覆盖到原目录，进入该目录执行

~~~sh
sudo docker compose config --quiet
sudo docker compose up -d --build
sudo docker compose ps
~~~

在浏览器按 Ctrl+F5。启用互联只需要更新参与的 Hub，Windows 和 Linux 采集端继续使用原来的 `agent.json`。

## 从 v1.0.0 升级

先更新 Hub，保留原来的 `.env` 和 `data/`。更新后再按系统替换客户端程序，保留每台机器原有的 `agent.json`。旧 Hub 会拒绝包含多盘明细的新上报。前台运行的客户端先按 Ctrl+C 停止，替换程序后重新启动。已安装为服务的客户端先停止服务，再替换程序并重新启动。

## 从源代码构建

需要 Go 1.23 或更高版本和 Python 3。下列命令在项目根目录执行。打包后，`dist/` 中有三个部署包，`build/` 中包含服务端更新包、预览和构建产物。离线预览直接打开 `build/preview.html`。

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

## 许可证

从 v1.2.0 起采用 [MIT 许可证](LICENSE)。历史版本以对应标签内的许可证为准。
