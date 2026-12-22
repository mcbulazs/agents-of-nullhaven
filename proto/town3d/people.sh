#!/bin/bash
# ./people.sh [CLASS:LAYER...] renders layers (all of parts.json by default) on three cores. FRAMES=idle,strike limits the frames.
# One pinned core each: with --cpus instead, Blender's threads fight over the limit and take five times longer.
cd "$(dirname "$0")"; mkdir -p out/layers
[ $# -gt 0 ] || set -- $(python3 -I -c 'import json; [print(f"{c}:{k}-{n}") for c, d in json.load(open("parts.json")).items() for k, l in d.items() for n in l]')
work(){ core=$1; shift; for x in "$@"; do c=${x%%:*} l=${x#*:}; docker run --rm --cpuset-cpus "$core" -m 2g -u "$(id -u):$(id -g)" -e HOME=/tmp -e PYTHONDONTWRITEBYTECODE=1 -v "$PWD:/work" aon-blender python people.py "$c" "$l" $FRAMES > "out/layers/$c.$l.log" 2>&1 || { echo "FAILED $x"; grep -A9 Traceback "out/layers/$c.$l.log"; tail -2 "out/layers/$c.$l.log"; }; done; }
a=() b=() c=(); i=0; for x in "$@"; do case $((i++ % 3)) in 0) a+=("$x");; 1) b+=("$x");; 2) c+=("$x");; esac; done
work 0 "${a[@]}" & work 1 "${b[@]}" & work 2 "${c[@]}" & wait
