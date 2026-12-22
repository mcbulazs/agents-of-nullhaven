#!/bin/bash
# The shapes a random adventurer can have, each with its map of parts; then the crowd
cd "$(dirname "$0")"; export WHO=wanderer CPUS=1 PARTS=1
printf '%s\n' "a:hood cloak staff" "b:cloak beard sword" "c:hood sword" "d:cloak staff" | xargs -P 3 -d '\n' -I{} bash -c 'x="{}"; LOOK="${x#*:}" ./hero.sh "look-${x%%:*}" 445 8 idle 2>&1 | grep -A8 "rror\|Trace"'
python3 -I w-crowd.py
