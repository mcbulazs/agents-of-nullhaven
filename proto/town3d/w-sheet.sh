#!/bin/bash
# quick look at the wanderer: face, idle and cast, two at a time
cd "$(dirname "$0")"; export WHO=wanderer CPUS=2; S=${1:-8}
(./hero.sh w-idle 700 $S idle 2>&1 | grep -A8 "rror\|Trace") & (./hero.sh w-cast 700 $S cast 2>&1 | grep -A8 "rror\|Trace") & wait
./hero.sh w-face 700 $S idle face 2>&1 | grep -A8 "rror\|Trace"
python3 -I -c "
from PIL import Image
I=[Image.open(f'out/w-{n}.png') for n in ('face','idle','cast')];s=Image.new('RGBA',(sum(i.width for i in I),max(i.height for i in I)),(90,102,104,255));x=0
for i in I: s.alpha_composite(i,(x,0));x+=i.width
s.convert('RGB').save('out/w-sheet.png')"
