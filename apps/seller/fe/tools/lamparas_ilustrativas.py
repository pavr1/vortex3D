import os
import numpy as np, cv2
from PIL import Image, ImageFilter
D=os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "img") + os.sep
def panel(name):
    im=Image.open(D+name).convert("RGB"); a=np.array(im).astype(np.float32)
    g=a.mean(2); H,W=g.shape
    m=(g>120).astype(np.uint8)
    # quedarse con el rectángulo grande iluminado
    m=cv2.morphologyEx(m,cv2.MORPH_OPEN,np.ones((9,9),np.uint8))
    n,lab,st,_=cv2.connectedComponentsWithStats(m); i=1+np.argmax(st[1:,4]); x,y,w,h,_=st[i]
    pad=int(min(w,h)*0.03)
    return Image.fromarray(a[y+pad:y+h-pad,x+pad:x+w-pad].astype(np.uint8))
def studio(W,H,cx=0.5,cy=0.45):
    yy,xx=np.mgrid[0:H,0:W]; r=np.sqrt(((xx-W*cx)/(W*0.75))**2+((yy-H*cy)/(H*0.8))**2)
    t=np.clip(r,0,1)[...,None]; px=np.array([44,32,86],np.float32)*(1-t)+np.array([14,10,32],np.float32)*t
    return Image.fromarray(px.astype(np.uint8))
def warm(t):  # tinte cálido como foco LED
    return np.clip(t*np.array([1.04,1.0,0.90],np.float32)+6,0,255)
def tex_sample(tex,u,v):
    h,w=tex.shape[:2]; mx=(np.clip(u,0,1)*(w-1)).astype(np.float32); my=(np.clip(v,0,1)*(h-1)).astype(np.float32)
    return cv2.remap(tex,mx,my,cv2.INTER_CUBIC)
def finish(bg,lamp_rgb,alpha,glow_col,W,H,shadow_y):
    a=Image.fromarray((alpha*255).astype(np.uint8)); L=Image.fromarray(lamp_rgb.astype(np.uint8)).convert("RGBA"); L.putalpha(a)
    gl=Image.new("RGBA",(W,H),(0,0,0,0)); g=Image.new("RGBA",(W,H),glow_col+(120,)); gl.paste(g,(0,0),a); gl=gl.filter(ImageFilter.GaussianBlur(50)); bg.paste(gl,(0,0),gl)
    sh=Image.new("RGBA",(W,H),(0,0,0,0)); s=Image.new("RGBA",(W,H),(0,0,0,150)); 
    arr=np.array(a); ys=np.where(arr.max(1)>0)[0]; ybot=ys.max()
    mask=Image.new("L",(W,H),0); 
    xs=np.where(arr[ybot-5]>0)[0]; x0,x1=xs.min(),xs.max()
    from PIL import ImageDraw
    ImageDraw.Draw(mask).ellipse([x0-30,ybot-18,x1+30,ybot+30],fill=255); mask=mask.filter(ImageFilter.GaussianBlur(14))
    sh.paste(s,(0,0),mask); bg.paste(sh,(0,0),sh); bg.paste(L,(0,0),L); return bg

# ---------- cilíndrica ----------
tex=np.array(panel("lito-3.webp")).astype(np.float32)
W,H=900,1200; R=250; cx=W//2; top=250; bot=900
yy,xx=np.mgrid[0:H,0:W]; dx=(xx-cx)/R; inside=(np.abs(dx)<=1)&(yy>=top)&(yy<=bot)
th=np.arcsin(np.clip(dx,-1,1)); u=0.5+th/np.pi*0.95; v=(yy-top-0.06*(bot-top))/((bot-top)*0.86)
T=tex_sample(tex,u.astype(np.float32),v.astype(np.float32))
shade=(0.55+0.45*np.cos(th))[...,None]; body=warm(T*shade)
band_t=(yy<top+0.06*(bot-top)); band_b=(yy>bot-0.08*(bot-top))
body[band_t|band_b]=np.array([18,16,24])
rim=np.clip(1-np.abs(dx)**6*0.35,0,1)[...,None]; body=body*rim
bg=studio(W,H,0.5,0.45); out=finish(bg,body,inside.astype(np.float32),(150,130,255),W,H,bot)
out.save("lamp-cil.png")
# ---------- luna ----------
tex2=np.array(panel("lito-1.webp")).astype(np.float32)
W,H=1000,1000; R=300; cx,cy=W//2,440
yy,xx=np.mgrid[0:H,0:W]; X=(xx-cx)/R; Y=(yy-cy)/R; rr=X**2+Y**2; inside=rr<=1
Z=np.sqrt(np.clip(1-rr,0,1)); lon=np.arctan2(X,Z); lat=np.arcsin(np.clip(Y,-1,1))
u=0.5+lon/np.pi*0.92; v=0.5+lat/np.radians(135)
T=tex_sample(tex2,u.astype(np.float32),v.astype(np.float32))
shade=(0.5+0.5*Z)[...,None]**0.8; body=warm(T*shade*1.02)
# base oscura
base=(yy>cy+R*0.94)&(yy<cy+R*1.10)&(np.abs(xx-cx)<R*0.42)
body[base]=np.array([20,18,26]); inside2=inside|base
bg=studio(W,H,0.5,0.45); out=finish(bg,body,inside2.astype(np.float32),(170,150,255),W,H,cy+R*1.1)
out.save("lamp-luna.png")
for n in ("lamp-cil","lamp-luna"): print(n,Image.open(n+".png").size)
im=[Image.open(n+".png").resize((450,int(450*Image.open(n+".png").height/Image.open(n+".png").width))) for n in ("lamp-cil","lamp-luna")]
c=Image.new("RGB",(920,max(i.height for i in im)),(255,255,255)); c.paste(im[0],(0,0)); c.paste(im[1],(470,0)); c.save("lamps.jpg",quality=88)
