修复深色模式下点按或悬停后局部背景变白的问题。手机和桌面共用的深色样式现可在不支持 CSS 嵌套的浏览器中生效。

- 主面板的时间范围、表格行、菜单及按钮使用与深色主题一致的交互反馈。
- 同步调整授时设备、主机 PTP、OFM 和 ONT 面板的深色样式。此包只更新 Hub，插件仍各自独立发布。
- 现有部署建议使用 `PulseHub-Hub-Only.zip`。更新后刷新页面，采集端无需更换。

### 已有统一插件入口的 Docker 部署

下载 `PulseHub-Hub-Only.zip`，放到原 `Hub-Docker` 目录，无需解压。在该目录运行以下命令。

```sh
sudo python3 PulseHub-Hub-Only.zip check
sudo python3 PulseHub-Hub-Only.zip update
```

预检通过后，更新器只构建和重建 `hub`，保留 Compose 配置、`.env`、`data/` 和 `plugins/`。管理入口和上报会短暂中断。更新后刷新页面，在「插件管理」核对连接状态。保留当前目录的 `hub-backup-*` 和本地备份镜像，可执行 `sudo python3 PulseHub-Hub-Only.zip rollback` 回退最近一次更新。

### 其他安装方式

**迁移已有部署配置** 请下载 `PulseHub-Hub-Update.zip`，先备份原部署目录，再按包内「先读我.txt」操作。保留 `.env` 和 `data/`，无需更换采集端。

**已安装旧版 Clock 且由它占用管理端口** 时，请同时下载 Clock v0.3.0，按更新包中的「旧版 Clock 联合升级」操作，避免管理端口冲突。

| 使用场景 | 下载文件 |
| --- | --- |
| 完整部署，包含 Hub、两个采集端和离线预览 | `PulseHub-x64.zip` |
| 多插件部署，仅更新主程序 | `PulseHub-Hub-Only.zip` |
| 迁移现有 Hub 配置，包内不含 `.env` 和 `data/` | `PulseHub-Hub-Update.zip` |
| 新装 Docker Hub，支持 amd64 和 arm64 | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |
