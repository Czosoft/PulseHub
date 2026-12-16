**Windows 采集端现可作为原生服务运行。** 从 v1.2.2 升级时，只需在 Windows 设备上更新采集端。Hub 和 Linux 采集端可继续使用原版本。

完整解压 Windows 包，在该目录以管理员身份打开 PowerShell。手动启动的前台采集端请先按 Ctrl+C 停止。

- 旧版计划任务或现有服务直接运行 `.\Update-Agent.ps1`。沿用原有的 `agent.json` 和 mTLS 证书，新服务启动后才删除旧任务。
- 新装时将本机的 `agent.json` 放在解压目录，运行 `.\Install-Agent.ps1`。若已手动删除旧任务并保留配置，也可用此命令。
- 运行 `Get-Service PulseHubAgent` 查看服务状态，在 Hub 确认近期心跳。服务开机自启，异常退出后 60 秒重启。连接事件记录在 Windows 应用程序日志中。
- `.\Uninstall-Agent.ps1` 可卸载旧任务或服务，默认保留配置。仅在确定要删除安装目录中的设备私钥时加 `-RemoveConfig`。

| 使用场景 | 下载文件 |
| --- | --- |
| 完整部署，包含 Hub、两个采集端和离线预览 | `PulseHub-x64.zip` |
| 升级现有 Hub，包内不含 `.env` 和 `data/` | `PulseHub-Hub-Update.zip` |
| 新装 Docker Hub，支持 amd64 和 arm64 | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |
