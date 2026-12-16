**Windows 采集端现在直接从你选的目录运行。** 只需要 `agent.exe` 和本机的 `agent.json`。无需另外部署脚本或 NSSM。Hub 和 Linux 采集端可以继续使用原版本。

将 `agent.exe` 放在固定目录，例如 `D:\PulseHub`。以管理员身份在该目录打开 PowerShell。

- **新装**　将 Hub 下载的 `agent.json` 放在 exe 旁边，运行 `.\agent.exe install`。
- **旧版迁移**　从 v1.3.0 服务或旧计划任务迁移时，运行 `.\agent.exe migrate`。它会沿用原设备身份，保留旧目录。请在 Hub 确认心跳后再清理旧私钥副本。
- **改地址**　同一 Hub 更换入口时，编辑同目录的 `agent.json`，再运行 `.\agent.exe restart`。
- **查看和卸载**　`.\agent.exe status` 显示服务状态及实际路径。`.\agent.exe uninstall` 注销服务，保留程序和配置。

| 使用场景 | 下载文件 |
| --- | --- |
| 完整部署，包含 Hub、两个采集端和离线预览 | `PulseHub-x64.zip` |
| 升级现有 Hub，包内不含 `.env` 和 `data/` | `PulseHub-Hub-Update.zip` |
| 新装 Docker Hub，支持 amd64 和 arm64 | `PulseHub-Hub-Docker.zip` |
| Windows x64 采集端 | `PulseHub-Agent-Windows-x64.zip` |
| Linux x64 采集端 | `PulseHub-Agent-Linux-x64.zip` |
