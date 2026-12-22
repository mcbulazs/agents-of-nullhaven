"""python3 -I polyhaven.py: fetches the CC0 materials from polyhaven.com into tex/ph (colour and height, 1k). Skips what is there."""
import json, os, urllib.request
from concurrent.futures import ThreadPoolExecutor
WANT = ["reed_roof_04", "roof_slates_02", "clay_roof_tiles_03", "roof_slates_03", "medieval_blocks_05", "castle_wall_slates", "leafy_grass", "cobblestone_floor_04", "dirt_floor"]
os.chdir(os.path.dirname(os.path.abspath(__file__))); os.makedirs("tex/ph", exist_ok=True)
def get(url): return urllib.request.urlopen(urllib.request.Request(url, headers={"User-Agent": "texture-fetch/1.0"}), timeout=60).read()
def one(n):
    f = None
    for kind, out in (("Diffuse", "col"), ("Displacement", "high")):
        p = f"tex/ph/{n}-{out}.jpg"
        if os.path.exists(p): continue
        f = f or json.loads(get(f"https://api.polyhaven.com/files/{n}")); url = f[kind]["1k"]["jpg"]["url"]; assert url.startswith("https://dl.polyhaven.org/"), url
        data = get(url); assert data[:2] == b"\xff\xd8", p; open(p, "wb").write(data)
    return n
with ThreadPoolExecutor(4) as t: print(*t.map(one, WANT))
