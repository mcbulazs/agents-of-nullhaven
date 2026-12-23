#!/bin/bash
# ./foes.sh THEME[:FOE,FOE]... renders enemies and makes their strips and sheets. DRAFT=1: quick, frames idle, windup and slam only.
# FRAMES=idle,slam picks frames. Three can run at once (one pinned core each); more wait their turn, so call it from anywhere.
cd "$(dirname "$0")"; mkdir -p out/foes; [ $# -gt 0 ] || { echo "say which theme"; exit 1; }
[ -n "$DRAFT" ] && FRAMES=${FRAMES:-idle,windup,slam}; core=
while [ -z "$core" ]; do for c in 1 2 3; do exec 9> "/tmp/foes-core$c.lock"; flock -n 9 && { core=$c; break; }; done; [ -n "$core" ] || sleep 1; done
docker run --rm --cpuset-cpus "$core" -m 3g -u "$(id -u):$(id -g)" -e HOME=/tmp -e PYTHONDONTWRITEBYTECODE=1 -e FRAMES="$FRAMES" -e DRAFT="$DRAFT" -v "$PWD:/work" aon-blender python foekit.py "$@" 2>&1 | grep -vE '^(Fra:|Saved|Time|$)|Saved:'
exec 9>&-; python3 -I foes_bake.py "$@"
