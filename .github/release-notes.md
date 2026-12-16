把 Windows 包解压到固定目录，例如 `D:\PulseHub`，把本机的 `agent.json` 放到 `agent.exe` 旁边。按需要选择一种运行方式。

- **临时运行**　双击 `Start-Agent.cmd`。窗口中显示上报结果，按 Ctrl+C 停止。
- **安装服务**　右键 `Install-Agent.cmd`，选择「以管理员身份运行」。服务立即启动，开机自动运行，直接使用当前目录的程序和配置。

如果先试用了前台运行，请按 Ctrl+C 停止后再安装服务。修改同目录的 `agent.json` 后，在 `services.msc` 中重启 **PulseHub Agent**。

| 使用场景 | 下载文件 |
| --- | --- |
| 完整部署，包含 Hub、两个采集端和离线预览 | `PulseHub-x64.zip` |
| 升级现有 Hub，包内不含 `.env` 和 `data/` | `PulseHub-Hub-Update.zip` |
| 新装 Docker Hub，支持 amd64 和 arm64 | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |
