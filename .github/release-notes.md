点击服务器名称，在「资源趋势」右侧选择 **1 小时、6 小时或 24 小时**，即可查看这段时间的 CPU、内存和最高磁盘使用率。

- 打开详情时沿用概览的时间范围。在详情中切换不会改变概览，下方的状态条始终显示近 24 小时。
- 切换失败时保留原来的曲线和时间范围，并显示错误提示。手机和离线预览均可使用时间选择器。

**已有部署只需更新 Hub。** 下载 `PulseHub-Hub-Update.zip`，用包内的 `image/` 和 `compose.yaml` 更新原部署目录，保留 `.env`、`data/` 和已有扩展。执行 `sudo docker compose up -d --build hub` 后刷新浏览器。Windows 和 Linux 采集端无需升级。

| 使用场景 | 下载文件 |
| --- | --- |
| 完整部署，包含 Hub、两个采集端和离线预览 | `PulseHub-x64.zip` |
| 升级现有 Hub，包内不含 `.env` 和 `data/` | `PulseHub-Hub-Update.zip` |
| 新装 Docker Hub，支持 amd64 和 arm64 | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |
