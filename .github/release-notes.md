**已有 v1.2.0 实例只需更新 Hub。** Windows 和 Linux 采集端可以继续使用原有程序和配置。

- 手机竖屏下，四项健康统计排成一行，首页能看到更多趋势数据。横屏下可以并排查看趋势和异常。
- 调整登录、搜索和表单的输入字号，减少 iPhone Safari 聚焦时的自动放大。修复详情图表中百分比折行的问题。
- 「综合业务区」缩短 Windows 盘符和用量条的间距，为 Linux 挂载点保留显示空间。

| 使用场景 | 下载文件 |
| --- | --- |
| 完整部署，包含 Hub、两个采集端和离线预览 | `PulseHub-x64.zip` |
| 升级现有 Hub，包内不含 `.env` 和 `data/` | `PulseHub-Hub-Update.zip` |
| 新装 Docker Hub，支持 amd64 和 arm64 | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |

升级前备份并保留原目录的 `.env` 和 `data/`。用更新包覆盖 `compose.yaml` 和 `image/`，在原目录执行 `sudo docker compose up -d --build`，再刷新管理页。
