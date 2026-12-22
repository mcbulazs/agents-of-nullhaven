#!/bin/bash
# [WHO=wanderer] ./hero.sh NAME PIXELS_HIGH [SAMPLES] [POSE] [face]
cd "$(dirname "$0")" && mkdir -p out && docker run --rm --cpus "${CPUS:-3}" -m 4g -u "$(id -u):$(id -g)" -e HOME=/tmp -e CAPE -e BLEND -e LOOK -e PARTS -e PYTHONDONTWRITEBYTECODE=1 -v "$PWD:/work" aon-blender python "${WHO:-hero}.py" "/work/out/$1.png" "$2" "${3:-24}" "${@:4}"
