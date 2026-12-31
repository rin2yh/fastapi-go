//go:build !arm64 && !amd64

package p32

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p31"
	"unsafe"
)

func Fn573(m *base.Module, l0 int32) int32 {
	return l0 + 212
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, a4, w, T, a5, a6, a7, a8, a9, q, U, x, ba, bb, bc int32
	var V, y, W, z, X, A, B, bd, be, bf, C, bg, bh, bi, bj, bk int32
	var bl, Y, r, k, bm, Z, s, l, bn, aa, t, D, bo, bp, bq, E int32
	var br, bs, bt, bu, bv, bw, ab, ac, bx, ad, by, bz, bA, bB, bC, ae int32
	var af, ag, bD, ah, bE, bF, bG, bH, bI, ai, aj, ak, bJ, al, bK, bL int32
	var bM, bN, bO, am, an, ao, bP, ap, bQ, bR, bS, bT, bU, aq, ar, as int32
	var bV, bW, bX, bY, bZ, b0, F, at, b1, au, b2, b3, b4, b5, b6, b7 int32
	var av, G, n, b8, aw, u, ax, b9, ca, cb, cc, cd, ce, H, I, cf int32
	var cg, ch, J, K, o, ci, ay, L, cj, ck, v, cl, cm, cn, az, co int32
	var cp, cq, cr, cs, aA, N, aB, aC, aD, aE, O, P, Q, aF, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, R, cE, aG, S, aH, aI, cF int32
	var c, cG, cH, aJ, aK, aL, d, e, f, h, p, i, aM, cI, j, cJ int32
	var aN, cK, cL, cM, aO, aP, cN int32
	var g, cO, aQ, aR, aS, aT, aU, aV, aW, aX, cP, cQ, cR, cS, cT, cU int64
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, aY, dh, aZ, a0, a1, a2, di, dj, dk int64
	a3 = m.G0
	b = a3 - 784
	m.G0 = b
	a4 = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	if w <= -1 {
		goto j
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[0]))) = w + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[1]))))
	if a5 == 0 {
		goto k
	}
	Fn186(m)
	a = m.M
k:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	a6 = m.G1
	Fn249(m, b+512, a6+496248, l1, l2, l3, b, 16)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(b)+512))
	if cO != 1 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+544))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+540))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+536))
	h = a7
	p = a9
	i = a8
b:
	if p != 1 {
		goto m
	}
	if i != 0 {
		goto n
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
o:
	aO = 0
p:
	aP = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[0]))) = cN + -1
	m.G0 = b + 784
	return aO
a:
	Fn319(m, t)
	a = m.M
	Fn319(m, s)
	a = m.M
	h = d
	p = e
	i = f
	goto b
c:
	Fn319(m, u)
	a = m.M
	d = aJ
	e = aK
	f = aL
	goto a
q:
	cH = m.G1
	Fn167(m, cH+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aI = m.G1
	cF = m.G0
	c = cF - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI + 202213
	cG = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aI + 523636
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cD = m.G0
	R = cD - 16
	m.G0 = R
	if w != -1 {
		goto s
	}
	cE = m.G2
	aG = 8
	S = m.G1
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_u(cE+aG)<<32 | base.I64_extend_i32_u(S+525684)
	Fn217(m, S+3861, R+aG, S+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U == q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x != 0 {
		goto t
	}
	W = b + 72 | 4
	z = q
	X = 0
u:
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == A {
		goto v
	}
	bd = m.G15
	if B != bd {
		goto w
	}
	C = 2
x:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(C)
	Y = C
y:
	r = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == r {
		s = r
		goto d
	}
	bm = m.G15
	if k == bm {
		s = 0
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
z:
	s = k
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l == 0 {
		t = r
		goto e
	}
	bn = m.G15
	if l == bn {
		t = r
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
A:
	t = l
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == 0 {
		goto B
	}
	bo = m.G15
	if D != bo {
		goto C
	}
	E = 2
D:
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(br)
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(E)
	ab = E
E:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ac == 0 {
		goto F
	}
	Fn310(m, b+512, ac)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if bx != 0 {
		goto G
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+193)) = uint8(ad)
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+192)) = uint8(by)
	af = ad
H:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ag == 0 {
		goto I
	}
	Fn310(m, b+512, ag)
	a = m.M
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if bD != 0 {
		goto J
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+233)) = uint8(ah)
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(bE)
	aj = ah
K:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ak == 0 {
		goto L
	}
	Fn310(m, b+512, ak)
	a = m.M
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if bJ != 0 {
		goto M
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+273)) = uint8(al)
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(bK)
	an = al
N:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ao == 0 {
		goto O
	}
	Fn310(m, b+512, ao)
	a = m.M
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if bP != 0 {
		goto P
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(ap)
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(bQ)
	ar = ap
Q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if as == 0 {
		goto R
	}
	Fn310(m, b+512, as)
	a = m.M
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if bV != 0 {
		goto S
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	F = bW
T:
	*(*uint8)(unsafe.Add(a, uint32(b)+353)) = uint8(F)
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if at == 0 {
		goto U
	}
	Fn1170(m, b+512, at)
	a = m.M
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if b1 != 0 {
		goto V
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+514)))
	*(*uint8)(unsafe.Add(a, uint32(b)+394)) = uint8(au)
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	*(*uint8)(unsafe.Add(a, uint32(b)+393)) = uint8(b2)
	av = au
W:
	G = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if n == G {
		u = G
		goto f
	}
	b8 = m.G15
	if n == b8 {
		u = G
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aw + 1
X:
	u = n
f:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax == 0 {
		goto Y
	}
	Fn310(m, b+512, ax)
	a = m.M
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if b9 != 0 {
		goto Z
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	H = ca
aa:
	*(*uint8)(unsafe.Add(a, uint32(b)+433)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto g
	}
	cf = m.G15
	if I == cf {
		goto g
	}
	Fn310(m, b+512, I)
	a = m.M
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if cg != 0 {
		goto ab
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	J = ch
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+473)) = uint8(J)
	K = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == K {
		L = K
		goto h
	}
	ci = m.G15
	if o == ci {
		L = K
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
ad:
	L = o
h:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	if ck == 2 {
		goto ae
	}
	Fn313(m, b+783)
	a = m.M
ae:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aY
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+728)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+712)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+711)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(b)+710)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+709)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(b)+708)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(b)+707)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+706)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(b)+705)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(b)+704)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = s
	*(*uint8)(unsafe.Add(a, uint32(b)+668)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+648)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aY
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = cl
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cm + 604248
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	az = 1
	co = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn563(m, b+736, b+68, cn+8, b+512, X, z, Y&az, co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if cp != az {
		goto af
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+768))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+764))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+760))
	O = cq
	P = cs
	Q = cr
i:
	Fn318(m, b+512)
	a = m.M
	h = O
	p = P
	i = Q
	goto b
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+520))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+548))
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = cy
	di = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+532))
	*(*int64)(unsafe.Add(a, uint32(b)+748)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = cx
	cz = m.G1
	Fn265(m, b+80, cz+52463, 6, b+736)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = cA
	p = cC
	i = cB
	goto b
t:
	ba = m.G15
	if x != ba {
		goto ah
	}
	V = q
	y = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	W = b + 80
	z = V
	X = y
	goto u
ah:
	Fn481(m, b+512, x)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bb != 0 {
		goto ag
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+516))
	V = bc
	y = 1
	goto ai
v:
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(bl)
	Y = A
	goto y
aj:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+742)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aT
	bh = m.G1
	Fn265(m, b+120, bh+52469, 12, b+512)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+136))
	h = bi
	p = bk
	i = bj
	goto b
w:
	Fn310(m, b+512, B)
	a = m.M
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if be != 0 {
		goto aj
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	C = bf
	goto x
B:
	bw = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(bw)
	ab = 2
	goto E
ak:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+742)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	bs = m.G1
	Fn265(m, b+160, bs+52495, 8, b+512)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	d = bv
	e = bt
	f = bu
	goto a
C:
	Fn310(m, b+512, D)
	a = m.M
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+512)))
	if bp != 0 {
		goto ak
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+513)))
	E = bq
	goto D
F:
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(ae)
	af = ae
	goto H
G:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cS
	bz = m.G1
	Fn265(m, b+200, bz+52503, 13, b+736)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+224))
	d = bC
	e = bA
	f = bB
	goto a
I:
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(ai)
	aj = ai
	goto K
J:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cW
	bF = m.G1
	Fn265(m, b+240, bF+52516, 16, b+736)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+264))
	d = bI
	e = bG
	f = bH
	goto a
L:
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+272)) = uint16(am)
	an = am
	goto N
M:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c0
	bL = m.G1
	Fn265(m, b+280, bL+52532, 12, b+736)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+304))
	d = bO
	e = bM
	f = bN
	goto a
O:
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+312)) = uint16(aq)
	ar = aq
	goto Q
P:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c4
	bR = m.G1
	Fn265(m, b+320, bR+52544, 23, b+736)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+336))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+340))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+344))
	d = bU
	e = bS
	f = bT
	goto a
R:
	F = 0
	goto T
S:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c8
	bX = m.G1
	Fn265(m, b+360, bX+52567, 10, b+736)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(b)+376))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+380))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	d = b0
	e = bY
	f = bZ
	goto a
U:
	b7 = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+393)) = uint16(b7)
	av = 1
	goto W
V:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dc
	b3 = m.G1
	Fn265(m, b+400, b3+52577, 8, b+736)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+420))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	d = b6
	e = b4
	f = b5
	goto a
Y:
	H = 0
	goto aa
Z:
	dd = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dg
	cb = m.G1
	Fn265(m, b+440, cb+52593, 16, b+736)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+460))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+464))
	aJ = ce
	aK = cc
	aL = cd
	goto c
ab:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+742)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a2
	ct = m.G1
	Fn265(m, b+480, ct+52609, 25, b+512)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+496))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+500))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+504))
	aJ = cw
	aK = cu
	aL = cv
	goto c
g:
	J = 2
	goto ac
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aA
	aF = m.Env.PyBytes_FromStringAndSize(m, N, aA)
	a = m.M
	if aF == 0 {
		goto q
	}
	if aB == 0 {
		goto am
	}
	m.Env.Free(m, N)
	a = m.M
am:
	Fn318(m, b+512)
	a = m.M
	aO = aF
	goto p
af:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+748))
	N = *(*int32)(unsafe.Add(a, uint32(b)+744))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+740))
	Fn317(m, b+736, b+656)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	if dh != 1 {
		goto al
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+768))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+764))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if aB == 0 {
		O = aC
		P = aE
		Q = aD
		goto i
	}
	m.Env.Free(m, N)
	a = m.M
	O = aC
	P = aE
	Q = aD
	goto i
s:
	aH = m.G1
	Fn217(m, aH+205296, 125, aH+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, i, cL, cM)
	a = m.M
	goto o
m:
	aM = m.G1
	cI = m.G0
	j = cI - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 205095
	cJ = m.G2
	aN = 8
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(cJ+aN)<<32 | base.I64_extend_i32_u(j)
	cK = m.G1
	Fn217(m, cK+3861, j+aN, aM+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, bg, b, A, bh, bi, bj, ae, B, bk, e, af, bl, s, bm, n int32
	var C, D, ag, ah, ai, o, E, F, bn, bo, t, aj, ak, bp, i, G int32
	var al, H, am, bq, an, I, J, br, bs, bt, bu, bv, K, ao, ap, L int32
	var aq, ar, bw, d, h, c, bx, by, as, j, at, au, bz, bA, av, aw int32
	var ax, ay, az, N, bB, bC, bD, aA, bE, bF, p, g, aB, bG, bH, bI int32
	var bJ, bK, bL, bM, O, bN, bO, aC, bP, bQ, u, bR, bS, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, P, Q, R, S, T, U, V, aL, aM, bT, bU int32
	var aN, bV, bW, aO, k, aP, aQ, bX, bY, aR, aS, v, W, aT, aU, X int32
	var bZ, b0, b1, Y, b2, aV, aW, w, Z, b3, aX, aY, b4, b5, b6, l int32
	var aa, aZ, b7, b8, b9, a0, a1, ca, a2, cb, cc, cd, ce, a3, x, y int32
	var a4, ab, q, cf, cg, ac, ch, ci, cj, ck, cl, a5, a6, a7, cm, a8 int32
	var cn, co, cp, a9, ba, cq, cr, bb, cs, ct int32
	var z, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, bc, bd, cE, r, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, be int64
	var ad, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int64
	var da, db, dc, dd, de, df, dg, bf, dh int64
	f = 0
	z = 0
	bg = m.G0
	b = bg - 368
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	A = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = cu
	bh = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 367
	if bh != 2 {
		goto n
	}
	ae = A + 510764
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1090(m, b+24, B, ae)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bk != 1 {
		goto p
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 368
	return
n:
	bi = m.G1
	bj = Fn272(m, bi+510760, b+240)
	a = m.M
	ae = bj
	goto o
q:
	Fn194(m, 4, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
r:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bl
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b + 20
	Fn1690(m, b+332, b+288)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bm == -2 {
		goto s
	}
	n = m.Env.Malloc(m, int32(64))
	a = m.M
	if n != 0 {
		goto t
	}
	Fn194(m, 4, 64)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if cF != 1 {
		goto u
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cI
	bx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d == 0 {
		goto v
	}
	as = d
	j = c
w:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au + -1
	if au != 1 {
		goto x
	}
	Fn1372(m, j)
	a = m.M
x:
	bz = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bz < 1 {
		goto y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.Env.Free(m, bA)
	a = m.M
y:
	av = as + -1
	if av != 0 {
		as = av
		j = j + 16
		goto w
	}
v:
	if h == 0 {
		goto z
	}
	m.Env.Free(m, c)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cL
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
t:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+340))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(n))) = cA
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = 4
	cB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cD
	o = ai
	E = 16
	F = n
	bc = z
A:
	Fn1690(m, b+348, b+240)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bn == -2 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if o != bo {
		K = F
		goto e
	}
	t = b + 320
	aj = 1
	ak = 16
	bp = m.G0
	i = bp - ak
	m.G0 = i
	G = aj + o
	if uint32(aj) <= uint32(G) {
		goto C
	}
	al = 0
	Fn257(m, al, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(ag <= 1073741823) {
		d = 0
		h = s
		c = C
		r = z
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ah
	if ah != 0 {
		d = 0
		h = s
		c = C
		r = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = 0
	h = s
	c = C
	r = z
	goto c
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+320))
	d = o
	h = bw
	c = F
	r = bc
	goto c
e:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+356))
	ao = K + E
	cE = *(*int64)(unsafe.Add(a, uint32(b)+348))
	*(*int64)(unsafe.Add(a, uint32(ao))) = cE
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = bd
	ap = o + 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ap
	o = ap
	E = E + 16
	F = K
	bc = bd
	goto A
D:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+324))
	K = bv
	goto e
C:
	H = 4
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+4))
	an = am << 1
	if uint32(G) < uint32(an) {
		goto E
	}
	I = G
F:
	if uint32(I) < uint32(H) {
		goto G
	}
	J = I
H:
	Fn259(m, i+H, am, bq, J, 4, ak)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if br != 1 {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, bs, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	I = an
	goto F
G:
	J = H
	goto H
I:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = J
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bu
	m.G0 = i + 16
	goto D
u:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	N = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = cM
	bB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = b + 367
	if bB != 2 {
		goto J
	}
	aA = N + 510780
K:
	bE = *(*int32)(unsafe.Add(a, uint32(aA)))
	Fn961(m, b+24, B, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bF != 1 {
		goto L
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cQ
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if d == 0 {
		goto N
	}
	aO = d
	k = c
O:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + -1
	if aQ != 1 {
		goto P
	}
	Fn1372(m, k)
	a = m.M
P:
	bX = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bX < 1 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k+8)))
	m.Env.Free(m, bY)
	a = m.M
Q:
	aR = aO + -1
	if aR != 0 {
		aO = aR
		k = k + 16
		goto O
	}
N:
	if h == 0 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
J:
	bC = m.G1
	bD = Fn272(m, bC+510776, b+240)
	a = m.M
	aA = bD
	goto K
h:
	switch d {
	case 0:
		goto R
	case 1:
		goto S
	default:
	}
T:
	a3 = d << 3
	x = m.Env.Malloc(m, a3)
	a = m.M
	if x == 0 {
		goto q
	}
	y = x
	a4 = d
	ab = 0
U:
	q = c + ab
	cf = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cf == -1 {
		goto V
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ac = 8
	ch = *(*int32)(unsafe.Add(a, uint32(q+ac)))
	ci = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn1427(m, b+ac, ci+ac)
	a = m.M
	a5 = cg
	a6 = ch
W:
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	*(*int32)(unsafe.Add(a, uint32(y+4))) = a5
	a7 = a4 + -1
	if a7 != 0 {
		y = y + 8
		a4 = a7
		ab = ab + 16
		goto U
	}
	cm = m.G1
	Fn995(m, b+320, x, d, cm+75104, 1)
	a = m.M
	m.Env.Free(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h
	Fn1691(m, b+160, l1)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a8 != -3 {
		goto X
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn1423(m, b+288)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cn == 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+324))
	m.Env.Free(m, co)
	a = m.M
	goto a
Y:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p == 0 {
		aS = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	g = m.Env.PyUnicode_AsUTF8AndSize(m, p, b+24)
	a = m.M
	if g != 0 {
		goto Z
	}
	Fn239(m, b+208)
	a = m.M
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aB
	bG = *(*int32)(unsafe.Add(a, uint32(b)+209))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+155)) = bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cR = *(*int64)(unsafe.Add(a, uint32(b)+216))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	aF = bK
	aG = aB
	be = cR
	aH = bI
	aI = bJ
	aJ = bL
	aK = bM
aa:
	P = aF
	Q = aG
	ad = be
	R = f
	S = aH
	T = aI
	U = aJ
	V = aK
i:
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if Q == 0 {
		aS = R
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	bT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(b)+155))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bU
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	aN = b + 237
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+37)) = uint16(bV)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+39)) = uint8(bW)
	goto M
Z:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	switch O + -5 {
	case 0:
		goto ab
	default:
	case 8:
		goto ac
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g
	bP = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = base.I64_extend_i32_u(bP+8)<<32 | base.I64_extend_i32_u(b+288)
	bQ = m.G1
	Fn214(m, b+24, bQ+29610, b+240)
	a = m.M
	u = m.Env.Malloc(m, int32(12))
	a = m.M
	if u == 0 {
		goto Y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bR
	cU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(u))) = cU
	bS = m.G1
	aD = 1
	aE = 0
	aF = u
	aG = aD
	be = 0
	aH = aE
	aI = bS + 493424
	aJ = aD
	aK = aE
	goto aa
ac:
	cS = *(*int64)(unsafe.Add(a, uint32(g)))
	cT = *(*int64)(unsafe.Add(a, uint32(g+5)))
	if base.B2i32(cS^6876843109341619564|(cT^8388068008565632884) == 0) == 0 {
		goto k
	}
	P = g
	Q = 0
	ad = r
	R = 1
	S = f
	T = f
	U = f
	V = f
	goto i
ab:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if bN^1918987635|(bO^116) != 0 {
		goto k
	}
	aC = 0
	P = g
	Q = aC
	ad = r
	R = aC
	S = f
	T = f
	U = f
	V = f
	goto i
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a2 == -2 {
		goto ad
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cc
	if 4294967293 < uint32(a2+-1) {
		goto ae
	}
	m.Env.Free(m, cb)
	a = m.M
ae:
	if h == 0 {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
l:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	if ca&1 == 0 {
		goto T
	}
	goto b
af:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	X = m.G1
	cV = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cV
	bZ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 367
	if bZ != 2 {
		goto ag
	}
	Y = X + 499176
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Y
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aV
	aW = m.Env.PyDict_GetItemRef(m, B, b2, b+320)
	a = m.M
	if aW < aV {
		goto ai
	}
	if aW == 0 {
		goto aj
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+320))
	Fn310(m, b+24, w)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if Z == 0 {
		goto ak
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
al:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	if Z != 0 {
		goto d
	}
	goto l
R:
	v = m.Env.Malloc(m, int32(8))
	a = m.M
	if v == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 34
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aT
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU + 51145
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aU + 493408
	if h == W {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
ag:
	b0 = m.G1
	b1 = Fn272(m, b0+499172, b+24)
	a = m.M
	Y = b1
	goto ah
d:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if b6 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aa == 0 {
		goto am
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aZ == 0 {
		goto an
	}
	m.T0[aZ].(func(*base.Module, int32))(m, aa)
	a = m.M
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if b7 == 0 {
		goto b
	}
	m.Env.Free(m, aa)
	a = m.M
	goto b
aj:
	b4 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(b4+123)<<32 | base.I64_extend_i32_u(b+284)
	b5 = m.G1
	Fn1055(m, b+248, b5+3861, b+24)
	a = m.M
	goto d
ak:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+241)) = uint8(b3)
	goto al
ai:
	Fn286(m, b+24)
	a = m.M
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if c0 != 1 {
		goto ao
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c4
ap:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c8
	goto d
ao:
	Fn189(m, b+288)
	a = m.M
	goto ap
m:
	if Z == 0 {
		goto l
	}
	goto d
am:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[0])))
	if !(0 < b9) {
		Fn224(m, l)
		a = m.M
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
ad:
	cd = m.G1
	ce = m.G1
	Fn296(m, ce+76155, 43, cd+518020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn1427(m, b, cj+8)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = ck
	a6 = cl
	goto W
X:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	dd = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dg
	a9 = m.G2
	bf = 32
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = base.I64_extend_i32_u(a9+33)<<(uint(bf)%64) | base.I64_extend_i32_u(b+320)
	ba = m.G1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = base.I64_extend_i32_u(a9+8)<<(uint(bf)%64) | base.I64_extend_i32_u(ba+518036)
	Fn835(m, b+84, ba+30406, b+240)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dh
	cq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	cr = Fn1052(m, b+24)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if cs == bb {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+324))
	m.Env.Free(m, ct)
	a = m.M
	goto a
}
func Fn1632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bg, b, J, bh, bi, bj, ac, bk, j, ad, ae, K, bl, q, bm, bn int32
	var bo, bp, bq, r, af, br, ag, d, bs, s, bt, bu, ah, bv, ai, aj int32
	var L, bw, t, bx, by, bz, bA, bB, u, ak, bC, al, e, bD, N, am int32
	var an, v, bE, bF, ao, bG, ap, aq, w, bH, k, bI, bJ, ar, bK, bL int32
	var x, bM, bN, bO, bP, bQ, y, as, bR, at, f, bS, O, au, av, z int32
	var P, aw, ax, A, B, bT, l, bU, bV, ay, bW, bX, az, aA, aB, bY int32
	var c, Q, bZ, b0, b1, aC, b2, aD, b3, aE, b4, b5, b6, C, aF, aG int32
	var aH, b7, D, b8, g, b9, n, ca, cb, aI, aJ, cc, h, cd, ce, aK int32
	var cf, cg, ch, ci, aL, aM, cj, E, R, ck, cl, cm, aN, i, cn, aO int32
	var S, co, cp, cq, aP, aQ, cr, T, cs, ct, cu, F, U, cv, G, aR int32
	var aS, aT, cw, cx, aU, aV, cy, V, cz, cA, cB, H, W, cC, cD, cE int32
	var aW, cF, X, cG, cH, cI, aX, cJ, Y, cK, cL, cM, aY, cN, I, cO int32
	var o, cP, cQ, aZ, cR, a0, a1, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, Z, dR, dS, dT int64
	var a2, p, a3, a4, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, a5 int64
	var d5, d6, d7, d8, a6, d9, ea, eb, ec, a7, ed, ee, ef, eg, a8, eh int64
	var ei, ej, ek, el, em, en, aa, a9, ba, bb int64
	var ab, bc, bd, be, bf float64
	bg = m.G0
	b = bg - 512
	m.G0 = b
	J = m.G1
	cT = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cT
	bh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 511
	if bh != 2 {
		goto m
	}
	ac = J + 505836
n:
	bk = *(*int32)(unsafe.Add(a, uint32(ac)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = m.Env.PyDict_GetItemRef(m, j, bk, b+200)
	a = m.M
	if ae < ad {
		goto o
	}
	if ae != 0 {
		goto p
	}
	K = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = cU
	bl = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 511
	if bl != 2 {
		goto q
	}
	ah = K + 505916
r:
	bv = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ai
	aj = m.Env.PyDict_GetItemRef(m, j, bv, b+200)
	a = m.M
	if aj < ai {
		goto s
	}
	if aj != 0 {
		goto t
	}
	L = m.G1
	c3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = c3
	bw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 511
	if bw != 2 {
		goto u
	}
	ao = L + 505852
v:
	bG = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ap
	aq = m.Env.PyDict_GetItemRef(m, j, bG, b+200)
	a = m.M
	if aq < ap {
		goto w
	}
	if aq != 0 {
		goto x
	}
	w = m.G1
	bH = m.G0
	k = bH - 16
	m.G0 = k
	dc = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = dc
	bI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 15
	if bI != 2 {
		goto y
	}
	ar = w + 505868
z:
	m.G0 = k + 16
	bK = *(*int32)(unsafe.Add(a, uint32(ar)))
	Fn1103(m, b+200, j, bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bL == 0 {
		goto A
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 512
	return
m:
	bi = m.G1
	bj = Fn272(m, bi+505832, b+200)
	a = m.M
	ac = bj
	goto n
b:
	R = m.G1
	dQ = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = dQ
	ck = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if ck != 2 {
		goto B
	}
	aN = R + 508920
C:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	cn = *(*int32)(unsafe.Add(a, uint32(aN)))
	Fn1721(m, b+200, i, cn)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(b)+216))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	dR = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if dR != 1 {
		goto D
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dT
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
d:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
E:
	Fn193(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	A = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if A != 0 {
		goto H
	}
	B = m.G1
	bT = m.G0
	l = bT - 16
	m.G0 = l
	dp = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = dp
	bU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 15
	if bU != 2 {
		goto I
	}
	ay = B + 505884
J:
	m.G0 = l + 16
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	Fn1103(m, b+200, j, bW)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bX == 0 {
		goto K
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
x:
	P = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	if ax == 0 {
		E = P
		goto d
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = b + 168
	dl = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = do
	goto a
L:
	Fn189(m, b+168)
	a = m.M
	goto f
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+200))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = av
	if av == 0 {
		E = O
		goto d
	}
	goto b
u:
	bE = m.G1
	bF = Fn272(m, bE+505848, b+200)
	a = m.M
	ao = bF
	goto v
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = b + 128
	c8 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = db
	goto a
M:
	Fn189(m, b+128)
	a = m.M
	goto g
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+200))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	if an != 0 {
		goto b
	}
	E = N
	goto d
q:
	bt = m.G1
	bu = Fn272(m, bt+505912, b+200)
	a = m.M
	ah = bu
	goto r
o:
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto N
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[11])))
	if bo == 2 {
		goto O
	}
	Fn187(m, b+511)
	a = m.M
O:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	if bn == bq {
		goto G
	}
	r = b + 88
	af = 0
	br = m.G0
	ag = 48
	d = br - ag
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(af)
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bs)
	Fn3039(m, d+36, d+47)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = cY
	m.G0 = d + ag
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 88
	cZ = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
	goto a
N:
	Fn189(m, b+88)
	a = m.M
	goto P
s:
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto M
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
	if bz == 2 {
		goto Q
	}
	Fn187(m, b+511)
	a = m.M
Q:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[12])))
	if by == bB {
		goto F
	}
	u = b + 128
	ak = 0
	bC = m.G0
	al = 48
	e = bC - al
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ak)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bD)
	Fn3039(m, e+36, e+47)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = c7
	m.G0 = e + al
	goto g
w:
	x = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if x == 0 {
		goto L
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[11])))
	if bO == 2 {
		goto R
	}
	Fn187(m, b+511)
	a = m.M
R:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[12])))
	if bN == bQ {
		goto E
	}
	y = b + 168
	as = 0
	bR = m.G0
	at = 48
	f = bR - at
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(as)
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bS)
	Fn3039(m, f+36, f+47)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = dk
	m.G0 = f + at
	goto f
y:
	bJ = Fn272(m, w+505864, k)
	a = m.M
	ar = bJ
	goto z
K:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn319(m, aB)
	a = m.M
	if aB != 0 {
		goto b
	}
	bY = m.G0
	c = bY - 96
	m.G0 = c
	Q = m.G1
	du = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = du
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if bZ != 2 {
		goto S
	}
	aC = Q + 502348
T:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn971(m, c+48, b2, aD)
	a = m.M
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if b3 != 1 {
		goto U
	}
	dv = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dy
V:
	dz = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dC
	aH = 1
W:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aH)
	m.G0 = c + 96
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b7 == 0 {
		goto X
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
H:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aA
	if aA == 0 {
		E = A
		goto d
	}
	goto b
I:
	bV = Fn272(m, B+505880, l)
	a = m.M
	ay = bV
	goto J
S:
	b0 = m.G1
	b1 = Fn272(m, b0+502344, c+48)
	a = m.M
	aC = b1
	goto T
U:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if aE != 2 {
		C = aE
		goto h
	}
	if l2 == 0 {
		C = 2
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, c+8, b4, aD)
	a = m.M
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b5 != 0 {
		goto V
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	C = b6
h:
	aF = 0
	if C&255 == 2 {
		goto Y
	}
	aG = C
Z:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aG)
	aH = aF
	goto W
Y:
	aG = aF
	goto Z
X:
	D = m.G1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	g = b + 40
	b9 = m.G0
	n = b9 - 16
	m.G0 = n
	dH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = dH
	ca = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(n))) = n + 15
	if ca != 2 {
		goto aa
	}
	aI = D + 505900
ab:
	m.G0 = n + 16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	cc = m.G0
	h = cc - 48
	m.G0 = h
	Fn971(m, h+8, j, aJ)
	a = m.M
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cd != 1 {
		goto ac
	}
	dI = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dL
	ce = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ce)
e:
	m.G0 = h + 48
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if ci != 1 {
		goto ad
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aa:
	cb = Fn272(m, D+505896, n)
	a = m.M
	aI = cb
	goto ab
ac:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aK != 2 {
		cf = 0
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cf)
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aK)
		goto e
	}
	if l2 != 0 {
		cg = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn971(m, g, cg, aJ)
		a = m.M
		goto e
	}
	ch = 512
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ch)
	goto e
ad:
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 17
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if aL == 2 {
		goto ae
	}
	aM = aL
af:
	*(*uint8)(unsafe.Add(a, uint32(b)+205)) = uint8(aM)
	cj = Fn1052(m, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cj
	goto a
ae:
	aM = 1
	goto af
B:
	cl = m.G1
	cm = Fn272(m, cl+508916, b+464)
	a = m.M
	aN = cm
	goto C
D:
	if Z != 1 {
		goto ag
	}
	a2 = base.I64_reinterpret_f64(ab)
	p = a2 & 9223372036854775807
	a3 = 0
	aO = base.B2i32(a2 < a3)
	a4 = 9218868437227405312
	if base.B2i32(p == a3)|base.B2i32(uint64(p+-1) < 4503599627370495)&aO|base.B2i32(p == a4)|base.B2i32(a4 < p)|base.B2i32(uint64(p+-4503599627370496) < 9214364837600034816)&aO != 0 {
		goto ah
	}
ag:
	S = m.G1
	dU = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = dU
	co = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if co != 2 {
		goto ai
	}
	aP = S + 502348
aj:
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	Fn971(m, b+464, i, aQ)
	a = m.M
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if cr != 1 {
		goto ak
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dY
al:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aa
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+314)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+322)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+330)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+338)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a9
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
i:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	goto c
am:
	if H&255 == 2 {
		goto an
	}
	a0 = H
ao:
	*(*uint8)(unsafe.Add(a, uint32(b)+289)) = uint8(a0)
	if F&255 == 2 {
		goto ap
	}
	a1 = F
aq:
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(a1)
	*(*float64)(unsafe.Add(a, uint32(b)+280)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+264)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a7
	*(*float64)(unsafe.Add(a, uint32(b)+248)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+232)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 18
	cS = Fn1052(m, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cS
	goto a
ar:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn971(m, b+464, i, aV)
	a = m.M
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+464)))
	if cy != 1 {
		goto as
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d3
	goto i
at:
	cw = m.G1
	cx = Fn272(m, cw+508996, b+464)
	a = m.M
	aU = cx
	goto j
ah:
	G = m.Env.Malloc(m, int32(8))
	a = m.M
	if G == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 52
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT + 49816
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aT + 493488
	goto a
ai:
	cp = m.G1
	cq = Fn272(m, cp+502344, b+464)
	a = m.M
	aP = cq
	goto aj
ak:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	if l2 == 0 {
		F = T
		goto k
	}
	if T&255 != 2 {
		F = T
		goto k
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+424, cs, aQ)
	a = m.M
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if ct != 0 {
		goto al
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+425)))
	F = cu
k:
	U = m.G1
	dZ = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = dZ
	cv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 511
	if cv != 2 {
		goto at
	}
	aU = U + 509000
	goto j
as:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+465)))
	if V != 2 {
		H = V
		goto l
	}
	if l2 == 0 {
		H = V
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+384, cz, aV)
	a = m.M
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if cA != 0 {
		goto i
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	H = cB
l:
	W = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = d4
	cC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 511
	if cC != 2 {
		goto au
	}
	aW = W + 508936
av:
	cF = *(*int32)(unsafe.Add(a, uint32(aW)))
	Fn1721(m, b+464, i, cF)
	a = m.M
	bc = *(*float64)(unsafe.Add(a, uint32(b)+480))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if d5 != 1 {
		goto aw
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d7
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	goto c
au:
	cD = m.G1
	cE = Fn272(m, cD+508932, b+424)
	a = m.M
	aW = cE
	goto av
aw:
	X = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = d8
	cG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 511
	if cG != 2 {
		goto ax
	}
	aX = X + 508952
ay:
	cJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	Fn1721(m, b+464, i, cJ)
	a = m.M
	bd = *(*float64)(unsafe.Add(a, uint32(b)+480))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if d9 != 1 {
		goto az
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eb
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	goto c
ax:
	cH = m.G1
	cI = Fn272(m, cH+508948, b+424)
	a = m.M
	aX = cI
	goto ay
az:
	Y = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = ec
	cK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b + 511
	if cK != 2 {
		goto aA
	}
	aY = Y + 508968
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(aY)))
	Fn1721(m, b+464, i, cN)
	a = m.M
	be = *(*float64)(unsafe.Add(a, uint32(b)+480))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	ed = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if ed != 1 {
		goto aC
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ef
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = be
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a7
	goto c
aA:
	cL = m.G1
	cM = Fn272(m, cL+508964, b+424)
	a = m.M
	aY = cM
	goto aB
aC:
	I = m.G1
	cO = m.G0
	o = cO - 16
	m.G0 = o
	eg = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = eg
	cP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 15
	if cP != 2 {
		goto aD
	}
	aZ = I + 508984
aE:
	m.G0 = o + 16
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Fn1721(m, b+464, i, cR)
	a = m.M
	bf = *(*float64)(unsafe.Add(a, uint32(b)+480))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	eh = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if eh != 1 {
		goto am
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ej
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = bf
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	goto c
aD:
	cQ = Fn272(m, I+508980, o)
	a = m.M
	aZ = cQ
	goto aE
an:
	a0 = 1
	goto ao
ap:
	a1 = 0
	goto aq
}
func Fn1867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, a3, z, ab, a4, a5, ac, a6, a7, a8, o, A, B, a9, ba int32
	var bb, C, bc, bd, ad, p, k, be, bf, bg, bh, ae, bi, af, bj, bk int32
	var l, ag, D, bl, E, F, G, bm, H, ah, bn, ai, bo, bp, aj, I int32
	var J, bq, br, bs, K, bt, bu, bv, ak, L, bw, bx, by, N, bz, bA int32
	var bB, al, bC, e, bD, bE, q, am, bF, f, bG, bH, bI, bJ, an, bK int32
	var bL, bM, bN, bO, ao, bP, bQ, bR, bS, bT, bU, bV, r, bW, bX, h int32
	var O, ap, bY, bZ, b0, aq, ar, as, b1, b2, at, au, b3, b4, P, b5 int32
	var b6, g, b7, b8, b9, ca, Q, cb, av, R, aw, ax, cc, d, cd, S int32
	var ce, c, ay, az, cf, i, s, aA, aB, cg, ch, T, ci, cj, ck, cl int32
	var cm, cn, t, co, cp, cq, u, v, aC, aD, aE, aF, cr, U, aG, cs int32
	var aH, aI, ct, cu, V, aJ, cv, cw, cx, cy, cz, w, W, n, cA, cB int32
	var aK, cC, j, cD, aL, cE, X, aM, cF int32
	var x, cG, cH, cI, cJ, cK, aN, aO, aP, aQ, aR, aS, aT, aU, cL, cM int64
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, y, Y, Z, aa, cY int64
	var cZ, aV, aW, aX, aY, aZ, c0, c1, c2, c3, a0, c4, c5, c6, c7, c8 int64
	var c9, da, db, a1, dc, dd, de, df, dg int64
	a2 = m.G0
	b = a2 - 688
	m.G0 = b
	a3 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[0])))
	if z <= -1 {
		goto r
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0]))) = z + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[1]))))
	if a4 == 0 {
		goto s
	}
	Fn186(m)
	a = m.M
s:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	a5 = m.G1
	ac = 8
	Fn249(m, b+496, a5+497948, l1, l2, l3, b+ac, ac)
	a = m.M
	cG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	if cG != 1 {
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	w = a7
	W = a8
	n = a6
i:
	if W != 1 {
		goto u
	}
	if w != 0 {
		goto v
	}
	m.Env.PyErr_SetRaisedException(m, n)
	a = m.M
	X = 0
j:
	aM = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0]))) = cF + -1
	m.G0 = b + 688
	return X
k:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	w = cy
	W = cx
	n = cz
	goto i
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aJ {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = -1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn1865(m, b+64, V, 1, b+416, b+496, cv, cw)
	a = m.M
	goto k
m:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dg
	goto l
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+384))
	s = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if s == -2 {
		goto x
	}
	aA = 0
y:
	aB = i + aA
	if s == -2 {
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+388))
	T = cg
A:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn1869(m, b+336, aB, T, I)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if ck != 1 {
		goto B
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = cl
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+348))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+340))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c5
	Fn1870(m, b+496, A, b+640, aB, T)
	a = m.M
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+500))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = c7
	cm = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cn
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c9
C:
	if s == -2 {
		goto D
	}
	if 4294967293 < uint32(s+-1) {
		goto b
	}
	m.Env.Free(m, i)
	a = m.M
b:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if ct != -1 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+420))
	X = cu
	goto j
E:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c3
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	if base.I32_wrap_i64(a0) != -1 {
		goto m
	}
	goto n
F:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	S = m.G1
	ce = m.G0
	c = ce - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 687
	ay = m.G2
	aZ = 32
	az = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(ay+28)<<(uint(aZ)%64) | base.I64_extend_i32_u(c+az)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(ay+az)<<(uint(aZ)%64) | base.I64_extend_i32_u(c)
	cf = m.G1
	Fn217(m, cf+3518, c+16, S+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ax = m.G1
	cc = m.G0
	d = cc - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ax + 202213
	cd = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ax + 523636
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ca = m.G0
	Q = ca - 16
	m.G0 = Q
	if z != -1 {
		goto I
	}
	cb = m.G2
	av = 8
	R = m.G1
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = base.I64_extend_i32_u(cb+av)<<32 | base.I64_extend_i32_u(R+525684)
	Fn217(m, R+3861, Q+av, R+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == o {
		goto H
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		goto J
	}
	a9 = m.G15
	if B != a9 {
		goto K
	}
	C = 2
L:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(b)+97)) = uint8(C)
	ad = C
M:
	p = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k == p {
		l = p
		goto d
	}
	be = m.G15
	if k == be {
		l = 0
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+87)))
	if bg&16 != 0 {
		goto N
	}
	bh = m.G6
	ae = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ae {
		goto O
	}
	bi = m.G6
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae + 1
O:
	af = b + 496
	bj = m.G6
	Fn274(m, af, k, bj)
	a = m.M
	bk = m.G1
	Fn265(m, b+144, bk+53555, 5, af)
	a = m.M
	g = b + 136
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	w = b8
	W = b9
	n = b7
	goto i
P:
	aV = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+670)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+662)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+654)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+646)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aY
	b6 = m.G1
	Fn265(m, b+104, b6+53549, 6, b+496)
	a = m.M
	g = b + 96
	goto c
J:
	bd = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(bd)
	ad = 2
	goto M
K:
	Fn310(m, b+496, B)
	a = m.M
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if ba != 0 {
		goto P
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+497)))
	C = bb
	goto L
d:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == ag {
		E = p
		goto o
	}
	bl = m.G15
	if D == bl {
		E = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = b + 48
o:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == F {
		H = F
		goto p
	}
	bm = m.G15
	if G == bm {
		H = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	H = b + 52
p:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ah == 0 {
		goto Q
	}
	Fn1257(m, b+496, ah)
	a = m.M
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if bn != 0 {
		goto R
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+497)))
	*(*uint8)(unsafe.Add(a, uint32(b)+177)) = uint8(ai)
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(bo)
	I = ai
S:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if J == 0 {
		goto T
	}
	bq = m.G15
	if J != bq {
		goto U
	}
	K = 2
V:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(b)+217)) = uint8(K)
	ak = K
W:
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if L == 0 {
		goto X
	}
	bw = m.G15
	if L != bw {
		goto Y
	}
	N = 2
Z:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(b)+257)) = uint8(N)
	al = N
aa:
	if l != 0 {
		goto ab
	}
	at = 255
ac:
	au = 0
	Fn1258(m, b+496, A, au, au)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	switch b3 + 1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		goto E
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	l = b + 44
	goto d
Q:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+176)) = uint16(aj)
	I = aj
	goto S
R:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cK
	bp = m.G1
	Fn265(m, b+184, bp+43391, 13, b+640)
	a = m.M
	g = b + 176
	goto c
T:
	bv = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+216)) = uint16(bv)
	ak = 2
	goto W
af:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+670)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+662)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+654)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+646)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aQ
	bu = m.G1
	Fn265(m, b+224, bu+52495, 8, b+496)
	a = m.M
	g = b + 216
	goto c
U:
	Fn310(m, b+496, J)
	a = m.M
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if br != 0 {
		goto af
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+497)))
	K = bs
	goto V
X:
	bB = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+256)) = uint16(bB)
	al = 2
	goto aa
ag:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+670)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+662)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+654)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+646)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aU
	bA = m.G1
	Fn265(m, b+264, bA+53573, 7, b+496)
	a = m.M
	g = b + 256
	goto c
Y:
	Fn310(m, b+496, L)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+496)))
	if bx != 0 {
		goto ag
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+497)))
	N = by
	goto Z
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = 0
	e = m.Env.PyUnicode_AsUTF8AndSize(m, bC, b+480)
	a = m.M
	if e != 0 {
		goto ah
	}
	Fn239(m, b+504)
	a = m.M
	cL = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+652)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(b)+660)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = cN
	bD = *(*int32)(unsafe.Add(a, uint32(b)+532))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = bE
ai:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+650))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+642))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+658))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+666))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cX
	y = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+406)) = y
	Y = *(*int64)(unsafe.Add(a, uint32(b)+382))
	*(*int64)(unsafe.Add(a, uint32(b)+342)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+390))
	*(*int64)(unsafe.Add(a, uint32(b)+350)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+398))
	*(*int64)(unsafe.Add(a, uint32(b)+358)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+366)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+326)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+318)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+310)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+302)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	goto k
aj:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+641)))
	at = b2
	goto ac
ah:
	q = b + 640
	am = *(*int32)(unsafe.Add(a, uint32(b)+480))
	bF = m.G0
	f = bF - 16
	m.G0 = f
	switch am + -5 {
	case 0:
		goto ak
	case 1:
		goto al
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	bO = m.G2
	ao = 8
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(bO+ao)<<32 | base.I64_extend_i32_u(f)
	bP = m.G1
	Fn973(m, b+648, bP+29916, f+ao)
	a = m.M
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bQ)
e:
	m.G0 = f + 16
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+640)))
	if bS != 1 {
		goto aj
	}
	cO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = 4294967296
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bT + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = b + 468
	bU = Fn435(m, b+496, b+480)
	a = m.M
	if bU != 0 {
		goto G
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bV
	cS = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cS
	r = m.Env.Malloc(m, int32(12))
	a = m.M
	if r == 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+464))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bW
	cT = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(r))) = cT
	bX = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if bX == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+520))
	O = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if O == 0 {
		goto am
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if ap == 0 {
		goto an
	}
	m.T0[ap].(func(*base.Module, int32))(m, O)
	a = m.M
an:
	bY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bY == 0 {
		goto a
	}
	m.Env.Free(m, O)
	a = m.M
a:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+676)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+648)) = uint8(as)
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = b1 + 493504
	goto ai
ao:
	bR = 512
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bR)
	goto e
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	an = e + 4
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bJ^1651666790|(bK^25705) != 0 {
		goto ap
	}
	bL = 256
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bL)
	goto e
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if bG^1869376609|(bH^119) != 0 {
		goto q
	}
	bI = 0
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bI)
	goto e
ap:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if bM^1869506409|(bN^25970) == 0 {
		goto ao
	}
	goto q
am:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[0])))
	if !(0 < b0) {
		Fn224(m, h)
		a = m.M
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
ad:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+500))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = cZ
	goto n
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+508))
	P = *(*int32)(unsafe.Add(a, uint32(b)+504))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = P + b4*72
	Fn1868(m, b+376|4, b+640)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	goto m
I:
	aw = m.G1
	Fn217(m, aw+205296, 125, aw+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aA = 16
	goto y
z:
	ch = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = ch
	goto A
B:
	da = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = db
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+632)) = uint8(t)
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a1
	co = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+678)) = uint8(co)
	*(*uint8)(unsafe.Add(a, uint32(b)+677)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+676)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a1
	*(*uint8)(unsafe.Add(a, uint32(b)+658)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b)+657)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(b)+656)) = uint8(ci)
	cp = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+655)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(b)+654)) = uint8(ad)
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+653)) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(b)+652)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = b + 496
	Fn1871(m, b+416, cj+8, b+296, b+640)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+668))
	v = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if v == t {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	if u == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+496))
	if cr == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+508))
	if U == 0 {
		goto h
	}
	aG = U << 3
	if aG+U == -17 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+504))
	m.Env.Free(m, cs-aG+-8)
	a = m.M
h:
	Fn1267(m, b+296)
	a = m.M
	goto C
D:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
u:
	aK = m.G1
	cC = m.G0
	j = cC - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(j))) = aK + 205095
	cD = m.G2
	aL = 8
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(cD+aL)<<32 | base.I64_extend_i32_u(j)
	cE = m.G1
	Fn217(m, cE+3861, j+aL, aK+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cA = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cB = *(*int32)(unsafe.Add(a, uint32(n+12)))
	Fn190(m, w, cA, cB)
	a = m.M
	X = 0
	goto j
}
func Fn1872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, b, bu, C, aq, bv, bw, bx, by, bz, D, c, ar, E, bA, bB int32
	var bC, F, bD, bE, G, H, I, as, at, bF, au, t, o, bG, bH, bI int32
	var bJ, av, bK, aw, bL, bM, J, K, L, ax, ay, p, az, N, bN, O int32
	var aA, bO, aB, bP, bQ, P, Q, R, aC, aD, aE, aF, S, bR, bS, bT int32
	var T, bU, bV, U, V, W, aG, aH, bW, aI, X, bX, bY, bZ, Y, b0 int32
	var b1, Z, aa, ab, aJ, aK, b2, aL, b3, u, ac, aM, b4, b5, b6, b7 int32
	var h, ad, b8, j, b9, ca, v, aN, cb, k, cc, cd, ce, cf, aO, cg int32
	var ch, ci, cj, ck, aP, cl, cm, cn, co, cp, cq, cr, w, cs, ct, l int32
	var ae, aQ, cu, cv, cw, aR, aS, aT, cx, x, aU, cy, aV, cz, cA, af int32
	var cB, aW, y, z, aX, aY, aZ, a0, cC, ag, a1, cD, a2, ah, a3, cE int32
	var cF, a4, cG, A, a5, a6, cH, cI, ai, cJ, a7, aj, a8, a9, cK, i int32
	var cL, ak, cM, g, ba, bb, cN, cO, cP, cQ, q, r, s, d, f, e int32
	var bc, cR, n, cS, bd, cT, cU, cV, be, bf, cW int32
	var al, cX, bg, bh, bi, bj, cY, cZ, c0, c1, bk, bl, bm, bn, bo, bp int64
	var bq, br, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, B, am, an, ao, ap, bs int64
	bt = m.G0
	b = bt - 752
	m.G0 = b
	bu = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[0])))
	if C <= -1 {
		goto p
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[0]))) = C + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[1]))))
	if bv == 0 {
		goto q
	}
	Fn186(m)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	bw = m.G1
	Fn249(m, b+560, bw+498196, l1, l2, l3, b, 7)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(b)+560))
	if cX != 1 {
		goto r
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+592))
	by = *(*int32)(unsafe.Add(a, uint32(b)+588))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+584))
	d = bx
	f = bz
	e = by
a:
	if f != 1 {
		goto s
	}
	if e != 0 {
		goto t
	}
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
u:
	be = 0
v:
	bf = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[0]))) = cW + -1
	m.G0 = b + 752
	return be
d:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = q
	f = r
	e = s
	goto a
b:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = cO
	f = cQ
	e = cP
	goto a
w:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ak = m.G1
	cM = m.G0
	g = cM - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = ak + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 751
	ba = m.G2
	bs = 32
	bb = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(ba+28)<<(uint(bs)%64) | base.I64_extend_i32_u(g+bb)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(ba+bb)<<(uint(bs)%64) | base.I64_extend_i32_u(g)
	cN = m.G1
	Fn217(m, cN+3518, g+16, ak+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a9 = m.G1
	cK = m.G0
	i = cK - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a9 + 202213
	cL = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+28)) = uint16(cL)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = a9 + 523636
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 12
	Fn2771(m, i+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cI = m.G0
	ai = cI - 16
	m.G0 = ai
	if C != -1 {
		goto z
	}
	cJ = m.G2
	a7 = 8
	aj = m.G1
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = base.I64_extend_i32_u(cJ+a7)<<32 | base.I64_extend_i32_u(aj+525684)
	Fn217(m, aj+3861, ai+a7, aj+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == D {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
A:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == 0 {
		goto B
	}
	bA = m.G15
	if E != bA {
		goto C
	}
	F = 2
D:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(b)+81)) = uint8(F)
	au = F
E:
	t = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == t {
		p = t
		goto f
	}
	bG = m.G15
	if o == bG {
		p = 0
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+87)))
	if bI&16 != 0 {
		goto F
	}
	bJ = m.G6
	av = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < av {
		goto G
	}
	bK = m.G6
	*(*int32)(unsafe.Add(a, uint32(bK))) = av + 1
G:
	aw = b + 560
	bL = m.G6
	Fn274(m, aw, o, bL)
	a = m.M
	bM = m.G1
	Fn265(m, b+128, bM+53555, 5, aw)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+152))
	K = *(*int32)(unsafe.Add(a, uint32(b)+148))
	L = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = J
		f = L
		e = K
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		q = J
		r = L
		s = K
		goto d
	}
	d = J
	f = L
	e = K
	goto a
B:
	bF = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(bF)
	au = 2
	goto E
H:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+734)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+726)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bj
	bE = m.G1
	Fn265(m, b+88, bE+53549, 6, b+560)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		d = G
		f = I
		e = H
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		d = G
		f = I
		e = H
		goto a
	}
	q = G
	r = I
	s = H
	goto d
C:
	Fn310(m, b+560, E)
	a = m.M
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if bB != 0 {
		goto H
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	F = bC
	goto D
f:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N == az {
		O = t
		goto k
	}
	bN = m.G15
	if N == bN {
		O = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	O = b + 36
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aA == 0 {
		goto I
	}
	Fn1257(m, b+560, aA)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if bO != 0 {
		goto J
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(aB)
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(bP)
	aF = aB
K:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if S == 0 {
		goto L
	}
	bR = m.G15
	if S != bR {
		goto M
	}
	T = 2
N:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(b)+201)) = uint8(T)
	aI = T
O:
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X == 0 {
		goto P
	}
	bX = m.G15
	if X != bX {
		goto Q
	}
	Y = 2
R:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+240)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint32(b)+241)) = uint8(Y)
	aL = Y
S:
	Fn1873(m, b+448, c)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if b3 == -1 {
		goto T
	}
	u = b + 488 | 4
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn1865(m, b+488, ac, 2, b+448, b+560, b4, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b6
	c2 = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = c4
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	p = b + 32
	goto f
I:
	aE = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+160)) = uint16(aE)
	aF = aE
	goto K
J:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c1
	bQ = m.G1
	Fn265(m, b+168, bQ+43391, 13, b+704)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+188))
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = P
		f = R
		e = Q
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		q = P
		r = R
		s = Q
		goto d
	}
	d = P
	f = R
	e = Q
	goto a
L:
	bW = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(bW)
	aI = 2
	goto O
V:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+734)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+726)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bn
	bV = m.G1
	Fn265(m, b+208, bV+52495, 8, b+560)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+232))
	V = *(*int32)(unsafe.Add(a, uint32(b)+228))
	W = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		d = U
		f = W
		e = V
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH == 0 {
		q = U
		r = W
		s = V
		goto d
	}
	d = U
	f = W
	e = V
	goto a
M:
	Fn310(m, b+560, S)
	a = m.M
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if bS != 0 {
		goto V
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	T = bT
	goto N
P:
	b2 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(b2)
	aL = 2
	goto S
W:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+734)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+726)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+718)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+710)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = br
	b1 = m.G1
	Fn265(m, b+248, b1+53573, 7, b+560)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		d = Z
		f = ab
		e = aa
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK == 0 {
		q = Z
		r = ab
		s = aa
		goto d
	}
	d = Z
	f = ab
	e = aa
	goto a
Q:
	Fn310(m, b+560, X)
	a = m.M
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if bY != 0 {
		goto W
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+561)))
	Y = bZ
	goto R
T:
	h = *(*int32)(unsafe.Add(a, uint32(b)+456))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h
	ad = *(*int32)(unsafe.Add(a, uint32(b)+452))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ad
	if p == 0 {
		aV = 255
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = 0
	j = m.Env.PyUnicode_AsUTF8AndSize(m, b8, b+544)
	a = m.M
	if j != 0 {
		goto X
	}
	Fn239(m, b+568)
	a = m.M
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+572))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+580))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+588))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = c7
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+596))
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(b)+568))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = ca
Y:
	de = *(*int64)(unsafe.Add(a, uint32(b)+714))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+706))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+722))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+730))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dh
	B = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+398)) = B
	am = *(*int64)(unsafe.Add(a, uint32(b)+374))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+382))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+390))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+322)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+314)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+306)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+298)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad != 0 {
		goto Z
	}
	if 1073741823 < x {
		goto b
	}
	aU = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto b
	}
aa:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
m:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad != 0 {
		goto ab
	}
	if 1073741823 < A {
		goto e
	}
	a5 = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 == 0 {
		goto n
	}
e:
	if a2 != -1 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	be = cH
	goto v
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	goto m
Z:
	if 1073741823 < x {
		goto b
	}
	a4 = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto b
	}
	goto aa
l:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+696)) = uint8(af)
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ap
	cB = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+742)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(b)+741)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+733)) = ap
	*(*uint8)(unsafe.Add(a, uint32(b)+722)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(b)+721)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(b)+720)) = uint8(cA)
	aW = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+719)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(b)+718)) = uint8(au)
	*(*uint8)(unsafe.Add(a, uint32(b)+717)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(b)+716)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = b + 560
	Fn1874(m, b+408, cz+8, b+284, b+704)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+732))
	z = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if z == af {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	if y == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if cC == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if ag == 0 {
		goto i
	}
	a1 = ag << 3
	if a1+ag == -17 {
		goto i
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+568))
	m.Env.Free(m, cD-a1+-8)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if a2 == -1 {
		goto ac
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+73)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+74)))
	Fn1865(m, b+48, ah, 2, b+408, b+560, cE, cF)
	a = m.M
	goto m
ae:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+705)))
	aV = cy
	goto l
X:
	v = b + 704
	aN = *(*int32)(unsafe.Add(a, uint32(b)+544))
	cb = m.G0
	k = cb - 16
	m.G0 = k
	switch aN + -5 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	ck = m.G2
	aP = 8
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(ck+aP)<<32 | base.I64_extend_i32_u(k)
	cl = m.G1
	Fn973(m, b+712, cl+29916, k+aP)
	a = m.M
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cm)
j:
	m.G0 = k + 16
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+704)))
	if co != 1 {
		goto ae
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+532)) = 4294967296
	cp = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = cp + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = b + 532
	cq = Fn435(m, b+560, b+544)
	a = m.M
	if cq != 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cr
	dc = *(*int64)(unsafe.Add(a, uint32(b)+532))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dc
	w = m.Env.Malloc(m, int32(12))
	a = m.M
	if w == 0 {
		goto w
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+528))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cs
	dd = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(w))) = dd
	ct = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if ct == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+584))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if ae == 0 {
		goto ah
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ == 0 {
		goto ai
	}
	m.T0[aQ].(func(*base.Module, int32))(m, ae)
	a = m.M
ai:
	cu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cu == 0 {
		goto c
	}
	m.Env.Free(m, ae)
	a = m.M
c:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+740)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+712)) = uint8(aT)
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = cx + 493504
	goto Y
aj:
	cn = 512
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(cn)
	goto j
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	aO = j + 4
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if cf^1651666790|(cg^25705) != 0 {
		goto ak
	}
	ch = 256
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ch)
	goto j
af:
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(j+4))))
	if cc^1869376609|(cd^119) != 0 {
		goto o
	}
	ce = 0
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ce)
	goto j
ak:
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if ci^1869506409|(cj^25970) == 0 {
		goto aj
	}
	goto o
ah:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[0])))
	if !(0 < cw) {
		Fn224(m, l)
		a = m.M
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
n:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto e
ab:
	if 1073741823 < A {
		goto e
	}
	a6 = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto e
	}
	goto n
z:
	a8 = m.G1
	Fn217(m, a8+205296, 125, a8+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cU = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Fn190(m, e, cU, cV)
	a = m.M
	goto u
s:
	bc = m.G1
	cR = m.G0
	n = cR - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(n))) = bc + 205095
	cS = m.G2
	bd = 8
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(cS+bd)<<32 | base.I64_extend_i32_u(n)
	cT = m.G1
	Fn217(m, cT+3861, n+bd, bc+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2238(m *base.Module, l0 int32) int32 {
	a := m.M
	var a4, b, a5, E, V, a6, F, W, X, p, q, r, Y, s, Z, a7 int32
	var j, aa, a8, a9, ab, ba, bb, ac, bc, bd, be, bf, bg, bh, bi, t int32
	var ad, ae, bj, af, u, ag, bk, bl, ah, ai, aj, ak, bm, bn, al, bo int32
	var bp, am, bq, br, v, bs, bt, k, an, w, bu, bv, bw, x, ao, bx int32
	var by, G, ap, d, bz, aq, H, y, ar, bA, I, as, e, bB, at, J int32
	var bC, bD, z, A, au, av, aw, ax, ay, bE, bF, bG, bH, K, bI, az int32
	var L, aA, N, bJ, f, aB, aC, bK, aD, bL, bM, bN, bO, aE, c, O int32
	var n, aF, aG, bP, bQ, bR, bS, B, aH, bT, bU, P, aI, g, aJ, bV int32
	var aK, Q, C, aL, bW, R, aM, h, aN, bX, aO, S, aP, aQ, aR, bY int32
	var o, aS, aT, i, aU, aV, bZ, b0, aW, aX, aY, T, b1, b2, b3, b4 int32
	var U, D, aZ, b5, l, b6, a0, b7, b8, b9, a1, a2, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int64
	var cr, cs, ct, cu, cv, a3, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	a4 = m.G0
	b = a4 - 208
	m.G0 = b
	a5 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[0])))
	if E <= -1 {
		goto o
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[0]))) = E + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[1]))))
	if a6 == 0 {
		goto p
	}
	Fn186(m)
	a = m.M
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if F != 0 {
		goto q
	}
	W = -1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = W
	if F != 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < X {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = X + 1
t:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+237)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+236)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if a7 != 0 {
		goto u
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if uint32(a8) <= uint32(j) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = j + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if Y == 0 {
		goto w
	}
	if uint32(r) <= uint32(j) {
		goto x
	}
w:
	ab = a9 + j<<4
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ba == 2 {
		goto y
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if bb != 0 {
		goto z
	}
	ac = 0
A:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+213)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+212)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+215)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+211)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+216)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+210)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+214)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if t == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ad + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	*(*uint8)(unsafe.Add(a, uint32(b)+106)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(b)+105)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(b)+103)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(b)+102)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+124)) = uint16(ae)
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if bj != 0 {
		goto B
	}
	af = ae
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	u = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if u == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	*(*uint8)(unsafe.Add(a, uint32(b)+126)) = uint8(bk)
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	Fn1871(m, b+160, bl+8, ab, b+88)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ah == -1 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	aj = l0 + 209
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	ak = l0 + 208
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0 + 176
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 207
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	al = m.Env.PyUnicode_FromStringAndSize(m, bm, bn)
	a = m.M
	if al == ai {
		goto E
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	Fn1865(m, b+56, al, 0, b+160, b+128, bo, bp)
	a = m.M
F:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+126)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+217)) = uint8(bD)
	cn = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = cn
	z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
c:
	if z == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
d:
	if ah == -1 {
		goto G
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	i = ay
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aU {
		T = i
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	if aV != 0 {
		T = i
		goto i
	}
	aY = i
H:
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	T = aY
i:
	if T != 0 {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = b1
I:
	a2 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[0]))) = ca + -1
	m.G0 = b + 208
	return a1
j:
	a1 = 0
	goto I
J:
	b8 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	b9 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	Fn190(m, U, b8, b9)
	a = m.M
	goto j
K:
	aZ = m.G1
	b5 = m.G0
	l = b5 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ + 205095
	b6 = m.G2
	a0 = 8
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(b6+a0)<<32 | base.I64_extend_i32_u(l)
	b7 = m.G1
	Fn217(m, b7+3861, l+a0, aZ+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if U != 0 {
		goto J
	}
	m.Env.PyErr_SetRaisedException(m, D)
	a = m.M
	goto j
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b2 != 1 {
		goto K
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = b4
	D = b3
	goto k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	if aX != 0 {
		goto e
	}
	aY = 1
	goto H
L:
	b0 = m.G1
	Fn167(m, b0+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bZ = m.G1
	Fn167(m, bZ+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if O == 0 {
		goto R
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	cw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
m:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	i = aE
	goto b
E:
	bO = m.G1
	Fn167(m, bO+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bN = m.G1
	Fn167(m, bN+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bM = m.G1
	Fn167(m, bM+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn194(m, 1, 9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aD + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = bL
	O = w
	n = aD
	goto f
Z:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	N = m.G1
	bJ = m.G0
	f = bJ - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 461777
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N + 526060
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 207
	aB = m.G2
	a3 = 32
	aC = 8
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = base.I64_extend_i32_u(aB+28)<<(uint(a3)%64) | base.I64_extend_i32_u(f+aC)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = base.I64_extend_i32_u(aB+aC)<<(uint(a3)%64) | base.I64_extend_i32_u(f)
	bK = m.G1
	Fn217(m, bK+3518, f+16, N+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = m.G0
	K = bH - 16
	m.G0 = K
	if E != -1 {
		goto ab
	}
	bI = m.G2
	az = 8
	L = m.G1
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = base.I64_extend_i32_u(bI+az)<<32 | base.I64_extend_i32_u(L+525684)
	Fn217(m, L+3861, K+az, L+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = F
	goto r
G:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG
	goto m
y:
	Fn2185(m, b+160, ab)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bE != 1 {
		goto ac
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto a
D:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bC
	goto F
x:
	y = m.Env.Malloc(m, int32(9))
	a = m.M
	if y == 0 {
		goto U
	}
	ar = m.G1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(bA)
	ck = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(y))) = ck
	I = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
	if as <= -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	Fn2182(m, b+88, b+160)
	a = m.M
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto T
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(e))) = cm
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	bB = m.G1
	at = m.Env.PyUnicode_FromStringAndSize(m, bB+40707, int32(17))
	a = m.M
	if at == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	J = 1
	Fn1865(m, b+16, at, 0, b+160, b+88, q&J, p&J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	goto a
v:
	if Z == 0 {
		goto ad
	}
	if uint32(j) < uint32(s) {
		goto ae
	}
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	goto b
u:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
af:
	Fn297(m, b+160, k)
	a = m.M
	w = 0
	bu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	switch bu {
	case 0:
		goto Y
	default:
	case 2:
		c = w
		O = w
		n = 0
		goto f
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cg
	bv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c = w
	O = 1
	n = bw
	goto f
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = am + 526436
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 88
	bq = Fn436(m, b+160, am+206342, 16)
	a = m.M
	if bq != 0 {
		goto aa
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	cc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cc
	v = m.Env.Malloc(m, int32(12))
	a = m.M
	if v == 0 {
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bs
	cd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(v))) = cd
	bt = m.G1
	U = v
	D = bt + 526028
	goto k
z:
	ac = l0 + 196
	goto A
B:
	af = l0 + 204
	goto C
ae:
	x = m.Env.Malloc(m, int32(9))
	a = m.M
	if x == 0 {
		goto X
	}
	ao = m.G1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(bx)
	ch = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(x))) = ch
	by = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
	if ap <= -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	Fn2182(m, b+88, b+160)
	a = m.M
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto W
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d))) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = by
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 40802189337
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	bz = m.G1
	aq = m.Env.PyUnicode_FromStringAndSize(m, bz+40707, int32(17))
	a = m.M
	if aq == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	H = 1
	Fn1865(m, b+16, aq, 0, b+160, b+88, q&H, p&H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	goto a
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	goto m
ab:
	aA = m.G1
	Fn217(m, aA+205296, 125, aA+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if c == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	if Y == 0 {
		goto ah
	}
	if uint32(r) <= uint32(n) {
		goto ai
	}
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bQ == 2 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(n)
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	Fn2239(m, b+160, l0+24, b+48, b+88)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bR == 0 {
		goto ak
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC
	o = 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		i = o
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		i = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = o
	goto b
ak:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	o = 0
	goto al
aj:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	i = aR
	goto b
ai:
	C = m.Env.Malloc(m, int32(9))
	a = m.M
	if C == 0 {
		goto N
	}
	aL = m.G1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(bW)
	cE = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(C))) = cE
	R = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 1
am:
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto M
	}
	aN = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = r
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = 9
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 9
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 2147483674
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	bX = m.G1
	aO = m.Env.PyUnicode_FromStringAndSize(m, bX+40707, int32(17))
	a = m.M
	if aO == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	S = 1
	Fn1865(m, b+16, aO, 0, b+160, b+88, q&S, p&S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ag:
	if Z == 0 {
		goto an
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	if uint32(bS) < uint32(s) {
		goto ao
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	i = 0
	goto b
ao:
	B = m.Env.Malloc(m, int32(9))
	a = m.M
	if B == 0 {
		goto Q
	}
	aH = m.G1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(bT)
	cD = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(B))) = cD
	bU = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aI + 1
ap:
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == 0 {
		goto P
	}
	aJ = -1
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bU
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 40802189337
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4294967296
	bV = m.G1
	aK = m.Env.PyUnicode_FromStringAndSize(m, bV+40707, int32(17))
	a = m.M
	if aK == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = -1
	Q = 1
	Fn1865(m, b+16, aK, 0, b+160, b+88, q&Q, p&Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	goto a
}
func Fn2350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bB, b, aq, bC, bD, bE, ac, ar, bF, bG, as, u, bH, bI, ad, at int32
	var au, bJ, bK, bL, av, v, bM, bN, ae, bO, H, O, bP, aw, ax, ay int32
	var f, P, af, I, az, bQ, bR, ag, Q, aA, aB, ah, aC, bS, aD, bT int32
	var bU, aE, w, bV, bW, bX, aF, ai, aG, bY, bZ, b0, aH, x, b1, b2 int32
	var aI, b3, aJ, b4, E, aK, aL, R, b5, aj, aM, b6, aN, aO, S, b7 int32
	var b8, b9, ca, cb, T, aP, cc, aQ, c, cd, ce, J, aR, cf, U, y int32
	var V, aS, cg, K, W, ch, ci, cj, ck, cl, aT, cm, aU, d, cn, aV int32
	var aW, co, cp, ak, aX, cq, cr, cs, aY, z, ct, cu, cv, G, al, aZ int32
	var cw, cx, cy, a0, a1, a2, cz, cA, a3, A, cB, cC, am, cD, g, a4 int32
	var a5, cE, cF, a6, a7, cG, X, a8, a9, F, ba, bb, Y, cH, an, bc int32
	var cI, bd, be, Z, cJ, cK, cL, cM, cN, cO, cP, bf, B, cQ, cR, aa int32
	var bg, cS, bh, e, cT, ab, ao, cU, h, bi, bj, cV, L, bk, bl, r int32
	var bm, bn int32
	var bo, bp, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, bq, c6, c7, c8 int64
	var c9, da, br, s, i, j, k, l, n, o, p, C, q, t, D, bs int64
	var ap, bt, N, db, bu, bv, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, bw, bx int64
	var dA, dB, dC, dD, by, bz, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, bA int64
	bB = m.G0
	b = bB - 208
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq == 2 {
		goto e
	}
	Fn2347(m, b+120, l2, l3)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bC != -1 {
		goto s
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if bD != 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bE == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(ac) < uint32(ar) {
		au = ac
		goto i
	}
	bF = m.G1
	bG = m.G0
	as = 32
	u = bG - as
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ac
	bH = m.G2
	bo = base.I64_extend_i32_u(bH+as) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = bo | base.I64_extend_i32_u(u+8)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = bo | base.I64_extend_i32_u(u+12)
	bI = m.G1
	Fn217(m, bI+1375, u+16, bF+492528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 208
	return
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ae == 0 {
		goto f
	}
	Fn2346(m, b+120, l2, l3)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bO != -1 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+132))
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if bP == 2 {
		goto v
	}
	if O < 0 {
		goto w
	}
	aw = 2
x:
	switch aw {
	case 0, 1:
		goto d
	case 2:
		goto y
	default:
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
d:
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto z
	}
	if l3 == 0 {
		af = 1
		goto j
	}
	P = m.Env.Malloc(m, l3)
	a = m.M
	if P == 0 {
		goto A
	}
	if l3 == 0 {
		af = P
		goto j
	}
	base.MemoryCopy(m, P, l2, l3)
	af = P
j:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = -1
	I = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	Fn1259(m, b)
	a = m.M
f:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bX == 0 {
		goto k
	}
	aF = Fn2219(m, l1+64, l2, l3)
	a = m.M
	if aF == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aG) <= uint32(ai) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bY + ai<<2
	goto a
C:
	bK = m.G1
	bL = m.G0
	av = 32
	v = bL - av
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ad
	bM = m.G2
	bp = base.I64_extend_i32_u(bM+av) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bp | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bp | base.I64_extend_i32_u(v+12)
	bN = m.G1
	Fn217(m, bN+1375, v+16, bK+492544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn1259(m, b+120)
	a = m.M
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bJ + au<<2
	goto a
t:
	if aq&1 == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(at) <= uint32(ad) {
		goto C
	}
	au = ad
	goto i
l:
	Fn2218(m, b+120, b+8)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if az == -1 {
		goto D
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c8
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	goto a
A:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c5
	bq = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	if base.I32_wrap_i64(bq) == -1 {
		goto l
	}
	Fn1259(m, b)
	a = m.M
	goto f
v:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto l
y:
	if O == 0 {
		goto d
	}
	m.Env.Free(m, H)
	a = m.M
	goto d
w:
	aw = O ^ -2147483648
	goto x
D:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if bR == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	da = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	br = *(*int64)(unsafe.Add(a, uint32(b)+128))
	s = da ^ br
	i = 56
	j = 65280
	k = 40
	l = 16711680
	n = 24
	o = 4278190080
	p = 8
	C = (s<<(uint(i)%64) | s&j<<(uint(k)%64) | (s&l<<(uint(n)%64) | s&o<<(uint(p)%64)) | (int64(uint64(s)>>(uint(p)%64))&o | int64(uint64(s)>>(uint(n)%64))&l | (int64(uint64(s)>>(uint(k)%64))&j | int64(uint64(s)>>(uint(i)%64))))) * -6364136223846793006
	q = C<<(uint(i)%64) | C&j<<(uint(k)%64) | (C&l<<(uint(n)%64) | C&o<<(uint(p)%64)) | (int64(uint64(C)>>(uint(p)%64))&o | int64(uint64(C)>>(uint(n)%64))&l | (int64(uint64(C)>>(uint(k)%64))&j | int64(uint64(C)>>(uint(i)%64)))) ^ s*3278503208170049880
	t = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	D = (q<<(uint(i)%64) | q&j<<(uint(k)%64) | (q&l<<(uint(n)%64) | q&o<<(uint(p)%64)) | (int64(uint64(q)>>(uint(p)%64))&o | int64(uint64(q)>>(uint(n)%64))&l | (int64(uint64(q)>>(uint(k)%64))&j | int64(uint64(q)>>(uint(i)%64))))) * (t ^ -1)
	bs = base.I64_rotl(D<<(uint(i)%64)|D&j<<(uint(k)%64)|(D&l<<(uint(n)%64)|D&o<<(uint(p)%64))|(int64(uint64(D)>>(uint(p)%64))&o|int64(uint64(D)>>(uint(n)%64))&l|(int64(uint64(D)>>(uint(k)%64))&j|int64(uint64(D)>>(uint(i)%64))))^q*(t<<(uint(i)%64)|t&j<<(uint(k)%64)|(t&l<<(uint(n)%64)|t&o<<(uint(p)%64))|(int64(uint64(t)>>(uint(p)%64))&o|int64(uint64(t)>>(uint(n)%64))&l|(int64(uint64(t)>>(uint(k)%64))&j|int64(uint64(t)>>(uint(i)%64))))), q)
	Q = ag & base.I32_wrap_i64(bs)
	aA = 0
E:
	ap = *(*int64)(unsafe.Add(a, uint32(ae+Q)))
	bt = ap ^ int64(uint64(bs)>>25)&127*72340172838076673
	N = (bt ^ -1) & (bt + -72340172838076673) & -9187201950435737472
F:
	if N == 0 {
		goto G
	}
	aB = ae - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(N)))>>3)+Q)&ag<<4
	db = *(*int64)(unsafe.Add(a, uint32(aB+-16)))
	if br != db {
		N = (N + -1) & N
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aB+-8)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aC) <= uint32(ah) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bS + ah<<2
	goto a
I:
	bT = m.G1
	bU = m.G0
	aE = 32
	w = bU - aE
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ah
	bV = m.G2
	bu = base.I64_extend_i32_u(bV+aE) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bu | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bu | base.I64_extend_i32_u(w+12)
	bW = m.G1
	Fn217(m, bW+1375, w+16, bT+492560)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto I
G:
	if ap&(ap<<1)&-9187201950435737472 != 0 {
		goto f
	}
	aD = aA + 8
	Q = (Q + aD) & ag
	aA = aD
	goto E
k:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if aI != 0 {
		goto J
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if b3 == -1 {
		goto K
	}
	aJ = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if aJ != 0 {
		J = aJ
		goto m
	}
	b4 = m.G1
	Fn167(m, b4+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bZ = m.G1
	b0 = m.G0
	aH = 32
	x = b0 - aH
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ai
	b1 = m.G2
	bv = base.I64_extend_i32_u(b1+aH) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = bv | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = bv | base.I64_extend_i32_u(x+12)
	b2 = m.G1
	Fn217(m, b2+1375, x+16, bZ+492576)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bl
	if bl != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
n:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	bb = m.Env.PyDict_GetItemRef(m, a9, F, b+120)
	a = m.M
	if bb < ba {
		goto L
	}
	if bb == 0 {
		L = F
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn481(m, b+120, Y)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cH == 1 {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(bc) <= uint32(an) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cI + an<<2
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		r = F
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = be
	if be != 0 {
		r = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	r = F
	goto b
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if a8 == 0 {
		L = X
		goto g
	}
	a9 = a8
	F = X
	goto n
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if a6 == 0 {
		goto O
	}
	a7 = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if a7 != 0 {
		a9 = a6
		F = a7
		goto n
	}
	cG = m.G1
	Fn167(m, cG+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cF = m.G1
	Fn167(m, cF+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dD
	am = m.G1
	cD = m.G0
	g = cD - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 475794
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = am + 492608
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 88
	a4 = m.G2
	by = 32
	a5 = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(a4+28)<<(uint(by)%64) | base.I64_extend_i32_u(g+a5)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(a4+a5)<<(uint(by)%64) | base.I64_extend_i32_u(g)
	cE = m.G1
	Fn217(m, cE+3518, g+16, am+492624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cz = m.G1
	cA = m.G0
	a3 = 32
	A = cA - a3
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aj
	cB = m.G2
	bx = base.I64_extend_i32_u(cB+a3) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bx | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bx | base.I64_extend_i32_u(A+12)
	cC = m.G1
	Fn217(m, cC+1375, A+16, cz+492592)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if aR == 0 {
		X = J
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	U = b + 48
	y = b + 128
	V = cf
	aS = aR << 3
S:
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	K = m.Env.PyObject_RichCompare(m, cg, J, int32(2))
	a = m.M
	if K != 0 {
		goto T
	}
	W = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if W == 0 {
		goto U
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[11])))
	if cj == 2 {
		goto V
	}
	Fn187(m, b+207)
	a = m.M
V:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[12])))
	if ci == cl {
		goto W
	}
	aT = 0
	cm = m.G0
	aU = 48
	d = cm - aU
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aT)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(aT)
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cn)
	Fn3039(m, d+36, d+47)
	a = m.M
	do = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = dr
	m.G0 = d + aU
	ds = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dv
X:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(U))) = dz
Y:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cv == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if al == 0 {
		goto Z
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aZ == 0 {
		goto aa
	}
	m.T0[aZ].(func(*base.Module, int32))(m, al)
	a = m.M
aa:
	cw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cw == 0 {
		goto c
	}
	m.Env.Free(m, al)
	a = m.M
c:
	a2 = aS + -8
	if a2 == 0 {
		X = J
		goto h
	}
	V = V + 8
	aS = a2
	goto S
J:
	E = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if E == 0 {
		goto P
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = m.Env.PyDict_GetItemRef(m, aI, E, b+84)
	a = m.M
	if aL < aK {
		goto ab
	}
	if aL == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn481(m, b+120, R)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b5 == 1 {
		goto Q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aM) <= uint32(aj) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b6 + aj<<2
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aN {
		r = E
		goto b
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aO
	if aO != 0 {
		r = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	r = E
	goto b
o:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if ce == -1 {
		X = E
		goto h
	}
	J = E
	goto m
ab:
	S = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if S == 0 {
		goto ac
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	if b9 == 2 {
		goto ad
	}
	Fn187(m, b+207)
	a = m.M
ad:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[12])))
	if b8 != cb {
		goto ae
	}
	Fn193(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Fn609(m, b+40)
	a = m.M
	goto o
ae:
	T = b + 128
	aP = 0
	cc = m.G0
	aQ = 48
	c = cc - aQ
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(aP)
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cd)
	Fn3039(m, c+36, c+47)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = de
	df = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(T))) = df
	m.G0 = c + aQ
	dg = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dj
	goto p
ac:
	Fn189(m, b+88)
	a = m.M
	goto p
W:
	Fn193(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn602(m, b+40, K)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if co != 0 {
		goto Y
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if cp == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if uint32(aX) <= uint32(ak) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cq + ak<<2
	r = J
	goto b
U:
	Fn189(m, b+88)
	a = m.M
	goto X
af:
	cr = m.G1
	cs = m.G0
	aY = 32
	z = cs - aY
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ak
	ct = m.G2
	bw = base.I64_extend_i32_u(ct+aY) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = bw | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = bw | base.I64_extend_i32_u(z+12)
	cu = m.G1
	Fn217(m, cu+1375, z+16, cr+492640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[0])))
	if !(0 < cy) {
		Fn224(m, G)
		a = m.M
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
O:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	goto a
M:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dP
	ao = m.G1
	cU = m.G0
	h = cU - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(h))) = ao + 475794
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ao + 492608
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 88
	bi = m.G2
	bA = 32
	bj = 8
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = base.I64_extend_i32_u(bi+28)<<(uint(bA)%64) | base.I64_extend_i32_u(h+bj)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(bi+bj)<<(uint(bA)%64) | base.I64_extend_i32_u(h)
	cV = m.G1
	Fn217(m, cV+3518, h+16, ao+492672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ab = b + 168
	dI = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dL
	Fn609(m, b+40)
	a = m.M
	L = F
	goto g
ag:
	aa = b + 168
	bg = 0
	cS = m.G0
	bh = 48
	e = cS - bh
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(bg)
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cT)
	Fn3039(m, e+36, e+47)
	a = m.M
	dE = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(aa))) = dH
	m.G0 = e + bh
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 1
	goto r
N:
	cO = m.G1
	cP = m.G0
	bf = 32
	B = cP - bf
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = an
	cQ = m.G2
	bz = base.I64_extend_i32_u(cQ+bf) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bz | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = bz | base.I64_extend_i32_u(B+12)
	cR = m.G1
	Fn217(m, cR+1375, B+16, cO+492656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Z = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Z == 0 {
		goto ah
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[11])))
	if cL == 2 {
		goto ai
	}
	Fn187(m, b+207)
	a = m.M
ai:
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[12])))
	if cK != cN {
		goto ag
	}
	Fn193(m, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	Fn189(m, b+168)
	a = m.M
	goto r
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bp, b, e, J, K, n, bq, L, N, O, br, P, Q, R, bs, bt int32
	var l, S, T, U, V, t, W, X, u, bu, bv, bw, r, bx, by, s int32
	var v, bz, p, q, w, Y, Z, aa, bA, bB, bC, ab, ac, bD, bE, bF int32
	var bG, bH, f, ad, ae, bI, x, bJ, g, af, ag, bK, ah, y, ai, aj int32
	var ak, bL, bM, bN, al, am, bO, bP, bQ, bR, bS, h, an, ao, bT, z int32
	var bU, i, ap, aq, bV, ar, A, as, at, au, bW, bX, bY, av, aw, bZ int32
	var b0, b1, b2, b3, j, ax, ay, b4, B, b5, k, az, aA, b6, aB, C int32
	var aC, aD, aE, b7, b8, b9, aF, aG, ca, cb, aH, aI, cc, d, cd, ce int32
	var D, cf, aJ, cg, ch, ci, cj, E, aK, aL, aM, ck, cl, cm, cn, co int32
	var o, aN, aO, aP, cp, cq, aQ, cr int32
	var cs, aR, aS, aT, aU, aV, ct, aW, cu, cv, cw, cx, cy, cz, cA, aX int64
	var cB, cC, c, aY, F, aZ, a0, a1, cD, cE, cF, cG, a2, cH, cI, a3 int64
	var a4, G, a5, a6, a7, cJ, cK, cL, cM, a8, cN, cO, a9, ba, H, bb int64
	var bc, bd, cP, cQ, cR, cS, be, cT, cU, bf, bg, I, bh, bi, bj, cV int64
	var cW, cX, cY, bk, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, bl, bm, bn, bo, dc, dd, de, df int64
	bp = m.G0
	b = bp - 224
	m.G0 = b
	if l2 != 1 {
		goto o
	}
	e = m.Env.Malloc(m, int32(72))
	a = m.M
	if e == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	K = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	cs = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cs
	n = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = K
	U = e
	V = n + 60048
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	t = b + 16 | 4
	W = V
	X = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	cv = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = cw
	u = b + 37
	cx = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = cy
	bu = *(*int32)(unsafe.Add(a, uint32(u)+15))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bu
a:
	m.G0 = b + 224
	return
m:
	cA = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cA
	aX = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	s = base.I32_wrap_i64(aX)
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == -1 {
		goto c
	}
	if s == 2 {
		goto t
	}
	cB = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = cC
u:
	c = *(*int64)(unsafe.Add(a, uint32(b)+172))
	p = *(*int32)(unsafe.Add(a, uint32(b)+168))
	q = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if v == 2 {
		goto d
	}
	aY = int64(uint64(c) >> 48)
	if v&q != 0 {
		goto v
	}
	w = 255
	Y = 3600
	Z = 60
	aa = base.I32_wrap_i64(int64(uint64(c)>>32))&w*Y + base.I32_wrap_i64(aY)&w + base.I32_wrap_i64(int64(uint64(c)>>40))&w*Z
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	ab = bA*Z + bB*Y + bC
	if aa == ab {
		goto w
	}
	ac = base.B2i32(uint32(aa) <= uint32(ab))
x:
	if ac == 0 {
		goto e
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ah == 2 {
		goto f
	}
	a4 = int64(uint64(c) >> 48)
	if q&ah&1 != 0 {
		goto y
	}
	y = 255
	ai = 3600
	aj = 60
	ak = base.I32_wrap_i64(int64(uint64(c)>>32))&y*ai + base.I32_wrap_i64(a4)&y + base.I32_wrap_i64(int64(uint64(c)>>40))&y*aj
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	al = bL*aj + bM*ai + bN
	if ak == al {
		goto z
	}
	am = base.B2i32(uint32(ak) < uint32(al))
A:
	if am == 0 {
		goto g
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if ar == 2 {
		goto h
	}
	ba = int64(uint64(c) >> 48)
	if q&ar&1 != 0 {
		goto B
	}
	A = 255
	as = 3600
	at = 60
	au = base.I32_wrap_i64(int64(uint64(c)>>32))&A*as + base.I32_wrap_i64(ba)&A + base.I32_wrap_i64(int64(uint64(c)>>40))&A*at
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	av = bW*at + bX*as + bY
	if au == av {
		goto C
	}
	aw = base.B2i32(uint32(av) <= uint32(au))
D:
	if aw == 0 {
		goto i
	}
h:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aB == 2 {
		goto j
	}
	bg = int64(uint64(c) >> 48)
	if q&aB&1 != 0 {
		goto E
	}
	C = 255
	aC = 3600
	aD = 60
	aE = base.I32_wrap_i64(int64(uint64(c)>>32))&C*aC + base.I32_wrap_i64(bg)&C + base.I32_wrap_i64(int64(uint64(c)>>40))&C*aD
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	aF = b7*aD + b8*aC + b9
	if aE == aF {
		goto F
	}
	aG = base.B2i32(uint32(aF) < uint32(aE))
G:
	if aG == 0 {
		goto k
	}
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if aJ == -1 {
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	Fn2057(m, b+160, aJ, cg, q, p, l3)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ch == -1 {
		goto c
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
b:
	if s != 2 {
		goto a
	}
H:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto a
I:
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(by)
	goto m
J:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw
	cz = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	r = b + 16 | 4
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if bx == 2 {
		goto I
	}
	goto m
o:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+73)))
	Fn1263(m, b+160, l3)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+168))
	N = *(*int32)(unsafe.Add(a, uint32(b)+164))
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if O != -1 {
		br = *(*int32)(unsafe.Add(a, uint32(b)+196))
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = br
		ct = *(*int64)(unsafe.Add(a, uint32(b)+188))
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = ct
		aW = *(*int64)(unsafe.Add(a, uint32(b)+180))
		*(*int64)(unsafe.Add(a, uint32(b)+36)) = aW
		cu = *(*int64)(unsafe.Add(a, uint32(b)+172))
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = cu
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		t = b + 16 | 4
		W = base.I32_wrap_i64(aW)
		X = O
		goto s
	}
	Fn1789(m, b+160, N, L, 0, bq)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if P != 2 {
		goto K
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	R = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(R+601040+Q<<2)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(Q+(R+491004)))))
	l = m.Env.Malloc(m, int32(72))
	a = m.M
	if l == 0 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = S + 1
L:
	T = -1
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bs
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = -2147483577
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	U = l
	V = l3
	goto r
c:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 2 {
		aQ = aM
		goto n
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2058(m, b+160, s, aM)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if co != 1 {
		goto M
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = db
N:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = bo
	dc = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bn
	dd = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bm
	de = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bl
	df = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = df
	cr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cr
	goto a
O:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = c6
	ci = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c7
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto H
t:
	Fn474(m, b+160, b|4)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bz != 0 {
		goto O
	}
	goto u
e:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	bF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bF + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 88
	bG = Fn471(m, l1, b+160)
	a = m.M
	if bG != 0 {
		goto P
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	cH = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cH
	f = m.Env.Malloc(m, int32(72))
	a = m.M
	if f == 0 {
		goto Q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -2147483626
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l3
	ae = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	cI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = cI
	bI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bI
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
w:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(bE) {
		goto d
	}
	goto e
S:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(base.I32_wrap_i64(c)) <= uint32(bD) {
		goto d
	}
	goto e
v:
	F = 255
	aZ = 3600
	a0 = 60
	a1 = aY&F - base.I64_extend_i32_s(p) + int64(uint64(c)>>32)&F*aZ + int64(uint64(c)>>40)&F*a0
	cD = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	cE = int64(*(*int32)(unsafe.Add(a, uint32(l1)+4)))
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	a2 = cD*aZ - cE + cF*a0 + cG
	if a1 == a2 {
		goto S
	}
	ac = base.B2i32(a1 <= a2)
	goto x
Q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	x = m.G1
	bJ = m.G0
	g = bJ - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 461777
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x + 495332
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 223
	af = m.G2
	a3 = 32
	ag = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(af+28)<<(uint(a3)%64) | base.I64_extend_i32_u(g+ag)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(af+ag)<<(uint(a3)%64) | base.I64_extend_i32_u(g)
	bK = m.G1
	Fn217(m, bK+3518, g+16, x+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bQ + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 88
	bR = Fn471(m, l1+16, b+160)
	a = m.M
	if bR != 0 {
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	cN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cN
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -2147483627
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	ao = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	cO = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = cO
	bT = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = bT
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
z:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bP) {
		goto f
	}
	goto g
W:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(base.I32_wrap_i64(c)) < uint32(bO) {
		goto f
	}
	goto g
y:
	G = 255
	a5 = 3600
	a6 = 60
	a7 = a4&G - base.I64_extend_i32_s(p) + int64(uint64(c)>>32)&G*a5 + int64(uint64(c)>>40)&G*a6
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	cK = int64(*(*int32)(unsafe.Add(a, uint32(l1)+20)))
	cL = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	a8 = cJ*a5 - cK + cL*a6 + cM
	if a7 == a8 {
		goto W
	}
	am = base.B2i32(a7 < a8)
	goto A
U:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	z = m.G1
	bU = m.G0
	i = bU - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 461777
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z + 495332
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b + 223
	ap = m.G2
	a9 = 32
	aq = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(ap+28)<<(uint(a9)%64) | base.I64_extend_i32_u(i+aq)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(ap+aq)<<(uint(a9)%64) | base.I64_extend_i32_u(i)
	bV = m.G1
	Fn217(m, bV+3518, i+16, z+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 4294967296
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b1 + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b + 88
	b2 = Fn471(m, l1+32, b+160)
	a = m.M
	if b2 != 0 {
		goto X
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b3
	cT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cT
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -2147483628
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l3
	ay = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	cU = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = cU
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = b4
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(b0) <= uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(bZ) <= uint32(base.I32_wrap_i64(c)) {
		goto h
	}
	goto i
B:
	H = 255
	bb = 3600
	bc = 60
	bd = ba&H - base.I64_extend_i32_s(p) + int64(uint64(c)>>32)&H*bb + int64(uint64(c)>>40)&H*bc
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	cQ = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	be = cP*bb - cQ + cR*bc + cS
	if bd == be {
		goto aa
	}
	aw = base.B2i32(be <= bd)
	goto D
Y:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	B = m.G1
	b5 = m.G0
	k = b5 - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 461777
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B + 495332
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 223
	az = m.G2
	bf = 32
	aA = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(az+28)<<(uint(bf)%64) | base.I64_extend_i32_u(k+aA)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(az+aA)<<(uint(bf)%64) | base.I64_extend_i32_u(k)
	b6 = m.G1
	Fn217(m, b6+3518, k+16, B+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aH = b + 172
	aI = 0
	cc = m.G0
	d = cc - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(d))) = 4294967296
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cd + 517956
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d
	ce = Fn471(m, l1+48, d+12)
	a = m.M
	if ce == aI {
		goto ab
	}
	D = m.G1
	Fn223(m, D+461777, 55, d+31, D+495332, D+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(cb) < uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(ca) < uint32(base.I32_wrap_i64(c)) {
		goto j
	}
	goto k
E:
	I = 255
	bh = 3600
	bi = 60
	bj = bg&I - base.I64_extend_i32_s(p) + int64(uint64(c)>>32)&I*bh + int64(uint64(c)>>40)&I*bi
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	cW = int64(*(*int32)(unsafe.Add(a, uint32(l1)+52)))
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+61)))
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+62)))
	bk = cV*bh - cW + cX*bi + cY
	if bj == bk {
		goto ac
	}
	aG = base.B2i32(bk < bj)
	goto G
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -2147483629
	Fn1265(m, l0, b+160, l3)
	a = m.M
	goto b
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = cf
	cZ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = cZ
	m.G0 = d + 32
	goto ad
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aQ
	goto a
M:
	o = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	if o != 0 {
		goto ae
	}
	aN = 0
af:
	Fn2059(m, b+88, cm, cl, ck, cn, aN)
	a = m.M
	if o == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cp != 0 {
		goto N
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = cq
	goto n
ae:
	aN = b + 56
	goto af
}
func Fn2514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b6, b, aQ, au, b7, b8, b9, ca, cb, D, aR, cc, aS, aT, cd, ce int32
	var G, cf, c, cg, j, aU, av, Q, aV, ch, k, aW, aX, R, ci, cj int32
	var ck, cl, cm, cn, S, ad, co, cp, cq, cr, cs, ae, aY, ct, aZ, g int32
	var cu, a0, a1, a2, a3, cv, a4, a5, a6, cw, cx, cy, cz, t, aw, a7 int32
	var a8, a9, cA, ax, ba, ay, az, aA, aB, aC, aD, bb, bc, l, T, cB int32
	var cC, f, e, U, bd, aE, h, af, ag, ah, be, cD, cE, aF, cF, cG int32
	var aG, bf, bg, cH, ai, aH, bh, cI, aI, cJ, aJ, cK, aK, V, aj, cL int32
	var bi, W, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, ak, bj, bk, cW int32
	var H, aL, cX, z, u, bl, cY, cZ, c0, bm, bn, c1, c2, c3, A, B int32
	var C, aM, o, bo, bp, aN, c4, p, bq, br, c5, bs, c6, c7, bt, c8 int32
	var c9, da, db, I, J, K, L, N, O, bu, bv, bw, dc, dd, de, i int32
	var bx, by, df, bz, bA, bB, bC, bD, aO, dg, q, bE, bF, dh, r, s int32
	var v, w, x, y, E, bG, bH, F, bI, bJ, al, am, bK, bL, bM, bN int32
	var bO, an, ao, ap, aq, ar, as, at, aP, bP, P, X, Y, Z, aa, ab int32
	var ac, di, dj int32
	var dk, bQ, bR, bS, bT, bU, dl, bV, bW, bX, bY, bZ, dm, dn, b0, b1 int64
	var b2, b3, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int64
	var n, d, dC, dD, dE, dF, b4, dG, dH, b5, dI, dJ int64
	b6 = m.G0
	b = b6 - 272
	m.G0 = b
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 42969
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au + 42108
	b7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 271
	if b7 != 2 {
		goto u
	}
	b8 = m.G1
	D = b8 + 604204
v:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if aS == 2 {
		goto w
	}
	aT = aS
x:
	if aT&1 == 0 {
		goto y
	}
	if aR&255 == 0 {
		goto z
	}
y:
	if aR&255 != 0 {
		goto k
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 254 <= uint32((cd+-1)&255) {
		goto k
	}
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ce)
k:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cg != 1 {
		goto A
	}
	j = m.Env.Malloc(m, int32(72))
	a = m.M
	if j == 0 {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
C:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	av = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	dk = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dk
	Q = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bQ
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	Fn1259(m, b+40)
	a = m.M
	Fn2532(m, b+88, aV, c, 0)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ch == av {
		goto D
	}
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
F:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	aX = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aX
	dl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = dl
	R = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bV
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = aX
	Fn1259(m, b+88)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dn
	ci = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+105)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b+107))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	bK = 0
	bL = k
	bM = cj | ck<<16
	bN = cl
	bO = 1
G:
	P = bK
	X = 1
	Y = bL
	Z = bM
	aa = 0
	ab = bN
	ac = bO
e:
	di = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l0+15))) = uint8(di)
	*(*uint16)(unsafe.Add(a, uint32(l0)+13)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z<<8 | ab&255
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	dI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dJ
	dj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dj
d:
	m.G0 = b + 272
	return
l:
	if 1073741823 < aP {
		P = an
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		ac = at
		goto e
	}
	bP = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		P = an
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		ac = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = an
	X = ao
	Y = ap
	Z = aq
	aa = ar
	ab = as
	ac = at
	goto e
f:
	bK = al
	bL = am
	bM = D
	bN = G
	bO = 1
	goto G
b:
	if cf&1 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn2098(m, l0, D, b)
	a = m.M
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+135)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	dd = Fn2097(m, b+160, b+40)
	a = m.M
	if dd != 0 {
		goto J
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = de
	dG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dG
	i = m.Env.Malloc(m, int32(72))
	a = m.M
	if i == 0 {
		goto K
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bx + 1
L:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	by = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	dH = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = dH
	df = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = df
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = by
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = bz
	if T == -2 {
		goto M
	}
	if 4294967293 < uint32(T+-1) {
		al = bz
		am = i
		goto f
	}
	m.Env.Free(m, l)
	a = m.M
	al = 0
	am = i
	goto f
m:
	if T == -2 {
		goto N
	}
	if 4294967293 < uint32(T+-1) {
		r = I
		s = J
		v = K
		w = L
		x = N
		y = O
		goto b
	}
	m.Env.Free(m, l)
	a = m.M
	r = I
	s = J
	v = K
	w = L
	x = N
	y = O
	goto b
n:
	if f != 16 {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+7))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+3))
	*(*int32)(unsafe.Add(a, uint32(b)+135)) = c7
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+81))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+138)))
	I = c9
	J = db
	K = c8
	L = bs
	N = da
	O = bt
	goto m
O:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn194(m, 1, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aN = m.G1
	c4 = m.G0
	p = c4 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(p))) = aN + 461777
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aN + 495332
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 271
	bq = m.G2
	b4 = 32
	br = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(bq+28)<<(uint(b4)%64) | base.I64_extend_i32_u(p+br)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(bq+br)<<(uint(b4)%64) | base.I64_extend_i32_u(p)
	c5 = m.G1
	Fn217(m, c5+3518, p+16, aN+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn193(m, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = m.Env.Malloc(m, int32(72))
	a = m.M
	if o == 0 {
		goto O
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bo {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bo + 1
T:
	bp = -1
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = bp
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = -2147483564
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(o))) = bp
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	A = c2
	B = c1
	C = c3
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	z = 4
	u = m.Env.Malloc(m, z)
	a = m.M
	if u == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 1145656661
	if cX != 0 {
		goto V
	}
	A = u
	B = 4
	C = z
	goto c
W:
	Fn431(m, b+160, S)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cW != 1 {
		goto U
	}
	goto o
q:
	ak = b + 232
	dC = *(*int64)(unsafe.Add(a, uint32(ak)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(ak)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dF
	goto o
X:
	Fn189(m, b+232)
	a = m.M
	goto q
D:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if T == -2 {
		goto Y
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f = cB
	e = l
Z:
	U = b + 40
	if f == 0 {
		goto r
	}
	bd = f + -7
	if uint32(f) < uint32(bd) {
		goto aa
	}
	aE = bd
ab:
	h = 0
ac:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+h))))
	ag = base.I32_extend8_s(af)
	if ag < 0 {
		goto ad
	}
	if ((e+3)&-4-e-h)&3 != 0 {
		goto ae
	}
	if uint32(aE) <= uint32(h) {
		V = h
		goto s
	}
	ah = h
af:
	be = e + ah
	cD = *(*int32)(unsafe.Add(a, uint32(be+4)))
	cE = *(*int32)(unsafe.Add(a, uint32(be)))
	if (cD|cE)&-2139062144 != 0 {
		V = ah
		goto s
	}
	aF = ah + 8
	if uint32(aF) < uint32(aE) {
		ah = aF
		goto af
	}
	V = aF
s:
	if uint32(f) <= uint32(V) {
		W = V
		goto g
	}
	aj = V
ag:
	cL = int32(*(*int8)(unsafe.Add(a, uint32(e+aj))))
	if cL < 0 {
		W = aj
		goto g
	}
	bi = aj + 1
	if f != bi {
		aj = bi
		goto ag
	}
r:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
ah:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cM == 1 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn2096(m, b+160, cN, cO)
	a = m.M
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if cP == 1 {
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+173))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+169))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+167)))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+161))
	I = cR
	J = cT
	K = cQ
	L = cS
	N = cU
	O = cV
	goto m
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
ai:
	Fn1263(m, b+160, c)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a3 == -1 {
		goto aj
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dx
	cv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cv
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a5 = 8
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	an = int32(uint32(a4) >> (uint(a5) % 32))
	ao = a2
	ap = a1
	aq = int32(uint32(a6) >> (uint(a5) % 32))
	ar = a3
	as = a6
	at = a4
	aP = cw
	goto l
z:
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	S = m.Env.PyType_GetQualName(m, cn)
	a = m.M
	if S != 0 {
		goto W
	}
	ad = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if ad == 0 {
		goto X
	}
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[11])))
	if cq == 2 {
		goto ak
	}
	Fn187(m, b+271)
	a = m.M
ak:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[12])))
	if cp == cs {
		goto S
	}
	ae = b + 232
	aY = 0
	ct = m.G0
	aZ = 48
	g = ct - aZ
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aY)
	cu = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cu)
	Fn3039(m, g+36, g+47)
	a = m.M
	ds = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ae))) = dv
	m.G0 = g + aZ
	goto q
al:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = b3
	do = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = b2
	dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = b1
	dq = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = b0
	dr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dr
	cm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cm
	goto d
u:
	b9 = m.G1
	Fn446(m, b+160, b9+604200, b+88)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ca != 0 {
		goto al
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	D = cb
	goto v
w:
	aT = cc
	goto x
aj:
	Fn2096(m, b+160, a2, a1)
	a = m.M
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if cx != 1 {
		goto am
	}
	dy = *(*int64)(unsafe.Add(a, uint32(b)+172))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 4294967296
	cy = Fn2097(m, b+40, b+132)
	a = m.M
	if cy != 0 {
		goto R
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dA
	t = m.Env.Malloc(m, int32(72))
	a = m.M
	if t == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		a8 = aw
		goto an
	}
	a7 = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	a8 = a7
an:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = -2147483546
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	a9 = -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a9
	dB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = dB
	cA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = cA
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = a9
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = ax
	ba = 1
	an = ax
	ao = ba
	ap = t
	aq = D
	ar = ax
	as = G
	at = ba
	aP = a8
	goto l
am:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+173))
	az = *(*int32)(unsafe.Add(a, uint32(b)+169))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+167)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+165)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+161))
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		r = az
		s = aB
		v = ay
		w = aA
		x = aC
		y = aD
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		r = az
		s = aB
		v = ay
		w = aA
		x = aC
		y = aD
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = az
	s = aB
	v = ay
	w = aA
	x = aC
	y = aD
	goto b
Y:
	cC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = cC
	e = l + 16
	goto Z
aa:
	aE = 0
	goto ab
g:
	if uint32(W) < uint32(f) {
		h = W
		goto ac
	}
	goto r
ae:
	W = h + 1
	goto g
ad:
	n = 1103806595072
	cF = m.G1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+76202+af))))
	switch cG + -2 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
		d = n
	}
a:
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = d | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	goto ah
i:
	W = aK + 1
	goto g
h:
	aJ = h + 2
	if uint32(f) <= uint32(aJ) {
		d = 0
		goto a
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(e+aJ))))
	if cK <= -65 {
		aK = aJ
		goto i
	}
	d = 2203318222848
	goto a
ar:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(e+bg))))
	switch af + -240 {
	case 0:
		goto as
	default:
	case 4:
		goto at
	}
	if 2 < uint32((ag+15)&255) {
		d = n
		goto a
	}
	if aH < -64 {
		goto j
	}
	d = n
	goto a
au:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e+bf))))
	switch af + -224 {
	case 0:
		goto av
	default:
	case 13:
		goto aw
	}
	if uint32((ag+31)&255) < 12 {
		goto ax
	}
	if ag&-2 != -18 {
		d = n
		goto a
	}
	if ai < -64 {
		goto h
	}
	d = n
	goto a
ay:
	cH = int32(*(*int8)(unsafe.Add(a, uint32(e+aG))))
	if -65 < cH {
		d = n
		goto a
	}
	aK = aG
	goto i
aq:
	bg = h + 1
	if uint32(bg) < uint32(f) {
		goto ar
	}
	d = 0
	goto a
ap:
	bf = h + 1
	if uint32(bf) < uint32(f) {
		goto au
	}
	d = 0
	goto a
ao:
	aG = h + 1
	if uint32(aG) < uint32(f) {
		goto ay
	}
	d = 0
	goto a
aw:
	if -97 < ai {
		d = n
		goto a
	}
	goto h
av:
	if ai&-32 == -96 {
		goto h
	}
	d = n
	goto a
ax:
	if ai < -64 {
		goto h
	}
	d = n
	goto a
j:
	bh = h + 2
	if uint32(bh) < uint32(f) {
		goto az
	}
	d = 0
	goto a
at:
	if -113 < aH {
		d = n
		goto a
	}
	goto j
as:
	if uint32((aH+112)&255) < 48 {
		goto j
	}
	d = n
	goto a
az:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(e+bh))))
	if !(cI <= -65) {
		d = 2203318222848
		goto a
	}
	aI = h + 3
	if uint32(f) <= uint32(aI) {
		d = 0
		goto a
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(e+aI))))
	if cJ < -64 {
		aK = aI
		goto i
	}
	d = 3302829850624
	goto a
V:
	if aL == 0 {
		goto aA
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if bl == 0 {
		goto aB
	}
	m.T0[bl].(func(*base.Module, int32))(m, aL)
	a = m.M
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if cY != 0 {
		goto aC
	}
	A = u
	B = 4
	C = z
	goto c
aA:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[0])))
	if 0 < c0 {
		goto aD
	}
	Fn224(m, H)
	a = m.M
	A = u
	B = 4
	C = z
	goto c
aC:
	m.Env.Free(m, aL)
	a = m.M
	A = u
	B = 4
	C = z
	goto c
aD:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(bm <= 1073741823) {
		A = u
		B = 4
		C = z
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		A = u
		B = 4
		C = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = u
	B = 4
	C = z
	goto c
N:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		r = I
		s = J
		v = K
		w = L
		x = N
		y = O
		goto b
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		r = I
		s = J
		v = K
		w = L
		x = N
		y = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = I
	s = J
	v = K
	w = L
	x = N
	y = O
	goto b
t:
	al = 0
	am = i
	goto f
K:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aO = m.G1
	dg = m.G0
	q = dg - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 461777
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aO + 495332
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 271
	bE = m.G2
	b5 = 32
	bF = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(bE+28)<<(uint(b5)%64) | base.I64_extend_i32_u(q+bF)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(bE+bF)<<(uint(b5)%64) | base.I64_extend_i32_u(q)
	dh = m.G1
	Fn217(m, dh+3518, q+16, aO+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bC = 0
	bD = 1
	P = bC
	X = bD
	Y = i
	Z = D
	aa = bC
	ab = G
	ac = bD
	goto e
H:
	if G == int32(uint32(s&240)>>4) {
		goto aE
	}
	E = m.Env.Malloc(m, int32(72))
	a = m.M
	if E == 0 {
		goto aF
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aG:
	bH = -1
	*(*int32)(unsafe.Add(a, uint32(E)+56)) = bH
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	al = 0
	am = E
	goto f
aH:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if r&192 == 128 {
		Fn2098(m, l0, D, b)
		a = m.M
		goto d
	}
	F = m.Env.Malloc(m, int32(72))
	a = m.M
	if F == 0 {
		goto aH
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aI:
	bJ = -1
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = bJ
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = 2147483751
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
}
func Fn2586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a6, cp, b, cq, Z, a7, cr, cs, ct, cu, cv, a8, cw, cx, cy, cz int32
	var cA, a9, ba, bb, bc, cB, cC, cD, cE, cF, f, bd, aa, x, cG, cH int32
	var cI, cJ, ab, ac, cK, cL, cM, cN, cO, cP, be, h, ad, ae, y, cQ int32
	var cR, cS, cT, af, ag, cU, cV, cW, cX, cY, cZ, bf, i, H, ah, ai int32
	var c0, c1, c2, aj, ak, c3, c4, c5, c6, c7, bg, bh, bi, z, c8, c9 int32
	var da, db, al, am, bj, j, an, ao, A, dc, dd, de, df, ap, aq, dg int32
	var dh, di, bk, k, ar, as, B, dj, dk, dl, dm, at, au, dn, do, dp int32
	var bl, av, l, aw, ax, ay, az, I, J, dq, dr, ds, dt, aA, aB, K int32
	var L, du, q, aC, bm, bn, dv, bo, bp, aD, aE, dw, dx, dy, dz, dA int32
	var dB, C, bq, N, br, dC, r, aF, bs, bt, dD, bu, bv, aG, aH, dE int32
	var dF, dG, dH, dI, aI, dJ, dK, bw, aJ, O, bx, aK, P, Q, dL, s int32
	var aL, by, bz, dM, bA, bB, aM, aN, dN, dO, dP, dQ, dR, dS, D, bC int32
	var R, bD, dT, t, aO, bE, bF, dU, bG, bH, aP, aQ, dV, dW, dX, dY int32
	var dZ, aR, d0, d1, bI, bJ, S, d2, aS, T, U, d3, u, aT, bK, bL int32
	var d4, bM, bN, aU, aV, d5, d6, d7, d8, d9, ea, E, bO, V, bP, eb int32
	var v, aW, bQ, bR, ec, bS, bT, aX, aY, ed, ee, ef, eg, eh, aZ, ei int32
	var ej, bU, bV, bW, bX, a0, a1, F, a2, W, ek, el, em, en, eo, X int32
	var bY, ep, bZ, c, eq, er, es, et, eu, ev, ew, G, ex, ey, ez, eA int32
	var a3, eB, b0, a4, b1, b2, eC, n, eD, b3, eE, o, eF, a5, eG, d int32
	var b4, b5, eH, eI, b6, b7, b8, b9, ca, eJ, eK, e, g, p, cb, eL int32
	var w, eM, cc, eN, eO, eP, cd, ce, eQ int32
	var cf, Y, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, cg, ch, ci, cj, e6, e7, e8, e9, fa, fb, ck, cl, cm, cn, fc int64
	var fd, fe, ff, fg, fh, fi, fj, co int64
	a6 = 0
	cf = 0
	cp = m.G0
	b = cp - 512
	m.G0 = b
	cq = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[0])))
	if Z <= -1 {
		goto r
	}
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[0]))) = Z + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[1]))))
	if cr == 0 {
		goto s
	}
	Fn186(m)
	a = m.M
s:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	cs = m.G1
	Fn249(m, b+400, cs+497116, l1, l2, l3, b, 8)
	a = m.M
	eR = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if eR != 1 {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+432))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+428))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+424))
	e = ct
	g = cu
	p = cv
a:
	if p != 1 {
		goto u
	}
	if g != 0 {
		goto v
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
w:
	cd = 0
x:
	ce = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[0]))) = eQ + -1
	m.G0 = b + 512
	return cd
c:
	b9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b9 {
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ca
	if ca != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
d:
	if 4294967293 < uint32(ax+-1) {
		goto y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	m.Env.Free(m, eJ)
	a = m.M
y:
	if 4294967293 < uint32(az+-1) {
		goto z
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+416))
	m.Env.Free(m, eK)
	a = m.M
z:
	if 4294967293 < uint32(f+-1) {
		goto A
	}
	m.Env.Free(m, J)
	a = m.M
A:
	if a2 != 0 {
		cd = a2
		goto x
	}
	e = b6
	g = b7
	p = b8
	goto a
B:
	eI = m.G1
	Fn167(m, eI+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	a5 = m.G1
	eG = m.G0
	d = eG - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = a5 + 49723
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a5 + 495332
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 511
	b4 = m.G2
	co = 32
	b5 = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(b4+28)<<(uint(co)%64) | base.I64_extend_i32_u(d+b5)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(b4+b5)<<(uint(co)%64) | base.I64_extend_i32_u(d)
	eH = m.G1
	Fn217(m, eH+3518, d+16, a5+495348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn194(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b3 = m.G1
	eE = m.G0
	o = eE - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b3 + 202213
	eF = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+28)) = uint16(eF)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = b3 + 523636
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 12
	Fn2771(m, o+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b2 = m.G1
	eC = m.G0
	n = eC - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b2 + 202213
	eD = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+28)) = uint16(eD)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = b2 + 523636
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 12
	Fn2771(m, n+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eA = m.G0
	a3 = eA - 16
	m.G0 = a3
	if Z != -1 {
		goto I
	}
	eB = m.G2
	b0 = 8
	a4 = m.G1
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = base.I64_extend_i32_u(eB+b0)<<32 | base.I64_extend_i32_u(a4+525684)
	Fn217(m, a4+3861, a3+b0, a4+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a8 == 0 {
		goto H
	}
	Fn311(m, b+400, a8)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if cw != 0 {
		eS = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = eS
		eT = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = eT
		eU = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = eU
		eV = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = eV
		cx = m.G1
		Fn265(m, b+40, cx+53150, 6, b+352)
		a = m.M
		cy = *(*int32)(unsafe.Add(a, uint32(b)+64))
		cz = *(*int32)(unsafe.Add(a, uint32(b)+60))
		cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
		e = cy
		g = cz
		p = cA
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bc == bb {
		goto G
	}
	Fn311(m, b+400, bc)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if cB != 0 {
		eW = *(*int64)(unsafe.Add(a, uint32(b)+432))
		*(*int64)(unsafe.Add(a, uint32(b)+376)) = eW
		eX = *(*int64)(unsafe.Add(a, uint32(b)+424))
		*(*int64)(unsafe.Add(a, uint32(b)+368)) = eX
		eY = *(*int64)(unsafe.Add(a, uint32(b)+416))
		*(*int64)(unsafe.Add(a, uint32(b)+360)) = eY
		eZ = *(*int64)(unsafe.Add(a, uint32(b)+408))
		*(*int64)(unsafe.Add(a, uint32(b)+352)) = eZ
		cC = m.G1
		Fn265(m, b+80, cC+53156, 4, b+352)
		a = m.M
		cD = *(*int32)(unsafe.Add(a, uint32(b)+104))
		cE = *(*int32)(unsafe.Add(a, uint32(b)+100))
		cF = *(*int32)(unsafe.Add(a, uint32(b)+96))
		e = cD
		g = cE
		p = cF
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+408))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(b)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == aa {
		goto J
	}
	cG = m.G15
	if x != cG {
		goto K
	}
	ab = x
	ac = aa
L:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	h = ab
	ad = ac
M:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == ae {
		goto N
	}
	cQ = m.G15
	if y != cQ {
		goto O
	}
	af = y
	ag = ae
P:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	i = af
	H = ag
Q:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai == ah {
		goto R
	}
	c0 = m.G15
	if ai != c0 {
		goto S
	}
	aj = ah
	ak = a6
T:
	*(*uint16)(unsafe.Add(a, uint32(b)+196)) = uint16(ak)
	*(*uint16)(unsafe.Add(a, uint32(b)+194)) = uint16(aj)
	c3 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(c3)
	bh = aj
	bi = ak
U:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto V
	}
	c8 = m.G15
	if z != c8 {
		goto W
	}
	al = z
	am = 0
X:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = am
	j = al
	an = am
Y:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ao
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A == ao {
		goto Z
	}
	dc = m.G15
	if A != dc {
		goto aa
	}
	ap = A
	aq = ao
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aq
	k = ap
	ar = aq
ac:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = as
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == as {
		goto ad
	}
	dj = m.G15
	if B != dj {
		goto ae
	}
	at = as
	au = B
af:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = at
	av = at
	l = au
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ba
	if ad != 0 {
		goto ah
	}
	ax = -1
	cl = cf
ai:
	if H != 0 {
		goto aj
	}
	az = -1
	cn = cf
ak:
	if f != 0 {
		goto al
	}
	J = 1
e:
	*(*uint16)(unsafe.Add(a, uint32(b)+438)) = uint16(bi)
	*(*uint16)(unsafe.Add(a, uint32(b)+436)) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ax
	dq = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(dq+8)<<32 | base.I64_extend_i32_u(b+392)
	dr = m.G1
	Fn214(m, b+352, dr+30944, b+456)
	a = m.M
	fc = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fc
	ds = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ds
	dt = Fn2587(m, b+400, b+440)
	a = m.M
	if dt != 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if an == 0 {
		O = aA
		bx = H
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if aA != aB {
		goto g
	}
	K = b + 440
	L = 1
	du = m.G0
	q = du - 16
	m.G0 = q
	aC = L + aA
	if uint32(L) <= uint32(aC) {
		goto am
	}
	bm = 0
	Fn257(m, bm, bm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	h = x
	ad = be
	goto M
an:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+408))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cL
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cK
	cM = m.G1
	Fn265(m, b+120, cM+53160, 8, b+352)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e = cN
	g = cO
	p = cP
	goto a
K:
	Fn311(m, b+400, x)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if cH != 0 {
		goto an
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+408))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	ab = cI
	ac = cJ
	goto L
N:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bf
	i = y
	H = bf
	goto Q
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+408))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cV
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cU
	cW = m.G1
	Fn265(m, b+160, cW+53168, 8, b+352)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	e = cX
	g = cY
	p = cZ
	goto a
O:
	Fn311(m, b+400, y)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if cR != 0 {
		goto ao
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+408))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+404))
	af = cS
	ag = cT
	goto P
R:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bg
	bh = bg
	bi = a6
	goto U
ap:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+378)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+370)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+362)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+354)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cj
	c4 = m.G1
	Fn265(m, b+200, c4+53176, 4, b+400)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	e = c5
	g = c6
	p = c7
	goto a
S:
	Fn814(m, b+400, ai)
	a = m.M
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+400)))
	if c1 != 0 {
		goto ap
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+402)))
	aj = 1
	ak = c2
	goto T
b:
	ex = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e = ex
	g = ey
	p = ez
	goto a
aq:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+408))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ev
	fh = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eu
	ew = m.G1
	Fn265(m, b+240, ew+53180, 4, b+352)
	a = m.M
	G = b + 244
	goto b
V:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bj
	j = z
	an = bj
	goto Y
W:
	Fn311(m, b+400, z)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if c9 != 0 {
		goto aq
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+408))
	db = *(*int32)(unsafe.Add(a, uint32(b)+404))
	al = da
	am = db
	goto X
Z:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bk
	k = A
	ar = bk
	goto ac
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dh
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dg
	di = m.G1
	Fn265(m, b+280, di+53184, 5, b+352)
	a = m.M
	G = b + 284
	goto b
aa:
	Fn311(m, b+400, A)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if dd != 0 {
		goto ar
	}
	de = *(*int32)(unsafe.Add(a, uint32(b)+408))
	df = *(*int32)(unsafe.Add(a, uint32(b)+404))
	ap = de
	aq = df
	goto ab
ad:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bl
	av = bl
	l = B
	goto ag
as:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+408))
	do = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = do
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+412))
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dn
	dp = m.G1
	Fn265(m, b+320, dp+53189, 8, b+352)
	a = m.M
	G = b + 324
	goto b
ae:
	Fn311(m, b+400, B)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if dk != 0 {
		goto as
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+404))
	at = dm
	au = dl
	goto af
ah:
	if h != 0 {
		goto at
	}
	ck = 1
au:
	ax = h
	cl = ck | base.I64_extend_i32_u(h)<<32
	goto ai
at:
	aw = m.Env.Malloc(m, h)
	a = m.M
	if aw == 0 {
		goto F
	}
	if h == 0 {
		goto av
	}
	base.MemoryCopy(m, aw, ad, h)
av:
	ck = base.I64_extend_i32_u(aw)
	goto au
aj:
	if i != 0 {
		goto aw
	}
	cm = 1
ax:
	az = i
	cn = cm | base.I64_extend_i32_u(i)<<32
	goto ak
aw:
	ay = m.Env.Malloc(m, i)
	a = m.M
	if ay == 0 {
		goto E
	}
	if i == 0 {
		goto ay
	}
	base.MemoryCopy(m, ay, H, i)
ay:
	cm = base.I64_extend_i32_u(ay)
	goto ax
al:
	I = m.Env.Malloc(m, f)
	a = m.M
	if I == 0 {
		goto D
	}
	if f == 0 {
		J = I
		goto e
	}
	base.MemoryCopy(m, I, bd, f)
	J = I
	goto e
f:
	if ar == 0 {
		S = O
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if O != aK {
		goto i
	}
	P = b + 440
	Q = 1
	dL = m.G0
	s = dL - 16
	m.G0 = s
	aL = Q + O
	if uint32(Q) <= uint32(aL) {
		goto az
	}
	by = 0
	Fn257(m, by, by)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+444))
	dB = 47
	*(*uint8)(unsafe.Add(a, uint32(dA+aB))) = uint8(dB)
	C = aB + 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = C
	bq = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if uint32(j) <= uint32(bq-C) {
		goto aA
	}
	N = b + 440
	br = 1
	dC = m.G0
	r = dC - 16
	m.G0 = r
	aF = j + C
	if uint32(j) <= uint32(aF) {
		goto aB
	}
	bs = 0
	Fn257(m, bs, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	goto g
am:
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bo = 8
	bp = bn << 1
	if uint32(aC) < uint32(bp) {
		goto aD
	}
	aD = aC
aE:
	if uint32(aD) < uint32(bo) {
		goto aF
	}
	aE = aD
aG:
	Fn259(m, q+4, bn, dv, aE, L, L)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dw != 1 {
		goto aH
	}
	dx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, dx, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	aD = bp
	goto aE
aF:
	aE = bo
	goto aG
aH:
	dz = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(K))) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = dz
	m.G0 = q + 16
	goto aC
j:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = aJ + j
	O = bw
	bx = aJ
	goto f
k:
	if j == 0 {
		goto aI
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+444))
	base.MemoryCopy(m, dJ+aI, an, j)
aI:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+440))
	bw = dK
	aJ = aI
	goto j
aA:
	if j == 0 {
		bw = bq
		aJ = C
		goto j
	}
	aI = C
	goto k
aJ:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aI = dI
	goto k
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(N)))
	dD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bu = 8
	bv = bt << 1
	if uint32(aF) < uint32(bv) {
		goto aK
	}
	aG = aF
aL:
	if uint32(aG) < uint32(bu) {
		goto aM
	}
	aH = aG
aN:
	Fn259(m, r+4, bt, dD, aH, br, br)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if dE != 1 {
		goto aO
	}
	dF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn257(m, dF, dG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	aG = bv
	goto aL
aM:
	aH = bu
	goto aN
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(N))) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = dH
	m.G0 = r + 16
	goto aJ
h:
	if av != 0 {
		goto aP
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	bX = S
	a0 = d2
aQ:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	F = m.Env.PyUnicode_FromStringAndSize(m, a1, a0)
	a = m.M
	if F == 0 {
		goto B
	}
	if bX == 0 {
		goto aR
	}
	m.Env.Free(m, a1)
	a = m.M
aR:
	a2 = m.Env.PyObject_CallOneArg(m, l0, F)
	a = m.M
	if a2 != 0 {
		b6 = a0
		b7 = a1
		b8 = bx
		goto c
	}
	W = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if W == 0 {
		goto aS
	}
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(W)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[11])))
	if em == 2 {
		goto aT
	}
	Fn187(m, b+511)
	a = m.M
aT:
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[12])))
	if el != eo {
		goto aU
	}
	Fn193(m, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+444))
	dS = 63
	*(*uint8)(unsafe.Add(a, uint32(dR+aK))) = uint8(dS)
	D = aK + 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = D
	bC = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if uint32(k) <= uint32(bC-D) {
		goto aV
	}
	R = b + 440
	bD = 1
	dT = m.G0
	t = dT - 16
	m.G0 = t
	aO = k + D
	if uint32(k) <= uint32(aO) {
		goto aW
	}
	bE = 0
	Fn257(m, bE, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	goto i
az:
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	dM = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bA = 8
	bB = bz << 1
	if uint32(aL) < uint32(bB) {
		goto aY
	}
	aM = aL
aZ:
	if uint32(aM) < uint32(bA) {
		goto a0
	}
	aN = aM
a1:
	Fn259(m, s+4, bz, dM, aN, Q, Q)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dN != 1 {
		goto a2
	}
	dO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, dO, dP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	aM = bB
	goto aZ
a0:
	aN = bA
	goto a1
a2:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(P))) = aN
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = dQ
	m.G0 = s + 16
	goto aX
l:
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bJ + k
	S = bI
	goto h
m:
	if k == 0 {
		goto a3
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	base.MemoryCopy(m, d0+aR, ar, k)
a3:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	bI = d1
	bJ = aR
	goto l
aV:
	if k == 0 {
		bI = bC
		bJ = D
		goto l
	}
	aR = D
	goto m
a4:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aR = dZ
	goto m
aW:
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	dU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bG = 8
	bH = bF << 1
	if uint32(aO) < uint32(bH) {
		goto a5
	}
	aP = aO
a6:
	if uint32(aP) < uint32(bG) {
		goto a7
	}
	aQ = aP
a8:
	Fn259(m, t+4, bF, dU, aQ, bD, bD)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if dV != 1 {
		goto a9
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, dW, dX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	aP = bH
	goto a6
a7:
	aQ = bG
	goto a8
a9:
	dY = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = dY
	m.G0 = t + 16
	goto a4
aP:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if S != aS {
		goto n
	}
	T = b + 440
	U = 1
	d3 = m.G0
	u = d3 - 16
	m.G0 = u
	aT = U + S
	if uint32(U) <= uint32(aT) {
		goto ba
	}
	bK = 0
	Fn257(m, bK, bK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+444))
	ea = 35
	*(*uint8)(unsafe.Add(a, uint32(d9+aS))) = uint8(ea)
	E = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = E
	bO = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if uint32(l) <= uint32(bO-E) {
		goto bb
	}
	V = b + 440
	bP = 1
	eb = m.G0
	v = eb - 16
	m.G0 = v
	aW = l + E
	if uint32(l) <= uint32(aW) {
		goto bc
	}
	bQ = 0
	Fn257(m, bQ, bQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	goto n
ba:
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	d4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bM = 8
	bN = bL << 1
	if uint32(aT) < uint32(bN) {
		goto be
	}
	aU = aT
bf:
	if uint32(aU) < uint32(bM) {
		goto bg
	}
	aV = aU
bh:
	Fn259(m, u+4, bL, d4, aV, U, U)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if d5 != 1 {
		goto bi
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, d6, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aU = bN
	goto bf
bg:
	aV = bM
	goto bh
bi:
	d8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = aV
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = d8
	m.G0 = u + 16
	goto bd
o:
	bW = bV + l
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = bW
	bX = bU
	a0 = bW
	goto aQ
p:
	if l == 0 {
		goto bj
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+444))
	base.MemoryCopy(m, ei+aZ, av, l)
bj:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+440))
	bU = ej
	bV = aZ
	goto o
bb:
	if l == 0 {
		bU = bO
		bV = E
		goto o
	}
	aZ = E
	goto p
bk:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+448))
	aZ = eh
	goto p
bc:
	bR = *(*int32)(unsafe.Add(a, uint32(V)))
	ec = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bS = 8
	bT = bR << 1
	if uint32(aW) < uint32(bT) {
		goto bl
	}
	aX = aW
bm:
	if uint32(aX) < uint32(bS) {
		goto bn
	}
	aY = aX
bo:
	Fn259(m, v+4, bR, ec, aY, bP, bP)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ed != 1 {
		goto bp
	}
	ee = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, ee, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	aX = bT
	goto bm
bn:
	aY = bS
	goto bo
bp:
	eg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = aY
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = eg
	m.G0 = v + 16
	goto bk
q:
	er = *(*int32)(unsafe.Add(a, uint32(b)+496))
	es = *(*int32)(unsafe.Add(a, uint32(b)+492))
	et = *(*int32)(unsafe.Add(a, uint32(b)+488))
	b6 = er
	b7 = es
	b8 = et
	goto c
aS:
	Fn189(m, b+472)
	a = m.M
	goto q
aU:
	X = b + 472
	bY = 0
	ep = m.G0
	bZ = 48
	c = ep - bZ
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(bY)
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(eq)
	Fn3039(m, c+36, c+47)
	a = m.M
	fd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(X))) = fg
	m.G0 = c + bZ
	goto q
I:
	b1 = m.G1
	Fn217(m, b1+205296, 125, b1+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, g, eO, eP)
	a = m.M
	goto w
u:
	cb = m.G1
	eL = m.G0
	w = eL - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(w))) = cb + 205095
	eM = m.G2
	cc = 8
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(eM+cc)<<32 | base.I64_extend_i32_u(w)
	eN = m.G1
	Fn217(m, eN+3861, w+cc, cb+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aF, ce, b, cf, cg, ch, aG, ci, cj, aH, G, ck, cl, H, cm, cn int32
	var aI, co, cp, cq, cr, cs, ct, cu, af, aJ, cv, cw, I, cx, cy, cz int32
	var cA, aK, aL, aM, aN, J, cB, aO, aP, cC, cD, cE, aQ, cF, aR, K int32
	var ag, A, v, ah, ai, aS, aj, cG, w, cH, aT, d, aU, cI, ak, al int32
	var e, q, aV, U, aW, aX, cJ, aY, V, aZ, L, cK, cL, am, a0, a1 int32
	var y, k, cM, a2, a3, cN, cO, cP, cQ, cR, cS, cT, N, cU, cV, cW int32
	var a4, cX, cY, a5, cZ, an, c0, c1, c2, c3, a6, a7, c4, a8, a9, ba int32
	var bb, c5, bc, bd, l, be, r, bf, bg, bh, c6, c7, n, O, P, bi int32
	var bj, c8, bk, W, c9, g, bl, da, bm, db, bn, dc, bo, dd, bp, bq int32
	var B, Q, R, S, br, s, de, bs, bt, ao, bu, h, ap, i, bv, bw int32
	var df, dg, bx, X, C, by, bz, dh, di, bA, dj, dk, bB, dl, aq, bC int32
	var bD, D, ar, bE, as, at, bF, bG, bH, dm, bI, au, av, bJ, bK, E int32
	var aw, t, dn, u, do, bL, dp, bM, bN, Y, x, bO, dq, bP, dr, ds int32
	var bQ, dt, Z, du, aa, dv, bR, bS, bT, bU, bV, z, bW, ax, bX, F int32
	var ay, dw, bY, az, dx, aA, T, j, bZ, ab, b0, dy, aB, dz, dA, dB int32
	var dC, b1, b2, aC, dD, dE, dF, dG, dH, dI, ac, dJ, f, b3, b4, dK int32
	var b5, b6, aD, b7, b8, b9, aE, dL, dM, dN, ad, dO, c, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, dZ, ca int32
	var d0, o, d1, d2, d3, p, cb, d4, d5, d6, d7, d8, ae, cc, cd int64
	_, _, _, _, _ = cC, cH, de, do, dJ
	aF = 0
	ce = m.G0
	b = ce - 448
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = -8070450530100445185
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -3170322851047669761
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	switch cf {
	case 0:
		goto H
	default:
	case 2:
		G = aF
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ch != 0 {
		goto I
	}
	aG = cg
J:
	G = aG
m:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if cl != 0 {
		goto K
	}
	H = ck
L:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		aI = aF
		goto M
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(G)+50)))
	aI = cn & 1
M:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+174)))
	cr = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	af = 0
	aJ = 1
	if cm == af {
		aK = aJ
		aL = af
		aM = af
		aN = aJ
		goto N
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if cw != 0 {
		goto O
	}
	I = cv
P:
	cx = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	aK = cy
	aL = cx
	aM = cz
	aN = cA
N:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l3 + l4<<2
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = l3
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = G
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = J
	*(*uint8)(unsafe.Add(a, uint32(b)+396)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cu
	cB = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+397)) = uint8(cB)
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cq
	if cp != 0 {
		goto Q
	}
	aO = co
R:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	aP = b + 252
	cC = Fn2861(m, aP, 65535, 0)
	a = m.M
	base.MemoryCopy(m, b+104, aP, int32(148))
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if cE != 0 {
		goto S
	}
	aQ = cD
T:
	d0 = *(*int64)(unsafe.Add(a, uint32(aQ)))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+172)))
	base.MemoryCopy(m, b+252, b+104, int32(148))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = d0
	aR = -1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = aR
	K = l1 + 4
	ag = l1 + 1016
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b + 80
	A = b + 328
	v = b + 256
	ah = b + 324
	ai = aR
n:
	aS = 0
	if ai != -1 {
		l = aS
		p = 0
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+384))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	w = *(*int32)(unsafe.Add(a, uint32(b)+324))
	cH = base.B2i32(17 < uint32(w))
	if 17 < uint32(w) {
		goto U
	}
	aT = w
V:
	if uint32(aj) < uint32(aT) {
		goto W
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+328))
	aU = -1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = aU
	if d == aU {
		goto X
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+332))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if uint32(d) < uint32(cI) {
		goto j
	}
	ak = base.I32_wrap_i64(o)
	if uint32(ak) < 2 {
		goto j
	}
	if o&4294967296 != 0 {
		l = d
		p = o
		goto b
	}
	al = int32(uint32(ak) >> 16)
	if al == 0 {
		l = d
		p = o
		goto b
	}
	switch ak & 65535 {
	case 0:
		goto j
	case 1:
		l = d
		p = o
		goto b
	default:
	}
	if 4294967156 < uint32(d+-8188) {
		l = d
		p = o
		goto b
	}
	if 4294967245 < uint32(d+-64335) {
		l = d
		p = o
		goto b
	}
	if base.B2i32(al&127 != 60)|base.B2i32(uint32((al+-3072)&65535) < 64768) == 0 {
		l = d
		p = o
		goto b
	}
j:
	e = b + 424
	q = b + 252
	aV = *(*int32)(unsafe.Add(a, uint32(q)+140))
	U = *(*int32)(unsafe.Add(a, uint32(q)+88))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+136))
	if aX == 0 {
		goto Y
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+144)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+145)))
	V = U
Z:
	if V == aW {
		goto o
	}
	aZ = V + 4
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = aZ
	L = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(L) < uint32(aV) {
		a0 = L
		goto p
	}
	Fn2872(m, e, cJ, L, aX)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	if cK == -1 {
		y = L
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cL != -1 {
		goto e
	}
	if aY == 1 {
		V = aZ
		goto Z
	}
	switch aY {
	default:
	case 1:
		goto aa
	case 2:
		goto ab
	}
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if a5 == -1 {
		j = d
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if uint32(a5) < uint32(cZ) {
		goto ac
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+428))
	if an&-256 == 55296 {
		goto ad
	}
	if 2 <= uint32(an+-1) {
		goto ae
	}
ad:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(A))) = d1
	l = d
	p = o
b:
	be = 0
	r = aS
	bf = l
	cb = p
af:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+400))
	bh = -1
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bh
	if bg == bh {
		goto ag
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+408))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Q = bg
	R = c6
	S = c7
g:
	br = *(*int32)(unsafe.Add(a, uint32(b)+260))
	s = *(*int32)(unsafe.Add(a, uint32(b)+324))
	de = base.B2i32(17 < uint32(s))
	if 17 < uint32(s) {
		goto ah
	}
	bs = v
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if 17 < uint32(s) {
		goto aj
	}
	bu = s
ak:
	h = Q
	ap = bs + bt<<2
	i = bt
al:
	if uint32(i) < uint32(bu) {
		goto am
	}
	if 17 < uint32(s) {
		goto an
	}
	bv = 72
ao:
	bw = b + 252 + bv
	df = *(*int32)(unsafe.Add(a, uint32(bw)))
	if df == 0 {
		bx = s
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+324))
	bx = dg
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	F = h
	ay = bx
aq:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if 17 < uint32(ay) {
		goto ar
	}
	bY = ay
as:
	if bY != 0 {
		T = F
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if az == -1 {
		T = F
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if uint32(az) < uint32(dx) {
		T = F
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(aA+-4449) < 98 {
		goto r
	}
	if aA&-256 == 55296 {
		goto r
	}
	if 1 < uint32(aA+-1) {
		T = F
		goto f
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = -1
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+332))
	be = 1
	r = F
	bf = az
	cb = d5
	goto af
H:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if cj != 0 {
		goto at
	}
	aH = ci
au:
	G = aH
	goto m
I:
	aG = l0 + 40
	goto J
at:
	aH = l0 + 40
	goto au
K:
	H = l0 + 148
	goto L
O:
	I = l0 + 8
	goto P
Q:
	aO = l0 + 96
	goto R
S:
	aQ = l0 + 180
	goto T
s:
	m.G0 = b + 448
	return ca
k:
	ca = 1
	goto s
t:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(dW) < 18 {
		goto av
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	m.Env.Free(m, dX)
	a = m.M
av:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if dY == 0 {
		goto k
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+404))
	m.Env.Free(m, dZ)
	a = m.M
	goto k
X:
	if uint32(w) < 18 {
		goto aw
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	m.Env.Free(m, dF)
	a = m.M
aw:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if dG == 0 {
		goto ax
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+404))
	m.Env.Free(m, dH)
	a = m.M
ax:
	dI = *(*int32)(unsafe.Add(a, uint32(K)))
	ac = *(*int32)(unsafe.Add(a, uint32(ag)))
	dJ = base.B2i32(253 < uint32(ac))
	if 253 < uint32(ac) {
		goto ay
	}
	f = ac
az:
	if uint32(f) < uint32(l2) {
		goto aA
	}
	b3 = f - l2
	if uint32(b3) < uint32(l4) {
		goto aB
	}
	b4 = l4
aC:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 253 < uint32(ac) {
		goto aD
	}
	b5 = K
aE:
	b6 = l2<<2 + b5 + -4
	aD = l3
	b7 = b4 + 1
aF:
	b8 = b7 + -1
	if b8 != 0 {
		goto aG
	}
	ca = 0
	goto s
c:
	if 128 <= uint32(j) {
		goto aH
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+420))
	d6 = *(*int64)(unsafe.Add(a, uint32(bZ)))
	d7 = *(*int64)(unsafe.Add(a, uint32(bZ)+8))
	m.Env.X__lshrti3(m, b, d6, d7, j)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(b)))
	if d8&1 == 0 {
		goto u
	}
	goto t
W:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if 17 < uint32(w) {
		goto aI
	}
	a6 = v
aJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+aj<<2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	a8 = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = a8
	if 17 < uint32(w) {
		goto aK
	}
	a9 = w
aL:
	if a8 != a9 {
		goto aM
	}
	if 17 < uint32(w) {
		goto aN
	}
	ba = 72
aO:
	bb = b + 252 + ba
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c5 == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
aM:
	bc = 16777215
	bd = a7 & bc
	if uint32(bc) < uint32(a7) {
		j = bd
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bd
	l = 0
	p = 0
	goto b
U:
	aT = cG
	goto V
ab:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 65533
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	goto e
aa:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	k = *(*int32)(unsafe.Add(a, uint32(q)+96))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+44)))
	if cM != 0 {
		goto aQ
	}
	a2 = 65535
aR:
	if uint32(a2) < uint32(y) {
		goto aS
	}
	a3 = int32(uint32(y) >> 6)
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(a3) < uint32(cN) {
		goto aT
	}
	cO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	N = cO + -1
l:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cU)
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	cV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(N) < uint32(cW) {
		goto aU
	}
	a4 = k
aV:
	cX = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cX
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto e
p:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	goto e
Y:
	if U == aW {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = U + 4
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(aV) <= uint32(am) {
		y = am
		goto q
	}
	a0 = am
	goto p
aS:
	cR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if uint32(cR) <= uint32(y) {
		goto aW
	}
	cS = Fn2836(m, k, y)
	a = m.M
	N = cS
	goto l
aQ:
	a2 = 4095
	goto aR
aT:
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP+a3<<1))))
	N = y&63 + cQ
	goto l
aW:
	cT = *(*int32)(unsafe.Add(a, uint32(k)+20))
	N = cT + -2
	goto l
aU:
	a4 = cV + N<<2
	goto aV
ac:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(A))) = d3
	j = d
	goto c
ae:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = c1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(A))) = d2
	if 4294967198 <= uint32(an+-4547) {
		l = d
		p = o
		goto b
	}
	j = d
	goto c
aI:
	a6 = c3
	goto aJ
aK:
	a9 = c4
	goto aL
aN:
	ba = 4
	goto aO
f:
	j = T
	goto c
ag:
	n = Fn2861(m, b+252, bf, base.I32_wrap_i64(cb))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+408))
	P = *(*int32)(unsafe.Add(a, uint32(b)+404))
	if be&1 == 0 {
		Q = n
		R = O
		S = P
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	bi = n + -4449
	if 158 < uint32(bi) {
		goto aX
	}
	if uint32(n) < 4470 {
		goto aY
	}
	if 27 <= uint32(n+-4520) {
		goto h
	}
	bj = r + -44032
	c8 = base.I32_rem_u_s(bj, int32(28))
	if 11171 < uint32(bj) {
		goto h
	}
	if c8 == 0 {
		Q = r + n + -4519
		R = O
		S = P
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = n
	T = r
	goto f
aX:
	W = b + 424
	c9 = m.G0
	g = c9 - 32
	m.G0 = g
	if uint32(n) < 65536 {
		bm = n
		goto v
	}
	Fn2827(m, g+24, W, int32(uint32(n)>>10)+-10304)
	a = m.M
	bl = -1
	da = *(*int32)(unsafe.Add(a, uint32(g)+24))
	switch da + bl {
	case 0, 2:
		goto aZ
	default:
		B = bl
	}
i:
	m.G0 = g + 32
	if B != -1 {
		Q = B
		R = O
		S = P
		goto g
	}
	goto h
aY:
	bk = r + -4352
	if 19 <= uint32(bk) {
		goto h
	}
	Q = bk*588 + bi*28 + 44032
	R = O
	S = P
	goto g
v:
	Fn2827(m, g+16, W, bm)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if db != 1 {
		B = -1
		goto i
	}
	if uint32(r) < 65536 {
		bo = r
		goto w
	}
	Fn2827(m, g+8, W, int32(uint32(r)>>10)+-10304)
	a = m.M
	bn = -1
	dc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	switch dc + bn {
	case 0, 2:
		goto a0
	default:
		B = bn
		goto i
	}
aZ:
	bm = n&1023 | -9216
	goto v
w:
	Fn2827(m, g, W, bo)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(g)))
	if dd != 2 {
		B = -1
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bp^55296+-1114112) < 4293855232 {
		goto a1
	}
	bq = bp
a2:
	B = bq
	goto i
a0:
	bo = r&1023 | -9216
	goto w
a1:
	bq = -1
	goto a2
ah:
	bs = br
	goto ai
aj:
	bu = ao
	goto ak
am:
	X = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	C = X & 16777215
	by = C + -4449
	if 158 < uint32(by) {
		goto a3
	}
	if uint32(C) < 4470 {
		goto a4
	}
	if 27 <= uint32(C+-4520) {
		goto a
	}
	bz = h + -44032
	dh = base.I32_rem_u_s(bz, int32(28))
	if 11171 < uint32(bz) {
		goto a
	}
	if dh != 0 {
		goto a
	}
	ax = h + C + -4519
x:
	bX = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bX
	h = ax
	ap = ap + 4
	i = bX
	goto al
an:
	bv = 4
	goto ao
a5:
	ax = bC*588 + by*28 + 44032
	goto x
a:
	if uint32(s) < 18 {
		goto a6
	}
	if uint32(i) <= uint32(ao) {
		bD = v
		D = ao
		goto y
	}
a7:
	bW = m.G1
	Fn217(m, bW+140793, 57, bW+523048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bC = h + -4352
	if uint32(bC) < 19 {
		goto a5
	}
	goto a
a3:
	if uint32(C) < 65536 {
		goto a8
	}
	Fn2827(m, b+72, b+424, int32(uint32(C)>>10)+-10304)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch di + -1 {
	case 0, 2:
		goto a9
	default:
		goto a
	}
z:
	Fn2827(m, b+64, b+424, bA)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dj != 1 {
		goto a
	}
	if uint32(h) < 65536 {
		goto ba
	}
	Fn2827(m, b+56, b+424, int32(uint32(h)>>10)+-10304)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch dk + -1 {
	case 0, 2:
		goto bb
	default:
		goto a
	}
a9:
	bA = X&1023 | -9216
	goto z
a8:
	bA = X
	goto z
A:
	Fn2827(m, b+48, b+424, bB)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dl != 2 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(aq^55296+-1114112) < 4293855232 {
		goto a
	}
	if aq != -1 {
		ax = aq
		goto x
	}
	goto a
bb:
	bB = h&1023 | -9216
	goto A
ba:
	bB = h
	goto A
y:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if uint32(ar) < 18 {
		goto bc
	}
	if D == i {
		goto B
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if i != bE {
		as = bE
		at = br
		goto C
	}
	au = v
	av = D
D:
	*(*int32)(unsafe.Add(a, uint32(au))) = av
B:
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 0
	bJ = int32(uint32(X) >> 24)
	if bJ != 0 {
		goto bd
	}
	j = h
	goto c
a6:
	if uint32(s) < uint32(i) {
		goto a7
	}
	bD = ah
	D = s
	goto y
C:
	bF = D - i
	bG = bF << 2
	if bG == 0 {
		goto be
	}
	bH = 2
	base.MemoryCopy(m, at+as<<(uint(bH)%32), at+i<<(uint(bH)%32), bG)
be:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if 17 < uint32(dm) {
		goto bf
	}
	bI = ah
bg:
	au = bI
	av = as + bF
	goto D
bc:
	if D == i {
		goto B
	}
	if i != ar {
		as = ar
		at = v
		goto C
	}
	au = ah
	av = D
	goto D
bf:
	bI = v
	goto bg
bd:
	bK = h
	E = 1
	aw = bJ
bh:
	t = bK
E:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+256))
	u = *(*int32)(unsafe.Add(a, uint32(b)+324))
	do = base.B2i32(17 < uint32(u))
	if 17 < uint32(u) {
		goto bi
	}
	bL = u
bj:
	if uint32(bL) <= uint32(E) {
		F = t
		ay = u
		goto aq
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if 17 < uint32(u) {
		goto bk
	}
	bM = v
bl:
	bN = E << 2
	Y = *(*int32)(unsafe.Add(a, uint32(bM+bN)))
	x = int32(uint32(Y) >> 24)
	if x != 0 {
		goto bm
	}
	j = t
	goto c
d:
	bK = t
	E = E + 1
	aw = z
	goto bh
bn:
	bV = m.G1
	Fn217(m, bV+201076, 59, bV+523448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	bL = dn
	goto bj
bm:
	if aw&255 != x {
		goto bo
	}
	z = aw
	goto d
bk:
	bM = dp
	goto bl
bo:
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+404))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	bO = Y & 16777215
	if uint32(bO) < 65536 {
		bP = Y
		goto F
	}
	Fn2827(m, b+40, b+424, int32(uint32(bO)>>10)+-10304)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch dq + -1 {
	case 0, 2:
		goto bp
	default:
		z = x
		goto d
	}
F:
	Fn2827(m, b+32, b+424, bP)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if dr != 1 {
		z = x
		goto d
	}
	if uint32(t) < 65536 {
		goto bq
	}
	Fn2827(m, b+24, b+424, int32(uint32(t)>>10)+-10304)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch ds + -1 {
	case 0, 2:
		goto br
	default:
		z = x
		goto d
	}
bp:
	bP = Y&1023 | -9216
	goto F
G:
	Fn2827(m, b+16, b+424, bQ)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if dt != 2 {
		z = x
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(Z^55296+-1114112) <= 4293855231 {
		z = x
		goto d
	}
	if Z == -1 {
		z = x
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if 17 < uint32(u) {
		goto bs
	}
	aa = u
bt:
	if uint32(aa) <= uint32(E) {
		goto bn
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if 17 < uint32(u) {
		goto bu
	}
	bR = 72
bv:
	*(*int32)(unsafe.Add(a, uint32(b+252+bR))) = aa + -1
	bS = (aa + (E ^ -1)) << 2
	if bS == 0 {
		t = Z
		goto E
	}
	if 17 < uint32(u) {
		goto bw
	}
	bT = v
bx:
	bU = bT + bN
	base.MemoryCopy(m, bU, bU+4, bS)
	t = Z
	goto E
br:
	bQ = t&1023 | -9216
	goto G
bq:
	bQ = t
	goto G
bs:
	aa = du
	goto bt
bu:
	bR = 4
	goto bv
bw:
	bT = dv
	goto bx
ar:
	bY = dw
	goto as
u:
	ab = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(ab) < 254 {
		goto by
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b0 != ab {
		aB = b0
		goto bz
	}
	Fn2849(m, l1)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = dy
bz:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB + 1
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(dz+aB<<2))) = j
	dA = *(*int32)(unsafe.Add(a, uint32(b)+400))
	ai = dA
	goto n
aH:
	if j == 65533 {
		goto t
	}
	goto u
by:
	if ab != 253 {
		b1 = ab
		b2 = K
		aC = ag
		goto bA
	}
	Fn2849(m, l1)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = dB
	b2 = dC
	aC = K
bA:
	*(*int32)(unsafe.Add(a, uint32(b2+b1<<2))) = j
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD + 1
	dE = *(*int32)(unsafe.Add(a, uint32(b)+400))
	ai = dE
	goto n
aA:
	dN = m.G1
	ad = dN + 523224
	dO = m.G0
	c = dO - 32
	m.G0 = c
	if uint32(f) < uint32(l2) {
		goto bB
	}
	if uint32(f) < uint32(f) {
		goto bC
	}
	dP = m.G2
	ae = base.I64_extend_i32_u(dP+32) << 32
	if uint32(l2) <= uint32(f) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae | base.I64_extend_i32_u(c+8)
	dQ = m.G1
	Fn217(m, dQ+1206, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	f = dI
	goto az
aB:
	b4 = b3
	goto aC
aD:
	b5 = dK
	goto aE
bE:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 65533
	goto k
aG:
	b9 = 4
	aE = b6 + b9
	dL = *(*int32)(unsafe.Add(a, uint32(aD)))
	dM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if dL == dM {
		b6 = aE
		aD = aD + b9
		b7 = b8
		goto aF
	}
	goto bE
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae | base.I64_extend_i32_u(c+8)
	dV = m.G1
	Fn217(m, dV+1881, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	dT = m.G2
	cd = base.I64_extend_i32_u(dT+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cd | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cd | base.I64_extend_i32_u(c+8)
	dU = m.G1
	Fn217(m, dU+1881, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	dR = m.G2
	cc = base.I64_extend_i32_u(dR+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cc | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cc | base.I64_extend_i32_u(c+8)
	dS = m.G1
	Fn217(m, dS+1824, c+16, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bz, c4, b, aH, c5, ad, ae, r, af, L, s, c6, ag, ah, t, ai int32
	var N, u, c7, O, aj, v, P, Q, k, c8, c9, da, db, dc, aI, bA int32
	var aJ, dd, de, aK, ak, bB, df, A, aL, bC, bD, aM, dg, w, bE, dh int32
	var aN, al, c, bF, B, bG, R, g, di, d, bH, am, dj, an, dk, C int32
	var dl, bI, aO, bJ, bK, ao, bL, bM, ap, bN, aP, aQ, bO, aR, aS, aq int32
	var aT, aU, bP, dm, dn, do, dp, bQ, bR, dq, aV, bS, bT, e, dr, i int32
	var aW, D, bU, E, bV, aX, l, bW, aY, ds, dt, bX, aZ, a0, bY, bZ int32
	var ar, b0, as, a1, a2, a3, a4, at, a5, a6, b1, du, dv, dw, dx, b2 int32
	var b3, dy, a7, b4, dz, dA, dB, b5, dC, dD, b6, dE, dF, dG, b7, dH int32
	var dI, dJ, dK, b8, dL, dM, b9, ca, cb, dN, dO, cc, cd, ce, cf, au int32
	var av, aw, ax, ay, cg, ch, S, T, U, V, W, ci, cj, az, a8, a9 int32
	var ck, cl, cm, n, o, p, q, h, dP, cn, co, dQ, cp, cq, cr, dR int32
	var dS, cs, ba, ct, dT, j, aA, cu, dU, bb, dV, cv, dW, dX, bc, cw int32
	var cx, dY, bd, cy, cz, cA, F, be, G, cB, H, cC, bf, aB, cD, X int32
	var Y, cE, bg, cF, dZ, d0, cG, cH, d1, cI, cJ, d2, cK, aC, cL, d3 int32
	var bh, d4, d5, d6, cM, bi, cN, d7, bj, cO, x, y, z, aD, I, aE int32
	var d8, d9, ea, aF, eb, cP, ec, f, ed, ee, bk, ef, eg, eh, cQ, ei int32
	var ej, bl, bm, ek, bn, el, bo, em, bp, en, cR, cS, J, K, bq, cT int32
	var eo, br, ep, bs, eq, cU, cV, Z, aa, bt, cW, er, bu, es, bv, et int32
	var cX, cY, ab, ac int32
	var bw, cZ, eu, ev, ew, ex, ey, ez, eA, eB, c0, c1, eC, eD, eE, eF int64
	var bx, c2, c3, by, eG, eH, aG, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW int64
	_, _, _, _, _, _ = c6, c7, c8, en, eq, et
	bz = 0
	bw = 0
	c4 = m.G0
	b = c4 - 160
	m.G0 = b
	aH = l2 & 255
	switch aH + -91 {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto H
	case 11:
		goto I
	case 19:
		goto J
	case 25:
		goto K
	case 32:
		goto L
	default:
	}
	if aH == 34 {
		goto M
	}
H:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2939(m, l0, l1+12, l2, c5)
	a = m.M
a:
	m.G0 = b + 160
	return
i:
	if uint32(r) < uint32(s) {
		goto N
	}
	bt = r
O:
	if uint32(s) <= uint32(r) {
		goto p
	}
	cW = 10
	er = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if er != 117 {
		ab = cW
		ac = r
		goto f
	}
	bu = ad + 2
	if uint32(s) <= uint32(bu) {
		goto p
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(af+bu))))
	if es != 108 {
		ab = cW
		ac = bu
		goto f
	}
	if uint32(s) <= uint32(L) {
		ab = 6
		ac = bt
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(af+L))))
	et = base.B2i32(bv == 108)
	if bv == 108 {
		goto P
	}
	cX = 10
Q:
	if bv == 108 {
		goto R
	}
	cY = L
S:
	ab = cX
	ac = cY
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
j:
	if uint32(t) < uint32(u) {
		goto T
	}
	bq = t
U:
	if uint32(u) <= uint32(t) {
		goto q
	}
	cT = 10
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ai+t))))
	if eo != 114 {
		Z = cT
		aa = t
		goto g
	}
	br = ag + 2
	if uint32(u) <= uint32(br) {
		goto q
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ai+br))))
	if ep != 117 {
		Z = cT
		aa = br
		goto g
	}
	if uint32(u) <= uint32(N) {
		Z = 6
		aa = bq
		goto g
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ai+N))))
	eq = base.B2i32(bs == 101)
	if bs == 101 {
		goto V
	}
	cU = 10
W:
	if bs == 101 {
		goto X
	}
	cV = N
Y:
	Z = cU
	aa = cV
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
k:
	if uint32(v) < uint32(k) {
		goto Z
	}
	bl = v
aa:
	if uint32(k) <= uint32(v) {
		goto l
	}
	bm = 10
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(P+v))))
	if ek != 97 {
		J = bm
		K = v
		goto e
	}
	bn = O + 2
	if uint32(k) <= uint32(bn) {
		goto l
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(P+bn))))
	if el != 108 {
		J = bm
		K = bn
		goto e
	}
	bo = O + 3
	if uint32(k) <= uint32(bo) {
		goto l
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(P+bo))))
	if em != 115 {
		J = bm
		K = bo
		goto e
	}
	if uint32(k) <= uint32(Q) {
		J = 6
		K = bl
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	en = base.B2i32(bp == 101)
	if bp == 101 {
		goto ab
	}
	cR = 10
ac:
	if bp == 101 {
		goto ad
	}
	cS = Q
ae:
	J = cR
	K = cS
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
r:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = eW
	ei = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cQ
	ej = Fn2929(m, l1+24, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ej
	goto a
s:
	if aL != 93 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	dQ = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dQ
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
b:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dP == 0 {
		goto t
	}
	if 9 < uint32(h) {
		goto t
	}
	if int32(1)<<(uint(h)%32)&888 != 0 {
		goto h
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
u:
	n = ck
	o = cl
	p = base.I32_wrap_i64(int64(uint64(by) >> 32))
	q = base.I32_wrap_i64(by)
	h = cm
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az
	ck = az
	cl = a8
	by = bw
	cm = a9
	goto u
v:
	if bG != 125 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B + 1
	goto h
n:
	ci = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ci {
		n = S
		o = T
		p = U
		q = V
		h = W
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cj
	if cj != 0 {
		n = S
		o = T
		p = U
		q = V
		h = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	n = S
	o = T
	p = U
	q = V
	h = W
	goto b
w:
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cg {
		n = au
		o = av
		p = aw
		q = ax
		h = ay
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ch
	if ch != 0 {
		n = au
		o = av
		p = aw
		q = ax
		h = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	n = au
	o = av
	p = aw
	q = ax
	h = ay
	goto b
x:
	au = cc
	av = cd
	aw = ce
	ax = cf
	ay = 6
	goto w
ah:
	dO = m.G1
	Fn167(m, dO+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dN = m.G1
	Fn167(m, dN+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ca = 0
	cb = m.Env.PyList_New(m, ca)
	a = m.M
	if cb == ca {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	goto a
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	goto a
al:
	dJ = *(*int32)(unsafe.Add(a, uint32(P+v)))
	if dJ != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aj
	dK = m.G31
	b8 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < b8 {
		goto am
	}
	dL = m.G31
	*(*int32)(unsafe.Add(a, uint32(dL))) = b8 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dM = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dM
	goto a
an:
	b6 = ai + t
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b6+2))))
	if dE|dF<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ah
	dG = m.G19
	b7 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < b7 {
		goto ao
	}
	dH = m.G19
	*(*int32)(unsafe.Add(a, uint32(dH))) = b7 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dI = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dI
	goto a
ap:
	b4 = af + r
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b4+2))))
	if dz|dA<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	dB = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < b5 {
		goto aq
	}
	dC = m.G15
	*(*int32)(unsafe.Add(a, uint32(dC))) = b5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dD = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dD
	goto a
L:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto ai
	}
	bE = 4
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aN = dh + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(al) <= uint32(aN) {
		az = aN
		a8 = aH
		a9 = bE
		goto m
	}
	c = l1 + 12
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aN
ar:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+B))))
	R = bG + -9
	if 25 < uint32(R) {
		goto v
	}
	if int32(1)<<(uint(R)%32)&8388627 != 0 {
		goto as
	}
	if R != 25 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	g = b + 96
	di = m.G0
	d = di - 48
	m.G0 = d
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, d+24, bH, am, dj, l1, 0)
	a = m.M
	eu = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ev
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dk != 1 {
		goto at
	}
	ew = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ex
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
y:
	m.G0 = d + 48
	bK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bL != -1 {
		ck = bK
		cl = ao
		by = c0
		cm = bL
		goto u
	}
	if ao == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	bM = l1 + 24
	ap = Fn2929(m, bM, b+16)
	a = m.M
	bN = 6
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aP) < uint32(aQ) {
		goto au
	}
	S = aP
	T = ao
	U = al
	V = bF
	W = bN
	goto n
G:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = de + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ak) <= uint32(aK) {
		aM = aK
		goto av
	}
	bB = b + 148
	df = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = aK
aw:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(df+A))))
	bC = aL + -9
	if 23 < uint32(bC) {
		goto s
	}
	if int32(1)<<(uint(bC)%32)&8388627 == 0 {
		goto s
	}
	bD = A + 1
	if ak != bD {
		A = bD
		goto aw
	}
	aM = ak
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aM
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dg != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	da = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+96, c9, da, db, l1, base.B2i32(dc == 2))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dd != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	cQ = bA
	goto r
I:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = O + 5
	v = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = O + 4
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c8 = base.B2i32(uint32(k) <= uint32(Q))
	if uint32(k) <= uint32(Q) {
		goto k
	}
	if uint32(v) <= uint32(aj) {
		goto al
	}
	goto k
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = ag + 4
	t = ag + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = ag + 3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c7 = base.B2i32(uint32(u) <= uint32(N))
	if uint32(u) <= uint32(N) {
		goto j
	}
	if uint32(t) <= uint32(ah) {
		goto an
	}
	goto j
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = ad + 4
	r = ad + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ad + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c6 = base.B2i32(uint32(s) <= uint32(L))
	if uint32(s) <= uint32(L) {
		goto i
	}
	if uint32(r) <= uint32(ae) {
		goto ap
	}
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	if aJ != -1 {
		goto ak
	}
	cQ = aI
	goto r
au:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = aP
ay:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aS))))
	aT = aq + -9
	if 23 < uint32(aT) {
		goto az
	}
	if int32(1)<<(uint(aT)%32)&8388627 != 0 {
		goto aA
	}
az:
	aU = b + 96
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bP == 0 {
		goto aB
	}
	dm = bP + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dm)
	Fn2908(m, aU, l1, aq)
	a = m.M
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	do = dn + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(do)
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bR == -1 {
		goto aD
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	S = dq
	T = bQ
	U = base.I32_wrap_i64(int64(uint64(c1) >> 32))
	V = base.I32_wrap_i64(c1)
	W = bR
	goto n
aE:
	az = al
	a8 = R
	a9 = bE
	goto m
as:
	bO = B + 1
	if al != bO {
		B = bO
		goto ar
	}
	goto aE
at:
	ey = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ez
	if uint32(am) <= uint32(an) {
		aO = an
		goto z
	}
	C = an
aF:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bH+C))))
	switch dl + -9 {
	case 0, 1, 4, 23:
		goto aG
	default:
	case 49:
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	bJ = C
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ
	goto y
aH:
	eA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	bJ = aO
	goto aI
aJ:
	aO = am
	goto z
aG:
	bI = C + 1
	if am != bI {
		C = bI
		goto aF
	}
	goto aJ
aD:
	Fn2931(m, w, ap, bQ)
	a = m.M
	bS = aR
	bT = aq
aK:
	e = b + 96
	dr = m.G0
	i = dr - 32
	m.G0 = i
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(D) <= uint32(aW) {
		bY = aW
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aW
aL:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+E))))
	switch bV + -9 {
	case 0, 1, 4, 23:
		goto aM
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto aN
	case 35:
		goto aO
	default:
	}
	if bV == 125 {
		goto aP
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = i + 32
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 == -1 {
		goto aQ
	}
	n = bZ
	o = ar
	p = base.I32_wrap_i64(int64(uint64(bx) >> 32))
	q = base.I32_wrap_i64(bx)
	h = b0
	goto b
aR:
	S = aQ
	T = aT
	U = aR
	V = aq
	W = bN
	goto n
aA:
	aV = aS + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aV
	if aQ != aV {
		aS = aV
		goto ay
	}
	goto aR
aB:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 22
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = dp
	goto aC
B:
	if bW == 125 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
aT:
	bY = D
	goto A
aM:
	a0 = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	if D != a0 {
		E = a0
		goto aL
	}
	goto aT
aP:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	goto c
aO:
	aX = E + 1
	if uint32(D) <= uint32(aX) {
		aZ = aX
		goto C
	}
	l = aX
aU:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bU+l))))
	aY = bW + -9
	if 25 < uint32(aY) {
		goto B
	}
	if int32(1)<<(uint(aY)%32)&8388627 != 0 {
		goto aV
	}
	if aY != 25 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	Fn2928(m, i+12, c, l1)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ds != -1 {
		dt = *(*int32)(unsafe.Add(a, uint32(i)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = dt
		eC = *(*int64)(unsafe.Add(a, uint32(i)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(i)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = eD
		goto c
	}
	eE = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	goto c
aW:
	aZ = D
	goto C
aV:
	bX = l + 1
	if uint32(bX) < uint32(D) {
		l = bX
		goto aU
	}
	goto aW
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	goto c
aQ:
	if ar == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = Fn2929(m, bM, b+56)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a1) < uint32(a2)) {
		cc = a1
		cd = ar
		ce = bS
		cf = bT
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = a1
aX:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a4))))
	a5 = at + -9
	if 23 < uint32(a5) {
		goto aY
	}
	if int32(1)<<(uint(a5)%32)&8388627 != 0 {
		goto aZ
	}
aY:
	a6 = b + 96
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b1 == 0 {
		goto a0
	}
	du = b1 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(du)
	Fn2908(m, a6, l1, at)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dw = dv + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dw)
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b3 != -1 {
		c2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		dy = *(*int32)(unsafe.Add(a, uint32(b)+112))
		au = dy
		av = b2
		aw = base.I32_wrap_i64(int64(uint64(c2) >> 32))
		ax = base.I32_wrap_i64(c2)
		ay = b3
		goto w
	}
	Fn2931(m, w, as, b2)
	a = m.M
	bS = a3
	bT = at
	goto aK
a2:
	cc = a2
	cd = a5
	ce = a3
	cf = at
	goto x
aZ:
	a7 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a7
	if a2 != a7 {
		a4 = a7
		goto aX
	}
	goto a2
a0:
	*(*int32)(unsafe.Add(a, uint32(a6))) = 22
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = dx
	goto a1
ag:
	az = B
	a8 = R
	a9 = 17
	goto m
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cq != 0 {
		goto a3
	}
	aD = A
	I = 22
	aE = ak
	aG = bw
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if d8 == 0 {
		goto D
	}
	if 9 < uint32(I) {
		goto D
	}
	if int32(1)<<(uint(I)%32)&888 != 0 {
		goto a4
	}
D:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d9
	eI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eJ
	Fn284(m, b+16)
	a = m.M
	goto a
E:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eO
	Fn2937(m, b+56, b+96)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ea == 0 {
		goto a5
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eS
	aF = b + 140
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cP = 0
	ec = m.G0
	f = ec - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ed + 524284
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	ee = Fn435(m, b+96, f+12)
	a = m.M
	if ee == cP {
		goto a6
	}
	bk = m.G1
	Fn223(m, bk+461777, 55, f+31, bk+524308, bk+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	cr = -1
	dR = cq + cr
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dR)
	Fn2908(m, b+96, l1, aL)
	a = m.M
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cs = dS + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cs)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ct != cr {
		dT = *(*int32)(unsafe.Add(a, uint32(b)+112))
		eG = *(*int64)(unsafe.Add(a, uint32(b)+104))
		aD = dT
		I = ct
		aE = ba
		aG = eG
		goto o
	}
	j = b + 16
	aA = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if uint32(aA) < 9 {
		goto a7
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cu != aA {
		bb = cu
		goto a8
	}
	Fn2935(m, j)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = dU
a8:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bb + 1
	dV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(dV+bb<<2))) = ba
a9:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bd) < uint32(cy) {
		goto ba
	}
	x = bd
	y = 3
	z = bz
d:
	aD = x
	I = y
	aE = z&255<<8 | 1
	aG = bw
	goto o
a7:
	cv = b + 20
	if aA == 8 {
		goto bb
	}
	bc = b + 52
	cw = aA
	cx = cv
bc:
	*(*int32)(unsafe.Add(a, uint32(cx+cw<<2))) = ba
	dY = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dY + 1
	goto a9
bb:
	Fn2935(m, j)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = cv
	cw = dW
	cx = dX
	goto bc
ba:
	cz = b + 20
	cA = bd
	F = cy
	be = cs
	G = bz
bd:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = cA
be:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+H))))
	switch cC + -9 {
	case 0, 1, 4, 23:
		goto bf
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bg
	case 35:
		goto bh
	default:
	}
	if cC == 93 {
		goto bi
	}
bg:
	x = H
	y = 8
	z = G
	goto d
bj:
	x = bj
	y = 3
	z = Y
	goto d
F:
	if Y != 93 {
		goto bk
	}
	x = X
	y = 19
	z = G
	goto d
bi:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H + 1
	goto E
bh:
	aB = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aB
	cD = 6
	if uint32(F) <= uint32(aB) {
		x = aB
		y = cD
		z = G
		goto d
	}
	X = aB
bl:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(cB+X))))
	cE = Y + -9
	if 23 < uint32(cE) {
		goto F
	}
	if int32(1)<<(uint(cE)%32)&8388627 == 0 {
		goto F
	}
	bg = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bg
	if F != bg {
		X = bg
		goto bl
	}
	x = F
	y = cD
	z = G
	goto d
bm:
	x = F
	y = 3
	z = G
	goto d
bf:
	bf = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bf
	if F != bf {
		H = bf
		goto be
	}
	goto bm
bk:
	if be&255 != 0 {
		goto bn
	}
	cI = X
	cJ = 22
bo:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = cI
	I = cJ
	aE = d2
	aG = eH
	goto o
bp:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(aC) < 9 {
		goto bq
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cL != aC {
		bh = cL
		goto br
	}
	Fn2935(m, b+16)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = d3
br:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d4+bh<<2))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh + 1
bs:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bj) < uint32(cO) {
		cA = bj
		F = cO
		be = cG
		G = Y
		goto bd
	}
	goto bj
bn:
	cF = -1
	dZ = be + cF
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dZ)
	Fn2908(m, b+96, l1, Y)
	a = m.M
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cG = d0 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cH == cF {
		goto bp
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cI = d1
	cJ = cH
	goto bo
bq:
	if aC != 8 {
		cM = aC
		bi = b + 52
		cN = cz
		goto bt
	}
	Fn2935(m, b+16)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cM = d5
	bi = cz
	cN = d6
bt:
	*(*int32)(unsafe.Add(a, uint32(cN+cM<<2))) = cK
	d7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = d7 + 1
	goto bs
a4:
	Fn2936(m, b+96)
	a = m.M
	goto E
a5:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eh
	goto a
bu:
	Fn656(m, b+96)
	a = m.M
	eU = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	eg = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eg
	goto a
a6:
	ef = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ef
	eT = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = eb
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	m.G0 = f + 32
	goto bu
Z:
	bl = k
	goto aa
l:
	J = 6
	K = bl
	goto e
ab:
	cR = 6
	goto ac
ad:
	cS = aj
	goto ae
T:
	bq = u
	goto U
q:
	Z = 6
	aa = bq
	goto g
V:
	cU = 6
	goto W
X:
	cV = ah
	goto Y
N:
	bt = s
	goto O
p:
	ab = 6
	ac = bt
	goto f
P:
	cX = 6
	goto Q
R:
	cY = ae
	goto S
}
func Fn2909(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bz, c4, b, aH, c5, ad, ae, r, af, L, s, c6, ag, ah, t, ai int32
	var N, u, c7, O, aj, v, P, Q, k, c8, c9, da, db, dc, aI, bA int32
	var aJ, dd, de, aK, ak, bB, df, A, aL, bC, bD, aM, dg, w, bE, dh int32
	var aN, al, c, bF, B, bG, R, g, di, d, bH, am, dj, an, dk, C int32
	var dl, bI, aO, bJ, bK, ao, bL, bM, ap, bN, aP, aQ, bO, aR, aS, aq int32
	var aT, aU, bP, dm, dn, do, dp, bQ, bR, dq, aV, bS, bT, e, dr, i int32
	var aW, D, bU, E, bV, aX, l, bW, aY, ds, dt, bX, aZ, a0, bY, bZ int32
	var ar, b0, as, a1, a2, a3, a4, at, a5, a6, b1, du, dv, dw, dx, b2 int32
	var b3, dy, a7, b4, dz, dA, dB, b5, dC, dD, b6, dE, dF, dG, b7, dH int32
	var dI, dJ, dK, b8, dL, dM, b9, ca, cb, dN, dO, cc, cd, ce, cf, au int32
	var av, aw, ax, ay, cg, ch, S, T, U, V, W, ci, cj, az, a8, a9 int32
	var ck, cl, cm, n, o, p, q, h, dP, cn, co, dQ, cp, cq, cr, dR int32
	var dS, cs, ba, ct, dT, j, aA, cu, dU, bb, dV, cv, dW, dX, bc, cw int32
	var cx, dY, bd, cy, cz, cA, F, be, G, cB, H, cC, bf, aB, cD, X int32
	var Y, cE, bg, cF, dZ, d0, cG, cH, d1, cI, cJ, d2, cK, aC, cL, d3 int32
	var bh, d4, d5, d6, cM, bi, cN, d7, bj, cO, x, y, z, aD, I, aE int32
	var d8, d9, ea, aF, eb, cP, ec, f, ed, ee, bk, ef, eg, eh, cQ, ei int32
	var ej, bl, bm, ek, bn, el, bo, em, bp, en, cR, cS, J, K, bq, cT int32
	var eo, br, ep, bs, eq, cU, cV, Z, aa, bt, cW, er, bu, es, bv, et int32
	var cX, cY, ab, ac int32
	var bw, cZ, eu, ev, ew, ex, ey, ez, eA, eB, c0, c1, eC, eD, eE, eF int64
	var bx, c2, c3, by, eG, eH, aG, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW int64
	_, _, _, _, _, _ = c6, c7, c8, en, eq, et
	bz = 0
	bw = 0
	c4 = m.G0
	b = c4 - 160
	m.G0 = b
	aH = l2 & 255
	switch aH + -91 {
	case 0:
		goto G
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto H
	case 11:
		goto I
	case 19:
		goto J
	case 25:
		goto K
	case 32:
		goto L
	default:
	}
	if aH == 34 {
		goto M
	}
H:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2941(m, l0, l1+12, l2, c5)
	a = m.M
a:
	m.G0 = b + 160
	return
i:
	if uint32(r) < uint32(s) {
		goto N
	}
	bt = r
O:
	if uint32(s) <= uint32(r) {
		goto p
	}
	cW = 10
	er = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if er != 117 {
		ab = cW
		ac = r
		goto f
	}
	bu = ad + 2
	if uint32(s) <= uint32(bu) {
		goto p
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(af+bu))))
	if es != 108 {
		ab = cW
		ac = bu
		goto f
	}
	if uint32(s) <= uint32(L) {
		ab = 6
		ac = bt
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(af+L))))
	et = base.B2i32(bv == 108)
	if bv == 108 {
		goto P
	}
	cX = 10
Q:
	if bv == 108 {
		goto R
	}
	cY = L
S:
	ab = cX
	ac = cY
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
j:
	if uint32(t) < uint32(u) {
		goto T
	}
	bq = t
U:
	if uint32(u) <= uint32(t) {
		goto q
	}
	cT = 10
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ai+t))))
	if eo != 114 {
		Z = cT
		aa = t
		goto g
	}
	br = ag + 2
	if uint32(u) <= uint32(br) {
		goto q
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(ai+br))))
	if ep != 117 {
		Z = cT
		aa = br
		goto g
	}
	if uint32(u) <= uint32(N) {
		Z = 6
		aa = bq
		goto g
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ai+N))))
	eq = base.B2i32(bs == 101)
	if bs == 101 {
		goto V
	}
	cU = 10
W:
	if bs == 101 {
		goto X
	}
	cV = N
Y:
	Z = cU
	aa = cV
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
k:
	if uint32(v) < uint32(k) {
		goto Z
	}
	bl = v
aa:
	if uint32(k) <= uint32(v) {
		goto l
	}
	bm = 10
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(P+v))))
	if ek != 97 {
		J = bm
		K = v
		goto e
	}
	bn = O + 2
	if uint32(k) <= uint32(bn) {
		goto l
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(P+bn))))
	if el != 108 {
		J = bm
		K = bn
		goto e
	}
	bo = O + 3
	if uint32(k) <= uint32(bo) {
		goto l
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(P+bo))))
	if em != 115 {
		J = bm
		K = bo
		goto e
	}
	if uint32(k) <= uint32(Q) {
		J = 6
		K = bl
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	en = base.B2i32(bp == 101)
	if bp == 101 {
		goto ab
	}
	cR = 10
ac:
	if bp == 101 {
		goto ad
	}
	cS = Q
ae:
	J = cR
	K = cS
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
r:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = eW
	ei = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cQ
	ej = Fn2929(m, l1+24, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ej
	goto a
s:
	if aL != 93 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	dQ = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dQ
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
b:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dP == 0 {
		goto t
	}
	if 9 < uint32(h) {
		goto t
	}
	if int32(1)<<(uint(h)%32)&888 != 0 {
		goto h
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	cn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cn {
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = co
	if co != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
u:
	n = ck
	o = cl
	p = base.I32_wrap_i64(int64(uint64(by) >> 32))
	q = base.I32_wrap_i64(by)
	h = cm
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az
	ck = az
	cl = a8
	by = bw
	cm = a9
	goto u
v:
	if bG != 125 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B + 1
	goto h
n:
	ci = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ci {
		n = S
		o = T
		p = U
		q = V
		h = W
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cj
	if cj != 0 {
		n = S
		o = T
		p = U
		q = V
		h = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	n = S
	o = T
	p = U
	q = V
	h = W
	goto b
w:
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cg {
		n = au
		o = av
		p = aw
		q = ax
		h = ay
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ch
	if ch != 0 {
		n = au
		o = av
		p = aw
		q = ax
		h = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	n = au
	o = av
	p = aw
	q = ax
	h = ay
	goto b
x:
	au = cc
	av = cd
	aw = ce
	ax = cf
	ay = 6
	goto w
ah:
	dO = m.G1
	Fn167(m, dO+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dN = m.G1
	Fn167(m, dN+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	ca = 0
	cb = m.Env.PyList_New(m, ca)
	a = m.M
	if cb == ca {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cb
	goto a
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	goto a
al:
	dJ = *(*int32)(unsafe.Add(a, uint32(P+v)))
	if dJ != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aj
	dK = m.G31
	b8 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < b8 {
		goto am
	}
	dL = m.G31
	*(*int32)(unsafe.Add(a, uint32(dL))) = b8 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dM = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dM
	goto a
an:
	b6 = ai + t
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(b6+2))))
	if dE|dF<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ah
	dG = m.G19
	b7 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < b7 {
		goto ao
	}
	dH = m.G19
	*(*int32)(unsafe.Add(a, uint32(dH))) = b7 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dI = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dI
	goto a
ap:
	b4 = af + r
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b4+2))))
	if dz|dA<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	dB = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < b5 {
		goto aq
	}
	dC = m.G15
	*(*int32)(unsafe.Add(a, uint32(dC))) = b5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dD = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dD
	goto a
L:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto ai
	}
	bE = 4
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aN = dh + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(al) <= uint32(aN) {
		az = aN
		a8 = aH
		a9 = bE
		goto m
	}
	c = l1 + 12
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aN
ar:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+B))))
	R = bG + -9
	if 25 < uint32(R) {
		goto v
	}
	if int32(1)<<(uint(R)%32)&8388627 != 0 {
		goto as
	}
	if R != 25 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	g = b + 96
	di = m.G0
	d = di - 48
	m.G0 = d
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, d+24, bH, am, dj, l1, 0)
	a = m.M
	eu = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ev
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dk != 1 {
		goto at
	}
	ew = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ex
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
y:
	m.G0 = d + 48
	bK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bL != -1 {
		ck = bK
		cl = ao
		by = c0
		cm = bL
		goto u
	}
	if ao == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	bM = l1 + 24
	ap = Fn2929(m, bM, b+16)
	a = m.M
	bN = 6
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aP) < uint32(aQ) {
		goto au
	}
	S = aP
	T = ao
	U = al
	V = bF
	W = bN
	goto n
G:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aK = de + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ak) <= uint32(aK) {
		aM = aK
		goto av
	}
	bB = b + 148
	df = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = aK
aw:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(df+A))))
	bC = aL + -9
	if 23 < uint32(bC) {
		goto s
	}
	if int32(1)<<(uint(bC)%32)&8388627 == 0 {
		goto s
	}
	bD = A + 1
	if ak != bD {
		A = bD
		goto aw
	}
	aM = ak
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aM
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dg != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
M:
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	da = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+96, c9, da, db, l1, base.B2i32(dc == 2))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dd != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	cQ = bA
	goto r
I:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = O + 5
	v = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = O + 4
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c8 = base.B2i32(uint32(k) <= uint32(Q))
	if uint32(k) <= uint32(Q) {
		goto k
	}
	if uint32(v) <= uint32(aj) {
		goto al
	}
	goto k
K:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = ag + 4
	t = ag + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = ag + 3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c7 = base.B2i32(uint32(u) <= uint32(N))
	if uint32(u) <= uint32(N) {
		goto j
	}
	if uint32(t) <= uint32(ah) {
		goto an
	}
	goto j
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = ad + 4
	r = ad + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ad + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c6 = base.B2i32(uint32(s) <= uint32(L))
	if uint32(s) <= uint32(L) {
		goto i
	}
	if uint32(r) <= uint32(ae) {
		goto ap
	}
	goto i
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cZ
	if aJ != -1 {
		goto ak
	}
	cQ = aI
	goto r
au:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = aP
ay:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aR+aS))))
	aT = aq + -9
	if 23 < uint32(aT) {
		goto az
	}
	if int32(1)<<(uint(aT)%32)&8388627 != 0 {
		goto aA
	}
az:
	aU = b + 96
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bP == 0 {
		goto aB
	}
	dm = bP + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dm)
	Fn2909(m, aU, l1, aq)
	a = m.M
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	do = dn + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(do)
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bR == -1 {
		goto aD
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	S = dq
	T = bQ
	U = base.I32_wrap_i64(int64(uint64(c1) >> 32))
	V = base.I32_wrap_i64(c1)
	W = bR
	goto n
aE:
	az = al
	a8 = R
	a9 = bE
	goto m
as:
	bO = B + 1
	if al != bO {
		B = bO
		goto ar
	}
	goto aE
at:
	ey = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ez
	if uint32(am) <= uint32(an) {
		aO = an
		goto z
	}
	C = an
aF:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bH+C))))
	switch dl + -9 {
	case 0, 1, 4, 23:
		goto aG
	default:
	case 49:
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	bJ = C
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ
	goto y
aH:
	eA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = eB
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	bJ = aO
	goto aI
aJ:
	aO = am
	goto z
aG:
	bI = C + 1
	if am != bI {
		C = bI
		goto aF
	}
	goto aJ
aD:
	Fn2931(m, w, ap, bQ)
	a = m.M
	bS = aR
	bT = aq
aK:
	e = b + 96
	dr = m.G0
	i = dr - 32
	m.G0 = i
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(D) <= uint32(aW) {
		bY = aW
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aW
aL:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU+E))))
	switch bV + -9 {
	case 0, 1, 4, 23:
		goto aM
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto aN
	case 35:
		goto aO
	default:
	}
	if bV == 125 {
		goto aP
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = i + 32
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 == -1 {
		goto aQ
	}
	n = bZ
	o = ar
	p = base.I32_wrap_i64(int64(uint64(bx) >> 32))
	q = base.I32_wrap_i64(bx)
	h = b0
	goto b
aR:
	S = aQ
	T = aT
	U = aR
	V = aq
	W = bN
	goto n
aA:
	aV = aS + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aV
	if aQ != aV {
		aS = aV
		goto ay
	}
	goto aR
aB:
	*(*int32)(unsafe.Add(a, uint32(aU))) = 22
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = dp
	goto aC
B:
	if bW == 125 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
aT:
	bY = D
	goto A
aM:
	a0 = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0
	if D != a0 {
		E = a0
		goto aL
	}
	goto aT
aP:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	goto c
aO:
	aX = E + 1
	if uint32(D) <= uint32(aX) {
		aZ = aX
		goto C
	}
	l = aX
aU:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bU+l))))
	aY = bW + -9
	if 25 < uint32(aY) {
		goto B
	}
	if int32(1)<<(uint(aY)%32)&8388627 != 0 {
		goto aV
	}
	if aY != 25 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	Fn2928(m, i+12, c, l1)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ds != -1 {
		dt = *(*int32)(unsafe.Add(a, uint32(i)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = dt
		eC = *(*int64)(unsafe.Add(a, uint32(i)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(i)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = eD
		goto c
	}
	eE = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eF
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	goto c
aW:
	aZ = D
	goto C
aV:
	bX = l + 1
	if uint32(bX) < uint32(D) {
		l = bX
		goto aU
	}
	goto aW
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	goto c
aQ:
	if ar == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = Fn2929(m, bM, b+56)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a1) < uint32(a2)) {
		cc = a1
		cd = ar
		ce = bS
		cf = bT
		goto x
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = a1
aX:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a3+a4))))
	a5 = at + -9
	if 23 < uint32(a5) {
		goto aY
	}
	if int32(1)<<(uint(a5)%32)&8388627 != 0 {
		goto aZ
	}
aY:
	a6 = b + 96
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b1 == 0 {
		goto a0
	}
	du = b1 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(du)
	Fn2909(m, a6, l1, at)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dw = dv + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dw)
a1:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b3 != -1 {
		c2 = *(*int64)(unsafe.Add(a, uint32(b)+104))
		dy = *(*int32)(unsafe.Add(a, uint32(b)+112))
		au = dy
		av = b2
		aw = base.I32_wrap_i64(int64(uint64(c2) >> 32))
		ax = base.I32_wrap_i64(c2)
		ay = b3
		goto w
	}
	Fn2931(m, w, as, b2)
	a = m.M
	bS = a3
	bT = at
	goto aK
a2:
	cc = a2
	cd = a5
	ce = a3
	cf = at
	goto x
aZ:
	a7 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a7
	if a2 != a7 {
		a4 = a7
		goto aX
	}
	goto a2
a0:
	*(*int32)(unsafe.Add(a, uint32(a6))) = 22
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = dx
	goto a1
ag:
	az = B
	a8 = R
	a9 = 17
	goto m
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cq != 0 {
		goto a3
	}
	aD = A
	I = 22
	aE = ak
	aG = bw
o:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if d8 == 0 {
		goto D
	}
	if 9 < uint32(I) {
		goto D
	}
	if int32(1)<<(uint(I)%32)&888 != 0 {
		goto a4
	}
D:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d9
	eI = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eJ
	Fn284(m, b+16)
	a = m.M
	goto a
E:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eO
	Fn2937(m, b+56, b+96)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ea == 0 {
		goto a5
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eS
	aF = b + 140
	eb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cP = 0
	ec = m.G0
	f = ec - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ed + 524284
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	ee = Fn435(m, b+96, f+12)
	a = m.M
	if ee == cP {
		goto a6
	}
	bk = m.G1
	Fn223(m, bk+461777, 55, f+31, bk+524308, bk+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	cr = -1
	dR = cq + cr
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dR)
	Fn2909(m, b+96, l1, aL)
	a = m.M
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cs = dS + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cs)
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ct != cr {
		dT = *(*int32)(unsafe.Add(a, uint32(b)+112))
		eG = *(*int64)(unsafe.Add(a, uint32(b)+104))
		aD = dT
		I = ct
		aE = ba
		aG = eG
		goto o
	}
	j = b + 16
	aA = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if uint32(aA) < 9 {
		goto a7
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cu != aA {
		bb = cu
		goto a8
	}
	Fn2935(m, j)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bb = dU
a8:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bb + 1
	dV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(dV+bb<<2))) = ba
a9:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bd) < uint32(cy) {
		goto ba
	}
	x = bd
	y = 3
	z = bz
d:
	aD = x
	I = y
	aE = z&255<<8 | 1
	aG = bw
	goto o
a7:
	cv = b + 20
	if aA == 8 {
		goto bb
	}
	bc = b + 52
	cw = aA
	cx = cv
bc:
	*(*int32)(unsafe.Add(a, uint32(cx+cw<<2))) = ba
	dY = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = dY + 1
	goto a9
bb:
	Fn2935(m, j)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bc = cv
	cw = dW
	cx = dX
	goto bc
ba:
	cz = b + 20
	cA = bd
	F = cy
	be = cs
	G = bz
bd:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = cA
be:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(cB+H))))
	switch cC + -9 {
	case 0, 1, 4, 23:
		goto bf
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bg
	case 35:
		goto bh
	default:
	}
	if cC == 93 {
		goto bi
	}
bg:
	x = H
	y = 8
	z = G
	goto d
bj:
	x = bj
	y = 3
	z = Y
	goto d
F:
	if Y != 93 {
		goto bk
	}
	x = X
	y = 19
	z = G
	goto d
bi:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H + 1
	goto E
bh:
	aB = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aB
	cD = 6
	if uint32(F) <= uint32(aB) {
		x = aB
		y = cD
		z = G
		goto d
	}
	X = aB
bl:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(cB+X))))
	cE = Y + -9
	if 23 < uint32(cE) {
		goto F
	}
	if int32(1)<<(uint(cE)%32)&8388627 == 0 {
		goto F
	}
	bg = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bg
	if F != bg {
		X = bg
		goto bl
	}
	x = F
	y = cD
	z = G
	goto d
bm:
	x = F
	y = 3
	z = G
	goto d
bf:
	bf = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bf
	if F != bf {
		H = bf
		goto be
	}
	goto bm
bk:
	if be&255 != 0 {
		goto bn
	}
	cI = X
	cJ = 22
bo:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+104))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = cI
	I = cJ
	aE = d2
	aG = eH
	goto o
bp:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(aC) < 9 {
		goto bq
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cL != aC {
		bh = cL
		goto br
	}
	Fn2935(m, b+16)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bh = d3
br:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d4+bh<<2))) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh + 1
bs:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bj) < uint32(cO) {
		cA = bj
		F = cO
		be = cG
		G = Y
		goto bd
	}
	goto bj
bn:
	cF = -1
	dZ = be + cF
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dZ)
	Fn2909(m, b+96, l1, Y)
	a = m.M
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cG = d0 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cH == cF {
		goto bp
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cI = d1
	cJ = cH
	goto bo
bq:
	if aC != 8 {
		cM = aC
		bi = b + 52
		cN = cz
		goto bt
	}
	Fn2935(m, b+16)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cM = d5
	bi = cz
	cN = d6
bt:
	*(*int32)(unsafe.Add(a, uint32(cN+cM<<2))) = cK
	d7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = d7 + 1
	goto bs
a4:
	Fn2936(m, b+96)
	a = m.M
	goto E
a5:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eh
	goto a
bu:
	Fn656(m, b+96)
	a = m.M
	eU = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eV
	eg = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eg
	goto a
a6:
	ef = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ef
	eT = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = eT
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = eb
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	m.G0 = f + 32
	goto bu
Z:
	bl = k
	goto aa
l:
	J = 6
	K = bl
	goto e
ab:
	cR = 6
	goto ac
ad:
	cS = aj
	goto ae
T:
	bq = u
	goto U
q:
	Z = 6
	aa = bq
	goto g
V:
	cU = 6
	goto W
X:
	cV = ah
	goto Y
N:
	bt = s
	goto O
p:
	ab = 6
	ac = bt
	goto f
P:
	cX = 6
	goto Q
R:
	cY = ae
	goto S
}
func Fn2940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2908(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2942(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 22
		f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
		return
	}
	c = b + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(c)
	Fn2909(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cl, e, d, cm, cn, co, aK, cp, aL, aM, cq, Y, cr, i, aN, aO int32
	var cs, Z, ct, c, I, aP, J, aQ, aR, cu, t, aa, aS, aT, cv, aU int32
	var aV, ab, ac, cw, cx, cy, cz, cA, cB, w, aW, b, aX, cC, ad, g int32
	var K, aY, ae, cD, aZ, cE, cF, cG, cH, cI, cJ, L, cK, a0, cL, cM int32
	var cN, cO, cP, N, cQ, cR, cS, cT, O, cU, cV, cW, cX, cY, cZ, af int32
	var c0, a1, c1, c2, c3, c4, P, c5, c6, c7, c8, ag, c9, a2, da, db int32
	var a3, Q, dc, dd, de, df, R, dg, dh, di, dj, ah, dk, a4, dl, dm int32
	var S, dn, do, dp, dq, ai, dr, a5, ds, dt, x, a6, du, dv, a7, dw int32
	var a8, a9, dx, ba, aj, z, h, bb, bc, bd, dy, dz, be, j, bf, bg int32
	var dA, dB, dC, dD, bh, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, ak, al, bi, am, dS, A, dT, bj, bk, an, dU, ao, dV int32
	var f, dW, dX, dY, dZ, d0, d1, bl, d2, p, d3, ap, bm, d4, aq, d5 int32
	var d6, d7, d8, d9, ea, eb, ar, as, at, bn, au, av, ec, k, bo, bp int32
	var ed, bq, br, ee, ef, B, bs, eg, bt, bu, C, eh, T, bv, ei, u int32
	var aw, bw, ax, bx, ej, by, ay, az, ek, el, em, en, eo, D, bz, bA int32
	var bB, aA, bC, bD, U, bE, bF, bG, bH, E, ep, V, aB, bI, y, F int32
	var bJ, eq, er, l, aC, W, bK, es, bL, bM, et, bN, aD, eu, ev, bO int32
	var ew, bP, ex, aE, ey, n, bQ, bR, ez, aF, eA, o, bS, bT, eB, bU int32
	var eC, eD, bV, q, eE, eF, eG, bW, aG, eH, X, eI, v, aH, bX, eJ int32
	var bY, aI, eK, eL, eM, eN, eO, bZ, eP, eQ, b0, b1, G, b2, eR, b3 int32
	var eS, aJ, eT, b4, eU, r, eV, H, b5, eW, eX, b6, s, eY, eZ, e0 int32
	var b7 int32
	var b8, b9, ca, cb, cc, cd, e1, ce, cf, cg, e2, e3, e4, e5, e6, e7 int64
	var ch, ci, cj, ck int64
	cl = m.G0
	e = cl - 48
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch l2 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+640))
	Z = cn + 308
j:
	ct = *(*int32)(unsafe.Add(a, uint32(Z)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int64)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 4294967296
	I = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b9
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	aP = base.I32_wrap_i64(b9)
	if 8 < uint32(aP-I) {
		w = I
		aW = aP
		goto k
	}
	J = e + 24
	aQ = 9
	aR = 1
	cu = m.G0
	t = cu - 16
	m.G0 = t
	aa = aQ + I
	if uint32(aQ) <= uint32(aa) {
		goto E
	}
	aS = 0
	Fn257(m, aS, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b7 = m.G1
	Fn217(m, b7+207452, 89, b7+530184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = e + 48
	return
D:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+89)))
	if co == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
C:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+640))
	Z = cm + 304
	goto j
F:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+640))
	cp = *(*int32)(unsafe.Add(a, uint32(aK)+348))
	if uint32(l3) < uint32(cp) {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+644))
	aM = int32(1) << (uint(aL) % 32)
	if !(27 <= uint32(aL&31)) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(int64(aM) | int64(int32(1073741824)))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(aM)
	Y = m.G1
	cr = m.G0
	i = cr - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 475794
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Y + 530088
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e + 24
	aN = m.G2
	b8 = 32
	aO = 8
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = base.I64_extend_i32_u(aN+28)<<(uint(b8)%64) | base.I64_extend_i32_u(i+aO)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = base.I64_extend_i32_u(aN+aO)<<(uint(b8)%64) | base.I64_extend_i32_u(i)
	cs = m.G1
	Fn217(m, cs+3518, i+16, Y+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cq = *(*int32)(unsafe.Add(a, uint32(aK)+344))
	Z = cq + l3<<2
	goto j
k:
	b = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aX = b + w
	*(*int64)(unsafe.Add(a, uint32(aX))) = 0
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(aX)+8)) = uint8(cC)
	ad = *(*int32)(unsafe.Add(a, uint32(d)+640))
	g = *(*int32)(unsafe.Add(a, uint32(ad)+312))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+352)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+356)))
	switch l4 & 255 {
	default:
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto K
	case 5:
		goto L
	}
	if g&262080 == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ae)
	cD = int32(uint32(ae) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cD)
	aZ = ae | 81920
	cE = int32(uint32(aZ) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cE)
	cF = int32(uint32(aZ) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cF)
a:
	x = w + 9
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = a6
	du = *(*int32)(unsafe.Add(a, uint32(d)+640))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+1))
	a7 = c + 48
	Fn3173(m, du, ct, dv, c+152, a7)
	a = m.M
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dw&2 == a6 {
		goto M
	}
	a8 = w & 3
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = a8
	if a8 != 0 {
		goto N
	}
	if uint32(w) <= 3 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+9)) = int32(uint32(w+-4) >> 2)
M:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aW
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = a9
	dx = *(*int32)(unsafe.Add(a, uint32(d)+640))
	Fn3174(m, dx, a7, e+24)
	a = m.M
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	h = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bb = Fn3175(m, c, z, h)
	a = m.M
	if bb == a9 {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bd
	dy = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = z
	dz = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aj
	if dz == bd {
		G = bc
		goto m
	}
	b0 = dy
	b1 = bc
Q:
	m.Env.Free(m, b0)
	a = m.M
	G = b1
m:
	b2 = G & 134217727
	eR = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(eR) <= uint32(b2) {
		goto l
	}
	b3 = -1
	eS = *(*int32)(unsafe.Add(a, uint32(d)+644))
	if b2&int32(int64(b3<<(uint(eS)%32))^int64(b3)) != 0 {
		goto l
	}
	aJ = l4 & 255
	switch l2 {
	default:
		H = aJ
	case 1:
		goto R
	case 2:
		goto S
	}
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if uint32(H) < uint32(b5) {
		goto T
	}
	eW = m.G1
	eX = m.G0
	b6 = 32
	s = eX - b6
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	eY = m.G2
	ck = base.I64_extend_i32_u(eY+b6) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ck | base.I64_extend_i32_u(s+8)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ck | base.I64_extend_i32_u(s+12)
	eZ = m.G1
	Fn217(m, eZ+1375, s+16, eW+530216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+32))
	w = cB
	aW = cA
	goto k
E:
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	cv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aU = 8
	aV = aT << 1
	if uint32(aa) < uint32(aV) {
		goto V
	}
	ab = aa
W:
	if uint32(ab) < uint32(aU) {
		goto X
	}
	ac = ab
Y:
	Fn3157(m, t+4, aT, cv, ac, aR, aR)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if cw != 1 {
		goto Z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, cx, cy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ab = aV
	goto W
X:
	ac = aU
	goto Y
Z:
	cz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = cz
	m.G0 = t + 16
	goto U
o:
	if g&60 == 0 {
		goto aa
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+1))
	dn = int32(uint32(S) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dn)
	do = int32(uint32(S) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(do)
	dp = int32(uint32(S) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dp)
	dq = S | 20
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dq)
aa:
	if g&262080 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ai)
	dr = int32(uint32(ai) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dr)
	a5 = ai | 81920
	ds = int32(uint32(a5) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ds)
	dt = int32(uint32(a5) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dt)
	goto a
c:
	if g&262080 == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ah)
	dk = int32(uint32(ah) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dk)
	a4 = ah | 81920
	dl = int32(uint32(a4) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dl)
	dm = int32(uint32(a4) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dm)
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+1))
	dc = int32(uint32(Q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dc)
	dd = int32(uint32(Q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dd)
	de = int32(uint32(Q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(de)
	df = a3 | Q
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(df)
	if K != 10 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+1))
	dg = int32(uint32(R) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dg)
	dh = int32(uint32(R) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dh)
	di = int32(uint32(R) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(di)
	dj = R | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dj)
	goto c
q:
	if g&60 == 0 {
		goto c
	}
	a3 = 4
	goto p
e:
	if g&4 != 0 {
		goto ab
	}
	if K != 13 {
		goto f
	}
	if g&56 != 0 {
		goto r
	}
f:
	if g&262080 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ag)
	c9 = int32(uint32(ag) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c9)
	a2 = ag | 81920
	da = int32(uint32(a2) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(da)
	db = int32(uint32(a2) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(db)
	goto a
s:
	if g&262080 == 0 {
		goto a
	}
	cY = m.G1
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+206968+K))))
	if cZ != 0 {
		goto ac
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(af)
	c0 = int32(uint32(af) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c0)
	a1 = af | 81920
	c1 = int32(uint32(a1) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c1)
	c2 = int32(uint32(a1) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(c2)
	goto a
ad:
	O = *(*int32)(unsafe.Add(a, uint32(b)+1))
	cU = int32(uint32(O) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cU)
	cV = int32(uint32(O) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cV)
	cW = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cW)
	cX = O | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cX)
	goto s
ae:
	N = *(*int32)(unsafe.Add(a, uint32(b)+1))
	cQ = int32(uint32(N) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cQ)
	cR = int32(uint32(N) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cR)
	cS = int32(uint32(N) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cS)
	cT = N | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cT)
	goto o
L:
	if g&60 != 0 {
		goto ad
	}
	goto s
K:
	if g&48 == 0 {
		goto e
	}
	if aY&1 == 0 {
		goto af
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+1))
	cK = int32(uint32(L) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cK)
	a0 = 16
	cL = int32(uint32(L) >> (uint(a0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(cL)
	cM = int32(uint32(L) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(cM)
	cN = L | a0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cN)
	goto e
J:
	if aY&1 != 0 {
		goto ag
	}
	if g&60 == 0 {
		goto c
	}
	a3 = 16
	goto p
I:
	if g&3 != 0 {
		goto ae
	}
	goto o
H:
	if g&262080 == 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cH = cG | 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cH)
	goto a
ag:
	if g&48 == 0 {
		goto q
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cJ = cI | 8
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cJ)
	goto q
af:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cP = cO | 8
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cP)
	goto e
ac:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c4 = c3 | 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c4)
	goto a
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+1))
	c5 = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(c5)
	c6 = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c6)
	c7 = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(c7)
	c8 = P | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(c8)
	goto f
ab:
	if K != 13 {
		goto f
	}
	goto r
t:
	if h == 0 {
		goto ah
	}
	if ba == 2 {
		goto ai
	}
	bs = ba
aj:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bt = 1
	bu = *(*int32)(unsafe.Add(a, uint32(d)+644))
	C = bt << (uint(bu) % 32)
	eh = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(C) <= uint32(eh-B) {
		D = B
		goto u
	}
	T = c + 116
	bv = 4
	ei = m.G0
	u = ei - 16
	m.G0 = u
	aw = int32(int64(C) + int64(B))
	if uint32(C) <= uint32(aw) {
		goto ak
	}
	bw = 0
	Fn257(m, bw, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bq + -1
	if bq != 1 {
		goto al
	}
	Fn1414(m, j, h)
	a = m.M
al:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = br
	ee = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = z
	ef = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aj
	if ef == br {
		goto am
	}
	m.Env.Free(m, ee)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto b
v:
	if uint32(aq) < 134217728 {
		B = aq
		goto t
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if d5 != 1 {
		goto w
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(d6) < uint32(d7) {
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if d8 != 1 {
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+112))
	eb = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if eb != 1 {
		at = 0
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+180))
	as = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if uint32(ar) <= uint32(as) {
		goto an
	}
	at = ar - as
x:
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+148)))
	ce = base.I64_extend_i32_u(d9) * e1
	if base.I32_wrap_i64(int64(uint64(ce)>>32)) != 0 {
		goto ao
	}
	bn = base.I32_wrap_i64(ce)
ap:
	if uint32(at+ea) < uint32(bn) {
		goto d
	}
w:
	Fn3176(m, l1)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(au) < 134217728 {
		B = au
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(au)
	av = m.G1
	ec = m.G0
	k = ec - 32
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 475794
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = av + 530088
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e + 40
	bo = m.G2
	cf = 32
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = base.I64_extend_i32_u(bo+28)<<(uint(cf)%64) | base.I64_extend_i32_u(k+bp)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = base.I64_extend_i32_u(bo+bp)<<(uint(cf)%64) | base.I64_extend_i32_u(k)
	ed = m.G1
	Fn217(m, ed+3518, k+16, av+530104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3176(m, l1)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aq = d4
	goto v
h:
	cd = base.I64_extend_i32_u(dP) * base.I64_extend_i32_u(bg)
	if base.I32_wrap_i64(int64(uint64(cd)>>32)) != 0 {
		goto aq
	}
	bm = base.I32_wrap_i64(cd)
ar:
	if uint32(ap+dQ) < uint32(bm) {
		goto d
	}
	goto g
as:
	Fn2746(m, be, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bl = m.G1
	d2 = m.G0
	p = d2 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bl + 201954
	d3 = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bl + 521300
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn2771(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bk = 9
	an = 13
	dU = m.G1
	ao = dU + 531224
	dV = m.G0
	f = dV - 32
	m.G0 = f
	if uint32(x) < uint32(bk) {
		goto au
	}
	if uint32(x) < uint32(an) {
		goto av
	}
	dW = m.G2
	ca = base.I64_extend_i32_u(dW+32) << 32
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = ca | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = ca | base.I64_extend_i32_u(f+8)
	d1 = m.G1
	Fn217(m, d1+1881, f+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bi = 0
	am = m.G1
	dS = m.G0
	A = dS - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = am + 211940
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = e + 40
	dT = m.G1
	bj = dT + 521628
	Fn781(m, bi, A+8, bj, A+12, bj, bi, am, am+531240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if 2147483637 <= uint32(h) {
		goto at
	}
	be = (h + 11) & 2147483644
	j = m.Env.Malloc(m, be)
	a = m.M
	if j == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = 4294967297
	bf = j + 8
	if h == 0 {
		goto aw
	}
	base.MemoryCopy(m, bf, z, h)
aw:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+136))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+124))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+96))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+644))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+648))
	if uint32(int32(int64(h+bg<<3+dA*12+dB+dC+(dD+bh+dE+dF+dG+dH+dI)<<2)+int64(int32(4)<<(uint(dJ)%32)))+20) <= uint32(dK) {
		aq = bh
		goto v
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if dL != 1 {
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if uint32(dM) < uint32(dN) {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if dO != 1 {
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+84))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if dR != 1 {
		ap = 0
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+180))
	al = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if !(uint32(ak) <= uint32(al)) {
		ap = ak - al
		goto h
	}
	ap = al - ak
	goto h
av:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	dZ = m.G2
	cc = base.I64_extend_i32_u(dZ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cc | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cc | base.I64_extend_i32_u(f+8)
	d0 = m.G1
	Fn217(m, d0+1881, f+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	dX = m.G2
	cb = base.I64_extend_i32_u(dX+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cb | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cb | base.I64_extend_i32_u(f+8)
	dY = m.G1
	Fn217(m, dY+1824, f+16, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bm = -1
	goto ar
an:
	at = as - ar
	goto x
ao:
	bn = -1
	goto ap
ax:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eG + h
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bW + 1
	if bW < 0 {
		goto ax
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+148))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if aG != eH {
		goto y
	}
	X = c + 140
	eI = m.G0
	v = eI - 16
	m.G0 = v
	aH = 4
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	eJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bY = bX << 1
	if uint32(aH) < uint32(bY) {
		goto ay
	}
	aI = aH
az:
	Fn3157(m, v+aH, bX, eJ, aI, 4, 8)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eK != 1 {
		goto aA
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn257(m, eL, eM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bU = 0
	eC = m.G1
	eD = m.G0
	bV = 32
	q = eD - bV
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bU
	eE = m.G2
	cj = base.I64_extend_i32_u(eE+bV) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = cj | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = cj | base.I64_extend_i32_u(q+12)
	eF = m.G1
	Fn217(m, eF+1375, q+16, eC+526732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bs = 0
	goto aj
u:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if 1 < uint32(bu&31) {
		goto aB
	}
	bA = C & 3
	bB = bA
	aA = bz + D<<2
aC:
	*(*int32)(unsafe.Add(a, uint32(aA))) = -2147483648
	bC = bB + -1
	if bC != 0 {
		bB = bC
		aA = aA + 4
		goto aC
	}
	bH = D + bA
aD:
	E = eg&bt<<27 | bs<<28 | B
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = bH
	e2 = *(*int64)(unsafe.Add(a, uint32(d)+608))
	e3 = *(*int64)(unsafe.Add(a, uint32(d+616)))
	e4 = *(*int64)(unsafe.Add(a, uint32(d+624)))
	e5 = *(*int64)(unsafe.Add(a, uint32(d+632)))
	if e2|e3|(e4|e5) == 0 {
		goto i
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)+644))
	V = ep & 31
	if 27 <= uint32(V) {
		goto aE
	}
	if V == 26 {
		goto aF
	}
	aB = int32(int64(int32(2)<<(uint(V)%32)) + int64(int32(536870912)))
	bI = 0
	y = bI
	F = bI
aG:
	if y == 256 {
		goto i
	}
	bJ = d + 608 + int32(uint32(y)>>3)&536870896
	e6 = *(*int64)(unsafe.Add(a, uint32(bJ)))
	e7 = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	m.Env.X__lshrti3(m, e, e6, e7, y&127)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if eq&1 == 0 {
		goto z
	}
	if 255 < uint32(y) {
		goto i
	}
	er = m.G0
	l = er - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	aC = E & 134217727
	W = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(W) <= uint32(aC) {
		goto A
	}
	bK = -1
	es = *(*int32)(unsafe.Add(a, uint32(d)+644))
	bL = int32(int64(bK<<(uint(es)%32)) ^ int64(bK))
	if aC&bL != 0 {
		goto A
	}
	bM = aB & 134217727
	if uint32(W) <= uint32(bM) {
		goto B
	}
	if bM&bL != 0 {
		goto B
	}
	if F&1 == 0 {
		goto aH
	}
	bN = int32(uint32(F) >> 16)
aI:
	aD = bN + aC
	if uint32(aD) < uint32(W) {
		goto aJ
	}
	eu = m.G1
	Fn234(m, aD, W, eu+530168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+124))
	D = eo
	goto u
ak:
	ax = 4
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+4))
	by = bx << 1
	if uint32(aw) < uint32(by) {
		goto aL
	}
	ay = aw
aM:
	if uint32(ay) < uint32(ax) {
		goto aN
	}
	az = ay
aO:
	Fn3157(m, u+ax, bx, ej, az, bv, bv)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ek != 1 {
		goto aP
	}
	el = *(*int32)(unsafe.Add(a, uint32(u)+8))
	em = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, el, em)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	ay = by
	goto aM
aN:
	az = ax
	goto aO
aP:
	en = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = en
	m.G0 = u + 16
	goto aK
aB:
	bD = C
	U = bz + D<<2
	bE = D
aQ:
	cg = -9223372034707292160
	*(*int64)(unsafe.Add(a, uint32(U))) = cg
	*(*int64)(unsafe.Add(a, uint32(U+8))) = cg
	bF = bE + 4
	bG = bD + -4
	if bG != 0 {
		bD = bG
		U = U + 16
		bE = bF
		goto aQ
	}
	bH = bF
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_extend_i32_u(int32(1) << (uint(V) % 32))
	aF = m.G1
	eA = m.G0
	o = eA - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(o))) = aF + 475794
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aF + 530088
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e + 40
	bS = m.G2
	ci = 32
	bT = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(bS+28)<<(uint(ci)%64) | base.I64_extend_i32_u(o+bT)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(bS+bT)<<(uint(ci)%64) | base.I64_extend_i32_u(o)
	eB = m.G1
	Fn217(m, eB+3518, o+16, aF+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 134217728
	aE = m.G1
	ey = m.G0
	n = ey - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = aE + 475794
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE + 530088
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e + 40
	bQ = m.G2
	ch = 32
	bR = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(bQ+28)<<(uint(ch)%64) | base.I64_extend_i32_u(n+bR)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(bQ+bR)<<(uint(ch)%64) | base.I64_extend_i32_u(n)
	ez = m.G1
	Fn217(m, ez+3518, n+16, aE+530472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	y = y + 1
	F = F + 256
	goto aG
aJ:
	ex = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(ex+aD<<2))) = aB
	m.G0 = l + 16
	goto z
B:
	ew = m.G2
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(ew+360)<<32 | base.I64_extend_i32_u(l+4)
	bP = m.G1
	Fn217(m, bP+3188, l+8, bP+530152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ev = m.G2
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(ev+360)<<32 | base.I64_extend_i32_u(l)
	bO = m.G1
	Fn217(m, bO+3208, l+8, bO+530136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(F)>>8)&255)+352)))
	bN = et
	goto aI
y:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bZ = eO + aG<<3
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bZ))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aG + 1
	Fn3178(m, c, j, h, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = z
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = aj
	if eQ != 0 {
		b0 = eP
		b1 = E
		goto Q
	}
	G = E
	goto m
ay:
	aI = bY
	goto az
aA:
	eN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(X))) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = eN
	m.G0 = v + 16
	goto y
S:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+89)))
	if eT != 1 {
		goto aR
	}
	H = l3*6 + aJ + 12
	goto n
R:
	H = aJ + 6
	goto n
aR:
	b4 = m.G1
	eU = m.G0
	r = eU - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 167
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b4 + 207496
	eV = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+28)) = uint16(eV)
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = b4 + 530200
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 12
	Fn2771(m, r+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(e0+H<<2))) = G
	goto b
}
func Fn3198(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b1, b, b2, u, J, au, b3, g, b4, ab, K, b5, aW, av, b6, aX int32
	var b7, aY, b8, L, b9, e, ca, f, aZ, v, a0, w, a1, aw, cb, a2 int32
	var cc, cd, a3, a4, ax, a5, ay, h, az, ce, a6, cf, ac, cg, ch, ci int32
	var q, cj, ad, aA, ck, x, N, aB, cl, i, cm, ae, O, cn, a7, aC int32
	var co, a8, cp, a9, cq, c, cr, ba, cs, y, bb, z, bc, aD, ct, bd int32
	var cu, cv, be, bf, aE, bg, aF, j, aG, cw, cx, cy, cz, cA, bh, cB int32
	var cC, bi, cD, cE, cF, cG, A, P, aH, cH, k, cI, af, Q, cJ, bj int32
	var aI, cK, bk, cL, bl, cM, B, cN, bm, ag, bn, bo, cO, cP, C, R int32
	var aJ, cQ, l, cR, ah, S, cS, bp, aK, cT, bq, cU, br, cV, T, cW int32
	var r, cX, ai, aL, cY, bs, cZ, bt, c0, aj, D, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, aM, dd, de, df, E, U, aN, dg, n int32
	var dh, ak, V, di, bu, aO, dj, bv, dk, bw, dl, al, dm, aP, bx, dn int32
	var do, dp, dq, by, dr, am, s, ds, d, bz, an, dt, aQ, bA, ao, bB int32
	var bC, du, bD, bE, dv, dw, ap, dx, bF, dy, bG, bH, dz, dA, dB, dC int32
	var dD, bI, dE, dF, dG, dH, dI, F, W, aR, dJ, o, dK, aq, X, dL int32
	var bJ, aS, dM, bK, dN, bL, dO, G, dP, bM, ar, bN, bO, dQ, dR, H int32
	var Y, aT, dS, p, dT, as, Z, dU, bP, aU, dV, bQ, dW, bR, dX, aa int32
	var dY, t, dZ, at, aV, d0, bS, d1, bT, d2, bU, bV, d3, I, d4, bW int32
	var d5, d6, d7, d8, d9, ea, eb, ec int32
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, bX, bY, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, bZ, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int64
	var fY, fZ, b0, f0, f1, f2, f3, f4, f5, f6, f7 int64
	_ = dw
	b1 = m.G0
	b = b1 - 320
	m.G0 = b
	b2 = m.G0
	u = b2 - 16
	m.G0 = u
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b3)+80))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	if g == 0 {
		goto f
	}
	if uint32(g) < uint32(J) {
		goto E
	}
	if g == J {
		goto f
	}
F:
	b9 = m.G1
	Fn258(m, au, J, g, J, b9+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = L
	if L != 92 {
		goto H
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ed
	ca = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca
	f = e + 80
	aZ = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+80))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a0 == w {
		ac = aZ
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+84))
	cb = Fn3196(m, l1)
	a = m.M
	if cb != 10 {
		goto I
	}
	if aw == -1 {
		goto J
	}
	a2 = 1
	a3 = a2
	a4 = aw + a2
K:
	ax = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(ax) {
		goto L
	}
	ay = 1
x:
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = a4
	h = ay + a0
	*(*int32)(unsafe.Add(a, uint32(v)+80)) = h
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h == 0 {
		goto g
	}
	if uint32(h) < uint32(w) {
		goto M
	}
	if h == w {
		goto g
	}
N:
	cg = m.G1
	Fn258(m, az, w, h, w, cg+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if g == J {
		goto O
	}
	ab = au + g
	K = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if K <= -1 {
		goto P
	}
	L = K & 255
h:
	m.G0 = u + 16
	goto G
E:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(au+g))))
	if b4 < -64 {
		goto F
	}
	goto f
Q:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	L = aX<<6 | b8&63 | av<<18&1835008
	goto h
O:
	b7 = m.G2
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(b7+32)<<32 | base.I64_extend_i32_u(u+4)
	aY = m.G1
	Fn217(m, aY+1099, u+8, aY+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	aW = b5 & 63
	av = K & 31
	if !(4294967263 < uint32(K)) {
		L = av<<6 | aW
		goto h
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	aX = aW<<6 | b6&63
	if 4294967280 <= uint32(K) {
		goto Q
	}
	L = aX | av<<12
	goto h
a:
	m.G0 = b + 320
	return
R:
	Fn194(m, 1, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	eb = m.G1
	ec = m.G1
	Fn296(m, ec+76155, 43, eb+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d9 = m.G1
	ea = m.G1
	Fn296(m, ea+76155, 43, d9+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn194(m, 1, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	d7 = m.G1
	d8 = m.G1
	Fn296(m, d8+76155, 43, d7+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	d5 = m.G1
	d6 = m.G1
	Fn296(m, d6+76155, 43, d5+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn194(m, 1, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bU = m.G1
	bV = 0
	d3 = m.G0
	I = d3 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bU + 211760
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b + 256
	d4 = m.G1
	bW = d4 + 534316
	Fn781(m, bV, I+8, bW, I+12, bW, bV, I, bU+535564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ck = m.G0
	x = ck - 16
	m.G0 = x
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(cl)+80))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	if i == 0 {
		goto i
	}
	if uint32(i) < uint32(N) {
		goto Z
	}
	if i == N {
		goto i
	}
aa:
	cr = m.G1
	Fn258(m, aB, N, i, N, cr+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if ac != 0 {
		goto Y
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ee
	ch = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ci
	ef = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = ef
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 0 {
		goto ac
	}
	aA = 1
y:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ei
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 10
	goto a
c:
	goto ab
J:
	cd = m.G1
	Fn247(m, cd+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if a1 != -1 {
		a3 = a1 + 1
		a4 = aw
		goto K
	}
	cc = m.G1
	Fn247(m, cc+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if !(2048 <= uint32(ax)) {
		ay = 2
		goto x
	}
	if uint32(ax) < 65536 {
		goto ad
	}
	a5 = 4
ae:
	ay = a5
	goto x
ad:
	a5 = 3
	goto ae
g:
	if h == w {
		ac = aZ
		goto c
	}
	a6 = 1
	cf = int32(*(*int8)(unsafe.Add(a, uint32(az+h))))
	if -1 < cf {
		ac = a6
		goto c
	}
	ac = a6
	goto c
M:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(az+h))))
	if ce < -64 {
		goto N
	}
	goto g
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = m.Env.Malloc(m, q)
	a = m.M
	if ad == 0 {
		goto X
	}
	if q == 0 {
		aA = ad
		goto y
	}
	base.MemoryCopy(m, ad, cj, q)
	aA = ad
	goto y
af:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+101)))
	if dG != 0 {
		goto ag
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	dI = m.G0
	F = dI - 16
	m.G0 = F
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(dJ)+80))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = o
	if o == 0 {
		goto j
	}
	if uint32(o) < uint32(W) {
		goto ah
	}
	if o == W {
		goto j
	}
ai:
	dP = m.G1
	Fn258(m, aR, W, o, W, dP+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if c&2097144 == 48 {
		goto af
	}
	if c&2097150 == 56 {
		goto ak
	}
	switch c + -68 {
	case 0, 15, 19, 32, 47, 51:
		goto al
	default:
	case 12, 44:
		goto am
	case 17, 49, 52:
		goto an
	}
ao:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(y)+80))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bb == z {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)+88))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+84))
	ct = Fn3196(m, l1)
	a = m.M
	if ct != 10 {
		goto ap
	}
	if aD == -1 {
		goto aq
	}
	bd = 1
	be = bd
	bf = aD + bd
ar:
	aE = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aE) {
		goto as
	}
	aF = 1
z:
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = be
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = bf
	j = aF + bb
	*(*int32)(unsafe.Add(a, uint32(y)+80)) = j
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto k
	}
	if uint32(j) < uint32(z) {
		goto at
	}
	if j == z {
		goto k
	}
au:
	cy = m.G1
	Fn258(m, aG, z, j, z, cy+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if i == N {
		goto av
	}
	ae = aB + i
	O = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if O <= -1 {
		goto aw
	}
	c = O & 255
l:
	m.G0 = x + 16
	goto aj
Z:
	cm = int32(*(*int8)(unsafe.Add(a, uint32(aB+i))))
	if cm < -64 {
		goto aa
	}
	goto i
ax:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+3)))
	c = a8<<6 | cq&63 | aC<<18&1835008
	goto l
av:
	cp = m.G2
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = base.I64_extend_i32_u(cp+32)<<32 | base.I64_extend_i32_u(x+4)
	a9 = m.G1
	Fn217(m, a9+1099, x+8, a9+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+1)))
	a7 = cn & 63
	aC = O & 31
	if !(4294967263 < uint32(O)) {
		c = aC<<6 | a7
		goto l
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+2)))
	a8 = a7<<6 | co&63
	if 4294967280 <= uint32(O) {
		goto ax
	}
	c = a8 | aC<<12
	goto l
al:
	s = b + 200
	ds = m.G0
	d = ds - 32
	m.G0 = d
	bz = Fn3196(m, l1)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	dt = *(*int32)(unsafe.Add(a, uint32(an)+80))
	aQ = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(aQ) {
		goto ay
	}
	ao = 1
A:
	bB = ao + dt
	if uint32(bB) < uint32(ao) {
		goto az
	}
	bC = *(*int32)(unsafe.Add(a, uint32(an)+88))
	if bC == -1 {
		goto aA
	}
	du = *(*int32)(unsafe.Add(a, uint32(an)+84))
	bD = Fn3196(m, l1)
	a = m.M
	bE = an + 80
	dv = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dv
	fY = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fY
	dw = Fn3197(m, l1)
	a = m.M
	ap = bz + -68
	if 52 <= uint32(ap) {
		goto B
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(2392541597564929))>>(uint(base.I64_extend_i32_u(ap))%64)))&1 == 0 {
		goto B
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dx
	fZ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(s))) = fZ
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bB
	bF = 1
	dy = base.B2i32(bD == 10)
	if bD == 10 {
		goto aB
	}
	bG = bC + bF
aC:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = du + dy
	bH = m.G1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bH+491962+ap))))
	*(*uint8)(unsafe.Add(a, uint32(s)+25)) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bH+492014+ap))))
	*(*uint8)(unsafe.Add(a, uint32(s)+24)) = uint8(dA)
	m.G0 = d + 32
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372011084972033
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f0
	dE = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dF
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b0
	goto a
aD:
	switch c + -35 {
	case 0, 1, 3, 5, 6, 7, 8, 10, 11, 28, 56, 57, 58, 59, 88, 89, 90, 91:
		D = 1
		goto b
	default:
	}
	aj = 0
	if 128 <= uint32(c) {
		D = aj
		goto b
	}
	if uint32(c+-48) < 10 {
		D = aj
		goto b
	}
	if uint32(c+-65) < 26 {
		D = aj
		goto b
	}
	if uint32(c+-97) < 26 {
		D = aj
		goto b
	}
	D = base.B2i32(c&125 != 60)
b:
	if D != 0 {
		goto aE
	}
	switch c + -60 {
	case 0:
		goto aF
	default:
	case 2:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 37:
		goto aJ
	case 38:
		goto aK
	case 42:
		goto aL
	case 50:
		goto aM
	case 54:
		goto aN
	case 56:
		goto aO
	case 58:
		goto aP
	case 62:
		goto aQ
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn3776(m, b+256, c2, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fc
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c4
	goto a
aR:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e5
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aS:
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = m.G0
	A = cG - 16
	m.G0 = A
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(cH)+80))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	if k == 0 {
		goto m
	}
	if uint32(k) < uint32(P) {
		goto aT
	}
	if k == P {
		goto m
	}
aU:
	cN = m.G1
	Fn258(m, aH, P, k, P, cN+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn3774(m, b+256, l1)
	a = m.M
	eB = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eH
	bi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bi == -1 {
		goto aV
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+316))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eO
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cD
	*(*int32)(unsafe.Add(a, uint32(l0))) = bi
	goto a
an:
	Fn3773(m, b+256, l1)
	a = m.M
	el = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+284))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eo
	bh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bh == -1 {
		goto aW
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cB
	ep = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+292))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ev
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh
	goto a
ak:
	ba = 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(e)+101)))
	if cs != ba {
		goto aS
	}
	goto ao
aX:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ej
	cz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
	ek = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ek
	switch c + -35 {
	case 0, 1, 3, 5, 6, 7, 8, 10, 11, 28, 56, 57, 58, 59, 88, 89, 90, 91:
		goto aR
	default:
		goto aD
	}
d:
	goto aX
aq:
	cv = m.G1
	Fn247(m, cv+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if bc != -1 {
		be = bc + 1
		bf = aD
		goto ar
	}
	cu = m.G1
	Fn247(m, cu+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if !(2048 <= uint32(aE)) {
		aF = 2
		goto z
	}
	if uint32(aE) < 65536 {
		goto aY
	}
	bg = 4
aZ:
	aF = bg
	goto z
aY:
	bg = 3
	goto aZ
k:
	if j == z {
		goto d
	}
	cx = int32(*(*int8)(unsafe.Add(a, uint32(aG+j))))
	if -1 < cx {
		goto d
	}
	goto d
at:
	cw = int32(*(*int8)(unsafe.Add(a, uint32(aG+j))))
	if cw < -64 {
		goto au
	}
	goto k
aW:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ex
	bX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bX
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bY
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	ey = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ez
	cC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	eA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eA
	goto a
aV:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eQ
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eU
	cE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	eV = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = eV
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bZ
	eW = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = e1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
n:
	bn = ag + cF
	if uint32(bn) < uint32(ag) {
		goto W
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bo == -1 {
		goto V
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+84))
	cP = m.G0
	C = cP - 16
	m.G0 = C
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(cQ)+80))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	if l == 0 {
		goto o
	}
	if uint32(l) < uint32(R) {
		goto a0
	}
	if l == R {
		goto o
	}
a1:
	cW = m.G1
	Fn258(m, aJ, R, l, R, cW+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	if uint32(B) < 128 {
		ag = ba
		goto n
	}
	if uint32(B) < 2048 {
		ag = 2
		goto n
	}
	if uint32(B) < 65536 {
		goto a3
	}
	bm = 4
a4:
	ag = bm
	goto n
m:
	if k == P {
		goto a5
	}
	af = aH + k
	Q = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	if Q <= -1 {
		goto a6
	}
	B = Q & 255
p:
	m.G0 = A + 16
	goto a2
aT:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(aH+k))))
	if cI < -64 {
		goto aU
	}
	goto m
a7:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(af)+3)))
	B = bk<<6 | cM&63 | aI<<18&1835008
	goto p
a5:
	cL = m.G2
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(cL+32)<<32 | base.I64_extend_i32_u(A+4)
	bl = m.G1
	Fn217(m, bl+1099, A+8, bl+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	bj = cJ & 63
	aI = Q & 31
	if !(4294967263 < uint32(Q)) {
		B = aI<<6 | bj
		goto p
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	bk = bj<<6 | cK&63
	if 4294967280 <= uint32(Q) {
		goto a7
	}
	B = bk | aI<<12
	goto p
a3:
	bm = 3
	goto a4
a8:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		aL = 1
		goto C
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.Env.Malloc(m, r)
	a = m.M
	if ai == 0 {
		goto U
	}
	if r == 0 {
		aL = ai
		goto C
	}
	base.MemoryCopy(m, ai, cX, r)
	aL = ai
C:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cY
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = e2
	bs = 1
	cZ = base.B2i32(T == 10)
	if T == 10 {
		goto a9
	}
	bt = bo + bs
ba:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cO + cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 32
	goto a
o:
	if l == R {
		goto bb
	}
	ah = aJ + l
	S = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if S <= -1 {
		goto bc
	}
	T = S & 255
q:
	m.G0 = C + 16
	goto a8
a0:
	cR = int32(*(*int8)(unsafe.Add(a, uint32(aJ+l))))
	if cR < -64 {
		goto a1
	}
	goto o
bd:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+3)))
	T = bq<<6 | cV&63 | aK<<18&1835008
	goto q
bb:
	cU = m.G2
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(cU+32)<<32 | base.I64_extend_i32_u(C+4)
	br = m.G1
	Fn217(m, br+1099, C+8, br+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	bp = cS & 63
	aK = S & 31
	if !(4294967263 < uint32(S)) {
		T = aK<<6 | bp
		goto q
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	bq = bp<<6 | cT&63
	if 4294967280 <= uint32(S) {
		goto bd
	}
	T = bq | aK<<12
	goto q
a9:
	bt = bs
	goto ba
e:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fX
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(am)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
be:
	by = 255
	if aP&by == by {
		am = aM
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dr
	fU = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = fU
	am = aP
	goto e
aG:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fT
	dq = 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dq)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aF:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fQ
	dp = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dp)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aI:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fN
	do = 5
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(do)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aK:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fD
	aM = 4
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dd == de {
		am = aM
		goto e
	}
	df = m.G0
	E = df - 16
	m.G0 = E
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(dg)+80))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	if n == 0 {
		goto r
	}
	if uint32(n) < uint32(U) {
		goto bf
	}
	if n == U {
		goto r
	}
bg:
	dm = m.G1
	Fn258(m, aN, U, n, U, dm+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fA
	dc = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(dc)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aH:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fx
	db = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372019674906625
	goto a
aP:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fu
	da = 1286
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 11
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aN:
	fp = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fr
	c9 = 1030
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 13
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aM:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fo
	c8 = 774
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c8)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aO:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fl
	c7 = 518
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c7)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 9
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aL:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fi
	c6 = 262
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c6)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 12
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aJ:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ff
	c5 = 6
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c5)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
aE:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = e8
	c1 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	goto a
bh:
	if al != 123 {
		am = aM
		goto e
	}
	Fn3777(m, b+256, l1, b+40)
	a = m.M
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+260)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bx == -1 {
		goto be
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = dn
	fE = *(*int64)(unsafe.Add(a, uint32(b)+309))
	*(*int64)(unsafe.Add(a, uint32(l0)+53)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+301))
	*(*int64)(unsafe.Add(a, uint32(l0)+45)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+293))
	*(*int64)(unsafe.Add(a, uint32(l0)+37)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+285))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+277))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+269))
	*(*int64)(unsafe.Add(a, uint32(l0)+13)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+261))
	*(*int64)(unsafe.Add(a, uint32(l0)+5)) = fK
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx
	goto a
r:
	if n == U {
		goto bi
	}
	ak = aN + n
	V = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if V <= -1 {
		goto bj
	}
	al = V & 255
s:
	m.G0 = E + 16
	goto bh
bf:
	dh = int32(*(*int8)(unsafe.Add(a, uint32(aN+n))))
	if dh < -64 {
		goto bg
	}
	goto r
bk:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+3)))
	al = bv<<6 | dl&63 | aO<<18&1835008
	goto s
bi:
	dk = m.G2
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(dk+32)<<32 | base.I64_extend_i32_u(E+4)
	bw = m.G1
	Fn217(m, bw+1099, E+8, bw+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	bu = di & 63
	aO = V & 31
	if !(4294967263 < uint32(V)) {
		al = aO<<6 | bu
		goto s
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	bv = bu<<6 | dj&63
	if 4294967280 <= uint32(V) {
		goto bk
	}
	al = bv | aO<<12
	goto s
ay:
	if !(2048 <= uint32(aQ)) {
		ao = 2
		goto A
	}
	if uint32(aQ) < 65536 {
		goto bl
	}
	bA = 4
bm:
	ao = bA
	goto A
bl:
	bA = 3
	goto bm
B:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bz
	dD = m.G2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(dD+149)<<32 | base.I64_extend_i32_u(d+20)
	bI = m.G1
	Fn217(m, bI+33276, d+24, bI+535724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	dC = m.G1
	Fn247(m, dC+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dB = m.G1
	Fn247(m, dB+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bG = bF
	goto aC
ag:
	Fn3779(m, b+8, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f6
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d2
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f7
	goto a
t:
	bN = ar + dH
	if uint32(bN) < uint32(ar) {
		goto T
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if bO == -1 {
		goto S
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+84))
	dR = m.G0
	H = dR - 16
	m.G0 = H
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(dS)+80))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	if p == 0 {
		goto u
	}
	if uint32(p) < uint32(Y) {
		goto bn
	}
	if p == Y {
		goto u
	}
bo:
	dY = m.G1
	Fn258(m, aT, Y, p, Y, dY+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	if 2048 <= uint32(G) {
		goto bq
	}
	ar = 2
	goto t
br:
	if 128 <= uint32(G) {
		goto bp
	}
	ar = 1
	goto t
j:
	if o == W {
		goto bs
	}
	aq = aR + o
	X = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if X <= -1 {
		goto bt
	}
	G = X & 255
v:
	m.G0 = F + 16
	goto br
ah:
	dK = int32(*(*int8)(unsafe.Add(a, uint32(aR+o))))
	if dK < -64 {
		goto ai
	}
	goto j
bu:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+3)))
	G = bK<<6 | dO&63 | aS<<18&1835008
	goto v
bs:
	dN = m.G2
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(dN+32)<<32 | base.I64_extend_i32_u(F+4)
	bL = m.G1
	Fn217(m, bL+1099, F+8, bL+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	bJ = dL & 63
	aS = X & 31
	if !(4294967263 < uint32(X)) {
		G = aS<<6 | bJ
		goto v
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+2)))
	bK = bJ<<6 | dM&63
	if 4294967280 <= uint32(X) {
		goto bu
	}
	G = bK | aS<<12
	goto v
bq:
	if uint32(G) < 65536 {
		goto bv
	}
	bM = 4
bw:
	ar = bM
	goto t
bv:
	bM = 3
	goto bw
bx:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		aV = 1
		goto D
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = m.Env.Malloc(m, t)
	a = m.M
	if at == 0 {
		goto R
	}
	if t == 0 {
		aV = at
		goto D
	}
	base.MemoryCopy(m, at, dZ, t)
	aV = at
D:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d0
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f2
	bS = 1
	d1 = base.B2i32(aa == 10)
	if aa == 10 {
		goto by
	}
	bT = bO + bS
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = bT
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = dQ + d1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 32
	goto a
u:
	if p == Y {
		goto bA
	}
	as = aT + p
	Z = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	if Z <= -1 {
		goto bB
	}
	aa = Z & 255
w:
	m.G0 = H + 16
	goto bx
bn:
	dT = int32(*(*int8)(unsafe.Add(a, uint32(aT+p))))
	if dT < -64 {
		goto bo
	}
	goto u
bC:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(as)+3)))
	aa = bQ<<6 | dX&63 | aU<<18&1835008
	goto w
bA:
	dW = m.G2
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_u(dW+32)<<32 | base.I64_extend_i32_u(H+4)
	bR = m.G1
	Fn217(m, bR+1099, H+8, bR+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	bP = dU & 63
	aU = Z & 31
	if !(4294967263 < uint32(Z)) {
		aa = aU<<6 | bP
		goto w
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	bQ = bP<<6 | dV&63
	if 4294967280 <= uint32(Z) {
		goto bC
	}
	aa = bQ | aU<<12
	goto w
by:
	bT = bS
	goto bz
}
func Fn3292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ch, b, ci, ad, cj, aP, ck, ae, aQ, c, g, aR, cl, aS, cm, aT int32
	var cn, aU, co, aV, cp, aW, cq, aX, cr, aY, h, aZ, a0, i, af, cs int32
	var ct, j, ag, a1, cu, a2, ah, a3, cv, cw, cx, cy, cz, a4, cA, A int32
	var ai, cB, cC, k, aj, a5, cD, a6, ak, cE, cF, cG, cH, cI, B, al int32
	var cJ, cK, l, am, a7, cL, a8, an, a9, cM, cN, cO, cP, cQ, cR, v int32
	var cS, O, cT, n, ao, ba, cU, bb, ap, cV, cW, cX, cY, cZ, P, bc int32
	var aq, c0, c1, Q, c2, o, ar, bd, c3, be, as, c4, c5, c6, c7, c8 int32
	var R, bf, C, c9, da, S, db, p, at, bg, dc, bh, au, dd, de, df int32
	var dg, dh, T, bi, U, di, V, dj, q, av, bj, dk, bk, aw, dl, dm int32
	var dn, do, d, dp, W, bl, r, bm, dq, e, dr, ds, dt, du, bn, D int32
	var bo, bp, ax, dv, dw, bq, ay, s, az, aA, aB, E, aC, aD, aE, dx int32
	var br, aF, bs, aG, bt, bu, dy, dz, dA, bv, aH, bw, bx, dB, by, bz int32
	var dC, bA, aI, w, f, dD, t, X, Y, u, bB, bC, F, Z, x, bD int32
	var bE, bF, bG, bH, bI, dE, G, aa, bJ, dF, dG, dH, bK, dI, bL, bM int32
	var dJ, bN, dK, dL, bO, H, I, bP, dM, J, K, aJ, bQ, dN, L, y int32
	var bR, dO, dP, dQ, bS, dR, bT, bU, bV, bW, bX, aK, bY, dS, dT, dU int32
	var dV, bZ, dW, dX, b0, aL, dY, b1, b2, aM, dZ, b3, b4, aN, d0, b5 int32
	var b6, aO, d1, z, d2, d3, d4, d5, d6, b7, b8, b9, ab, ca, d7, d8 int32
	var cb, d9, ea, eb, ec, ed, ee, ef int32
	var ac, N, cc, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, cd, ce, eC, eD, eE, cf, cg int64
	ch = m.G0
	b = ch - 1392
	m.G0 = b
	ci = m.G1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+491932+ad<<2)))
	aP = m.Env.Calloc(m, int32(256), int32(1))
	a = m.M
	if aP == 0 {
		goto s
	}
	ck = int32(base.Ui32(int32(65536)) >> (uint(ad<<3) % 32))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	aQ = 0
	base.MemoryFill(m, b+1136, aQ, int32(256))
	c = aQ
t:
	g = b + 1136 + c
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(c)
	aR = 7
	cl = c + aR
	*(*uint8)(unsafe.Add(a, uint32(g+aR))) = uint8(cl)
	aS = 6
	cm = c + aS
	*(*uint8)(unsafe.Add(a, uint32(g+aS))) = uint8(cm)
	aT = 5
	cn = c + aT
	*(*uint8)(unsafe.Add(a, uint32(g+aT))) = uint8(cn)
	aU = 4
	co = c + aU
	*(*uint8)(unsafe.Add(a, uint32(g+aU))) = uint8(co)
	aV = 3
	cp = c + aV
	*(*uint8)(unsafe.Add(a, uint32(g+aV))) = uint8(cp)
	aW = 2
	cq = c + aW
	*(*uint8)(unsafe.Add(a, uint32(g+aW))) = uint8(cq)
	aX = 1
	cr = c + aX
	*(*uint8)(unsafe.Add(a, uint32(g+aX))) = uint8(cr)
	if c != 248 {
		c = c + 8
		goto t
	}
	aY = 256
	base.MemoryCopy(m, b+80, b+1136, aY)
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = h
	ac = 4
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ac
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = N
	cc = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ac
	base.MemoryCopy(m, b+836, b+72, int32(264))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = N
	aZ = -1
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+1124)) = uint8(ad)
	base.MemoryFill(m, b+336, h, int32(326))
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+768)) = l1
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+757)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(b)+756)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(b)+754)) = uint8(ae)
	*(*uint16)(unsafe.Add(a, uint32(b)+752)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 256
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = aY
	*(*uint8)(unsafe.Add(a, uint32(b)+733)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+729)) = 33686017
	*(*uint8)(unsafe.Add(a, uint32(b)+728)) = uint8(ck)
	*(*uint8)(unsafe.Add(a, uint32(b)+724)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+684)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(b)+663)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(b)+662)) = uint8(ae)
	i = b + 784
	af = *(*int32)(unsafe.Add(a, uint32(b)+792))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+784))
	if af != cs {
		goto c
	}
	ct = m.G0
	j = ct - 16
	m.G0 = j
	ag = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a2 = a1 << 1
	if uint32(ag) < uint32(a2) {
		goto u
	}
	ah = ag
v:
	a3 = 1
	Fn2653(m, j+ag, a1, cu, ah, a3, 9)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cv != a3 {
		goto w
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn257(m, cw, cx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN == 0 {
		goto y
	}
	Fn194(m, aN, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aM == 0 {
		goto A
	}
	Fn194(m, aM, ee)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aL == 0 {
		goto C
	}
	Fn194(m, aL, ed)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aI == 0 {
		goto E
	}
	Fn194(m, aI, ec)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn194(m, 1, 256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+788))
	a4 = cz + af*9
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(a4)+8)) = uint8(cA)
	*(*int64)(unsafe.Add(a, uint32(a4))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+792)) = af + 1
	A = b + 808
	ai = *(*int32)(unsafe.Add(a, uint32(b)+816))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+808))
	if ai != cB {
		goto d
	}
	cC = m.G0
	k = cC - 16
	m.G0 = k
	aj = 4
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	cD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a6 = a5 << 1
	if uint32(aj) < uint32(a6) {
		goto F
	}
	ak = aj
G:
	Fn2653(m, k+aj, a5, cD, ak, 4, 8)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cE != 1 {
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, cF, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	goto c
u:
	ah = a2
	goto v
w:
	cy = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cy
	m.G0 = j + 16
	goto I
d:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+812))
	*(*int64)(unsafe.Add(a, uint32(cI+ai<<3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = ai + 1
	B = b + 796
	al = *(*int32)(unsafe.Add(a, uint32(b)+804))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+796))
	if al != cJ {
		goto e
	}
	cK = m.G0
	l = cK - 16
	m.G0 = l
	am = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	cL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a8 = a7 << 1
	if uint32(am) < uint32(a8) {
		goto J
	}
	an = am
K:
	a9 = 4
	Fn2653(m, l+am, a7, cL, an, a9, a9)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cM != 1 {
		goto L
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, cN, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	goto d
F:
	ak = a6
	goto G
H:
	cH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = cH
	m.G0 = k + 16
	goto M
e:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+800))
	*(*int32)(unsafe.Add(a, uint32(cQ+al<<2))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = al + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	v = *(*int32)(unsafe.Add(a, uint32(b)+780))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if v != cS {
		goto f
	}
	O = b + 772
	cT = m.G0
	n = cT - 16
	m.G0 = n
	ao = 4
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	cU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bb = ba << 1
	if uint32(ao) < uint32(bb) {
		goto N
	}
	ap = ao
O:
	Fn2653(m, n+ao, ba, cU, ap, 4, 20)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cV != 1 {
		goto P
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn257(m, cW, cX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	goto e
J:
	an = a8
	goto K
L:
	cP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(B))) = an
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cP
	m.G0 = l + 16
	goto Q
f:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+776))
	P = cZ + v*20
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	aq = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = aq
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if aq != c1 {
		goto g
	}
	Q = b + 772
	c2 = m.G0
	o = c2 - 16
	m.G0 = o
	ar = 4
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	be = bd << 1
	if uint32(ar) < uint32(be) {
		goto R
	}
	as = ar
S:
	Fn2653(m, o+ar, bd, c3, as, 4, 20)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if c4 != 1 {
		goto T
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, c5, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	goto f
N:
	ap = bb
	goto O
P:
	cY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cY
	m.G0 = n + 16
	goto U
g:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+776))
	R = c8 + aq*20
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	C = v + 2
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = C
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	da = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if C != da {
		goto h
	}
	S = b + 772
	db = m.G0
	p = db - 16
	m.G0 = p
	at = 4
	bg = *(*int32)(unsafe.Add(a, uint32(S)))
	dc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bh = bg << 1
	if uint32(at) < uint32(bh) {
		goto V
	}
	au = at
W:
	Fn2653(m, p+at, bg, dc, au, 4, 20)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dd != 1 {
		goto X
	}
	de = *(*int32)(unsafe.Add(a, uint32(p)+8))
	df = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn257(m, de, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	goto g
R:
	as = be
	goto S
T:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(Q))) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c7
	m.G0 = o + 16
	goto Y
h:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+776))
	T = dh + C*20
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bi
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bi
	*(*int64)(unsafe.Add(a, uint32(T))) = 0
	U = v + 3
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = C
	di = *(*int32)(unsafe.Add(a, uint32(b)+772))
	if U != di {
		goto i
	}
	V = b + 772
	dj = m.G0
	q = dj - 16
	m.G0 = q
	av = 4
	bj = *(*int32)(unsafe.Add(a, uint32(V)))
	dk = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bk = bj << 1
	if uint32(av) < uint32(bk) {
		goto Z
	}
	aw = av
aa:
	Fn2653(m, q+av, bj, dk, aw, 4, 20)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dl != 1 {
		goto ab
	}
	dm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, dm, dn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	goto h
V:
	au = bh
	goto W
X:
	dg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(S))) = au
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dg
	m.G0 = p + 16
	goto ac
i:
	d = b + 772
	dp = *(*int32)(unsafe.Add(a, uint32(b)+776))
	W = dp + U*20
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bl
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(W))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = v + 4
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = U
	r = b + 72
	bm = b + 336
	dq = m.G0
	e = dq - 32
	m.G0 = e
	dr = *(*int32)(unsafe.Add(a, uint32(bm)+784))
	ds = *(*int32)(unsafe.Add(a, uint32(bm)+780))
	Fn2728(m, e+8, d, ds, 1)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dt == -1 {
		goto ad
	}
	eg = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = ei
j:
	m.G0 = e + 32
	bn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bn == -1 {
		goto ae
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	z = bn
a:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+736))
	if d3 == 0 {
		goto af
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+740))
	m.Env.Free(m, d4)
	a = m.M
af:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	if d5 < 1 {
		goto ag
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+676))
	m.Env.Free(m, d6)
	a = m.M
ag:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	if b7 == -1 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+696))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+700))
	if b9 == 0 {
		goto ah
	}
	ab = b8
	ca = b9
ai:
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if d7 == 0 {
		goto aj
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	m.Env.Free(m, d8)
	a = m.M
aj:
	cb = ca + -1
	if cb != 0 {
		ab = ab + 12
		ca = cb
		goto ai
	}
ah:
	if b7 == 0 {
		goto ak
	}
	m.Env.Free(m, b8)
	a = m.M
ak:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if d9 == 0 {
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+708))
	m.Env.Free(m, ea)
	a = m.M
k:
	Fn3251(m, d)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cd
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
al:
	m.G0 = b + 1392
	return
Z:
	aw = bk
	goto aa
ab:
	do = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(V))) = aw
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = do
	m.G0 = q + 16
	goto i
ad:
	Fn2728(m, e+8, d, dr, 1)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if du != -1 {
		ej = *(*int64)(unsafe.Add(a, uint32(e)+24))
		*(*int64)(unsafe.Add(a, uint32(r)+16)) = ej
		ek = *(*int64)(unsafe.Add(a, uint32(e)+16))
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = ek
		el = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(r))) = el
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	goto j
l:
	eC = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+772))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+780))
	base.MemoryCopy(m, l0+32, b+800, int32(328))
	Fn3250(m, bW)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cf
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eb
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto al
ae:
	D = 0
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(bo) <= uint32(D) {
		goto am
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = bp + 0
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if dv != 0 {
		goto an
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dw != 0 {
		goto ao
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = 0
	az = bq
	aB = bq * 9
	aC = ay
	aE = ay
	s = az
	aA = aB
	E = aC
	aD = aE
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != dx {
		goto aq
	}
	Fn2726(m, b+784)
	a = m.M
aq:
	br = 1
	aF = s + br
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aF
	bs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = bs + aA
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aD)
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(aG+5))) = bt
	*(*int32)(unsafe.Add(a, uint32(aG+br))) = D
	if E == bt {
		goto ar
	}
	if uint32(s) < uint32(E) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bs+E*9)+5)) = s
at:
	bv = 255
	aH = aD&bv + 1
	if aH&bv == aH {
		az = aF
		aB = aA + 9
		aC = s
		aE = aH
		s = az
		aA = aB
		E = aC
		aD = aE
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b+72))) = -1
	by = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if by != -1 {
		goto au
	}
	Fn3675(m, b+72, b+336, l2, l3)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bz == -1 {
		goto av
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ep
	z = bz
	goto a
am:
	dB = m.G1
	Fn234(m, D, bo, dB+520648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bx = m.G1
	Fn2630(m, bp+4, bx+68785, 55, bx+520664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bw = m.G1
	Fn2630(m, ax, bw+68812, 65, bw+520680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dA+ay))) = s
	goto at
as:
	dz = m.G1
	Fn234(m, E, aF, dz+520696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(D) < uint32(bu) {
		goto aw
	}
	dy = m.G1
	Fn234(m, D, bu, dy+520712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	z = by
	goto a
av:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+772))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if uint32(dC) <= uint32(bA) {
		goto ax
	}
	Fn3249(m, b+32, d, bA, 4, 20)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI != -1 {
		goto D
	}
ax:
	w = b + 72
	f = b + 336
	Fn2715(m, w, f)
	a = m.M
	base.MemoryCopy(m, b+844, w, int32(256))
	dD = m.G0
	t = dD - 32
	m.G0 = t
	X = *(*int32)(unsafe.Add(a, uint32(f)+780))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if uint32(Y) <= uint32(X) {
		goto ay
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+784))
	if uint32(Y) <= uint32(u) {
		goto az
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+440))
	bC = 20
	F = *(*int32)(unsafe.Add(a, uint32(bB+u*bC)))
	Z = *(*int32)(unsafe.Add(a, uint32(bB+X*bC)))
	if Z == 0 {
		bL = F
		goto m
	}
	if F == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+456))
	if uint32(x) <= uint32(Z) {
		bK = Z
		goto n
	}
	if uint32(x) <= uint32(F) {
		bJ = F
		goto aA
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+452))
	bE = F
	bF = Z
aB:
	bG = 9
	bH = bD + bE*bG
	bI = bD + bF*bG
	dE = *(*int32)(unsafe.Add(a, uint32(bI)+1))
	*(*int32)(unsafe.Add(a, uint32(bH)+1)) = dE
	G = *(*int32)(unsafe.Add(a, uint32(bH)+5))
	aa = *(*int32)(unsafe.Add(a, uint32(bI)+5))
	if aa == 0 {
		bL = G
		goto m
	}
	if G == 0 {
		goto b
	}
	if uint32(x) <= uint32(aa) {
		bK = aa
		goto n
	}
	if uint32(G) < uint32(x) {
		bE = G
		bF = aa
		goto aB
	}
	bJ = G
aA:
	dF = m.G1
	Fn234(m, bJ, x, dF+520120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bO == -1 {
		goto aD
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	z = bO
	goto a
aE:
	Fn2731(m, t+8, b+772, X, u)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dJ == -1 {
		goto aF
	}
	eq = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = es
aG:
	m.G0 = t + 32
	goto aC
b:
	bM = m.G1
	Fn296(m, bM+211140, 40, bM+520136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if bL == 0 {
		goto aE
	}
	goto b
n:
	dI = m.G1
	Fn234(m, bK, x, dI+520104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	dH = m.G1
	Fn234(m, X, Y, dH+520776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dG = m.G1
	Fn234(m, u, Y, dG+520776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	dL = m.G1
	Fn234(m, u, bN, dL+520088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if uint32(bN) <= uint32(u) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = -1
	dK = *(*int32)(unsafe.Add(a, uint32(f)+440))
	*(*int32)(unsafe.Add(a, uint32(dK+u*20)+12)) = 0
	goto aG
aD:
	H = b + 336
	I = *(*int32)(unsafe.Add(a, uint32(H)+780))
	bP = *(*int32)(unsafe.Add(a, uint32(H)+444))
	if uint32(bP) <= uint32(I) {
		goto aI
	}
	dM = *(*int32)(unsafe.Add(a, uint32(H)+440))
	J = *(*int32)(unsafe.Add(a, uint32(dM+I*20)))
	if J == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(H)+456))
	if uint32(K) <= uint32(J) {
		bS = J
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+452))
	bQ = aJ + J*9
	dN = *(*int32)(unsafe.Add(a, uint32(bQ)+1))
	if dN != 1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+1)) = I
aJ:
	L = J
q:
	if uint32(K) <= uint32(L) {
		goto aK
	}
	y = *(*int32)(unsafe.Add(a, uint32(aJ+L*9)+5))
	if y == 0 {
		goto o
	}
	if uint32(K) <= uint32(y) {
		bS = y
		goto p
	}
	bR = aJ + y*9
	dO = *(*int32)(unsafe.Add(a, uint32(bR)+1))
	if dO != 1 {
		L = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+1)) = I
	L = y
	goto q
aL:
	Fn2740(m, b+72, b+336)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT == -1 {
		goto aM
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ew
	z = bT
	goto a
p:
	dR = m.G1
	Fn234(m, bS, K, dR+520152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto aL
aK:
	dQ = m.G1
	Fn234(m, L, K, dQ+520792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	dP = m.G1
	Fn234(m, I, bP, dP+520776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn2729(m, b+72, b+336)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bU != -1 {
		ex = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = ex
		ey = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = ey
		z = bU
		goto a
	}
	bV = b + 336
	Fn2738(m, bV)
	a = m.M
	Fn2741(m, bV)
	a = m.M
	bW = b + 368
	Fn2657(m, b+72, bW)
	a = m.M
	bX = b + 832
	aK = *(*int32)(unsafe.Add(a, uint32(b)+832))
	if aK == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bY + -1
	if bY != 1 {
		goto r
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+832))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+836))
	Fn2664(m, dS, dT)
	a = m.M
r:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(bX))) = ez
	dU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(b)+832))
	if dV != 0 {
		goto aN
	}
	bZ = 776
aO:
	dW = *(*int32)(unsafe.Add(a, uint32(b+336+bZ)))
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(b)+784))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if uint32(dX) <= uint32(b0) {
		goto aP
	}
	Fn3249(m, b+24, i, b0, 1, 9)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aL != -1 {
		goto B
	}
aP:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+796))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+804))
	if uint32(dY) <= uint32(b1) {
		goto aQ
	}
	b2 = 4
	Fn3249(m, b+16, B, b1, b2, b2)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aM != -1 {
		goto z
	}
aQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+808))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+816))
	if uint32(dZ) <= uint32(b3) {
		goto aR
	}
	b4 = 8
	Fn3249(m, b+b4, A, b3, 4, b4)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aN != -1 {
		goto x
	}
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+820))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+828))
	if uint32(d0) <= uint32(b5) {
		goto l
	}
	b6 = 4
	Fn3249(m, b, b+820, b5, b6, b6)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if aO == -1 {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aO == 0 {
		goto aS
	}
	Fn194(m, aO, d1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bZ = 784
	goto aO
aS:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var be, de, b, k, ac, df, dg, dh, ah, di, dj, bf, dk, ad, aD, aE int32
	var aF, dl, dm, dn, bg, bh, aG, do, s, bi, bj, dp, ae, bk, dq, dr int32
	var aH, ds, dt, T, u, bl, du, bm, bn, bo, t, aI, ai, aj, ak, bp int32
	var dv, aJ, bq, dw, br, dx, dy, bs, r, bt, dz, aK, bu, dA, bv, l int32
	var bw, dB, U, dC, aL, bx, al, dD, am, dE, c, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, by, v, dO, dP, dQ, dR, bz, w, dS, dT, dU, dV int32
	var bA, x, dW, dX, bB, dY, dZ, bC, y, d0, d1, bD, aM, d2, aN, d3 int32
	var g, d4, d5, d6, d7, d8, d9, O, V, P, bE, ea, bF, aO, bG, eb int32
	var bH, ec, ed, bI, aP, ee, bJ, aQ, ef, aR, bK, eg, eh, bL, z, ei int32
	var ej, ek, bM, el, em, en, eo, bN, A, ep, eq, bO, an, ao, er, es int32
	var af, et, eu, bP, bQ, ev, bR, ew, B, ex, bS, ap, aq, bT, ey, aS int32
	var bU, ez, bV, n, bW, eA, W, eB, ar, eC, as, eD, d, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, bX, C, eN, eO, bY, eP, eQ, bZ, D, eR int32
	var eS, b0, aT, eT, aU, eU, h, eV, eW, eX, eY, eZ, e0, Q, R, S int32
	var e1, aV, aW, b1, e2, b2, e3, e4, aX, aY, b3, aZ, b4, e5, e6, e7 int32
	var a0, b5, e8, b6, o, b7, b8, e9, X, b9, a1, fa, a2, fb, i, fc int32
	var fd, fe, ff, fg, fh, at, fi, au, fj, e, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ca, E, ft, fu, ag, fv, fw, cb, F, fx, fy, fz, fA int32
	var cc, G, fB, fC, cd, fD, fE, ce, H, fF, fG, fH, a3, fI, a4, cf int32
	var fJ, cg, fK, fL, av, ch, ci, aw, fM, a5, cj, fN, fO, fP, a6, ck int32
	var fQ, cl, p, cm, fR, Y, cn, a7, fS, a8, fT, j, fU, fV, fW, fX int32
	var fY, fZ, ax, f0, ay, f1, f, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var co, I, gb, gc, cp, a9, gd, ba, bb, cq, cr, ge, gf, gg, cs, J int32
	var gh, gi, ct, gj, gk, cu, K, gl, gm, cv, cw, Z, aa, ab, cx, q int32
	var bc, cy, cz, gn, gp, gq, gr, cA, gs, L, gt, gu, gv, cB, N, gw int32
	var gx int32
	var gy, gz, gA, gB, gC, gD, gE, cC, az, cD, cE, cF, cG, cH, cI, cJ int64
	var cK, cL, cM, cN, aA, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aB int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, aC, c7, c8, c9, da, db, bd int64
	var dc, dd int64
	be = 0
	de = m.G0
	b = de - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(k) < uint32(ac) {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(l3)))
	ad = df
	aD = dg
	aE = 2
p:
	aF = aE & 255
	switch aD {
	default:
		ae = aF
	case 1:
		goto q
	case 2:
		goto r
	}
f:
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+136))
	if uint32(bk) <= uint32(ae) {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+132))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+ae<<2)))
	aH = dr
t:
	if -1 < aH {
		T = aH
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn3163(m, b+64, b+72, aD, ad, aE)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ds != -1 {
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	T = dt
u:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if u == k {
		goto v
	}
	bl = l1 + 352
	du = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	bm = du & 31
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = k + -1
	aI = T
	ai = 0
	aj = be
	ak = be
w:
	if uint32(ac) <= uint32(t) {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+t))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bl+bp))))
	aJ = aI&134217727 + dv
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(bq) <= uint32(aJ) {
		goto y
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	br = *(*int32)(unsafe.Add(a, uint32(dw+aJ<<2)))
	if br <= -1 {
		goto z
	}
	bs = 0
	r = br
A:
	if bs&1 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
a:
	m.G0 = b + 80
	return
s:
	gu = m.G1
	gv = m.G0
	cB = 32
	N = gv - cB
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ae
	gw = m.G2
	dd = base.I64_extend_i32_u(gw+cB) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = dd | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = dd | base.I64_extend_i32_u(N+12)
	gx = m.G1
	Fn217(m, gx+1375, N+16, gu+530440)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if q == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bc
	gq = 3
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(gq)
	dc = 32
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = base.I32_wrap_i64(int64(uint64(bd)>>(uint(dc)%64)))&-256 | cx&255
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	gr = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(gr+369)<<(uint(dc)%64) | base.I64_extend_i32_u(b+64)
	cA = m.G1
	gs = m.G0
	L = gs - 32
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cA + 3000
	gt = 1
	*(*uint16)(unsafe.Add(a, uint32(L)+28)) = uint16(gt)
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = cA + 533916
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = L + 12
	Fn2771(m, L+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+64))
	cx = base.I32_wrap_i64(int64(uint64(bd) >> 32))
	q = m.Env.Malloc(m, int32(12))
	a = m.M
	bc = base.I32_wrap_i64(bd)
	cy = 2
	if uint32(cy) < uint32(bc) {
		goto G
	}
	cz = cy
H:
	switch cz {
	default:
	case 1:
		goto I
	case 2:
		goto F
	}
	if q == 0 {
		goto E
	}
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(gn)
J:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	m.Env.Free(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto a
o:
	dh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(dh+k))))
	di = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l3)))
	gy = *(*int64)(unsafe.Add(a, uint32(l1)+608))
	gz = *(*int64)(unsafe.Add(a, uint32(l1+616)))
	gA = *(*int64)(unsafe.Add(a, uint32(l1+624)))
	gB = *(*int64)(unsafe.Add(a, uint32(l1+632)))
	if gy|gz|(gA|gB) == 0 {
		goto K
	}
	bf = l1 + 608 + int32(uint32(ah)>>3)&16
	gC = *(*int64)(unsafe.Add(a, uint32(bf)))
	gD = *(*int64)(unsafe.Add(a, uint32(bf+8)))
	m.Env.X__lshrti3(m, b+48, gC, gD, ah&127)
	a = m.M
	gE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if gE&1 != 0 {
		*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ah)
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
		goto d
	}
K:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ah)+96)))
	ad = di
	aD = dj
	aE = dk
	goto p
r:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+89)))
	if dl == 1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	goto d
q:
	ae = aF + 6
	goto f
L:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+348))
	if !(uint32(dn) <= uint32(ad)) {
		ae = ad*6 + aF + 12
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	bh = int32(1) << (uint(bg) % 32)
	if !(27 <= uint32(bg&31)) {
		aH = int32(int64(bh) | int64(int32(1073741824)))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(bh)
	aG = m.G1
	do = m.G0
	s = do - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(s))) = aG + 475794
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG + 530088
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 72
	bi = m.G2
	cC = 32
	bj = 8
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(bi+28)<<(uint(cC)%64) | base.I64_extend_i32_u(s+bj)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(bi+bj)<<(uint(cC)%64) | base.I64_extend_i32_u(s)
	dp = m.G1
	Fn217(m, dp+3518, s+16, aG+530456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if k != 0 {
		goto M
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	aV = e1 + 1
	aW = aV + T&134217727
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(b1) <= uint32(aW) {
		goto N
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	b2 = *(*int32)(unsafe.Add(a, uint32(e2+aW<<2)))
	if b2 <= -1 {
		goto O
	}
	aX = b2
	aY = 0
P:
	if aY&1 == 0 {
		goto Q
	}
	b3 = m.Env.Malloc(m, int32(12))
	a = m.M
	if b3 != 0 {
		cp = 0
		a9 = b3
		goto g
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	goto a
R:
	if u != 0 {
		goto S
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	bF = ea + 1
	aO = bF + r&134217727
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(bG) <= uint32(aO) {
		goto T
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bH = *(*int32)(unsafe.Add(a, uint32(eb+aO<<2)))
	if bH <= -1 {
		goto U
	}
	bI = 0
	aP = bH
V:
	if bI&1 == 0 {
		goto W
	}
	ee = Fn3167(m, 0)
	a = m.M
	af = ee
X:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	if 1 < uint32(et) {
		goto Y
	}
	eu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bP = af
	bQ = eu
Z:
	m.Env.Free(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto a
aa:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	goto a
e:
	if u == t {
		goto R
	}
	bE = t + -1
	if uint32(l4) <= uint32(bE) {
		t = bE
		aI = r
		ai = O
		aj = V
		ak = P
		goto w
	}
	goto aa
ab:
	bD = 0
	aM = 4
	d2 = m.G1
	aN = d2 + 532576
	d3 = m.G0
	g = d3 - 32
	m.G0 = g
	if uint32(U) < uint32(bD) {
		goto ac
	}
	if uint32(U) < uint32(aM) {
		goto ad
	}
	d4 = m.G2
	cJ = base.I64_extend_i32_u(d4+32) << 32
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cJ | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cJ | base.I64_extend_i32_u(g+8)
	d9 = m.G1
	Fn217(m, d9+1881, g+16, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bB = 0
	dY = m.G1
	dZ = m.G0
	bC = 32
	y = dZ - bC
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bB
	d0 = m.G2
	cI = base.I64_extend_i32_u(d0+bC) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cI | base.I64_extend_i32_u(y+8)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cI | base.I64_extend_i32_u(y+12)
	d1 = m.G1
	Fn217(m, d1+1375, y+16, dY+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dU = m.G1
	dV = m.G0
	bA = 32
	x = dV - bA
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	dW = m.G2
	cH = base.I64_extend_i32_u(dW+bA) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = cH | base.I64_extend_i32_u(x+8)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = cH | base.I64_extend_i32_u(x+12)
	dX = m.G1
	Fn217(m, dX+1375, x+16, dU+532160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dQ = m.G1
	dR = m.G0
	bz = 32
	w = dR - bz
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aJ
	dS = m.G2
	cG = base.I64_extend_i32_u(dS+bz) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cG | base.I64_extend_i32_u(w+8)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cG | base.I64_extend_i32_u(w+12)
	dT = m.G1
	Fn217(m, dT+1375, w+16, dQ+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn3166(m, b+40, b+72, aI, bp<<8)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bs = dy
	r = dx
	goto A
B:
	if uint32(r) <= 134217727 {
		O = ai
		V = aj
		P = ak
		goto e
	}
	if r&134217728 != 0 {
		goto af
	}
	if r&1073741824 != 0 {
		Q = ai
		R = aj
		S = ak
		goto b
	}
	if r&536870912 == 0 {
		O = ai
		V = aj
		P = ak
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto a
af:
	bt = 0
	dz = *(*int32)(unsafe.Add(a, uint32(bn)+348))
	if dz == 1 {
		aL = bt
		goto h
	}
	aK = int32(uint32(r&134217727) >> (uint(bm) % 32))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(bu) <= uint32(aK) {
		goto ag
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	bv = dA + aK<<3
	l = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if l == 0 {
		goto ae
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	if dB&2 == 0 {
		aL = bt
		goto h
	}
	if uint32(l) < 13 {
		goto ah
	}
	U = l + -13
	if uint32(U) <= 3 {
		goto ab
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+21))
	aL = dC
h:
	bx = 1
	O = bx
	V = aL
	P = t + bx
	goto e
ag:
	dM = m.G1
	dN = m.G0
	by = 32
	v = dN - by
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aK
	dO = m.G2
	cF = base.I64_extend_i32_u(dO+by) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cF | base.I64_extend_i32_u(v+8)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cF | base.I64_extend_i32_u(v+12)
	dP = m.G1
	Fn217(m, dP+1375, v+16, dM+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	al = 13
	dD = m.G1
	am = dD + 530840
	dE = m.G0
	c = dE - 32
	m.G0 = c
	if uint32(l) < uint32(al) {
		goto ai
	}
	if uint32(l) < uint32(l) {
		goto aj
	}
	dF = m.G2
	az = base.I64_extend_i32_u(dF+32) << 32
	if uint32(al) <= uint32(l) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az | base.I64_extend_i32_u(c+8)
	dG = m.G1
	Fn217(m, dG+1206, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = az | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az | base.I64_extend_i32_u(c+8)
	dL = m.G1
	Fn217(m, dL+1881, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	dJ = m.G2
	cE = base.I64_extend_i32_u(dJ+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cE | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cE | base.I64_extend_i32_u(c+8)
	dK = m.G1
	Fn217(m, dK+1881, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	dH = m.G2
	cD = base.I64_extend_i32_u(dH+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cD | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cD | base.I64_extend_i32_u(c+8)
	dI = m.G1
	Fn217(m, dI+1824, c+16, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	d7 = m.G2
	cL = base.I64_extend_i32_u(d7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cL | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cL | base.I64_extend_i32_u(g+8)
	d8 = m.G1
	Fn217(m, d8+1881, g+16, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	d5 = m.G2
	cK = base.I64_extend_i32_u(d5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cK | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cK | base.I64_extend_i32_u(g+8)
	d6 = m.G1
	Fn217(m, d6+1824, g+16, aN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aq = 1
	bT = 0
	ey = *(*int32)(unsafe.Add(a, uint32(bn)+348))
	if ey == aq {
		Q = aq
		R = bT
		S = ap
		goto b
	}
	aS = int32(uint32(bS&134217727) >> (uint(bm) % 32))
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(bU) <= uint32(aS) {
		goto al
	}
	ez = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	bV = ez + aS<<3
	n = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if n == 0 {
		goto am
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+8)))
	if eA&2 == 0 {
		Q = aq
		R = bT
		S = ap
		goto b
	}
	if uint32(n) < 13 {
		goto an
	}
	W = n + -13
	if uint32(W) <= 3 {
		goto ao
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bW)+21))
	Q = aq
	R = eB
	S = ap
	goto b
Y:
	ev = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(ev+369)<<32 | base.I64_extend_i32_u(b+64)
	bR = m.G1
	ew = m.G0
	B = ew - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bR + 3000
	ex = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(ex)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bR + 533916
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn2771(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if r&1073741824 != 0 {
		Q = O
		R = V
		S = P
		goto b
	}
	if O&1 == 0 {
		Q = O
		R = V
		S = P
		goto b
	}
	if uint32(P) <= uint32(u) {
		Q = O
		R = V
		S = P
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 2
	goto a
k:
	if bO != 1 {
		goto aq
	}
	ao = m.Env.Malloc(m, int32(12))
	a = m.M
	if ao == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = u
	er = 1
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(er)
	bP = ao
	bQ = u
	goto Z
ar:
	bO = 0
	an = bM
	goto k
T:
	en = m.G1
	eo = m.G0
	bN = 32
	A = eo - bN
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aO
	ep = m.G2
	cN = base.I64_extend_i32_u(ep+bN) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cN | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cN | base.I64_extend_i32_u(A+12)
	eq = m.G1
	Fn217(m, eq+1375, A+16, en+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bJ = u + -1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bo+bJ))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bl+aQ))))
	aR = r&134217727 + ef
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(aR) < uint32(bK) {
		goto as
	}
	eg = m.G1
	eh = m.G0
	bL = 32
	z = eh - bL
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aR
	ei = m.G2
	cM = base.I64_extend_i32_u(ei+bL) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cM | base.I64_extend_i32_u(z+8)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cM | base.I64_extend_i32_u(z+12)
	ej = m.G1
	Fn217(m, ej+1375, z+16, eg+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn3166(m, b+24, b+72, r, bF<<16|1)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bI = ed
	aP = ec
	goto V
W:
	if aP&134217728 == 0 {
		goto j
	}
	bS = aP
	ap = 0
	goto i
as:
	ek = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	bM = *(*int32)(unsafe.Add(a, uint32(ek+aR<<2)))
	if -1 < bM {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn3166(m, b+32, b+72, r, aQ<<8)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)+36))
	em = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bO = em
	an = el
	goto k
aq:
	if an&134217728 != 0 {
		bS = an
		ap = u
		goto i
	}
	if an&536870912 == 0 {
		goto j
	}
	es = Fn3169(m, aQ, bJ)
	a = m.M
	af = es
	goto X
ao:
	b0 = 0
	aT = 4
	eT = m.G1
	aU = eT + 532576
	eU = m.G0
	h = eU - 32
	m.G0 = h
	if uint32(W) < uint32(b0) {
		goto at
	}
	if uint32(W) < uint32(aT) {
		goto au
	}
	eV = m.G2
	cS = base.I64_extend_i32_u(eV+32) << 32
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cS | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cS | base.I64_extend_i32_u(h+8)
	e0 = m.G1
	Fn217(m, e0+1881, h+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bY = 0
	eP = m.G1
	eQ = m.G0
	bZ = 32
	D = eQ - bZ
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bY
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bY
	eR = m.G2
	cR = base.I64_extend_i32_u(eR+bZ) << 32
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = cR | base.I64_extend_i32_u(D+8)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = cR | base.I64_extend_i32_u(D+12)
	eS = m.G1
	Fn217(m, eS+1375, D+16, eP+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	eL = m.G1
	eM = m.G0
	bX = 32
	C = eM - bX
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aS
	eN = m.G2
	cQ = base.I64_extend_i32_u(eN+bX) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cQ | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cQ | base.I64_extend_i32_u(C+12)
	eO = m.G1
	Fn217(m, eO+1375, C+16, eL+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	ar = 13
	eC = m.G1
	as = eC + 530840
	eD = m.G0
	d = eD - 32
	m.G0 = d
	if uint32(n) < uint32(ar) {
		goto av
	}
	if uint32(n) < uint32(n) {
		goto aw
	}
	eE = m.G2
	aA = base.I64_extend_i32_u(eE+32) << 32
	if uint32(ar) <= uint32(n) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA | base.I64_extend_i32_u(d+8)
	eF = m.G1
	Fn217(m, eF+1206, d+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aA | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aA | base.I64_extend_i32_u(d+8)
	eK = m.G1
	Fn217(m, eK+1881, d+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	eI = m.G2
	cP = base.I64_extend_i32_u(eI+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cP | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cP | base.I64_extend_i32_u(d+8)
	eJ = m.G1
	Fn217(m, eJ+1881, d+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	eG = m.G2
	cO = base.I64_extend_i32_u(eG+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cO | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cO | base.I64_extend_i32_u(d+8)
	eH = m.G1
	Fn217(m, eH+1824, d+16, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	eY = m.G2
	cU = base.I64_extend_i32_u(eY+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cU | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cU | base.I64_extend_i32_u(h+8)
	eZ = m.G1
	Fn217(m, eZ+1881, h+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	eW = m.G2
	cT = base.I64_extend_i32_u(eW+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cT | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = cT | base.I64_extend_i32_u(h+8)
	eX = m.G1
	Fn217(m, eX+1824, h+16, aU)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
l:
	Z = cv
	aa = cw
	ab = 0
	goto c
ay:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	ct = 0
	gj = m.G1
	gk = m.G0
	cu = 32
	K = gk - cu
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ct
	gl = m.G2
	db = base.I64_extend_i32_u(gl+cu) << 32
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = db | base.I64_extend_i32_u(K+8)
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = db | base.I64_extend_i32_u(K+12)
	gm = m.G1
	Fn217(m, gm+1375, K+16, gj+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	gf = m.G1
	gg = m.G0
	cs = 32
	J = gg - cs
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = a4
	gh = m.G2
	da = base.I64_extend_i32_u(gh+cs) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = da | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = da | base.I64_extend_i32_u(J+12)
	gi = m.G1
	Fn217(m, gi+1375, J+16, gf+528600)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ge = *(*int32)(unsafe.Add(a, uint32(cq)+21))
	Z = cr
	aa = ge
	ab = 1
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ba
	m.Env.Free(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967298
	goto a
g:
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(gd)
	ba = cp
	bb = a9
	goto n
aB:
	fH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(fH+ag))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l1+a3)+352)))
	a4 = T&134217727 + fI
	cf = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(cf) <= uint32(a4) {
		goto aA
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)+120))
	cg = *(*int32)(unsafe.Add(a, uint32(fJ+a4<<2)))
	if cg <= -1 {
		goto aC
	}
	av = cg
	ch = 0
aD:
	if ch&1 == 0 {
		goto aE
	}
	ci = m.Env.Malloc(m, int32(12))
	a = m.M
	if ci != 0 {
		cp = k
		a9 = ci
		goto g
	}
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cd = 0
	fD = m.G1
	fE = m.G0
	ce = 32
	H = fE - ce
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cd
	fF = m.G2
	c3 = base.I64_extend_i32_u(fF+ce) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = c3 | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = c3 | base.I64_extend_i32_u(H+12)
	fG = m.G1
	Fn217(m, fG+1375, H+16, fD+527196)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	fz = m.G1
	fA = m.G0
	cc = 32
	G = fA - cc
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aW
	fB = m.G2
	c2 = base.I64_extend_i32_u(fB+cc) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = c2 | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = c2 | base.I64_extend_i32_u(G+12)
	fC = m.G1
	Fn217(m, fC+1375, G+16, fz+528632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ag = k + -1
	if uint32(ag) < uint32(ac) {
		goto aB
	}
	fv = m.G1
	fw = m.G0
	cb = 32
	F = fw - cb
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ag
	fx = m.G2
	c1 = base.I64_extend_i32_u(fx+cb) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = c1 | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = c1 | base.I64_extend_i32_u(F+12)
	fy = m.G1
	Fn217(m, fy+1375, F+16, fv+532144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn3166(m, b+8, b+72, T, aV<<16|1)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = e3
	aY = e4
	goto P
Q:
	if aX&134217728 == 0 {
		cv = aY
		cw = aV
		goto l
	}
	aZ = 1
	b4 = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+348))
	if e6 == aZ {
		Z = b4
		aa = 0
		ab = aZ
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	a0 = int32(uint32(aX&134217727) >> (uint(e7) % 32))
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(b5) <= uint32(a0) {
		goto aG
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	b6 = e8 + a0<<3
	o = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if o == 0 {
		goto aF
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+8)))
	if e9&2 == b7 {
		Z = b4
		aa = b7
		ab = aZ
		goto c
	}
	if uint32(o) < 13 {
		goto aH
	}
	X = o + -13
	if 3 < uint32(X) {
		cq = b8
		cr = 0
		goto m
	}
	b9 = 0
	a1 = 4
	fa = m.G1
	a2 = fa + 532576
	fb = m.G0
	i = fb - 32
	m.G0 = i
	if uint32(X) < uint32(b9) {
		goto aI
	}
	if uint32(X) < uint32(a1) {
		goto aJ
	}
	fc = m.G2
	cV = base.I64_extend_i32_u(fc+32) << 32
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cV | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cV | base.I64_extend_i32_u(i+8)
	fh = m.G1
	Fn217(m, fh+1881, i+16, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	fr = m.G1
	fs = m.G0
	ca = 32
	E = fs - ca
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b5
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = a0
	ft = m.G2
	c0 = base.I64_extend_i32_u(ft+ca) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = c0 | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = c0 | base.I64_extend_i32_u(E+12)
	fu = m.G1
	Fn217(m, fu+1375, E+16, fr+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	at = 13
	fi = m.G1
	au = fi + 530840
	fj = m.G0
	e = fj - 32
	m.G0 = e
	if uint32(o) < uint32(at) {
		goto aK
	}
	if uint32(o) < uint32(o) {
		goto aL
	}
	fk = m.G2
	aB = base.I64_extend_i32_u(fk+32) << 32
	if uint32(at) <= uint32(o) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aB | base.I64_extend_i32_u(e+8)
	fl = m.G1
	Fn217(m, fl+1206, e+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	ff = m.G2
	cX = base.I64_extend_i32_u(ff+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cX | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cX | base.I64_extend_i32_u(i+8)
	fg = m.G1
	Fn217(m, fg+1881, i+16, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	fd = m.G2
	cW = base.I64_extend_i32_u(fd+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cW | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cW | base.I64_extend_i32_u(i+8)
	fe = m.G1
	Fn217(m, fe+1824, i+16, a2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aB | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aB | base.I64_extend_i32_u(e+8)
	fq = m.G1
	Fn217(m, fq+1881, e+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	fo = m.G2
	cZ = base.I64_extend_i32_u(fo+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cZ | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cZ | base.I64_extend_i32_u(e+8)
	fp = m.G1
	Fn217(m, fp+1881, e+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	fm = m.G2
	cY = base.I64_extend_i32_u(fm+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cY | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cY | base.I64_extend_i32_u(e+8)
	fn = m.G1
	Fn217(m, fn+1824, e+16, au)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	Fn3166(m, b+16, b+72, T, a3<<8)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = fK
	ch = fL
	goto aD
aE:
	if av&134217728 != 0 {
		goto aN
	}
	if av&536870912 == 0 {
		cv = k
		cw = ag
		goto l
	}
	aw = m.Env.Malloc(m, int32(12))
	a = m.M
	if aw == 0 {
		goto ay
	}
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(a3)
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(fM)
	ba = ag
	bb = aw
	goto n
aN:
	a5 = 1
	cj = 0
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+348))
	if fO == a5 {
		Z = k
		aa = cj
		ab = a5
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	a6 = int32(uint32(av&134217727) >> (uint(fP) % 32))
	ck = *(*int32)(unsafe.Add(a, uint32(l2)+148))
	if uint32(ck) <= uint32(a6) {
		goto aO
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l2)+144))
	cl = fQ + a6<<3
	p = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if p == 0 {
		goto az
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+8)))
	if fR&2 == 0 {
		Z = k
		aa = cj
		ab = a5
		goto c
	}
	if uint32(p) < 13 {
		goto aP
	}
	Y = p + -13
	if 3 < uint32(Y) {
		cq = cm
		cr = k
		goto m
	}
	cn = 0
	a7 = 4
	fS = m.G1
	a8 = fS + 532576
	fT = m.G0
	j = fT - 32
	m.G0 = j
	if uint32(Y) < uint32(cn) {
		goto aQ
	}
	if uint32(Y) < uint32(a7) {
		goto aR
	}
	fU = m.G2
	c4 = base.I64_extend_i32_u(fU+32) << 32
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c4 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c4 | base.I64_extend_i32_u(j+8)
	fZ = m.G1
	Fn217(m, fZ+1881, j+16, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	f9 = m.G1
	ga = m.G0
	co = 32
	I = ga - co
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a6
	gb = m.G2
	c9 = base.I64_extend_i32_u(gb+co) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = c9 | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = c9 | base.I64_extend_i32_u(I+12)
	gc = m.G1
	Fn217(m, gc+1375, I+16, f9+528616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ax = 13
	f0 = m.G1
	ay = f0 + 530840
	f1 = m.G0
	f = f1 - 32
	m.G0 = f
	if uint32(p) < uint32(ax) {
		goto aS
	}
	if uint32(p) < uint32(p) {
		goto aT
	}
	f2 = m.G2
	aC = base.I64_extend_i32_u(f2+32) << 32
	if uint32(ax) <= uint32(p) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aC | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aC | base.I64_extend_i32_u(f+8)
	f3 = m.G1
	Fn217(m, f3+1206, f+16, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	fX = m.G2
	c6 = base.I64_extend_i32_u(fX+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c6 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c6 | base.I64_extend_i32_u(j+8)
	fY = m.G1
	Fn217(m, fY+1881, j+16, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	fV = m.G2
	c5 = base.I64_extend_i32_u(fV+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = c5 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = c5 | base.I64_extend_i32_u(j+8)
	fW = m.G1
	Fn217(m, fW+1824, j+16, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aC | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aC | base.I64_extend_i32_u(f+8)
	f8 = m.G1
	Fn217(m, f8+1881, f+16, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	f6 = m.G2
	c8 = base.I64_extend_i32_u(f6+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c8 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c8 | base.I64_extend_i32_u(f+8)
	f7 = m.G1
	Fn217(m, f7+1881, f+16, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	f4 = m.G2
	c7 = base.I64_extend_i32_u(f4+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c7 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = c7 | base.I64_extend_i32_u(f+8)
	f5 = m.G1
	Fn217(m, f5+1824, f+16, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if q == 0 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(cx)
	gp = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(gp)
	goto J
G:
	cz = bc + -3
	goto H
}
func Fn3694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dn, b, do, bf, dp, ao, dq, bg, ap, bh, bi, K, dr, ds, bj, aq int32
	var bk, d, ar, bl, L, as, N, bm, bn, O, dt, bo, G, bp, at, P int32
	var du, bq, br, au, av, A, aw, bs, bt, g, ax, dv, dw, ay, Q, dx int32
	var bu, B, bv, dy, n, dz, az, dA, bw, bx, aA, dB, dC, o, aB, by int32
	var dD, bz, aC, dE, dF, dG, dH, dI, R, bA, H, bB, dJ, p, bC, S int32
	var dK, T, bD, dL, q, aD, bE, bF, dM, bG, bH, aE, aF, dN, dO, dP int32
	var dQ, bI, bJ, dR, bK, dS, bL, I, bM, dT, r, U, bN, dU, s, aG int32
	var bO, bP, dV, bQ, bR, aH, aI, dW, dX, dY, dZ, d0, d1, V, bS, aJ int32
	var d2, aK, d3, d4, t, aL, bT, d5, bU, aM, d6, d7, d8, d9, ea, bV int32
	var bW, e, aN, bX, C, aO, W, bY, bZ, X, eb, aP, b0, b1, b2, Y int32
	var ec, Z, i, aQ, aR, f, aa, ed, ee, ef, aS, eg, eh, u, aT, b3 int32
	var ei, b4, aU, ej, ek, el, em, en, D, eo, ep, eq, b5, b6, b7, b8 int32
	var er, b9, v, E, aV, ca, cb, F, es, ab, cc, et, w, aW, cd, ce int32
	var eu, cf, cg, aX, aY, ev, ew, ex, ey, ch, ci, ez, cj, eA, ck, cl int32
	var J, eB, x, ac, cm, eC, y, aZ, cn, co, eD, cp, cq, a0, a1, eE int32
	var eF, eG, eH, eI, eJ, cr, ad, a2, eK, eL, a3, eM, eN, z, a4, cs int32
	var eO, ct, a5, eP, eQ, eR, eS, eT, cu, eU, cv, cw, a6, ae, cx, cy int32
	var af, cz, ag, eV, eW, cA, cB, cC, eX, cD, ah, eY, eZ, cE, e0, cF int32
	var ai, e1, e2, cG, e3, aj, cH, e4, e5, cI, e6, ak, h, a7, a8, c int32
	var al, cJ, cK, a9, cL, ba, l, bb, cM, bc, cN, bd, cO, be, cP, cQ int32
	var cR, cS, am, cT, e7, cU, cV, cW, cX, j, cY, e8, cZ, c0, e9, c1 int32
	var c2, fa, c3, c4, fb, c5, c6, c7, c8, c9, an, da, fc, fd, db, dc int32
	var dd, k, de, fe, ff, df, fg, fh, dg, fi, fj, dh, fk, fl, di, fm int32
	var dj int32
	var dk, fn, dl, fo, fp, fq, dm, fr, fs, ft int64
	dn = m.G0
	b = dn - 48
	m.G0 = b
	do = *(*int32)(unsafe.Add(a, uint32(l2)))
	if do == -1 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bf == -1 {
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dk = base.I64_extend_i32_u(dp) * base.I64_extend_i32_u(ao)
	if base.I32_wrap_i64(int64(uint64(dk)>>32)) != 0 {
		goto D
	}
	bg = base.I32_wrap_i64(dk)
E:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(bg) <= uint32(ap) {
		aq = ap
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ao == 0 {
		goto F
	}
	bi = ao
	K = bh
G:
	dr = *(*int32)(unsafe.Add(a, uint32(K)))
	if dr == 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(K+4)))
	m.Env.Free(m, ds)
	a = m.M
H:
	bj = bi + -1
	if bj != 0 {
		bi = bj
		K = K + 16
		goto G
	}
F:
	if bf == 0 {
		goto I
	}
	m.Env.Free(m, bh)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = -1
	aq = ap
i:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bk != 1 {
		goto J
	}
	Fn3696(m, b+8, l2, l3)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		goto b
	}
	ar = 0
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(L)+8)))
	dl = base.I64_extend_i32_u(bl) * fn
	if base.I32_wrap_i64(int64(uint64(dl)>>32)) == ar {
		goto K
	}
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bg = -1
	goto E
h:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = dq
	goto i
b:
	e6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e6 == -1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(aq) < uint32(ak) {
		goto L
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a7 = ak << 4
	a8 = h + a7
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bk == 0 {
		goto M
	}
	if ak == 0 {
		goto a
	}
	al = a7 + -16
	if c == 0 {
		goto N
	}
	if al&16 == 0 {
		goto O
	}
	ba = h
j:
	if al == 0 {
		goto a
	}
	l = ba
P:
	bb = l + 8
	cM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if uint32(cM) <= uint32(c) {
		goto Q
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	*(*uint8)(unsafe.Add(a, uint32(l+12))) = uint8(bc)
	if c == bc {
		goto R
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l+4)))
	base.MemoryCopy(m, cN, cN+(cM-c), c)
R:
	*(*int32)(unsafe.Add(a, uint32(bb))) = c
Q:
	bd = l + 24
	cO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(cO) <= uint32(c) {
		goto S
	}
	be = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	*(*uint8)(unsafe.Add(a, uint32(l+28))) = uint8(be)
	if c == be {
		goto T
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l+20)))
	base.MemoryCopy(m, cP, cP+(cO-c), c)
T:
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
S:
	cQ = l + 32
	if cQ != a8 {
		l = cQ
		goto P
	}
a:
	fm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fm
	ft = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ft
	m.G0 = b + 48
	return
d:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e3 == -1 {
		goto U
	}
	Fn3237(m, l2)
	a = m.M
U:
	if G == 0 {
		goto V
	}
	aj = P
	cH = G
W:
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if e4 == 0 {
		goto X
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	m.Env.Free(m, e5)
	a = m.M
X:
	cI = cH + -1
	if cI != 0 {
		aj = aj + 16
		cH = cI
		goto W
	}
V:
	if du == 0 {
		goto b
	}
	m.Env.Free(m, P)
	a = m.M
	goto b
Y:
	cF = br
	ai = au
Z:
	e1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if e1 == 0 {
		goto aa
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	m.Env.Free(m, e2)
	a = m.M
aa:
	cG = cF + -16
	if cG != 0 {
		cF = cG
		ai = ai + 16
		goto Z
	}
	goto d
J:
	Fn3696(m, b+16, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto b
	}
	aN = 0
	bX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(C)+8)))
	dm = base.I64_extend_i32_u(bX) * fq
	if base.I32_wrap_i64(int64(uint64(dm)>>32)) == aN {
		goto ab
	}
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	as = base.I32_wrap_i64(dl)
	N = as << 4
	if 268435455 < uint32(as) {
		O = ar
		goto k
	}
	if 2147483644 < uint32(N) {
		O = ar
		goto k
	}
	bm = 0
	if N == bm {
		bo = 4
		G = bl
		bp = bm
		goto l
	}
	bn = m.Env.Malloc(m, N)
	a = m.M
	if bn != 0 {
		goto ac
	}
	O = 4
k:
	if O == 0 {
		goto ad
	}
	Fn194(m, O, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bo
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = at
	if bq == at {
		goto d
	}
	br = bq << 4
	au = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if G == 0 {
		goto Y
	}
	av = P + G<<4
	A = au
	aw = 0
ae:
	bs = 1
	bt = A + 16
	g = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(A)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	ay = P
af:
	if aw == 0 {
		goto ag
	}
	Q = ay
ah:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(Q+12))))
	if dx != 0 {
		H = Q
		goto m
	}
	bu = Q + 16
	if bu != av {
		Q = bu
		goto ah
	}
n:
	if dv == 0 {
		goto ai
	}
	m.Env.Free(m, ax)
	a = m.M
ai:
	if bt != au+br {
		A = bt
		aw = aw + bs
		goto ae
	}
	goto d
ac:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = bn
	G = dt
	bp = as
	goto l
ad:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn194(m, 1, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn194(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bW = m.G1
	Fn217(m, bW+201954, 35, bW+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bB = H + 16
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	p = dJ + g
	if p <= -1 {
		goto al
	}
	if p != 0 {
		goto am
	}
	S = 1
an:
	dK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(dK)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	if uint32(p) < uint32(g) {
		goto ao
	}
	if g == 0 {
		goto o
	}
	if g == 0 {
		goto o
	}
	base.MemoryCopy(m, S, ax, g)
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	bL = p
	I = g
	bM = S
ap:
	dT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	r = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(r) <= uint32(bL-I) {
		goto aq
	}
	U = b + 32
	bN = 1
	dU = m.G0
	s = dU - 16
	m.G0 = s
	aG = r + I
	if uint32(r) <= uint32(aG) {
		goto ar
	}
	bO = 0
	Fn257(m, bO, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	B = ay
as:
	bv = B + 12
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dy != 0 {
		H = B
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if n != 0 {
		goto at
	}
	bw = 1
	bx = 0
au:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA != dB {
		goto p
	}
	dC = m.G0
	o = dC - 16
	m.G0 = o
	aB = 4
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = by << 1
	if uint32(aB) < uint32(bz) {
		goto av
	}
	aC = aB
aw:
	Fn3691(m, o+aB, by, dD, aC, 4, 16)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if dE != 1 {
		goto ax
	}
	dF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn257(m, dF, dG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dz = *(*int32)(unsafe.Add(a, uint32(B+4)))
	az = m.Env.Malloc(m, n)
	a = m.M
	if az == 0 {
		goto aj
	}
	if n == 0 {
		goto ay
	}
	base.MemoryCopy(m, az, dz, n)
ay:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = az
	bx = dA
	goto au
p:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = dI + aA<<4
	*(*uint8)(unsafe.Add(a, uint32(R)+12)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(R))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA + 1
	bA = B + 16
	if bA != av {
		B = bA
		goto as
	}
	goto n
av:
	aC = bz
	goto aw
ax:
	dH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = dH
	m.G0 = o + 16
	goto p
am:
	bC = m.Env.Malloc(m, p)
	a = m.M
	if bC == 0 {
		goto ak
	}
	S = bC
	goto an
q:
	if dw&bs != 0 {
		goto az
	}
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(d2)
az:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if aK != d3 {
		goto r
	}
	d4 = m.G0
	t = d4 - 16
	m.G0 = t
	aL = 4
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bU = bT << 1
	if uint32(aL) < uint32(bU) {
		goto aA
	}
	aM = aL
aB:
	Fn3691(m, t+aL, bT, d5, aM, 4, 16)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if d6 != 1 {
		goto aC
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn257(m, d7, d8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	T = b + 32
	bD = 1
	dL = m.G0
	q = dL - 16
	m.G0 = q
	aD = g + 0
	if uint32(g) <= uint32(aD) {
		goto aD
	}
	bE = 0
	Fn257(m, bE, bE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if g == 0 {
		goto aF
	}
	base.MemoryCopy(m, bJ+bI, ax, g)
aF:
	bK = bI + g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bK
	if dR != 1 {
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bL = dS
	I = bK
	bM = bJ
	goto ap
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	dM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bG = 8
	bH = bF << 1
	if uint32(aD) < uint32(bH) {
		goto aG
	}
	aE = aD
aH:
	if uint32(aE) < uint32(bG) {
		goto aI
	}
	aF = aE
aJ:
	Fn3691(m, q+4, bF, dM, aF, bD, bD)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if dN != 1 {
		goto aK
	}
	dO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Fn257(m, dO, dP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	aE = bH
	goto aH
aI:
	aF = bG
	goto aJ
aK:
	dQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(T))) = aF
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dQ
	m.G0 = q + 16
	goto aE
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aJ + r
	goto q
s:
	if r == 0 {
		aJ = V
		goto e
	}
	base.MemoryCopy(m, bS+V, dT, r)
	aJ = V
	goto e
aq:
	if r == 0 {
		aJ = I
		goto e
	}
	V = I
	bS = bM
	goto s
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V = d1
	bS = d0
	goto s
ar:
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	dV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bQ = 8
	bR = bP << 1
	if uint32(aG) < uint32(bR) {
		goto aM
	}
	aH = aG
aN:
	if uint32(aH) < uint32(bQ) {
		goto aO
	}
	aI = aH
aP:
	Fn3691(m, s+4, bP, dV, aI, bN, bN)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if dW != 1 {
		goto aQ
	}
	dX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Fn257(m, dX, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	aH = bR
	goto aN
aO:
	aI = bQ
	goto aP
aQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(U))) = aI
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = dZ
	m.G0 = s + 16
	goto aL
r:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = ea + aK<<4
	fo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(bV)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(bV))) = fp
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK + 1
	if bB != av {
		ay = bB
		goto af
	}
	goto n
aA:
	aM = bU
	goto aB
aC:
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d9
	m.G0 = t + 16
	goto r
ab:
	aO = base.I32_wrap_i64(dm)
	W = aO << 4
	if 268435455 < uint32(aO) {
		X = aN
		goto t
	}
	if 2147483644 < uint32(W) {
		X = aN
		goto t
	}
	bY = 0
	if W == bY {
		aP = bX
		b0 = 4
		b1 = bY
		goto u
	}
	bZ = m.Env.Malloc(m, W)
	a = m.M
	if bZ != 0 {
		goto aR
	}
	X = 4
t:
	if X == 0 {
		goto aS
	}
	Fn194(m, X, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b2
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b0
	ec = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	Z = Y + aP<<4
	if aP == b2 {
		af = Y
		goto v
	}
	i = Y
	aQ = 0
w:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == -1 {
		goto aT
	}
	f = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(i+12))))
	if ed&1 != 0 {
		goto aU
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i+15))))
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(ee)
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(i+13))))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ef)
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS != eg {
		goto x
	}
	eh = m.G0
	u = eh - 16
	m.G0 = u
	aT = 4
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b4 = b3 << 1
	if uint32(aT) < uint32(b4) {
		goto aV
	}
	aU = aT
aW:
	Fn3691(m, u+aT, b3, ei, aU, 4, 16)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ej != 1 {
		goto aX
	}
	ek = *(*int32)(unsafe.Add(a, uint32(u)+8))
	el = *(*int32)(unsafe.Add(a, uint32(u)+12))
	Fn257(m, ek, el)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	eb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = eb
	b0 = bZ
	b1 = aO
	goto u
aS:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if ec == 0 {
		goto aY
	}
	m.Env.Free(m, Y)
	a = m.M
aY:
	cB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cC
	if cB == cC {
		goto aZ
	}
	eX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cD = cB
	ah = eX
a0:
	eY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eY == 0 {
		goto a1
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	m.Env.Free(m, eZ)
	a = m.M
a1:
	cE = cD + -1
	if cE != 0 {
		cD = cE
		ah = ah + 16
		goto a0
	}
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e0 == -1 {
		goto b
	}
	Fn3237(m, l2)
	a = m.M
	goto b
v:
	if Z == af {
		goto c
	}
	cz = int32(uint32(Z-af) >> 4)
	ag = af
a2:
	eV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eV == 0 {
		goto a3
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	m.Env.Free(m, eW)
	a = m.M
a3:
	cA = cz + -1
	if cA != 0 {
		cz = cA
		ag = ag + 16
		goto a2
	}
	goto c
aU:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if b6 == 0 {
		cx = aQ
		goto y
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	er = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = er + f
	if b9 < b7 {
		a6 = aQ
		ae = b7
		goto f
	}
	v = b9
	E = b8 + 24
	aV = b6<<4 + -16
a4:
	if v != 0 {
		goto a5
	}
	F = 1
a6:
	es = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	if uint32(v) < uint32(f) {
		goto a7
	}
	if f == 0 {
		goto z
	}
	if f == 0 {
		goto z
	}
	base.MemoryCopy(m, F, aa, f)
z:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	ck = v
	cl = F
	J = f
a8:
	eB = *(*int32)(unsafe.Add(a, uint32(E+-20)))
	x = *(*int32)(unsafe.Add(a, uint32(E+-16)))
	if uint32(x) <= uint32(ck-J) {
		goto a9
	}
	ac = b + 32
	cm = 1
	eC = m.G0
	y = eC - 16
	m.G0 = y
	aZ = x + J
	if uint32(x) <= uint32(aZ) {
		goto ba
	}
	cn = 0
	Fn257(m, cn, cn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	af = i + 16
	goto v
x:
	en = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = en + aS<<4
	eo = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+12)) = uint8(eo)
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*uint16)(unsafe.Add(a, uint32(D)+13)) = uint16(ep)
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	*(*uint8)(unsafe.Add(a, uint32(D)+15)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS + 1
	b5 = i + 16
	if b5 != Z {
		i = b5
		goto w
	}
	goto c
aV:
	aU = b4
	goto aW
aX:
	em = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = em
	m.G0 = u + 16
	goto x
y:
	if aR == 0 {
		goto bb
	}
	m.Env.Free(m, aa)
	a = m.M
bb:
	cy = i + 16
	if cy != Z {
		i = cy
		aQ = cx
		goto w
	}
	goto c
f:
	if ae == 0 {
		goto bc
	}
	Fn194(m, ae, a6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	a6 = F
	ae = cv
	goto f
a5:
	ca = 1
	cb = Fn252(m, v, ca)
	a = m.M
	if cb != 0 {
		F = cb
		goto a6
	}
	a6 = v
	ae = ca
	goto f
A:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(E+-12))))
	if eK != 0 {
		goto be
	}
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(eL)
be:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 != eM {
		goto B
	}
	eN = m.G0
	z = eN - 16
	m.G0 = z
	a4 = 4
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	eO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ct = cs << 1
	if uint32(a4) < uint32(ct) {
		goto bf
	}
	a5 = a4
bg:
	Fn3691(m, z+a4, cs, eO, a5, 4, 16)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if eP != 1 {
		goto bh
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Fn257(m, eQ, eR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	ab = b + 32
	cc = 1
	et = m.G0
	w = et - 16
	m.G0 = w
	aW = f + 0
	if uint32(f) <= uint32(aW) {
		goto bi
	}
	cd = 0
	Fn257(m, cd, cd)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if f == 0 {
		goto bk
	}
	base.MemoryCopy(m, ci+ch, aa, f)
bk:
	cj = ch + f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	if ez != 1 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ck = eA
	cl = ci
	J = cj
	goto a8
bi:
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	eu = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cf = 8
	cg = ce << 1
	if uint32(aW) < uint32(cg) {
		goto bl
	}
	aX = aW
bm:
	if uint32(aX) < uint32(cf) {
		goto bn
	}
	aY = aX
bo:
	Fn3691(m, w+4, ce, eu, aY, cc, cc)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ev != 1 {
		goto bp
	}
	ew = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+12))
	Fn257(m, ew, ex)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	aX = cg
	goto bm
bn:
	aY = cf
	goto bo
bp:
	ey = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ey
	m.G0 = w + 16
	goto bj
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2 + x
	goto A
C:
	if x == 0 {
		a2 = ad
		goto g
	}
	base.MemoryCopy(m, cr+ad, eB, x)
	a2 = ad
	goto g
a9:
	if x == 0 {
		a2 = J
		goto g
	}
	cr = cl
	ad = J
	goto C
bq:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cr = eI
	ad = eJ
	goto C
ba:
	co = *(*int32)(unsafe.Add(a, uint32(ac)))
	eD = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cp = 8
	cq = co << 1
	if uint32(aZ) < uint32(cq) {
		goto br
	}
	a0 = aZ
bs:
	if uint32(a0) < uint32(cp) {
		goto bt
	}
	a1 = a0
bu:
	Fn3691(m, y+4, co, eD, a1, cm, cm)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eE != 1 {
		goto bv
	}
	eF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Fn257(m, eF, eG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	a0 = cq
	goto bs
bt:
	a1 = cp
	goto bu
bv:
	eH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = a1
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = eH
	m.G0 = y + 16
	goto bq
B:
	eT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = eT + a3<<4
	fr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(cu)+8)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(cu))) = fs
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3 + 1
	if aV == 0 {
		cx = F
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(E)))
	cv = 0
	cw = eU + f
	if cv <= cw {
		v = cw
		E = E + 16
		aV = aV + -16
		goto a4
	}
	goto bd
bf:
	a5 = ct
	goto bg
bh:
	eS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eS
	m.G0 = z + 16
	goto B
bc:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dj = m.G1
	Fn217(m, dj+210891, 137, dj+534412)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if ak == 0 {
		goto a
	}
	c7 = a7 + -16
	c8 = (int32(uint32(c7)>>4) + 1) & 3
	if c8 == 0 {
		dd = h
		goto bw
	}
	c9 = c8 << 4
	an = h
bx:
	da = an + 8
	fc = *(*int32)(unsafe.Add(a, uint32(da)))
	if uint32(fc) <= uint32(c) {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = c
	fd = 0
	*(*uint8)(unsafe.Add(a, uint32(an+12))) = uint8(fd)
by:
	db = an + 16
	dc = c9 + -16
	if dc != 0 {
		c9 = dc
		an = db
		goto bx
	}
	dd = db
bw:
	if uint32(c7) < 48 {
		goto a
	}
	k = dd
bz:
	de = k + 8
	fe = *(*int32)(unsafe.Add(a, uint32(de)))
	if uint32(fe) <= uint32(c) {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = c
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(k+12))) = uint8(ff)
bA:
	df = k + 24
	fg = *(*int32)(unsafe.Add(a, uint32(df)))
	if uint32(fg) <= uint32(c) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = c
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(k+28))) = uint8(fh)
bB:
	dg = k + 40
	fi = *(*int32)(unsafe.Add(a, uint32(dg)))
	if uint32(fi) <= uint32(c) {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = c
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(k+44))) = uint8(fj)
bC:
	dh = k + 56
	fk = *(*int32)(unsafe.Add(a, uint32(dh)))
	if uint32(fk) <= uint32(c) {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = c
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(k+60))) = uint8(fl)
bD:
	di = k + 64
	if di != a8 {
		k = di
		goto bz
	}
	goto a
N:
	cR = (int32(uint32(al)>>4) + 1) & 3
	if cR == 0 {
		cX = h
		goto bE
	}
	cS = cR << 4
	am = h
bF:
	cT = am + 8
	e7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if e7 == 0 {
		goto bG
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	*(*uint8)(unsafe.Add(a, uint32(am+12))) = uint8(cU)
bG:
	cV = am + 16
	cW = cS + -16
	if cW != 0 {
		cS = cW
		am = cV
		goto bF
	}
	cX = cV
bE:
	if uint32(al) < 48 {
		goto a
	}
	j = cX
bH:
	cY = j + 8
	e8 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if e8 == 0 {
		goto bI
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	*(*uint8)(unsafe.Add(a, uint32(j+12))) = uint8(cZ)
bI:
	c0 = j + 24
	e9 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if e9 == 0 {
		goto bJ
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	*(*uint8)(unsafe.Add(a, uint32(j+28))) = uint8(c1)
bJ:
	c2 = j + 40
	fa = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fa == 0 {
		goto bK
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	*(*uint8)(unsafe.Add(a, uint32(j+44))) = uint8(c3)
bK:
	c4 = j + 56
	fb = *(*int32)(unsafe.Add(a, uint32(c4)))
	if fb == 0 {
		goto bL
	}
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	*(*uint8)(unsafe.Add(a, uint32(j+60))) = uint8(c5)
bL:
	c6 = j + 64
	if c6 != a8 {
		j = c6
		goto bH
	}
	goto a
O:
	cJ = h + 16
	cK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(cK) <= uint32(c) {
		ba = cJ
		goto j
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a9
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(a9)
	if c == a9 {
		goto bM
	}
	cL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	base.MemoryCopy(m, cL, cL+(cK-c), c)
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	ba = cJ
	goto j
}
func Fn3927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var do, Z, d, dp, dq, ak, D, aI, g, q, e, r, h, aa, dr, bv int32
	var aJ, ds, bw, dt, T, t, bx, by, du, dv, dw, aK, dx, dy, bz, dz int32
	var aL, dA, aM, al, dB, E, aN, bA, bB, dC, bC, bD, aO, aP, dD, dE int32
	var dF, dG, w, ab, dH, am, dI, bE, dJ, dK, bF, dL, dM, ac, aQ, dN int32
	var bG, dO, dP, bH, dQ, dR, an, ao, dS, F, aR, bI, bJ, dT, bK, bL int32
	var aS, aT, dU, dV, dW, dX, bM, dY, dZ, x, y, z, bN, bO, bP, bQ int32
	var d0, bR, G, aU, U, bS, d1, d2, d3, aV, b, bT, k, f, ap, c int32
	var d4, d5, aq, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int32
	var bU, ej, ek, el, bV, aW, aX, V, em, bW, ad, ae, en, bX, eo, H int32
	var aY, bY, bZ, ep, b0, b1, aZ, a0, eq, er, es, et, eu, b2, b3, ev int32
	var b4, I, ew, ar, ex, J, a1, b5, b6, ey, b7, b8, a2, a3, ez, eA int32
	var eB, eC, as, b9, eD, eE, a4, eF, K, a5, ca, cb, eG, cc, cd, a6 int32
	var a7, eH, eI, eJ, eK, eL, ce, cf, eM, a8, cg, ch, eN, eO, ci, eP int32
	var cj, A, eQ, eR, at, eS, L, a9, ck, cl, eT, cm, cn, ba, bb, eU int32
	var eV, eW, eX, eY, co, cp, eZ, e0, cq, l, au, cr, e1, bc, n, cs int32
	var bd, ct, cu, av, cv, be, bf, cw, cx, e2, cy, N, cz, cA, cB, e3 int32
	var cC, e4, cD, cE, af, cF, e5, e6, e7, cG, cH, cI, e8, W, ag, e9 int32
	var bg, cJ, cK, cL, cM, cN, fa, bh, fb, cO, cP, cQ, cR, fc, cS, aw int32
	var cT, ax, cU, o, fd, cV, fe, ff, fg, fh, ah, s, O, fi, cW, cX int32
	var cY, fj, ay, fk, u, fl, cZ, fm, fn, fo, fp, fq, fr, c0, P, fs int32
	var ft, fu, az, fv, Q, bi, c1, c2, fw, c3, c4, bj, bk, fx, fy, fz int32
	var fA, c5, fB, fC, i, j, p, aA, c6, aB, c7, fD, ai, c8, bl, X int32
	var v, fE, aC, fF, R, bm, c9, da, fG, db, dc, bn, bo, fH, fI, fJ int32
	var fK, fL, bp, fM, aD, B, aj, fN, dd, bq, fO, de, fP, aE, aF, aG int32
	var Y, fQ, df, fR, S, br, dg, dh, fS, di, dj, bs, bt, fT, fU, fV int32
	var fW, fX, fY, aH, dk, bu, fZ, f0, dl, C, f1, f2, dm int32
	var dn int64
	do = m.G0
	Z = do - 16
	m.G0 = Z
	d = l4 + 1
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	ak = l2 & 255
	D = l5
	aI = dp
	g = dq
Q:
	if D != l6 {
		goto R
	}
	bN = D
	bO = D
	bP = 0
	bQ = aI
S:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn3928(m, l1, bN, bP, 0, d0, l2)
	a = m.M
	bR = bO
	G = bQ
T:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(U) < uint32(G) {
		goto U
	}
	bS = 0
	if G == bS {
		goto i
	}
	if G == U {
		goto i
	}
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(aU+G))))
	if -65 < d1 {
		goto i
	}
U:
	d2 = m.G1
	Fn2784(m, aU, U, G, U, d2+596072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if l2&255 != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l4 != 0 {
		goto W
	}
	if p != 0 {
		goto X
	}
	aB = 1
Y:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c7
	if p == c7 {
		X = aB
		v = p
		goto u
	}
	base.MemoryCopy(m, aB, aA, p)
	X = aB
	v = p
u:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fE != l4 {
		bp = aA
		goto v
	}
	aC = 1
	fF = m.G0
	R = fF - 16
	m.G0 = R
	bm = aC + l4
	if uint32(aC) <= uint32(bm) {
		goto Z
	}
	c9 = 0
	Fn257(m, c9, c9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	c = f + k
	switch k ^ -1 + bT {
	case 0:
		goto aa
	case 1:
		goto ab
	case 2:
		goto ac
	case 3:
		goto ad
	default:
		i = b
		j = g
	case 5:
		goto ae
	}
a:
	if ap != 0 {
		D = aV
		aI = i
		g = j
		goto Q
	}
af:
	goto V
i:
	aV = bR
	b = U
	bT = U
	k = G
	f = aU
	ap = bS
	goto w
ag:
	d3 = m.G1
	Fn2784(m, aQ, ac, d, ac, d3+596168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	q = D
	e = D
	r = l6 - D
	h = aI
ah:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if aa <= -1 {
		goto ai
	}
	T = aa & 255
	t = e + 1
k:
	switch T + -9 {
	case 0, 1, 4:
		goto aj
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53:
		goto d
	case 26:
		goto ak
	case 38:
		goto al
	case 54:
		goto am
	default:
	}
	if T != 92 {
		goto d
	}
	if ak == 2 {
		goto d
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bx&255 == 2 {
		goto d
	}
	Fn3928(m, l1, q, r, l6-e, bx, l2)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if by == 0 {
		goto an
	}
	du = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+20))
	m.T0[dv].(func(*base.Module, int32, int32))(m, by, 0)
	a = m.M
an:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dw != aK {
		w = aK
		goto l
	}
	aM = aK
ao:
	al = 1
	dB = m.G0
	E = dB - 16
	m.G0 = E
	aN = al + aM
	if uint32(al) <= uint32(aN) {
		goto ap
	}
	bA = 0
	Fn257(m, bA, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bN = x
	bO = t
	bP = y
	bQ = z
	goto S
ai:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bv = dr & 63
	aJ = aa & 31
	if !(4294967263 < uint32(aa)) {
		T = aJ<<6 | bv
		t = e + 2
		goto k
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bw = bv<<6 | ds&63
	if !(4294967280 <= uint32(aa)) {
		T = bw | aJ<<12
		t = e + 3
		goto k
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	T = bw<<6 | dt&63 | aJ<<18&1835008
	t = e + 4
	goto k
e:
	if t != l6 {
		q = x
		e = t
		r = y
		h = z
		goto ah
	}
	goto aq
d:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bF == 0 {
		goto ar
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+20)))
	Fn3920(m, bF, dM, T, t, l6)
	a = m.M
ar:
	if ak != 0 {
		x = q
		y = r
		z = h
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ac) <= uint32(l4) {
		x = q
		y = r
		z = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ac) <= uint32(d) {
		goto as
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(aQ+d))))
	if dN < -64 {
		goto ag
	}
as:
	if ac-d != 2 {
		x = q
		y = r
		z = h
		goto e
	}
	bG = aQ + d
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if 25 < uint32((dO&223+-65)&255) {
		x = q
		y = r
		z = h
		goto e
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if dP != 58 {
		x = q
		y = r
		z = h
		goto e
	}
	bH = l6 - e
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn3928(m, l1, q, r, bH, dQ, 0)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dR != an {
		goto x
	}
	ao = 1
	dS = m.G0
	F = dS - 16
	m.G0 = F
	aR = ao + an
	if uint32(ao) <= uint32(aR) {
		goto at
	}
	bI = 0
	Fn257(m, bI, bI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dH = 47
	*(*uint8)(unsafe.Add(a, uint32(ab+w))) = uint8(dH)
	am = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am
	if uint32(w) < uint32(h) {
		goto au
	}
	if h != 0 {
		goto av
	}
	bE = 0
aw:
	aV = t
	b = am
	bT = w
	k = bE
	f = ab
	ap = 1
	goto w
y:
	Fn3928(m, l1, q, r, l6-e, 0, l2)
	a = m.M
	bR = e
	G = h
	goto T
am:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if dA != 0 {
		goto d
	}
	goto y
al:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bz == 2 {
		goto d
	}
	Fn3928(m, l1, q, r, l6-e, bz, l2)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dz == aL {
		aM = aL
		goto ao
	}
	w = aL
	goto l
aj:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	Fn3928(m, l1, q, r, l6-e, dy, l2)
	a = m.M
	x = t
	y = l6 - t
	z = h
	goto e
ak:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if dx != 0 {
		goto d
	}
	goto y
ax:
	w = aM
	goto l
ap:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = 8
	bD = bB << 1
	if uint32(aN) < uint32(bD) {
		goto ay
	}
	aO = aN
az:
	if uint32(aO) < uint32(bC) {
		goto aA
	}
	aP = aO
aB:
	Fn3910(m, E+4, bB, dC, aP, al, al)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if dD != 1 {
		goto aC
	}
	dE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Fn257(m, dE, dF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	aO = bD
	goto az
aA:
	aP = bC
	goto aB
aC:
	dG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dG
	m.G0 = E + 16
	goto ax
aD:
	dK = m.G1
	Fn2784(m, ab, am, h, w, dK+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	dJ = m.G1
	Fn2784(m, ab, am, h, w, dJ+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dI = int32(*(*int8)(unsafe.Add(a, uint32(ab+h))))
	if dI <= -65 {
		goto aD
	}
	bE = h
	goto aw
x:
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an + bM
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dZ = 47
	*(*uint8)(unsafe.Add(a, uint32(dY+an))) = uint8(dZ)
	x = e
	y = bH
	z = h + bM
	goto e
at:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = 8
	bL = bJ << 1
	if uint32(aR) < uint32(bL) {
		goto aE
	}
	aS = aR
aF:
	if uint32(aS) < uint32(bK) {
		goto aG
	}
	aT = aS
aH:
	Fn3910(m, F+4, bJ, dT, aT, ao, ao)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dU != 1 {
		goto aI
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn257(m, dV, dW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aS = bL
	goto aF
aG:
	aT = bK
	goto aH
aI:
	dX = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dX
	m.G0 = F + 16
	goto x
b:
	if uint32(k) <= uint32(b) {
		goto aJ
	}
	l = b
aK:
	if l != 0 {
		goto aL
	}
	o = 0
c:
	if o == l4 {
		goto z
	}
	if ak != 0 {
		goto f
	}
	if l4 == 0 {
		goto aM
	}
	if uint32(o) <= uint32(l4) {
		goto A
	}
	fd = int32(*(*int8)(unsafe.Add(a, uint32(f+l4))))
	if fd < -64 {
		goto A
	}
aM:
	if o-l4 != 2 {
		goto f
	}
	cV = f + l4
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if 25 < uint32((fe&223+-65)&255) {
		goto f
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+1)))
	if ff != 58 {
		goto f
	}
z:
	if ap == 0 {
		goto af
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		goto B
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+P+-1))))
	if ft != 47 {
		goto B
	}
	i = P
	j = g
	goto a
m:
	if uint32(k) <= uint32(b) {
		goto aN
	}
	A = b
aO:
	if A == 0 {
		goto C
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+A+-1))))
	if eQ != 47 {
		goto C
	}
	i = A
	j = g
	goto a
aP:
	if ak != 0 {
		i = b
		j = g
		goto a
	}
	if k != d {
		i = b
		j = g
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 25 < uint32((bV&223+-65)&255) {
		i = b
		j = g
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aW == 124 {
		goto aQ
	}
	if aW != 58 {
		i = b
		j = g
		goto a
	}
aQ:
	aX = base.I32_extend8_s(bV)
	if -1 < aX {
		V = aX
		goto aR
	}
	V = aX&31<<6 | aW&63
aR:
	if uint32(b) < uint32(d) {
		ad = b
		goto D
	}
	if d == 0 {
		goto n
	}
	if uint32(b) <= uint32(d) {
		goto n
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(f+d))))
	if -65 < em {
		goto n
	}
	bW = m.G1
	Fn217(m, bW+475900, 97, bW+596104)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bU = c + 2
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if (ei^12837|(ej^101))&65535 == 0 {
		goto m
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if (ek^12837|(el^69))&65535 == 0 {
		goto m
	}
	i = b
	j = g
	goto a
aa:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eh != 46 {
		i = b
		j = g
		goto a
	}
	goto m
ad:
	ed = *(*int32)(unsafe.Add(a, uint32(c)))
	if ed == 778383909 {
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c)))
	if ee == 776286757 {
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if ef == 1697785134 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c)))
	if eg == 1160914222 {
		goto b
	}
	i = b
	j = g
	goto a
ae:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = c + 4
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if d5^627388965|(d6^25906) == 0 {
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if d7^627388965|(d8^17714) == 0 {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if d9^625291813|(ea^25906) == 0 {
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if eb^625291813|(ec^17714) == 0 {
		goto b
	}
	i = b
	j = g
	goto a
ab:
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if d4 != 11822 {
		goto aP
	}
	goto b
D:
	if uint32(V) < 128 {
		goto aS
	}
	ae = 2
aT:
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(ae) <= uint32(en-ad) {
		b2 = f
		goto E
	}
	bX = 1
	eo = m.G0
	H = eo - 16
	m.G0 = H
	aY = ae + ad
	if uint32(ae) <= uint32(aY) {
		goto aU
	}
	bY = 0
	Fn257(m, bY, bY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	ad = d
	goto D
E:
	b3 = b2 + ad
	if uint32(V) <= 127 {
		b4 = V
		goto aV
	}
	ev = V&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b3)+1)) = uint8(ev)
	b4 = int32(uint32(V)>>6) | -64
aV:
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(b4)
	I = ae + ad
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ew != I {
		goto F
	}
	ar = 1
	ex = m.G0
	J = ex - 16
	m.G0 = J
	a1 = ar + I
	if uint32(ar) <= uint32(a1) {
		goto aW
	}
	b5 = 0
	Fn257(m, b5, b5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ae = 1
	goto aT
aX:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = eu
	goto E
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = 8
	b1 = bZ << 1
	if uint32(aY) < uint32(b1) {
		goto aY
	}
	aZ = aY
aZ:
	if uint32(aZ) < uint32(b0) {
		goto a0
	}
	a0 = aZ
a1:
	Fn3910(m, H+4, bZ, ep, a0, bX, bX)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if eq != 1 {
		goto a2
	}
	er = *(*int32)(unsafe.Add(a, uint32(H)+8))
	es = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, er, es)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	aZ = b1
	goto aZ
a0:
	a0 = b0
	goto a1
a2:
	et = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a0
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = et
	m.G0 = H + 16
	goto aX
F:
	as = I + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = as
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eD = 58
	*(*uint8)(unsafe.Add(a, uint32(b9+I))) = uint8(eD)
	if ap != 0 {
		goto a3
	}
	a8 = as
a4:
	cg = 0
	if g&1 == cg {
		i = a8
		j = cg
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ch == 0 {
		goto a5
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	m.T0[eO].(func(*base.Module, int32, int32))(m, ch, 5)
	a = m.M
a5:
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ci)
	i = a8
	j = ci
	goto a
aW:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = 8
	b8 = b6 << 1
	if uint32(a1) < uint32(b8) {
		goto a6
	}
	a2 = a1
a7:
	if uint32(a2) < uint32(b7) {
		goto a8
	}
	a3 = a2
a9:
	Fn3910(m, J+4, b6, ey, a3, ar, ar)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ez != 1 {
		goto ba
	}
	eA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn257(m, eA, eB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	a2 = b8
	goto a7
a8:
	a3 = b7
	goto a9
ba:
	eC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a3
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eC
	m.G0 = J + 16
	goto F
a3:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eE != as {
		ce = b9
		goto G
	}
	a4 = 1
	eF = m.G0
	K = eF - 16
	m.G0 = K
	a5 = I + 2
	if uint32(a4) <= uint32(a5) {
		goto bb
	}
	ca = 0
	Fn257(m, ca, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cf = I + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cf
	eM = 47
	*(*uint8)(unsafe.Add(a, uint32(ce+as))) = uint8(eM)
	a8 = cf
	goto a4
bc:
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = eL
	goto G
bb:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)))
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = 8
	cd = cb << 1
	if uint32(a5) < uint32(cd) {
		goto bd
	}
	a6 = a5
be:
	if uint32(a6) < uint32(cc) {
		goto bf
	}
	a7 = a6
bg:
	Fn3910(m, K+4, cb, eG, a7, a4, a4)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if eH != 1 {
		goto bh
	}
	eI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, eI, eJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	a6 = cd
	goto be
bf:
	a7 = cc
	goto bg
bh:
	eK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eK
	m.G0 = K + 16
	goto bc
aN:
	if k == 0 {
		goto o
	}
	if uint32(b) <= uint32(k) {
		goto o
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if -65 < eP {
		goto o
	}
	cj = m.G1
	Fn217(m, cj+475900, 97, cj+596120)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	A = k
	goto aO
C:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eR != A {
		co = f
		goto H
	}
	at = 1
	eS = m.G0
	L = eS - 16
	m.G0 = L
	a9 = at + A
	if uint32(at) <= uint32(a9) {
		goto bi
	}
	ck = 0
	Fn257(m, ck, ck)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cp = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cp
	eZ = 47
	*(*uint8)(unsafe.Add(a, uint32(co+A))) = uint8(eZ)
	i = cp
	j = g
	goto a
bj:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = eY
	goto H
bi:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	eT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = 8
	cn = cl << 1
	if uint32(a9) < uint32(cn) {
		goto bk
	}
	ba = a9
bl:
	if uint32(ba) < uint32(cm) {
		goto bm
	}
	bb = ba
bn:
	Fn3910(m, L+4, cl, eT, bb, at, at)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if eU != 1 {
		goto bo
	}
	eV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, eV, eW)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	ba = cn
	goto bl
bm:
	bb = cm
	goto bn
bo:
	eX = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eX
	m.G0 = L + 16
	goto bj
aJ:
	if k == 0 {
		goto p
	}
	if uint32(b) <= uint32(k) {
		goto p
	}
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if -65 < e0 {
		goto p
	}
	cq = m.G1
	Fn217(m, cq+475900, 97, cq+596136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = k
	goto aK
aL:
	au = f + l
	cr = au + -1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if e1 != 47 {
		o = l
		goto c
	}
	bc = l + -1
	n = bc
bp:
	cs = Z + 8
	bd = (f+3)&-4 - f
	if uint32(n) < uint32(bd) {
		av = n
		cv = n
		goto bq
	}
	ct = (n - bd) & 7
	cu = n - ct
	if uint32(n) < uint32(ct) {
		goto br
	}
	av = cu
	cv = bd
bq:
	be = n - av
	bf = n + f + -1
bs:
	if be == 0 {
		goto bt
	}
	cw = -1
	cx = be + cw
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if e2 != 47 {
		be = cx
		bf = bf + cw
		goto bs
	}
	cG = cx + av
bu:
	cH = cG
	cI = 1
bv:
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(cs))) = cI
	e8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if e8&1 == 0 {
		o = l
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if uint32(bc) <= uint32(W) {
		goto I
	}
	ag = f + W
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if e9 != 47 {
		goto I
	}
	if uint32(W) < uint32(l4) {
		o = l
		goto c
	}
	bg = l - W
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(ag)+1)))
	if cJ < -64 {
		goto bw
	}
	cK = bg + -1
	if uint32(cK) < 2 {
		goto q
	}
	if 25 < uint32((cJ&223+-65)&255) {
		goto q
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+2)))
	if cL == 124 {
		goto bx
	}
	if cL != 58 {
		goto q
	}
bx:
	if cK == 2 {
		o = l
		goto c
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+3)))
	cN = cM + -35
	if uint32(cN) <= 28 {
		goto by
	}
bz:
	if cM == 92 {
		o = l
		goto c
	}
q:
	bh = -1
	fb = int32(*(*int8)(unsafe.Add(a, uint32(cr))))
	if bh < fb {
		ax = bh
		goto r
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(au+-2))))
	cP = base.I32_extend8_s(cO)
	if cP <= -65 {
		goto bA
	}
	aw = cO & 31
bB:
	if uint32(aw) < 2 {
		ax = bh
		goto r
	}
	if uint32(aw) < 32 {
		ax = -2
		goto r
	}
	if uint32(aw) < 1024 {
		goto bC
	}
	cT = -4
bD:
	ax = cT
r:
	cU = ax + l
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cU
	o = cU
	goto c
bw:
	fa = m.G1
	Fn2784(m, ag, bg, 1, bg, fa+596792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	if int32(1)<<(uint(cN)%32)&268439553 == 0 {
		goto bz
	}
	o = l
	goto c
bE:
	e7 = m.G1
	Fn241(m, 0, N, n, e7+521956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	e6 = m.G1
	Fn241(m, cu, n, n, e6+521972)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	cy = 791621423
	N = av
bF:
	if uint32(N) <= uint32(cv) {
		goto bG
	}
	cz = -8
	cA = 16843008
	cB = f + N
	e3 = *(*int32)(unsafe.Add(a, uint32(cB+cz)))
	cC = e3 ^ cy
	e4 = *(*int32)(unsafe.Add(a, uint32(cB+-4)))
	cD = e4 ^ cy
	cE = -2139062144
	if (cA-cC|cC)&(cA-cD|cD)&cE == cE {
		N = N + cz
		goto bF
	}
bG:
	if uint32(n) < uint32(N) {
		goto bE
	}
	af = N
bH:
	if af == 0 {
		cH = af
		cI = 0
		goto bv
	}
	cF = af + -1
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1+af))))
	if e5 == 47 {
		cG = cF
		goto bu
	}
	af = cF
	goto bH
I:
	if uint32(W) <= uint32(bc) {
		n = W
		goto bp
	}
	o = l
	goto c
bA:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(au+-3))))
	cR = base.I32_extend8_s(cQ)
	if cR < -64 {
		goto bI
	}
	cS = cQ & 15
bJ:
	aw = cS<<6 | cP&63
	goto bB
bI:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(au+-4))))
	cS = fc&7<<6 | cR&63
	goto bJ
bC:
	cT = -3
	goto bD
f:
	fh = m.G0
	ah = fh - 16
	m.G0 = ah
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(s) <= uint32(l4) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l4 == 0 {
		goto bK
	}
	fi = int32(*(*int8)(unsafe.Add(a, uint32(O+l4))))
	if fi <= -65 {
		goto bL
	}
bK:
	cW = O + l4
	cX = s - l4
	cY = cX
bM:
	Fn2797(m, ah+8, 47, cW, cY)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if fj != 1 {
		goto J
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cW+ay))))
	if fk == 47 {
		goto bN
	}
	if uint32(cX) < uint32(ay) {
		goto J
	}
	cY = ay
	goto bM
A:
	fg = m.G1
	Fn2784(m, f, o, l4, o, fg+596184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	goto z
g:
	m.G0 = ah + 16
	goto bO
h:
	if uint32(s) < uint32(u) {
		goto g
	}
	if uint32(s) <= uint32(u) {
		goto K
	}
	fr = int32(*(*int8)(unsafe.Add(a, uint32(O+u))))
	if -65 < fr {
		goto K
	}
	c0 = m.G1
	Fn296(m, c0+475900, 48, c0+596504)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	fq = m.G1
	Fn258(m, O, s, u, s, fq+596488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	fp = m.G1
	Fn247(m, fp+596472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fo = m.G1
	Fn258(m, O, s, l4, s, fo+596456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	u = l4 + ay + 1
	if l2&255 != 0 {
		goto h
	}
	if uint32(u) < uint32(s) {
		goto bP
	}
	if s != u {
		goto L
	}
bQ:
	if s-u != 2 {
		goto h
	}
	cZ = O + u
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if 25 < uint32((fm&223+-65)&255) {
		goto h
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+1)))
	if fn != 58 {
		goto h
	}
	goto g
bP:
	fl = int32(*(*int8)(unsafe.Add(a, uint32(O+u))))
	if fl < -64 {
		goto L
	}
	goto bQ
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto g
B:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fu != P {
		goto M
	}
	az = 1
	fv = m.G0
	Q = fv - 16
	m.G0 = Q
	bi = az + P
	if uint32(az) <= uint32(bi) {
		goto bR
	}
	c1 = 0
	Fn257(m, c1, c1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c5 = P + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c5
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fC = 47
	*(*uint8)(unsafe.Add(a, uint32(fB+P))) = uint8(fC)
	i = c5
	j = g
	goto a
bR:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c3 = 8
	c4 = c2 << 1
	if uint32(bi) < uint32(c4) {
		goto bS
	}
	bj = bi
bT:
	if uint32(bj) < uint32(c3) {
		goto bU
	}
	bk = bj
bV:
	Fn3910(m, Q+4, c2, fw, bk, az, az)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if fx != 1 {
		goto bW
	}
	fy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn257(m, fy, fz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	bj = c4
	goto bT
bU:
	bk = c3
	goto bV
bW:
	fA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bk
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fA
	m.G0 = Q + 16
	goto M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0))) = aV
	m.G0 = Z + 16
	return
N:
	dm = m.G1
	Fn217(m, dm+475948, 87, dm+596152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	Fn194(m, 1, ai)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	fZ = m.G1
	f0 = m.G0
	dl = 32
	C = f0 - dl
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l4
	f1 = m.G2
	dn = base.I64_extend_i32_u(f1+dl) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = dn | base.I64_extend_i32_u(C+12)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = dn | base.I64_extend_i32_u(C+8)
	f2 = m.G1
	Fn217(m, f2+33020, C+16, fZ+596152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	Fn194(m, 1, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if uint32(l4) < uint32(p) {
		goto b0
	}
	if p == l4 {
		goto O
	}
	goto N
X:
	c6 = m.Env.Malloc(m, p)
	a = m.M
	if c6 == 0 {
		goto bZ
	}
	aB = c6
	goto Y
O:
	if uint32(p) < uint32(l4) {
		goto bY
	}
	ai = p - l4
	if p == l4 {
		bl = 1
		goto b1
	}
	c8 = m.Env.Malloc(m, ai)
	a = m.M
	if c8 == 0 {
		goto bX
	}
	bl = c8
b1:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l4
	if ai == 0 {
		goto b2
	}
	base.MemoryCopy(m, bl, aA+l4, ai)
b2:
	X = bl
	v = ai
	goto u
b0:
	fD = int32(*(*int8)(unsafe.Add(a, uint32(aA+l4))))
	if fD < -64 {
		goto N
	}
	goto O
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	fM = 47
	*(*uint8)(unsafe.Add(a, uint32(bp+l4))) = uint8(fM)
	aD = 0
b3:
	if aD != v {
		goto b4
	}
	aG = v
b5:
	Y = v - aG
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(Y) <= uint32(fQ-d) {
		goto b6
	}
	df = 1
	fR = m.G0
	S = fR - 16
	m.G0 = S
	br = Y + d
	if uint32(Y) <= uint32(br) {
		goto b7
	}
	dg = 0
	Fn257(m, dg, dg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	fL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = fL
	goto v
Z:
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = 8
	dc = da << 1
	if uint32(bm) < uint32(dc) {
		goto b9
	}
	bn = bm
ca:
	if uint32(bn) < uint32(db) {
		goto cb
	}
	bo = bn
cc:
	Fn3910(m, R+4, da, fG, bo, aC, aC)
	a = m.M
	fH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if fH != 1 {
		goto cd
	}
	fI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, fI, fJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	bn = dc
	goto ca
cb:
	bo = db
	goto cc
cd:
	fK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bo
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fK
	m.G0 = R + 16
	goto b8
ce:
	aG = aD
	goto b5
b4:
	B = X + aD
	aj = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if aj <= -1 {
		goto cf
	}
	aE = B + 1
	aF = aj & 255
s:
	if aF == 47 {
		aD = v - (X + v) + aE
		goto b3
	}
	goto ce
cf:
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	dd = fN & 63
	bq = aj & 31
	if !(4294967263 < uint32(aj)) {
		aE = B + 2
		aF = bq<<6 | dd
		goto s
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	de = dd<<6 | fO&63
	if !(4294967280 <= uint32(aj)) {
		aE = B + 3
		aF = de | bq<<12
		goto s
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	aE = B + 4
	aF = de<<6 | fP&63 | bq<<18&1835008
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bu + Y
	if v == 0 {
		goto j
	}
	m.Env.Free(m, X)
	a = m.M
	goto j
P:
	if Y == 0 {
		bu = aH
		goto t
	}
	base.MemoryCopy(m, dk+aH, X+aG, Y)
	bu = aH
	goto t
b6:
	if v == aG {
		bu = d
		goto t
	}
	aH = d
	dk = bp
	goto P
cg:
	fX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = fY
	dk = fX
	goto P
b7:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = 8
	dj = dh << 1
	if uint32(br) < uint32(dj) {
		goto ch
	}
	bs = br
ci:
	if uint32(bs) < uint32(di) {
		goto cj
	}
	bt = bs
ck:
	Fn3910(m, S+4, dh, fS, bt, df, df)
	a = m.M
	fT = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if fT != 1 {
		goto cl
	}
	fU = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, fU, fV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	bs = dj
	goto ci
cj:
	bt = di
	goto ck
cl:
	fW = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bt
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = fW
	m.G0 = S + 16
	goto cg
}
