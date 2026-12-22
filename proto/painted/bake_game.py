# Bakes the approved look (docs/design/guild.md, "The look") into the game: panel pieces, scenes, the lane's sprites.
# Run here: python3 -I bake_game.py (Pillow and numpy). Every piece starts as one of the FLUX pictures beside this
# file; mockup-*.png are the approved mockups. px/ holds the pieces in between.
import json, math, os
import numpy as np
from PIL import Image, ImageEnhance, ImageDraw
P=3; INK=(28,16,14)
def shrink(im,w,h):
    a=np.asarray(im.convert("RGBA")).astype(float); a[...,:3]*=a[...,3:]/255
    ch=[Image.fromarray(a[...,i].astype("float32")).resize((w,h),Image.BOX) for i in range(4)]
    a=np.stack([np.asarray(c) for c in ch],-1); al=np.maximum(a[...,3:],1e-3); a[...,:3]=np.clip(a[...,:3]*255/al,0,255); return a
def px(im,w,h,n,ink=False,sat=1.15,con=1.12):
    a=shrink(im,w,h); solid=a[...,3]>120
    rgb=Image.fromarray(a[...,:3].astype("uint8")); rgb=ImageEnhance.Contrast(ImageEnhance.Color(rgb).enhance(sat)).enhance(con)
    r=np.asarray(rgb); strip=Image.fromarray(r[solid].reshape(1,-1,3)); pal=strip.quantize(n,Image.MEDIANCUT,kmeans=3)
    q=np.asarray(rgb.quantize(palette=pal,dither=Image.Dither.NONE).convert("RGB")).copy()
    pad=1 if ink else 0; out=np.zeros((h+2*pad,w+2*pad,4),"uint8"); s=np.pad(solid,pad); out[...,:3]=np.pad(q,((pad,pad),(pad,pad),(0,0))); out[...,3]=s*255
    if ink:
        e=np.zeros_like(s); e[1:]|=s[:-1]; e[:-1]|=s[1:]; e[:,1:]|=s[:,:-1]; e[:,:-1]|=s[:,1:]; e&=~s; out[e]=(*INK,255)
    return Image.fromarray(out)
def save(im,n): im.save(f"px/{n}.png")
O=lambda n:Image.open(n+".png").convert("RGBA")
os.makedirs("px",exist_ok=True)
O=lambda n:Image.open(n+".png").convert("RGBA")
G,GL,GD=(196,146,58),(246,214,130),(112,74,30)
def stain(w,h,base,amp,box=(292,40),cols=9):   # wood grain, dyed
    oak=O("oak").convert("L").crop((box[0],box[1],box[0]+w*2,box[1]+min(h*2,960))).resize((w,h),Image.BOX)
    a=np.asarray(oak).astype(float); a=(a-a.mean())/(a.std()+1e-6); a=np.clip(a,-2,2)
    lv=np.round(a*2)/4; out=np.zeros((h,w,4),"uint8"); 
    for i in range(3): out[...,i]=np.clip(base[i]*(1+lv*amp),0,255)
    out[...,3]=255; return Image.fromarray(out)
def box(w,h,base,amp=.22,glow=None,fill=None):
    im=fill.crop((0,0,w,h)) if fill else stain(w,h,base,amp)
    if glow:
        a=np.asarray(im).astype(float).copy(); t=1-np.abs(np.linspace(-1,1,h))**2; t=np.round(t*4)/4
        a[...,:3]+=(np.array(glow)-a[...,:3])*t[:,None,None]*.75; im=Image.fromarray(a.astype("uint8"))
    d=ImageDraw.Draw(im); d.rectangle((0,0,w-1,h-1),outline=(6,16,20)); d.rectangle((2,2,w-3,h-3),outline=G)
    d.line((2,h-3,w-3,h-3),fill=GD); d.line((w-3,3,w-3,h-3),fill=GD); d.line((6,2,w-9,2),fill=GL if glow else G)
    for sx,sy in ((0,0),(1,0),(0,1),(1,1)):      # little curls at the corners
        f=lambda x,y,c:im.putpixel((w-1-x if sx else x,h-1-y if sy else y),(*c,255))
        for x,y in ((1,1),(2,1),(1,2),(3,1),(1,3),(4,4),(5,4),(4,5)): f(x,y,GL if (x+y)<4 else G)
        f(2,2,base); f(5,2,(6,16,20)); f(2,5,(6,16,20))
    for q in ((0,0),(w-1,0),(0,h-1),(w-1,h-1)): im.putpixel(q,(0,0,0,0))
    return im
BASE,BTN,LIT=(15,50,60),(19,66,80),(52,142,164)
# panel with a twisted gold vine down its right edge
p=stain(108,300,BASE,.2); a=np.asarray(p).astype(float).copy(); yy,xx=np.mgrid[0:300,0:108]; v=1-.35*np.clip(((xx-50)/54)**2+((yy-150)/170)**4*.8,0,1); a[...,:3]*=np.round(v*12)[...,None]/12; p=Image.fromarray(a.astype("uint8")); d=ImageDraw.Draw(p)
d.rectangle((101,0,107,299),fill=(8,22,28))
for y in range(300):
    for ph,c in ((0,G),(math.pi,GD)):
        x=104+round(1.7*math.sin(y/5+ph)); p.putpixel((x,y),(*c,255))
        if math.cos(y/5+ph)>.3: p.putpixel((x,y),(*(GL if ph==0 else G),255))
    if y%31==7:
        for q in ((102,y),(101,y-1),(106,y+3),(107,y+2)): p.putpixel((q[0],q[1]%300),(*GL,255))
save(p,"m-panel"); save(box(94,18,BTN),"m-btn"); save(box(94,18,BTN,glow=LIT),"m-btn-on"); save(box(96,34,BTN),"m-plate"); save(box(22,20,BTN),"m-tool")
par=px(O("parch").crop((180,120,820,1000)),300,300,7,con=1.05); c=box(150,284,BTN); c.paste(par.crop((0,0,140,274)),(5,5)); ImageDraw.Draw(c).rectangle((4,4,145,279),outline=(6,16,20)); save(c,"m-chron")
def face(n,bx,bg):
    im=O(n); W,H=im.size; w=int((bx[2]-bx[0])*W); c=im.crop([int(bx[0]*W),int(bx[1]*H),int(bx[0]*W)+w,int(bx[1]*H)+w]); q=Image.new("RGBA",c.size,bg); q.alpha_composite(c); f=box(42,42,BTN); f.paste(px(q,34,34,20),(4,4)); ImageDraw.Draw(f).rectangle((3,3,38,38),outline=(6,16,20)); return f
save(face("brida-cut",(.42,-.01,.86,0),(92,122,128,255)),"m-brida"); save(face("foe-ok",(.13,.02,.58,0),(86,70,112,255)),"m-foe")
half=["....................o......","..o..............ooo.oo....",".o.o....ooo....oo......o...",".o..oooo...oooo...oooo..oo.","..oo....oo......oo....oo..o",".............ooo.........o.","...................ooo..o.."]
fl=Image.new("RGBA",(54,8))
for y,r in enumerate(half):
    for x,ch in enumerate(r):
        if ch=="o":
            for X in (x,53-x): fl.putpixel((X,y),(*(GL if y<3 else G),255)); fl.getpixel((X,y+1))[3]==0 and fl.putpixel((X,y+1),(*GD,255))
save(fl,"m-flourish")
# button pictures
def icon(im,h,n,c=22,**k): im=im.crop(im.getbbox()); save(px(im,round(im.width*h/im.height),h,c,True,**k),n)
s=O("sword-ok"); s=s.crop(s.getbbox()); q=max(s.size); sq=Image.new("RGBA",(q,q)); sq.alpha_composite(s,((q-s.width)//2,(q-s.height)//2)); two=sq.transpose(Image.FLIP_LEFT_RIGHT); two.alpha_composite(sq); 
thick=Image.new("RGBA",two.size)
for dx in (-7,0,7):
    for dy in (-7,0,7): thick.alpha_composite(two,(max(dx,0),max(dy,0)),(max(-dx,0),max(-dy,0)))
thick.alpha_composite(two); icon(thick,19,"i-battle",18,sat=1.3,con=1.2)
m=O("scroll"); a=np.asarray(m).astype(int).copy(); r,g,b=a[...,0],a[...,1],a[...,2]; a[...,3]=np.where((r-g>70)&(b-g>10),0,255); m=Image.fromarray(a.astype("uint8")); d=ImageDraw.Draw(m); W=m.width
for x,y in ((.27,.68),(.35,.6),(.44,.62),(.52,.54)): d.ellipse((x*W-26,y*W-26,x*W+26,y*W+26),fill=(110,60,30))
for q in ((.58,.36,.74,.52),(.74,.36,.58,.52)): d.line([v*W for v in q],fill=(176,30,26),width=52)
d.polygon([(.24*W,.5*W),(.32*W,.32*W),(.4*W,.5*W)],fill=(74,112,72)); icon(m,19,"i-map",16)
bt=O("battle2"); k=bt.width/220
cs=bt.crop((int(132*k),int(66*k),int(164*k),int(100*k)))
def arch(im,h,w,n):   # a view through a stone arch
    v=px(im,w-4,h-3,20,sat=1.25,con=1.2); o=Image.new("RGBA",(w,h)); d=ImageDraw.Draw(o); r=w//2
    d.ellipse((0,0,w-1,w-1),fill=(*INK,255)); d.rectangle((0,r,w-1,h-1),fill=(*INK,255)); d.ellipse((1,1,w-2,w-2),fill=(150,140,126,255)); d.rectangle((1,r,w-2,h-2),fill=(150,140,126,255))
    for i in range(r,h-1,4): d.point([(1,i),(2,i),(w-2,i+1),(w-3,i+1)],fill=(92,84,78,255))
    ms=Image.new("L",(w,h)); e=ImageDraw.Draw(ms); e.ellipse((3,3,w-4,w-4),fill=255); e.rectangle((3,r,w-4,h-2),fill=255); t=Image.new("RGBA",(w,h)); t.paste(v,(2,2)); o.paste(t,(0,0),ms); save(o,n)
arch(cs,20,19,"i-buildings"); hl=O("hall"); k=hl.width/220; arch(hl.crop((int(2*k),int(104*k),int(54*k),int(158*k))),20,19,"i-hall")
def art(rows,pal,n):
    w=max(map(len,rows)); im=Image.new("RGBA",(w,len(rows)))
    for y,r in enumerate(rows):
        for x,ch in enumerate(r):
            if ch in pal: im.putpixel((x,y),(*pal[ch],255))
    save(im,n)
P={"#":INK,"g":(92,206,58),"l":(178,246,120),"d":(38,122,34),"y":G,"Y":GL,"b":GD}
art(["....#....","...#l#...","..#lgg#..",".#lgggd#.","#lggggdd#","###lgd###","..#lgd#..","..#lgd#..","..#####.."],P,"i-up")
art(["...####...",".##YYYy##.",".#YyyyybY#".replace("Y#","#."),"#YyYYYybb#","#YyYyybyb#","#YyYyybyb#","#yyYyybbb#",".#yybbbb#.",".##bbbb##.","...####..."],P,"i-coin")
art(["....yy....",".y.yYYy.y.",".yYYYYYYy.","..YYbbYY..","yYYb..bYYy","yYYb..bYYy","..YYbbYY..",".yYYYYYYy.",".y.yyyy.y.","....yy...."],P,"i-gear")
art(["....Y...y.","...YY.y..y","YYYYY..y.y","YYYYY..y.y","YYYYY..y.y","yyyyy..y.y","...yy.y..y","....y...y."],P,"i-sound")
save(px(O("shield-ok"),23,32,18,True,con=1.2),"m-crest")
save(px(O("banner-ok"),122,58,20,True,sat=.78,con=1.0),"banner")

from PIL import Image
UI="../../internal/server/ui/"; ART="../../internal/guildui/static/art/"
for d in ("figures","lane"): os.makedirs(ART+d,exist_ok=True)
def pal(im,n=64): return im.convert("RGBA").quantize(min(n,255),Image.Quantize.FASTOCTREE,dither=Image.Dither.NONE)
def out(im,path): im.save(path,optimize=True)
for a,b in {"m-crest":"g-crest","m-flourish":"g-flourish","i-battle":"g-battle","i-map":"g-map","i-buildings":"g-town","i-hall":"g-hall","i-up":"g-up","i-coin":"g-coin","i-gear":"g-gear","i-sound":"g-sound","banner":"g-banner"}.items(): out(Image.open(f"px/{a}.png"),f"{UI}{b}.png")
# frames for border-image: 7 px corners, a 50 px middle that repeats
out(box(64,64,BTN,.14),UI+"g-box.png"); out(box(64,64,LIT,.10,fill=stain(64,64,(40,118,138),.10)),UI+"g-box-on.png")
def parchment(w,h):   # the paper's small flecks only, without its slow stains, so the tile doesn't show when it repeats
    m=8; W,H=w+2*m,h+2*m; a=np.asarray(O("parch").crop((180,120,180+W*6,120+H*6)).convert("L").resize((W,H),Image.BOX)).astype(float)
    low=sum(np.roll(a,(i,j),(0,1)) for i in range(-3,4) for j in range(-3,4))/49; d=(a-low)[m:-m,m:-m]; d/=d.std()
    o=np.zeros((h,w,4),"uint8"); o[:]=(245,217,155,255); o[d<-1.8]=(239,209,145,255); o[d>1.9]=(249,225,170,255); return Image.fromarray(o)
q=box(64,64,BTN); q.paste(parchment(50,50),(7,7)); ImageDraw.Draw(q).rectangle((5,5,58,58),outline=(245,217,155)); ImageDraw.Draw(q).rectangle((4,4,59,59),outline=(6,16,20)); out(q,UI+"g-paper.png")
sl=Image.new("RGBA",(64,64),(74,44,22,255)); sl.paste(parchment(62,62),(1,1)); [sl.putpixel(p,(0,0,0,0)) for p in ((0,0),(63,0),(0,63),(63,63))]; out(sl,UI+"g-slip.png")
out(p.crop((0,0,100,300)),UI+"g-panel.png"); v=p.crop((101,31,108,31+0+62*3)); out(p.crop((101,0,108,300)),UI+"g-vine.png")
hl=O("hall"); out(px(hl,455,455,40,sat=1.1,con=1.08).convert("RGB").quantize(40),UI+"g-hall-scene.png")
# the backdrop at two sizes (the lane takes the smallest that covers); feet stand at .785 of its height
b2=O("battle2")
for n in (460,720): out(px(b2,n,n,40,sat=1.1,con=1.08).convert("RGB").quantize(40),f"{ART}lane/orchard-{n}.png")
# figures: poses are made on the big picture, then pixelated (proto/battle/ART.md, take 4)
def pose(big,squash,lean,pad):
    w,h=big.size; q=big.resize((w,round(h*squash)),Image.LANCZOS); cv=Image.new("RGBA",(w+2*pad,h+pad)); cv.alpha_composite(q,(pad,h+pad-q.height)); return cv.rotate(-lean,resample=Image.BICUBIC,center=(pad+w/2,h+pad))
HERO=[(1,0,0),(.985,0,0),(.98,-7,0),(1.01,12,0),(1,8,0),(.98,-9,1),(1,-4,0)]; FOE=[(1,0,0),(.988,0,0),(.97,-8,0),(1.02,14,0),(1,-5,1),(.95,-12,0)]
def clean(n):
    im=O(n); a=np.asarray(im).copy(); y=np.arange(a.shape[0])[:,None]/a.shape[0]; rgb=a[...,:3].astype(int)
    if n=="ros-cut": a[(y>.9)&(rgb[...,0]>125)]=0
    if n=="hero-ok": a[(y>.86)&(rgb.sum(-1)<70)]=0; a[(a[...,3]<200)&(y>.85)]=0
    im=Image.fromarray(a); s=im.getchannel("A").point(lambda v:255 if v>120 else 0); return im.crop(s.getbbox())
def specks(im,least=12):
    a=np.asarray(im).copy(); h,w=a.shape[:2]; seen=np.zeros((h,w),bool)
    for y0 in range(h):
        for x0 in range(w):
            if seen[y0,x0] or not a[y0,x0,3]: continue
            g,todo=[],[(y0,x0)]; seen[y0,x0]=True
            while todo:
                y,x=todo.pop(); g.append((y,x))
                for Y in (y-1,y,y+1):
                    for X in (x-1,x,x+1):
                        if 0<=Y<h and 0<=X<w and not seen[Y,X] and a[Y,X,3]: seen[Y,X]=True; todo.append((Y,X))
            if len(g)<least:
                for y,x in g: a[y,x]=0
    return Image.fromarray(a)
def bake(name,n,h,cols,poses,back=False,line=INK,hue=None):
    big=clean(n)
    if hue: big=hue(big)
    k=h/big.height; pad=round(big.height*.28); fs=[]
    rest=shrink(big,round(big.width*k),h); solid=rest[...,3]>120
    from PIL import ImageEnhance as E
    tone=lambda im:E.Contrast(E.Color(im).enhance(1.15)).enhance(1.12)
    pl=tone(Image.fromarray(rest[...,:3].astype("uint8"))); pl=Image.fromarray(np.asarray(pl)[solid].reshape(1,-1,3)).quantize(cols,Image.MEDIANCUT,kmeans=3)
    for sq,lean,flash in poses:
        f=pose(big,sq,-lean if back else lean,pad); W,H=round(f.width*k),round(f.height*k); a=shrink(f,W,H); s=a[...,3]>120
        q=np.asarray(tone(Image.fromarray(a[...,:3].astype("uint8"))).quantize(palette=pl,dither=Image.Dither.NONE).convert("RGB")); o=np.zeros((H+2,W+2,4),"uint8"); o[1:-1,1:-1,:3]=q; o[1:-1,1:-1,3]=s*255
        im=specks(Image.fromarray(o)); o=np.asarray(im).copy(); s=o[...,3]>0; e=np.zeros_like(s); e[1:]|=s[:-1]; e[:-1]|=s[1:]; e[:,1:]|=s[:,:-1]; e[:,:-1]|=s[:,1:]; e&=~s; 
        if flash: o[s]=(255,250,235,255)
        o[e]=(*line,255); fs.append(Image.fromarray(o))
    bx=[f.getbbox() for f in fs]; bx=(min(b[0] for b in bx),min(b[1] for b in bx),max(b[2] for b in bx),max(b[3] for b in bx)); fs=[f.crop(bx) for f in fs]
    w,H=fs[0].size; sh=Image.new("RGBA",(w*len(fs),H)); [sh.paste(f,(i*w,0)) for i,f in enumerate(fs)]; out(pal(sh,cols+4),f"{ART}lane/{name}.png")
    if not back: out(fs[0].crop(fs[0].getbbox()),f"{ART}figures/{name}.png")
    return {"w":w,"h":H,"n":len(fs),"ax":round((pad+big.width/2)*k+1-bx[0],1),"ay":H}
def dye(r,g,b):   # the same guardian in another cloak
    def f(im):
        a=np.asarray(im).astype(float).copy(); l=a[...,:3].mean(-1,keepdims=True); pur=np.clip((a[...,2:3]-a[...,1:2])/30,0,1); a[...,:3]=a[...,:3]*(1-pur)+np.clip(l*np.array([r,g,b]),0,255)*pur; return Image.fromarray(a.astype("uint8"))
    return f
CY=(63,200,208); S={"_frames":{"hero":["idle","idle2","windup","strike","follow","hurt","recoil"],"foe":["idle","idle2","windup","slam","hurt","exposed"]}}
for n,s in (("knight","hero-ok"),("brida","brida-cut"),("ros","ros-cut")): S[n]=bake(n,s,126 if n!="knight" else 130,28,HERO)
for n,h,d in (("foe-hide",146,None),("foe-cruel",146,dye(1.75,.62,.6)),("foe-relentless",138,dye(.72,1.25,.85)),("foe-gate",176,dye(1.15,1.05,1.0))): S[n]=bake(n,"foe-ok",h,22,FOE,True,CY,d)
json.dump(S,open(ART+"lane/fighters.json","w"),indent=1); print({k:v for k,v in S.items() if k!="_frames"})
# portraits, without a frame (the page draws it)
def head(n,bx,bg,name,d=None):
    im=O(n); im=d(im) if d else im; W,H=im.size; w=int((bx[2]-bx[0])*W); c=im.crop([int(bx[0]*W),int(bx[1]*H),int(bx[0]*W)+w,int(bx[1]*H)+w]); q=Image.new("RGBA",c.size,bg); q.alpha_composite(c); out(pal(px(q,34,34,20),24),f"{ART}figures/face-{name}.png")
sky=(92,122,128,255); head("brida-cut",(.42,-.01,.86),sky,"brida"); head("ros-cut",(.28,-.01,.8),sky,"ros"); head("hero-ok",(.42,.05,.74),sky,"knight")
for n,d in (("hide",None),("cruel",dye(1.75,.62,.6)),("relentless",dye(.72,1.25,.85)),("gate",dye(1.15,1.05,1.0))): head("foe-ok",(.13,.02,.58),(86,70,112,255),"foe-"+n,d)
