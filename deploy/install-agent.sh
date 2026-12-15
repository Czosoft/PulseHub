#!/bin/sh
set -eu
cd "$(dirname "$0")"
[ "$(id -u)" = 0 ] || { echo 'Run sudo sh install-agent.sh' >&2; exit 1; }
[ -f agent.json ] || { echo 'Missing agent.json' >&2; exit 1; }
[ -d /run/systemd/system ] || { echo 'systemd is required. Use sh start-agent.sh instead.' >&2; exit 1; }
version=$(systemctl --version | awk 'NR==1 {print $2}')
[ "$version" -ge 247 ] || { echo 'Use sh start-agent.sh on this systemd version.' >&2; exit 1; }
if [ -e /etc/pulsehub/agent.json ] || [ -e /opt/pulsehub/pulse-agent-linux-amd64 ] || systemctl cat pulse-agent.service >/dev/null 2>&1; then
    echo 'Existing PulseHub installation found. No changes made.' >&2
    exit 1
fi
install -Dm755 pulse-agent-linux-amd64 /opt/pulsehub/pulse-agent-linux-amd64
install -Dm600 agent.json /etc/pulsehub/agent.json
install -m644 pulse-agent.service /etc/systemd/system/pulse-agent.service
systemctl daemon-reload
systemctl enable --now pulse-agent.service
systemctl is-active pulse-agent.service
echo 'Verify the first report in PulseHub or run: sudo journalctl -u pulse-agent -n 10'
