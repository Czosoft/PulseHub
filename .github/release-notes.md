本版新增多盘监控。Windows 自动识别本地固定盘符，Linux 自动识别根目录和 `/data` 等独立挂载点。服务器列表显示最满的盘，点击服务器可查看每个盘的使用率、可用空间与总容量。任一盘使用率达到 90% 即告警。历史趋势保留每次采样时的最高使用率。

**升级请先更新 Hub，再逐台更新采集端。** 新 Hub 兼容旧采集端，旧 Hub 会拒绝新版上报。保留原有 `agent.json`，无需重新添加设备。计划任务和 systemd 的更新步骤见各包内的「先读我.txt」。

| 运行位置 | 下载 | 启动方式 |
| --- | --- | --- |
| Linux 服务端，amd64 或 arm64 | `PulseHub-Hub-Docker.zip` | 解压，修改 `.env` 中的 `HUB_IP` 和 `HUB_ARCH`，执行 `docker compose up -d --build` |
| Windows x64 被监控设备 | `PulseHub-Agent-Windows-x64.zip` | 放入专属配置后双击 `Start-Agent.cmd` |
| Linux x64 被监控设备 | `PulseHub-Agent-Linux-x64.zip` | 放入专属配置后执行 `sh start-agent.sh` |

首次部署请先阅读服务端包中的「先读我.txt」。登录 `https://<内网IP>:18443/`，点击「添加服务器」，为每台设备单独生成 `agent.json`，放到对应客户端启动脚本旁。配置含私钥，请勿公开或在多台设备之间复用。

已有实例升级时请先备份并保留 `.env` 和 `data/`，只替换 `compose.yaml` 和 `image/`，然后重新构建启动。
