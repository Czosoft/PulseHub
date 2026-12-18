登录 Hub 后打开「插件」，即可进入已安装的[授时设备](https://github.com/Czosoft/PulseHub-Clock/releases/tag/v0.3.0)和[通知中心](https://github.com/Czosoft/PulseHub-Notify/releases/tag/v0.6.2)。两个插件单独下载安装，沿用 Hub 的登录和管理端口。

「插件管理」显示插件版本和连接状态。关闭入口会隐藏页面和概览组件，后台采集和推送仍会继续。

**升级已有 Hub** 请下载 `PulseHub-Hub-Update.zip`，先备份原部署目录，再按包内「先读我.txt」操作。保留 `.env` 和 `data/`，无需更换采集端。

**已安装旧版 Clock 且由它占用管理端口** 时，请同时下载 Clock v0.3.0，按更新包中的「旧版 Clock 联合升级」操作，避免管理端口冲突。

| 使用场景 | 下载文件 |
| --- | --- |
| 完整部署，包含 Hub、两个采集端和离线预览 | `PulseHub-x64.zip` |
| 升级现有 Hub，包内不含 `.env` 和 `data/` | `PulseHub-Hub-Update.zip` |
| 新装 Docker Hub，支持 amd64 和 arm64 | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |
