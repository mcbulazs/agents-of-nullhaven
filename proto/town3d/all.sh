#!/bin/bash
# Everything from scratch: renders (about 10 minutes on the laptop), then the pictures in out/.
cd "$(dirname "$0")"; for l in 1 3 5; do ./run.sh $l 24 l$l 40; done; for l in 1 3 5; do EL=45 ./run.sh $l 24 t$l 40; done; ./run.sh 3 41 close 32; ./run.sh 5 36 true 32; python3 -I compose.py all
