import cairocffi as cairo, math, sys
S=1024
def draw(out, size=S, rounded=True):
    surf=cairo.ImageSurface(cairo.FORMAT_ARGB32,size,size)
    c=cairo.Context(surf); c.scale(size/S,size/S)
    # 背景：角丸の四角、深い藍→黒
    r=230 if rounded else 0
    def rr(x,y,w,h,r):
        c.new_sub_path(); c.arc(x+w-r,y+r,r,-math.pi/2,0); c.arc(x+w-r,y+h-r,r,0,math.pi/2); c.arc(x+r,y+h-r,r,math.pi/2,math.pi); c.arc(x+r,y+r,r,math.pi,1.5*math.pi); c.close_path()
    if rounded: rr(0,0,S,S,r)
    else: c.rectangle(0,0,S,S)
    g=cairo.LinearGradient(0,0,S,S); g.add_color_stop_rgb(0,0.16,0.12,0.33); g.add_color_stop_rgb(1,0.04,0.04,0.08)
    c.set_source(g); c.fill()
    # 後ろの光
    rg=cairo.RadialGradient(512,560,40,512,560,470); rg.add_color_stop_rgba(0,1,0.54,0.24,0.38); rg.add_color_stop_rgba(1,1,0.54,0.24,0)
    c.set_source(rg); c.paint()
    # 手（開いた手のひら）：指はまるい棒、手のひらは角丸
    c.save()
    c.translate(40,10)
    c.translate(512,560); c.rotate(-0.10); c.translate(-512,-560)
    hand=[]
    c.set_line_cap(cairo.LINE_CAP_ROUND)
    def capsule(x1,y1,x2,y2,w):
        c.set_line_width(w); c.move_to(x1,y1); c.line_to(x2,y2)

    fingers=[(390,540,370,300,92),(490,520,490,235,96),(590,525,605,262,92),(680,560,715,350,84)]
    # 塗り：オレンジのグラデーション
    og=cairo.LinearGradient(0,220,0,860); og.add_color_stop_rgb(0,1.0,0.70,0.38); og.add_color_stop_rgb(1,1.0,0.45,0.18)
    for x1,y1,x2,y2,w in fingers:
        capsule(x1,y1,x2,y2,w); c.set_source(og); c.stroke()
    # 親指
    capsule(330,660,225,505,96); c.set_source(og); c.stroke()
    # 手のひら
    rr(320,470,420,330,140); c.set_source(og); c.fill()
    c.restore()
    # 手のひらの中の光の点（Claude の印＝やわらかい星）
    cx,cy=568,648
    c.save(); c.translate(cx,cy)
    c.set_source_rgb(0.10,0.08,0.20)
    n=8
    c.move_to(0,-78)
    for i in range(1,2*n+1):
        a=math.pi*i/n - math.pi/2
        rad=78 if i%2==0 else 24
        c.line_to(rad*math.cos(a), rad*math.sin(a))
    c.close_path(); c.fill()
    c.restore()
    # 右上の緑の点（動いている）
    c.arc(800,215,58,0,2*math.pi); c.set_source_rgb(0.04,0.04,0.08); c.fill()
    c.arc(800,215,40,0,2*math.pi); c.set_source_rgb(0.24,0.84,0.55); c.fill()
    surf.write_to_png(out)
draw('icon.png')
draw('icon-square.png', rounded=False)
