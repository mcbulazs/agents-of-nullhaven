#!/bin/bash
# ./town.sh NAME...   renders buildings (hall1 .. tower5; 1, 3, 5 is the smithy) as the town sees them, three at a time. A b at the end (hall3b) turns it the other way. SAMPLES and OVER make a quicker draft.
cd "$(dirname "$0")"; mkdir -p out/log; export EL=45 OVER=${OVER:-3}
printf '%s\n' "$@" | xargs -P 3 -I{} --process-slot-var=CORES bash -c 'export CORES; ./run.sh {} "${PX:-18}" "t-{}" "${SAMPLES:-12}" >out/log/{}.txt 2>&1 || true; grep -A9 -E "^Traceback|Error" out/log/{}.txt; true'
