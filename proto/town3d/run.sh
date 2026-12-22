#!/bin/bash
# ./run.sh LEVEL PX_PER_M NAME [SAMPLES]   renders out/NAME.png in Docker (build once: docker build -t aon-blender .)
cd "$(dirname "$0")" && mkdir -p out && docker run --rm --cpus 3 -m 4g -u "$(id -u):$(id -g)" -e HOME=/tmp -e EL="${EL:-24}" -e PYTHONDONTWRITEBYTECODE=1 -v "$PWD:/work" aon-blender python render.py "$1" "$2" "out/$3" "${4:-40}"
