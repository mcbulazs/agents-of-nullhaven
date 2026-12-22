"""python3 -I to_game.py: puts the baked town (grow.py) into the game: pictures and the map for the page, and for the
server the plots and how much room each building needs. A plot's id is where it is, so a guild's buildings stay put when
other plots are added."""
import json, os, shutil
from PIL import Image
os.chdir(os.path.dirname(os.path.abspath(__file__)))
page, server = "../../internal/guildui/static/art/town/", "../../internal/guild/town.json"
s = open("grow/town.js").read(); d = json.loads(s[s.index("{"):s.rindex("}") + 1])
for p in d["plots"]: p["id"] = f'{p["x"]},{p["y"]}'; p.pop("path", None)
assert len({p["id"] for p in d["plots"]}) == len(d["plots"])
os.makedirs(page, exist_ok=True)
for f in os.listdir(page): os.remove(page + f)                      # all of it was written by this script
for n in d["sprites"]:
    for f in (n + ".png", n + "-shadow.png"): shutil.copy("grow/art/" + f, page + f)
for f in ("yardS.png", "yardM.png", "yardL.png", "dirt.webp", "cobble.webp"): shutil.copy("grow/art/" + f, page + f)
Image.open("grow/art/grass.webp").convert("RGB").save(page + "grass.webp", quality=82, method=6)
json.dump(d, open(page + "town.json", "w"), separators=(",", ":"))
json.dump({"plots": [{"id": p["id"], "size": p["size"], "level": p["level"], **({"hall": True} if p.get("hall") else {})} for p in d["plots"]], "need": {k: v["size"] for k, v in d["need"].items()}}, open(server, "w"), indent=1)
print(len(os.listdir(page)), "files", round(sum(os.path.getsize(page + f) for f in os.listdir(page)) / 1e6, 1), "MB")
