服务器列表新增「综合业务区」。系统盘单独显示，其他盘符和挂载点在同一列紧凑排列，每个盘都有独立的用量条和百分比。达到 90% 的盘会高亮。点击服务器可查看容量明细。

**从 v1.1.0 升级时，Linux 和系统装在 C 盘的 Windows 设备只需更新 Hub。** 若 Windows 装在其他盘，请在升级 Hub 后替换 Windows 采集端，以便正确识别系统盘。仍在使用 v1.0.0 采集端的设备需升级采集端才有多盘数据。保留原有 `agent.json`。

| 运行位置 | 下载 | 启动方式 |
| --- | --- | --- |
| Linux 服务端，amd64 或 arm64 | `PulseHub-Hub-Docker.zip` | 解压，修改 `.env` 中的 `HUB_IP` 和 `HUB_ARCH`，执行 `docker compose up -d --build` |
| Windows x64 被监控设备 | `PulseHub-Agent-Windows-x64.zip` | 放入专属配置后双击 `Start-Agent.cmd` |
| Linux x64 被监控设备 | `PulseHub-Agent-Linux-x64.zip` | 放入专属配置后执行 `sh start-agent.sh` |

首次部署请先阅读服务端包中的「先读我.txt」。登录 `https://<内网IP>:18443/`，点击「添加服务器」，为每台设备单独生成 `agent.json`，放到对应客户端启动脚本旁。配置含私钥，请勿公开或在多台设备之间复用。

已有实例升级时请先备份并保留 `.env` 和 `data/`，只替换 `compose.yaml` 和 `image/`，然后重新构建启动。
