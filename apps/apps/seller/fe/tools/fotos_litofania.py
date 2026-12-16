import cv2, numpy as np, sys
from PIL import Image, ImageFilter, ImageDraw
SRC="/private/tmp/claude-501/-Users-macbookpro-Documents-3D-Printer/454da5cb-84d9-49a1-857e-0404ab87d0b7/images/%d.jpg"
OUT="/private/tmp/claude-501/s/379269977051/scratchpad/lito/"
def mask_obj(bgr):
    hsv=cv2.cvtColor(bgr,cv2.COLOR_BGR2HSV)
    h,s,v=cv2.split(hsv)
    wood=((h>=3)&(h<=26)&(s>110)&(v>90)).astype(np.uint8)
    fg=(1-wood).astype(np.uint8)*255
    k=cv2.getStructuringElement(cv2.MORPH_ELLIPSE,(9,9))
    fg=cv2.morphologyEx(fg,cv2.MORPH_OPEN,k,iterations=2)
    fg=cv2.morphologyEx(fg,cv2.MORPH_CLOSE,cv2.getStructuringElement(cv2.MORPH_ELLIPSE,(25,25)),iterations=2)
    n,lab,st,cen=cv2.connectedComponentsWithStats(fg)
    H,W=fg.shape; best=None;bs=0
    for i in range(1,n):
        a=st[i,4]; cx,cy=cen[i]
        score=a/(1+((cx-W/2)**2+(cy-H/2)**2)**0.5/W)
        if score>bs: bs=score;best=i
    m=(lab==best).astype(np.uint8)*255
    # rellenar huecos
    cnts,_=cv2.findContours(m,cv2.RETR_EXTERNAL,cv2.CHAIN_APPROX_SIMPLE)
    c=max(cnts,key=cv2.contourArea); m2=np.zeros_like(m); cv2.drawContours(m2,[c],-1,255,-1)
    return m2,c
def order(pts):
    pts=pts.reshape(4,2).astype(np.float32); s=pts.sum(1); d=np.diff(pts,axis=1).ravel()
    return np.array([pts[s.argmin()],pts[d.argmin()],pts[s.argmax()],pts[d.argmax()]],np.float32)
def studio(obj_rgba,W=1200,H=900,glow=True):
    bg=Image.new("RGB",(W,H))
    px=np.zeros((H,W,3),np.float32)
    yy,xx=np.mgrid[0:H,0:W]; r=np.sqrt(((xx-W/2)/(W*0.75))**2+((yy-H*0.45)/(H*0.8))**2)
    base=np.array([44,32,86],np.float32); edge=np.array([14,10,32],np.float32)
    t=np.clip(r,0,1)[...,None]; px=base*(1-t)+edge*t
    bg=Image.fromarray(px.astype(np.uint8))
    ow,oh=obj_rgba.size; sc=min(W*0.80/ow,H*0.80/oh); o=obj_rgba.resize((int(ow*sc),int(oh*sc)),Image.LANCZOS)
    ox=(W-o.width)//2; oy=(H-o.height)//2-10
    a=o.split()[3]
    # resplandor suave
    gl=Image.new("RGBA",(W,H),(0,0,0,0)); g=Image.new("RGBA",o.size,(150,130,255,150)); gl.paste(g,(ox,oy),a)
    gl=gl.filter(ImageFilter.GaussianBlur(40)); bg.paste(gl,(0,0),gl)
    # sombra
    sh=Image.new("RGBA",(W,H),(0,0,0,0)); s2=Image.new("RGBA",o.size,(0,0,0,170)); sh.paste(s2,(ox+8,oy+26),a)
    sh=sh.filter(ImageFilter.GaussianBlur(22)); bg.paste(sh,(0,0),sh)
    bg.paste(o,(ox,oy),o)
    return bg
POLY={4:[(320,256),(500,243),(885,995),(704,1115),(456,1069),(253,528),(304,304)],
      5:[(187,200),(384,160),(867,896),(616,1024),(528,1060),(477,1064),(208,528)]}
def process(i,warp):
    bgr=cv2.imread(SRC%i)
    if i in POLY:
        m=np.zeros(bgr.shape[:2],np.uint8); cv2.fillPoly(m,[np.array(POLY[i],np.int32)],255); c=max(cv2.findContours(m,cv2.RETR_EXTERNAL,cv2.CHAIN_APPROX_SIMPLE)[0],key=cv2.contourArea)
    else: m,c=mask_obj(bgr)
    if warp:
        peri=cv2.arcLength(c,True)
        for eps in (0.02,0.03,0.05,0.08):
            ap=cv2.approxPolyDP(c,eps*peri,True)
            if len(ap)==4: break
        if len(ap)!=4:
            rect=cv2.minAreaRect(c); ap=cv2.boxPoints(rect)
        q=order(np.array(ap)); ctr=q.mean(0); q=ctr+(q-ctr)*(0.93 if i==2 else 0.975)
        w=int(max(np.linalg.norm(q[0]-q[1]),np.linalg.norm(q[3]-q[2]))); h=int(max(np.linalg.norm(q[0]-q[3]),np.linalg.norm(q[1]-q[2])))
        M=cv2.getPerspectiveTransform(q,np.float32([[0,0],[w,0],[w,h],[0,h]]))
        img=cv2.warpPerspective(bgr,M,(w,h),flags=cv2.INTER_CUBIC)
        alpha=np.full((h,w),255,np.uint8)
        # redondeo de esquinas
        rad=int(min(w,h)*0.012); am=Image.new("L",(w,h),0); ImageDraw.Draw(am).rounded_rectangle([0,0,w-1,h-1],rad,fill=255); alpha=np.array(am)
    else:
        x,y,w,h=cv2.boundingRect(c); img=bgr[y:y+h,x:x+w]; alpha=cv2.GaussianBlur(cv2.erode(m,np.ones((5,5),np.uint8))[y:y+h,x:x+w],(5,5),0)
    # corrección suave: contraste y saturación
    rgb=cv2.cvtColor(img,cv2.COLOR_BGR2RGB).astype(np.float32)
    rgb=np.clip((rgb-128)*1.06+128+4,0,255)
    o=Image.fromarray(rgb.astype(np.uint8)).convert("RGBA"); o.putalpha(Image.fromarray(alpha))
    out=studio(o, 1200,900) if (o.width>=o.height) else studio(o,900,1200)
    out.save(OUT+f"lito-{i}.png"); print(i,o.size,out.size)
for i,w in [(1,True),(2,True),(3,True),(4,False),(5,False)]: process(i,w)
