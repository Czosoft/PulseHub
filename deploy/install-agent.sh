#!/bin/sh
set -eu
CDPATH='' cd -P "$(dirname -- "$0")"
[ "$(id -u)" = 0 ] || { echo 'Run sudo sh install-agent.sh' >&2; exit 1; }
for file in agent.json pulse-agent-linux-amd64; do
    [ -f "$file" ] && [ ! -L "$file" ] || { echo "Expected a regular file: $file" >&2; exit 1; }
done
[ -d /run/systemd/system ] || { echo 'systemd is required. Use sh start-agent.sh instead.' >&2; exit 1; }
version=$(systemctl --version | awk 'NR==1 {print $2}')
[ "$version" -ge 247 ] || { echo 'Use sh start-agent.sh on this systemd version.' >&2; exit 1; }
unit=/etc/systemd/system/pulse-agent.service
if [ -e "$unit" ] || [ -L "$unit" ] || systemctl cat pulse-agent.service >/dev/null 2>&1; then
    echo 'pulse-agent.service already exists. Check its location with systemctl cat pulse-agent.' >&2
    exit 1
fi
case "$PWD/" in
    /home/*|/root/*|/run/*|/tmp/*|/var/tmp/*)
        echo 'Choose a persistent directory outside private home and temporary folders, e.g. /data/PulseHub-Agent.' >&2
        exit 1 ;;
esac
# systemd 255 splits credential paths at spaces. Keep paths on one unit
# line, escape specifiers and disable command environment expansion.
case "$PWD" in
    *[[:cntrl:]]*|*'"'*|*'\'*|*' '*)
        echo 'Use a directory without spaces, double quotes, backslashes or control characters, e.g. /data/PulseHub-Agent.' >&2
        exit 1 ;;
esac
dir=$(printf '%s' "$PWD" | sed 's/%/%%/g')
chmod 600 agent.json
chmod 755 pulse-agent-linux-amd64
tmp=$(mktemp /etc/systemd/system/.pulse-agent.XXXXXX)
trap 'rm -f "$tmp"' EXIT
cat > "$tmp" <<EOF
[Unit]
Description=PulseHub host metrics
Wants=network-online.target
After=network-online.target

[Service]
Type=exec
WorkingDirectory=$dir
DynamicUser=yes
LoadCredential=agent.json:$dir/agent.json
ExecStartPre=":$dir/pulse-agent-linux-amd64" -config %d/agent.json -check
ExecStart=":$dir/pulse-agent-linux-amd64" -config %d/agent.json
Restart=always
RestartSec=10s
NoNewPrivileges=true
ProtectSystem=strict
ProtectHome=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
EOF
chmod 644 "$tmp"
ln "$tmp" "$unit"
if ! systemctl daemon-reload || ! systemctl start pulse-agent.service || ! systemctl enable pulse-agent.service; then
    journalctl -u pulse-agent.service -n 10 --no-pager >&2 || true
    systemctl disable --now pulse-agent.service || true
    rm -f "$unit"
    systemctl daemon-reload
    echo 'Installation failed. Check agent.json and directory access for the service user.' >&2
    exit 1
fi
printf 'PulseHub Agent installed in %s\n' "$PWD"
echo 'Verify the first report in PulseHub or run: sudo journalctl -u pulse-agent -n 10'
