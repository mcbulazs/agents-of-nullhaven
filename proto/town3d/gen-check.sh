#!/bin/bash
# Checks the generator: the pure part in node, and the page in a real browser (pictures in out/). Both at once.
cd "$(dirname "$0")"
docker run --rm --cpuset-cpus 3 -v "$PWD/../..:/w:ro" -w /w/proto/town3d node:26 node gen-check.mjs & a=$!
docker run --rm --cpuset-cpus 3 --ipc=host -u "$(id -u):$(id -g)" -e HOME=/tmp -e ONLY -v "$PWD/../..:/w" -w /w/proto/town3d mcr.microsoft.com/playwright:v1.65.0-noble node gen-shots.mjs & b=$!
wait $a; x=$?; wait $b; y=$?; exit $((x | y))
