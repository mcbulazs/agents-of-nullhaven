#!/bin/bash
# ./run.sh LEVEL PX_PER_M NAME [SAMPLES]   renders out/NAME.png in Docker (LEVEL: 1, 3, 5 for the smithy, or hall3, tower5...; MAT= gives the old painted materials; build once: docker build -t aon-blender .)
cd "$(dirname "$0")" && mkdir -p out && docker run --rm --cpuset-cpus "${CORES:-0-2}" -m 4g -u "$(id -u):$(id -g)" -e HOME=/tmp -e EL="${EL:-24}" -e MAT="${MAT-ph}" -e OVER="${OVER:-3}" -e PYTHONDONTWRITEBYTECODE=1 -v "$PWD:/work" aon-blender python render.py "$1" "$2" "out/$3" "${4:-40}"
