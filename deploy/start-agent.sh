#!/bin/sh
set -eu
CDPATH='' cd -P "$(dirname -- "$0")"
if [ ! -f agent.json ]; then
    echo 'Missing agent.json. Download the configuration for THIS server from PulseHub and put it next to start-agent.sh.' >&2
    exit 1
fi
chmod 600 agent.json
chmod +x pulse-agent-linux-amd64
exec ./pulse-agent-linux-amd64 -config ./agent.json "$@"
