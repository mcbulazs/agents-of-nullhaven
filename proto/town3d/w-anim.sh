#!/bin/bash
# The attack: eight frames, three at a time on one core each, then out/w-attack.gif and out/w-attack-sheet.png
cd "$(dirname "$0")"; export WHO=wanderer CPUS=1
seq 0 7 | xargs -P 3 -I{} sh -c './hero.sh w-anim{} 445 8 anim{} 2>&1 | grep -A8 "rror\|Trace"'
python3 -I w-anim.py
