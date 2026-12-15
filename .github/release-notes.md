PulseHub 集中展示服务器在线状态、CPU、内存、磁盘用量和 24 小时趋势。采集端每 30 秒通过双向 TLS 上报一次，连续 90 秒未收到心跳时，面板将设备标为离线。

| 运行位置 | 下载 | 启动方式 |
| --- | --- | --- |
| Linux 服务端，amd64 或 arm64 | `PulseHub-Hub-Docker.zip` | 解压，修改 `.env` 中的 `HUB_IP` 和 `HUB_ARCH`，执行 `docker compose up -d --build` |
| Windows x64 被监控设备 | `PulseHub-Agent-Windows-x64.zip` | 放入专属配置后双击 `Start-Agent.cmd` |
| Linux x64 被监控设备 | `PulseHub-Agent-Linux-x64.zip` | 放入专属配置后执行 `sh start-agent.sh` |

首次部署请先阅读服务端包中的「先读我.txt」。登录 `https://<内网IP>:18443/`，点击「添加服务器」，为每台设备单独生成 `agent.json`，放到对应客户端启动脚本旁。配置含私钥，请勿公开或在多台设备之间复用。

已有实例升级时请先备份并保留 `.env` 和 `data/`，只替换 `compose.yaml` 和 `image/`，然后重新构建启动。
