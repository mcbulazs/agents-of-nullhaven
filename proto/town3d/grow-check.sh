#!/bin/bash
# Checks the growing town in a real browser, desktop and phone at once (pictures in out/).
cd "$(dirname "$0")"; docker run --rm --cpuset-cpus 0-2 --ipc=host -u "$(id -u):$(id -g)" -e HOME=/tmp -v "$PWD/../..:/w" -w /w/proto/town3d mcr.microsoft.com/playwright:v1.65.0-noble node grow-check.mjs
