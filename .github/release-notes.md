**Hub 互联** 支持各个独立 Hub 按设备共享监控数据。Windows、Linux 到所属 Hub，以及 Hub 之间的同步都使用 TLS 1.3 双向认证。项目从此版本起采用 MIT 许可证。

**已有部署请下载 `PulseHub-Hub-Update.zip`**，两端 Hub 都升级即可。客户端无需更改。先备份并保留 `.env` 和 `data/`，用更新包覆盖原目录的 `compose.yaml` 和 `image/`，执行 `sudo docker compose up -d --build`，再按 Ctrl+F5 刷新。

Hub1 只把选中的设备发给 Hub3

1. 两台 Hub 都升级到 v1.2.0 或更高版本。Hub1 能访问 Hub3 的上报端口即可，默认 TCP 19443。管理端口 18443 留在内网。
2. 登录 Hub3，打开「Hub 互联 → 接收设备 → 生成登记文件」。发送方名称填 Hub1，本 Hub 的上报地址填 Hub1 能访问的 Hub3 地址，例如 https://10.0.0.3:19443 。跨网时填写 Hub3 的公网入口，不加路径。
3. 下载 federation.json，通过安全渠道交给 Hub1。文件含专属私钥，只交给一个发送方，不要放进 Git。导入后删除多余副本。
4. 登录 Hub1，打开「Hub 互联 → 发送设备 → 导入登记文件」。接收方名称填 Hub3，导入文件，核对目标，勾选要共享的本地设备，点「开始共享」。Hub1 无需配置「接收设备」。
5. 回到 Hub3 刷新，看到「同步正常」后点「查看设备」。接收的设备标明来源，只读且不能再转发。反向共享时交换双方，另做一次登记。

每个接收方最多 64 台本地真实设备。每 30 秒同步一次，90 秒未同步显示「来源失联」。取消选择后，下次成功同步将清除对端对应设备和历史。接收方可随时撤销授权。

| 运行位置 | 下载 | 启动方式 |
| --- | --- | --- |
| Linux 服务端，amd64 或 arm64 | `PulseHub-Hub-Docker.zip` | 解压，修改 `.env` 中的 `HUB_IP` 和 `HUB_ARCH`，执行 `docker compose up -d --build` |
| Windows x64 被监控设备 | `PulseHub-Agent-Windows-x64.zip` | 放入专属配置后双击 `Start-Agent.cmd` |
| Linux x64 被监控设备 | `PulseHub-Agent-Linux-x64.zip` | 放入专属配置后执行 `sh start-agent.sh` |

首次部署请先阅读服务端包中的「先读我.txt」。登录 `https://<内网IP>:18443/`，点击「添加服务器」，为每台设备单独生成 `agent.json`，放到对应客户端启动脚本旁。配置含私钥，请勿公开或在多台设备之间复用。
