#!/bin/bash
# The FLUX pictures this kit uses (free allowance: about 13 a day by hand). Only makes what is missing.
mkdir -p "$(dirname "$0")/tex" && cd "$(dirname "$0")/tex"
S="Classic fantasy oil painting, rich natural colours, visible brushwork."
T="Texture filling the whole picture edge to edge, seen straight on:"
gen(){ [ -e "$1.png" ] || ~/.local/bin/ai-image gen "$2" -o "$1.png" 2>&1 | tail -2; }
gen stone "$S $T an old medieval rubble stone wall, large uneven warm grey and tan stones with deep dark mortar joints, even light, no perspective, no plants, no text"
gen shingle "$S $T old weathered wooden roof shingles in uneven overlapping horizontal rows, reddish brown with a few mossy ones, dark gaps, even light, no perspective, no text"
gen plaster "$S $T old cream lime plaster wall, stained, patchy, a few cracks, even light, no perspective, no text"
gen planks "$S $T rough vertical wooden barn boards, uneven widths, weathered warm brown, dark gaps between boards, even light, no perspective, no text"
S="Classic fantasy oil painting, realistic proportions, rich natural colours, visible brushwork, not a cartoon."
gen ground "$S Game map ground seen from high above, looking steeply down, no horizon and no sky: golden green meadow with a worn earth path winding through it, small clumps of bushes, a few autumn trees and scattered rocks near the edges, large open grass areas in the middle, warm afternoon sunlight from the left, no buildings, no people, no text"
gen bg "$S A wide empty clearing of short golden grass and bare trodden earth, high viewpoint, old rail fence and dark autumn trees along the far edge, misty blue mountains in the top quarter of the picture, warm evening sunlight coming from the left, long soft shadows, medieval countryside, no buildings, no people, no text"
