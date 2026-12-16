**从 v1.2.0 或 v1.2.1 升级只需更新 Hub。** 已登记的 Hub 无需重新授权，Windows 和 Linux 采集端可继续使用原有程序、配置和证书。

- 「Hub 互联」按本机视角区分出站和入站。列表用「本机 → Hub3」和「Hub1 → 本机」标明设备状态的同步方向。
- 要把 Hub1 的设备状态共享给 Hub3，先在 Hub3 点「授权入站连接」生成登记文件，再到 Hub1 点「添加出站连接」，导入文件并选择共享设备。
- 接收地址的填写说明补充了域名和 DDNS 示例。部署文档和界面也说明了取消共享、断开连接和撤销授权对历史数据的影响。

| 使用场景 | 下载文件 |
| --- | --- |
| 完整部署，包含 Hub、两个采集端和离线预览 | `PulseHub-x64.zip` |
| 升级现有 Hub，包内不含 `.env` 和 `data/` | `PulseHub-Hub-Update.zip` |
| 新装 Docker Hub，支持 amd64 和 arm64 | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |

升级前备份并保留原目录的 `.env` 和 `data/`。用更新包覆盖 `compose.yaml` 和 `image/`，在原目录执行 `sudo docker compose up -d --build`，再刷新管理页。
