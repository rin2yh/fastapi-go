//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p36"
	"math"
	"unsafe"
)

func Fn243(m *base.Module, l0 int32) {
	a := m.M
	var H, I, f, g, J, K, bC, L, N, O, P, bD, bE, Q, e, bF int32
	var bG, bH, p, bI, R, bJ, S, T, U, bK, bL, bM, q, bN, V, bO int32
	var W, h, r, bP, X, bQ, bR, Y, Z, bS, aa, bT, s, ab, ac, ad int32
	var ae, bU, af, bV, ag, bW, ah, bX, ai, bY, bZ, b0, t, b1, aj, b2 int32
	var ak, al, am, b3, b4, b5, u, b6, an, b7, ao, i, v, b8, ap, b9 int32
	var ca, aq, ar, cb, as, cc, w, at, au, av, aw, cd, ax, ce, ay, cf int32
	var az, cg, aA, aB, ch, ci, cj, aC, aD, aE, ck, aF, x, aG, cl, aH int32
	var aI, cm, cn, j, co, k, cp, cq, cr, cs, aJ, aK, ct, cu, cv, aL int32
	var y, aM, cw, cx, cy, z, cz, cA, cB, aN, b, aO, cC, aP, aQ, cD int32
	var cE, cF, A, cG, aR, cH, aS, aT, d, cI, cJ, cK, aU, cL, aV, cM int32
	var cN, cO, cP, aW, cQ, cR, aX, aY, cS, B, aZ, a0, a1, a2, cT, a3 int32
	var cU, a4, cV, a5, cW, a6, a7, cX, cY, cZ, a8, a9, ba, c0, bb, C int32
	var bc, c1, bd, be, c2, c3, l, c4, n, c5, c6, c7, c8, bf, bg, c9 int32
	var da, db, bh, D, bi, dc, dd, de, E, df, dg, dh, bj, c, bk, di int32
	var bl, bm, dj, dk, dl, F, dm, bn, dn, bo, o, do, bp, dp, bq, dq int32
	var br, bs, dr, bt, ds, G, bu, bv, bw, bx, dt, by, du, bz, dv, bA int32
	var bB, dw int32
	_, _, _, _ = bU, cd, cT, dt
	H = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	if I == 4000 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto t
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE != 0 {
		goto a
	}
	Q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(Q)))
	bF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != bF {
		p = e
		goto u
	}
	bG = Fn64(m, l0)
	a = m.M
	if bG < 0 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = bH
u:
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, uint32(bI+p<<2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if bJ != 9 {
		S = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	S = R
w:
	T = S
x:
	if T == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if U != bK {
		q = U
		goto y
	}
	bL = Fn64(m, l0)
	a = m.M
	if bL < 0 {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = bM
y:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	V = *(*int32)(unsafe.Add(a, uint32(bN+q<<2)))
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if bO != 35 {
		W = 0
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	W = V
A:
	h = W
B:
	if h == 0 {
		goto e
	}
	r = Fn165(m, l0)
	a = m.M
	if r == 0 {
		goto e
	}
	bP = Fn242(m, l0)
	a = m.M
	if bP == 0 {
		goto e
	}
	X = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[2]))
	bR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Y = 16
	Z = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	bS = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(r+32)))
	bT = m.G0
	s = bT - Y
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = X
	ab = -5
	if Z == ab {
		goto C
	}
	ac = Z + 1
D:
	ad = -5
	if aa == ad {
		goto E
	}
	ae = aa + 1
F:
	bU = Fn89(m, l0, bQ, bR, ac, bS, ae, 16863161, X)
	a = m.M
	m.G0 = s + 16
	af = 0
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*int32)(unsafe.Add(a, uint32(bV+88)))
	if ag == af {
		ah = af
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	ah = bW
G:
	if ah == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	bB = l0 + 88
	dw = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dw + -1
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, bD, 16891482)
	a = m.M
	goto i
t:
	g = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(f+788)))
	K = 8192
	if uint32(J+K) < uint32(g) {
		P = 0
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if bC != 0 {
		N = 1
		O = J
		goto I
	}
	Fn4007(m, f)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(f+788)))
	N = base.B2i32(uint32(g) <= uint32(L+K))
	O = L
I:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(g))
H:
	m.G0 = g
	if P == 0 {
		goto i
	}
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	bX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bX != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ai != bY {
		t = ai
		goto J
	}
	bZ = Fn64(m, l0)
	a = m.M
	if bZ < 0 {
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = b0
J:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(b1+t<<2)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if b2 != 7 {
		ak = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	ak = aj
L:
	al = ak
M:
	if al == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if am != b3 {
		u = am
		goto N
	}
	b4 = Fn64(m, l0)
	a = m.M
	if b4 < 0 {
		goto O
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = b5
N:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(b6+u<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if b7 != 35 {
		ao = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	ao = an
P:
	i = ao
Q:
	if i == 0 {
		goto f
	}
	v = Fn165(m, l0)
	a = m.M
	if v == 0 {
		goto f
	}
	b8 = Fn242(m, l0)
	a = m.M
	if b8 == 0 {
		goto f
	}
	ap = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[2]))
	ca = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aq = 16
	ar = *(*int32)(unsafe.Add(a, uint32(i+aq)))
	cb = *(*int32)(unsafe.Add(a, uint32(v+28)))
	as = *(*int32)(unsafe.Add(a, uint32(v+32)))
	cc = m.G0
	w = cc - aq
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	at = -5
	if ar == at {
		goto R
	}
	au = ar + 1
S:
	av = -5
	if as == av {
		goto T
	}
	aw = as + 1
U:
	cd = Fn89(m, l0, b9, ca, au, cb, aw, 16862273, ap)
	a = m.M
	m.G0 = w + 16
	ax = 0
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, uint32(ce+88)))
	if ay == ax {
		az = ax
		goto V
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = cf
V:
	if az == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	T = 0
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto B
C:
	ac = ab
	goto D
E:
	ae = ad
	goto F
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	cg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cg != 0 {
		goto a
	}
	aA = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + 1
	if aB == 4000 {
		goto W
	}
	ch = Fn5331(m)
	a = m.M
	ci = Fn4006(m, ch, 1)
	a = m.M
	if ci == 0 {
		goto X
	}
W:
	Fn95(m, l0)
	a = m.M
X:
	cj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cj != 0 {
		goto j
	}
	aC = l0 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn70(m, l0, 9)
	a = m.M
	if aE != 0 {
		x = aE
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	ck = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ck != 0 {
		goto j
	}
	aF = Fn70(m, l0, 25)
	a = m.M
	if aF != 0 {
		x = aF
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aD
j:
	x = 0
k:
	aG = l0 + 88
	cl = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = cl + -1
	if x == 0 {
		goto d
	}
	aH = l0 + 88
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + 1
	if aI == 4000 {
		goto Y
	}
	cm = Fn5331(m)
	a = m.M
	cn = Fn4006(m, cm, 1)
	a = m.M
	if cn == 0 {
		goto Z
	}
Y:
	Fn95(m, l0)
	a = m.M
Z:
	j = 0
	co = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if co != 0 {
		b = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k != cp {
		goto l
	}
	cq = Fn64(m, l0)
	a = m.M
	if -1 < cq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
m:
	b = 0
b:
	aO = l0 + 88
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = cC + -1
	if b == 0 {
		goto d
	}
	aP = 12
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cD = *(*int32)(unsafe.Add(a, uint32(l0+aP)))
	if aQ != cD {
		A = aQ
		goto ab
	}
	cE = Fn64(m, l0)
	a = m.M
	if cE < 0 {
		goto ac
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = cF
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(cG+A<<2)))
	cH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if cH != aP {
		aS = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aS = aR
ad:
	aT = aS
ae:
	if aT == 0 {
		goto d
	}
	d = Fn256(m, l0)
	a = m.M
	if d == 0 {
		goto d
	}
	cI = Fn242(m, l0)
	a = m.M
	if cI == 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[2]))
	cK = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if d != 0 {
		goto af
	}
	aV = -1
ag:
	cM = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+aV<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+28)))
	if d != 0 {
		goto ah
	}
	aW = -1
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+aW<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(cR+32)))
	aY = 0
	cS = m.G0
	B = cS - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aY
	aZ = -5
	if aU == aZ {
		goto aj
	}
	a0 = aU + 1
ak:
	a1 = -5
	if aX == a1 {
		goto al
	}
	a2 = aX + 1
am:
	cT = Fn89(m, l0, cJ, cK, a0, cO, a2, 16975360, aY)
	a = m.M
	m.G0 = B + 16
	a3 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = *(*int32)(unsafe.Add(a, uint32(cU+88)))
	if a4 == a3 {
		a5 = a3
		goto an
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = cV
an:
	if a5 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	al = 0
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto Q
R:
	au = at
	goto S
T:
	aw = av
	goto U
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	cW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cW != 0 {
		goto a
	}
	a6 = l0 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7 + 1
	if a7 == 4000 {
		goto ao
	}
	cX = Fn5331(m)
	a = m.M
	cY = Fn4006(m, cX, 1)
	a = m.M
	if cY == 0 {
		goto ap
	}
ao:
	Fn95(m, l0)
	a = m.M
ap:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cZ != 0 {
		goto n
	}
	a8 = l0 + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = Fn70(m, l0, 9)
	a = m.M
	if ba != 0 {
		C = ba
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	c0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c0 != 0 {
		goto n
	}
	bb = Fn70(m, l0, 25)
	a = m.M
	if bb != 0 {
		C = bb
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a9
n:
	C = 0
o:
	bc = l0 + 88
	c1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = c1 + -1
	if C == 0 {
		goto g
	}
	bd = l0 + 88
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be + 1
	if be == 4000 {
		goto aq
	}
	c2 = Fn5331(m)
	a = m.M
	c3 = Fn4006(m, c2, 1)
	a = m.M
	if c3 == 0 {
		goto ar
	}
aq:
	Fn95(m, l0)
	a = m.M
ar:
	l = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c4 != 0 {
		c = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != c5 {
		goto p
	}
	c6 = Fn64(m, l0)
	a = m.M
	if -1 < c6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
q:
	c = 0
c:
	bk = l0 + 88
	di = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = di + -1
	if c == 0 {
		goto g
	}
	bl = 12
	bm = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0+bl)))
	if bm != dj {
		F = bm
		goto at
	}
	dk = Fn64(m, l0)
	a = m.M
	if dk < 0 {
		goto au
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	F = dl
at:
	dm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(dm+F<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dn != bl {
		bo = 0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = F + 1
	bo = bn
av:
	o = bo
aw:
	if o == 0 {
		goto g
	}
	do = Fn242(m, l0)
	a = m.M
	if do == 0 {
		goto g
	}
	bp = 0
	dp = *(*int32)(unsafe.Add(a, _consts[2]))
	bq = 20
	dq = *(*int32)(unsafe.Add(a, uint32(c+bq)))
	br = 24
	bs = *(*int32)(unsafe.Add(a, uint32(c+br)))
	dr = *(*int32)(unsafe.Add(a, uint32(o+bq)))
	bt = *(*int32)(unsafe.Add(a, uint32(o+br)))
	ds = m.G0
	G = ds - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bp
	bu = -5
	if bs == bu {
		goto ax
	}
	bv = bs + 1
ay:
	bw = -5
	if bt == bw {
		goto az
	}
	bx = bt + 1
aA:
	dt = Fn89(m, l0, dp, dq, bv, dr, bx, 16975360, bp)
	a = m.M
	m.G0 = G + 16
	by = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = *(*int32)(unsafe.Add(a, uint32(du+88)))
	if bz == by {
		bA = by
		goto aB
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	bA = dv
aB:
	if bA == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
l:
	cs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(cs+k<<2)))
	aK = 16
	ct = *(*int32)(unsafe.Add(a, uint32(aJ+aK)))
	cu = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	cv = Fn70(m, l0, aK)
	a = m.M
	if cv == 0 {
		goto r
	}
	aL = Fn210(m, l0)
	a = m.M
	if aL == 0 {
		goto r
	}
	y = Fn76(m, l0)
	a = m.M
	if y == 0 {
		b = j
		goto b
	}
	aM = 20
	cw = *(*int32)(unsafe.Add(a, uint32(y+aM)))
	cx = *(*int32)(unsafe.Add(a, uint32(y+24)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0+aM)))
	z = Fn3794(m, aL, 1, cu, ct, cw, cx, cy)
	a = m.M
	if z == 0 {
		goto aC
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cz == 0 {
		b = z
		goto b
	}
aC:
	cA = Fn4469(m)
	a = m.M
	if cA == 0 {
		b = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto m
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cr != 0 {
		b = j
		goto b
	}
	goto l
r:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	cB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cB != 0 {
		b = j
		goto b
	}
	aN = Fn171(m, l0)
	a = m.M
	if aN != 0 {
		b = aN
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k
	goto m
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aT = 0
	goto ae
af:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = cL + -1
	goto ag
ah:
	cP = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cP + -1
	goto ai
aj:
	a0 = aZ
	goto ak
al:
	a2 = a1
	goto am
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto a
p:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(c8+n<<2)))
	bg = 16
	c9 = *(*int32)(unsafe.Add(a, uint32(bf+bg)))
	da = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	db = Fn70(m, l0, bg)
	a = m.M
	if db == 0 {
		goto s
	}
	bh = Fn210(m, l0)
	a = m.M
	if bh == 0 {
		goto s
	}
	D = Fn76(m, l0)
	a = m.M
	if D == 0 {
		c = l
		goto c
	}
	bi = 20
	dc = *(*int32)(unsafe.Add(a, uint32(D+bi)))
	dd = *(*int32)(unsafe.Add(a, uint32(D+24)))
	de = *(*int32)(unsafe.Add(a, uint32(l0+bi)))
	E = Fn3794(m, bh, 1, da, c9, dc, dd, de)
	a = m.M
	if E == 0 {
		goto aD
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if df == 0 {
		c = E
		goto c
	}
aD:
	dg = Fn4469(m)
	a = m.M
	if dg == 0 {
		c = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c7 != 0 {
		c = l
		goto c
	}
	goto p
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	dh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dh != 0 {
		c = l
		goto c
	}
	bj = Fn171(m, l0)
	a = m.M
	if bj != 0 {
		c = bj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	goto q
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	o = 0
	goto aw
ax:
	bv = bu
	goto ay
az:
	bx = bw
	goto aA
}
func Fn266(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, h, l, G, H, aV, I, J, K, L, aW, e, aX, f, aY int32
	var aZ, a0, a1, N, O, P, Q, R, a2, a3, a4, p, a5, g, a6, a7 int32
	var S, T, a8, a9, U, ba, bb, bc, bd, V, i, q, be, W, bf, X int32
	var bg, Y, bh, Z, bi, bj, bk, r, bl, aa, bm, ab, ac, ad, ae, af int32
	var bn, bo, bp, s, bq, ag, br, ah, ai, t, bs, aj, bt, ak, bu, al int32
	var bv, am, bw, bx, by, u, bz, an, bA, ao, ap, bB, bC, aq, ar, bD int32
	var bE, bF, v, bG, as, bH, at, au, av, w, bI, x, aw, y, ax, ay int32
	var j, az, bJ, bK, bL, c, aA, n, bM, aB, bN, aC, bO, aD, bP, aE int32
	var bQ, bR, bS, z, bT, aF, bU, aG, aH, bV, bW, aI, bX, bY, bZ, A int32
	var b0, aJ, b1, aK, aL, aM, B, b2, C, aN, D, aO, aP, k, aQ, b3 int32
	var b4, b5, d, o, b6, aR, b7, aS, b8, aT, b, aU, b9 int32
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aX != 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != aY {
		goto h
	}
	aZ = Fn64(m, l0)
	a = m.M
	if -1 < aZ {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	b = 0
a:
	aU = l0 + 88
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b9 + -1
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aW, 16891482)
	a = m.M
	goto g
m:
	l = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = 8192
	if uint32(G+H) < uint32(l) {
		L = 0
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aV != 0 {
		J = 1
		K = G
		goto p
	}
	Fn4007(m, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = base.B2i32(uint32(l) <= uint32(I+H))
	K = I
p:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(l))
o:
	m.G0 = l
	if L == 0 {
		goto g
	}
	goto f
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(a1+f<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(N+16)))
	P = 12
	Q = *(*int32)(unsafe.Add(a, uint32(N+P)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	if R != a2 {
		p = R
		goto q
	}
	a3 = Fn64(m, l0)
	a = m.M
	if a3 < 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = a4
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(a5+p<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 != 1 {
		V = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	S = Fn793(m, a7)
	a = m.M
	if S != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
c:
	if i == 0 {
		goto t
	}
	q = Fn110(m, l0, i, 2)
	a = m.M
	if q == 0 {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be == 0 {
		b = q
		goto a
	}
u:
	W = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(bf+88)))
	if X == W {
		Y = W
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = bg
v:
	if Y == 0 {
		b = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		b = e
		goto a
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bh != 0 {
		b = e
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Z != bi {
		r = Z
		goto w
	}
	bj = Fn64(m, l0)
	a = m.M
	if bj < 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bk
w:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(bl+r<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bm != 7 {
		ab = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ab = aa
y:
	ac = ab
z:
	if ac == 0 {
		goto d
	}
	ad = Fn263(m, l0)
	a = m.M
	if ad == 0 {
		goto d
	}
	ae = 8
	af = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != bn {
		s = af
		goto A
	}
	bo = Fn64(m, l0)
	a = m.M
	if bo < 0 {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = bp
A:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(bq+s<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(ag)))
	if br != ae {
		ah = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	ah = ag
C:
	ai = ah
D:
	if ai == 0 {
		goto d
	}
	t = Fn110(m, l0, ad, 2)
	a = m.M
	if t == 0 {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bs == 0 {
		b = t
		goto a
	}
E:
	aj = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(bt+88)))
	if ak == aj {
		al = aj
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = bu
F:
	if al == 0 {
		b = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto c
i:
	i = V
	goto c
s:
	T = Fn75(m, l0, S)
	a = m.M
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		i = 0
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	U = 20
	ba = *(*int32)(unsafe.Add(a, uint32(g+U)))
	bb = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	bd = Fn3795(m, T, 1, a8, a9, ba, bb, bc)
	a = m.M
	V = bd
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv != 0 {
		b = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if am != bw {
		u = am
		goto G
	}
	bx = Fn64(m, l0)
	a = m.M
	if bx < 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = by
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bz+u<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	if bA != 7 {
		ao = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	ao = an
I:
	ap = ao
J:
	if ap == 0 {
		goto j
	}
	bB = Fn267(m, l0)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ai = 0
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		b = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aE != bQ {
		z = aE
		goto L
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto M
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = bS
L:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(bT+z<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bU != 9 {
		aG = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	aG = aF
N:
	aH = aG
O:
	if aH == 0 {
		goto e
	}
	bV = Fn268(m, l0)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bW != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI != bX {
		A = aI
		goto P
	}
	bY = Fn64(m, l0)
	a = m.M
	if bY < 0 {
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bZ
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b0+A<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b1 != 10 {
		aK = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aK = aJ
R:
	aL = aK
S:
	if aL == 0 {
		goto e
	}
	aM = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B+-1 < aM {
		k = aM
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = B<<2 + b2 + -4
	aN = B
T:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aO+-4) < 3 {
		goto U
	}
	if aO != 0 {
		k = D
		goto k
	}
U:
	aP = aN + -1
	if 0 < aP {
		C = C + -4
		aN = aP
		goto T
	}
	k = D
k:
	if k == 0 {
		b = e
		goto a
	}
	aQ = 20
	b3 = *(*int32)(unsafe.Add(a, uint32(k+aQ)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	d = Fn5197(m, b5, 36)
	a = m.M
	if d != 0 {
		goto V
	}
	o = 0
W:
	if o == 0 {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b6 == 0 {
		b = o
		goto a
	}
X:
	aR = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if aS == aR {
		aT = aR
		goto Y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = b8
Y:
	if aT == 0 {
		b = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = 0
	goto J
K:
	aq = 8
	ar = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != bD {
		v = ar
		goto Z
	}
	bE = Fn64(m, l0)
	a = m.M
	if bE < 0 {
		goto aa
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bF
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bG+v<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if bH != aq {
		at = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	at = as
ab:
	au = at
ac:
	if au == 0 {
		goto j
	}
	av = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w+-1 < av {
		j = av
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = w<<2 + bI + -4
	aw = w
ad:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ax+-4) < 3 {
		goto ae
	}
	if ax != 0 {
		j = y
		goto l
	}
ae:
	ay = aw + -1
	if 0 < ay {
		x = x + -4
		aw = ay
		goto ad
	}
	j = y
l:
	if j == 0 {
		b = e
		goto a
	}
	az = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(j+az)))
	bK = *(*int32)(unsafe.Add(a, uint32(j+24)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	c = Fn5197(m, bL, 36)
	a = m.M
	if c != 0 {
		goto af
	}
	n = 0
ag:
	if n == 0 {
		goto ah
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM == 0 {
		b = n
		goto a
	}
ah:
	aB = 0
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(bN+88)))
	if aC == aB {
		aD = aB
		goto ai
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bO
ai:
	if aD == 0 {
		b = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto ac
af:
	aA = 28
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bK
	*(*int32)(unsafe.Add(a, uint32(c+aA))) = bJ
	*(*int32)(unsafe.Add(a, uint32(c+24))) = O
	*(*int32)(unsafe.Add(a, uint32(c+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 2
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bB
	n = c
	goto ag
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aH = 0
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto S
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = 27
	*(*int32)(unsafe.Add(a, uint32(d+32))) = b4
	*(*int32)(unsafe.Add(a, uint32(d+28))) = b3
	*(*int32)(unsafe.Add(a, uint32(d+24))) = O
	*(*int32)(unsafe.Add(a, uint32(d+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 2
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bV
	o = d
	goto W
}
func Fn370(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, h, l, G, H, aV, I, J, K, L, aW, e, aX, f, aY int32
	var aZ, a0, a1, N, O, P, Q, R, a2, a3, a4, p, a5, g, a6, a7 int32
	var S, T, a8, a9, U, ba, bb, bc, bd, V, i, q, be, W, bf, X int32
	var bg, Y, bh, Z, bi, bj, bk, r, bl, aa, bm, ab, ac, ad, ae, af int32
	var bn, bo, bp, s, bq, ag, br, ah, ai, t, bs, aj, bt, ak, bu, al int32
	var bv, am, bw, bx, by, u, bz, an, bA, ao, ap, bB, bC, aq, ar, bD int32
	var bE, bF, v, bG, as, bH, at, au, av, w, bI, x, aw, y, ax, ay int32
	var j, az, bJ, bK, bL, c, aA, n, bM, aB, bN, aC, bO, aD, bP, aE int32
	var bQ, bR, bS, z, bT, aF, bU, aG, aH, bV, bW, aI, bX, bY, bZ, A int32
	var b0, aJ, b1, aK, aL, aM, B, b2, C, aN, D, aO, aP, k, aQ, b3 int32
	var b4, b5, d, o, b6, aR, b7, aS, b8, aT, b, aU, b9 int32
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto m
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aX != 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != aY {
		goto h
	}
	aZ = Fn64(m, l0)
	a = m.M
	if -1 < aZ {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	b = 0
a:
	aU = l0 + 88
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b9 + -1
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aW, 16891482)
	a = m.M
	goto g
m:
	l = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = 8192
	if uint32(G+H) < uint32(l) {
		L = 0
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aV != 0 {
		J = 1
		K = G
		goto p
	}
	Fn4007(m, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = base.B2i32(uint32(l) <= uint32(I+H))
	K = I
p:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(l))
o:
	m.G0 = l
	if L == 0 {
		goto g
	}
	goto f
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	N = *(*int32)(unsafe.Add(a, uint32(a1+f<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(N+16)))
	P = 12
	Q = *(*int32)(unsafe.Add(a, uint32(N+P)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	if R != a2 {
		p = R
		goto q
	}
	a3 = Fn64(m, l0)
	a = m.M
	if a3 < 0 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = a4
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(a5+p<<2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6 != 1 {
		V = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	S = Fn793(m, a7)
	a = m.M
	if S != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
c:
	if i == 0 {
		goto t
	}
	q = Fn110(m, l0, i, 3)
	a = m.M
	if q == 0 {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be == 0 {
		b = q
		goto a
	}
u:
	W = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(bf+88)))
	if X == W {
		Y = W
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = bg
v:
	if Y == 0 {
		b = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a0 != 0 {
		b = e
		goto a
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bh = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bh != 0 {
		b = e
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Z != bi {
		r = Z
		goto w
	}
	bj = Fn64(m, l0)
	a = m.M
	if bj < 0 {
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bk
w:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(bl+r<<2)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bm != 7 {
		ab = 0
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	ab = aa
y:
	ac = ab
z:
	if ac == 0 {
		goto d
	}
	ad = Fn369(m, l0)
	a = m.M
	if ad == 0 {
		goto d
	}
	ae = 8
	af = *(*int32)(unsafe.Add(a, uint32(l0+ae)))
	bn = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if af != bn {
		s = af
		goto A
	}
	bo = Fn64(m, l0)
	a = m.M
	if bo < 0 {
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = bp
A:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(bq+s<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(ag)))
	if br != ae {
		ah = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = s + 1
	ah = ag
C:
	ai = ah
D:
	if ai == 0 {
		goto d
	}
	t = Fn110(m, l0, ad, 3)
	a = m.M
	if t == 0 {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bs == 0 {
		b = t
		goto a
	}
E:
	aj = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(bt+88)))
	if ak == aj {
		al = aj
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	al = bu
F:
	if al == 0 {
		b = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto c
i:
	i = V
	goto c
s:
	T = Fn75(m, l0, S)
	a = m.M
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		i = 0
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	U = 20
	ba = *(*int32)(unsafe.Add(a, uint32(g+U)))
	bb = *(*int32)(unsafe.Add(a, uint32(g+24)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0+U)))
	bd = Fn3795(m, T, 1, a8, a9, ba, bb, bc)
	a = m.M
	V = bd
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bv != 0 {
		b = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if am != bw {
		u = am
		goto G
	}
	bx = Fn64(m, l0)
	a = m.M
	if bx < 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = by
G:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	an = *(*int32)(unsafe.Add(a, uint32(bz+u<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(an)))
	if bA != 7 {
		ao = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	ao = an
I:
	ap = ao
J:
	if ap == 0 {
		goto j
	}
	bB = Fn348(m, l0)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = 0
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ai = 0
	goto D
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		b = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aE != bQ {
		z = aE
		goto L
	}
	bR = Fn64(m, l0)
	a = m.M
	if bR < 0 {
		goto M
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = bS
L:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(bT+z<<2)))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bU != 9 {
		aG = 0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	aG = aF
N:
	aH = aG
O:
	if aH == 0 {
		goto e
	}
	bV = Fn348(m, l0)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bW != 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI != bX {
		A = aI
		goto P
	}
	bY = Fn64(m, l0)
	a = m.M
	if bY < 0 {
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = bZ
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b0+A<<2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if b1 != 10 {
		aK = 0
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aK = aJ
R:
	aL = aK
S:
	if aL == 0 {
		goto e
	}
	aM = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B+-1 < aM {
		k = aM
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = B<<2 + b2 + -4
	aN = B
T:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aO+-4) < 3 {
		goto U
	}
	if aO != 0 {
		k = D
		goto k
	}
U:
	aP = aN + -1
	if 0 < aP {
		C = C + -4
		aN = aP
		goto T
	}
	k = D
k:
	if k == 0 {
		b = e
		goto a
	}
	aQ = 20
	b3 = *(*int32)(unsafe.Add(a, uint32(k+aQ)))
	b4 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+aQ)))
	d = Fn5197(m, b5, 36)
	a = m.M
	if d != 0 {
		goto V
	}
	o = 0
W:
	if o == 0 {
		goto X
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b6 == 0 {
		b = o
		goto a
	}
X:
	aR = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if aS == aR {
		aT = aR
		goto Y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = b8
Y:
	if aT == 0 {
		b = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ap = 0
	goto J
K:
	aq = 8
	ar = *(*int32)(unsafe.Add(a, uint32(l0+aq)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar != bD {
		v = ar
		goto Z
	}
	bE = Fn64(m, l0)
	a = m.M
	if bE < 0 {
		goto aa
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bF
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bG+v<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	if bH != aq {
		at = 0
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	at = as
ab:
	au = at
ac:
	if au == 0 {
		goto j
	}
	av = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if w+-1 < av {
		j = av
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = w<<2 + bI + -4
	aw = w
ad:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(ax+-4) < 3 {
		goto ae
	}
	if ax != 0 {
		j = y
		goto l
	}
ae:
	ay = aw + -1
	if 0 < ay {
		x = x + -4
		aw = ay
		goto ad
	}
	j = y
l:
	if j == 0 {
		b = e
		goto a
	}
	az = 20
	bJ = *(*int32)(unsafe.Add(a, uint32(j+az)))
	bK = *(*int32)(unsafe.Add(a, uint32(j+24)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	c = Fn5197(m, bL, 36)
	a = m.M
	if c != 0 {
		goto af
	}
	n = 0
ag:
	if n == 0 {
		goto ah
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bM == 0 {
		b = n
		goto a
	}
ah:
	aB = 0
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*int32)(unsafe.Add(a, uint32(bN+88)))
	if aC == aB {
		aD = aB
		goto ai
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bO
ai:
	if aD == 0 {
		b = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	au = 0
	goto ac
af:
	aA = 28
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bK
	*(*int32)(unsafe.Add(a, uint32(c+aA))) = bJ
	*(*int32)(unsafe.Add(a, uint32(c+24))) = O
	*(*int32)(unsafe.Add(a, uint32(c+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bB
	n = c
	goto ag
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aH = 0
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto S
V:
	*(*int32)(unsafe.Add(a, uint32(d))) = 27
	*(*int32)(unsafe.Add(a, uint32(d+32))) = b4
	*(*int32)(unsafe.Add(a, uint32(d+28))) = b3
	*(*int32)(unsafe.Add(a, uint32(d+24))) = O
	*(*int32)(unsafe.Add(a, uint32(d+20))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 3
	*(*int32)(unsafe.Add(a, uint32(d+4))) = bV
	o = d
	goto W
}
func Fn402(m *base.Module, l0 int32) int32 {
	a := m.M
	var aQ, f, D, E, g, l, F, G, aR, H, I, J, K, aS, q, aT int32
	var L, r, s, N, aU, aV, aW, t, aX, O, aY, P, Q, R, aZ, a0 int32
	var a1, a2, n, h, a3, S, a4, T, a5, U, V, a6, W, u, i, o int32
	var X, Y, a7, Z, aa, ab, ac, a8, ad, a9, ba, ae, bb, bc, bd, v int32
	var be, af, bf, ag, ah, w, bg, ai, e, j, bh, c, aj, ak, al, x int32
	var am, y, an, bi, ao, ap, aq, z, ar, A, as, bj, at, au, av, bk int32
	var bl, aw, b, ax, bm, ay, bn, az, aA, bo, aB, bp, bq, br, bs, B int32
	var aC, aD, aE, aF, bt, aG, bu, aH, bv, aI, aJ, bw, bx, aK, C, by int32
	var bz, bA, p, k, bB, aL, bC, aM, bD, aN, d, bE, aO, aP int32
	_ = bt
	aQ = m.G0
	f = aQ - 16
	m.G0 = f
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
	if E == 4000 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto p
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aT != 0 {
		d = q
		goto b
	}
	L = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	s = Fn165(m, l0)
	a = m.M
	if s == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != aU {
		t = N
		goto q
	}
	aV = Fn64(m, l0)
	a = m.M
	if aV < 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = aW
q:
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aX+t<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if aY != 698 {
		P = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t + 1
	P = O
s:
	Q = P
t:
	if Q == 0 {
		goto e
	}
	R = Fn261(m, l0)
	a = m.M
	if R == 0 {
		goto e
	}
	aZ = Fn66(m, 1, 32, l0)
	a = m.M
	if aZ == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if s != 0 {
		goto u
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, a2, 16867333)
	a = m.M
	h = a1
h:
	if h == 0 {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a3 == 0 {
		d = h
		goto b
	}
v:
	S = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(a4+88)))
	if T == S {
		U = S
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = a5
w:
	if U == 0 {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
b:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aO = d
	aP = bE
x:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aP + -1
	m.G0 = f + 16
	return aO
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aS = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aS, 16891482)
	a = m.M
	goto g
p:
	l = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(g+788)))
	G = 8192
	if uint32(F+G) < uint32(l) {
		K = 0
		goto y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if aR != 0 {
		I = 1
		J = F
		goto z
	}
	Fn4007(m, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g+788)))
	I = base.B2i32(uint32(l) <= uint32(H+G))
	J = H
z:
	K = I & base.B2i32(uint32(J+-16384) <= uint32(l))
y:
	m.G0 = l
	if K == 0 {
		goto g
	}
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(L))) = r
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if a6 == 0 {
		aK = V
		goto i
	}
	W = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	if V == 0 {
		goto A
	}
	aO = 0
	aP = u
	goto x
r:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = 0
	goto t
u:
	n = Fn5197(m, a0, 8)
	a = m.M
	if n == 0 {
		h = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n+4))) = R
	h = n
	goto h
i:
	if aK != 0 {
		d = q
		goto b
	}
	C = Fn165(m, l0)
	a = m.M
	if C == 0 {
		goto B
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if C != 0 {
		goto C
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bA, 16867333)
	a = m.M
	k = bz
j:
	if k == 0 {
		goto D
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bB == 0 {
		d = k
		goto b
	}
D:
	aL = 0
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aM == aL {
		aN = aL
		goto E
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = bD
E:
	if aN == 0 {
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(W))) = u + 1
	if u == 4000 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto F
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ad = l0 + 60
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a9 != 0 {
		goto c
	}
	ba = Fn165(m, l0)
	a = m.M
	if ba == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ae != bb {
		v = ae
		goto G
	}
	bc = Fn64(m, l0)
	a = m.M
	if bc < 0 {
		goto H
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bd
G:
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = *(*int32)(unsafe.Add(a, uint32(be+v<<2)))
	bf = *(*int32)(unsafe.Add(a, uint32(af)))
	if bf != 698 {
		ag = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	ag = af
I:
	ah = ag
J:
	if ah == 0 {
		goto c
	}
	w = Fn165(m, l0)
	a = m.M
	if w == 0 {
		goto c
	}
	bg = Fn66(m, 1, 32, l0)
	a = m.M
	if bg == 0 {
		goto c
	}
	ai = 0
	if w == ai {
		goto a
	}
	e = w
	j = ai
K:
	if j != 1 {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bh + -23 {
	case 0, 1, 3:
		goto a
	default:
		b = e
	case 4:
		al = e
		goto m
	case 5:
		aq = e
		goto n
	}
d:
	if b != 0 {
		goto M
	}
	ax = 0
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if ay == ax {
		az = ax
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bn
N:
	if az == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
o:
	aG = 0
	bu = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*int32)(unsafe.Add(a, uint32(bu+88)))
	if aH == aG {
		aI = aG
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	aI = bv
O:
	if aI == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
	aJ = l0 + 88
	bw = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bw + -1
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	aK = bx
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a8 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, a8, 16891482)
	a = m.M
	goto l
F:
	o = m.G0
	X = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Y = 8192
	if uint32(X+Y) < uint32(o) {
		ac = 0
		goto P
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if a7 != 0 {
		aa = 1
		ab = X
		goto Q
	}
	Fn4007(m, i)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i+788)))
	aa = base.B2i32(uint32(o) <= uint32(Z+Y))
	ab = Z
Q:
	ac = aa & base.B2i32(uint32(ab+-16384) <= uint32(o))
P:
	m.G0 = o
	if ac == 0 {
		goto l
	}
	goto k
H:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ah = 0
	goto J
M:
	aA = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bp = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	br = Fn142(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	bs = m.G0
	B = bs - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	aC = -5
	if aB == aC {
		goto R
	}
	aD = aB + 1
S:
	aE = -5
	if aA == aE {
		goto T
	}
	aF = aA + 1
U:
	bt = Fn89(m, l0, bq, bp, aD, bo, aF, 16834110, f)
	a = m.M
	m.G0 = B + 16
	goto o
a:
	b = 0
	goto d
V:
	if j != 2 {
		b = c
		goto d
	}
	av = 8
	bk = *(*int32)(unsafe.Add(a, uint32(c+av)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+av)))
	if bl != 9 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aw != 0 {
		e = aw
		j = 2
		goto K
	}
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if z == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar < 1 {
		goto a
	}
	A = z + 8
	as = ar
W:
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	at = Fn145(m, bj, j)
	a = m.M
	if at != 0 {
		b = at
		goto d
	}
	au = as + -1
	if au == 0 {
		goto a
	}
	A = A + 4
	as = au
	goto W
m:
	x = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if x == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if am < 1 {
		goto a
	}
	y = x + 8
	an = am
X:
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = Fn145(m, bi, j)
	a = m.M
	if ao != 0 {
		b = ao
		goto d
	}
	ap = an + -1
	if ap == 0 {
		goto a
	}
	y = y + 4
	an = ap
	goto X
L:
	c = e
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj != 25 {
		goto Z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ak == 0 {
		goto a
	}
	c = ak
	goto Y
Z:
	switch aj + -16 {
	case 0:
		goto V
	default:
		b = c
		goto d
	case 7, 8, 10:
		goto a
	case 11:
		al = c
		goto m
	case 12:
		aq = c
		goto n
	}
R:
	aD = aC
	goto S
T:
	aF = aE
	goto U
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
	d = q
	goto b
C:
	p = Fn5197(m, by, 8)
	a = m.M
	if p == 0 {
		k = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 0
	k = p
	goto j
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, s, az, aA, aB, t, u, E, F, G, v, H, aC, I, w int32
	var x, aD, n, aE, f, J, aF, aG, K, L, N, O, P, aH, aI, aJ int32
	var Q, y, R, j, aK, aL, o, aM, g, S, aN, aO, T, U, V, W int32
	var X, aP, aQ, aR, Y, z, Z, k, aS, aa, aT, e, ab, aU, ac, ad int32
	var aV, c, aW, p, aX, aY, aZ, a0, a1, ae, a2, af, a3, a4, ag, a5 int32
	var ah, A, ai, a6, aj, ak, h, al, am, a7, d, a8, q, a9, ba, bb int32
	var bc, bd, an, be, ao, bf, bg, ap, bh, aq, ar, as, l, at, au, B int32
	var av, aw, ax, bi, C, bj, bk, bl, bm, bn, bo, bp, bq, br, D, ay int32
	var i int32
	_, _, _, _, _, _ = aE, aM, a1, a5, bd, bh
	b = m.G0
	r = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if r != 19638356 {
		goto o
	}
	if l1 != l2 {
		goto p
	}
	m.G0 = b
	return 1
a:
	m.G0 = b
	return i
o:
	if r != 19648964 {
		e = l2
		ab = r
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	e = aa
	ab = aT
q:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if aU&4 == 0 {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(ac) <= uint32(b) {
		goto d
	}
	if uint32(b) < uint32(ac+-16384) {
		goto d
	}
	ad = 16942533
	aV = m.G0
	c = aV - 112
	m.G0 = c
	aW = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(c) < uint32(aW) {
		goto s
	}
	p = l0 + 44
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if aX != 0 {
		af = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	aZ = base.I32_div_s(aY-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	a1 = Fn4459(m, l0, a0, 16832682, c+16)
	a = m.M
	ae = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a2 + ae
	af = ae
t:
	m.G0 = c + 112
	if af == 0 {
		goto d
	}
	m.G0 = b
	return -1
p:
	s = -1
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	if s < az {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+84)))
	if -1 < aB {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+172)))
	if t != 0 {
		goto u
	}
	u = l1
v:
	if u != l2 {
		goto w
	}
	x = 1
j:
	m.G0 = b
	return x
i:
	aD = m.G0
	n = aD - 16
	m.G0 = n
	aE = Fn2340(m, l1, 19699260, n+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if f == 0 {
		goto e
	}
	J = 4
	aF = *(*int32)(unsafe.Add(a, uint32(f+J)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+87))))
	if aG&J != 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if P == N {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if aH != 0 {
		j = N
		goto b
	}
y:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, O, aJ, 16807187)
	a = m.M
	j = aI
b:
	m.G0 = n + 16
	if j == 0 {
		i = s
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aK == 19648964 {
		goto z
	}
	aL = m.G0
	o = aL - 16
	m.G0 = o
	aM = Fn2340(m, l2, 19699260, o+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if g == 0 {
		goto f
	}
	S = 4
	aN = *(*int32)(unsafe.Add(a, uint32(g+S)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+87))))
	if aO&S != 0 {
		goto A
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if X == V {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if aP != 0 {
		k = V
		goto c
	}
B:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, W, aR, 16863620)
	a = m.M
	k = aQ
c:
	m.G0 = o + 16
	if k == 0 {
		i = s
		goto a
	}
z:
	aS = Fn619(m, l1, l2)
	a = m.M
	m.G0 = b
	return aS
g:
	x = w
	goto j
u:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if G < 1 {
		w = F
		goto g
	}
	v = t + 16
	H = G
C:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if aC == l2 {
		goto D
	}
	I = H + -1
	if I == 0 {
		w = F
		goto g
	}
	v = v + 4
	H = I
	goto C
E:
	w = base.B2i32(l2 == 19638760)
	goto g
w:
	E = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if E != 0 {
		u = E
		goto v
	}
	goto E
D:
	x = 1
	goto j
x:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		j = -1
		goto b
	}
	y = -1
	R = Q + y
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		j = y
		goto b
	}
	Fn2323(m, f)
	a = m.M
	j = y
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		k = -1
		goto c
	}
	z = -1
	Z = Y + z
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		k = z
		goto c
	}
	Fn2323(m, g)
	a = m.M
	k = z
	goto c
r:
	h = Fn2867(m, e, 19703816)
	a = m.M
	if h == 0 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(al) <= uint32(b) {
		goto h
	}
	if uint32(b) < uint32(al+-16384) {
		goto h
	}
	am = 16942533
	a7 = m.G0
	d = a7 - 112
	m.G0 = d
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(d) < uint32(a8) {
		goto G
	}
	q = l0 + 44
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a9 != 0 {
		ao = 0
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = am
	bb = base.I32_div_s(ba-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bb
	bc = *(*int32)(unsafe.Add(a, _consts[4]))
	bd = Fn4459(m, l0, bc, 16832682, d+16)
	a = m.M
	an = -1
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = be + an
	ao = an
H:
	m.G0 = d + 112
	if ao == 0 {
		goto h
	}
	aq = -1
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		i = aq
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		i = aq
		goto a
	}
	Fn2323(m, h)
	a = m.M
	m.G0 = b
	return -1
d:
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 1 <= ah {
		goto I
	}
	m.G0 = b
	return 0
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ad
	a4 = base.I32_div_s(a3-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	ag = c + 32
	a5 = Fn9512(m, ag, 80, 16832638, c)
	a = m.M
	Fn5245(m, 16868904, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	A = e + 16
	ai = ah
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	aj = Fn617(m, l0, l1, a6)
	a = m.M
	if aj != 0 {
		i = aj
		goto a
	}
	ak = ai + -1
	if ak != 0 {
		A = A + 4
		ai = ak
		goto J
	}
	m.G0 = b
	return 0
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ax == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if bi == 0 {
		goto k
	}
	m.G0 = b
	return -1
h:
	l = Fn903(m, h, l1)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto l
	}
	Fn2323(m, h)
	a = m.M
l:
	if l != 0 {
		goto K
	}
	m.G0 = b
	return -1
G:
	bf = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = am
	bg = base.I32_div_s(bf-d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	ap = d + 32
	bh = Fn9512(m, ap, 80, 16832638, d)
	a = m.M
	Fn5245(m, 16868904, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	B = Fn2345(m, l)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		i = B
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		i = B
		goto a
	}
	Fn2323(m, l)
	a = m.M
	m.G0 = b
	return B
k:
	C = -1
	bj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+84)))
	if C < bk {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+84)))
	if -1 < bm {
		goto m
	}
	bn = Fn2866(m, l1, e)
	a = m.M
	ay = bn
L:
	i = ay
	goto a
m:
	bo = Fn618(m, l1, 16807187)
	a = m.M
	if bo == 0 {
		D = C
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp == 19648964 {
		goto M
	}
	bq = Fn618(m, e, 16863620)
	a = m.M
	if bq == 0 {
		D = C
		goto n
	}
M:
	br = Fn619(m, l1, e)
	a = m.M
	D = br
n:
	ay = D
	goto L
}
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b1, d1, b, b2, N, r, ad, b3, aV, ae, b4, b5, b6, b7, b8, b9 int32
	var af, ca, aW, cb, aX, cc, cd, ce, cf, cg, ch, aY, O, f, s, aZ int32
	var d2, ci, d3, cj, j, w, ck, d4, d5, cl, cm, d6, cn, co, cp, ag int32
	var ah, P, cq, cr, cs, a0, ct, g, Q, c, cu, a1, R, k, t, x int32
	var y, S, d7, a2, cv, a3, cw, z, d8, ai, a4, cx, T, aj, ak, a5 int32
	var a6, A, d9, ea, cy, cz, al, eb, ec, cA, a7, ed, am, cB, cC, cD int32
	var a8, a9, ba, cE, an, ee, cF, B, cG, ao, bb, bc, cH, ap, ef, eg int32
	var cI, cJ, cK, cL, bd, be, cM, eh, ei, cN, cO, bf, bg, ej, cP, bh int32
	var bi, cQ, aq, ek, cR, ar, cS, cT, bj, bk, cU, el, em, cV, cW, cX int32
	var l, as, at, cY, cZ, h, U, d, c0, bl, V, n, u, C, D, W int32
	var en, bm, c1, bn, c2, E, eo, au, bo, c3, X, av, aw, bp, bq, F int32
	var ep, eq, c4, c5, ax, er, es, c6, br, et, ay, c7, c8, c9, bs, bt int32
	var bu, da, az, eu, db, G, dc, aA, bv, bw, dd, aB, ev, ew, de, df int32
	var dg, dh, bx, by, di, ex, ey, dj, dk, bz, bA, ez, dl, bB, bC, dm int32
	var aC, eA, dn, aD, do, dp, bD, bE, dq, eB, eC, dr, ds, dt, o, aE int32
	var aF, aG, du, dv, bF, bG, aH, i, Y, e, dw, bH, Z, p, v, H int32
	var I, aa, eD, bI, dx, bJ, dy, J, eE, aI, bK, dz, ab, aJ, aK, bL int32
	var bM, K, eF, eG, dA, dB, aL, eH, eI, dC, bN, eJ, aM, dD, dE, dF int32
	var bO, bP, bQ, dG, aN, eK, dH, L, dI, aO, bR, bS, dJ, aP, eL, eM int32
	var dK, dL, dM, dN, bT, bU, dO, eN, eO, dP, dQ, bV, bW, eP, dR, bX int32
	var bY, dS, aQ, eQ, dT, aR, dU, dV, bZ, b0, dW, eR, eS, dX, dY, dZ int32
	var q, aS, aT, d0, aU, ac int32
	b1 = 0
	d1 = m.G0
	b = d1 - 96
	m.G0 = b
	b2 = -2
	N = l1 - l3
	r = l3 + -1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2+r))))
	b3 = ad & 255
	aV = l3 + b2
	ae = b1
	b4 = b1
	b5 = r
G:
	b6 = l2 + ae
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if b7 == b3 {
		goto H
	}
	b8 = b5
I:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+1))))
	if b9 == b3 {
		goto J
	}
	af = b8
K:
	ca = 1
	aW = int32(int64(ca<<(uint(b9)%32)) | int64(int32(int64(ca<<(uint(b7)%32))|int64(b4))))
	cb = aV + -2
	aX = ae + 2
	if r&b2 != aX {
		aV = cb
		ae = aX
		b4 = aW
		b5 = af
		goto G
	}
	if r&1 == 0 {
		ce = aW
		cf = af
		goto L
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aX))))
	if cc == ad&255 {
		goto M
	}
	cd = af
N:
	ce = int32(int64(int32(1)<<(uint(cc)%32)) | int64(aW))
	cf = cd
L:
	cg = 0
	if N < cg {
		cr = cg
		goto O
	}
	ch = int32(int64(ce) | int64(int32(1)<<(uint(ad)%32)))
	aY = 0
	O = aY
	f = aY
	s = aY
P:
	aZ = l0 + r + f
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if d2 == ad&255 {
		goto Q
	}
	if N <= f {
		ag = O
		ah = f
		P = s
		goto h
	}
	ci = 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+ci))))
	if int32(uint32(ch)>>(uint(d3)%32))&ci != 0 {
		goto R
	}
	cj = l3
S:
	ag = O
	ah = cj + f
	P = s
h:
	cq = ah + 1
	if cq <= N {
		O = ag
		f = cq
		s = P
		goto P
	}
	cr = P
O:
	if l5 != 0 {
		goto T
	}
	cs = cr
U:
	ac = cs
d:
	m.G0 = b + 96
	return ac
H:
	b8 = aV
	goto I
J:
	af = r + (ae ^ -2)
	goto K
M:
	cd = cb
	goto N
V:
	a0 = l1 - f
	if l5 == 0 {
		goto W
	}
	ct = b + 8
	Fn667(m, l2, l3, ct)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cu = Q + c
	if g < cu {
		goto X
	}
	a1 = cu
Y:
	R = b + 32
	k = j + a0
	t = -1
	x = j + g + t
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(ct)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if d7 == 0 {
		goto Z
	}
	if uint32(k) <= uint32(x) {
		l = t
		goto a
	}
	a2 = g - y
	if a2 < c {
		goto aa
	}
	cv = a2
ab:
	a3 = 1
	cw = cv - c + a3
	z = x
j:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R+d8&63))))
	a4 = z + ai
	if ai != 0 {
		goto ac
	}
	cx = 5
ad:
	switch cx {
	case 0:
		z = a4
		goto j
	default:
		l = t
	case 5:
		goto ae
	}
a:
	at = l
k:
	if at == -1 {
		goto af
	}
	cY = at + f
ag:
	ac = cY
	goto d
Q:
	j = l0 + f
	w = 1
ah:
	ck = -1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+w+ck))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+w+ck))))
	if d4 == d5 {
		goto ai
	}
	if l3 == w {
		goto l
	}
	cl = O + w
	if cl <= int32(uint32(l3)>>2) {
		goto aj
	}
	if 2000 < N-f {
		goto V
	}
aj:
	if N <= f {
		goto ak
	}
	cm = 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+cm))))
	if int32(uint32(ch)>>(uint(d6)%32))&cm == 0 {
		cn = l3
		goto al
	}
ak:
	cn = cf
al:
	ag = cl
	ah = cn + f
	P = s
	goto h
R:
	cj = 0
	goto S
l:
	if l5 != 0 {
		ac = f
		goto d
	}
	cp = s + 1
	if cp != l4 {
		goto am
	}
	ac = l4
	goto d
ai:
	co = w + 1
	if l3 != co {
		w = co
		goto ah
	}
	goto l
am:
	ag = O
	ah = f + r
	P = cp
	goto h
T:
	cs = -1
	goto U
W:
	cZ = b + 8
	Fn667(m, l2, l3, cZ)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c0 = U + d
	if h < c0 {
		goto an
	}
	bl = c0
ao:
	V = b + 32
	n = j + a0
	u = -1
	C = j + h + u
	D = *(*int32)(unsafe.Add(a, uint32(b+20)))
	W = *(*int32)(unsafe.Add(a, uint32(cZ)))
	en = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if en == 0 {
		goto ap
	}
	if uint32(n) <= uint32(C) {
		o = u
		goto b
	}
	bm = h - D
	if bm < d {
		goto aq
	}
	c1 = bm
ar:
	bn = 1
	c2 = c1 - d + bn
	E = C
m:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(V+eo&63))))
	bo = E + au
	if au != 0 {
		goto as
	}
	c3 = 5
at:
	switch c3 {
	case 0:
		E = bo
		goto m
	default:
		o = u
	case 5:
		goto au
	}
b:
	aF = o
n:
	if aF != -1 {
		goto av
	}
	aU = 0
i:
	ac = aU + s
	goto d
X:
	a1 = g
	goto Y
o:
	at = aj + (0 - g) + 1 - j
	goto k
e:
	at = as - j
	goto k
Z:
	if uint32(k) <= uint32(x) {
		l = t
		goto a
	}
	if y < Q {
		goto aw
	}
	a9 = y
ax:
	ba = 0 - g
	if g <= c {
		goto ay
	}
	cE = -1
	an = x
p:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(R+ee&63))))
	B = an + cF
	if cF != 0 {
		goto az
	}
	cG = 17
aA:
	switch cG {
	case 0:
		an = B
		goto p
	default:
		l = cE
		goto a
	case 17:
		goto aB
	}
aa:
	cv = c
	goto ab
ae:
	T = 0
	aj = a4
	ak = z + (a3 - g) + ai
	a5 = z + (a3 - c) + ai
aC:
	if T < c {
		goto aD
	}
	a6 = T
aE:
	if g <= a6 {
		goto q
	}
	A = a6
aF:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
	if d9 != ea {
		goto aG
	}
	cy = A + 1
	if g == cy {
		goto q
	}
	A = cy
	goto aF
ac:
	cx = base.B2i32(uint32(k) <= uint32(a4))
	goto ad
r:
	if uint32(a8) < uint32(k) {
		z = a8
		goto j
	}
	l = t
	goto a
aH:
	a8 = cD
	goto r
q:
	if c <= T {
		goto o
	}
	al = T
aI:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(S+al))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al))))
	if eb != ec {
		goto aJ
	}
	cA = al + 1
	if c == cA {
		goto o
	}
	al = cA
	goto aI
aD:
	a6 = c
	goto aE
aG:
	if A < a1 {
		goto aK
	}
	cz = a5 + A
aL:
	a8 = cz
	goto r
aK:
	cz = aj + Q
	goto aL
aJ:
	a7 = aj + y
	if uint32(k) <= uint32(a7) {
		l = t
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R+ed&63))))
	if am < cw {
		goto aM
	}
	cB = am
aN:
	if am != 0 {
		goto aO
	}
	cC = 0
aP:
	cD = a7 + cC
	if am == 0 {
		T = a2
		aj = cD
		ak = ak + y
		a5 = a5 + y
		goto aC
	}
	goto aH
aM:
	cB = cw
	goto aN
aO:
	cC = cB
	goto aP
aw:
	a9 = Q
	goto ax
ay:
	if 0 < c {
		goto aQ
	}
	bg = x
aR:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(R+ej&63))))
	bh = bg + cP
	if cP != 0 {
		goto aS
	}
	bi = 17
aT:
	if bi == 0 {
		bg = bh
		goto aR
	}
	if bi != 17 {
		l = t
		goto a
	}
	as = bh + ba + 1
	goto e
aB:
	ao = B + ba + 1
	bb = ao
	bc = S
	cH = g
	ap = 0
aU:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bc+c))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bb+c))))
	if ef == eg {
		goto aV
	}
	if c-ap < a1 {
		goto aW
	}
	cI = B - ap + 1
aX:
	bf = cI
aY:
	if uint32(bf) < uint32(k) {
		an = bf
		goto p
	}
	l = cE
	goto a
az:
	cG = base.B2i32(uint32(k) <= uint32(B))
	goto aA
aZ:
	if c < 1 {
		as = ao
		goto e
	}
	bd = ao
	be = S
	cM = c
a0:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if eh != ei {
		goto a1
	}
	cN = 1
	cO = cM + -1
	if cO == 0 {
		as = ao
		goto e
	}
	bd = bd + cN
	be = be + cN
	cM = cO
	goto a0
aV:
	cJ = 1
	cK = -1
	cL = cH + cK
	if c != cL {
		bb = bb + cJ
		bc = bc + cJ
		cH = cL
		ap = ap + cK
		goto aU
	}
	goto aZ
aW:
	cI = B + Q
	goto aX
a1:
	bf = B + a9
	goto aY
aQ:
	cQ = -1
	aq = x
s:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(R+ek&63))))
	ar = aq + cR
	if cR != 0 {
		goto a2
	}
	cS = 17
a3:
	switch cS {
	case 0:
		aq = ar
		goto s
	default:
		l = cQ
		goto a
	case 17:
		goto a4
	}
aS:
	bi = base.B2i32(uint32(k) <= uint32(bh))
	goto aT
a5:
	l = cQ
	goto a
a4:
	cT = ar + ba + 1
	bj = cT
	bk = S
	cU = c
a6:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if el != em {
		goto a7
	}
	cV = 1
	cW = cU + -1
	if cW == 0 {
		as = cT
		goto e
	}
	bj = bj + cV
	bk = bk + cV
	cU = cW
	goto a6
a2:
	cS = base.B2i32(uint32(k) <= uint32(ar))
	goto a3
a7:
	cX = ar + a9
	if uint32(cX) < uint32(k) {
		aq = cX
		goto s
	}
	goto a5
af:
	cY = -1
	goto ag
av:
	aG = l4 - s
	if aG == 1 {
		aU = aG
		goto i
	}
	du = aF
	dv = 0
	bF = 1
a8:
	bG = du + l3 + dv
	aH = j + bG
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dw = Y + e
	if i < dw {
		goto a9
	}
	bH = dw
ba:
	Z = b + 32
	p = aH + (a0 - bG)
	v = -1
	H = aH + i + v
	I = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	eD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if eD == 0 {
		goto bb
	}
	if uint32(p) <= uint32(H) {
		q = v
		goto c
	}
	bI = i - I
	if bI < e {
		goto bc
	}
	dx = bI
bd:
	bJ = 1
	dy = dx - e + bJ
	J = H
t:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eE&63))))
	bK = J + aI
	if aI != 0 {
		goto be
	}
	dz = 5
bf:
	switch dz {
	case 0:
		J = bK
		goto t
	default:
		q = v
	case 5:
		goto bg
	}
c:
	aT = q
u:
	if aT == -1 {
		goto bh
	}
	d0 = bF + 1
	if aG == d0 {
		aU = aG
		goto i
	}
	du = aT
	dv = bG
	bF = d0
	goto a8
an:
	bl = h
	goto ao
v:
	aF = av + (0 - h) + 1 - j
	goto n
f:
	aF = aE - j
	goto n
ap:
	if uint32(n) <= uint32(C) {
		o = u
		goto b
	}
	if D < U {
		goto bi
	}
	bt = D
bj:
	bu = 0 - h
	if h <= d {
		goto bk
	}
	da = -1
	az = C
w:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(V+eu&63))))
	G = az + db
	if db != 0 {
		goto bl
	}
	dc = 17
bm:
	switch dc {
	case 0:
		az = G
		goto w
	default:
		o = da
		goto b
	case 17:
		goto bn
	}
aq:
	c1 = d
	goto ar
au:
	X = 0
	av = bo
	aw = E + (bn - h) + au
	bp = E + (bn - d) + au
bo:
	if X < d {
		goto bp
	}
	bq = X
bq:
	if h <= bq {
		goto x
	}
	F = bq
br:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(W+F))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aw+F))))
	if ep != eq {
		goto bs
	}
	c4 = F + 1
	if h == c4 {
		goto x
	}
	F = c4
	goto br
as:
	c3 = base.B2i32(uint32(n) <= uint32(bo))
	goto at
y:
	if uint32(bs) < uint32(n) {
		E = bs
		goto m
	}
	o = u
	goto b
bt:
	bs = c9
	goto y
x:
	if d <= X {
		goto v
	}
	ax = X
bu:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(W+ax))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aw+ax))))
	if er != es {
		goto bv
	}
	c6 = ax + 1
	if d == c6 {
		goto v
	}
	ax = c6
	goto bu
bp:
	bq = d
	goto bq
bs:
	if F < bl {
		goto bw
	}
	c5 = bp + F
bx:
	bs = c5
	goto y
bw:
	c5 = av + U
	goto bx
bv:
	br = av + D
	if uint32(n) <= uint32(br) {
		o = u
		goto b
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V+et&63))))
	if ay < c2 {
		goto by
	}
	c7 = ay
bz:
	if ay != 0 {
		goto bA
	}
	c8 = 0
bB:
	c9 = br + c8
	if ay == 0 {
		X = bm
		av = c9
		aw = aw + D
		bp = bp + D
		goto bo
	}
	goto bt
by:
	c7 = c2
	goto bz
bA:
	c8 = c7
	goto bB
bi:
	bt = U
	goto bj
bk:
	if 0 < d {
		goto bC
	}
	bA = C
bD:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(V+ez&63))))
	bB = bA + dl
	if dl != 0 {
		goto bE
	}
	bC = 17
bF:
	if bC == 0 {
		bA = bB
		goto bD
	}
	if bC != 17 {
		o = u
		goto b
	}
	aE = bB + bu + 1
	goto f
bn:
	aA = G + bu + 1
	bv = aA
	bw = W
	dd = h
	aB = 0
bG:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bw+d))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bv+d))))
	if ev == ew {
		goto bH
	}
	if d-aB < bl {
		goto bI
	}
	de = G - aB + 1
bJ:
	bz = de
bK:
	if uint32(bz) < uint32(n) {
		az = bz
		goto w
	}
	o = da
	goto b
bl:
	dc = base.B2i32(uint32(n) <= uint32(G))
	goto bm
bL:
	if d < 1 {
		aE = aA
		goto f
	}
	bx = aA
	by = W
	di = d
bM:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if ex != ey {
		goto bN
	}
	dj = 1
	dk = di + -1
	if dk == 0 {
		aE = aA
		goto f
	}
	bx = bx + dj
	by = by + dj
	di = dk
	goto bM
bH:
	df = 1
	dg = -1
	dh = dd + dg
	if d != dh {
		bv = bv + df
		bw = bw + df
		dd = dh
		aB = aB + dg
		goto bG
	}
	goto bL
bI:
	de = G + U
	goto bJ
bN:
	bz = G + bt
	goto bK
bC:
	dm = -1
	aC = C
z:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(V+eA&63))))
	aD = aC + dn
	if dn != 0 {
		goto bO
	}
	do = 17
bP:
	switch do {
	case 0:
		aC = aD
		goto z
	default:
		o = dm
		goto b
	case 17:
		goto bQ
	}
bE:
	bC = base.B2i32(uint32(n) <= uint32(bB))
	goto bF
bR:
	o = dm
	goto b
bQ:
	dp = aD + bu + 1
	bD = dp
	bE = W
	dq = d
bS:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if eB != eC {
		goto bT
	}
	dr = 1
	ds = dq + -1
	if ds == 0 {
		aE = dp
		goto f
	}
	bD = bD + dr
	bE = bE + dr
	dq = ds
	goto bS
bO:
	do = base.B2i32(uint32(n) <= uint32(aD))
	goto bP
bT:
	dt = aD + bt
	if uint32(dt) < uint32(n) {
		aC = dt
		goto z
	}
	goto bR
bh:
	aU = bF
	goto i
a9:
	bH = i
	goto ba
A:
	aT = aJ + (0 - i) + 1 - aH
	goto u
g:
	aT = aS - aH
	goto u
bb:
	if uint32(p) <= uint32(H) {
		q = v
		goto c
	}
	if I < Y {
		goto bU
	}
	bP = I
bV:
	bQ = 0 - i
	if i <= e {
		goto bW
	}
	dG = -1
	aN = H
B:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eK&63))))
	L = aN + dH
	if dH != 0 {
		goto bX
	}
	dI = 17
bY:
	switch dI {
	case 0:
		aN = L
		goto B
	default:
		q = dG
		goto c
	case 17:
		goto bZ
	}
bc:
	dx = e
	goto bd
bg:
	ab = 0
	aJ = bK
	aK = J + (bJ - i) + aI
	bL = J + (bJ - e) + aI
b0:
	if ab < e {
		goto b1
	}
	bM = ab
b2:
	if i <= bM {
		goto C
	}
	K = bM
b3:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aa+K))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aK+K))))
	if eF != eG {
		goto b4
	}
	dA = K + 1
	if i == dA {
		goto C
	}
	K = dA
	goto b3
be:
	dz = base.B2i32(uint32(p) <= uint32(bK))
	goto bf
D:
	if uint32(bO) < uint32(p) {
		J = bO
		goto t
	}
	q = v
	goto c
b5:
	bO = dF
	goto D
C:
	if e <= ab {
		goto A
	}
	aL = ab
b6:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aL))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL))))
	if eH != eI {
		goto b7
	}
	dC = aL + 1
	if e == dC {
		goto A
	}
	aL = dC
	goto b6
b1:
	bM = e
	goto b2
b4:
	if K < bH {
		goto b8
	}
	dB = bL + K
b9:
	bO = dB
	goto D
b8:
	dB = aJ + Y
	goto b9
b7:
	bN = aJ + I
	if uint32(p) <= uint32(bN) {
		q = v
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eJ&63))))
	if aM < dy {
		goto ca
	}
	dD = aM
cb:
	if aM != 0 {
		goto cc
	}
	dE = 0
cd:
	dF = bN + dE
	if aM == 0 {
		ab = bI
		aJ = dF
		aK = aK + I
		bL = bL + I
		goto b0
	}
	goto b5
ca:
	dD = dy
	goto cb
cc:
	dE = dD
	goto cd
bU:
	bP = Y
	goto bV
bW:
	if 0 < e {
		goto ce
	}
	bW = H
cf:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eP&63))))
	bX = bW + dR
	if dR != 0 {
		goto cg
	}
	bY = 17
ch:
	if bY == 0 {
		bW = bX
		goto cf
	}
	if bY != 17 {
		q = v
		goto c
	}
	aS = bX + bQ + 1
	goto g
bZ:
	aO = L + bQ + 1
	bR = aO
	bS = aa
	dJ = i
	aP = 0
ci:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bS+e))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bR+e))))
	if eL == eM {
		goto cj
	}
	if e-aP < bH {
		goto ck
	}
	dK = L - aP + 1
cl:
	bV = dK
cm:
	if uint32(bV) < uint32(p) {
		aN = bV
		goto B
	}
	q = dG
	goto c
bX:
	dI = base.B2i32(uint32(p) <= uint32(L))
	goto bY
cn:
	if e < 1 {
		aS = aO
		goto g
	}
	bT = aO
	bU = aa
	dO = e
co:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if eN != eO {
		goto cp
	}
	dP = 1
	dQ = dO + -1
	if dQ == 0 {
		aS = aO
		goto g
	}
	bT = bT + dP
	bU = bU + dP
	dO = dQ
	goto co
cj:
	dL = 1
	dM = -1
	dN = dJ + dM
	if e != dN {
		bR = bR + dL
		bS = bS + dL
		dJ = dN
		aP = aP + dM
		goto ci
	}
	goto cn
ck:
	dK = L + Y
	goto cl
cp:
	bV = L + bP
	goto cm
ce:
	dS = -1
	aQ = H
E:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eQ&63))))
	aR = aQ + dT
	if dT != 0 {
		goto cq
	}
	dU = 17
cr:
	switch dU {
	case 0:
		aQ = aR
		goto E
	default:
		q = dS
		goto c
	case 17:
		goto cs
	}
cg:
	bY = base.B2i32(uint32(p) <= uint32(bX))
	goto ch
F:
	q = dS
	goto c
cs:
	dV = aR + bQ + 1
	bZ = dV
	b0 = aa
	dW = e
ct:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if eR != eS {
		goto cu
	}
	dX = 1
	dY = dW + -1
	if dY == 0 {
		aS = dV
		goto g
	}
	bZ = bZ + dX
	b0 = b0 + dX
	dW = dY
	goto ct
cq:
	dU = base.B2i32(uint32(p) <= uint32(aR))
	goto cr
cu:
	dZ = aR + bP
	if uint32(dZ) < uint32(p) {
		aQ = dZ
		goto E
	}
	goto F
	goto F
}
func Fn731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, i, ak, al, e, am, an, ao, j, ap, C, D, E, F, aq, q int32
	var r, G, ar, k, H, I, as, J, l, K, L, N, at, O, au, P int32
	var s, Q, n, o, av, R, aw, ax, ay, S, t, u, T, U, V, v int32
	var W, az, X, w, x, y, z, Y, aA, aB, aC, aD, aE, aF, f, aG int32
	var aH, aI, Z, aJ, aK, A, d, aL, aM, aa, c, p, aN, aO, aP, aQ int32
	var g, ab, aR, ac, ad, ae, h, af, ag, ah, B, ai, aS, aT, b int32
	_, _, _ = ay, aC, aJ
	aj = m.G0
	i = aj - 32
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto f
	}
	ak = Fn4626(m, 16784488, l2, 1, 2)
	a = m.M
	if ak != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = i + 32
	return b
f:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn509(m, al)
	a = m.M
	if e == 0 {
		goto l
	}
	if e != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
	a = m.M
g:
	J = -1
n:
	l = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	if l != -1 {
		s = l
		goto j
	}
l:
	N = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if O == N {
		P = N
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = au
o:
	if P == 0 {
		goto p
	}
	b = 0
	goto a
j:
	if l2 < 2 {
		A = 32
		goto b
	}
	Q = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	o = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if av&8 == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if R == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = Fn4454(m, ax, 16916860, i+16)
	a = m.M
	b = aw
	goto a
m:
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&1 == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ao, 16928100)
		a = m.M
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(j)) {
		ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
		l = ap * (1 - j&3)
		goto h
	}
	C = 3
	D = int32(uint32(j) >> (uint(C) % 32))
	E = j & C
	F = D<<2 + e
	aq = *(*int32)(unsafe.Add(a, uint32(F+8)))
	q = aq
	r = F + 4
	G = D + -1
s:
	if 3 < uint32(q) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	k = ar | q<<30
	H = G + -1
	if 0 < H {
		q = k
		r = r + -4
		G = H
		goto s
	}
	if k < 0 {
		goto t
	}
	l = k * (1 - E)
	goto h
c:
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, as, 16800745)
	a = m.M
	goto g
t:
	if uint32(E) < 2 {
		goto c
	}
	I = -2147483648
	if k == I {
		J = I
		goto n
	}
	goto c
p:
	s = -1
	goto j
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d < s {
		goto u
	}
	if -1 < d {
		goto v
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aM, 16883941)
	a = m.M
	b = aL
	goto a
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	A = aK
	goto b
q:
	if o == 19573120 {
		z = n
		goto w
	}
	S = 19573120
	t = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if t != 0 {
		goto x
	}
	u = o
y:
	if u != S {
		goto z
	}
	x = 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 0 {
		goto A
	}
	z = y
w:
	Y = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if Y == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = Fn4454(m, aB, 16916262, i)
	a = m.M
	b = aA
	goto a
A:
	aF = m.G0
	f = aF - 16
	m.G0 = f
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	if y != 19619644 {
		goto C
	}
	Z = 16896318
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16983446
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(f))) = 16784488
	aJ = Fn4454(m, aG, 16823403, f)
	a = m.M
	m.G0 = f + 16
	b = 0
	goto a
d:
	x = w
	goto k
x:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if V < 1 {
		w = U
		goto d
	}
	v = t + 16
	W = V
E:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if az == S {
		goto F
	}
	X = W + -1
	if X == 0 {
		w = U
		goto d
	}
	v = v + 4
	W = X
	goto E
G:
	w = 0
	goto d
z:
	T = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if T != 0 {
		u = T
		goto y
	}
	goto G
F:
	x = 1
	goto k
B:
	aD = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	A = aE
	goto b
C:
	aH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	Z = aI
	goto D
u:
	aT = Fn709(m, l0, 0, s-d, base.I32_extend8_s(A))
	a = m.M
	b = aT
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn2328(m, 19573120)
	a = m.M
	if c == 0 {
		b = 0
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = p
	if -1 < d {
		goto H
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aO, 16883995)
	a = m.M
	h = aN
e:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = h
	if h != 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		b = p
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		b = p
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = p
	goto a
H:
	if d == 0 {
		h = 19690960
		goto e
	}
	if !(uint32(d) < 2147483631) {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aQ, 16905618)
		a = m.M
		h = aP
		goto e
	}
	g = Fn2589(m, d+17)
	a = m.M
	if g == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ab + 1
K:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d+16))) = uint8(aR)
	ad = g
L:
	ae = ad
M:
	h = ae
	goto e
J:
	ac = Fn4493(m)
	a = m.M
	if ac != 0 {
		ad = ac
		goto L
	}
	ae = 0
	goto M
I:
	ah = 16
	B = h + ah
	*(*int32)(unsafe.Add(a, uint32(c+20))) = B
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = B
	ai = 8
	aS = *(*int32)(unsafe.Add(a, uint32(h+ai)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aS
	*(*int32)(unsafe.Add(a, uint32(c+ai))) = d
	if d == 0 {
		b = c
		goto a
	}
	if aa == 0 {
		b = c
		goto a
	}
	if d == 0 {
		b = c
		goto a
	}
	base.MemoryCopy(m, B, aa, d)
	b = c
	goto a
}
func Fn748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aj, i, ak, al, e, am, an, ao, j, ap, C, D, E, F, aq, q int32
	var r, G, ar, k, H, I, as, J, l, K, L, N, at, O, au, P int32
	var s, Q, n, o, av, R, aw, ax, ay, S, t, u, T, U, V, v int32
	var W, az, X, w, x, y, z, Y, aA, aB, aC, aD, aE, aF, f, aG int32
	var aH, aI, Z, aJ, aK, A, d, aL, aM, aa, c, p, aN, aO, aP, aQ int32
	var g, ab, aR, ac, ad, ae, h, af, ag, ah, B, ai, aS, aT, b int32
	_, _, _ = ay, aC, aJ
	aj = m.G0
	i = aj - 32
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto f
	}
	ak = Fn4626(m, 16784482, l2, 1, 2)
	a = m.M
	if ak != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = i + 32
	return b
f:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = Fn509(m, al)
	a = m.M
	if e == 0 {
		goto l
	}
	if e != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
	a = m.M
g:
	J = -1
n:
	l = J
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	if l != -1 {
		s = l
		goto j
	}
l:
	N = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if O == N {
		P = N
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = au
o:
	if P == 0 {
		goto p
	}
	b = 0
	goto a
j:
	if l2 < 2 {
		A = 32
		goto b
	}
	Q = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1+Q)))
	o = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if av&8 == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if R == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = R
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = Fn4454(m, ax, 16916772, i+16)
	a = m.M
	b = aw
	goto a
m:
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&1 == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ao, 16928100)
		a = m.M
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(j)) {
		ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
		l = ap * (1 - j&3)
		goto h
	}
	C = 3
	D = int32(uint32(j) >> (uint(C) % 32))
	E = j & C
	F = D<<2 + e
	aq = *(*int32)(unsafe.Add(a, uint32(F+8)))
	q = aq
	r = F + 4
	G = D + -1
s:
	if 3 < uint32(q) {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	k = ar | q<<30
	H = G + -1
	if 0 < H {
		q = k
		r = r + -4
		G = H
		goto s
	}
	if k < 0 {
		goto t
	}
	l = k * (1 - E)
	goto h
c:
	as = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, as, 16800745)
	a = m.M
	goto g
t:
	if uint32(E) < 2 {
		goto c
	}
	I = -2147483648
	if k == I {
		J = I
		goto n
	}
	goto c
p:
	s = -1
	goto j
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d < s {
		goto u
	}
	if -1 < d {
		goto v
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aM, 16883941)
	a = m.M
	b = aL
	goto a
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	A = aK
	goto b
q:
	if o == 19573120 {
		z = n
		goto w
	}
	S = 19573120
	t = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if t != 0 {
		goto x
	}
	u = o
y:
	if u != S {
		goto z
	}
	x = 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 0 {
		goto A
	}
	z = y
w:
	Y = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if Y == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = Fn4454(m, aB, 16916170, i)
	a = m.M
	b = aA
	goto a
A:
	aF = m.G0
	f = aF - 16
	m.G0 = f
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	if y != 19619644 {
		goto C
	}
	Z = 16896318
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16983446
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(f))) = 16784482
	aJ = Fn4454(m, aG, 16823403, f)
	a = m.M
	m.G0 = f + 16
	b = 0
	goto a
d:
	x = w
	goto k
x:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if V < 1 {
		w = U
		goto d
	}
	v = t + 16
	W = V
E:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if az == S {
		goto F
	}
	X = W + -1
	if X == 0 {
		w = U
		goto d
	}
	v = v + 4
	W = X
	goto E
G:
	w = 0
	goto d
z:
	T = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if T != 0 {
		u = T
		goto y
	}
	goto G
F:
	x = 1
	goto k
B:
	aD = *(*int32)(unsafe.Add(a, uint32(z+20)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	A = aE
	goto b
C:
	aH = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	Z = aI
	goto D
u:
	aT = Fn709(m, l0, s-d, 0, base.I32_extend8_s(A))
	a = m.M
	b = aT
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn2328(m, 19573120)
	a = m.M
	if c == 0 {
		b = 0
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = p
	if -1 < d {
		goto H
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aO, 16883995)
	a = m.M
	h = aN
e:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = h
	if h != 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		b = p
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		b = p
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = p
	goto a
H:
	if d == 0 {
		h = 19690960
		goto e
	}
	if !(uint32(d) < 2147483631) {
		aP = 0
		aQ = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aQ, 16905618)
		a = m.M
		h = aP
		goto e
	}
	g = Fn2589(m, d+17)
	a = m.M
	if g == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ab + 1
K:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d+16))) = uint8(aR)
	ad = g
L:
	ae = ad
M:
	h = ae
	goto e
J:
	ac = Fn4493(m)
	a = m.M
	if ac != 0 {
		ad = ac
		goto L
	}
	ae = 0
	goto M
I:
	ah = 16
	B = h + ah
	*(*int32)(unsafe.Add(a, uint32(c+20))) = B
	*(*int32)(unsafe.Add(a, uint32(c+ah))) = B
	ai = 8
	aS = *(*int32)(unsafe.Add(a, uint32(h+ai)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aS
	*(*int32)(unsafe.Add(a, uint32(c+ai))) = d
	if d == 0 {
		b = c
		goto a
	}
	if aa == 0 {
		b = c
		goto a
	}
	if d == 0 {
		b = c
		goto a
	}
	base.MemoryCopy(m, B, aa, d)
	b = c
	goto a
}
func Fn764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b1, d1, b, b2, N, r, ad, b3, aV, ae, b4, b5, b6, b7, b8, b9 int32
	var af, ca, aW, cb, aX, cc, cd, ce, cf, cg, ch, aY, O, f, s, aZ int32
	var d2, ci, d3, cj, j, w, ck, d4, d5, cl, cm, d6, cn, co, cp, ag int32
	var ah, P, cq, cr, cs, a0, ct, g, Q, c, cu, a1, R, k, t, x int32
	var y, S, d7, a2, cv, a3, cw, z, d8, ai, a4, cx, T, aj, ak, a5 int32
	var a6, A, d9, ea, cy, cz, al, eb, ec, cA, a7, ed, am, cB, cC, cD int32
	var a8, a9, ba, cE, an, ee, cF, B, cG, ao, bb, bc, cH, ap, ef, eg int32
	var cI, cJ, cK, cL, bd, be, cM, eh, ei, cN, cO, bf, bg, ej, cP, bh int32
	var bi, cQ, aq, ek, cR, ar, cS, cT, bj, bk, cU, el, em, cV, cW, cX int32
	var l, as, at, cY, cZ, h, U, d, c0, bl, V, n, u, C, D, W int32
	var en, bm, c1, bn, c2, E, eo, au, bo, c3, X, av, aw, bp, bq, F int32
	var ep, eq, c4, c5, ax, er, es, c6, br, et, ay, c7, c8, c9, bs, bt int32
	var bu, da, az, eu, db, G, dc, aA, bv, bw, dd, aB, ev, ew, de, df int32
	var dg, dh, bx, by, di, ex, ey, dj, dk, bz, bA, ez, dl, bB, bC, dm int32
	var aC, eA, dn, aD, do, dp, bD, bE, dq, eB, eC, dr, ds, dt, o, aE int32
	var aF, aG, du, dv, bF, bG, aH, i, Y, e, dw, bH, Z, p, v, H int32
	var I, aa, eD, bI, dx, bJ, dy, J, eE, aI, bK, dz, ab, aJ, aK, bL int32
	var bM, K, eF, eG, dA, dB, aL, eH, eI, dC, bN, eJ, aM, dD, dE, dF int32
	var bO, bP, bQ, dG, aN, eK, dH, L, dI, aO, bR, bS, dJ, aP, eL, eM int32
	var dK, dL, dM, dN, bT, bU, dO, eN, eO, dP, dQ, bV, bW, eP, dR, bX int32
	var bY, dS, aQ, eQ, dT, aR, dU, dV, bZ, b0, dW, eR, eS, dX, dY, dZ int32
	var q, aS, aT, d0, aU, ac int32
	b1 = 0
	d1 = m.G0
	b = d1 - 96
	m.G0 = b
	b2 = -2
	N = l1 - l3
	r = l3 + -1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2+r))))
	b3 = ad & 255
	aV = l3 + b2
	ae = b1
	b4 = b1
	b5 = r
G:
	b6 = l2 + ae
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if b7 == b3 {
		goto H
	}
	b8 = b5
I:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+1))))
	if b9 == b3 {
		goto J
	}
	af = b8
K:
	ca = 1
	aW = int32(int64(ca<<(uint(b9)%32)) | int64(int32(int64(ca<<(uint(b7)%32))|int64(b4))))
	cb = aV + -2
	aX = ae + 2
	if r&b2 != aX {
		aV = cb
		ae = aX
		b4 = aW
		b5 = af
		goto G
	}
	if r&1 == 0 {
		ce = aW
		cf = af
		goto L
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aX))))
	if cc == ad&255 {
		goto M
	}
	cd = af
N:
	ce = int32(int64(int32(1)<<(uint(cc)%32)) | int64(aW))
	cf = cd
L:
	cg = 0
	if N < cg {
		cr = cg
		goto O
	}
	ch = int32(int64(ce) | int64(int32(1)<<(uint(ad)%32)))
	aY = 0
	O = aY
	f = aY
	s = aY
P:
	aZ = l0 + r + f
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if d2 == ad&255 {
		goto Q
	}
	if N <= f {
		ag = O
		ah = f
		P = s
		goto h
	}
	ci = 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+ci))))
	if int32(uint32(ch)>>(uint(d3)%32))&ci != 0 {
		goto R
	}
	cj = l3
S:
	ag = O
	ah = cj + f
	P = s
h:
	cq = ah + 1
	if cq <= N {
		O = ag
		f = cq
		s = P
		goto P
	}
	cr = P
O:
	if l5 != 0 {
		goto T
	}
	cs = cr
U:
	ac = cs
d:
	m.G0 = b + 96
	return ac
H:
	b8 = aV
	goto I
J:
	af = r + (ae ^ -2)
	goto K
M:
	cd = cb
	goto N
V:
	a0 = l1 - f
	if l5 == 0 {
		goto W
	}
	ct = b + 8
	Fn765(m, l2, l3, ct)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cu = Q + c
	if g < cu {
		goto X
	}
	a1 = cu
Y:
	R = b + 32
	k = j + a0
	t = -1
	x = j + g + t
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(ct)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if d7 == 0 {
		goto Z
	}
	if uint32(k) <= uint32(x) {
		l = t
		goto a
	}
	a2 = g - y
	if a2 < c {
		goto aa
	}
	cv = a2
ab:
	a3 = 1
	cw = cv - c + a3
	z = x
j:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R+d8&63))))
	a4 = z + ai
	if ai != 0 {
		goto ac
	}
	cx = 5
ad:
	switch cx {
	case 0:
		z = a4
		goto j
	default:
		l = t
	case 5:
		goto ae
	}
a:
	at = l
k:
	if at == -1 {
		goto af
	}
	cY = at + f
ag:
	ac = cY
	goto d
Q:
	j = l0 + f
	w = 1
ah:
	ck = -1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+w+ck))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+w+ck))))
	if d4 == d5 {
		goto ai
	}
	if l3 == w {
		goto l
	}
	cl = O + w
	if cl <= int32(uint32(l3)>>2) {
		goto aj
	}
	if 2000 < N-f {
		goto V
	}
aj:
	if N <= f {
		goto ak
	}
	cm = 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+cm))))
	if int32(uint32(ch)>>(uint(d6)%32))&cm == 0 {
		cn = l3
		goto al
	}
ak:
	cn = cf
al:
	ag = cl
	ah = cn + f
	P = s
	goto h
R:
	cj = 0
	goto S
l:
	if l5 != 0 {
		ac = f
		goto d
	}
	cp = s + 1
	if cp != l4 {
		goto am
	}
	ac = l4
	goto d
ai:
	co = w + 1
	if l3 != co {
		w = co
		goto ah
	}
	goto l
am:
	ag = O
	ah = f + r
	P = cp
	goto h
T:
	cs = -1
	goto U
W:
	cZ = b + 8
	Fn765(m, l2, l3, cZ)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c0 = U + d
	if h < c0 {
		goto an
	}
	bl = c0
ao:
	V = b + 32
	n = j + a0
	u = -1
	C = j + h + u
	D = *(*int32)(unsafe.Add(a, uint32(b+20)))
	W = *(*int32)(unsafe.Add(a, uint32(cZ)))
	en = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if en == 0 {
		goto ap
	}
	if uint32(n) <= uint32(C) {
		o = u
		goto b
	}
	bm = h - D
	if bm < d {
		goto aq
	}
	c1 = bm
ar:
	bn = 1
	c2 = c1 - d + bn
	E = C
m:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(V+eo&63))))
	bo = E + au
	if au != 0 {
		goto as
	}
	c3 = 5
at:
	switch c3 {
	case 0:
		E = bo
		goto m
	default:
		o = u
	case 5:
		goto au
	}
b:
	aF = o
n:
	if aF != -1 {
		goto av
	}
	aU = 0
i:
	ac = aU + s
	goto d
X:
	a1 = g
	goto Y
o:
	at = aj + (0 - g) + 1 - j
	goto k
e:
	at = as - j
	goto k
Z:
	if uint32(k) <= uint32(x) {
		l = t
		goto a
	}
	if y < Q {
		goto aw
	}
	a9 = y
ax:
	ba = 0 - g
	if g <= c {
		goto ay
	}
	cE = -1
	an = x
p:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(R+ee&63))))
	B = an + cF
	if cF != 0 {
		goto az
	}
	cG = 17
aA:
	switch cG {
	case 0:
		an = B
		goto p
	default:
		l = cE
		goto a
	case 17:
		goto aB
	}
aa:
	cv = c
	goto ab
ae:
	T = 0
	aj = a4
	ak = z + (a3 - g) + ai
	a5 = z + (a3 - c) + ai
aC:
	if T < c {
		goto aD
	}
	a6 = T
aE:
	if g <= a6 {
		goto q
	}
	A = a6
aF:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
	if d9 != ea {
		goto aG
	}
	cy = A + 1
	if g == cy {
		goto q
	}
	A = cy
	goto aF
ac:
	cx = base.B2i32(uint32(k) <= uint32(a4))
	goto ad
r:
	if uint32(a8) < uint32(k) {
		z = a8
		goto j
	}
	l = t
	goto a
aH:
	a8 = cD
	goto r
q:
	if c <= T {
		goto o
	}
	al = T
aI:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(S+al))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al))))
	if eb != ec {
		goto aJ
	}
	cA = al + 1
	if c == cA {
		goto o
	}
	al = cA
	goto aI
aD:
	a6 = c
	goto aE
aG:
	if A < a1 {
		goto aK
	}
	cz = a5 + A
aL:
	a8 = cz
	goto r
aK:
	cz = aj + Q
	goto aL
aJ:
	a7 = aj + y
	if uint32(k) <= uint32(a7) {
		l = t
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R+ed&63))))
	if am < cw {
		goto aM
	}
	cB = am
aN:
	if am != 0 {
		goto aO
	}
	cC = 0
aP:
	cD = a7 + cC
	if am == 0 {
		T = a2
		aj = cD
		ak = ak + y
		a5 = a5 + y
		goto aC
	}
	goto aH
aM:
	cB = cw
	goto aN
aO:
	cC = cB
	goto aP
aw:
	a9 = Q
	goto ax
ay:
	if 0 < c {
		goto aQ
	}
	bg = x
aR:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(R+ej&63))))
	bh = bg + cP
	if cP != 0 {
		goto aS
	}
	bi = 17
aT:
	if bi == 0 {
		bg = bh
		goto aR
	}
	if bi != 17 {
		l = t
		goto a
	}
	as = bh + ba + 1
	goto e
aB:
	ao = B + ba + 1
	bb = ao
	bc = S
	cH = g
	ap = 0
aU:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bc+c))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bb+c))))
	if ef == eg {
		goto aV
	}
	if c-ap < a1 {
		goto aW
	}
	cI = B - ap + 1
aX:
	bf = cI
aY:
	if uint32(bf) < uint32(k) {
		an = bf
		goto p
	}
	l = cE
	goto a
az:
	cG = base.B2i32(uint32(k) <= uint32(B))
	goto aA
aZ:
	if c < 1 {
		as = ao
		goto e
	}
	bd = ao
	be = S
	cM = c
a0:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if eh != ei {
		goto a1
	}
	cN = 1
	cO = cM + -1
	if cO == 0 {
		as = ao
		goto e
	}
	bd = bd + cN
	be = be + cN
	cM = cO
	goto a0
aV:
	cJ = 1
	cK = -1
	cL = cH + cK
	if c != cL {
		bb = bb + cJ
		bc = bc + cJ
		cH = cL
		ap = ap + cK
		goto aU
	}
	goto aZ
aW:
	cI = B + Q
	goto aX
a1:
	bf = B + a9
	goto aY
aQ:
	cQ = -1
	aq = x
s:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(R+ek&63))))
	ar = aq + cR
	if cR != 0 {
		goto a2
	}
	cS = 17
a3:
	switch cS {
	case 0:
		aq = ar
		goto s
	default:
		l = cQ
		goto a
	case 17:
		goto a4
	}
aS:
	bi = base.B2i32(uint32(k) <= uint32(bh))
	goto aT
a5:
	l = cQ
	goto a
a4:
	cT = ar + ba + 1
	bj = cT
	bk = S
	cU = c
a6:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if el != em {
		goto a7
	}
	cV = 1
	cW = cU + -1
	if cW == 0 {
		as = cT
		goto e
	}
	bj = bj + cV
	bk = bk + cV
	cU = cW
	goto a6
a2:
	cS = base.B2i32(uint32(k) <= uint32(ar))
	goto a3
a7:
	cX = ar + a9
	if uint32(cX) < uint32(k) {
		aq = cX
		goto s
	}
	goto a5
af:
	cY = -1
	goto ag
av:
	aG = l4 - s
	if aG == 1 {
		aU = aG
		goto i
	}
	du = aF
	dv = 0
	bF = 1
a8:
	bG = du + l3 + dv
	aH = j + bG
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dw = Y + e
	if i < dw {
		goto a9
	}
	bH = dw
ba:
	Z = b + 32
	p = aH + (a0 - bG)
	v = -1
	H = aH + i + v
	I = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	eD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if eD == 0 {
		goto bb
	}
	if uint32(p) <= uint32(H) {
		q = v
		goto c
	}
	bI = i - I
	if bI < e {
		goto bc
	}
	dx = bI
bd:
	bJ = 1
	dy = dx - e + bJ
	J = H
t:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eE&63))))
	bK = J + aI
	if aI != 0 {
		goto be
	}
	dz = 5
bf:
	switch dz {
	case 0:
		J = bK
		goto t
	default:
		q = v
	case 5:
		goto bg
	}
c:
	aT = q
u:
	if aT == -1 {
		goto bh
	}
	d0 = bF + 1
	if aG == d0 {
		aU = aG
		goto i
	}
	du = aT
	dv = bG
	bF = d0
	goto a8
an:
	bl = h
	goto ao
v:
	aF = av + (0 - h) + 1 - j
	goto n
f:
	aF = aE - j
	goto n
ap:
	if uint32(n) <= uint32(C) {
		o = u
		goto b
	}
	if D < U {
		goto bi
	}
	bt = D
bj:
	bu = 0 - h
	if h <= d {
		goto bk
	}
	da = -1
	az = C
w:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(V+eu&63))))
	G = az + db
	if db != 0 {
		goto bl
	}
	dc = 17
bm:
	switch dc {
	case 0:
		az = G
		goto w
	default:
		o = da
		goto b
	case 17:
		goto bn
	}
aq:
	c1 = d
	goto ar
au:
	X = 0
	av = bo
	aw = E + (bn - h) + au
	bp = E + (bn - d) + au
bo:
	if X < d {
		goto bp
	}
	bq = X
bq:
	if h <= bq {
		goto x
	}
	F = bq
br:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(W+F))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aw+F))))
	if ep != eq {
		goto bs
	}
	c4 = F + 1
	if h == c4 {
		goto x
	}
	F = c4
	goto br
as:
	c3 = base.B2i32(uint32(n) <= uint32(bo))
	goto at
y:
	if uint32(bs) < uint32(n) {
		E = bs
		goto m
	}
	o = u
	goto b
bt:
	bs = c9
	goto y
x:
	if d <= X {
		goto v
	}
	ax = X
bu:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(W+ax))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aw+ax))))
	if er != es {
		goto bv
	}
	c6 = ax + 1
	if d == c6 {
		goto v
	}
	ax = c6
	goto bu
bp:
	bq = d
	goto bq
bs:
	if F < bl {
		goto bw
	}
	c5 = bp + F
bx:
	bs = c5
	goto y
bw:
	c5 = av + U
	goto bx
bv:
	br = av + D
	if uint32(n) <= uint32(br) {
		o = u
		goto b
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V+et&63))))
	if ay < c2 {
		goto by
	}
	c7 = ay
bz:
	if ay != 0 {
		goto bA
	}
	c8 = 0
bB:
	c9 = br + c8
	if ay == 0 {
		X = bm
		av = c9
		aw = aw + D
		bp = bp + D
		goto bo
	}
	goto bt
by:
	c7 = c2
	goto bz
bA:
	c8 = c7
	goto bB
bi:
	bt = U
	goto bj
bk:
	if 0 < d {
		goto bC
	}
	bA = C
bD:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(V+ez&63))))
	bB = bA + dl
	if dl != 0 {
		goto bE
	}
	bC = 17
bF:
	if bC == 0 {
		bA = bB
		goto bD
	}
	if bC != 17 {
		o = u
		goto b
	}
	aE = bB + bu + 1
	goto f
bn:
	aA = G + bu + 1
	bv = aA
	bw = W
	dd = h
	aB = 0
bG:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bw+d))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bv+d))))
	if ev == ew {
		goto bH
	}
	if d-aB < bl {
		goto bI
	}
	de = G - aB + 1
bJ:
	bz = de
bK:
	if uint32(bz) < uint32(n) {
		az = bz
		goto w
	}
	o = da
	goto b
bl:
	dc = base.B2i32(uint32(n) <= uint32(G))
	goto bm
bL:
	if d < 1 {
		aE = aA
		goto f
	}
	bx = aA
	by = W
	di = d
bM:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if ex != ey {
		goto bN
	}
	dj = 1
	dk = di + -1
	if dk == 0 {
		aE = aA
		goto f
	}
	bx = bx + dj
	by = by + dj
	di = dk
	goto bM
bH:
	df = 1
	dg = -1
	dh = dd + dg
	if d != dh {
		bv = bv + df
		bw = bw + df
		dd = dh
		aB = aB + dg
		goto bG
	}
	goto bL
bI:
	de = G + U
	goto bJ
bN:
	bz = G + bt
	goto bK
bC:
	dm = -1
	aC = C
z:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(V+eA&63))))
	aD = aC + dn
	if dn != 0 {
		goto bO
	}
	do = 17
bP:
	switch do {
	case 0:
		aC = aD
		goto z
	default:
		o = dm
		goto b
	case 17:
		goto bQ
	}
bE:
	bC = base.B2i32(uint32(n) <= uint32(bB))
	goto bF
bR:
	o = dm
	goto b
bQ:
	dp = aD + bu + 1
	bD = dp
	bE = W
	dq = d
bS:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if eB != eC {
		goto bT
	}
	dr = 1
	ds = dq + -1
	if ds == 0 {
		aE = dp
		goto f
	}
	bD = bD + dr
	bE = bE + dr
	dq = ds
	goto bS
bO:
	do = base.B2i32(uint32(n) <= uint32(aD))
	goto bP
bT:
	dt = aD + bt
	if uint32(dt) < uint32(n) {
		aC = dt
		goto z
	}
	goto bR
bh:
	aU = bF
	goto i
a9:
	bH = i
	goto ba
A:
	aT = aJ + (0 - i) + 1 - aH
	goto u
g:
	aT = aS - aH
	goto u
bb:
	if uint32(p) <= uint32(H) {
		q = v
		goto c
	}
	if I < Y {
		goto bU
	}
	bP = I
bV:
	bQ = 0 - i
	if i <= e {
		goto bW
	}
	dG = -1
	aN = H
B:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eK&63))))
	L = aN + dH
	if dH != 0 {
		goto bX
	}
	dI = 17
bY:
	switch dI {
	case 0:
		aN = L
		goto B
	default:
		q = dG
		goto c
	case 17:
		goto bZ
	}
bc:
	dx = e
	goto bd
bg:
	ab = 0
	aJ = bK
	aK = J + (bJ - i) + aI
	bL = J + (bJ - e) + aI
b0:
	if ab < e {
		goto b1
	}
	bM = ab
b2:
	if i <= bM {
		goto C
	}
	K = bM
b3:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aa+K))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aK+K))))
	if eF != eG {
		goto b4
	}
	dA = K + 1
	if i == dA {
		goto C
	}
	K = dA
	goto b3
be:
	dz = base.B2i32(uint32(p) <= uint32(bK))
	goto bf
D:
	if uint32(bO) < uint32(p) {
		J = bO
		goto t
	}
	q = v
	goto c
b5:
	bO = dF
	goto D
C:
	if e <= ab {
		goto A
	}
	aL = ab
b6:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aL))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL))))
	if eH != eI {
		goto b7
	}
	dC = aL + 1
	if e == dC {
		goto A
	}
	aL = dC
	goto b6
b1:
	bM = e
	goto b2
b4:
	if K < bH {
		goto b8
	}
	dB = bL + K
b9:
	bO = dB
	goto D
b8:
	dB = aJ + Y
	goto b9
b7:
	bN = aJ + I
	if uint32(p) <= uint32(bN) {
		q = v
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eJ&63))))
	if aM < dy {
		goto ca
	}
	dD = aM
cb:
	if aM != 0 {
		goto cc
	}
	dE = 0
cd:
	dF = bN + dE
	if aM == 0 {
		ab = bI
		aJ = dF
		aK = aK + I
		bL = bL + I
		goto b0
	}
	goto b5
ca:
	dD = dy
	goto cb
cc:
	dE = dD
	goto cd
bU:
	bP = Y
	goto bV
bW:
	if 0 < e {
		goto ce
	}
	bW = H
cf:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eP&63))))
	bX = bW + dR
	if dR != 0 {
		goto cg
	}
	bY = 17
ch:
	if bY == 0 {
		bW = bX
		goto cf
	}
	if bY != 17 {
		q = v
		goto c
	}
	aS = bX + bQ + 1
	goto g
bZ:
	aO = L + bQ + 1
	bR = aO
	bS = aa
	dJ = i
	aP = 0
ci:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bS+e))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bR+e))))
	if eL == eM {
		goto cj
	}
	if e-aP < bH {
		goto ck
	}
	dK = L - aP + 1
cl:
	bV = dK
cm:
	if uint32(bV) < uint32(p) {
		aN = bV
		goto B
	}
	q = dG
	goto c
bX:
	dI = base.B2i32(uint32(p) <= uint32(L))
	goto bY
cn:
	if e < 1 {
		aS = aO
		goto g
	}
	bT = aO
	bU = aa
	dO = e
co:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if eN != eO {
		goto cp
	}
	dP = 1
	dQ = dO + -1
	if dQ == 0 {
		aS = aO
		goto g
	}
	bT = bT + dP
	bU = bU + dP
	dO = dQ
	goto co
cj:
	dL = 1
	dM = -1
	dN = dJ + dM
	if e != dN {
		bR = bR + dL
		bS = bS + dL
		dJ = dN
		aP = aP + dM
		goto ci
	}
	goto cn
ck:
	dK = L + Y
	goto cl
cp:
	bV = L + bP
	goto cm
ce:
	dS = -1
	aQ = H
E:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eQ&63))))
	aR = aQ + dT
	if dT != 0 {
		goto cq
	}
	dU = 17
cr:
	switch dU {
	case 0:
		aQ = aR
		goto E
	default:
		q = dS
		goto c
	case 17:
		goto cs
	}
cg:
	bY = base.B2i32(uint32(p) <= uint32(bX))
	goto ch
F:
	q = dS
	goto c
cs:
	dV = aR + bQ + 1
	bZ = dV
	b0 = aa
	dW = e
ct:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if eR != eS {
		goto cu
	}
	dX = 1
	dY = dW + -1
	if dY == 0 {
		aS = dV
		goto g
	}
	bZ = bZ + dX
	b0 = b0 + dX
	dW = dY
	goto ct
cq:
	dU = base.B2i32(uint32(p) <= uint32(aR))
	goto cr
cu:
	dZ = aR + bP
	if uint32(dZ) < uint32(p) {
		aQ = dZ
		goto E
	}
	goto F
	goto F
}
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b1, d1, b, b2, N, r, ad, b3, aV, ae, b4, b5, b6, b7, b8, b9 int32
	var af, ca, aW, cb, aX, cc, cd, ce, cf, cg, ch, aY, O, f, s, aZ int32
	var d2, ci, d3, cj, j, w, ck, d4, d5, cl, cm, d6, cn, co, cp, ag int32
	var ah, P, cq, cr, cs, a0, ct, g, Q, c, cu, a1, R, k, t, x int32
	var y, S, d7, a2, cv, a3, cw, z, d8, ai, a4, cx, T, aj, ak, a5 int32
	var a6, A, d9, ea, cy, cz, al, eb, ec, cA, a7, ed, am, cB, cC, cD int32
	var a8, a9, ba, cE, an, ee, cF, B, cG, ao, bb, bc, cH, ap, ef, eg int32
	var cI, cJ, cK, cL, bd, be, cM, eh, ei, cN, cO, bf, bg, ej, cP, bh int32
	var bi, cQ, aq, ek, cR, ar, cS, cT, bj, bk, cU, el, em, cV, cW, cX int32
	var l, as, at, cY, cZ, h, U, d, c0, bl, V, n, u, C, D, W int32
	var en, bm, c1, bn, c2, E, eo, au, bo, c3, X, av, aw, bp, bq, F int32
	var ep, eq, c4, c5, ax, er, es, c6, br, et, ay, c7, c8, c9, bs, bt int32
	var bu, da, az, eu, db, G, dc, aA, bv, bw, dd, aB, ev, ew, de, df int32
	var dg, dh, bx, by, di, ex, ey, dj, dk, bz, bA, ez, dl, bB, bC, dm int32
	var aC, eA, dn, aD, do, dp, bD, bE, dq, eB, eC, dr, ds, dt, o, aE int32
	var aF, aG, du, dv, bF, bG, aH, i, Y, e, dw, bH, Z, p, v, H int32
	var I, aa, eD, bI, dx, bJ, dy, J, eE, aI, bK, dz, ab, aJ, aK, bL int32
	var bM, K, eF, eG, dA, dB, aL, eH, eI, dC, bN, eJ, aM, dD, dE, dF int32
	var bO, bP, bQ, dG, aN, eK, dH, L, dI, aO, bR, bS, dJ, aP, eL, eM int32
	var dK, dL, dM, dN, bT, bU, dO, eN, eO, dP, dQ, bV, bW, eP, dR, bX int32
	var bY, dS, aQ, eQ, dT, aR, dU, dV, bZ, b0, dW, eR, eS, dX, dY, dZ int32
	var q, aS, aT, d0, aU, ac int32
	b1 = 0
	d1 = m.G0
	b = d1 - 96
	m.G0 = b
	b2 = -2
	N = l1 - l3
	r = l3 + -1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2+r))))
	b3 = ad & 255
	aV = l3 + b2
	ae = b1
	b4 = b1
	b5 = r
G:
	b6 = l2 + ae
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if b7 == b3 {
		goto H
	}
	b8 = b5
I:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+1))))
	if b9 == b3 {
		goto J
	}
	af = b8
K:
	ca = 1
	aW = int32(int64(ca<<(uint(b9)%32)) | int64(int32(int64(ca<<(uint(b7)%32))|int64(b4))))
	cb = aV + -2
	aX = ae + 2
	if r&b2 != aX {
		aV = cb
		ae = aX
		b4 = aW
		b5 = af
		goto G
	}
	if r&1 == 0 {
		ce = aW
		cf = af
		goto L
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aX))))
	if cc == ad&255 {
		goto M
	}
	cd = af
N:
	ce = int32(int64(int32(1)<<(uint(cc)%32)) | int64(aW))
	cf = cd
L:
	cg = 0
	if N < cg {
		cr = cg
		goto O
	}
	ch = int32(int64(ce) | int64(int32(1)<<(uint(ad)%32)))
	aY = 0
	O = aY
	f = aY
	s = aY
P:
	aZ = l0 + r + f
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if d2 == ad&255 {
		goto Q
	}
	if N <= f {
		ag = O
		ah = f
		P = s
		goto h
	}
	ci = 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+ci))))
	if int32(uint32(ch)>>(uint(d3)%32))&ci != 0 {
		goto R
	}
	cj = l3
S:
	ag = O
	ah = cj + f
	P = s
h:
	cq = ah + 1
	if cq <= N {
		O = ag
		f = cq
		s = P
		goto P
	}
	cr = P
O:
	if l5 != 0 {
		goto T
	}
	cs = cr
U:
	ac = cs
d:
	m.G0 = b + 96
	return ac
H:
	b8 = aV
	goto I
J:
	af = r + (ae ^ -2)
	goto K
M:
	cd = cb
	goto N
V:
	a0 = l1 - f
	if l5 == 0 {
		goto W
	}
	ct = b + 8
	Fn830(m, l2, l3, ct)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cu = Q + c
	if g < cu {
		goto X
	}
	a1 = cu
Y:
	R = b + 32
	k = j + a0
	t = -1
	x = j + g + t
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(ct)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if d7 == 0 {
		goto Z
	}
	if uint32(k) <= uint32(x) {
		l = t
		goto a
	}
	a2 = g - y
	if a2 < c {
		goto aa
	}
	cv = a2
ab:
	a3 = 1
	cw = cv - c + a3
	z = x
j:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R+d8&63))))
	a4 = z + ai
	if ai != 0 {
		goto ac
	}
	cx = 5
ad:
	switch cx {
	case 0:
		z = a4
		goto j
	default:
		l = t
	case 5:
		goto ae
	}
a:
	at = l
k:
	if at == -1 {
		goto af
	}
	cY = at + f
ag:
	ac = cY
	goto d
Q:
	j = l0 + f
	w = 1
ah:
	ck = -1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+w+ck))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+w+ck))))
	if d4 == d5 {
		goto ai
	}
	if l3 == w {
		goto l
	}
	cl = O + w
	if cl <= int32(uint32(l3)>>2) {
		goto aj
	}
	if 2000 < N-f {
		goto V
	}
aj:
	if N <= f {
		goto ak
	}
	cm = 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+cm))))
	if int32(uint32(ch)>>(uint(d6)%32))&cm == 0 {
		cn = l3
		goto al
	}
ak:
	cn = cf
al:
	ag = cl
	ah = cn + f
	P = s
	goto h
R:
	cj = 0
	goto S
l:
	if l5 != 0 {
		ac = f
		goto d
	}
	cp = s + 1
	if cp != l4 {
		goto am
	}
	ac = l4
	goto d
ai:
	co = w + 1
	if l3 != co {
		w = co
		goto ah
	}
	goto l
am:
	ag = O
	ah = f + r
	P = cp
	goto h
T:
	cs = -1
	goto U
W:
	cZ = b + 8
	Fn830(m, l2, l3, cZ)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c0 = U + d
	if h < c0 {
		goto an
	}
	bl = c0
ao:
	V = b + 32
	n = j + a0
	u = -1
	C = j + h + u
	D = *(*int32)(unsafe.Add(a, uint32(b+20)))
	W = *(*int32)(unsafe.Add(a, uint32(cZ)))
	en = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if en == 0 {
		goto ap
	}
	if uint32(n) <= uint32(C) {
		o = u
		goto b
	}
	bm = h - D
	if bm < d {
		goto aq
	}
	c1 = bm
ar:
	bn = 1
	c2 = c1 - d + bn
	E = C
m:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(V+eo&63))))
	bo = E + au
	if au != 0 {
		goto as
	}
	c3 = 5
at:
	switch c3 {
	case 0:
		E = bo
		goto m
	default:
		o = u
	case 5:
		goto au
	}
b:
	aF = o
n:
	if aF != -1 {
		goto av
	}
	aU = 0
i:
	ac = aU + s
	goto d
X:
	a1 = g
	goto Y
o:
	at = aj + (0 - g) + 1 - j
	goto k
e:
	at = as - j
	goto k
Z:
	if uint32(k) <= uint32(x) {
		l = t
		goto a
	}
	if y < Q {
		goto aw
	}
	a9 = y
ax:
	ba = 0 - g
	if g <= c {
		goto ay
	}
	cE = -1
	an = x
p:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(R+ee&63))))
	B = an + cF
	if cF != 0 {
		goto az
	}
	cG = 17
aA:
	switch cG {
	case 0:
		an = B
		goto p
	default:
		l = cE
		goto a
	case 17:
		goto aB
	}
aa:
	cv = c
	goto ab
ae:
	T = 0
	aj = a4
	ak = z + (a3 - g) + ai
	a5 = z + (a3 - c) + ai
aC:
	if T < c {
		goto aD
	}
	a6 = T
aE:
	if g <= a6 {
		goto q
	}
	A = a6
aF:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
	if d9 != ea {
		goto aG
	}
	cy = A + 1
	if g == cy {
		goto q
	}
	A = cy
	goto aF
ac:
	cx = base.B2i32(uint32(k) <= uint32(a4))
	goto ad
r:
	if uint32(a8) < uint32(k) {
		z = a8
		goto j
	}
	l = t
	goto a
aH:
	a8 = cD
	goto r
q:
	if c <= T {
		goto o
	}
	al = T
aI:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(S+al))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al))))
	if eb != ec {
		goto aJ
	}
	cA = al + 1
	if c == cA {
		goto o
	}
	al = cA
	goto aI
aD:
	a6 = c
	goto aE
aG:
	if A < a1 {
		goto aK
	}
	cz = a5 + A
aL:
	a8 = cz
	goto r
aK:
	cz = aj + Q
	goto aL
aJ:
	a7 = aj + y
	if uint32(k) <= uint32(a7) {
		l = t
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R+ed&63))))
	if am < cw {
		goto aM
	}
	cB = am
aN:
	if am != 0 {
		goto aO
	}
	cC = 0
aP:
	cD = a7 + cC
	if am == 0 {
		T = a2
		aj = cD
		ak = ak + y
		a5 = a5 + y
		goto aC
	}
	goto aH
aM:
	cB = cw
	goto aN
aO:
	cC = cB
	goto aP
aw:
	a9 = Q
	goto ax
ay:
	if 0 < c {
		goto aQ
	}
	bg = x
aR:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(R+ej&63))))
	bh = bg + cP
	if cP != 0 {
		goto aS
	}
	bi = 17
aT:
	if bi == 0 {
		bg = bh
		goto aR
	}
	if bi != 17 {
		l = t
		goto a
	}
	as = bh + ba + 1
	goto e
aB:
	ao = B + ba + 1
	bb = ao
	bc = S
	cH = g
	ap = 0
aU:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bc+c))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bb+c))))
	if ef == eg {
		goto aV
	}
	if c-ap < a1 {
		goto aW
	}
	cI = B - ap + 1
aX:
	bf = cI
aY:
	if uint32(bf) < uint32(k) {
		an = bf
		goto p
	}
	l = cE
	goto a
az:
	cG = base.B2i32(uint32(k) <= uint32(B))
	goto aA
aZ:
	if c < 1 {
		as = ao
		goto e
	}
	bd = ao
	be = S
	cM = c
a0:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if eh != ei {
		goto a1
	}
	cN = 1
	cO = cM + -1
	if cO == 0 {
		as = ao
		goto e
	}
	bd = bd + cN
	be = be + cN
	cM = cO
	goto a0
aV:
	cJ = 1
	cK = -1
	cL = cH + cK
	if c != cL {
		bb = bb + cJ
		bc = bc + cJ
		cH = cL
		ap = ap + cK
		goto aU
	}
	goto aZ
aW:
	cI = B + Q
	goto aX
a1:
	bf = B + a9
	goto aY
aQ:
	cQ = -1
	aq = x
s:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(R+ek&63))))
	ar = aq + cR
	if cR != 0 {
		goto a2
	}
	cS = 17
a3:
	switch cS {
	case 0:
		aq = ar
		goto s
	default:
		l = cQ
		goto a
	case 17:
		goto a4
	}
aS:
	bi = base.B2i32(uint32(k) <= uint32(bh))
	goto aT
a5:
	l = cQ
	goto a
a4:
	cT = ar + ba + 1
	bj = cT
	bk = S
	cU = c
a6:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if el != em {
		goto a7
	}
	cV = 1
	cW = cU + -1
	if cW == 0 {
		as = cT
		goto e
	}
	bj = bj + cV
	bk = bk + cV
	cU = cW
	goto a6
a2:
	cS = base.B2i32(uint32(k) <= uint32(ar))
	goto a3
a7:
	cX = ar + a9
	if uint32(cX) < uint32(k) {
		aq = cX
		goto s
	}
	goto a5
af:
	cY = -1
	goto ag
av:
	aG = l4 - s
	if aG == 1 {
		aU = aG
		goto i
	}
	du = aF
	dv = 0
	bF = 1
a8:
	bG = du + l3 + dv
	aH = j + bG
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dw = Y + e
	if i < dw {
		goto a9
	}
	bH = dw
ba:
	Z = b + 32
	p = aH + (a0 - bG)
	v = -1
	H = aH + i + v
	I = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	eD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if eD == 0 {
		goto bb
	}
	if uint32(p) <= uint32(H) {
		q = v
		goto c
	}
	bI = i - I
	if bI < e {
		goto bc
	}
	dx = bI
bd:
	bJ = 1
	dy = dx - e + bJ
	J = H
t:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eE&63))))
	bK = J + aI
	if aI != 0 {
		goto be
	}
	dz = 5
bf:
	switch dz {
	case 0:
		J = bK
		goto t
	default:
		q = v
	case 5:
		goto bg
	}
c:
	aT = q
u:
	if aT == -1 {
		goto bh
	}
	d0 = bF + 1
	if aG == d0 {
		aU = aG
		goto i
	}
	du = aT
	dv = bG
	bF = d0
	goto a8
an:
	bl = h
	goto ao
v:
	aF = av + (0 - h) + 1 - j
	goto n
f:
	aF = aE - j
	goto n
ap:
	if uint32(n) <= uint32(C) {
		o = u
		goto b
	}
	if D < U {
		goto bi
	}
	bt = D
bj:
	bu = 0 - h
	if h <= d {
		goto bk
	}
	da = -1
	az = C
w:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(V+eu&63))))
	G = az + db
	if db != 0 {
		goto bl
	}
	dc = 17
bm:
	switch dc {
	case 0:
		az = G
		goto w
	default:
		o = da
		goto b
	case 17:
		goto bn
	}
aq:
	c1 = d
	goto ar
au:
	X = 0
	av = bo
	aw = E + (bn - h) + au
	bp = E + (bn - d) + au
bo:
	if X < d {
		goto bp
	}
	bq = X
bq:
	if h <= bq {
		goto x
	}
	F = bq
br:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(W+F))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aw+F))))
	if ep != eq {
		goto bs
	}
	c4 = F + 1
	if h == c4 {
		goto x
	}
	F = c4
	goto br
as:
	c3 = base.B2i32(uint32(n) <= uint32(bo))
	goto at
y:
	if uint32(bs) < uint32(n) {
		E = bs
		goto m
	}
	o = u
	goto b
bt:
	bs = c9
	goto y
x:
	if d <= X {
		goto v
	}
	ax = X
bu:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(W+ax))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aw+ax))))
	if er != es {
		goto bv
	}
	c6 = ax + 1
	if d == c6 {
		goto v
	}
	ax = c6
	goto bu
bp:
	bq = d
	goto bq
bs:
	if F < bl {
		goto bw
	}
	c5 = bp + F
bx:
	bs = c5
	goto y
bw:
	c5 = av + U
	goto bx
bv:
	br = av + D
	if uint32(n) <= uint32(br) {
		o = u
		goto b
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V+et&63))))
	if ay < c2 {
		goto by
	}
	c7 = ay
bz:
	if ay != 0 {
		goto bA
	}
	c8 = 0
bB:
	c9 = br + c8
	if ay == 0 {
		X = bm
		av = c9
		aw = aw + D
		bp = bp + D
		goto bo
	}
	goto bt
by:
	c7 = c2
	goto bz
bA:
	c8 = c7
	goto bB
bi:
	bt = U
	goto bj
bk:
	if 0 < d {
		goto bC
	}
	bA = C
bD:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(V+ez&63))))
	bB = bA + dl
	if dl != 0 {
		goto bE
	}
	bC = 17
bF:
	if bC == 0 {
		bA = bB
		goto bD
	}
	if bC != 17 {
		o = u
		goto b
	}
	aE = bB + bu + 1
	goto f
bn:
	aA = G + bu + 1
	bv = aA
	bw = W
	dd = h
	aB = 0
bG:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bw+d))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bv+d))))
	if ev == ew {
		goto bH
	}
	if d-aB < bl {
		goto bI
	}
	de = G - aB + 1
bJ:
	bz = de
bK:
	if uint32(bz) < uint32(n) {
		az = bz
		goto w
	}
	o = da
	goto b
bl:
	dc = base.B2i32(uint32(n) <= uint32(G))
	goto bm
bL:
	if d < 1 {
		aE = aA
		goto f
	}
	bx = aA
	by = W
	di = d
bM:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if ex != ey {
		goto bN
	}
	dj = 1
	dk = di + -1
	if dk == 0 {
		aE = aA
		goto f
	}
	bx = bx + dj
	by = by + dj
	di = dk
	goto bM
bH:
	df = 1
	dg = -1
	dh = dd + dg
	if d != dh {
		bv = bv + df
		bw = bw + df
		dd = dh
		aB = aB + dg
		goto bG
	}
	goto bL
bI:
	de = G + U
	goto bJ
bN:
	bz = G + bt
	goto bK
bC:
	dm = -1
	aC = C
z:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(V+eA&63))))
	aD = aC + dn
	if dn != 0 {
		goto bO
	}
	do = 17
bP:
	switch do {
	case 0:
		aC = aD
		goto z
	default:
		o = dm
		goto b
	case 17:
		goto bQ
	}
bE:
	bC = base.B2i32(uint32(n) <= uint32(bB))
	goto bF
bR:
	o = dm
	goto b
bQ:
	dp = aD + bu + 1
	bD = dp
	bE = W
	dq = d
bS:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if eB != eC {
		goto bT
	}
	dr = 1
	ds = dq + -1
	if ds == 0 {
		aE = dp
		goto f
	}
	bD = bD + dr
	bE = bE + dr
	dq = ds
	goto bS
bO:
	do = base.B2i32(uint32(n) <= uint32(aD))
	goto bP
bT:
	dt = aD + bt
	if uint32(dt) < uint32(n) {
		aC = dt
		goto z
	}
	goto bR
bh:
	aU = bF
	goto i
a9:
	bH = i
	goto ba
A:
	aT = aJ + (0 - i) + 1 - aH
	goto u
g:
	aT = aS - aH
	goto u
bb:
	if uint32(p) <= uint32(H) {
		q = v
		goto c
	}
	if I < Y {
		goto bU
	}
	bP = I
bV:
	bQ = 0 - i
	if i <= e {
		goto bW
	}
	dG = -1
	aN = H
B:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eK&63))))
	L = aN + dH
	if dH != 0 {
		goto bX
	}
	dI = 17
bY:
	switch dI {
	case 0:
		aN = L
		goto B
	default:
		q = dG
		goto c
	case 17:
		goto bZ
	}
bc:
	dx = e
	goto bd
bg:
	ab = 0
	aJ = bK
	aK = J + (bJ - i) + aI
	bL = J + (bJ - e) + aI
b0:
	if ab < e {
		goto b1
	}
	bM = ab
b2:
	if i <= bM {
		goto C
	}
	K = bM
b3:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aa+K))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aK+K))))
	if eF != eG {
		goto b4
	}
	dA = K + 1
	if i == dA {
		goto C
	}
	K = dA
	goto b3
be:
	dz = base.B2i32(uint32(p) <= uint32(bK))
	goto bf
D:
	if uint32(bO) < uint32(p) {
		J = bO
		goto t
	}
	q = v
	goto c
b5:
	bO = dF
	goto D
C:
	if e <= ab {
		goto A
	}
	aL = ab
b6:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aL))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL))))
	if eH != eI {
		goto b7
	}
	dC = aL + 1
	if e == dC {
		goto A
	}
	aL = dC
	goto b6
b1:
	bM = e
	goto b2
b4:
	if K < bH {
		goto b8
	}
	dB = bL + K
b9:
	bO = dB
	goto D
b8:
	dB = aJ + Y
	goto b9
b7:
	bN = aJ + I
	if uint32(p) <= uint32(bN) {
		q = v
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eJ&63))))
	if aM < dy {
		goto ca
	}
	dD = aM
cb:
	if aM != 0 {
		goto cc
	}
	dE = 0
cd:
	dF = bN + dE
	if aM == 0 {
		ab = bI
		aJ = dF
		aK = aK + I
		bL = bL + I
		goto b0
	}
	goto b5
ca:
	dD = dy
	goto cb
cc:
	dE = dD
	goto cd
bU:
	bP = Y
	goto bV
bW:
	if 0 < e {
		goto ce
	}
	bW = H
cf:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eP&63))))
	bX = bW + dR
	if dR != 0 {
		goto cg
	}
	bY = 17
ch:
	if bY == 0 {
		bW = bX
		goto cf
	}
	if bY != 17 {
		q = v
		goto c
	}
	aS = bX + bQ + 1
	goto g
bZ:
	aO = L + bQ + 1
	bR = aO
	bS = aa
	dJ = i
	aP = 0
ci:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bS+e))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bR+e))))
	if eL == eM {
		goto cj
	}
	if e-aP < bH {
		goto ck
	}
	dK = L - aP + 1
cl:
	bV = dK
cm:
	if uint32(bV) < uint32(p) {
		aN = bV
		goto B
	}
	q = dG
	goto c
bX:
	dI = base.B2i32(uint32(p) <= uint32(L))
	goto bY
cn:
	if e < 1 {
		aS = aO
		goto g
	}
	bT = aO
	bU = aa
	dO = e
co:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if eN != eO {
		goto cp
	}
	dP = 1
	dQ = dO + -1
	if dQ == 0 {
		aS = aO
		goto g
	}
	bT = bT + dP
	bU = bU + dP
	dO = dQ
	goto co
cj:
	dL = 1
	dM = -1
	dN = dJ + dM
	if e != dN {
		bR = bR + dL
		bS = bS + dL
		dJ = dN
		aP = aP + dM
		goto ci
	}
	goto cn
ck:
	dK = L + Y
	goto cl
cp:
	bV = L + bP
	goto cm
ce:
	dS = -1
	aQ = H
E:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eQ&63))))
	aR = aQ + dT
	if dT != 0 {
		goto cq
	}
	dU = 17
cr:
	switch dU {
	case 0:
		aQ = aR
		goto E
	default:
		q = dS
		goto c
	case 17:
		goto cs
	}
cg:
	bY = base.B2i32(uint32(p) <= uint32(bX))
	goto ch
F:
	q = dS
	goto c
cs:
	dV = aR + bQ + 1
	bZ = dV
	b0 = aa
	dW = e
ct:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if eR != eS {
		goto cu
	}
	dX = 1
	dY = dW + -1
	if dY == 0 {
		aS = dV
		goto g
	}
	bZ = bZ + dX
	b0 = b0 + dX
	dW = dY
	goto ct
cq:
	dU = base.B2i32(uint32(p) <= uint32(aR))
	goto cr
cu:
	dZ = aR + bP
	if uint32(dZ) < uint32(p) {
		aQ = dZ
		goto E
	}
	goto F
	goto F
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, i, az, aA, d, aB, aC, aD, q, aE, O, P, Q, R, aF, A int32
	var B, S, aG, r, T, U, aH, V, s, W, X, Y, aI, Z, aJ, aa int32
	var C, ab, t, u, aK, ac, aL, aM, aN, ad, D, E, ae, af, ag, F int32
	var ah, aO, ai, G, H, I, J, aj, aP, aQ, aR, aS, aT, aU, e, aV int32
	var aW, aX, ak, aY, aZ, K, b, a0, al, v, a1, a2, a3, a4, a5, f int32
	var am, a6, an, o, L, j, w, x, a7, a8, ao, y, a9, ba, bb, bc int32
	var bd, g, ap, be, aq, p, N, k, z, l, bf, bg, bh, bi, h, ar int32
	var bj, as, at, au, n, av, aw, ax, bk, c int32
	_, _, _, _ = aN, aR, aY, a7
	ay = m.G0
	i = ay - 32
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto j
	}
	az = Fn4626(m, 16784488, l2, 1, 2)
	a = m.M
	if az != 0 {
		goto j
	}
	c = 0
a:
	m.G0 = i + 32
	return c
j:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn509(m, aA)
	a = m.M
	if d == 0 {
		goto p
	}
	if d != 0 {
		goto q
	}
	Fn4503(m, 16937622, 714)
	a = m.M
k:
	V = -1
r:
	s = V
l:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto m
	}
	Fn2323(m, d)
	a = m.M
m:
	if s != -1 {
		C = s
		goto n
	}
p:
	Y = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aI+88)))
	if Z == Y {
		aa = Y
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aJ
s:
	if aa == 0 {
		goto t
	}
	c = 0
	goto a
n:
	if l2 < 2 {
		K = 32
		goto d
	}
	ab = 4
	t = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	u = *(*int32)(unsafe.Add(a, uint32(t+ab)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if aK&8 == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ac == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
	aN = Fn4454(m, aM, 16916860, i+16)
	a = m.M
	c = aL
	goto a
q:
	aB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&1 == 0 {
		aD = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aD, 16928100)
		a = m.M
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(q)) {
		aE = *(*int32)(unsafe.Add(a, uint32(d+12)))
		s = aE * (1 - q&3)
		goto l
	}
	O = 3
	P = int32(uint32(q) >> (uint(O) % 32))
	Q = q & O
	R = P<<2 + d
	aF = *(*int32)(unsafe.Add(a, uint32(R+8)))
	A = aF
	B = R + 4
	S = P + -1
w:
	if 3 < uint32(A) {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	r = aG | A<<30
	T = S + -1
	if 0 < T {
		A = r
		B = B + -4
		S = T
		goto w
	}
	if r < 0 {
		goto x
	}
	s = r * (1 - Q)
	goto l
e:
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aH, 16800745)
	a = m.M
	goto k
x:
	if uint32(Q) < 2 {
		goto e
	}
	U = -2147483648
	if r == U {
		V = U
		goto r
	}
	goto e
t:
	C = -1
	goto n
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b < C {
		goto y
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a0 != 19575216 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al <= 1073741823 {
		goto A
	}
	c = l0
	goto a
v:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+16))))
	K = aZ
	goto d
u:
	if u == 19573120 {
		J = t
		goto B
	}
	ad = 19573120
	D = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if D != 0 {
		goto C
	}
	E = u
D:
	if E != ad {
		goto E
	}
	H = 1
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 0 {
		goto F
	}
	J = I
B:
	aj = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aj == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = Fn4454(m, aQ, 16916262, i)
	a = m.M
	c = aP
	goto a
F:
	aU = m.G0
	e = aU - 16
	m.G0 = e
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	if I != 19619644 {
		goto H
	}
	ak = 16896318
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16983446
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(e))) = 16784488
	aY = Fn4454(m, aV, 16823403, e)
	a = m.M
	m.G0 = e + 16
	c = 0
	goto a
f:
	H = G
	goto o
C:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ag < 1 {
		G = af
		goto f
	}
	F = D + 16
	ah = ag
J:
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if aO == ad {
		goto K
	}
	ai = ah + -1
	if ai == 0 {
		G = af
		goto f
	}
	F = F + 4
	ah = ai
	goto J
L:
	G = 0
	goto f
E:
	ae = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if ae != 0 {
		E = ae
		goto D
	}
	goto L
K:
	H = 1
	goto o
G:
	aS = *(*int32)(unsafe.Add(a, uint32(J+20)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	K = aT
	goto d
H:
	aW = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	ak = aX
	goto I
y:
	w = 0
	x = C - b
	a7 = base.B2i32(w < x)
	if w < x {
		goto M
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a8 != 19575216 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao <= 1073741823 {
		goto O
	}
	c = l0
	goto a
z:
	v = l0 + 16
	if -1 < b {
		goto P
	}
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a2, 16883995)
	a = m.M
	j = a1
b:
	c = j
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = al + 1
	c = l0
	goto a
P:
	if v == 0 {
		goto Q
	}
	if b == 1 {
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		j = a3*24 + 19690980
		goto b
	}
Q:
	if b == 0 {
		j = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		a4 = 0
		a5 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, a5, 16905618)
		a = m.M
		j = a4
		goto b
	}
	f = Fn2589(m, b+17)
	a = m.M
	if f == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = am + 1
S:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b+16))) = uint8(a6)
	o = f
T:
	if v == 0 {
		L = o
		goto g
	}
	if b == 0 {
		L = o
		goto g
	}
	base.MemoryCopy(m, o+16, v, b)
	j = o
	goto b
g:
	j = L
	goto b
R:
	an = Fn4493(m)
	a = m.M
	if an != 0 {
		o = an
		goto T
	}
	L = 0
	goto g
M:
	if w < x {
		goto U
	}
	z = 0
V:
	l = z + b
	if -1 < l {
		goto W
	}
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bg, 16883995)
	a = m.M
	n = bf
h:
	if n == 0 {
		c = w
		goto a
	}
	av = n + 16
	aw = l0 + 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax == 0 {
		goto X
	}
	base.MemoryCopy(m, av, l0+16, ax)
X:
	if z == 0 {
		goto Y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aw)))
	base.MemoryFill(m, av+bk, K, z)
Y:
	c = n
	goto a
N:
	y = l0 + 16
	if -1 < b {
		goto Z
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ba, 16883995)
	a = m.M
	k = a9
c:
	c = k
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao + 1
	c = l0
	goto a
Z:
	if y == 0 {
		goto aa
	}
	if b == 1 {
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
		k = bb*24 + 19690980
		goto c
	}
aa:
	if b == 0 {
		k = 19690960
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bd, 16905618)
		a = m.M
		k = bc
		goto c
	}
	g = Fn2589(m, b+17)
	a = m.M
	if g == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ap + 1
ac:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b+16))) = uint8(be)
	p = g
ad:
	if y == 0 {
		N = p
		goto i
	}
	if b == 0 {
		N = p
		goto i
	}
	base.MemoryCopy(m, p+16, y, b)
	k = p
	goto c
i:
	k = N
	goto c
ab:
	aq = Fn4493(m)
	a = m.M
	if aq != 0 {
		p = aq
		goto ad
	}
	N = 0
	goto i
U:
	z = x
	goto V
W:
	if l == 0 {
		n = 19690960
		goto h
	}
	if !(uint32(l) < 2147483631) {
		bh = 0
		bi = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bi, 16905618)
		a = m.M
		n = bh
		goto h
	}
	h = Fn2589(m, l+17)
	a = m.M
	if h == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ar + 1
af:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = l
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(h+l+16))) = uint8(bj)
	at = h
ag:
	au = at
ah:
	n = au
	goto h
ae:
	as = Fn4493(m)
	a = m.M
	if as != 0 {
		at = as
		goto ag
	}
	au = 0
	goto ah
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, i, ay, az, d, aA, aB, aC, r, aD, O, P, Q, R, aE, A int32
	var B, S, aF, s, T, U, aG, V, t, W, X, Y, aH, Z, aI, aa int32
	var C, ab, u, v, aJ, ac, aK, aL, aM, ad, D, E, ae, af, ag, F int32
	var ah, aN, ai, G, H, I, J, aj, aO, aP, aQ, aR, aS, aT, e, aU int32
	var aV, aW, ak, aX, aY, K, b, aZ, al, w, a0, a1, a2, a3, a4, f int32
	var am, a5, an, o, L, j, x, y, a6, a7, ao, z, a8, a9, ba, bb int32
	var bc, g, ap, bd, aq, p, N, k, q, l, be, bf, bg, bh, h, ar int32
	var bi, as, at, au, n, av, aw, c int32
	_, _, _, _ = aM, aQ, aX, a6
	ax = m.G0
	i = ax - 32
	m.G0 = i
	if uint32(l2+-1) < 2 {
		goto j
	}
	ay = Fn4626(m, 16784482, l2, 1, 2)
	a = m.M
	if ay != 0 {
		goto j
	}
	c = 0
a:
	m.G0 = i + 32
	return c
j:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = Fn509(m, az)
	a = m.M
	if d == 0 {
		goto p
	}
	if d != 0 {
		goto q
	}
	Fn4503(m, 16937622, 714)
	a = m.M
k:
	V = -1
r:
	t = V
l:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto m
	}
	Fn2323(m, d)
	a = m.M
m:
	if t != -1 {
		C = t
		goto n
	}
p:
	Y = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if Z == Y {
		aa = Y
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aI
s:
	if aa == 0 {
		goto t
	}
	c = 0
	goto a
n:
	if l2 < 2 {
		K = 32
		goto d
	}
	ab = 4
	u = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	v = *(*int32)(unsafe.Add(a, uint32(u+ab)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if aJ&8 == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ac == 1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	aM = Fn4454(m, aL, 16916772, i+16)
	a = m.M
	c = aK
	goto a
q:
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&1 == 0 {
		aC = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, aC, 16928100)
		a = m.M
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if !(15 < uint32(r)) {
		aD = *(*int32)(unsafe.Add(a, uint32(d+12)))
		t = aD * (1 - r&3)
		goto l
	}
	O = 3
	P = int32(uint32(r) >> (uint(O) % 32))
	Q = r & O
	R = P<<2 + d
	aE = *(*int32)(unsafe.Add(a, uint32(R+8)))
	A = aE
	B = R + 4
	S = P + -1
w:
	if 3 < uint32(A) {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	s = aF | A<<30
	T = S + -1
	if 0 < T {
		A = s
		B = B + -4
		S = T
		goto w
	}
	if s < 0 {
		goto x
	}
	t = s * (1 - Q)
	goto l
e:
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aG, 16800745)
	a = m.M
	goto k
x:
	if uint32(Q) < 2 {
		goto e
	}
	U = -2147483648
	if s == U {
		V = U
		goto r
	}
	goto e
t:
	C = -1
	goto n
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b < C {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aZ != 19575216 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al <= 1073741823 {
		goto A
	}
	c = l0
	goto a
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u+16))))
	K = aY
	goto d
u:
	if v == 19573120 {
		J = u
		goto B
	}
	ad = 19573120
	D = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if D != 0 {
		goto C
	}
	E = v
D:
	if E != ad {
		goto E
	}
	H = 1
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 0 {
		goto F
	}
	J = I
B:
	aj = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aj == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[6]))
	aQ = Fn4454(m, aP, 16916170, i)
	a = m.M
	c = aO
	goto a
F:
	aT = m.G0
	e = aT - 16
	m.G0 = e
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	if I != 19619644 {
		goto H
	}
	ak = 16896318
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16983446
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(e))) = 16784482
	aX = Fn4454(m, aU, 16823403, e)
	a = m.M
	m.G0 = e + 16
	c = 0
	goto a
f:
	H = G
	goto o
C:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ag < 1 {
		G = af
		goto f
	}
	F = D + 16
	ah = ag
J:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if aN == ad {
		goto K
	}
	ai = ah + -1
	if ai == 0 {
		G = af
		goto f
	}
	F = F + 4
	ah = ai
	goto J
L:
	G = 0
	goto f
E:
	ae = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if ae != 0 {
		E = ae
		goto D
	}
	goto L
K:
	H = 1
	goto o
G:
	aR = *(*int32)(unsafe.Add(a, uint32(J+20)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	K = aS
	goto d
H:
	aV = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	ak = aW
	goto I
y:
	x = 0
	y = C - b
	a6 = base.B2i32(x < y)
	if x < y {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a7 != 19575216 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao <= 1073741823 {
		goto O
	}
	c = l0
	goto a
z:
	w = l0 + 16
	if -1 < b {
		goto P
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a1, 16883995)
	a = m.M
	j = a0
b:
	c = j
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = al + 1
	c = l0
	goto a
P:
	if w == 0 {
		goto Q
	}
	if b == 1 {
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		j = a2*24 + 19690980
		goto b
	}
Q:
	if b == 0 {
		j = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		a3 = 0
		a4 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, a4, 16905618)
		a = m.M
		j = a3
		goto b
	}
	f = Fn2589(m, b+17)
	a = m.M
	if f == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = am + 1
S:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b+16))) = uint8(a5)
	o = f
T:
	if w == 0 {
		L = o
		goto g
	}
	if b == 0 {
		L = o
		goto g
	}
	base.MemoryCopy(m, o+16, w, b)
	j = o
	goto b
g:
	j = L
	goto b
R:
	an = Fn4493(m)
	a = m.M
	if an != 0 {
		o = an
		goto T
	}
	L = 0
	goto g
M:
	if x < y {
		goto U
	}
	q = 0
V:
	l = q + b
	if -1 < l {
		goto W
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bf, 16883995)
	a = m.M
	n = be
h:
	if n == 0 {
		c = x
		goto a
	}
	av = n + 16
	if q == 0 {
		goto X
	}
	base.MemoryFill(m, av, K, q)
X:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aw == 0 {
		goto Y
	}
	base.MemoryCopy(m, av+q, l0+16, aw)
Y:
	c = n
	goto a
N:
	z = l0 + 16
	if -1 < b {
		goto Z
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a9, 16883995)
	a = m.M
	k = a8
c:
	c = k
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao + 1
	c = l0
	goto a
Z:
	if z == 0 {
		goto aa
	}
	if b == 1 {
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		k = ba*24 + 19690980
		goto c
	}
aa:
	if b == 0 {
		k = 19690960
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bb = 0
		bc = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bc, 16905618)
		a = m.M
		k = bb
		goto c
	}
	g = Fn2589(m, b+17)
	a = m.M
	if g == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19575216
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ap + 1
ac:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b+16))) = uint8(bd)
	p = g
ad:
	if z == 0 {
		N = p
		goto i
	}
	if b == 0 {
		N = p
		goto i
	}
	base.MemoryCopy(m, p+16, z, b)
	k = p
	goto c
i:
	k = N
	goto c
ab:
	aq = Fn4493(m)
	a = m.M
	if aq != 0 {
		p = aq
		goto ad
	}
	N = 0
	goto i
U:
	q = y
	goto V
W:
	if l == 0 {
		n = 19690960
		goto h
	}
	if !(uint32(l) < 2147483631) {
		bg = 0
		bh = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, bh, 16905618)
		a = m.M
		n = bg
		goto h
	}
	h = Fn2589(m, l+17)
	a = m.M
	if h == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ar + 1
af:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = l
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(h+l+16))) = uint8(bi)
	at = h
ag:
	au = at
ah:
	n = au
	goto h
ae:
	as = Fn4493(m)
	a = m.M
	if as != 0 {
		at = as
		goto ag
	}
	au = 0
	goto ah
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, K, aE, L, aF, n, N, O, aG, aH, t, u, P, aI, c int32
	var g, Q, aJ, i, aK, o, v, R, S, T, U, V, w, W, X, aL int32
	var Y, Z, aa, ab, x, y, ac, ad, ae, d, z, A, af, aM, aN, ag int32
	var ah, ai, aj, aO, aP, ak, aQ, B, j, aR, e, q, aS, C, al, aT int32
	var aU, aV, am, an, D, ao, aW, aX, h, ap, aY, aZ, aq, a0, k, r int32
	var a1, E, a2, a3, F, ar, s, as, at, p, au, av, a4, aw, ax, a5 int32
	var a6, G, ay, a7, H, f, a8, I, az, J, aA, aB, aC, a9, l int32
	_, _, _, _, _ = aJ, aT, aU, aW, aX
	aD = m.G0
	b = aD - 64
	m.G0 = b
	if l1 != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if K == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if aE == 0 {
		goto h
	}
	l = 0
c:
	m.G0 = b + 64
	return l
r:
	if l2 == 0 {
		goto s
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aG != 0 {
		goto t
	}
s:
	aH = Fn907(m, l0, l1)
	a = m.M
	l = aH
	goto c
h:
	L = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	n = Fn3310(m, 16896653)
	a = m.M
	if n == L {
		goto d
	}
	Fn4458(m, l0, aF, n)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	l = L
	goto c
t:
	t = b + 32
	u = b + 28
	P = 0
	aI = m.G0
	c = aI - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	g = Fn5126(m, l2, P)
	a = m.M
	if -1 < g {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	d = P
e:
	m.G0 = c + 16
	if d == 0 {
		l = 0
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z != 1 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	af = 4
	aM = *(*int32)(unsafe.Add(a, uint32(A+af)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM+87))))
	if aN&af == 0 {
		goto i
	}
	ag = A + 16
	ah = 8
	ai = *(*int32)(unsafe.Add(a, uint32(A+ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aj+85))))
	if aO&ah == 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	if ak != 0 {
		goto w
	}
v:
	aQ = Fn889(m, l0, l1, ag, ai&2147483647, 0)
	a = m.M
	f = aQ
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a8 < 1 {
		goto x
	}
	I = d
	az = 0
y:
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	if aB != 0 {
		goto j
	}
	Fn2323(m, J)
	a = m.M
j:
	aC = az + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aC < a9 {
		I = I + 4
		az = aC
		goto y
	}
x:
	if d == b+32 {
		l = f
		goto c
	}
	Fn2582(m, d)
	a = m.M
	l = f
	goto c
u:
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		d = t
		goto e
	}
	if g <= 5 {
		i = t
		goto k
	}
	Q = Fn2579(m, g<<2)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	aJ = Fn4493(m)
	a = m.M
l:
	d = 0
	goto e
k:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	o = 0
	v = i
z:
	R = Fn5127(m, c+8, c+4)
	a = m.M
	if R == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	S = o + 1
	if g != S {
		o = S
		v = v + 4
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U == 0 {
		goto m
	}
	V = U
	w = T + 1
B:
	W = V & 255
	X = W + -32
	if 26 < uint32(X) {
		goto C
	}
	if int32(1)<<(uint(X)%32)&67112961 != 0 {
		goto n
	}
C:
	if W == 9 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aL, 16800391)
	a = m.M
	aa = g
D:
	ab = aa
	x = i
E:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ad
	if ad != 0 {
		goto o
	}
	Fn2323(m, y)
	a = m.M
o:
	ae = ab + -1
	if ae != 0 {
		ab = ae
		x = x + 4
		goto E
	}
F:
	if i == t {
		goto l
	}
	Fn2582(m, i)
	a = m.M
	goto l
A:
	Z = 0
	Fn5133(m, c+8, c+4, Z, o^-1+g)
	a = m.M
	if o == Z {
		goto F
	}
	aa = o
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	d = i
	goto e
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Y != 0 {
		V = Y
		w = w + 1
		goto B
	}
	goto m
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ap+85))))
	if aY&8 == 0 {
		goto G
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1+aZ)))
	if aq != 0 {
		goto H
	}
G:
	a0 = Fn889(m, l0, l1, d, z&2147483647, 0)
	a = m.M
	f = a0
	goto a
w:
	B = 0
	j = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, ag, ai, B)
	a = m.M
	aR = m.G0
	e = aR - 64
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if j != 0 {
		goto I
	}
	if q == 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aS != 0 {
		h = 0
		goto b
	}
J:
	C = 0
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 == C {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	aT = Fn4459(m, l0, al, 16854222, e+16)
	a = m.M
	h = C
b:
	m.G0 = e + 64
	f = h
	goto a
I:
	if q == 0 {
		h = j
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aV == 0 {
		h = j
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto p
	}
	Fn2323(m, j)
	a = m.M
p:
	D = 0
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 == D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l1
	aW = Fn4489(m, l0, ao, 16794399, e+48)
	a = m.M
	h = D
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	aU = Fn4459(m, l0, al, 16854176, e)
	a = m.M
	h = C
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	aX = Fn4489(m, l0, ao, 16794356, e+32)
	a = m.M
	h = D
	goto b
H:
	k = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, z, 0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if k != 0 {
		goto M
	}
	if r == 0 {
		goto N
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if a1 != 0 {
		f = 0
		goto a
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	E = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = m.G0
	F = a3 - 16
	m.G0 = F
	ar = l0 + 88
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = b
	if s == E {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto f
	}
	Fn2323(m, s)
	a = m.M
f:
	p = Fn3324(m, 16854222, b)
	a = m.M
	if p == 0 {
		goto g
	}
	Fn4458(m, l0, a2, p)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto g
	}
	Fn2323(m, p)
	a = m.M
g:
	m.G0 = F + 16
	f = E
	goto a
M:
	if r == 0 {
		f = k
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if a4 == 0 {
		f = k
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto q
	}
	Fn2323(m, k)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	G = 16
	ay = b + G
	a7 = m.G0
	H = a7 - G
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ay
	Fn4490(m, l0, a6, 16794399, ay)
	a = m.M
	m.G0 = H + G
	f = a5
	goto a
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, b, l, s, t, R, S, u, T, c, U, o, g, V, W, X int32
	var Y, v, Z, aa, ab, ac, ad, ae, d, w, e, x, af, y, p, k int32
	var z, f, A, ag, B, q, n, C, ah, D, E, h, i, r, j, F int32
	var G, H, I, J, K, L, N, O, P int32
	Q = m.G0
	b = Q - 64
	m.G0 = b
	l = 19731580
	s = 0
	t = Fn9540(m, l1)
	a = m.M
	if -1 < t {
		goto k
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, S, 16876201)
	a = m.M
	c = R
l:
	if c == 0 {
		goto e
	}
	U = 0
	o = Fn9540(m, l0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if V == U {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	Y = Fn3308(m, l0, o, W, X, 0)
	a = m.M
	d = Y
f:
	if d == 0 {
		goto e
	}
	w = 8
	e = Fn2589(m, 25)
	a = m.M
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = x + 1
o:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = w
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e+24))) = uint8(af)
	p = e
p:
	base.MemoryCopy(m, p+16, int32(17062234), w)
	k = p
q:
	if k == 0 {
		D = d
		goto g
	}
	z = 2
	f = Fn2589(m, 19)
	a = m.M
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = A + 1
s:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = z
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(f+18))) = uint8(ag)
	q = f
t:
	base.MemoryCopy(m, q+16, int32(17062242), z)
	n = q
u:
	if n != 0 {
		goto v
	}
	h = k
	i = d
	r = s
	j = 0
h:
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, _consts[15])) = G
	if G != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	if c == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	if i == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	if h == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	if j == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto d
	}
	Fn2323(m, j)
	a = m.M
d:
	m.G0 = b + 64
	return r
g:
	E = 0
	h = E
	i = D
	r = s
	j = E
	goto h
e:
	D = 0
	goto g
k:
	u = 0
	T = Fn3308(m, l1, t, 1, u, u)
	a = m.M
	c = T
	goto l
m:
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if v != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
		aa = Fn3339(m, l0, o, v, Z)
		a = m.M
		d = aa
		goto f
	}
	ab = Fn5310(m, g)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(ab+76)))
	ad = Fn3358(m, ac)
	a = m.M
	ae = Fn3371(m, l0, o, ad, 0)
	a = m.M
	d = ae
	goto f
w:
	k = 0
	goto q
n:
	y = Fn4493(m)
	a = m.M
	if y != 0 {
		p = y
		goto p
	}
	goto w
v:
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	C = 19690960
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	ah = Fn983(m, b)
	a = m.M
	h = k
	i = d
	r = ah
	j = n
	goto h
j:
	n = 0
	goto u
r:
	B = Fn4493(m)
	a = m.M
	if B != 0 {
		q = B
		goto t
	}
	goto j
	goto j
}
func Fn990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, ai, k, aj, l, D, d, b, ak, E, F, n, o, G, H int32
	var I, p, J, K, L, e, al, N, am, O, an, P, f, q, g, ao int32
	var h, r, s, Q, R, i, S, c, t, T, u, U, V, W, X, v int32
	var Y, w, Z, aa, x, ab, ac, ad, j, ap, ae, y, af, ag, z, aq int32
	var A, ah, ar int32
	B = l1 + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C <= l0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = ai
f:
	if s <= l0 {
		goto g
	}
	Q = l1 + 16
	R = l1 + 12
	i = s
h:
	if 1 <= i {
		goto i
	}
	return -1
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	return ar
c:
	return ah
e:
	k = l1 + 16
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	D = l1 + 12
	d = C
	b = aj
j:
	if uint32(l) <= uint32(b) {
		ah = -1
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch int32(uint32(ak)>>3)&15 + -11 {
	case 0:
		e = 1
		goto a
	case 1:
		goto k
	case 2, 3:
		goto l
	default:
	}
	e = 0
a:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	N = al + e
	*(*int32)(unsafe.Add(a, uint32(D))) = N
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if uint32(am) < 248 {
		goto m
	}
	O = -1
n:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = O
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	P = 1
	f = b + P
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	q = an<<(uint(P)%32)&14 + d + 2
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	if uint32(l) <= uint32(f) {
		r = f
		goto d
	}
	g = f
o:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if ao <= -1 {
		r = g
		goto d
	}
	h = g + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	if uint32(h) < uint32(l) {
		g = h
		goto o
	}
	r = h
d:
	if q <= l0 {
		d = q
		b = r
		goto j
	}
	s = d
	goto f
k:
	e = 2
	goto a
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	F = E & 63
	if E&64 == 0 {
		p = F
		goto p
	}
	n = 6
	o = b + 2
	G = F
q:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	I = int32(int64(H&63<<(uint(n)%32)) | int64(G))
	if H&64 != 0 {
		n = n + 6
		o = o + 1
		G = I
		goto q
	}
	p = I
p:
	J = 1
	K = int32(uint32(p) >> (uint(J) % 32))
	if p&J != 0 {
		goto r
	}
	L = K
s:
	e = L
	goto a
r:
	L = 0 - K
	goto s
m:
	O = N
	goto n
t:
	ah = A
	goto c
i:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = S + 1
	t = S + -2
u:
	T = c + -2
	*(*int32)(unsafe.Add(a, uint32(Q))) = T
	u = -1
	U = c + u
	V = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if u < V {
		c = U
		t = t + u
		goto u
	}
	switch int32(uint32(V)>>3)&15 + -11 {
	case 0:
		j = -1
		goto b
	case 1:
		goto v
	case 2, 3:
		goto w
	default:
	}
	j = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = i
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	ae = ap + j
	*(*int32)(unsafe.Add(a, uint32(R))) = ae
	y = t
x:
	af = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ag = -1
	if ag < af {
		y = y + ag
		goto x
	}
	z = i - af<<1&14 + -2
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+-3))))
	if uint32(aq) < 248 {
		goto y
	}
	A = -1
z:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = A
	if l0 < z {
		i = z
		goto h
	}
	goto t
v:
	j = -2
	goto b
w:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	X = W & 63
	if W&64 == 0 {
		x = X
		goto A
	}
	v = c
	Y = X
	w = 6
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aa = int32(int64(Z&63<<(uint(w)%32)) | int64(Y))
	if Z&64 != 0 {
		v = v + 1
		Y = aa
		w = w + 6
		goto B
	}
	x = aa
A:
	ab = 1
	ac = int32(uint32(x) >> (uint(ab) % 32))
	if x&ab != 0 {
		goto C
	}
	ad = 0 - ac
D:
	j = ad
	goto b
C:
	ad = ac
	goto D
y:
	A = ae
	goto z
}
func Fn1021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, g, q, am, an, x, ao, ap, y, f, z, aq, ar, A, as, at int32
	var B, au, av, C, aw, ax, D, ay, az, E, F, aA, d, i, o, r int32
	var aB, aC, G, H, aD, aE, aF, aG, I, aH, aI, s, aJ, aK, aL, t int32
	var J, aM, K, j, p, u, aN, aO, L, N, aP, aQ, aR, aS, O, aT int32
	var aU, v, aV, aW, aX, w, P, aY, Q, R, aZ, a0, S, a1, k, a2 int32
	var e, a3, l, T, U, V, W, X, Y, Z, aa, a4, a5, ab, ac, a6 int32
	var a7, ad, ae, af, a8, a9, ag, ah, ba, bb, ai, h, aj, c, n, ak int32
	var b int32
	al = m.G0
	g = al - 16
	m.G0 = g
	q = 19620436
	if uint32(l2+-4) < 4294967294 {
		b = q
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if am != 19578504 {
		b = q
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if an != 19578504 {
		b = q
		goto a
	}
	x = 84
	ao = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	y = Fn2344(m, ao, ap, 2)
	a = m.M
	if y < 1 {
		h = y
		goto c
	}
	f = 3
	z = 28
	aq = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	if aq != ar {
		c = f
		goto b
	}
	A = 32
	as = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	if as != at {
		c = f
		goto b
	}
	B = 36
	au = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	av = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	if au != av {
		c = f
		goto b
	}
	C = 24
	aw = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	if aw != ax {
		c = f
		goto b
	}
	D = 44
	ay = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	az = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	if ay != az {
		c = f
		goto b
	}
	E = 8
	F = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	if F != aA {
		c = f
		goto b
	}
	if F < 1 {
		goto h
	}
	d = 0
i:
	i = g + 14
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0+d<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(o)
	r = o & 255
	if 232 < uint32(r) {
		goto j
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aB)
d:
	j = g + 12
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1+d<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	u = p & 255
	if 232 < uint32(u) {
		goto k
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aN)
e:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if R != aZ {
		c = f
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R&255)+uint32(_consts[17]))))
	S = d + a0 + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S < a1 {
		d = S
		goto i
	}
h:
	k = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn1022(m, a2)
	a = m.M
	if e == k {
		b = k
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	l = Fn1022(m, a3)
	a = m.M
	if l != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		b = k
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		b = k
		goto a
	}
	Fn2323(m, e)
	a = m.M
	b = k
a:
	m.G0 = g + 16
	return b
b:
	if l2 == c {
		goto m
	}
	n = 19571624
n:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		b = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	b = n
	goto a
c:
	aj = 0
	if h < aj {
		b = aj
		goto a
	}
	c = 3
	goto b
j:
	switch o&255 + -253 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		s = r
	}
q:
	if s != 237 {
		t = s
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+76)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK+d))))
	t = aL
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[18]))))
	if J != 0 {
		K = J
		goto s
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[16]))))
	K = aM
s:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(K)
	goto d
o:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	I = *(*int32)(unsafe.Add(a, uint32(aG+68)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(I+d*aH+1))))
	s = aI
	goto q
p:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	G = 8
	H = *(*int32)(unsafe.Add(a, uint32(aC+int32(uint32(o)>>(uint(G)%32))<<2+G)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H+17))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aF)
	goto d
k:
	switch p&255 + -253 {
	case 0:
		goto t
	case 1:
		goto u
	default:
		v = u
	}
v:
	if v != 237 {
		w = v
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+76)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+d))))
	w = aX
w:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[18]))))
	if P != 0 {
		Q = P
		goto x
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))))
	Q = aY
x:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Q)
	goto e
t:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+112)))
	O = *(*int32)(unsafe.Add(a, uint32(aS+68)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(O+d*aT+1))))
	v = aU
	goto v
u:
	aO = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	L = 8
	N = *(*int32)(unsafe.Add(a, uint32(aO+int32(uint32(p)>>(uint(L)%32))<<2+L)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(N+17))))
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aR)
	goto e
l:
	V = Fn2344(m, e, l, 2)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto g
	}
	Fn2323(m, l)
	a = m.M
g:
	if V < 1 {
		h = V
		goto c
	}
	aa = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ab = Fn2344(m, a4, a5, 2)
	a = m.M
	if ab < 1 {
		h = ab
		goto c
	}
	ac = 72
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+ac)))
	ad = Fn2344(m, a6, a7, 2)
	a = m.M
	if ad < 1 {
		h = ad
		goto c
	}
	ae = 2
	af = 92
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+af)))
	ag = Fn2344(m, a8, a9, ae)
	a = m.M
	if ag < 1 {
		h = ag
		goto c
	}
	ah = 20
	ba = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	ai = Fn2344(m, ba, bb, 2)
	a = m.M
	if 0 < ai {
		c = ae
		goto b
	}
	h = ai
	goto c
m:
	n = 19571608
	goto n
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, c, n, h, o, i, p, q, r, s, j, t, u, v, e float64
	var k, d, w, x, O, f, y, z, l, A, B, C, D, E, F, G float64
	var H, I, J, K float64
	var L, N int64
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(b, float64(0)) != 0 {
		goto g
	}
	g = b
h:
	c = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	n = base.F64_neg(c)
	if base.F64_lt(c, float64(0)) != 0 {
		goto i
	}
	h = c
j:
	if base.F64_ge(g, h) == 0 {
		goto k
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto l
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	*(*int32)(unsafe.Add(a, _consts[19])) = 18
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	return
m:
	F = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(base.F64_abs(F), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	G = float64(0)
o:
	H = base.F64_copysign(G, F)
	if base.F64_eq(w, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto p
	}
	I = float64(0)
q:
	J = base.F64_copysign(I, d)
	K = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(base.F64_add(base.F64_mul(H, b), base.F64_mul(J, n)), K)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_add(base.F64_mul(J, b), base.F64_mul(c, H)), K)
	return
a:
	return
b:
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = base.F64_abs(d)
	if base.F64_eq(w, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	x = base.F64_abs(b)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		f = x
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(base.F64_abs(O), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	f = x
c:
	y = math.Float64frombits(uint64(0x7ff0000000000000))
	z = base.F64_abs(c)
	if base.F64_ne(f, y)&base.F64_ne(z, y) != 0 {
		goto a
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l)<<1) {
		goto a
	}
	if base.F64_ne(f, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto s
	}
	A = float64(1)
t:
	B = base.F64_copysign(A, b)
	if base.F64_ne(z, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto u
	}
	C = float64(1)
v:
	D = base.F64_copysign(C, c)
	E = float64(0)
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_mul(base.F64_sub(base.F64_mul(l, B), base.F64_mul(d, D)), E)
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_add(base.F64_mul(d, B), base.F64_mul(D, l)), E)
	goto a
e:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = e
	if base.F64_eq(k, k) != 0 {
		goto a
	}
	if base.F64_eq(e, e) != 0 {
		goto a
	}
	goto b
l:
	s = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	j = base.F64_div(c, b)
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.F64_add(base.F64_mul(c, j), b)
	v = base.F64_div(base.F64_add(base.F64_mul(s, j), t), u)
	*(*float64)(unsafe.Add(a, uint32(l0))) = v
	e = base.F64_div(base.F64_sub(s, base.F64_mul(t, j)), u)
	k = v
	goto e
k:
	if base.F64_ge(h, g) == 0 {
		goto w
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.F64_div(b, c)
	p = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	q = base.F64_add(base.F64_mul(b, i), c)
	r = base.F64_div(base.F64_add(base.F64_mul(o, i), p), q)
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	e = base.F64_div(base.F64_sub(base.F64_mul(p, i), o), q)
	k = r
	goto e
g:
	g = base.F64_neg(b)
	goto h
i:
	h = n
	goto j
w:
	N = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	goto b
f:
	f = base.F64_abs(b)
	goto c
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto m
	}
	goto f
r:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto f
	}
	goto d
s:
	A = float64(0)
	goto t
u:
	C = float64(0)
	goto v
n:
	G = float64(1)
	goto o
p:
	I = float64(1)
	goto q
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aP, b, S, i, T, j, k, U, V, W, l, X, aQ, Y, n, o int32
	var p, Z, q, r, aa, ab, ac, s, ad, aR, ae, t, u, af, ag, aS int32
	var aT, v, aU, ah, ai, w, x, aV, f, aW, aX, g, y, aY, aZ, h int32
	var a0, aj, e, d, z, ak, al, am, A, B, an, ao, ap, C, aq, a1 int32
	var ar, D, E, F, as, G, H, at, au, av, I, aw, a2, ax, J, K int32
	var L, ay, N, O, az, aA, aB, P, aC, a3, aD, Q, R, aE, aF, aG int32
	var aH, a4, a5, aI, aJ, aK, aL, a6, aM, aN, c int32
	var a7, a8, a9, ba int64
	var bb, aO, bc, bd, be, bf, bg, bh, bi, bj, bk, bl float64
	aP = m.G0
	b = aP - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	S = 19620436
	if uint32(l2+-4) < 4294967294 {
		c = S
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19579228 {
		goto r
	}
	T = 19579228
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto s
	}
	k = i
t:
	if k != T {
		goto u
	}
	o = 1
h:
	if o == 0 {
		goto v
	}
r:
	a7 = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
i:
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if aW&1 == 0 {
		goto w
	}
	bc = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto x
	}
	if l2 != 2 {
		goto j
	}
y:
	aM = 19571624
	aN = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aN {
		c = aM
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aN + 1
	c = aM
a:
	m.G0 = b + 48
	return c
v:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 19603868 {
		goto z
	}
	Z = 19603868
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto A
	}
	r = p
B:
	if r != Z {
		goto C
	}
	u = 1
k:
	if u == 0 {
		goto D
	}
z:
	bb = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = bb
	goto i
b:
	o = n
	goto h
s:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if W < 1 {
		n = V
		goto b
	}
	l = j + 16
	X = W
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ == T {
		goto F
	}
	Y = X + -1
	if Y == 0 {
		n = V
		goto b
	}
	l = l + 4
	X = Y
	goto E
G:
	n = 0
	goto b
u:
	U = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if U != 0 {
		k = U
		goto t
	}
	goto G
F:
	o = 1
	goto h
D:
	af = b + 44
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	aS = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+87))))
	if aT&1 == 0 {
		goto H
	}
	aO = Fn1841(m, ag)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+24))) = aO
	v = 0
	if base.F64_ne(aO, float64(-1)) != 0 {
		x = v
		goto l
	}
	aU = Fn4469(m)
	a = m.M
	if aU != 0 {
		w = v
		goto c
	}
	x = v
l:
	if -1 < x {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = aV
	goto a
d:
	u = t
	goto k
A:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ac < 1 {
		t = ab
		goto d
	}
	s = q + 16
	ad = ac
I:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if aR == Z {
		goto J
	}
	ae = ad + -1
	if ae == 0 {
		t = ab
		goto d
	}
	s = s + 4
	ad = ae
	goto I
K:
	t = 0
	goto d
C:
	aa = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if aa != 0 {
		r = aa
		goto B
	}
	goto K
J:
	u = 1
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(af))) = w
	x = -1
	goto l
H:
	ah = 19620436
	ai = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < ai {
		w = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ai + 1
	w = ah
	goto c
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = a6
	goto a
j:
	aK = 19571608
	aL = *(*int32)(unsafe.Add(a, _consts[22]))
	if 1073741823 < aL {
		c = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = aL + 1
	c = aK
	goto a
w:
	if f == 19603868 {
		goto M
	}
	am = 19603868
	A = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if A != 0 {
		goto N
	}
	B = f
O:
	if B != am {
		goto P
	}
	E = 1
m:
	if E == 0 {
		goto Q
	}
M:
	be = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bf = Fn1450(m, l1)
	a = m.M
	bg = *(*float64)(unsafe.Add(a, uint32(b)+32))
	aJ = base.F64_eq(be, bf) & base.F64_eq(bg, float64(0))
R:
	if base.B2i32(l2 != 2) == aJ {
		goto y
	}
	goto j
x:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aX = 0
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	if y == aX {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = aZ + -1
	e = y
n:
	Fn2386(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = bd
	d = e
T:
	if d == 0 {
		c = 0
		goto a
	}
	z = Fn2341(m, d, l1, l2)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		c = z
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		c = z
		goto a
	}
	Fn2323(m, d)
	a = m.M
	c = z
	goto a
S:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		a0 = Fn4493(m)
		a = m.M
		d = a0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19603868
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < aj {
		e = h
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aj + 1
	e = h
	goto n
Q:
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if F == 19579228 {
		goto o
	}
	as = 19579228
	G = *(*int32)(unsafe.Add(a, uint32(F+172)))
	if G != 0 {
		goto U
	}
	H = F
V:
	if H != as {
		goto W
	}
	K = 1
p:
	if K == 0 {
		c = S
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if L == 19579228 {
		goto o
	}
	ay = 19579228
	N = *(*int32)(unsafe.Add(a, uint32(L+172)))
	if N != 0 {
		goto X
	}
	O = L
Y:
	if O != ay {
		goto Z
	}
	R = 1
q:
	if R == 0 {
		goto aa
	}
o:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ba
ab:
	bi = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bj = *(*float64)(unsafe.Add(a, uint32(b)+8))
	bk = *(*float64)(unsafe.Add(a, uint32(b)+32))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+16))
	aJ = base.F64_eq(bi, bj) & base.F64_eq(bk, bl)
	goto R
e:
	E = D
	goto m
N:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if ap < 1 {
		D = ao
		goto e
	}
	C = A + 16
	aq = ap
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a1 == am {
		goto ad
	}
	ar = aq + -1
	if ar == 0 {
		D = ao
		goto e
	}
	C = C + 4
	aq = ar
	goto ac
ae:
	D = 0
	goto e
P:
	an = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if an != 0 {
		B = an
		goto O
	}
	goto ae
ad:
	E = 1
	goto m
aa:
	aE = b + 40
	aF = b + 8
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if aH == 19603868 {
		goto af
	}
	a4 = Fn2866(m, aH, 19603868)
	a = m.M
	if a4 == 0 {
		goto ag
	}
af:
	bh = *(*float64)(unsafe.Add(a, uint32(aG+8)))
	*(*float64)(unsafe.Add(a, uint32(aF))) = bh
ah:
	aI = 0
ai:
	if aI < 0 {
		goto L
	}
	goto ab
f:
	K = J
	goto p
U:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if av < 1 {
		J = au
		goto f
	}
	I = G + 16
	aw = av
aj:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 == as {
		goto ak
	}
	ax = aw + -1
	if ax == 0 {
		J = au
		goto f
	}
	I = I + 4
	aw = ax
	goto aj
al:
	J = 0
	goto f
W:
	at = *(*int32)(unsafe.Add(a, uint32(H+128)))
	if at != 0 {
		H = at
		goto V
	}
	goto al
ak:
	K = 1
	goto p
g:
	R = Q
	goto q
X:
	aA = 0
	aB = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if aB < 1 {
		Q = aA
		goto g
	}
	P = N + 16
	aC = aB
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a3 == ay {
		goto an
	}
	aD = aC + -1
	if aD == 0 {
		Q = aA
		goto g
	}
	P = P + 4
	aC = aD
	goto am
ao:
	Q = 0
	goto g
Z:
	az = *(*int32)(unsafe.Add(a, uint32(O+128)))
	if az != 0 {
		O = az
		goto Y
	}
	goto ao
an:
	R = 1
	goto q
ag:
	a5 = Fn1451(m, aE, aF)
	a = m.M
	if 0 <= a5 {
		goto ah
	}
	aI = -1
	goto ai
}
func Fn1066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, g, J, l, u, au, K, v, av, aw, c, w, ax, ay, d, az int32
	var L, aA, x, aB, aC, aD, aE, aF, aG, N, aH, O, aI, P, y, aJ int32
	var aK, Q, aL, R, aM, S, aN, T, n, U, V, b, z, A, aO, aP int32
	var e, aQ, W, aR, B, aS, aT, aU, aV, aW, aX, X, aY, Y, aZ, Z int32
	var C, a0, a1, aa, a2, ab, a3, ac, a4, ad, o, ae, af, ag, a5, D int32
	var a6, E, ah, a7, ai, aj, h, ak, p, al, a8, am, F, a9, ba, an int32
	var G, bb, q, bc, bd, i int32
	var be, bf, H, r, f, ao, bg, bh, I, s, t, ap, aq, ar, as, j float64
	var k float64
	_, _, _, _, _, _ = aA, aD, aF, aR, aU, aW
	at = m.G0
	g = at - 16
	m.G0 = g
	J = l0 + -1
m:
	l = J + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[26]))))
	if au&8 != 0 {
		J = l
		goto m
	}
	if u != 40 {
		c = l
		goto n
	}
	K = l
o:
	v = K + 1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[26]))))
	if aw&8 != 0 {
		K = v
		goto o
	}
	c = v
n:
	w = g + 12
	ax = 0
	ay = m.G0
	d = ay - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, _consts[19])) = ax
	be = Fn5800(m, c, d+44)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if az != c {
		H = be
		goto p
	}
	bf = Fn5792(m, c, d+44)
	a = m.M
	H = bf
p:
	L = *(*int32)(unsafe.Add(a, _consts[19]))
	if L != 48 {
		goto q
	}
	aA = Fn4493(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = c
r:
	r = float64(-1)
f:
	if w == 0 {
		f = r
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	f = r
g:
	m.G0 = d + 48
	if base.F64_ne(f, float64(-1)) != 0 {
		goto a
	}
	N = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(aH+88)))
	if O == N {
		P = N
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = aI
s:
	if P == 0 {
		goto a
	}
	y = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if Q == y {
		R = y
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = aL
t:
	aM = Fn4470(m, R, aJ)
	a = m.M
	if aM == 0 {
		i = y
		goto c
	}
	S = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	T = aN + 88
	n = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	if n == S {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto a
	}
	Fn2323(m, n)
	a = m.M
a:
	b = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b == c {
		goto u
	}
	ao = float64(0)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch z + -43 {
	case 0, 2:
		goto v
	case 1:
		h = b
		j = ao
		k = f
		goto d
	default:
	}
	if z == 74 {
		goto h
	}
	if z == 106 {
		goto h
	}
	h = b
	j = ao
	k = f
d:
	ak = h + -1
w:
	p = ak + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[26]))))
	if a8&8 != 0 {
		ak = p
		goto w
	}
	if u != 40 {
		an = p
		goto x
	}
	if al != 41 {
		goto e
	}
	am = p
y:
	F = am + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[26]))))
	if ba&8 != 0 {
		am = F
		goto y
	}
	an = F
x:
	if an-l0 != l1 {
		goto e
	}
	G = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l2+152)))
	q = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l2, G)
	a = m.M
	if q == G {
		i = G
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(q+16))) = j
	*(*float64)(unsafe.Add(a, uint32(q+8))) = k
	i = q
c:
	m.G0 = g + 16
	return i
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if w != 0 {
		goto i
	}
	if x == c {
		goto z
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aB == 0 {
		goto i
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = Fn4454(m, aC, 17025171, d)
	a = m.M
	f = float64(-1)
	goto g
i:
	if x == c {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
		aE = *(*int32)(unsafe.Add(a, _consts[3]))
		aF = Fn4454(m, aE, 17025171, d+16)
		a = m.M
		goto r
	}
	if L != 68 {
		r = H
		goto f
	}
	r = H
	goto f
e:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, bd, 16878351)
	a = m.M
	i = bc
	goto c
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch E + -43 {
	case 0, 2:
		goto A
	default:
		ai = c
		aj = E
		as = float64(1)
	}
B:
	if (aj|32)&255 != 106 {
		goto e
	}
	h = ai + 1
	j = as
	k = float64(0)
	goto d
h:
	h = b + 1
	j = f
	k = float64(0)
	goto d
v:
	A = g + 12
	aO = 0
	aP = m.G0
	e = aP - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, _consts[19])) = aO
	bg = Fn5800(m, b, e+44)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aQ != b {
		I = bg
		goto C
	}
	bh = Fn5792(m, b, e+44)
	a = m.M
	I = bh
C:
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if W != 48 {
		goto D
	}
	aR = Fn4493(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = b
E:
	s = float64(-1)
j:
	if A == 0 {
		t = s
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	t = s
k:
	m.G0 = e + 48
	if base.F64_ne(t, float64(-1)) != 0 {
		goto b
	}
	X = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if Y == X {
		Z = X
		goto F
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aZ
F:
	if Z == 0 {
		goto b
	}
	C = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if aa == C {
		ab = C
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = a2
G:
	a3 = Fn4470(m, ab, a0)
	a = m.M
	if a3 == 0 {
		i = C
		goto c
	}
	ac = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = a4 + 88
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	if o == ac {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto b
	}
	Fn2323(m, o)
	a = m.M
b:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ag != b {
		D = ag
		aq = t
		goto H
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a5 == 43 {
		goto I
	}
	ap = float64(-1)
J:
	D = b + 1
	aq = ap
H:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a6|32 != 106 {
		goto e
	}
	h = D + 1
	j = aq
	k = f
	goto d
D:
	B = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if A != 0 {
		goto l
	}
	if B == b {
		goto K
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aS == 0 {
		goto l
	}
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	aU = Fn4454(m, aT, 17025171, e)
	a = m.M
	t = float64(-1)
	goto k
l:
	if B == b {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
		aV = *(*int32)(unsafe.Add(a, _consts[3]))
		aW = Fn4454(m, aV, 17025171, e+16)
		a = m.M
		goto E
	}
	if W != 68 {
		s = I
		goto j
	}
	s = I
	goto j
I:
	ap = float64(1)
	goto J
A:
	if E == 43 {
		goto L
	}
	ar = float64(-1)
M:
	ah = c + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = ah
	aj = a7
	as = ar
	goto B
L:
	ar = float64(1)
	goto M
}
func Fn1067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, aP, b, g, T, h, i, U, V, W, j, X, aQ, Y, k, l int32
	var n, Z, o, p, aa, ab, ac, q, ad, aR, ae, r, s, t, af, u int32
	var v, ag, ah, ai, w, aj, aS, ak, x, y, al, am, an, aT, aU, z int32
	var aV, ao, ap, A, B, aq, aW, C, ar, D, E, as, at, au, F, av int32
	var aX, aw, G, H, I, ax, J, K, ay, az, aA, L, aB, aY, aC, N int32
	var O, aD, aE, aF, aZ, a0, P, a1, aG, aH, Q, R, aI, a2, a3, a4 int32
	var a5, e, S, a6, a7, f, a8, a9, aJ, c, ba, d int32
	var aK, aL, bb, aM, bc, aN, bd, be, bf, bg float64
	var bh, bi, bj int64
	aO = 0
	aP = m.G0
	b = aP - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, _consts[19])) = aO
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 19579228 {
		goto s
	}
	T = 19579228
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto t
	}
	i = g
u:
	if i != T {
		goto v
	}
	l = 1
i:
	if l == 0 {
		goto w
	}
s:
	aK = *(*float64)(unsafe.Add(a, uint32(l1+16)))
	aL = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19579228 {
		goto x
	}
	Z = 19579228
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto y
	}
	p = n
z:
	if p != Z {
		goto A
	}
	s = 1
j:
	if s == 0 {
		goto B
	}
x:
	bb = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_add(aL, bb)
	bh = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_add(aK, base.F64_reinterpret_i64(bh))
k:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if a3 != 18 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, a4, 16851257)
	a = m.M
	d = a2
a:
	m.G0 = b + 48
	return d
D:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = ba
	goto a
w:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 19579228 {
		goto l
	}
	ar = 19579228
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if D != 0 {
		goto E
	}
	E = C
F:
	if E != ar {
		goto G
	}
	H = 1
m:
	if H != 0 {
		goto l
	}
	d = 19620436
	goto a
b:
	l = k
	goto i
t:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if W < 1 {
		k = V
		goto b
	}
	j = h + 16
	X = W
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ == T {
		goto I
	}
	Y = X + -1
	if Y == 0 {
		k = V
		goto b
	}
	j = j + 4
	X = Y
	goto H
J:
	k = 0
	goto b
v:
	U = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if U != 0 {
		i = U
		goto u
	}
	goto J
I:
	l = 1
	goto i
B:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19603868 {
		goto K
	}
	af = 19603868
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto L
	}
	v = t
M:
	if v != af {
		goto N
	}
	y = 1
n:
	if y == 0 {
		goto O
	}
K:
	aq = l0 + 8
P:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = aK
	bc = *(*float64)(unsafe.Add(a, uint32(aq)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_add(aL, bc)
	goto k
c:
	s = r
	goto j
y:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ac < 1 {
		r = ab
		goto c
	}
	q = o + 16
	ad = ac
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if aR == Z {
		goto R
	}
	ae = ad + -1
	if ae == 0 {
		r = ab
		goto c
	}
	q = q + 4
	ad = ae
	goto Q
S:
	r = 0
	goto c
A:
	aa = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if aa != 0 {
		p = aa
		goto z
	}
	goto S
R:
	s = 1
	goto j
T:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = aW
	goto a
O:
	al = b + 16
	am = b + 44
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = *(*int32)(unsafe.Add(a, uint32(an+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&1 == 0 {
		goto U
	}
	aM = Fn1841(m, an)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(al))) = aM
	z = 0
	if base.F64_ne(aM, float64(-1)) != 0 {
		B = z
		goto o
	}
	aV = Fn4469(m)
	a = m.M
	if aV != 0 {
		A = z
		goto d
	}
	B = z
o:
	if B < 0 {
		goto T
	}
	aq = al
	goto P
e:
	y = x
	goto n
L:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ai < 1 {
		x = ah
		goto e
	}
	w = u + 16
	aj = ai
V:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS == af {
		goto W
	}
	ak = aj + -1
	if ak == 0 {
		x = ah
		goto e
	}
	w = w + 4
	aj = ak
	goto V
X:
	x = 0
	goto e
N:
	ag = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if ag != 0 {
		v = ag
		goto M
	}
	goto X
W:
	y = 1
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	B = -1
	goto o
U:
	ao = 19620436
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < ap {
		A = ao
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ap + 1
	A = ao
	goto d
l:
	bi = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I == 19603868 {
		goto Y
	}
	ax = 19603868
	J = *(*int32)(unsafe.Add(a, uint32(I+172)))
	if J != 0 {
		goto Z
	}
	K = I
aa:
	if K != ax {
		goto ab
	}
	O = 1
p:
	if O == 0 {
		goto ac
	}
Y:
	aI = l1 + 8
ad:
	bd = *(*float64)(unsafe.Add(a, uint32(aI)))
	be = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_add(bd, be)
	goto k
f:
	H = G
	goto m
E:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if au < 1 {
		G = at
		goto f
	}
	F = D + 16
	av = au
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == ar {
		goto af
	}
	aw = av + -1
	if aw == 0 {
		G = at
		goto f
	}
	F = F + 4
	av = aw
	goto ae
ag:
	G = 0
	goto f
G:
	as = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if as != 0 {
		E = as
		goto F
	}
	goto ag
af:
	H = 1
	goto m
ac:
	aD = b + 8
	aE = b + 40
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&1 == 0 {
		goto ah
	}
	aN = Fn1841(m, aF)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aD))) = aN
	P = 0
	if base.F64_ne(aN, float64(-1)) != 0 {
		R = P
		goto q
	}
	a1 = Fn4469(m)
	a = m.M
	if a1 != 0 {
		Q = P
		goto g
	}
	R = P
q:
	if R < 0 {
		goto D
	}
	aI = aD
	goto ad
h:
	O = N
	goto p
Z:
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aA < 1 {
		N = az
		goto h
	}
	L = J + 16
	aB = aA
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if aY == ax {
		goto aj
	}
	aC = aB + -1
	if aC == 0 {
		N = az
		goto h
	}
	L = L + 4
	aB = aC
	goto ai
ak:
	N = 0
	goto h
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(K+128)))
	if ay != 0 {
		K = ay
		goto aa
	}
	goto ak
aj:
	O = 1
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q
	R = -1
	goto q
ah:
	aG = 19620436
	aH = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aH {
		Q = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aH + 1
	Q = aG
	goto g
C:
	bf = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+16))
	a5 = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if S == a5 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = a7 + -1
	c = S
r:
	Fn2386(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+16))) = bf
	*(*float64)(unsafe.Add(a, uint32(c+8))) = bg
	d = c
	goto a
al:
	f = Fn2589(m, 24)
	a = m.M
	if f == 0 {
		a8 = *(*int32)(unsafe.Add(a, _consts[1]))
		a9 = Fn1228(m, a8)
		a = m.M
		d = a9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19579228
	aJ = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < aJ {
		c = f
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = aJ + 1
	c = f
	goto r
}
func Fn1068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, aP, b, g, T, h, i, U, V, W, j, X, aQ, Y, k, l int32
	var n, Z, o, p, aa, ab, ac, q, ad, aR, ae, r, s, t, af, u int32
	var v, ag, ah, ai, w, aj, aS, ak, x, y, al, am, an, aT, aU, z int32
	var aV, ao, ap, A, B, aq, aW, C, ar, D, E, as, at, au, F, av int32
	var aX, aw, G, H, I, ax, J, K, ay, az, aA, L, aB, aY, aC, N int32
	var O, aD, aE, aF, aZ, a0, P, a1, aG, aH, Q, R, aI, a2, a3, a4 int32
	var a5, e, S, a6, a7, f, a8, a9, aJ, c, ba, d int32
	var aK, aL, bb, aM, bc, aN, bd, be, bf, bg float64
	var bh, bi, bj int64
	aO = 0
	aP = m.G0
	b = aP - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int32)(unsafe.Add(a, _consts[19])) = aO
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 19579228 {
		goto s
	}
	T = 19579228
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto t
	}
	i = g
u:
	if i != T {
		goto v
	}
	l = 1
i:
	if l == 0 {
		goto w
	}
s:
	aK = *(*float64)(unsafe.Add(a, uint32(l1+16)))
	aL = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 19579228 {
		goto x
	}
	Z = 19579228
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto y
	}
	p = n
z:
	if p != Z {
		goto A
	}
	s = 1
j:
	if s == 0 {
		goto B
	}
x:
	bb = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_sub(bb, aL)
	bh = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_sub(base.F64_reinterpret_i64(bh), aK)
k:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[19]))
	if a3 != 18 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[27]))
	Fn4467(m, a4, 16851257)
	a = m.M
	d = a2
a:
	m.G0 = b + 48
	return d
D:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = ba
	goto a
w:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 19579228 {
		goto l
	}
	ar = 19579228
	D = *(*int32)(unsafe.Add(a, uint32(C+172)))
	if D != 0 {
		goto E
	}
	E = C
F:
	if E != ar {
		goto G
	}
	H = 1
m:
	if H != 0 {
		goto l
	}
	d = 19620436
	goto a
b:
	l = k
	goto i
t:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if W < 1 {
		k = V
		goto b
	}
	j = h + 16
	X = W
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ == T {
		goto I
	}
	Y = X + -1
	if Y == 0 {
		k = V
		goto b
	}
	j = j + 4
	X = Y
	goto H
J:
	k = 0
	goto b
v:
	U = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if U != 0 {
		i = U
		goto u
	}
	goto J
I:
	l = 1
	goto i
B:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19603868 {
		goto K
	}
	af = 19603868
	u = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if u != 0 {
		goto L
	}
	v = t
M:
	if v != af {
		goto N
	}
	y = 1
n:
	if y == 0 {
		goto O
	}
K:
	aq = l0 + 8
P:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_neg(aK)
	bc = *(*float64)(unsafe.Add(a, uint32(aq)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_sub(bc, aL)
	goto k
c:
	s = r
	goto j
y:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ac < 1 {
		r = ab
		goto c
	}
	q = o + 16
	ad = ac
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if aR == Z {
		goto R
	}
	ae = ad + -1
	if ae == 0 {
		r = ab
		goto c
	}
	q = q + 4
	ad = ae
	goto Q
S:
	r = 0
	goto c
A:
	aa = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if aa != 0 {
		p = aa
		goto z
	}
	goto S
R:
	s = 1
	goto j
T:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = aW
	goto a
O:
	al = b + 16
	am = b + 44
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	aT = *(*int32)(unsafe.Add(a, uint32(an+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&1 == 0 {
		goto U
	}
	aM = Fn1841(m, an)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(al))) = aM
	z = 0
	if base.F64_ne(aM, float64(-1)) != 0 {
		B = z
		goto o
	}
	aV = Fn4469(m)
	a = m.M
	if aV != 0 {
		A = z
		goto d
	}
	B = z
o:
	if B < 0 {
		goto T
	}
	aq = al
	goto P
e:
	y = x
	goto n
L:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ai < 1 {
		x = ah
		goto e
	}
	w = u + 16
	aj = ai
V:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if aS == af {
		goto W
	}
	ak = aj + -1
	if ak == 0 {
		x = ah
		goto e
	}
	w = w + 4
	aj = ak
	goto V
X:
	x = 0
	goto e
N:
	ag = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if ag != 0 {
		v = ag
		goto M
	}
	goto X
W:
	y = 1
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	B = -1
	goto o
U:
	ao = 19620436
	ap = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < ap {
		A = ao
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = ap + 1
	A = ao
	goto d
l:
	bi = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I == 19603868 {
		goto Y
	}
	ax = 19603868
	J = *(*int32)(unsafe.Add(a, uint32(I+172)))
	if J != 0 {
		goto Z
	}
	K = I
aa:
	if K != ax {
		goto ab
	}
	O = 1
p:
	if O == 0 {
		goto ac
	}
Y:
	aI = l1 + 8
ad:
	bd = *(*float64)(unsafe.Add(a, uint32(b)+16))
	be = *(*float64)(unsafe.Add(a, uint32(aI)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_sub(bd, be)
	goto k
f:
	H = G
	goto m
E:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if au < 1 {
		G = at
		goto f
	}
	F = D + 16
	av = au
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == ar {
		goto af
	}
	aw = av + -1
	if aw == 0 {
		G = at
		goto f
	}
	F = F + 4
	av = aw
	goto ae
ag:
	G = 0
	goto f
G:
	as = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if as != 0 {
		E = as
		goto F
	}
	goto ag
af:
	H = 1
	goto m
ac:
	aD = b + 8
	aE = b + 40
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&1 == 0 {
		goto ah
	}
	aN = Fn1841(m, aF)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aD))) = aN
	P = 0
	if base.F64_ne(aN, float64(-1)) != 0 {
		R = P
		goto q
	}
	a1 = Fn4469(m)
	a = m.M
	if a1 != 0 {
		Q = P
		goto g
	}
	R = P
q:
	if R < 0 {
		goto D
	}
	aI = aD
	goto ad
h:
	O = N
	goto p
Z:
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if aA < 1 {
		N = az
		goto h
	}
	L = J + 16
	aB = aA
ai:
	aY = *(*int32)(unsafe.Add(a, uint32(L)))
	if aY == ax {
		goto aj
	}
	aC = aB + -1
	if aC == 0 {
		N = az
		goto h
	}
	L = L + 4
	aB = aC
	goto ai
ak:
	N = 0
	goto h
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(K+128)))
	if ay != 0 {
		K = ay
		goto aa
	}
	goto ak
aj:
	O = 1
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q
	R = -1
	goto q
ah:
	aG = 19620436
	aH = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < aH {
		Q = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = aH + 1
	Q = aG
	goto g
C:
	bf = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+16))
	a5 = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	if S == a5 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = a7 + -1
	c = S
r:
	Fn2386(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+16))) = bf
	*(*float64)(unsafe.Add(a, uint32(c+8))) = bg
	d = c
	goto a
al:
	f = Fn2589(m, 24)
	a = m.M
	if f == 0 {
		a8 = *(*int32)(unsafe.Add(a, _consts[1]))
		a9 = Fn1228(m, a8)
		a = m.M
		d = a9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19579228
	aJ = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < aJ {
		c = f
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = aJ + 1
	c = f
	goto r
}
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, aq, b, E, ar, as, at, au, r, F, av, aw, ax, ay, az, s int32
	var aA, G, aB, z, H, aC, aD, aE, aF, o, aG, t, I, J, i, j int32
	var aH, aI, K, aJ, aK, aL, aM, aN, aO, L, N, A, O, P, Q, B int32
	var C, aP, aQ, R, S, p, d, aR, aS, aT, aU, u, aV, aW, e, D int32
	var aX, aY, aZ, T, U, v, k, a0, V, W, a1, X, a2, Y, Z, a3 int32
	var aa, ab, ac, a4, a5, f, ad, a6, ae, a7, af, l, a8, c, ag, a9 int32
	var ba, bb, bc, bd, be, bf, w, x, ah, ai, n, g, aj, ak, y, al int32
	var am, an, ao, ap, h int32
	_, _, _ = az, a3, a4
	q = 0
	aq = m.G0
	b = aq - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < E {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	if ar == 381 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+156)))
	if as == 382 {
		goto a
	}
p:
	if l2 == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	au = m.G0
	r = au - 16
	m.G0 = r
	F = 1
	if l2 == 0 {
		s = F
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if av == 19611248 {
		goto q
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	s = 0
f:
	m.G0 = r + 16
	if s != 0 {
		goto i
	}
	n = 0
	g = l1
d:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto j
	}
	Fn2323(m, g)
	a = m.M
j:
	if n != 0 {
		y = n
		goto k
	}
	h = 0
b:
	m.G0 = b + 48
	return h
l:
	Fn2323(m, ap)
	a = m.M
	h = ao
	goto b
k:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al <= 1073741823 {
		goto r
	}
	h = 0
	goto b
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(l+152)))
	c = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if c != 0 {
		goto s
	}
	n = 0
	g = l1
	goto d
a:
	l = l0
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 4 <= uint32(aA+-2) {
		goto a
	}
	G = 16
	*(*int32)(unsafe.Add(a, uint32(b+G))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	aB = m.G0
	z = aB - G
	m.G0 = z
	H = 4
	aC = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if aD&H != 0 {
		goto t
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aF, 16900653)
	a = m.M
	p = aE
e:
	m.G0 = z + 16
	if p != 0 {
		goto u
	}
	n = 0
	g = l1
	goto d
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aw == 0 {
		s = F
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	az = Fn4454(m, ay, 16804505, r)
	a = m.M
	s = ax
	goto f
u:
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d == 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if aS&1 == 0 {
		goto a
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	u = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	if u == aT {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[32]))
	if l0 != aV {
		goto a
	}
	aW = m.G0
	e = aW - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if D == 19614240 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if aX&536870912 != 0 {
		goto h
	}
	aY = Fn2866(m, D, 19614240)
	a = m.M
	if aY != 0 {
		goto h
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	f = 0
c:
	m.G0 = e + 16
	if f != 0 {
		l = f
		goto g
	}
	ad = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(a6+88)))
	if ae == ad {
		af = ad
		goto v
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a7
v:
	if af == 0 {
		l = l0
		goto g
	}
	n = 0
	g = l1
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aG = Fn4626(m, 16839745, o, 2, 5)
	a = m.M
	if aG == 0 {
		p = 0
		goto e
	}
	t = 1
	if o < t {
		p = t
		goto e
	}
	I = o & 3
	if uint32(o) < 4 {
		O = 0
		P = b
		goto w
	}
	J = 0
	i = l1 + 28
	j = b
x:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(i+-12)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	K = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(j+K)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+-8)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aM = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	L = 16
	N = j + L
	A = J + K
	if o&2147483644 != A {
		J = A
		i = i + L
		j = N
		goto x
	}
	if I == 0 {
		p = t
		goto e
	}
	O = A
	P = N
w:
	Q = I
	B = O<<2 + l1 + 16
	C = P
y:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	R = 4
	S = Q + -1
	if S != 0 {
		Q = S
		B = B + R
		C = C + R
		goto y
	}
	p = t
	goto e
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aZ != 19646544 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if T != -1 {
		ac = T
		goto m
	}
z:
	U = Fn2347(m, d)
	a = m.M
	if U != -1 {
		ac = U
		goto m
	}
	v = 0
	k = Fn4477(m)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	if a0 == V {
		goto A
	}
	Fn4456(m, k)
	a = m.M
	f = v
	goto c
m:
	a4 = Fn1934(m, u, d, ac, e+12)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = a5
	goto c
A:
	W = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if W != 19614240 {
		goto B
	}
	Y = 17017318
	Z = V
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	a3 = Fn4454(m, Z, Y, e)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		f = v
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		f = v
		goto c
	}
	Fn2323(m, k)
	a = m.M
	f = v
	goto c
B:
	a1 = Fn2866(m, W, 19614240)
	a = m.M
	if a1 != 0 {
		goto D
	}
	X = 17017359
E:
	a2 = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = X
	Z = a2
	goto C
D:
	X = 17017318
	goto E
s:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+52))) = -1
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l+148)))
	if a9 == 381 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l+156)))
	if ba == 382 {
		goto G
	}
F:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = Fn1289(m, c, b+40, bb, bc, bd, be)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bf != 0 {
		goto H
	}
	if w != 0 {
		x = w
		goto n
	}
	h = c
	goto b
H:
	if w == 0 {
		y = c
		goto k
	}
	n = c
	g = w
	goto d
n:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		h = c
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if ai == 0 {
		ao = c
		ap = x
		goto l
	}
	h = c
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 19731580
	x = l1
	goto n
r:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	an = 0
	if am != 0 {
		h = an
		goto b
	}
	ao = an
	ap = y
	goto l
}
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, am, an, ao, r, s, i, j, ap, aq, ar, as, c, y, at, k int32
	var d, z, au, t, A, B, av, aw, ax, ay, C, az, aA, aB, f, D int32
	var E, g, F, G, aC, H, aD, I, J, l, K, L, N, O, n, P int32
	var Q, R, S, T, U, aE, u, v, w, x, V, aF, W, h, X, Y int32
	var e, Z, o, aa, ab, ac, ad, p, ae, af, ag, ah, q, ai, aj, ak int32
	var al int32
	_ = aB
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l4 != 0 {
		goto r
	}
	e = b
b:
	Z = l0 + 36
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	if l2 == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aa {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa + 1
j:
	*(*int32)(unsafe.Add(a, uint32(Z))) = l2
	if o == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto e
	}
	Fn2323(m, o)
	a = m.M
e:
	ad = l0 + 40
	p = *(*int32)(unsafe.Add(a, uint32(ad)))
	if l3 == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ae {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae + 1
k:
	*(*int32)(unsafe.Add(a, uint32(ad))) = l3
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	Fn2323(m, p)
	a = m.M
f:
	ah = l0 + 12
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	if q == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	Fn2323(m, q)
	a = m.M
g:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	al = ak
s:
	return al
r:
	if l4 == 19619644 {
		e = b
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+8)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	if an != ao {
		goto l
	}
	r = 0
	if l4 == r {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	i = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if i == 0 {
		c = r
		goto a
	}
	j = 1
	ap = *(*int32)(unsafe.Add(a, uint32(i+132)))
	if ap != 0 {
		c = j
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+64)))
	if aq != 0 {
		c = j
		goto a
	}
	if s == 19579228 {
		c = j
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i+72)))
	if ar != 0 {
		c = j
		goto a
	}
	as = Fn2866(m, s, 19579228)
	a = m.M
	c = base.B2i32(as != 0)
a:
	if c == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	at = m.G0
	k = at - 16
	m.G0 = k
	d = Fn509(m, l4)
	a = m.M
	if d != 0 {
		goto t
	}
	g = -1
h:
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = g
	F = -1
	if g == F {
		goto u
	}
	e = b
	goto b
l:
	J = l0 + 44
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = K + 1
v:
	*(*int32)(unsafe.Add(a, uint32(J))) = l4
	if l == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	if l5 == 0 {
		goto c
	}
	if l5 == 19619644 {
		goto c
	}
	O = l0 + 48
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = P + 1
w:
	*(*int32)(unsafe.Add(a, uint32(O))) = l5
	if n == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto c
	}
	Fn2323(m, n)
	a = m.M
c:
	if uint32(am+-2) <= 3 {
		goto x
	}
	e = b
	goto b
t:
	z = Fn1792(m, d)
	a = m.M
	if z != -1 {
		f = z
		goto m
	}
	au = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if A == au {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if B == 0 {
		goto d
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = Fn4470(m, B, aw)
	a = m.M
	if ax == av {
		goto d
	}
	Fn4460(m, t)
	a = m.M
	if y != 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ay&3 == 2 {
		goto z
	}
	C = 2147483647
A:
	f = C
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		g = f
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		g = f
		goto h
	}
	Fn2323(m, d)
	a = m.M
	g = f
	goto h
d:
	f = -1
	goto m
y:
	az = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	aB = Fn4459(m, t, y, 16846570, k)
	a = m.M
	goto d
z:
	C = -2147483648
	goto A
u:
	G = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if H == G {
		I = G
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aD
B:
	if I == 0 {
		e = b
		goto b
	}
	al = F
	goto s
x:
	S = 2
	if b == 0 {
		goto C
	}
	T = 4
	U = *(*int32)(unsafe.Add(a, uint32(b+T)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if aE&T != 0 {
		goto D
	}
C:
	Fn4503(m, 16937735, 557)
	a = m.M
	h = 0
n:
	if h == 0 {
		return -1
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	e = h
	goto b
D:
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if S < u {
		goto E
	}
	v = u
F:
	w = 0
	if w < v {
		goto G
	}
	x = w
H:
	if U != 19637168 {
		goto p
	}
	if x != u {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		W = b
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 1
	h = b
	goto n
E:
	v = S
	goto F
G:
	x = v
	goto H
q:
	h = W
	goto n
p:
	aF = Fn2802(m, b+16, x-w)
	a = m.M
	W = aF
	goto q
}
func Fn1506(m *base.Module, l0 int32) {
	a := m.M
	var q, l, r, n, ag, s, t, ah, ai, aj, u, ak, al, am, o, an int32
	var b, v, ao, w, x, c, y, ap, z, A, d, B, C, D, E, F int32
	var e, f, G, aq, H, I, g, J, K, L, h, N, O, P, i, Q int32
	var R, S, j, T, U, V, k, W, X, ar, Y, Z, p, aa, as, ab int32
	var at, ac, au, av, ad, aw, ax, ae, af int32
	q = l0 + -8
	l = *(*int32)(unsafe.Add(a, uint32(q)))
	if l == 0 {
	} else {
		r = -4
		n = l0 + r
		ag = *(*int32)(unsafe.Add(a, uint32(n)))
		s = ag & r
		*(*int32)(unsafe.Add(a, uint32(s))) = l
		t = l + 4
		ah = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = ah&3 | s
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(q))) = ai
		aj = *(*int32)(unsafe.Add(a, _consts[10]))
		u = aj + 3824
		ak = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = ak + -1
		al = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = al & 1
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = l0 + 40
	if am != o {
	} else {
		an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+78))))
		if an != 2 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(o)))
			v = 1
			*(*int32)(unsafe.Add(a, uint32(o))) = v
			if b&v != 0 {
			} else {
				ao = *(*int32)(unsafe.Add(a, uint32(b)))
				w = ao + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = w
				if w != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			x = l0 + 48
			c = *(*int32)(unsafe.Add(a, uint32(x)))
			y = 1
			*(*int32)(unsafe.Add(a, uint32(x))) = y
			if c&y != 0 {
			} else {
				ap = *(*int32)(unsafe.Add(a, uint32(c)))
				z = ap + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = z
				if z != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
			A = l0 + 60
			d = *(*int32)(unsafe.Add(a, uint32(A)))
			if d == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(A))) = 0
				B = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < B {
				} else {
					C = B + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = C
					if C != 0 {
					} else {
						Fn2323(m, d)
						a = m.M
					}
				}
			}
			D = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			E = l0 + 80
			if uint32(D) <= uint32(E) {
			} else {
				F = D
				for {
					e = F + -4
					f = *(*int32)(unsafe.Add(a, uint32(e)))
					G = 1
					*(*int32)(unsafe.Add(a, uint32(e))) = G
					if f&G != 0 {
					} else {
						aq = *(*int32)(unsafe.Add(a, uint32(f)))
						H = aq + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = H
						if H != 0 {
						} else {
							Fn2323(m, f)
							a = m.M
						}
					}
					if uint32(E) < uint32(e) {
						F = e
						continue
					}
					break
					break
				}
			}
		}
	}
	I = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = K
			if K != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	L = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(L))) = 0
		N = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = O
			if O != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	P = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(P))) = 0
		Q = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = R
			if R != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	S = l0 + 32
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = U
			if U != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	V = l0 + 36
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(V))) = 0
		W = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = X
			if X != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(ar+84)))
	Z = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	if p == 0 {
	} else {
		aa = -4
		as = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
		ab = as & aa
		*(*int32)(unsafe.Add(a, uint32(ab))) = p
		at = 0
		*(*int32)(unsafe.Add(a, uint32(Z))) = at
		ac = p + 4
		au = *(*int32)(unsafe.Add(a, uint32(ac)))
		*(*int32)(unsafe.Add(a, uint32(ac))) = au&3 | ab
		av = *(*int32)(unsafe.Add(a, _consts[10]))
		ad = av + 3824
		aw = *(*int32)(unsafe.Add(a, uint32(ad)))
		*(*int32)(unsafe.Add(a, uint32(ad))) = aw + -1
	}
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	ae = ax + 3752
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ae))) = af + -1
	}
	Fn2592(m, l0+(Y<<17>>31-base.B2i32(Y&24 != 0))<<3)
	a = m.M
	return
}
func Fn1513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, g, x, ad, ae, af, ag, ah, d, ai, aj, c, ak, y, z, A int32
	var al, B, C, am, an, q, r, D, j, E, F, G, H, ao, ap, s int32
	var e, I, aq, k, l, ar, h, J, K, as, L, N, t, O, P, u int32
	var Q, R, at, S, T, au, U, av, v, V, aw, w, ax, W, X, ay int32
	var b, n, Y, az, o, Z, aa, ab, i, p, aA, aB, aC, aD, f int32
	_, _ = ah, aD
	ac = m.G0
	g = ac - 32
	m.G0 = g
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if ad&16 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = Fn4454(m, ag, 16833096, g)
	a = m.M
	f = af
b:
	m.G0 = g + 32
	return f
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	c = aj & -2
	if -1 < ai-c+-128 {
		e = c
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c+128))))
	if ak != 58 {
		e = c
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	z = 3
	if y&z == z {
		e = c
		goto c
	}
	A = y & -2
	al = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if al != 19605664 {
		e = c
		goto c
	}
	B = c + 64
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 1 {
		s = c
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(A+36)))
	an = *(*int32)(unsafe.Add(a, uint32(c+48)))
	q = am + 16
	r = d + (an-C)<<2 + 40
	D = 0
h:
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E < 1073741824 {
		goto i
	}
	F = j | 1
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	G = 4
	H = D + 1
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if H < ao {
		q = q + G
		r = r + G
		D = H
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	s = ap & -2
g:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = s + 128
	e = s
c:
	I = e + 48
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if aq < 1 {
		goto a
	}
	k = 40
	l = 16
k:
	ar = *(*int32)(unsafe.Add(a, uint32(e+72)))
	h = *(*int32)(unsafe.Add(a, uint32(ar+k+-24)))
	if h != l1 {
		goto l
	}
	V = 1
m:
	if V == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+76)))
	w = int32(*(*int8)(unsafe.Add(a, uint32(aw+l))))
	if -1 < w {
		goto o
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if ax&1 == 0 {
		goto a
	}
o:
	W = d + k
	X = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if X == 0 {
		goto p
	}
	if uint32(X) <= uint32(W) {
		goto a
	}
p:
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	b = ay & -2
	if -1 < w {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if Y < 1073741824 {
		i = n
		p = Y
		goto d
	}
	f = n
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	F = j
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[34]))
	aD = Fn4454(m, aC, 16784607, g+16)
	a = m.M
	f = aB
	goto b
n:
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	if l+-15 < aA {
		k = k + 4
		l = l + 1
		goto k
	}
	goto a
l:
	J = 0
	K = 8
	as = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = *(*int32)(unsafe.Add(a, uint32(h+K)))
	if as != L {
		v = J
		goto e
	}
	N = 16
	t = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	O = 2
	P = 7
	u = *(*int32)(unsafe.Add(a, uint32(h+N)))
	Q = int32(uint32(u)>>(uint(O)%32)) & P
	if int32(uint32(t)>>(uint(O)%32))&P != Q {
		v = J
		goto e
	}
	if u&32 == 0 {
		goto r
	}
	if u&64 != 0 {
		goto s
	}
	R = 28
t:
	S = h + R
u:
	if t&32 == 0 {
		goto v
	}
	if t&64 != 0 {
		goto w
	}
	T = 28
x:
	U = l1 + T
y:
	av = Fn9530(m, S, U, Q*L)
	a = m.M
	v = base.B2i32(av == 0)
e:
	V = v
	goto m
r:
	at = *(*int32)(unsafe.Add(a, uint32(h+28)))
	S = at
	goto u
s:
	R = 20
	goto t
v:
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	U = au
	goto y
w:
	T = 20
	goto x
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	f = i
	goto b
q:
	if uint32(w) < 64 {
		goto z
	}
	if b == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if az != 19576648 {
		goto A
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if o == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z < 1073741824 {
		i = o
		p = Z
		goto d
	}
	f = o
	goto b
z:
	if b == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		f = b
		goto b
	}
	i = b
	p = ab
	goto d
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa < 1073741824 {
		i = b
		p = aa
		goto d
	}
	f = b
	goto b
}
func Fn1767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, ac, ad, c, ae, af, ag, f, ah, y, z, A, B, ai, q, r int32
	var C, aj, g, D, E, ak, F, h, G, H, s, al, I, am, J, i int32
	var e, an, ao, j, ap, aq, K, t, d, L, N, O, u, P, ar, Q int32
	var R, v, w, S, x, k, T, U, V, W, b, X, l, Y, Z, as int32
	var n, aa, at, ab, au, av, o int32
	_ = av
	if uint32(l2) < 2 {
		goto j
	}
	p = 0
	ac = Fn4626(m, 16849342, l2, p, 1)
	a = m.M
	if ac == p {
		o = p
		goto a
	}
j:
	if l2 < 1 {
		i = -1
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn509(m, ad)
	a = m.M
	if c == 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	F = -1
m:
	h = F
f:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	if h != -1 {
		i = h
		goto d
	}
k:
	s = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if I == s {
		J = s
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = am
n:
	if J != 0 {
		o = s
		goto a
	}
	i = -1
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		goto o
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, ao, 16784689)
	a = m.M
	return an
a:
	return o
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&1 == 0 {
		ag = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ag, 16928100)
		a = m.M
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(f)) {
		ah = *(*int32)(unsafe.Add(a, uint32(c+12)))
		h = ah * (1 - f&3)
		goto f
	}
	y = 3
	z = int32(uint32(f) >> (uint(y) % 32))
	A = f & y
	B = z<<2 + c
	ai = *(*int32)(unsafe.Add(a, uint32(B+8)))
	q = ai
	r = B + 4
	C = z + -1
p:
	if 3 < uint32(q) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	g = aj | q<<30
	D = C + -1
	if 0 < D {
		q = g
		r = r + -4
		C = D
		goto p
	}
	if g < 0 {
		goto q
	}
	h = g * (1 - A)
	goto f
b:
	ak = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ak, 16800745)
	a = m.M
	goto e
q:
	if uint32(A) < 2 {
		goto b
	}
	E = -2147483648
	if g == E {
		F = E
		goto m
	}
	goto b
o:
	j = i>>31&e + i
	if !(uint32(j) < uint32(e)) {
		ap = 0
		aq = *(*int32)(unsafe.Add(a, _consts[35]))
		Fn4467(m, aq, 16906253)
		a = m.M
		return ap
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = K + j<<2
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if e != 1 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L < 1073741824 {
		goto s
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = N
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
	v = N
	w = K
t:
	S = v + 1
	x = w + v<<2
u:
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if k == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, k)
	a = m.M
c:
	V = S + -1
	if 0 < V {
		S = V
		x = x + -4
		goto u
	}
	W = w
v:
	Fn2582(m, W)
	a = m.M
	return d
r:
	b = e + -1
	if b <= j {
		goto h
	}
	X = (b - j) << 2
	if X == 0 {
		goto h
	}
	base.MemoryCopy(m, t, t+4, X)
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l < b {
		goto i
	}
	if l < 33 {
		goto w
	}
	if b < l>>1 {
		goto i
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	return d
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
	O = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(O)))
	if u == 0 {
		o = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = 0
	P = l0 + 8
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = ar + -1
	if R < Q {
		W = u
		goto v
	}
	v = R
	w = u
	goto t
i:
	Y = -4
	Z = (e + b>>3 + 5) & Y
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Z-b < b-as {
		goto x
	}
	n = Z
y:
	if 536870911 < uint32(n) {
		goto z
	}
	aa = l0 + 12
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = Fn2581(m, at, n<<2)
	a = m.M
	if ab != 0 {
		goto A
	}
z:
	if l <= b {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	return d
A:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	o = d
	goto a
x:
	n = (e + 2) & Y
	goto y
B:
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	av = Fn1228(m, au)
	a = m.M
	return d
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, aJ, l, t, H, I, J, K, aK, aL, L, N, aM, aN, O int32
	var u, v, aO, d, aP, P, n, aQ, aR, b, Q, R, S, T, U, w int32
	var V, aS, W, aT, X, h, Y, aU, aV, o, Z, p, aa, ab, aW, aX int32
	var x, ac, ad, ae, af, ag, aY, y, ah, z, q, aZ, ai, A, B, aj int32
	var ak, al, C, am, a0, an, D, E, a1, a2, a3, ao, i, a4, a5, a6 int32
	var e, c, ap, aq, a7, j, a8, ar, as, g, a9, at, au, ba, av, bb int32
	var aw, ax, bc, ay, az, aA, aB, aC, F, aD, G, bd, be, bf, k, aE int32
	var aF, bg, aG, aH, aI, f int32
	_, _, _ = a2, a6, bc
	r = l2 & 2147483647
	if uint32(r) < 2 {
		goto m
	}
	s = 0
	aJ = Fn4626(m, 16795654, r, s, 1)
	a = m.M
	if aJ == s {
		f = s
		goto a
	}
m:
	l = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	H = 1
	I = int32(uint32(t)>>14)&H + base.B2i32(t&24 != l)
	J = 3
	K = I << (uint(J) % 32)
	aK = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	L = (aK + aL*H + J) & -4
	if t&4 == l {
		u = L
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	aM = *(*int32)(unsafe.Add(a, uint32(N+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(N+12)))
	O = aM + aN
	u = L + O<<2 + (O+3)&-4 + 4
n:
	v = Fn2589(m, u+K)
	a = m.M
	if v != 0 {
		goto o
	}
	aO = Fn4493(m)
	a = m.M
	b = aO
p:
	if b == 0 {
		f = l
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = b + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	V = b + -4
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aS&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = Q
	W = R + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aT + X
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	if r != X {
		af = l1
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if Y == 19611248 {
		goto q
	}
	if Y != 19614240 {
		goto r
	}
q:
	aU = Fn1983(m, b, h, 1, 0)
	a = m.M
	x = aU
g:
	if -1 < x {
		goto s
	}
t:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		f = ac
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae == 0 {
		goto h
	}
	f = ac
a:
	return f
o:
	if I == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
u:
	d = v + K
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aP&64 == 0 {
		goto v
	}
	Fn4586(m, d)
	a = m.M
v:
	P = u + -8
	if P == 0 {
		goto w
	}
	base.MemoryFill(m, d+8, int32(0), P)
w:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aQ != 0 {
		goto x
	}
	if 1073741823 < n {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
y:
	Fn2386(m, d)
	a = m.M
z:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aR&4 == 0 {
		goto A
	}
	Fn2054(m, d, l0)
	a = m.M
A:
	b = d
	goto p
x:
	if 1073741823 < n {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
B:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l
	goto z
h:
	Fn2323(m, b)
	a = m.M
	f = 0
	goto a
f:
	if l3 != 0 {
		goto C
	}
	return b
s:
	af = l1 + 4
	goto f
r:
	aV = m.G0
	o = aV - 16
	m.G0 = o
	Z = Fn2340(m, h, 19715004, o+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto c
	}
	Fn2323(m, p)
	a = m.M
c:
	m.G0 = o + 16
	if Z < 0 {
		goto t
	}
	if Z != 0 {
		aW = Fn1983(m, b, h, 1, 0)
		a = m.M
		x = aW
		goto g
	}
	aX = Fn1997(m, b, h, 1)
	a = m.M
	x = aX
	goto g
C:
	ag = l3 + 8
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if !(1 <= aY) {
		return b
	}
	y = af
	ah = 0
	z = l3 + 16
D:
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if aZ&32 != 0 {
		goto E
	}
	if q == 19614240 {
		goto F
	}
	ai = 19614240
	A = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if A != 0 {
		goto G
	}
	B = q
H:
	if B != ai {
		goto I
	}
	E = 1
i:
	if E == 0 {
		goto J
	}
F:
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a1, 16789825)
	a = m.M
j:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aH {
		f = aG
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	if aI != 0 {
		f = aG
		goto a
	}
	goto h
K:
	return b
E:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
L:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
M:
	a7 = m.G0
	j = a7 - 16
	m.G0 = j
	a8 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if a8 != 19646544 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ar != -1 {
		G = ar
		goto k
	}
N:
	as = Fn2347(m, c)
	a = m.M
	if as != -1 {
		G = as
		goto k
	}
	g = Fn4477(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	if a9 == at {
		goto O
	}
	Fn4456(m, g)
	a = m.M
d:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto l
	}
	Fn2323(m, c)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		k = -1
		goto b
	}
	F = -1
	aD = aC + F
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		k = F
		goto b
	}
	Fn2323(m, e)
	a = m.M
	k = F
b:
	m.G0 = j + 16
	if k <= -1 {
		goto j
	}
	aE = 4
	aF = ah + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aF < bg {
		y = y + aE
		ah = aF
		z = z + aE
		goto D
	}
	goto K
J:
	a2 = 0
	a3 = m.G0
	ao = 16
	i = a3 - ao
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 2799
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = Fn4459(m, a4, a5, 16855515, i)
	a = m.M
	m.G0 = i + ao
	goto j
e:
	E = D
	goto i
G:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if al < 1 {
		D = ak
		goto e
	}
	C = A + 16
	am = al
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a0 == ai {
		goto Q
	}
	an = am + -1
	if an == 0 {
		D = ak
		goto e
	}
	C = C + 4
	am = an
	goto P
R:
	D = 0
	goto e
I:
	aj = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if aj != 0 {
		B = aj
		goto H
	}
	goto R
Q:
	E = 1
	goto i
k:
	bd = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if bd != 19614452 {
		goto S
	}
	be = Fn1961(m, b, c, G, e)
	a = m.M
	k = be
	goto b
O:
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if au != 19614240 {
		goto T
	}
	aw = 17017318
	ax = at
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	bc = Fn4454(m, ax, aw, j)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
	goto d
T:
	ba = Fn2866(m, au, 19614240)
	a = m.M
	if ba != 0 {
		goto V
	}
	av = 17017359
W:
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = av
	ax = bb
	goto U
V:
	av = 17017318
	goto W
S:
	bf = Fn1962(m, b, c, G, e)
	a = m.M
	k = bf
	goto b
}
func Fn2080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, t, aD, D, E, F, G, H, h, aE, I, i, j, p, u, J int32
	var K, L, N, aF, aG, O, P, aH, aI, Q, v, w, aJ, d, aK, R int32
	var q, aL, aM, b, S, k, T, aN, aO, r, U, s, V, W, aP, aQ int32
	var x, X, Y, Z, aa, ab, aR, y, z, ac, f, c, ad, ae, aS, l int32
	var aT, af, ag, g, aU, ah, ai, aV, aj, aW, ak, al, aX, am, an, ao int32
	var ap, aq, A, ar, B, aY, aZ, a0, n, as, at, a1, au, av, aw, ax int32
	var ay, az, aA, C, aB, a2, aC, a3, e int32
	_ = aX
	o = l2 & 2147483647
	if uint32(o) < 2 {
		goto k
	}
	t = 0
	aD = Fn4626(m, 16795263, o, t, 1)
	a = m.M
	if aD == t {
		e = t
		goto a
	}
	D = 0
	i = base.B2i32(l3 == D)
	j = D
b:
	p = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	J = 1
	K = int32(uint32(u)>>14)&J + base.B2i32(u&24 != p)
	L = 3
	N = K << (uint(L) % 32)
	aF = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	O = (aF + aG*J + L) & -4
	if u&4 == p {
		v = O
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	aH = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(P+12)))
	Q = aH + aI
	v = O + Q<<2 + (Q+3)&-4 + 4
l:
	w = Fn2589(m, v+N)
	a = m.M
	if w != 0 {
		goto m
	}
	aJ = Fn4493(m)
	a = m.M
	b = aJ
n:
	if b == 0 {
		e = p
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = S
	if j == S {
		aa = l1
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if T == 19611248 {
		goto o
	}
	if T != 19614240 {
		goto p
	}
o:
	aN = Fn1983(m, b, k, 1, 0)
	a = m.M
	x = aN
h:
	if -1 < x {
		goto q
	}
r:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		e = X
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		e = X
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return e
k:
	E = 1
	F = base.B2i32(o == E)
	G = base.B2i32(l3 == 0)
	if o != E {
		i = G
		j = F
		goto b
	}
	if l3 != 0 {
		i = G
		j = F
		goto b
	}
	H = 1
	if l0 != 19614240 {
		i = H
		j = 1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 19614240 {
		i = H
		j = 1
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
	return h
m:
	if K == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
s:
	d = w + N
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aK&64 == 0 {
		goto t
	}
	Fn4586(m, d)
	a = m.M
t:
	R = v + -8
	if R == 0 {
		goto u
	}
	base.MemoryFill(m, d+8, int32(0), R)
u:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aL != 0 {
		goto v
	}
	if 1073741823 < q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
w:
	Fn2386(m, d)
	a = m.M
x:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aM&4 == 0 {
		goto y
	}
	Fn2054(m, d, l0)
	a = m.M
y:
	b = d
	goto n
v:
	if 1073741823 < q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
z:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = p
	goto x
g:
	if i != 0 {
		goto d
	}
	ab = l3 + 8
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aR < 1 {
		goto d
	}
	y = aa
	z = l3 + 16
	ac = 0
A:
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
B:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
C:
	aS = m.G0
	l = aS - 16
	m.G0 = l
	aT = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aT != 19646544 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if af != -1 {
		B = af
		goto i
	}
D:
	ag = Fn2347(m, c)
	a = m.M
	if ag != -1 {
		B = ag
		goto i
	}
	g = Fn4477(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if aU == ah {
		goto E
	}
	Fn4456(m, g)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		n = -1
		goto c
	}
	A = -1
	ar = aq + A
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		n = A
		goto c
	}
	Fn2323(m, f)
	a = m.M
	n = A
c:
	m.G0 = l + 16
	if n <= -1 {
		goto F
	}
	as = 4
	at = ac + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a1 <= at {
		goto d
	}
	y = y + as
	z = z + as
	ac = at
	goto A
q:
	aa = l1 + 4
	goto g
p:
	aO = m.G0
	r = aO - 16
	m.G0 = r
	U = Fn2340(m, k, 19715004, r+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	if W != 0 {
		goto f
	}
	Fn2323(m, s)
	a = m.M
f:
	m.G0 = r + 16
	if U < 0 {
		goto r
	}
	if U != 0 {
		aP = Fn1983(m, b, k, 1, 0)
		a = m.M
		x = aP
		goto h
	}
	aQ = Fn1997(m, b, k, 1)
	a = m.M
	x = aQ
	goto h
d:
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+3836)))
	az = ay + 4
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	C = b + -8
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	aB = b + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA | a2&3
	aC = ax + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = ay
	*(*int32)(unsafe.Add(a, uint32(az))) = C
	e = b
	goto a
F:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		e = au
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		e = au
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
i:
	aY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aY != 19614452 {
		goto G
	}
	aZ = Fn1961(m, b, c, B, f)
	a = m.M
	n = aZ
	goto c
E:
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ai != 19614240 {
		goto H
	}
	ak = 17017318
	al = ah
I:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	aX = Fn4454(m, al, ak, l)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
	goto e
H:
	aV = Fn2866(m, ai, 19614240)
	a = m.M
	if aV != 0 {
		goto J
	}
	aj = 17017359
K:
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = aj
	al = aW
	goto I
J:
	aj = 17017318
	goto K
G:
	a0 = Fn1962(m, b, c, B, f)
	a = m.M
	n = a0
	goto c
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, G, j, k, H, I, J, l, K, au, L, n, o, f, av, N int32
	var p, q, O, P, Q, r, R, aw, S, s, t, ax, b, u, T, v int32
	var w, U, V, W, x, X, ay, Y, y, z, Z, aa, ab, A, B, ac int32
	var ad, az, ae, aA, af, ag, ah, C, D, ai, c, aj, d, ak, al, am int32
	var an, ao, ap, aq, aB, aC, aD, aE, ar, E, as, F, g, e, at, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19614920 {
		goto o
	}
	G = 19614920
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto p
	}
	k = i
q:
	if k != G {
		goto r
	}
	o = 1
g:
	if o == 0 {
		return 19620436
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 19614240 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if av&536870912 != 0 {
		goto c
	}
	N = 19614240
	p = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if p != 0 {
		goto s
	}
	q = f
t:
	if q != N {
		goto u
	}
	t = 1
h:
	if t != 0 {
		goto c
	}
	return 19620436
d:
	o = n
	goto g
p:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if J < 1 {
		n = I
		goto d
	}
	l = j + 16
	K = J
v:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if au == G {
		goto w
	}
	L = K + -1
	if L == 0 {
		n = I
		goto d
	}
	l = l + 4
	K = L
	goto v
x:
	n = 0
	goto d
r:
	H = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if H != 0 {
		k = H
		goto q
	}
	goto x
w:
	o = 1
	goto g
c:
	if l2&-2 == 2 {
		goto y
	}
	return 19620436
e:
	t = s
	goto h
s:
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if Q < 1 {
		s = P
		goto e
	}
	r = p + 16
	R = Q
z:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if aw == N {
		goto A
	}
	S = R + -1
	if S == 0 {
		s = P
		goto e
	}
	r = r + 4
	R = S
	goto z
B:
	s = 0
	goto e
u:
	O = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if O != 0 {
		q = O
		goto t
	}
	goto B
A:
	t = 1
	goto h
y:
	ax = *(*int32)(unsafe.Add(a, _consts[36]))
	b = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if b == 0 {
		return 0
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 19614920 {
		goto C
	}
	T = 19614920
	v = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if v != 0 {
		goto D
	}
	w = u
E:
	if w != T {
		goto F
	}
	z = 1
i:
	if z == 0 {
		h = b
		goto a
	}
C:
	if l2 != 2 {
		goto j
	}
	if b != 19571624 {
		goto j
	}
	return 19571624
a:
	return h
f:
	z = y
	goto i
D:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if W < 1 {
		y = V
		goto f
	}
	x = v + 16
	X = W
G:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay == T {
		goto H
	}
	Y = X + -1
	if Y == 0 {
		y = V
		goto f
	}
	x = x + 4
	X = Y
	goto G
I:
	y = 0
	goto f
F:
	U = *(*int32)(unsafe.Add(a, uint32(w+128)))
	if U != 0 {
		w = U
		goto E
	}
	goto I
H:
	z = 1
	goto i
j:
	if l2 != 3 {
		goto J
	}
	if b == 19571608 {
		return 19571608
	}
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	ab = 32
	A = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	B = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	if A|B == 0 {
		goto l
	}
	ac = 52
	ad = l1 + ac
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = l0 + ac
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 0
	ag = base.B2i32(A == af)
	ah = base.B2i32(B == af)
	C = A
	D = B
K:
	ai = 0
	if ag&1 != 0 {
		g = ai
		goto b
	}
	if ah&1 != 0 {
		g = ai
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
L:
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
M:
	al = Fn2344(m, c, d, 2)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto n
	}
	Fn2323(m, d)
	a = m.M
n:
	aq = 0
	if al < aq {
		h = aq
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aB != aA {
		goto N
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aC == az {
		goto O
	}
N:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn4467(m, aE, 16860955)
	a = m.M
	return aD
b:
	if g == base.B2i32(l2 == 2) {
		goto P
	}
	e = 19571624
Q:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = at + 1
	h = e
	goto a
l:
	g = 1
	goto b
O:
	if al == 0 {
		g = 0
		goto b
	}
	ar = 8
	E = *(*int32)(unsafe.Add(a, uint32(C+ar)))
	as = 0
	F = *(*int32)(unsafe.Add(a, uint32(D+ar)))
	if E|F != 0 {
		ag = base.B2i32(E == as)
		ah = base.B2i32(F == as)
		C = E
		D = F
		goto K
	}
	goto l
P:
	e = 19571608
	goto Q
}
func Fn2216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ca, az, aA, cb, aB, H, s, cc, cd, ce, aC, i, cf, cg, ch, ci int32
	var cj, ck, t, cl, aD, aE, aF, aG, cm, I, J, aH, cn, u, aI, aJ int32
	var co, aK, e, aL, cp, aM, cq, aN, cr, cs, ct, cu, cv, cw, cx, aO int32
	var aP, o, f, d, cy, v, aQ, aR, aS, cz, cA, K, w, aT, L, aU int32
	var aV, cB, cC, aW, cD, aX, x, y, z, cE, cF, cG, cH, cI, cJ, A int32
	var cK, B, cL, aY, N, cM, aZ, cN, O, P, Q, a0, a1, cO, a2, a3 int32
	var cP, j, a4, a5, a6, a7, a8, k, a9, ba, cQ, C, bb, cR, cS, cT int32
	var R, S, bc, bd, T, be, bf, cU, bg, bh, bi, cV, cW, U, V, W int32
	var bj, bk, cX, bl, bm, D, cY, X, p, bn, bo, bp, Y, Z, aa, bq int32
	var br, cZ, bs, bt, ab, ac, bu, ad, ae, bv, c0, bw, bx, b, g, af int32
	var ag, c1, E, c2, by, ah, c3, bz, c4, ai, aj, ak, bA, bB, c5, bC int32
	var bD, c6, l, bE, bF, bG, bH, bI, n, bJ, bK, c7, F, bL, c8, c9 int32
	var da, al, am, bM, bN, an, bO, bP, db, bQ, bR, bS, dc, dd, ao, ap int32
	var aq, bT, bU, de, bV, bW, G, df, ar, q, bX, bY, bZ, as, at, au int32
	var b0, b1, dg, b2, b3, av, aw, b4, ax, ay, b5, dh, b6, b7, c, h int32
	var b8, r, di, b9 int32
	_, _ = ct, cx
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = l2
	if l2 != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	az = 0
	x = ca
	y = az
	z = az
e:
	cE = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if cE == x {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cF, 16883596)
	a = m.M
	return -1
n:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if l2 < 1 {
		o = aA
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aB = l2
	H = aA
	s = 0
p:
	cc = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+87))))
	if cd&2 == 0 {
		aC = l1 + 16
		goto q
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aC = ce
q:
	i = *(*int32)(unsafe.Add(a, uint32(aC+s)))
	cf = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf+87))))
	if cg&1 != 0 {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ch, 16809159)
	a = m.M
	return -1
h:
	if 0 <= o {
		goto s
	}
	return -1
t:
	o = aO
	goto h
r:
	if i != 0 {
		goto u
	}
	Fn4503(m, 16937622, 714)
	a = m.M
i:
	aK = -1
v:
	e = aK
j:
	if e != -1 {
		goto w
	}
	aL = 0
	cp = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, uint32(cp+88)))
	if aM == aL {
		aN = aL
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = cq
x:
	if aN == 0 {
		goto k
	}
	return -1
y:
	cu = base.I32_div_s(int32(2147483647), H)
	if e <= cu {
		goto z
	}
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[3]))
	cx = Fn4454(m, cw, 16945658, cv)
	a = m.M
	return -1
k:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	ct = Fn4454(m, cs, 16984371, cr)
	a = m.M
	return -1
w:
	if 0 < e {
		goto y
	}
	goto k
u:
	ci = *(*int32)(unsafe.Add(a, uint32(i+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci+87))))
	if cj&1 == 0 {
		ck = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ck, 16928100)
		a = m.M
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if !(15 < uint32(t)) {
		cl = *(*int32)(unsafe.Add(a, uint32(i+12)))
		e = cl * (1 - t&3)
		goto j
	}
	aD = 3
	aE = int32(uint32(t) >> (uint(aD) % 32))
	aF = t & aD
	aG = aE<<2 + i
	cm = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	I = cm
	J = aG + 4
	aH = aE + -1
A:
	if 3 < uint32(I) {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	u = cn | I<<30
	aI = aH + -1
	if 0 < aI {
		I = u
		J = J + -4
		aH = aI
		goto A
	}
	if u < 0 {
		goto B
	}
	e = u * (1 - aF)
	goto j
f:
	co = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, co, 16800745)
	a = m.M
	goto i
B:
	if uint32(aF) < 2 {
		goto f
	}
	aJ = -2147483648
	if u == aJ {
		aK = aJ
		goto v
	}
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(cb+s))) = e
	aO = e * H
	aP = aB + -1
	if aP != 0 {
		aB = aP
		H = aO
		s = s + 4
		goto p
	}
	goto t
s:
	f = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(f+d<<2+-4))) = cy
	v = d + -2
	if v < 0 {
		x = o
		y = f
		z = d
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if d&1 != 0 {
		K = v
		goto C
	}
	aR = 2
	aS = d<<(uint(aR)%32) + -4
	cz = *(*int32)(unsafe.Add(a, uint32(aQ+aS)))
	cA = *(*int32)(unsafe.Add(a, uint32(f+aS)))
	*(*int32)(unsafe.Add(a, uint32(f+v<<(uint(aR)%32)))) = cz * cA
	K = d + -3
C:
	if v == 0 {
		x = o
		y = f
		z = d
		goto e
	}
	w = K << 2
	aT = K + 1
D:
	L = f + w
	aU = aQ + w
	aV = 4
	cB = *(*int32)(unsafe.Add(a, uint32(aU+aV)))
	cC = *(*int32)(unsafe.Add(a, uint32(L+aV)))
	aW = cB * cC
	*(*int32)(unsafe.Add(a, uint32(L))) = aW
	cD = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(L+-4))) = cD * aW
	aX = aT + -2
	if aX != 0 {
		w = w + -8
		aT = aX
		goto D
	}
	x = o
	y = f
	z = d
	goto e
o:
	switch z {
	case 0:
		r = 14
		goto g
	case 1:
		goto E
	default:
	}
	A = 0
	cK = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if cK != 0 {
		b = A
		goto a
	}
	switch int32(2) {
	case 0:
		goto F
	default:
		b = A
	case 2:
		goto G
	case 5:
		goto H
	}
a:
	g = b
c:
	if g != 0 {
		goto I
	}
	af = A
J:
	ag = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if c1 != 0 {
		c = ag
		goto b
	}
	switch int32(5) {
	case 0:
		goto K
	default:
		c = ag
	case 2:
		goto L
	case 5:
		goto M
	}
b:
	h = c
d:
	if h != 0 {
		goto N
	}
	b8 = af
O:
	r = b8
g:
	di = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if di != 0 {
		goto P
	}
	b9 = r
Q:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = b9
	return 0
E:
	cG = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if cH == 1 {
		goto R
	}
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if cI != cJ {
		r = 0
		goto g
	}
R:
	r = 6
	goto g
F:
	D = 1
	cY = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if cY == 0 {
		b = D
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X == 0 {
		b = D
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if p+-1 < 0 {
		b = D
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bo = p<<2 + -4
	bp = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Y = bp
	Z = bn + bo
	aa = X + bo
	bq = p
S:
	br = *(*int32)(unsafe.Add(a, uint32(Z)))
	if br < 2 {
		goto T
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cZ != Y {
		goto U
	}
T:
	bs = -4
	bt = bq + -1
	if 0 < bt {
		Y = br * Y
		Z = Z + bs
		aa = aa + bs
		bq = bt
		goto S
	}
	b = D
	goto a
H:
	cP = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if cP != 0 {
		goto V
	}
	g = 1
	goto c
G:
	B = 1
	cL = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if cL == 0 {
		b = B
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aY == 0 {
		b = B
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if N+-1 < 0 {
		b = B
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aZ = N<<2 + -4
	cN = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	O = cN
	P = cM + aZ
	Q = aY + aZ
	a0 = N
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a1 < 2 {
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cO != O {
		g = 0
		goto c
	}
X:
	a2 = -4
	a3 = a0 + -1
	if 0 < a3 {
		O = a1 * O
		P = P + a2
		Q = Q + a2
		a0 = a3
		goto W
	}
	b = B
	goto a
V:
	j = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a4 != 0 {
		goto Y
	}
	if j < 2 {
		b = 1
		goto a
	}
	a5 = j & 3
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	a7 = 0
	if uint32(j) < 4 {
		bc = a7
		bd = a7
		goto Z
	}
	a8 = 0
	k = a6
	a9 = a8
	ba = a8
aa:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)))
	C = 1
	bb = 4
	cR = *(*int32)(unsafe.Add(a, uint32(k+bb)))
	cS = *(*int32)(unsafe.Add(a, uint32(k+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(k+12)))
	R = a9 + base.B2i32(C < cQ) + base.B2i32(C < cR) + base.B2i32(C < cS) + base.B2i32(C < cT)
	S = ba + bb
	if j&2147483644 != S {
		k = k + 16
		a9 = R
		ba = S
		goto aa
	}
	if a5 == 0 {
		bi = R
		goto ab
	}
	bc = R
	bd = S
Z:
	T = a6 + bd<<2
	be = a5
	bf = bc
ac:
	cU = *(*int32)(unsafe.Add(a, uint32(T)))
	bg = bf + base.B2i32(1 < cU)
	bh = be + -1
	if bh != 0 {
		T = T + 4
		be = bh
		bf = bg
		goto ac
	}
	bi = bg
ab:
	g = base.B2i32(bi < 2)
	goto c
Y:
	if !(1 <= j) {
		g = 1
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	cW = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	U = cW
	V = cV
	W = a4
	bj = j
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if bk < 2 {
		goto ae
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if cX != U {
		b = A
		goto a
	}
ae:
	bl = 4
	bm = bj + -1
	if bm != 0 {
		U = bk * U
		V = V + bl
		W = W + bl
		bj = bm
		goto ad
	}
	g = 1
	goto c
U:
	ab = 1
	if p < ab {
		b = ab
		goto a
	}
	ac = X
	bu = p
	ad = bn
	ae = bp
af:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bv < 2 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c0 == ae {
		goto l
	}
	g = 0
	goto c
ag:
	b = ab
	goto a
l:
	bw = 4
	bx = bu + -1
	if bx != 0 {
		ac = ac + bw
		bu = bx
		ad = ad + bw
		ae = bv * ae
		goto af
	}
	goto ag
I:
	af = 2
	goto J
K:
	G = 1
	df = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if df == 0 {
		c = G
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar == 0 {
		c = G
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if q+-1 < 0 {
		c = G
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bY = q<<2 + -4
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	as = bZ
	at = bX + bY
	au = ar + bY
	b0 = q
ah:
	b1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if b1 < 2 {
		goto ai
	}
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if dg != as {
		goto aj
	}
ai:
	b2 = -4
	b3 = b0 + -1
	if 0 < b3 {
		as = b1 * as
		at = at + b2
		au = au + b2
		b0 = b3
		goto ah
	}
	c = G
	goto b
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if c6 != 0 {
		goto ak
	}
	h = 1
	goto d
L:
	E = 1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if c2 == 0 {
		c = E
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if by == 0 {
		c = E
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ah+-1 < 0 {
		c = E
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bz = ah<<2 + -4
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ai = c4
	aj = c3 + bz
	ak = by + bz
	bA = ah
al:
	bB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bB < 2 {
		goto am
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c5 != ai {
		h = 0
		goto d
	}
am:
	bC = -4
	bD = bA + -1
	if 0 < bD {
		ai = bB * ai
		aj = aj + bC
		ak = ak + bC
		bA = bD
		goto al
	}
	c = E
	goto b
ak:
	l = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bE != 0 {
		goto an
	}
	if l < 2 {
		c = 1
		goto b
	}
	bF = l & 3
	bG = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bH = 0
	if uint32(l) < 4 {
		bM = bH
		bN = bH
		goto ao
	}
	bI = 0
	n = bG
	bJ = bI
	bK = bI
ap:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)))
	F = 1
	bL = 4
	c8 = *(*int32)(unsafe.Add(a, uint32(n+bL)))
	c9 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	da = *(*int32)(unsafe.Add(a, uint32(n+12)))
	al = bJ + base.B2i32(F < c7) + base.B2i32(F < c8) + base.B2i32(F < c9) + base.B2i32(F < da)
	am = bK + bL
	if l&2147483644 != am {
		n = n + 16
		bJ = al
		bK = am
		goto ap
	}
	if bF == 0 {
		bS = al
		goto aq
	}
	bM = al
	bN = am
ao:
	an = bG + bN<<2
	bO = bF
	bP = bM
ar:
	db = *(*int32)(unsafe.Add(a, uint32(an)))
	bQ = bP + base.B2i32(1 < db)
	bR = bO + -1
	if bR != 0 {
		an = an + 4
		bO = bR
		bP = bQ
		goto ar
	}
	bS = bQ
aq:
	h = base.B2i32(bS < 2)
	goto d
an:
	if !(1 <= l) {
		h = 1
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	ao = dd
	ap = dc
	aq = bE
	bT = l
as:
	bU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bU < 2 {
		goto at
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if de != ao {
		c = ag
		goto b
	}
at:
	bV = 4
	bW = bT + -1
	if bW != 0 {
		ao = bU * ao
		ap = ap + bV
		aq = aq + bV
		bT = bW
		goto as
	}
	h = 1
	goto d
aj:
	av = 1
	if q < av {
		c = av
		goto b
	}
	aw = ar
	b4 = q
	ax = bX
	ay = bZ
au:
	b5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if b5 < 2 {
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dh == ay {
		goto m
	}
	h = 0
	goto d
av:
	c = av
	goto b
m:
	b6 = 4
	b7 = b4 + -1
	if b7 != 0 {
		aw = aw + b6
		b4 = b7
		ax = ax + b6
		ay = b5 * ay
		goto au
	}
	goto av
N:
	b8 = af | 4
	goto O
P:
	b9 = r&9 | 16
	goto Q
}
func Fn2236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, g, r, l, U, V, W, X, c, Y, Z, s, h, i, aa, ab int32
	var t, u, n, v, w, ac, ad, x, y, d, z, ae, o, A, af, ag int32
	var B, j, k, ah, ai, C, D, p, E, F, aj, ak, G, H, e, I int32
	var al, b, J, K, L, N, O, P, Q, q, R, am, S, an, f int32
	_ = X
	T = m.G0
	g = T - 16
	m.G0 = g
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = r & 655
	switch l + -1 {
	case 0, 2:
		c = 0
		goto a
	case 1, 4, 5, 6:
		goto d
	case 3:
		goto i
	case 7:
		goto j
	default:
	}
	switch l + -128 {
	case 0:
		goto k
	case 1:
		goto d
	case 2:
		goto l
	default:
	}
	if l == 642 {
		goto m
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	X = Fn4454(m, W, 16815080, g)
	a = m.M
	f = V
b:
	m.G0 = g + 16
	return f
a:
	if r&512 == 0 {
		goto n
	}
	if l3 != 0 {
		goto o
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, Z, 16806957)
	a = m.M
	f = Y
	goto b
m:
	c = 943
	goto a
k:
	c = 942
	goto a
j:
	c = 941
	goto a
i:
	c = 940
	goto a
l:
	c = 939
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = J
	if l1 == J {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	if l2 == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < L {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = L + 1
f:
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = *(*int32)(unsafe.Add(a, uint32(N+3836)))
	P = O + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	q = b + -8
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	R = b + -4
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q | am&3
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	S = N + 3824
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	f = b
	goto b
n:
	if l3 == 0 {
		goto p
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ag, 16881491)
	a = m.M
	f = af
	goto b
o:
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if i == s {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45]))) = ab + -1
	Fn2386(m, i)
	a = m.M
	o = i
r:
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
s:
	*(*int32)(unsafe.Add(a, uint32(o+28))) = l3
	b = o
	goto c
q:
	t = 19618476
	u = 0
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	v = *(*int32)(unsafe.Add(a, _consts[47]))
	if n&4 == u {
		y = v
		goto t
	}
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	ac = *(*int32)(unsafe.Add(a, uint32(w+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = ac + ad
	y = v + x<<2 + (x+3)&-4 + 4
t:
	d = Fn4589(m, y, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != u))<<3)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = t
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = z + 1
u:
	Fn2386(m, d)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if ae&4 == 0 {
		goto g
	}
	Fn2054(m, d, t)
	a = m.M
g:
	if d == 0 {
		f = s
		goto b
	}
	o = d
	goto r
p:
	B = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	if k != B {
		ah = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = ah
		ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
		*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43]))) = ai + -1
		Fn2386(m, k)
		a = m.M
		b = k
		goto c
	}
	C = 19618264
	D = 0
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	E = *(*int32)(unsafe.Add(a, _consts[40]))
	if p&4 == D {
		H = E
		goto v
	}
	F = *(*int32)(unsafe.Add(a, _consts[41]))
	aj = *(*int32)(unsafe.Add(a, uint32(F+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = aj + ak
	H = E + G<<2 + (G+3)&-4 + 4
v:
	e = Fn4589(m, H, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != D))<<3)
	a = m.M
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = C
	I = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = I + 1
w:
	Fn2386(m, e)
	a = m.M
	al = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if al&4 == 0 {
		goto h
	}
	Fn2054(m, e, C)
	a = m.M
h:
	if e == 0 {
		f = B
		goto b
	}
	b = e
	goto c
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, d, s, V, t, h, W, X, g, u, v, w, e, Y, k int32
	var x, i, y, z, A, B, C, Z, aa, ab, ac, f, D, ad, E, ae int32
	var af, F, ag, l, n, G, H, j, ah, I, o, J, p, K, ai, q int32
	var r, L, N, O, P, aj, ak, Q, al, am, R, an, ao, S, ap, T int32
	var aq, ar, c int32
	_, _, _ = ac, ao, ar
	U = m.G0
	b = U - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if l2 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if s == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if V == 0 {
		goto d
	}
	t = d + 88
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	g = Fn3310(m, 16794442)
	a = m.M
	if g == W {
		goto e
	}
	Fn4458(m, d, X, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	if h == 0 {
		goto b
	}
	w = d + 88
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	if e != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h
c:
	c = -1
a:
	m.G0 = b + 48
	return c
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if Z&16 != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = Fn4454(m, ab, 17024118, b)
	a = m.M
	goto c
b:
	goto c
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if Y == 0 {
		goto i
	}
	k = d + 88
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	Fn1187(m, e, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	if i == x {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d+88))) = h
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < D {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = D + 1
j:
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	E = b + 44
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	af = Fn3312(m, ad, ae, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = af
	F = *(*int32)(unsafe.Add(a, uint32(f+76)))
	if F == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, ag, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		c = l
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		c = l
		goto a
	}
	Fn2323(m, n)
	a = m.M
	c = l
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if ah == 0 {
		goto l
	}
	I = Fn3380(m, j, 0)
	a = m.M
	if I != 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		c = -1
		goto a
	}
	p = -1
	K = J + p
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		c = p
		goto a
	}
	Fn2323(m, o)
	a = m.M
	c = p
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if aj == 0 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = ak
o:
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	if l2 != 0 {
		goto p
	}
	T = 16869585
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	ar = Fn4454(m, aq, 17017051, b+32)
	a = m.M
	goto c
m:
	ai = *(*int32)(unsafe.Add(a, uint32(f+36)))
	q = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, l0, I, l2)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		c = q
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		c = q
		goto a
	}
	Fn2323(m, r)
	a = m.M
	c = q
	goto a
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(f+72)))
	if al != 0 {
		S = Q
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	if l2 != 0 {
		goto r
	}
	R = 16869585
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = Fn4454(m, an, 17017106, b+16)
	a = m.M
	goto c
r:
	R = 16851114
	goto s
p:
	T = 16851114
	goto q
}
func Fn2374(m *base.Module, l0 int32) int32 {
	a := m.M
	var aD, t, aE, aF, F, h, G, aG, aH, H, aI, I, z, J, p, K int32
	var aJ, L, N, d, O, aK, P, aL, Q, aM, aN, aO, k, R, aP, aQ int32
	var S, A, aR, q, l, aS, e, u, aT, B, T, aU, aV, aW, U, V int32
	var C, W, aX, aY, i, j, X, Y, n, Z, aa, ab, aZ, a0, a1, r int32
	var o, v, ac, ad, ae, af, s, f, ag, ah, a2, a3, ai, w, aj, ak int32
	var D, al, am, g, an, ao, ap, a4, a5, a6, aq, a7, a8, ar, c, as int32
	var at, x, au, a9, ba, av, bb, bc, aw, ax, bd, be, ay, y, az, aA int32
	var E, aB, aC, b int32
	_, _, _, _, _ = aU, aV, aX, aY, bc
	aD = m.G0
	t = aD - 16
	m.G0 = t
	if l0 != 0 {
		goto v
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(aF+56)))
	if F == aE {
		goto f
	}
	h = F
w:
	G = int32(*(*int8)(unsafe.Add(a, uint32(h+38))))
	if 2 < G {
		goto g
	}
	if G != 1 {
		goto x
	}
	z = h
h:
	if z != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	p = Fn4086(m, J)
	a = m.M
	if p != 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if K == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if aJ == 0 {
		goto d
	}
	b = 0
a:
	m.G0 = t + 16
	return b
e:
	if g != 0 {
		goto z
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if ap == an {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if a4 != 0 {
		ar = an
		goto i
	}
A:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, ao, a6, 16896653)
	a = m.M
	c = a5
j:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto k
	}
	Fn2323(m, g)
	a = m.M
k:
	x = 0
	if c == x {
		b = x
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if a9&2 != 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(au+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	av = 0
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = Fn4454(m, bb, 17023078, t)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		b = av
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax == 0 {
		goto l
	}
	b = av
	goto a
v:
	d = Fn2867(m, l0, 19700100)
	a = m.M
	if d != 0 {
		goto C
	}
	O = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(aK+88)))
	if P == O {
		Q = O
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aL
D:
	if Q == 0 {
		goto E
	}
	b = 0
	goto a
d:
	N = Fn4084(m)
	a = m.M
	if N != 0 {
		g = N
		goto e
	}
	b = 0
	goto a
f:
	z = 0
	goto h
g:
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if I != 0 {
		h = I
		goto w
	}
	goto f
x:
	aG = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	H = aH & -2
	aI = *(*int32)(unsafe.Add(a, uint32(H+120)))
	if uint32(aG) < uint32(H+aI<<1+128) {
		goto g
	}
	z = h
	goto h
y:
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
	g = p
	goto e
C:
	aO = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(R+85))))
	if aP&8 == aO {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R+28)))
	S = *(*int32)(unsafe.Add(a, uint32(d+aQ)))
	if S != 0 {
		goto G
	}
F:
	A = 0
	aR = Fn889(m, k, d, A, A, A)
	a = m.M
	j = aR
H:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	Fn2323(m, d)
	a = m.M
m:
	n = 0
	if j == n {
		b = n
		goto a
	}
	if j != 0 {
		goto I
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if ab == Z {
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if aZ != 0 {
		s = Z
		goto c
	}
J:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, aa, a1, 16896653)
	a = m.M
	f = a0
n:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto o
	}
	Fn2323(m, j)
	a = m.M
o:
	if f == 0 {
		b = n
		goto a
	}
	if f == 0 {
		goto K
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+87))))
	if a3&2 != 0 {
		goto L
	}
K:
	Fn4503(m, 16937432, 3235)
	a = m.M
	D = -1
p:
	if D != 0 {
		goto M
	}
	b = f
	goto a
E:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aN, 16941844)
	a = m.M
	b = aM
	goto a
G:
	q = 0
	l = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, q, q, q)
	a = m.M
	aS = m.G0
	e = aS - 64
	m.G0 = e
	u = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l != 0 {
		goto N
	}
	if u == 0 {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if aT != 0 {
		i = 0
		goto b
	}
O:
	B = 0
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == B {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aU = Fn4459(m, k, T, 16854222, e+16)
	a = m.M
	i = B
b:
	m.G0 = e + 64
	j = i
	goto H
N:
	if u == 0 {
		i = l
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if aW == 0 {
		i = l
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto q
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto q
	}
	Fn2323(m, l)
	a = m.M
q:
	C = 0
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == C {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = d
	aX = Fn4489(m, k, W, 16794399, e+48)
	a = m.M
	i = C
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	aV = Fn4459(m, k, T, 16854176, e)
	a = m.M
	i = B
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	aY = Fn4489(m, k, W, 16794356, e+32)
	a = m.M
	i = C
	goto b
c:
	f = s
	goto n
I:
	r = 0
	o = Fn1692(m, r)
	a = m.M
	if o == r {
		s = r
		goto c
	}
	v = Fn1709(m, o, j)
	a = m.M
	if v != 0 {
		goto R
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		s = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		s = r
		goto c
	}
	Fn2323(m, o)
	a = m.M
	f = 0
	goto n
R:
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = af
	if af != 0 {
		goto r
	}
	Fn2323(m, v)
	a = m.M
r:
	s = o
	goto c
M:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		b = n
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		b = n
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = n
	goto a
L:
	ai = 0
	w = Fn1720(m, f, ai, ai)
	a = m.M
	if w == 0 {
		D = -1
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto s
	}
	Fn2323(m, w)
	a = m.M
s:
	D = 0
	goto p
i:
	c = ar
	goto j
z:
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq == 19611248 {
		goto S
	}
	if aq != 19614240 {
		goto T
	}
S:
	a7 = Fn1993(m, g)
	a = m.M
	c = a7
	goto j
T:
	a8 = Fn610(m, g, 19715004)
	a = m.M
	ar = a8
	goto i
l:
	Fn2323(m, c)
	a = m.M
	b = 0
	goto a
B:
	if c == 0 {
		goto U
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+87))))
	if be&2 != 0 {
		goto V
	}
U:
	Fn4503(m, 16937432, 3235)
	a = m.M
	E = -1
t:
	if E == 0 {
		b = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		b = x
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		b = x
		goto a
	}
	goto l
V:
	ay = 0
	y = Fn1720(m, c, ay, ay)
	a = m.M
	if y == 0 {
		E = -1
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto u
	}
	Fn2323(m, y)
	a = m.M
u:
	E = 0
	goto t
}
func Fn2429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e1, u, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, cE, bA, fA, bB, fB, cF, fC, aW, fD, x, d, fE int32
	var cG, aa, y, b, aX, cH, bC, bD, aY, cI, cJ, aZ, D, ab, cK, a0 int32
	var bE, cL, a1, a2, v, cM, bF, a3, ac, cN, cO, cP, L, q, ad, cQ int32
	var cR, bG, cS, cT, ae, a4, U, V, bH, bI, cU, a5, cV, cW, cX, cY int32
	var cZ, c0, c1, fF, fG, c2, fH, c3, c4, c5, a6, j, E, c6, c7, c8 int32
	var F, G, af, ag, bJ, c9, da, ah, db, W, dc, ai, bK, fI, bL, bM int32
	var bN, dd, aj, N, fJ, ak, fK, al, de, fL, am, fM, bO, df, dg, dh int32
	var O, a7, fN, di, bP, bQ, an, bR, fO, ao, dj, ap, dk, aq, bS, fP int32
	var bT, bU, bV, dl, ar, P, fQ, as, fR, at, dm, fS, au, fT, bW, dn int32
	var bX, do, dp, dq, dr, fU, f, k, h, o, r, av, bY, ds, dt, du int32
	var dv, bZ, a8, dw, dx, dy, dz, a9, ba, dA, bb, fV, dB, fW, dC, fX int32
	var fY, b0, b1, b2, b3, dD, fZ, b4, dE, b5, dF, dG, bc, B, f0, f1 int32
	var dH, f2, f3, dI, dJ, b6, dK, f4, bd, f5, z, e, f6, dL, aw, A int32
	var c, be, dM, b7, b8, bf, dN, dO, bg, H, ax, dP, bh, b9, dQ, bi int32
	var bj, w, dR, ca, bk, ay, dS, dT, dU, Q, s, az, dV, dW, cb, dX int32
	var dY, aA, bl, X, Y, cc, cd, dZ, bm, d0, d1, d2, d3, d4, d5, d6 int32
	var f7, f8, d7, f9, d8, d9, ea, bn, l, I, eb, ec, ed, J, K, aB int32
	var aC, ce, ee, ef, aD, eg, Z, eh, aE, cf, ga, cg, ch, ci, ei, aF int32
	var R, gb, aG, gc, aH, ej, gd, aI, ge, cj, ek, el, em, S, bo, gf int32
	var en, ck, cl, aJ, cm, gg, aK, eo, aL, ep, aM, cn, gh, co, cp, cq int32
	var eq, aN, T, gi, aO, gj, aP, er, gk, aQ, gl, cr, es, cs, et, eu int32
	var ev, ew, gm, g, n, i, p, t, aR, ct, ex, ey, ez, eA, cu, bp int32
	var eB, eC, eD, eE, bq, br, eF, bs, gn, eG, gp, eH, gq, gr, cv, cw int32
	var cx, cy, eI, gs, cz, eJ, cA, eK, eL, bt, C, gt, gu, eM, gv, eN int32
	var cB, gw, eO, gx int32
	var gy, gz, aS, eP, eQ, bu, bv, eR, eS, gA, gB, aT, eT, bw, cC, eU int64
	var gC, gD, aU, eV, eW, bx, by, eX, eY, gE, gF, aV, eZ, bz, cD, e0 int64
	_, _ = fB, f3
	e1 = m.G0
	u = e1 - 592
	m.G0 = u
	if l0 == 0 {
		goto i
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e2 == 0 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if e3 == 0 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	if e4 == 0 {
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	if e5 == 0 {
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if e6 == 0 {
		goto a
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	if e7 == 0 {
		goto a
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if e8 == 0 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+7))))
	if e9 == 0 {
		goto a
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if fa == 0 {
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+9))))
	if fb == 0 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+10))))
	if fc == 0 {
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+11))))
	if fd == 0 {
		goto a
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if fe == 0 {
		goto a
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	if ff == 0 {
		goto a
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	if fg == 0 {
		goto a
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	if fh == 0 {
		goto a
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if fi == 0 {
		goto a
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	if fj == 0 {
		goto a
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	if fk == 0 {
		goto a
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if fl == 0 {
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if fm == 0 {
		goto a
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	if fn == 0 {
		goto a
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	if fo == 0 {
		goto a
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	if fp == 0 {
		goto a
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if fq == 0 {
		goto a
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l0+25))))
	if fr == 0 {
		goto a
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+26))))
	if fs == 0 {
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0+27))))
	if ft == 0 {
		goto a
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0+28))))
	if fu == 0 {
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0+29))))
	if fv == 0 {
		goto a
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+30))))
	if fw == 0 {
		goto a
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0+31))))
	if fx == 0 {
		goto a
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if fy != 0 {
		goto i
	}
a:
	fz = 0
	cE = *(*int32)(unsafe.Add(a, _consts[50]))
	if cE == fz {
		goto i
	}
	if cE == 19624704 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = l0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 19624704
	bA = 16
	fA = m.G0
	bB = fA - bA
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = u
	fB = Fn2476(m, u+bA, 64, 17031883, u)
	a = m.M
	m.G0 = bB + bA
	if l1 == 0 {
		goto f
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if cF != 0 {
		goto F
	}
	fC = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(fC)
F:
	if cF^1 == 0 {
		goto f
	}
	aW = u + 80
	fD = m.G0
	x = fD - 160
	m.G0 = x
	if aW == 0 {
		goto n
	}
	if l1 == 0 {
		goto n
	}
	d = u + 590
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fE)
	if uint32(d) <= uint32(aW) {
		B = aW
		goto d
	}
	cG = x + -1
	aa = l1
	y = l2
	b = aW
G:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aX == 0 {
		B = b
		goto d
	}
	cH = aa + 1
	bC = aX & 255
	if bC == 37 {
		goto H
	}
	if uint32((aX+-32)&255) < 95 {
		goto I
	}
	if 13 < uint32(bC) {
		bD = b
		goto o
	}
	if int32(1)<<(uint(bC)%32)&9728 == 0 {
		bD = b
		goto o
	}
I:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aX)
	bD = b + 1
o:
	dF = cH
	dG = y
	bc = bD
J:
	if uint32(bc) < uint32(d) {
		aa = dF
		y = dG
		b = bc
		goto G
	}
	B = bc
d:
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(f0)
n:
	m.G0 = x + 160
	f1 = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(f1)
	dH = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if dH != 0 {
		goto K
	}
	f2 = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(f2)
K:
	if dH^1 == 0 {
		goto f
	}
	f3 = 0
	dI = *(*int32)(unsafe.Add(a, _consts[52]))
	dJ = *(*int32)(unsafe.Add(a, _consts[53]))
	if dJ != 0 {
		goto L
	}
	b6 = 990
M:
	m.T0[b6].(func(*base.Module, int32, int32))(m, u+16, dI)
	a = m.M
	m.T0[b6].(func(*base.Module, int32, int32))(m, u+80, dI)
	a = m.M
N:
	gx = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(gx)
f:
	m.G0 = u + 592
	return
i:
	if l1 == 0 {
		goto f
	}
	dK = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if dK != 0 {
		goto O
	}
	f4 = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(f4)
O:
	if dK^1 == 0 {
		goto f
	}
	bd = u + 80
	f5 = m.G0
	z = f5 - 160
	m.G0 = z
	if bd == 0 {
		goto p
	}
	if l1 == 0 {
		goto p
	}
	e = u + 590
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f6)
	if uint32(e) <= uint32(bd) {
		C = bd
		goto e
	}
	dL = z + -1
	aw = l1
	A = l2
	c = bd
P:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if be == 0 {
		C = c
		goto e
	}
	dM = aw + 1
	b7 = be & 255
	if b7 == 37 {
		goto Q
	}
	if uint32((be+-32)&255) < 95 {
		goto R
	}
	if 13 < uint32(b7) {
		b8 = c
		goto q
	}
	if int32(1)<<(uint(b7)%32)&9728 == 0 {
		b8 = c
		goto q
	}
R:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(be)
	b8 = c + 1
q:
	eK = dM
	eL = A
	bt = b8
S:
	if uint32(bt) < uint32(e) {
		aw = eK
		A = eL
		c = bt
		goto P
	}
	C = bt
e:
	gt = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(gt)
p:
	m.G0 = z + 160
	gu = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(gu)
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if eM != 0 {
		goto T
	}
	gv = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(gv)
T:
	if eM^1 == 0 {
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, _consts[53]))
	if eN != 0 {
		goto U
	}
	cB = 990
V:
	gw = 0
	eO = *(*int32)(unsafe.Add(a, _consts[52]))
	if l0 == gw {
		goto W
	}
	m.T0[cB].(func(*base.Module, int32, int32))(m, l0, eO)
	a = m.M
W:
	m.T0[cB].(func(*base.Module, int32, int32))(m, u+80, eO)
	a = m.M
	goto N
H:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if aY == 0 {
		B = b
		goto d
	}
	cI = aa + 2
	switch aY + -32 {
	case 0, 11:
		goto X
	default:
		aZ = cI
		D = 0
		ab = aY
	}
Y:
	if ab == 45 {
		goto Z
	}
	a0 = aZ
	bE = ab
aa:
	if bE != 48 {
		a1 = a0
		a2 = bE
		v = 32
		goto ab
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cL == 0 {
		B = b
		goto d
	}
	a1 = a0 + 1
	a2 = cL
	v = 48
ab:
	if uint32((a2+-49)&255) <= 8 {
		goto ac
	}
	L = a1
	q = 0
	ad = a2
ad:
	cQ = ad + -76
	switch (cQ<<7 | int32(uint32(cQ&254)>>1)) & 255 {
	case 0, 20, 23:
		goto ae
	default:
		ae = 100
		a4 = L
		U = ad
	case 16:
		goto af
	}
j:
	V = U & 255
	if V != 115 {
		goto ag
	}
	bH = y + 4
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if bI != 0 {
		goto ah
	}
	f = b
	k = q
	h = b
	o = v
	r = bH
b:
	av = f - h
	if uint32(av) < uint32(k) {
		goto ai
	}
	b5 = f
r:
	dF = a4
	dG = r
	bc = b5
	goto J
X:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if cJ == 0 {
		B = b
		goto d
	}
	aZ = aa + 3
	D = aY
	ab = cJ
	goto Y
Z:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if cK == 0 {
		B = b
		goto d
	}
	a0 = aZ + 1
	bE = cK
	goto aa
ac:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cM == 0 {
		B = b
		goto d
	}
	bF = cM
	a3 = a1 + 1
	ac = (a2 + -48) & 255
aj:
	cN = (bF + -48) & 255
	if !(uint32(cN) <= 9) {
		L = a3
		q = ac
		ad = bF
		goto ad
	}
	if uint32(ac) < 4194303 {
		goto ak
	}
	cO = ac
al:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cP != 0 {
		bF = cP
		a3 = a3 + 1
		ac = cO
		goto aj
	}
	B = b
	goto d
ak:
	cO = ac*10 + cN
	goto al
af:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bG == 0 {
		B = b
		goto d
	}
	cS = L + 1
	if bG == 108 {
		goto am
	}
	ae = ad
	a4 = cS
	U = bG
	goto j
ae:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cR == 0 {
		B = b
		goto d
	}
	ae = ad
	a4 = L + 1
	U = cR
	goto j
am:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if cT == 0 {
		B = b
		goto d
	}
	ae = 76
	a4 = L + 2
	U = cT
	goto j
ag:
	switch V + -100 {
	case 0, 5:
		goto an
	default:
	case 12:
		goto ao
	case 17, 20:
		goto ap
	}
	if uint32((U+-32)&255) <= 94 {
		goto aq
	}
	bP = b
s:
	f = bP
	k = q
	h = b
	o = v
	r = y
	goto b
ah:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if cU == 0 {
		f = b
		k = q
		h = b
		o = v
		r = bH
		goto b
	}
	a5 = 0
	cV = cU
ar:
	cW = b + a5
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(cV)
	cX = 1
	cY = a5 + cX
	if uint32(d) <= uint32(cW+cX) {
		goto as
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+1+a5))))
	if cZ&255 != 0 {
		a5 = cY
		cV = cZ
		goto ar
	}
as:
	f = b + cY
	k = q
	h = b
	o = v
	r = bH
	goto b
t:
	fU = 48
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(fU)
	f = bX + 1
	k = do
	h = dp
	o = dq
	r = dr
	goto b
u:
	an = 0
	bR = 1
	bw = eT
at:
	cC = 10
	eU = base.I64_div_u_s(bw, cC)
	fO = base.I32_wrap_i64(bw-eU*cC) | 48
	*(*uint8)(unsafe.Add(a, uint32(x+an))) = uint8(fO)
	ao = an + 1
	if uint64(bw) < uint64(cC) {
		goto au
	}
	if uint32(an) < 159 {
		an = ao
		bR = bR + 1
		bw = eU
		goto at
	}
au:
	dj = an + 0
	if 158 < uint32(dj) {
		f = b
		k = q
		h = b
		o = v
		r = O
		goto b
	}
	if bQ == 0 {
		ap = b
		goto av
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bQ)
	ap = b + 1
av:
	if uint32(d) <= uint32(ap) {
		f = ap
		k = q
		h = b
		o = v
		r = O
		goto b
	}
	if ao&3 == 0 {
		bV = ap
		dl = ao
		goto aw
	}
	dk = 0
	aq = ap
	bS = dk
ax:
	if uint32(d) <= uint32(aq) {
		bT = aq
		goto ay
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(cG+ao+bS))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(fP)
	bT = aq + 1
ay:
	bU = bS + -1
	if dk-bR&3 != bU {
		aq = bT
		bS = bU
		goto ax
	}
	bV = bT
	dl = ao + bU
aw:
	if uint32(dj) < 3 {
		f = bV
		k = q
		h = b
		o = v
		r = O
		goto b
	}
	ar = bV
	P = dl + -4
az:
	if uint32(d) <= uint32(ar) {
		as = ar
		goto aA
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+P+3))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(fQ)
	as = ar + 1
aA:
	if uint32(d) <= uint32(as) {
		at = as
		goto aB
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(x+P+2))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(fR)
	at = as + 1
aB:
	if uint32(d) <= uint32(at) {
		au = at
		goto aC
	}
	dm = 1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(x+P+dm))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(fS)
	au = at + dm
aC:
	if uint32(d) <= uint32(au) {
		bW = au
		goto aD
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(x+P))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(fT)
	bW = au + 1
aD:
	dn = 4
	if dn < P+dn {
		ar = bW
		P = P + -4
		goto az
	}
	f = bW
	k = q
	h = b
	o = v
	r = O
	goto b
an:
	dg = ae + -76
	switch (dg<<7 | int32(uint32(dg&254)>>1)) & 255 {
	case 0:
		goto aE
	default:
	}
	gB = int64(*(*int32)(unsafe.Add(a, uint32(y))))
	O = y + 4
	aT = gB
aF:
	if -1 < aT {
		goto aG
	}
	bQ = 45
	eT = 0 - aT
	goto u
k:
	if a6 != 0 {
		F = a6
		G = v
		goto v
	}
	switch V + -112 {
	case 0, 8:
		goto aH
	default:
		F = 0
		G = v
	}
v:
	if aS != 0 {
		goto aI
	}
	if D == 0 {
		af = j
		goto w
	}
	if uint32(d) <= uint32(j) {
		af = j
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(D)
	af = j + 1
w:
	if uint32(d) <= uint32(af) {
		f = af
		k = F
		h = j
		o = G
		r = E
		goto b
	}
	bX = af
	do = F
	dp = j
	dq = G
	dr = E
	goto t
ao:
	fF = *(*int32)(unsafe.Add(a, uint32(y)))
	fG = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fG)
	c2 = b + 1
	if uint32(d) <= uint32(c2) {
		c3 = c2
		goto aJ
	}
	fH = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(fH)
	c3 = b + 2
aJ:
	c4 = q + -2
	if uint32(q) < uint32(c4) {
		goto aK
	}
	c5 = c4
aL:
	a6 = c5
	j = c3
	E = y + 4
	aS = base.I64_extend_i32_u(fF)
	goto k
ap:
	c0 = ae + -76
	switch (c0<<7 | int32(uint32(c0&254)>>1)) & 255 {
	case 0:
		goto aM
	default:
	}
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	a6 = q
	j = b
	E = y + 4
	aS = gz
	goto k
aM:
	c1 = (y + 7) & -8
	gy = *(*int64)(unsafe.Add(a, uint32(c1)))
	a6 = q
	j = b
	E = c1 + 8
	aS = gy
	goto k
aK:
	c5 = 0
	goto aL
aH:
	if uint64(aS+-281474976710656) < 18446462603027808256 {
		goto aN
	}
	c6 = 12
aO:
	if V == 112 {
		goto aP
	}
	c7 = 2
aQ:
	if ab == 45 {
		goto aR
	}
	c8 = 48
aS:
	F = c7
	G = c8
	goto v
aN:
	c6 = 8
	goto aO
aP:
	c7 = c6
	goto aQ
aR:
	c8 = v
	goto aS
aI:
	eP = 16
	if V == 112 {
		goto aT
	}
	eQ = 10
aU:
	if V == 120 {
		goto aV
	}
	bu = eQ
aW:
	ag = 0
	bJ = 1
	bv = aS
aX:
	eR = base.I64_div_u_s(bv, bu)
	eS = bv - eR*bu
	c9 = base.I32_wrap_i64(eS)
	if uint64(eS) < 10 {
		goto aY
	}
	da = c9 + 55
aZ:
	*(*uint8)(unsafe.Add(a, uint32(x+ag))) = uint8(da)
	ah = ag + 1
	if uint64(bv) < uint64(bu) {
		goto a0
	}
	if uint32(ag) < 159 {
		ag = ah
		bJ = bJ + 1
		bv = eR
		goto aX
	}
a0:
	db = ag + 0
	if 158 < uint32(db) {
		f = j
		k = F
		h = j
		o = G
		r = E
		goto b
	}
	if D == 0 {
		W = j
		goto x
	}
	if uint32(d) <= uint32(j) {
		W = j
		goto x
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(D)
	W = j + 1
x:
	if uint32(d) <= uint32(W) {
		f = W
		k = F
		h = j
		o = G
		r = E
		goto b
	}
	if ah&3 == 0 {
		bN = W
		dd = ah
		goto a1
	}
	dc = 0
	ai = W
	bK = dc
a2:
	if uint32(d) <= uint32(ai) {
		bL = ai
		goto a3
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(cG+ah+bK))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(fI)
	bL = ai + 1
a3:
	bM = bK + -1
	if dc-bJ&3 != bM {
		ai = bL
		bK = bM
		goto a2
	}
	bN = bL
	dd = ah + bM
a1:
	if uint32(db) < 3 {
		f = bN
		k = F
		h = j
		o = G
		r = E
		goto b
	}
	aj = bN
	N = dd + -4
a4:
	if uint32(d) <= uint32(aj) {
		ak = aj
		goto a5
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+N+3))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(fJ)
	ak = aj + 1
a5:
	if uint32(d) <= uint32(ak) {
		al = ak
		goto a6
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(x+N+2))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(fK)
	al = ak + 1
a6:
	if uint32(d) <= uint32(al) {
		am = al
		goto a7
	}
	de = 1
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(x+N+de))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(fL)
	am = al + de
a7:
	if uint32(d) <= uint32(am) {
		bO = am
		goto a8
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(x+N))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(fM)
	bO = am + 1
a8:
	df = 4
	if df < N+df {
		aj = bO
		N = N + -4
		goto a4
	}
	f = bO
	k = F
	h = j
	o = G
	r = E
	goto b
aT:
	eQ = eP
	goto aU
aV:
	bu = eP
	goto aW
aY:
	da = c9 | 48
	goto aZ
aE:
	dh = (y + 7) & -8
	gA = *(*int64)(unsafe.Add(a, uint32(dh)))
	O = dh + 8
	aT = gA
	goto aF
aG:
	if aT != 0 {
		bQ = D
		eT = aT
		goto u
	}
	if D == 0 {
		a7 = b
		goto a9
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	a7 = b + 1
a9:
	if uint32(a7) < uint32(d) {
		bX = a7
		do = q
		dp = b
		dq = v
		dr = O
		goto t
	}
	f = a7
	k = q
	h = b
	o = v
	r = O
	goto b
aq:
	fN = 37
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(fN)
	di = b + 1
	if uint32(d) <= uint32(di) {
		bP = di
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(U)
	bP = b + 2
	goto s
ai:
	bY = k - av
	if uint32(d) <= uint32(f) {
		a8 = f
		goto ba
	}
	ds = -1
	dt = f ^ ds + d
	du = bY + ds
	if uint32(dt) < uint32(du) {
		goto bb
	}
	dv = du
bc:
	bZ = dv + 1
	if bZ == 0 {
		goto bd
	}
	base.MemoryFill(m, f, o, bZ)
bd:
	a8 = f + bZ
ba:
	if ab == 45 {
		goto g
	}
	if uint32(d) < uint32(a8) {
		goto g
	}
	if uint32(d) <= uint32(h+k) {
		goto g
	}
	if f == h {
		goto g
	}
	dw = av & 3
	if 4294967292 < uint32(h-f) {
		b1 = 1
		goto be
	}
	dx = 0
	dy = -4
	dz = h + dy
	a9 = dx
bf:
	ba = dz + k + a9
	dA = 3
	bb = dz + av + a9
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(bb+dA))))
	*(*uint8)(unsafe.Add(a, uint32(ba+dA))) = uint8(fV)
	dB = 2
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bb+dB))))
	*(*uint8)(unsafe.Add(a, uint32(ba+dB))) = uint8(fW)
	dC = 1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(bb+dC))))
	*(*uint8)(unsafe.Add(a, uint32(ba+dC))) = uint8(fX)
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(fY)
	b0 = a9 + -4
	if dx-av&dy != b0 {
		a9 = b0
		goto bf
	}
	if dw == 0 {
		goto bg
	}
	b1 = 1 - b0
be:
	b2 = f - b1
	b3 = h + (k - b1)
	dD = dw
bh:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	*(*uint8)(unsafe.Add(a, uint32(b3))) = uint8(fZ)
	b4 = -1
	dE = dD + b4
	if dE != 0 {
		b2 = b2 + b4
		b3 = b3 + b4
		dD = dE
		goto bh
	}
bg:
	if bY == 0 {
		goto g
	}
	base.MemoryFill(m, h, o, bY)
	b5 = a8
	goto r
bb:
	dv = dt
	goto bc
g:
	b5 = a8
	goto r
L:
	b6 = dJ
	goto M
Q:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if bf == 0 {
		C = c
		goto e
	}
	dN = aw + 2
	switch bf + -32 {
	case 0, 11:
		goto bi
	default:
		bg = dN
		H = 0
		ax = bf
	}
bj:
	if ax == 45 {
		goto bk
	}
	bh = bg
	b9 = ax
bl:
	if b9 != 48 {
		bi = bh
		bj = b9
		w = 32
		goto bm
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if dQ == 0 {
		C = c
		goto e
	}
	bi = bh + 1
	bj = dQ
	w = 48
bm:
	if uint32((bj+-49)&255) <= 8 {
		goto bn
	}
	Q = bi
	s = 0
	az = bj
bo:
	dV = az + -76
	switch (dV<<7 | int32(uint32(dV&254)>>1)) & 255 {
	case 0, 20, 23:
		goto bp
	default:
		aA = 100
		bl = Q
		X = az
	case 16:
		goto bq
	}
l:
	Y = X & 255
	if Y != 115 {
		goto br
	}
	cc = A + 4
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	if cd != 0 {
		goto bs
	}
	g = c
	n = s
	i = c
	p = w
	t = cc
c:
	aR = g - i
	if uint32(aR) < uint32(n) {
		goto bt
	}
	cA = g
y:
	eK = bl
	eL = t
	bt = cA
	goto S
bi:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if dO == 0 {
		C = c
		goto e
	}
	bg = aw + 3
	H = bf
	ax = dO
	goto bj
bk:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if dP == 0 {
		C = c
		goto e
	}
	bh = bg + 1
	b9 = dP
	goto bl
bn:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if dR == 0 {
		C = c
		goto e
	}
	ca = dR
	bk = bi + 1
	ay = (bj + -48) & 255
bu:
	dS = (ca + -48) & 255
	if !(uint32(dS) <= 9) {
		Q = bk
		s = ay
		az = ca
		goto bo
	}
	if uint32(ay) < 4194303 {
		goto bv
	}
	dT = ay
bw:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if dU != 0 {
		ca = dU
		bk = bk + 1
		ay = dT
		goto bu
	}
	C = c
	goto e
bv:
	dT = ay*10 + dS
	goto bw
bq:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cb == 0 {
		C = c
		goto e
	}
	dX = Q + 1
	if cb == 108 {
		goto bx
	}
	aA = az
	bl = dX
	X = cb
	goto l
bp:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dW == 0 {
		C = c
		goto e
	}
	aA = az
	bl = Q + 1
	X = dW
	goto l
bx:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	if dY == 0 {
		C = c
		goto e
	}
	aA = 76
	bl = Q + 2
	X = dY
	goto l
br:
	switch Y + -100 {
	case 0, 5:
		goto by
	default:
	case 12:
		goto bz
	case 17, 20:
		goto bA
	}
	if uint32((X+-32)&255) <= 94 {
		goto bB
	}
	ck = c
z:
	g = ck
	n = s
	i = c
	p = w
	t = A
	goto c
bs:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if dZ == 0 {
		g = c
		n = s
		i = c
		p = w
		t = cc
		goto c
	}
	bm = 0
	d0 = dZ
bC:
	d1 = c + bm
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(d0)
	d2 = 1
	d3 = bm + d2
	if uint32(e) <= uint32(d1+d2) {
		goto bD
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(cd+1+bm))))
	if d4&255 != 0 {
		bm = d3
		d0 = d4
		goto bC
	}
bD:
	g = c + d3
	n = s
	i = c
	p = w
	t = cc
	goto c
A:
	gm = 48
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(gm)
	g = cs + 1
	n = et
	i = eu
	p = ev
	t = ew
	goto c
B:
	aJ = 0
	cm = 1
	bz = eZ
bE:
	cD = 10
	e0 = base.I64_div_u_s(bz, cD)
	gg = base.I32_wrap_i64(bz-e0*cD) | 48
	*(*uint8)(unsafe.Add(a, uint32(z+aJ))) = uint8(gg)
	aK = aJ + 1
	if uint64(bz) < uint64(cD) {
		goto bF
	}
	if uint32(aJ) < 159 {
		aJ = aK
		cm = cm + 1
		bz = e0
		goto bE
	}
bF:
	eo = aJ + 0
	if 158 < uint32(eo) {
		g = c
		n = s
		i = c
		p = w
		t = S
		goto c
	}
	if cl == 0 {
		aL = c
		goto bG
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cl)
	aL = c + 1
bG:
	if uint32(e) <= uint32(aL) {
		g = aL
		n = s
		i = c
		p = w
		t = S
		goto c
	}
	if aK&3 == 0 {
		cq = aL
		eq = aK
		goto bH
	}
	ep = 0
	aM = aL
	cn = ep
bI:
	if uint32(e) <= uint32(aM) {
		co = aM
		goto bJ
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dL+aK+cn))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(gh)
	co = aM + 1
bJ:
	cp = cn + -1
	if ep-cm&3 != cp {
		aM = co
		cn = cp
		goto bI
	}
	cq = co
	eq = aK + cp
bH:
	if uint32(eo) < 3 {
		g = cq
		n = s
		i = c
		p = w
		t = S
		goto c
	}
	aN = cq
	T = eq + -4
bK:
	if uint32(e) <= uint32(aN) {
		aO = aN
		goto bL
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(z+T+3))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(gi)
	aO = aN + 1
bL:
	if uint32(e) <= uint32(aO) {
		aP = aO
		goto bM
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(z+T+2))))
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(gj)
	aP = aO + 1
bM:
	if uint32(e) <= uint32(aP) {
		aQ = aP
		goto bN
	}
	er = 1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(z+T+er))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(gk)
	aQ = aP + er
bN:
	if uint32(e) <= uint32(aQ) {
		cr = aQ
		goto bO
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(z+T))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(gl)
	cr = aQ + 1
bO:
	es = 4
	if es < T+es {
		aN = cr
		T = T + -4
		goto bK
	}
	g = cr
	n = s
	i = c
	p = w
	t = S
	goto c
by:
	el = aA + -76
	switch (el<<7 | int32(uint32(el&254)>>1)) & 255 {
	case 0:
		goto bP
	default:
	}
	gF = int64(*(*int32)(unsafe.Add(a, uint32(A))))
	S = A + 4
	aV = gF
bQ:
	if -1 < aV {
		goto bR
	}
	cl = 45
	eZ = 0 - aV
	goto B
m:
	if bn != 0 {
		J = bn
		K = w
		goto C
	}
	switch Y + -112 {
	case 0, 8:
		goto bS
	default:
		J = 0
		K = w
	}
C:
	if aU != 0 {
		goto bT
	}
	if H == 0 {
		aB = l
		goto D
	}
	if uint32(e) <= uint32(l) {
		aB = l
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	aB = l + 1
D:
	if uint32(e) <= uint32(aB) {
		g = aB
		n = J
		i = l
		p = K
		t = I
		goto c
	}
	cs = aB
	et = J
	eu = l
	ev = K
	ew = I
	goto A
bz:
	f7 = *(*int32)(unsafe.Add(a, uint32(A)))
	f8 = 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f8)
	d7 = c + 1
	if uint32(e) <= uint32(d7) {
		d8 = d7
		goto bU
	}
	f9 = 120
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(f9)
	d8 = c + 2
bU:
	d9 = s + -2
	if uint32(s) < uint32(d9) {
		goto bV
	}
	ea = d9
bW:
	bn = ea
	l = d8
	I = A + 4
	aU = base.I64_extend_i32_u(f7)
	goto m
bA:
	d5 = aA + -76
	switch (d5<<7 | int32(uint32(d5&254)>>1)) & 255 {
	case 0:
		goto bX
	default:
	}
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	bn = s
	l = c
	I = A + 4
	aU = gD
	goto m
bX:
	d6 = (A + 7) & -8
	gC = *(*int64)(unsafe.Add(a, uint32(d6)))
	bn = s
	l = c
	I = d6 + 8
	aU = gC
	goto m
bV:
	ea = 0
	goto bW
bS:
	if uint64(aU+-281474976710656) < 18446462603027808256 {
		goto bY
	}
	eb = 12
bZ:
	if Y == 112 {
		goto b0
	}
	ec = 2
b1:
	if ax == 45 {
		goto b2
	}
	ed = 48
b3:
	J = ec
	K = ed
	goto C
bY:
	eb = 8
	goto bZ
b0:
	ec = eb
	goto b1
b2:
	ed = w
	goto b3
bT:
	eV = 16
	if Y == 112 {
		goto b4
	}
	eW = 10
b5:
	if Y == 120 {
		goto b6
	}
	bx = eW
b7:
	aC = 0
	ce = 1
	by = aU
b8:
	eX = base.I64_div_u_s(by, bx)
	eY = by - eX*bx
	ee = base.I32_wrap_i64(eY)
	if uint64(eY) < 10 {
		goto b9
	}
	ef = ee + 55
ca:
	*(*uint8)(unsafe.Add(a, uint32(z+aC))) = uint8(ef)
	aD = aC + 1
	if uint64(by) < uint64(bx) {
		goto cb
	}
	if uint32(aC) < 159 {
		aC = aD
		ce = ce + 1
		by = eX
		goto b8
	}
cb:
	eg = aC + 0
	if 158 < uint32(eg) {
		g = l
		n = J
		i = l
		p = K
		t = I
		goto c
	}
	if H == 0 {
		Z = l
		goto E
	}
	if uint32(e) <= uint32(l) {
		Z = l
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	Z = l + 1
E:
	if uint32(e) <= uint32(Z) {
		g = Z
		n = J
		i = l
		p = K
		t = I
		goto c
	}
	if aD&3 == 0 {
		ci = Z
		ei = aD
		goto cc
	}
	eh = 0
	aE = Z
	cf = eh
cd:
	if uint32(e) <= uint32(aE) {
		cg = aE
		goto ce
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(dL+aD+cf))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(ga)
	cg = aE + 1
ce:
	ch = cf + -1
	if eh-ce&3 != ch {
		aE = cg
		cf = ch
		goto cd
	}
	ci = cg
	ei = aD + ch
cc:
	if uint32(eg) < 3 {
		g = ci
		n = J
		i = l
		p = K
		t = I
		goto c
	}
	aF = ci
	R = ei + -4
cf:
	if uint32(e) <= uint32(aF) {
		aG = aF
		goto cg
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(z+R+3))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(gb)
	aG = aF + 1
cg:
	if uint32(e) <= uint32(aG) {
		aH = aG
		goto ch
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(z+R+2))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(gc)
	aH = aG + 1
ch:
	if uint32(e) <= uint32(aH) {
		aI = aH
		goto ci
	}
	ej = 1
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(z+R+ej))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(gd)
	aI = aH + ej
ci:
	if uint32(e) <= uint32(aI) {
		cj = aI
		goto cj
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(z+R))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(ge)
	cj = aI + 1
cj:
	ek = 4
	if ek < R+ek {
		aF = cj
		R = R + -4
		goto cf
	}
	g = cj
	n = J
	i = l
	p = K
	t = I
	goto c
b4:
	eW = eV
	goto b5
b6:
	bx = eV
	goto b7
b9:
	ef = ee | 48
	goto ca
bP:
	em = (A + 7) & -8
	gE = *(*int64)(unsafe.Add(a, uint32(em)))
	S = em + 8
	aV = gE
	goto bQ
bR:
	if aV != 0 {
		cl = H
		eZ = aV
		goto B
	}
	if H == 0 {
		bo = c
		goto ck
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(H)
	bo = c + 1
ck:
	if uint32(bo) < uint32(e) {
		cs = bo
		et = s
		eu = c
		ev = w
		ew = S
		goto A
	}
	g = bo
	n = s
	i = c
	p = w
	t = S
	goto c
bB:
	gf = 37
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(gf)
	en = c + 1
	if uint32(e) <= uint32(en) {
		ck = en
		goto z
	}
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(X)
	ck = c + 2
	goto z
bt:
	ct = n - aR
	if uint32(e) <= uint32(g) {
		bp = g
		goto cl
	}
	ex = -1
	ey = g ^ ex + e
	ez = ct + ex
	if uint32(ey) < uint32(ez) {
		goto cm
	}
	eA = ez
cn:
	cu = eA + 1
	if cu == 0 {
		goto co
	}
	base.MemoryFill(m, g, p, cu)
co:
	bp = g + cu
cl:
	if ax == 45 {
		goto h
	}
	if uint32(e) < uint32(bp) {
		goto h
	}
	if uint32(e) <= uint32(i+n) {
		goto h
	}
	if g == i {
		goto h
	}
	eB = aR & 3
	if 4294967292 < uint32(i-g) {
		cw = 1
		goto cp
	}
	eC = 0
	eD = -4
	eE = i + eD
	bq = eC
cq:
	br = eE + n + bq
	eF = 3
	bs = eE + aR + bq
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bs+eF))))
	*(*uint8)(unsafe.Add(a, uint32(br+eF))) = uint8(gn)
	eG = 2
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(bs+eG))))
	*(*uint8)(unsafe.Add(a, uint32(br+eG))) = uint8(gp)
	eH = 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bs+eH))))
	*(*uint8)(unsafe.Add(a, uint32(br+eH))) = uint8(gq)
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(gr)
	cv = bq + -4
	if eC-aR&eD != cv {
		bq = cv
		goto cq
	}
	if eB == 0 {
		goto cr
	}
	cw = 1 - cv
cp:
	cx = g - cw
	cy = i + (n - cw)
	eI = eB
cs:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(gs)
	cz = -1
	eJ = eI + cz
	if eJ != 0 {
		cx = cx + cz
		cy = cy + cz
		eI = eJ
		goto cs
	}
cr:
	if ct == 0 {
		goto h
	}
	base.MemoryFill(m, i, p, ct)
	cA = bp
	goto y
cm:
	eA = ey
	goto cn
h:
	cA = bp
	goto y
U:
	cB = eN
	goto V
}
func Fn2511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, r, i, s, P, t, Q, R, u, v, S, T, w, U, x, j int32
	var d, y, V, c, z, A, B, C, h, W, e, f, D, E, F, G int32
	var H, k, l, g, I, n, o, J, K, p, b, L, N, O, X int32
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	r = base.B2i32(q == 32776)
	i = l2 + 14
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r == s&1 {
		w = s
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	t = P + 176
	Q = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l2+12))))
	u = Q * R
	if q == 32776 {
		goto d
	}
	v = 0 - u
e:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	w = T
c:
	U = w&254 | r
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l2+52))) = x
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2+48))) = j
	if j == x {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j+52))) = l2
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 512 < uint32(d) {
		goto a
	}
	y = d + 3
	V = *(*int32)(unsafe.Add(a, uint32(l0+y&-4+196)))
	if V == l2 {
		goto a
	}
	c = int32(uint32(y) >> 2)
	if uint32(d) < 5 {
		g = 0
		goto h
	}
	if 16 < uint32(d) {
		goto i
	}
	C = (c + 1) & 14
j:
	h = l1 + -12
k:
	W = *(*int32)(unsafe.Add(a, uint32(h+8)))
	e = W + 3
	f = int32(uint32(e) >> 2)
	if 19 < uint32(e) {
		goto l
	}
	D = 1
	if 7 < uint32(e) {
		goto m
	}
	E = D
n:
	k = E
b:
	if uint32(h) <= uint32(l0+712) {
		goto o
	}
	if C == k {
		h = h + -12
		goto k
	}
o:
	if uint32(f) < uint32(c) {
		goto p
	}
	l = c
q:
	if uint32(c) < uint32(l) {
		goto a
	}
	g = l
h:
	I = c - g
	n = (I + 1) & 7
	if n == 0 {
		p = g
		goto r
	}
	o = g<<2 + l0 + 196
	J = n
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	K = J + -1
	if K != 0 {
		o = o + 4
		J = K
		goto s
	}
	p = g + n
r:
	if uint32(I) < 7 {
		goto a
	}
	b = l0 + p<<2
	L = c - p + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+220))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+216))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+212))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+204))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+200))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+196))) = l2
	N = L + -8
	if N != 0 {
		b = b + 32
		L = N
		goto t
	}
a:
	O = l0 + 164
	X = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = X + 1
	return
d:
	v = u
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l2
	goto g
i:
	if uint32(d) < 65 {
		goto u
	}
	z = c
v:
	A = z + -1
	B = base.I32_clz(A)
	C = int32(uint32(A)>>(uint(29-B)%32))&3 - B<<2 + 121
	goto j
u:
	z = (c + 3) & 60
	goto v
l:
	if uint32(e) <= 32771 {
		goto w
	}
	k = 73
	goto b
m:
	E = (f + D) & 14
	goto n
w:
	if uint32(e) < 68 {
		goto x
	}
	F = f
y:
	G = F + -1
	H = base.I32_clz(G)
	k = int32(uint32(G)>>(uint(29-H)%32))&3 - H<<2 + 121
	goto b
x:
	F = (f + 3) & 60
	goto y
p:
	l = f + 1
	goto q
}
func Fn2663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, s, t, u, v, w, g, x, c, y, z, ah, h, b, ai, aj int32
	var A, ak, B, C, i, D, E, j, F, G, al, H, I, am, J, K int32
	var k, l, n, L, N, O, P, Q, o, R, S, T, U, an, ao, V int32
	var W, X, Y, ap, Z, aa, p, ab, d, ac, q, aq, r, ad, ae, af int32
	var e, f int32
	ag = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ag == 19635216 {
		goto i
	}
	s = l0 + 20
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	u = *(*int32)(unsafe.Add(a, uint32(s)))
	v = l2
	w = l2
k:
	g = v & t
	if uint32(t) < uint32(g+9) {
		goto l
	}
	x = 10
m:
	c = u + g<<3
	y = x
n:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah != 0 {
		goto c
	}
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	return f
i:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = l2
	aa = l2
o:
	p = Z & Y
	if uint32(Y) < uint32(p+9) {
		goto p
	}
	ab = 10
q:
	d = ap + p<<3
	ac = ab
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		goto s
	}
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	goto j
l:
	x = 1
	goto m
d:
	goto t
u:
	W = 5
	X = int32(uint32(w) >> (uint(W) % 32))
	v = X + g*W + 1
	w = X
	goto k
c:
	if z != l2 {
		goto e
	}
	h = 1
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == l1 {
		e = c
		f = h
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ai != 19646544 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aj != 19646544 {
		goto b
	}
	A = 8
	ak = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	B = *(*int32)(unsafe.Add(a, uint32(b+A)))
	if ak != B {
		goto b
	}
	C = 16
	i = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	D = 2
	E = 7
	j = *(*int32)(unsafe.Add(a, uint32(b+C)))
	F = int32(uint32(j)>>(uint(D)%32)) & E
	if int32(uint32(i)>>(uint(D)%32))&E != F {
		goto b
	}
	if j&32 == 0 {
		goto v
	}
	if j&64 != 0 {
		goto w
	}
	G = 28
x:
	H = b + G
y:
	if i&32 == 0 {
		goto z
	}
	if i&64 != 0 {
		goto A
	}
	I = 28
B:
	J = l1 + I
C:
	K = F * B
	k = 0
	if K == k {
		o = k
		goto f
	}
	l = H
	n = J
	L = K
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != O {
		goto E
	}
	P = 1
	Q = L + -1
	if Q != 0 {
		l = l + P
		n = n + P
		L = Q
		goto D
	}
	o = k
f:
	if o == 0 {
		e = c
		f = h
		goto a
	}
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 1
F:
	S = Fn2344(m, b, l1, 2)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	if 0 <= S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	return -1
e:
	V = y + -1
	if V != 0 {
		c = c + 8
		y = V
		goto n
	}
	goto u
v:
	al = *(*int32)(unsafe.Add(a, uint32(b+28)))
	H = al
	goto y
w:
	G = 20
	goto x
z:
	am = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	J = am
	goto C
A:
	I = 20
	goto B
E:
	o = N - O
	goto f
G:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if u != an {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao != b {
		goto d
	}
	if S != 0 {
		e = c
		f = h
		goto a
	}
	goto e
p:
	ab = 1
	goto q
h:
	ae = 5
	af = int32(uint32(aa) >> (uint(ae) % 32))
	Z = af + p*ae + 1
	aa = af
	goto o
s:
	if q == l1 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = d
		return 1
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aq != l2 {
		goto H
	}
	r = Fn2344(m, q, l1, 2)
	a = m.M
	if r != 0 {
		e = d
		f = r | r>>31
		goto a
	}
H:
	ad = ac + -1
	if ad != 0 {
		d = d + 8
		ac = ad
		goto r
	}
	goto h
	goto h
}
func Fn2884(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, f, y, o, j, p, c, b, V, W, X, Y, Z, k, e, aa int32
	var ab, z, q, A, B, ac, C, D, ad, ae, af, r, E, F, ag, ah int32
	var l, ai, aj, ak, al, G, am, n, H, an, ao, I, ap, aq, J, d int32
	var s, K, t, L, ar, N, u, O, v, P, w, Q, as, R, x, S int32
	var at, au, g, i, T, h int32
	_, _ = Z, al
	U = m.G0
	f = U - 32
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1 <= y {
		goto g
	}
	h = 0
a:
	m.G0 = f + 32
	return h
g:
	o = 0
	j = o
	p = o
	c = o
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0+16+p<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+84)))
	if W < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = Fn4454(m, Y, 17030120, f)
	a = m.M
	h = X
	goto a
j:
	h = g
	goto a
i:
	k = b + 84
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e&2 == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = *(*int32)(unsafe.Add(a, uint32(b+180)))
	z = ab + -1
	q = aa + z*28
	A = q + 91548
	if 10 < uint32(z) {
		goto l
	}
	B = q + 97240
m:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[54])))
	if ac == b {
		goto n
	}
	C = B
o:
	D = C + 16
p:
	if e&4096 != 0 {
		l = e
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if ad != 0 {
		l = e
		goto d
	}
	if e&512 != 0 {
		r = e
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e | 256
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1342177280
r:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	r = af
q:
	if r&4096 != 0 {
		l = r
		goto d
	}
	E = 0
	F = 1
	ag = Fn2917(m, b, F, F)
	a = m.M
	if ag < E {
		h = E
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	l = ah
d:
	if l&1024 != 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = Fn4454(m, ak, 16893822, f+16)
	a = m.M
	h = aj
	goto a
k:
	D = b + 132
	goto p
l:
	B = A
	goto m
n:
	C = A
	goto o
s:
	G = *(*int32)(unsafe.Add(a, uint32(b+128)))
	if G != 0 {
		goto t
	}
	n = 19638760
u:
	H = 16
	an = *(*int32)(unsafe.Add(a, uint32(b+H)))
	ao = *(*int32)(unsafe.Add(a, uint32(n+H)))
	if an != ao {
		d = b
		goto v
	}
	I = 20
	ap = *(*int32)(unsafe.Add(a, uint32(b+I)))
	aq = *(*int32)(unsafe.Add(a, uint32(n+I)))
	if ap == aq {
		goto w
	}
	J = b
x:
	d = J
v:
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if s == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if K < 1 {
		goto f
	}
	t = s + 16
	L = K
z:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if ar == d {
		goto A
	}
	N = L + -1
	if N == 0 {
		goto f
	}
	t = t + 4
	L = N
	goto z
t:
	am = Fn2991(m, G)
	a = m.M
	n = am
	goto u
w:
	J = n
	goto x
b:
	T = p + 1
	if T != y {
		j = g
		p = T
		c = i
		goto h
	}
	goto j
e:
	g = b
	i = d
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if v == 0 {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if P < 1 {
		goto c
	}
	w = v + 16
	Q = P
C:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == c {
		goto e
	}
	R = Q + -1
	if R == 0 {
		goto c
	}
	w = w + 4
	Q = R
	goto C
y:
	u = c
D:
	if u != d {
		goto E
	}
	g = j
	i = c
	goto b
A:
	g = j
	i = c
	goto b
F:
	if d != 19638760 {
		goto f
	}
	g = j
	i = c
	goto b
E:
	O = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if O != 0 {
		u = O
		goto D
	}
	goto F
c:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, au, 16795058)
	a = m.M
	h = at
	goto a
B:
	x = d
G:
	if x == c {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if S != 0 {
		x = S
		goto G
	}
	if c == 19638760 {
		g = b
		i = d
		goto b
	}
	goto c
	goto c
}
func Fn3039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, d, aE, K, aF, aG, aH, aI, h, r, L, aJ, s, aK, aL, b int32
	var t, u, N, O, v, P, aM, Q, w, x, R, S, y, T, aN, U int32
	var aO, aP, aQ, aR, aS, aT, aU, V, W, aV, X, aW, aX, aY, aZ, k int32
	var l, a0, a1, Y, e, Z, aa, ab, ac, ad, z, ae, a2, af, a3, i int32
	var A, f, a4, a5, B, ag, g, ah, ai, aj, a6, C, ak, j, al, n int32
	var o, am, p, a7, an, a8, ao, a9, D, ba, ap, aq, ar, E, F, as int32
	var bb, at, au, G, bc, bd, H, av, I, aw, q, be, ax, bf, ay, bg int32
	var az, aA, aB, J, aC, bh, c int32
	_, _, _ = aI, aS, be
	aD = m.G0
	d = aD - 32
	m.G0 = d
	if l1 != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aE, 16889227)
	a = m.M
	c = -1
a:
	m.G0 = d + 32
	return c
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aF = *(*int32)(unsafe.Add(a, uint32(K+84)))
	if !(aF < 0) {
		aG = *(*int32)(unsafe.Add(a, uint32(K+12)))
		*(*int32)(unsafe.Add(a, uint32(d))) = aG
		aH = *(*int32)(unsafe.Add(a, _consts[6]))
		aI = Fn4454(m, aH, 16799008, d)
		a = m.M
		c = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 16941146
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	h = -1
	r = 16
	L = d + r
	aJ = m.G0
	s = aJ - r
	m.G0 = s
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	aL = Fn5582(m, aK, 16941618, 16963158, L)
	a = m.M
	m.G0 = s + r
	if aL < 0 {
		c = h
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l1+172)))
	if t != 0 {
		goto l
	}
	u = l1
m:
	if u == 19619052 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if N != 0 {
		u = N
		goto m
	}
b:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aO&1 != 0 {
		goto n
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if aP&1 == 0 {
		goto c
	}
n:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[6]))
	aS = Fn4454(m, aR, 16817670, aQ)
	a = m.M
	c = h
	goto a
c:
	aT = Fn3009(m, b, l1, 16941146, 1)
	a = m.M
	if aT == 0 {
		c = h
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if aU&4 == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	if V != 0 {
		A = V
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(W+16)))
	X = l0 + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(X+3))))
	if aW == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(W+444)))
	aY = Fn2056(m, aX, X)
	a = m.M
	i = aY
g:
	*(*int32)(unsafe.Add(a, uint32(l0+-12))) = i
	if i == 0 {
		c = h
		goto a
	}
	A = i
p:
	f = *(*int32)(unsafe.Add(a, uint32(A+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+16)))
	if f != l0+a5 {
		q = 0
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ag = B << 2
	g = Fn2579(m, ag+(B+3)&508+4)
	a = m.M
	if g == 0 {
		goto r
	}
	ah = 1
	ai = g + ah
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(aj)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(B)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ah))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(a6)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C == aj {
		goto s
	}
	ak = 4
	base.MemoryCopy(m, g+ag+ak, f+C<<2+ak, C)
s:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if j == 0 {
		goto h
	}
	al = j & 3
	if uint32(j) < 4 {
		aq = 0
		goto t
	}
	n = 0
u:
	o = g + n
	am = 4
	p = f + n
	a7 = *(*int32)(unsafe.Add(a, uint32(p+am)))
	*(*int32)(unsafe.Add(a, uint32(o+am))) = a7
	an = 8
	a8 = *(*int32)(unsafe.Add(a, uint32(p+an)))
	*(*int32)(unsafe.Add(a, uint32(o+an))) = a8
	ao = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(p+ao)))
	*(*int32)(unsafe.Add(a, uint32(o+ao))) = a9
	D = 16
	ba = *(*int32)(unsafe.Add(a, uint32(p+D)))
	*(*int32)(unsafe.Add(a, uint32(o+D))) = ba
	ap = n + D
	if j<<2&1008 != ap {
		n = ap
		goto u
	}
	if al == 0 {
		goto h
	}
	aq = j & 252
t:
	ar = aq<<2 + 4
	E = f + ar
	F = g + ar
	as = al
v:
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	at = 4
	au = as + -1
	if au != 0 {
		E = E + at
		F = F + at
		as = au
		goto v
	}
h:
	*(*int32)(unsafe.Add(a, uint32(A+28))) = g
	G = 0
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+16)))
	H = l0 + bd
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(G)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if av == G {
		q = G
		goto d
	}
	I = 0
	aw = av << 2
	if aw == I {
		q = I
		goto d
	}
	base.MemoryFill(m, H+4, int32(0), aw)
	q = I
d:
	ax = q
w:
	if ax < 0 {
		c = h
		goto a
	}
o:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bf&2 == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ay {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if bg&2 == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	if aA != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	aB = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if J != 0 {
		goto j
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if w != 0 {
		goto x
	}
	x = b
y:
	if x == 19619052 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if R == 0 {
		goto b
	}
	x = R
	goto y
l:
	O = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if O < 1 {
		goto b
	}
	v = t + 16
	P = O
z:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if aM == 19619052 {
		goto f
	}
	Q = P + -1
	if Q == 0 {
		goto b
	}
	v = v + 4
	P = Q
	goto z
x:
	S = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if S < 1 {
		goto b
	}
	y = w + 16
	T = S
A:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if aN == 19619052 {
		goto c
	}
	U = T + -1
	if U != 0 {
		y = y + 4
		T = U
		goto A
	}
	goto b
q:
	aZ = 0
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	if l == aZ {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55]))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))) = a1 + -1
	Fn2386(m, l)
	a = m.M
	e = l
C:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+3836)))
	ac = ab + 4
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	z = e + -8
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	ae = e + -4
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad | a2&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = Z
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = Z
	af = aa + 3824
	a3 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	i = e
	goto g
B:
	Y = Fn4588(m, 19611248)
	a = m.M
	if Y != 0 {
		e = Y
		goto C
	}
	Fn1928(m, 19614452)
	a = m.M
	i = 0
	goto g
r:
	be = Fn4493(m)
	a = m.M
	ax = -1
	goto w
j:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[57]))))
	if aC == 255 {
		c = aB
		goto a
	}
	bh = aC + 1
	*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[57]))) = uint8(bh)
	c = aB
	goto a
	goto j
}
func Fn3247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, aP, aQ, W, b, l, X, aR, Y, Z, F, aa, i, ab, G, ac int32
	var ad, ae, H, r, v, w, x, n, aS, aT, aU, c, aV, af, ag, aW int32
	var aX, I, aY, aZ, a0, a1, j, k, a2, ah, ai, J, aj, f, y, a3 int32
	var a4, o, ak, K, al, am, an, L, s, z, A, B, p, a5, a6, a7 int32
	var d, a8, ao, ap, a9, ba, N, bb, bc, bd, be, g, O, bf, bg, bh int32
	var P, aq, ar, bi, as, bj, at, Q, au, av, aw, R, t, C, D, E int32
	var q, bk, bl, bm, e, bn, ax, ay, bo, bp, S, bq, br, bs, bt, h int32
	var T, bu, bv, bw, U, az, aA, aB, u, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, bx, aL, aM, by, bz, bA, aN, aO int32
	_, _, _, _ = aQ, a3, bh, bw
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if !(l1 <= V^2147483647) {
		aP = *(*int32)(unsafe.Add(a, _consts[1]))
		aQ = Fn1228(m, aP)
		a = m.M
		return -1
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if uint32(W) < uint32(l2) {
		goto j
	}
	b = W
k:
	l = V + l1
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X != 0 {
		goto l
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if aR == 0 {
		F = l
		goto m
	}
	Y = base.I32_div_s(l, int32(4))
	if Y^2147483647 < l {
		goto n
	}
	Z = Y
o:
	F = Z + l
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aa < F {
		goto p
	}
	i = aa
q:
	if i != 0 {
		goto r
	}
	j = 19697544
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j != 0 {
		goto d
	}
	return -1
j:
	b = l2
	goto k
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = u + 16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD&64 != 0 {
		aI = 127
		goto s
	}
	aE = 2
	aF = int32(uint32(aD)>>(uint(aE)%32)) & 7
	if aF == aE {
		goto t
	}
	aG = 1114111
u:
	if aF == 1 {
		goto v
	}
	aH = aG
w:
	aI = aH
s:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aJ&32 == 0 {
		goto x
	}
	if aJ&64 != 0 {
		goto y
	}
	aK = 28
z:
	aL = u + aK
A:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aL
	aM = 0
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if by != 0 {
		aN = aM
		aO = aM
		goto B
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u+16)))
	bA = *(*int32)(unsafe.Add(a, uint32(u+8)))
	aN = int32(uint32(bz)>>2) & 7
	aO = bA
B:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aN
	return 0
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if l <= k {
		goto C
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if a2 == 0 {
		J = l
		goto D
	}
	ah = base.I32_div_s(l, int32(4))
	if ah^2147483647 < l {
		goto E
	}
	ai = ah
F:
	J = ai + l
D:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aj < J {
		goto G
	}
	f = aj
H:
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a3 = base.B2i32(uint32(y) < uint32(b))
	if uint32(y) < uint32(b) {
		goto I
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if a4 == 0 {
		goto J
	}
I:
	if uint32(y) < uint32(b) {
		goto K
	}
	o = y
L:
	if f != 0 {
		goto M
	}
	g = 19697544
b:
	if g != 0 {
		goto N
	}
	return -1
n:
	Z = 0
	goto o
p:
	i = F
	goto q
r:
	if 128 <= uint32(b) {
		goto O
	}
	ab = 1
	r = 20
	v = ab
	w = 0
	x = 64
	n = ab
e:
	if -1 < i {
		goto P
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, aT, 16782917)
	a = m.M
	j = aS
	goto a
Q:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a1, 16782867)
	a = m.M
	j = a0
	goto a
O:
	G = 28
	if !(256 <= uint32(b)) {
		ac = 1
		ad = 0
		r = G
		v = ac
		w = ad
		x = ad
		n = ac
		goto e
	}
	if !(65536 <= uint32(b)) {
		ae = 0
		r = G
		v = ae
		w = 1
		x = ae
		n = 2
		goto e
	}
	if 1114112 <= uint32(b) {
		goto Q
	}
	H = 0
	r = G
	v = H
	w = H
	x = H
	n = 4
	goto e
P:
	if !(uint32(i) < uint32(int32(uint32(r^2147483647)>>(uint(base.I32_ctz(n))%32)))) {
		aU = Fn4493(m)
		a = m.M
		j = aU
		goto a
	}
	c = Fn2589(m, r+n*(i+1))
	a = m.M
	if c == 0 {
		aV = Fn4493(m)
		a = m.M
		j = aV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19646544
	af = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = af + 1
R:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = i
	ag = c + 16
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aW&-256 | n<<2 | x | 32
	if !(127 < uint32(b)) {
		aX = 0
		*(*uint8)(unsafe.Add(a, uint32(c+20+i))) = uint8(aX)
		j = c
		goto a
	}
	I = c + 28
	if v != 0 {
		aY = 0
		*(*uint8)(unsafe.Add(a, uint32(I+i))) = uint8(aY)
		*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
		j = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	if w != 0 {
		aZ = 0
		*(*uint16)(unsafe.Add(a, uint32(I+i<<1))) = uint16(aZ)
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I+i<<2))) = 0
	j = c
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	goto d
C:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(b) <= uint32(bj) {
		goto d
	}
	if k != 0 {
		goto S
	}
	h = 19697544
c:
	if h != 0 {
		goto T
	}
	return -1
E:
	ai = 0
	goto F
G:
	f = J
	goto H
J:
	as = Fn3296(m, X, f)
	a = m.M
	if as != 0 {
		aB = as
		goto h
	}
	return -1
N:
	O = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bh = Fn3298(m, g, O, bf, O, bg, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ar
	if ar != 0 {
		goto i
	}
	Fn2323(m, P)
	a = m.M
i:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(bi)
	aB = g
	goto h
K:
	o = b
	goto L
M:
	if 128 <= uint32(o) {
		goto U
	}
	ak = 1
	s = 20
	z = ak
	A = 0
	B = 64
	p = ak
f:
	if -1 < f {
		goto V
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a6, 16782917)
	a = m.M
	g = a5
	goto b
W:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, be, 16782867)
	a = m.M
	g = bd
	goto b
U:
	K = 28
	if !(256 <= uint32(o)) {
		al = 1
		am = 0
		s = K
		z = al
		A = am
		B = am
		p = al
		goto f
	}
	if !(65536 <= uint32(o)) {
		an = 0
		s = K
		z = an
		A = 1
		B = an
		p = 2
		goto f
	}
	if 1114112 <= uint32(o) {
		goto W
	}
	L = 0
	s = K
	z = L
	A = L
	B = L
	p = 4
	goto f
V:
	if !(uint32(f) < uint32(int32(uint32(s^2147483647)>>(uint(base.I32_ctz(p))%32)))) {
		a7 = Fn4493(m)
		a = m.M
		g = a7
		goto b
	}
	d = Fn2589(m, s+p*(f+1))
	a = m.M
	if d == 0 {
		a8 = Fn4493(m)
		a = m.M
		g = a8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19646544
	ao = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = ao + 1
X:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	ap = d + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = a9&-256 | p<<2 | B | 32
	if !(127 < uint32(o)) {
		ba = 0
		*(*uint8)(unsafe.Add(a, uint32(d+20+f))) = uint8(ba)
		g = d
		goto b
	}
	N = d + 28
	if z != 0 {
		bb = 0
		*(*uint8)(unsafe.Add(a, uint32(N+f))) = uint8(bb)
		*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
		g = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	if A != 0 {
		bc = 0
		*(*uint16)(unsafe.Add(a, uint32(N+f<<1))) = uint16(bc)
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N+f<<2))) = 0
	g = d
	goto b
T:
	T = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bw = Fn3298(m, h, T, bu, T, bv, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aA
	if aA != 0 {
		goto d
	}
	Fn2323(m, U)
	a = m.M
	goto d
S:
	if 128 <= uint32(b) {
		goto Y
	}
	at = 1
	t = 20
	C = at
	D = 0
	E = 64
	q = at
g:
	if -1 < k {
		goto Z
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bl, 16782917)
	a = m.M
	h = bk
	goto c
aa:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bt, 16782867)
	a = m.M
	h = bs
	goto c
Y:
	Q = 28
	if !(256 <= uint32(b)) {
		au = 1
		av = 0
		t = Q
		C = au
		D = av
		E = av
		q = au
		goto g
	}
	if !(65536 <= uint32(b)) {
		aw = 0
		t = Q
		C = aw
		D = 1
		E = aw
		q = 2
		goto g
	}
	if 1114112 <= uint32(b) {
		goto aa
	}
	R = 0
	t = Q
	C = R
	D = R
	E = R
	q = 4
	goto g
Z:
	if !(uint32(k) < uint32(int32(uint32(t^2147483647)>>(uint(base.I32_ctz(q))%32)))) {
		bm = Fn4493(m)
		a = m.M
		h = bm
		goto c
	}
	e = Fn2589(m, t+q*(k+1))
	a = m.M
	if e == 0 {
		bn = Fn4493(m)
		a = m.M
		h = bn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19646544
	ax = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = ax + 1
ab:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = k
	ay = e + 16
	bo = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bo&-256 | q<<2 | E | 32
	if !(127 < uint32(b)) {
		bp = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+k))) = uint8(bp)
		h = e
		goto c
	}
	S = e + 28
	if C != 0 {
		bq = 0
		*(*uint8)(unsafe.Add(a, uint32(S+k))) = uint8(bq)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		h = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if D != 0 {
		br = 0
		*(*uint16)(unsafe.Add(a, uint32(S+k<<1))) = uint16(br)
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S+k<<2))) = 0
	h = e
	goto c
t:
	aG = 65535
	goto u
v:
	aH = 255
	goto w
x:
	bx = *(*int32)(unsafe.Add(a, uint32(u+28)))
	aL = bx
	goto A
y:
	aK = 20
	goto z
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, I, b, j, J, ai, c, K, k, l, L, N, O, n, P, Q int32
	var o, p, R, g, S, f, T, U, q, V, r, e, W, d, X, Y int32
	var s, t, aj, ak, u, Z, al, v, am, an, w, h, x, aa, y, z int32
	var A, ao, ap, aq, B, ar, ab, C, D, ac, ad, ae, E, as, at, F int32
	var af, au, G, av, aw, H, ag, ax, ay, i int32
	ah = m.G0
	I = 16
	b = ah - I
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l2+I)))
	if j&32 == 0 {
		goto k
	}
	if j&64 != 0 {
		goto l
	}
	J = 28
m:
	c = l2 + J
n:
	if l4 <= l3 {
		goto o
	}
	K = int32(uint32(j)>>2) & 7
	switch K + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	q = 0
	V = l4 - l3
	r = c + l3<<2
r:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(e) < 10 {
		d = 4
		goto a
	}
	if 100 <= uint32(e) {
		goto s
	}
	d = 5
a:
	if d^2147483647 < q {
		goto b
	}
	X = d + q
	Y = V + -1
	if Y != 0 {
		q = X
		V = Y
		r = r + 4
		goto r
	}
	s = X
e:
	t = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if t == 0 {
		u = l0
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if aj == 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t+20)))
	u = ak
f:
	Z = 0
	al = Fn778(m, l0, s)
	a = m.M
	if al < Z {
		h = Z
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if v == 0 {
		w = l0
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if am == 0 {
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(v+20)))
	w = an
g:
	h = w + (l1 - u)
u:
	if h == 0 {
		i = h
		goto c
	}
	x = h
	aa = l4 - l3
	y = c + l3<<1
	z = c + l3
	A = c + l3<<2
w:
	switch K + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aq
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	ar = m.G0
	ab = 16
	C = ar - ab
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	D = Fn9516(m, b+5, 11, 16980152, b)
	a = m.M
	m.G0 = C + ab
	if D == 0 {
		goto z
	}
	base.MemoryCopy(m, x, b+5, D)
z:
	ac = x + D
	ad = aa + -1
	if ad != 0 {
		x = ac
		aa = ad
		y = y + 2
		z = z + 1
		A = A + 4
		goto w
	}
	i = ac
c:
	m.G0 = b + 16
	return i
k:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	c = ai
	goto n
l:
	J = 20
	goto m
b:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, ay, 16877984)
	a = m.M
	i = ax
	goto c
o:
	ae = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if E == ae {
		F = l0
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if as == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(E+20)))
	F = at
i:
	af = 0
	au = Fn778(m, l0, ae)
	a = m.M
	if au < af {
		ag = af
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if G == 0 {
		H = l0
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if av == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(G+20)))
	H = aw
j:
	ag = H + (l1 - F)
B:
	i = ag
	goto c
q:
	o = 0
	p = c + l3<<1
	R = l4 - l3
D:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if 10 <= uint32(g) {
		goto E
	}
	f = 4
d:
	if f^2147483647 < o {
		goto b
	}
	T = f + o
	U = R + -1
	if U != 0 {
		o = T
		p = p + 2
		R = U
		goto D
	}
	s = T
	goto e
p:
	k = 0
	l = c + l3
	L = l4 - l3
F:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(N) < 100 {
		goto G
	}
	O = 6
H:
	if uint32(N) < 10 {
		goto I
	}
	n = O
J:
	if n^2147483647 < k {
		goto b
	}
	P = n + k
	Q = L + -1
	if Q != 0 {
		k = P
		l = l + 1
		L = Q
		goto F
	}
	s = P
	goto e
G:
	O = 5
	goto H
I:
	n = 4
	goto J
E:
	if !(100 <= uint32(g)) {
		f = 5
		goto d
	}
	if !(1000 <= uint32(g)) {
		f = 6
		goto d
	}
	if uint32(g) < 10000 {
		goto K
	}
	S = 8
L:
	f = S
	goto d
K:
	S = 7
	goto L
s:
	if !(1000 <= uint32(e)) {
		d = 6
		goto a
	}
	if !(10000 <= uint32(e)) {
		d = 7
		goto a
	}
	if !(100000 <= uint32(e)) {
		d = 8
		goto a
	}
	if uint32(e) < 1000000 {
		goto M
	}
	W = 10
N:
	d = W
	goto a
M:
	W = 9
	goto N
t:
	u = t + 16
	goto f
v:
	w = v + 16
	goto g
y:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	B = ap
	goto h
x:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	B = ao
	goto h
A:
	F = E + 16
	goto i
C:
	H = G + 16
	goto j
}
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b1, d1, b, b2, N, r, ad, b3, aV, ae, b4, b5, b6, b7, b8, b9 int32
	var af, ca, aW, cb, aX, cc, cd, ce, cf, cg, ch, aY, O, f, s, aZ int32
	var d2, ci, d3, cj, j, w, ck, d4, d5, cl, cm, d6, cn, co, cp, ag int32
	var ah, P, cq, cr, cs, a0, ct, g, Q, c, cu, a1, R, k, t, x int32
	var y, S, d7, a2, cv, a3, cw, z, d8, ai, a4, cx, T, aj, ak, a5 int32
	var a6, A, d9, ea, cy, cz, al, eb, ec, cA, a7, ed, am, cB, cC, cD int32
	var a8, a9, ba, cE, an, ee, cF, B, cG, ao, bb, bc, cH, ap, ef, eg int32
	var cI, cJ, cK, cL, bd, be, cM, eh, ei, cN, cO, bf, bg, ej, cP, bh int32
	var bi, cQ, aq, ek, cR, ar, cS, cT, bj, bk, cU, el, em, cV, cW, cX int32
	var l, as, at, cY, cZ, h, U, d, c0, bl, V, n, u, C, D, W int32
	var en, bm, c1, bn, c2, E, eo, au, bo, c3, X, av, aw, bp, bq, F int32
	var ep, eq, c4, c5, ax, er, es, c6, br, et, ay, c7, c8, c9, bs, bt int32
	var bu, da, az, eu, db, G, dc, aA, bv, bw, dd, aB, ev, ew, de, df int32
	var dg, dh, bx, by, di, ex, ey, dj, dk, bz, bA, ez, dl, bB, bC, dm int32
	var aC, eA, dn, aD, do, dp, bD, bE, dq, eB, eC, dr, ds, dt, o, aE int32
	var aF, aG, du, dv, bF, bG, aH, i, Y, e, dw, bH, Z, p, v, H int32
	var I, aa, eD, bI, dx, bJ, dy, J, eE, aI, bK, dz, ab, aJ, aK, bL int32
	var bM, K, eF, eG, dA, dB, aL, eH, eI, dC, bN, eJ, aM, dD, dE, dF int32
	var bO, bP, bQ, dG, aN, eK, dH, L, dI, aO, bR, bS, dJ, aP, eL, eM int32
	var dK, dL, dM, dN, bT, bU, dO, eN, eO, dP, dQ, bV, bW, eP, dR, bX int32
	var bY, dS, aQ, eQ, dT, aR, dU, dV, bZ, b0, dW, eR, eS, dX, dY, dZ int32
	var q, aS, aT, d0, aU, ac int32
	b1 = 0
	d1 = m.G0
	b = d1 - 96
	m.G0 = b
	b2 = -2
	N = l1 - l3
	r = l3 + -1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2+r))))
	b3 = ad & 255
	aV = l3 + b2
	ae = b1
	b4 = b1
	b5 = r
G:
	b6 = l2 + ae
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if b7 == b3 {
		goto H
	}
	b8 = b5
I:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b6+1))))
	if b9 == b3 {
		goto J
	}
	af = b8
K:
	ca = 1
	aW = int32(int64(ca<<(uint(b9)%32)) | int64(int32(int64(ca<<(uint(b7)%32))|int64(b4))))
	cb = aV + -2
	aX = ae + 2
	if r&b2 != aX {
		aV = cb
		ae = aX
		b4 = aW
		b5 = af
		goto G
	}
	if r&1 == 0 {
		ce = aW
		cf = af
		goto L
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aX))))
	if cc == ad&255 {
		goto M
	}
	cd = af
N:
	ce = int32(int64(int32(1)<<(uint(cc)%32)) | int64(aW))
	cf = cd
L:
	cg = 0
	if N < cg {
		cr = cg
		goto O
	}
	ch = int32(int64(ce) | int64(int32(1)<<(uint(ad)%32)))
	aY = 0
	O = aY
	f = aY
	s = aY
P:
	aZ = l0 + r + f
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if d2 == ad&255 {
		goto Q
	}
	if N <= f {
		ag = O
		ah = f
		P = s
		goto h
	}
	ci = 1
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+ci))))
	if int32(uint32(ch)>>(uint(d3)%32))&ci != 0 {
		goto R
	}
	cj = l3
S:
	ag = O
	ah = cj + f
	P = s
h:
	cq = ah + 1
	if cq <= N {
		O = ag
		f = cq
		s = P
		goto P
	}
	cr = P
O:
	if l5 != 0 {
		goto T
	}
	cs = cr
U:
	ac = cs
d:
	m.G0 = b + 96
	return ac
H:
	b8 = aV
	goto I
J:
	af = r + (ae ^ -2)
	goto K
M:
	cd = cb
	goto N
V:
	a0 = l1 - f
	if l5 == 0 {
		goto W
	}
	ct = b + 8
	Fn3509(m, l2, l3, ct)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cu = Q + c
	if g < cu {
		goto X
	}
	a1 = cu
Y:
	R = b + 32
	k = j + a0
	t = -1
	x = j + g + t
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(ct)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if d7 == 0 {
		goto Z
	}
	if uint32(k) <= uint32(x) {
		l = t
		goto a
	}
	a2 = g - y
	if a2 < c {
		goto aa
	}
	cv = a2
ab:
	a3 = 1
	cw = cv - c + a3
	z = x
j:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R+d8&63))))
	a4 = z + ai
	if ai != 0 {
		goto ac
	}
	cx = 5
ad:
	switch cx {
	case 0:
		z = a4
		goto j
	default:
		l = t
	case 5:
		goto ae
	}
a:
	at = l
k:
	if at == -1 {
		goto af
	}
	cY = at + f
ag:
	ac = cY
	goto d
Q:
	j = l0 + f
	w = 1
ah:
	ck = -1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(j+w+ck))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+w+ck))))
	if d4 == d5 {
		goto ai
	}
	if l3 == w {
		goto l
	}
	cl = O + w
	if cl <= int32(uint32(l3)>>2) {
		goto aj
	}
	if 2000 < N-f {
		goto V
	}
aj:
	if N <= f {
		goto ak
	}
	cm = 1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+cm))))
	if int32(uint32(ch)>>(uint(d6)%32))&cm == 0 {
		cn = l3
		goto al
	}
ak:
	cn = cf
al:
	ag = cl
	ah = cn + f
	P = s
	goto h
R:
	cj = 0
	goto S
l:
	if l5 != 0 {
		ac = f
		goto d
	}
	cp = s + 1
	if cp != l4 {
		goto am
	}
	ac = l4
	goto d
ai:
	co = w + 1
	if l3 != co {
		w = co
		goto ah
	}
	goto l
am:
	ag = O
	ah = f + r
	P = cp
	goto h
T:
	cs = -1
	goto U
W:
	cZ = b + 8
	Fn3509(m, l2, l3, cZ)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	U = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c0 = U + d
	if h < c0 {
		goto an
	}
	bl = c0
ao:
	V = b + 32
	n = j + a0
	u = -1
	C = j + h + u
	D = *(*int32)(unsafe.Add(a, uint32(b+20)))
	W = *(*int32)(unsafe.Add(a, uint32(cZ)))
	en = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if en == 0 {
		goto ap
	}
	if uint32(n) <= uint32(C) {
		o = u
		goto b
	}
	bm = h - D
	if bm < d {
		goto aq
	}
	c1 = bm
ar:
	bn = 1
	c2 = c1 - d + bn
	E = C
m:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(V+eo&63))))
	bo = E + au
	if au != 0 {
		goto as
	}
	c3 = 5
at:
	switch c3 {
	case 0:
		E = bo
		goto m
	default:
		o = u
	case 5:
		goto au
	}
b:
	aF = o
n:
	if aF != -1 {
		goto av
	}
	aU = 0
i:
	ac = aU + s
	goto d
X:
	a1 = g
	goto Y
o:
	at = aj + (0 - g) + 1 - j
	goto k
e:
	at = as - j
	goto k
Z:
	if uint32(k) <= uint32(x) {
		l = t
		goto a
	}
	if y < Q {
		goto aw
	}
	a9 = y
ax:
	ba = 0 - g
	if g <= c {
		goto ay
	}
	cE = -1
	an = x
p:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(R+ee&63))))
	B = an + cF
	if cF != 0 {
		goto az
	}
	cG = 17
aA:
	switch cG {
	case 0:
		an = B
		goto p
	default:
		l = cE
		goto a
	case 17:
		goto aB
	}
aa:
	cv = c
	goto ab
ae:
	T = 0
	aj = a4
	ak = z + (a3 - g) + ai
	a5 = z + (a3 - c) + ai
aC:
	if T < c {
		goto aD
	}
	a6 = T
aE:
	if g <= a6 {
		goto q
	}
	A = a6
aF:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(S+A))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ak+A))))
	if d9 != ea {
		goto aG
	}
	cy = A + 1
	if g == cy {
		goto q
	}
	A = cy
	goto aF
ac:
	cx = base.B2i32(uint32(k) <= uint32(a4))
	goto ad
r:
	if uint32(a8) < uint32(k) {
		z = a8
		goto j
	}
	l = t
	goto a
aH:
	a8 = cD
	goto r
q:
	if c <= T {
		goto o
	}
	al = T
aI:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(S+al))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al))))
	if eb != ec {
		goto aJ
	}
	cA = al + 1
	if c == cA {
		goto o
	}
	al = cA
	goto aI
aD:
	a6 = c
	goto aE
aG:
	if A < a1 {
		goto aK
	}
	cz = a5 + A
aL:
	a8 = cz
	goto r
aK:
	cz = aj + Q
	goto aL
aJ:
	a7 = aj + y
	if uint32(k) <= uint32(a7) {
		l = t
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(R+ed&63))))
	if am < cw {
		goto aM
	}
	cB = am
aN:
	if am != 0 {
		goto aO
	}
	cC = 0
aP:
	cD = a7 + cC
	if am == 0 {
		T = a2
		aj = cD
		ak = ak + y
		a5 = a5 + y
		goto aC
	}
	goto aH
aM:
	cB = cw
	goto aN
aO:
	cC = cB
	goto aP
aw:
	a9 = Q
	goto ax
ay:
	if 0 < c {
		goto aQ
	}
	bg = x
aR:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(R+ej&63))))
	bh = bg + cP
	if cP != 0 {
		goto aS
	}
	bi = 17
aT:
	if bi == 0 {
		bg = bh
		goto aR
	}
	if bi != 17 {
		l = t
		goto a
	}
	as = bh + ba + 1
	goto e
aB:
	ao = B + ba + 1
	bb = ao
	bc = S
	cH = g
	ap = 0
aU:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bc+c))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bb+c))))
	if ef == eg {
		goto aV
	}
	if c-ap < a1 {
		goto aW
	}
	cI = B - ap + 1
aX:
	bf = cI
aY:
	if uint32(bf) < uint32(k) {
		an = bf
		goto p
	}
	l = cE
	goto a
az:
	cG = base.B2i32(uint32(k) <= uint32(B))
	goto aA
aZ:
	if c < 1 {
		as = ao
		goto e
	}
	bd = ao
	be = S
	cM = c
a0:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if eh != ei {
		goto a1
	}
	cN = 1
	cO = cM + -1
	if cO == 0 {
		as = ao
		goto e
	}
	bd = bd + cN
	be = be + cN
	cM = cO
	goto a0
aV:
	cJ = 1
	cK = -1
	cL = cH + cK
	if c != cL {
		bb = bb + cJ
		bc = bc + cJ
		cH = cL
		ap = ap + cK
		goto aU
	}
	goto aZ
aW:
	cI = B + Q
	goto aX
a1:
	bf = B + a9
	goto aY
aQ:
	cQ = -1
	aq = x
s:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(R+ek&63))))
	ar = aq + cR
	if cR != 0 {
		goto a2
	}
	cS = 17
a3:
	switch cS {
	case 0:
		aq = ar
		goto s
	default:
		l = cQ
		goto a
	case 17:
		goto a4
	}
aS:
	bi = base.B2i32(uint32(k) <= uint32(bh))
	goto aT
a5:
	l = cQ
	goto a
a4:
	cT = ar + ba + 1
	bj = cT
	bk = S
	cU = c
a6:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if el != em {
		goto a7
	}
	cV = 1
	cW = cU + -1
	if cW == 0 {
		as = cT
		goto e
	}
	bj = bj + cV
	bk = bk + cV
	cU = cW
	goto a6
a2:
	cS = base.B2i32(uint32(k) <= uint32(ar))
	goto a3
a7:
	cX = ar + a9
	if uint32(cX) < uint32(k) {
		aq = cX
		goto s
	}
	goto a5
af:
	cY = -1
	goto ag
av:
	aG = l4 - s
	if aG == 1 {
		aU = aG
		goto i
	}
	du = aF
	dv = 0
	bF = 1
a8:
	bG = du + l3 + dv
	aH = j + bG
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dw = Y + e
	if i < dw {
		goto a9
	}
	bH = dw
ba:
	Z = b + 32
	p = aH + (a0 - bG)
	v = -1
	H = aH + i + v
	I = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(b+8)))
	eD = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if eD == 0 {
		goto bb
	}
	if uint32(p) <= uint32(H) {
		q = v
		goto c
	}
	bI = i - I
	if bI < e {
		goto bc
	}
	dx = bI
bd:
	bJ = 1
	dy = dx - e + bJ
	J = H
t:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eE&63))))
	bK = J + aI
	if aI != 0 {
		goto be
	}
	dz = 5
bf:
	switch dz {
	case 0:
		J = bK
		goto t
	default:
		q = v
	case 5:
		goto bg
	}
c:
	aT = q
u:
	if aT == -1 {
		goto bh
	}
	d0 = bF + 1
	if aG == d0 {
		aU = aG
		goto i
	}
	du = aT
	dv = bG
	bF = d0
	goto a8
an:
	bl = h
	goto ao
v:
	aF = av + (0 - h) + 1 - j
	goto n
f:
	aF = aE - j
	goto n
ap:
	if uint32(n) <= uint32(C) {
		o = u
		goto b
	}
	if D < U {
		goto bi
	}
	bt = D
bj:
	bu = 0 - h
	if h <= d {
		goto bk
	}
	da = -1
	az = C
w:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(V+eu&63))))
	G = az + db
	if db != 0 {
		goto bl
	}
	dc = 17
bm:
	switch dc {
	case 0:
		az = G
		goto w
	default:
		o = da
		goto b
	case 17:
		goto bn
	}
aq:
	c1 = d
	goto ar
au:
	X = 0
	av = bo
	aw = E + (bn - h) + au
	bp = E + (bn - d) + au
bo:
	if X < d {
		goto bp
	}
	bq = X
bq:
	if h <= bq {
		goto x
	}
	F = bq
br:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(W+F))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aw+F))))
	if ep != eq {
		goto bs
	}
	c4 = F + 1
	if h == c4 {
		goto x
	}
	F = c4
	goto br
as:
	c3 = base.B2i32(uint32(n) <= uint32(bo))
	goto at
y:
	if uint32(bs) < uint32(n) {
		E = bs
		goto m
	}
	o = u
	goto b
bt:
	bs = c9
	goto y
x:
	if d <= X {
		goto v
	}
	ax = X
bu:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(W+ax))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(aw+ax))))
	if er != es {
		goto bv
	}
	c6 = ax + 1
	if d == c6 {
		goto v
	}
	ax = c6
	goto bu
bp:
	bq = d
	goto bq
bs:
	if F < bl {
		goto bw
	}
	c5 = bp + F
bx:
	bs = c5
	goto y
bw:
	c5 = av + U
	goto bx
bv:
	br = av + D
	if uint32(n) <= uint32(br) {
		o = u
		goto b
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V+et&63))))
	if ay < c2 {
		goto by
	}
	c7 = ay
bz:
	if ay != 0 {
		goto bA
	}
	c8 = 0
bB:
	c9 = br + c8
	if ay == 0 {
		X = bm
		av = c9
		aw = aw + D
		bp = bp + D
		goto bo
	}
	goto bt
by:
	c7 = c2
	goto bz
bA:
	c8 = c7
	goto bB
bi:
	bt = U
	goto bj
bk:
	if 0 < d {
		goto bC
	}
	bA = C
bD:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(V+ez&63))))
	bB = bA + dl
	if dl != 0 {
		goto bE
	}
	bC = 17
bF:
	if bC == 0 {
		bA = bB
		goto bD
	}
	if bC != 17 {
		o = u
		goto b
	}
	aE = bB + bu + 1
	goto f
bn:
	aA = G + bu + 1
	bv = aA
	bw = W
	dd = h
	aB = 0
bG:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bw+d))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(bv+d))))
	if ev == ew {
		goto bH
	}
	if d-aB < bl {
		goto bI
	}
	de = G - aB + 1
bJ:
	bz = de
bK:
	if uint32(bz) < uint32(n) {
		az = bz
		goto w
	}
	o = da
	goto b
bl:
	dc = base.B2i32(uint32(n) <= uint32(G))
	goto bm
bL:
	if d < 1 {
		aE = aA
		goto f
	}
	bx = aA
	by = W
	di = d
bM:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if ex != ey {
		goto bN
	}
	dj = 1
	dk = di + -1
	if dk == 0 {
		aE = aA
		goto f
	}
	bx = bx + dj
	by = by + dj
	di = dk
	goto bM
bH:
	df = 1
	dg = -1
	dh = dd + dg
	if d != dh {
		bv = bv + df
		bw = bw + df
		dd = dh
		aB = aB + dg
		goto bG
	}
	goto bL
bI:
	de = G + U
	goto bJ
bN:
	bz = G + bt
	goto bK
bC:
	dm = -1
	aC = C
z:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(V+eA&63))))
	aD = aC + dn
	if dn != 0 {
		goto bO
	}
	do = 17
bP:
	switch do {
	case 0:
		aC = aD
		goto z
	default:
		o = dm
		goto b
	case 17:
		goto bQ
	}
bE:
	bC = base.B2i32(uint32(n) <= uint32(bB))
	goto bF
bR:
	o = dm
	goto b
bQ:
	dp = aD + bu + 1
	bD = dp
	bE = W
	dq = d
bS:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if eB != eC {
		goto bT
	}
	dr = 1
	ds = dq + -1
	if ds == 0 {
		aE = dp
		goto f
	}
	bD = bD + dr
	bE = bE + dr
	dq = ds
	goto bS
bO:
	do = base.B2i32(uint32(n) <= uint32(aD))
	goto bP
bT:
	dt = aD + bt
	if uint32(dt) < uint32(n) {
		aC = dt
		goto z
	}
	goto bR
bh:
	aU = bF
	goto i
a9:
	bH = i
	goto ba
A:
	aT = aJ + (0 - i) + 1 - aH
	goto u
g:
	aT = aS - aH
	goto u
bb:
	if uint32(p) <= uint32(H) {
		q = v
		goto c
	}
	if I < Y {
		goto bU
	}
	bP = I
bV:
	bQ = 0 - i
	if i <= e {
		goto bW
	}
	dG = -1
	aN = H
B:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eK&63))))
	L = aN + dH
	if dH != 0 {
		goto bX
	}
	dI = 17
bY:
	switch dI {
	case 0:
		aN = L
		goto B
	default:
		q = dG
		goto c
	case 17:
		goto bZ
	}
bc:
	dx = e
	goto bd
bg:
	ab = 0
	aJ = bK
	aK = J + (bJ - i) + aI
	bL = J + (bJ - e) + aI
b0:
	if ab < e {
		goto b1
	}
	bM = ab
b2:
	if i <= bM {
		goto C
	}
	K = bM
b3:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aa+K))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aK+K))))
	if eF != eG {
		goto b4
	}
	dA = K + 1
	if i == dA {
		goto C
	}
	K = dA
	goto b3
be:
	dz = base.B2i32(uint32(p) <= uint32(bK))
	goto bf
D:
	if uint32(bO) < uint32(p) {
		J = bO
		goto t
	}
	q = v
	goto c
b5:
	bO = dF
	goto D
C:
	if e <= ab {
		goto A
	}
	aL = ab
b6:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aa+aL))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aK+aL))))
	if eH != eI {
		goto b7
	}
	dC = aL + 1
	if e == dC {
		goto A
	}
	aL = dC
	goto b6
b1:
	bM = e
	goto b2
b4:
	if K < bH {
		goto b8
	}
	dB = bL + K
b9:
	bO = dB
	goto D
b8:
	dB = aJ + Y
	goto b9
b7:
	bN = aJ + I
	if uint32(p) <= uint32(bN) {
		q = v
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eJ&63))))
	if aM < dy {
		goto ca
	}
	dD = aM
cb:
	if aM != 0 {
		goto cc
	}
	dE = 0
cd:
	dF = bN + dE
	if aM == 0 {
		ab = bI
		aJ = dF
		aK = aK + I
		bL = bL + I
		goto b0
	}
	goto b5
ca:
	dD = dy
	goto cb
cc:
	dE = dD
	goto cd
bU:
	bP = Y
	goto bV
bW:
	if 0 < e {
		goto ce
	}
	bW = H
cf:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eP&63))))
	bX = bW + dR
	if dR != 0 {
		goto cg
	}
	bY = 17
ch:
	if bY == 0 {
		bW = bX
		goto cf
	}
	if bY != 17 {
		q = v
		goto c
	}
	aS = bX + bQ + 1
	goto g
bZ:
	aO = L + bQ + 1
	bR = aO
	bS = aa
	dJ = i
	aP = 0
ci:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bS+e))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bR+e))))
	if eL == eM {
		goto cj
	}
	if e-aP < bH {
		goto ck
	}
	dK = L - aP + 1
cl:
	bV = dK
cm:
	if uint32(bV) < uint32(p) {
		aN = bV
		goto B
	}
	q = dG
	goto c
bX:
	dI = base.B2i32(uint32(p) <= uint32(L))
	goto bY
cn:
	if e < 1 {
		aS = aO
		goto g
	}
	bT = aO
	bU = aa
	dO = e
co:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if eN != eO {
		goto cp
	}
	dP = 1
	dQ = dO + -1
	if dQ == 0 {
		aS = aO
		goto g
	}
	bT = bT + dP
	bU = bU + dP
	dO = dQ
	goto co
cj:
	dL = 1
	dM = -1
	dN = dJ + dM
	if e != dN {
		bR = bR + dL
		bS = bS + dL
		dJ = dN
		aP = aP + dM
		goto ci
	}
	goto cn
ck:
	dK = L + Y
	goto cl
cp:
	bV = L + bP
	goto cm
ce:
	dS = -1
	aQ = H
E:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(Z+eQ&63))))
	aR = aQ + dT
	if dT != 0 {
		goto cq
	}
	dU = 17
cr:
	switch dU {
	case 0:
		aQ = aR
		goto E
	default:
		q = dS
		goto c
	case 17:
		goto cs
	}
cg:
	bY = base.B2i32(uint32(p) <= uint32(bX))
	goto ch
F:
	q = dS
	goto c
cs:
	dV = aR + bQ + 1
	bZ = dV
	b0 = aa
	dW = e
ct:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if eR != eS {
		goto cu
	}
	dX = 1
	dY = dW + -1
	if dY == 0 {
		aS = dV
		goto g
	}
	bZ = bZ + dX
	b0 = b0 + dX
	dW = dY
	goto ct
cq:
	dU = base.B2i32(uint32(p) <= uint32(aR))
	goto cr
cu:
	dZ = aR + bP
	if uint32(dZ) < uint32(p) {
		aQ = dZ
		goto E
	}
	goto F
	goto F
}
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, y, L, h, i, e, n, z, N, O, P, o, au, Q, R, S int32
	var c, p, q, r, T, A, U, V, j, s, k, f, B, W, X, Y int32
	var t, av, Z, aa, ab, u, v, d, w, ac, aw, g, ad, C, ae, af int32
	var D, E, F, ag, ah, ai, aj, ak, x, ax, al, am, an, ay, G, H int32
	var az, ao, ap, l, aq, ar, I, as, J, aA, at int32
	var b int64
	_, _, _ = au, av, aw
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	y = 1
	L = y
	h = K
	i = y
	e = y
	n = K
d:
	z = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0+L<<(uint(z)%32)))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0+h<<(uint(z)%32)+n<<(uint(z)%32)))))
	if uint32(N) < uint32(O) {
		goto e
	}
	if N == O {
		goto f
	}
	P = 1
	c = i
	p = i + P
	q = P
	r = 0
a:
	T = p + r
	if T < l1 {
		L = T
		h = c
		i = p
		e = q
		n = r
		goto d
	}
	A = 1
	U = 0
	V = A
	j = A
	s = U
	k = U
	f = A
g:
	B = 1
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0+k<<(uint(B)%32)+s<<(uint(B)%32)))))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0+V<<(uint(B)%32)))))
	if uint32(X) <= uint32(W) {
		goto h
	}
	Y = j + s + 1
	u = Y
	v = 0
	d = k
	w = Y - k
b:
	ac = u + v
	if ac < l1 {
		V = ac
		j = u
		s = v
		k = d
		f = w
		goto g
	}
	aw = base.B2i32(d < c)
	if d < c {
		goto i
	}
	g = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = g
	ad = l2 + 12
	if d < c {
		goto k
	}
	C = w
l:
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
	ae = 1
	af = g << (uint(ae) % 32)
	D = 0
	if af == D {
		x = D
		goto c
	}
	E = l0
	F = l0 + C<<(uint(ae)%32)
	ag = af
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah != ai {
		goto n
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		E = E + aj
		F = F + aj
		ag = ak
		goto m
	}
	x = D
c:
	ax = base.B2i32(x == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = ax
	if x == 0 {
		goto o
	}
	al = l1 - g
	if al < g {
		goto p
	}
	am = al
q:
	*(*int32)(unsafe.Add(a, uint32(ad))) = am + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	an = l1<<1 + l0
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(an+-2))))
	G = -1
	H = an + -4
r:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if (az^ay)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 0 - G
t:
	ap = 255
	if uint32(l1) < uint32(ap) {
		goto u
	}
	l = ap
v:
	b = base.I64_extend_i32_u(l) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	aq = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(aq))) = b
	ar = 1
	I = l0 + (l1<<(uint(ar)%32) - l<<(uint(ar)%32))
	as = l1 - l
	J = l + -1
w:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(aq+aA&63))) = uint8(J)
	at = as + 1
	if at < l1 {
		I = I + 2
		as = at
		J = J + -1
		goto w
	}
	return
e:
	S = i + n + 1
	c = h
	p = S
	q = S - h
	r = 0
	goto a
f:
	o = n + 1
	au = base.B2i32(o == e)
	if o == e {
		goto x
	}
	Q = o
y:
	if o == e {
		goto z
	}
	R = 0
A:
	c = h
	p = R + i
	q = e
	r = Q
	goto a
x:
	Q = 0
	goto y
z:
	R = e
	goto A
h:
	if X != W {
		goto B
	}
	t = s + 1
	av = base.B2i32(t == f)
	if t == f {
		goto C
	}
	Z = t
D:
	if t == f {
		goto E
	}
	aa = 0
F:
	u = aa + j
	v = Z
	d = k
	w = f
	goto b
B:
	ab = 1
	u = j + ab
	v = 0
	d = j
	w = ab
	goto b
C:
	Z = 0
	goto D
E:
	aa = f
	goto F
i:
	g = c
	goto j
k:
	C = q
	goto l
n:
	x = ah - ai
	goto c
p:
	am = g
	goto q
s:
	ao = G + -1
	if 0 < l1+ao {
		G = ao
		H = H + -2
		goto r
	}
	goto t
u:
	l = l1
	goto v
}
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ch, eE, b, ci, F, v, cj, G, aQ, U, aR, ck, cl, cm, cn, co int32
	var V, cp, aS, cq, cr, cs, ct, cu, cv, cw, cx, cy, aT, H, f, u int32
	var cz, aU, eF, eG, cA, W, X, eH, eI, cB, eJ, cC, cD, cE, Y, Z int32
	var I, cF, cG, cH, aV, q, cI, g, J, c, cJ, aW, K, cK, j, w int32
	var aa, L, eK, aX, cL, cM, ab, aY, cN, aZ, x, eL, cO, a0, a1, cP int32
	var ac, ad, a2, r, eM, ae, cQ, a3, a4, a5, a6, eN, eO, a7, cR, cS int32
	var cT, cU, af, eP, eQ, cV, a8, eR, ag, cW, cX, cY, a9, cZ, ba, bb int32
	var c0, c1, c2, ah, eS, c3, y, c4, c5, bc, bd, ai, be, eT, eU, c6 int32
	var c7, c8, bf, bg, c9, eV, eW, da, db, bh, bi, eX, dc, bj, bk, dd int32
	var aj, eY, de, ak, df, dg, bl, bm, dh, eZ, e0, di, dj, dk, k, al int32
	var am, dl, dm, h, N, d, dn, bn, O, do, l, z, an, P, e1, bo int32
	var dp, dq, ao, bp, dr, bq, A, e2, ds, br, bs, dt, ap, aq, bt, s int32
	var e3, ar, du, bu, bv, bw, bx, e4, e5, by, dv, dw, dx, dy, as, e6 int32
	var e7, dz, bz, e8, at, dA, dB, dC, bA, dD, bB, bC, dE, dF, dG, au int32
	var e9, dH, B, dI, dJ, bD, bE, av, bF, fa, fb, dK, dL, dM, bG, bH int32
	var dN, fc, fd, dO, dP, bI, bJ, fe, dQ, bK, bL, dR, aw, ff, dS, ax int32
	var dT, dU, bM, bN, dV, fg, fh, dW, dX, dY, n, ay, az, aA, bO, dZ int32
	var d0, bP, aB, i, Q, e, d1, bQ, R, d2, o, C, aC, S, fi, bR int32
	var d3, d4, aD, bS, d5, bT, D, fj, d6, bU, bV, d7, aE, aF, bW, t int32
	var fk, aG, d8, bX, bY, bZ, b0, fl, fm, b1, d9, ea, eb, ec, aH, fn int32
	var fo, ed, b2, fp, aI, ee, ef, eg, b3, eh, b4, b5, ei, ej, ek, aJ int32
	var fq, el, E, em, en, b6, b7, aK, b8, fr, fs, eo, ep, eq, b9, ca int32
	var er, ft, fu, es, et, cb, cc, fv, eu, cd, ce, ev, aL, fw, ew, aM int32
	var ex, ey, cf, cg, ez, fx, fy, eA, eB, eC, p, aN, aO, eD, aP, T int32
	_, _, _ = eM, e3, fk
	ch = 0
	eE = m.G0
	b = eE - 96
	m.G0 = b
	ci = -2
	F = l1 - l3
	v = l3 + -1
	cj = v << 2
	G = *(*int32)(unsafe.Add(a, uint32(l2+cj)))
	aQ = l3 + ci
	U = l2
	aR = ch
	ck = ch
	cl = v
G:
	cm = *(*int32)(unsafe.Add(a, uint32(U)))
	if cm == G {
		goto H
	}
	cn = cl
I:
	co = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if co == G {
		goto J
	}
	V = cn
K:
	cp = 1
	aS = int32(int64(cp<<(uint(co)%32)) | int64(int32(int64(cp<<(uint(cm)%32))|int64(ck))))
	cq = aQ + -2
	cr = U + 8
	cs = aR + 2
	if v&ci != cs {
		aQ = cq
		U = cr
		aR = cs
		ck = aS
		cl = V
		goto G
	}
	if v&1 == 0 {
		cv = aS
		cw = V
		goto L
	}
	ct = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ct == G {
		goto M
	}
	cu = V
N:
	cv = int32(int64(int32(1)<<(uint(ct)%32)) | int64(aS))
	cw = cu
L:
	cx = 0
	if F < cx {
		cG = cx
		goto O
	}
	cy = int32(int64(cv) | int64(int32(1)<<(uint(G)%32)))
	aT = 0
	H = aT
	f = aT
	u = aT
P:
	cz = f << 2
	aU = l0 + cj + cz
	eF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if eF == G {
		goto Q
	}
	if F <= f {
		Y = H
		Z = f
		I = u
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if int32(uint32(cy)>>(uint(eG)%32))&1 != 0 {
		goto R
	}
	cA = l3
S:
	Y = H
	Z = cA + f
	I = u
h:
	cF = Z + 1
	if cF <= F {
		H = Y
		f = cF
		u = I
		goto P
	}
	cG = I
O:
	if l5 != 0 {
		goto T
	}
	cH = cG
U:
	T = cH
d:
	m.G0 = b + 96
	return T
H:
	cn = aQ
	goto I
J:
	V = v + (aR ^ -2)
	goto K
M:
	cu = cq
	goto N
V:
	aV = l1 - f
	q = l0 + f<<2
	if l5 == 0 {
		goto W
	}
	cI = b + 8
	Fn3519(m, l2, l3, cI)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	J = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cJ = J + c
	if g < cJ {
		goto X
	}
	aW = cJ
Y:
	K = b + 32
	cK = 2
	j = q + aV<<(uint(cK)%32)
	w = q + g<<(uint(cK)%32) + -4
	aa = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = *(*int32)(unsafe.Add(a, uint32(cI)))
	eK = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if eK == 0 {
		goto Z
	}
	if uint32(j) <= uint32(w) {
		k = -1
		goto a
	}
	aX = g - aa
	if aX < c {
		goto aa
	}
	cL = aX
ab:
	cM = cL - c + 1
	ab = 2
	aY = aa << (uint(ab) % 32)
	cN = 4
	aZ = -1
	x = w
j:
	eL = *(*int32)(unsafe.Add(a, uint32(x)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(K+eL&63))))
	a0 = cO << 2
	a1 = x + a0
	if cO != 0 {
		goto ac
	}
	cP = 5
ad:
	switch cP {
	case 0:
		x = a1
		goto j
	default:
		k = aZ
	case 5:
		goto ae
	}
a:
	am = k
k:
	if am == -1 {
		goto af
	}
	dl = am + f
ag:
	T = dl
	goto d
Q:
	W = -1
	X = 0
ah:
	eH = *(*int32)(unsafe.Add(a, uint32(l0+cz+X)))
	eI = *(*int32)(unsafe.Add(a, uint32(l2+X)))
	if eH == eI {
		goto ai
	}
	if l3+W == 0 {
		goto l
	}
	cB = H - W
	if cB <= int32(uint32(l3)>>2) {
		goto aj
	}
	if 2000 < F-f {
		goto V
	}
aj:
	if F <= f {
		goto ak
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if int32(uint32(cy)>>(uint(eJ)%32))&1 == 0 {
		cC = l3
		goto al
	}
ak:
	cC = cw
al:
	Y = cB
	Z = cC + f
	I = u
	goto h
R:
	cA = 0
	goto S
l:
	if l5 != 0 {
		T = f
		goto d
	}
	cE = u + 1
	if cE != l4 {
		goto am
	}
	T = l4
	goto d
ai:
	cD = W + -1
	if l3+cD != 0 {
		W = cD
		X = X + 4
		goto ah
	}
	goto l
am:
	Y = H
	Z = f + v
	I = cE
	goto h
T:
	cH = -1
	goto U
W:
	dm = b + 8
	Fn3519(m, l2, l3, dm)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dn = N + d
	if h < dn {
		goto an
	}
	bn = dn
ao:
	O = b + 32
	do = 2
	l = q + aV<<(uint(do)%32)
	z = q + h<<(uint(do)%32) + -4
	an = *(*int32)(unsafe.Add(a, uint32(b+20)))
	P = *(*int32)(unsafe.Add(a, uint32(dm)))
	e1 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e1 == 0 {
		goto ap
	}
	if uint32(l) <= uint32(z) {
		n = -1
		goto b
	}
	bo = h - an
	if bo < d {
		goto aq
	}
	dp = bo
ar:
	dq = dp - d + 1
	ao = 2
	bp = an << (uint(ao) % 32)
	dr = 4
	bq = -1
	A = z
m:
	e2 = *(*int32)(unsafe.Add(a, uint32(A)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(O+e2&63))))
	br = ds << 2
	bs = A + br
	if ds != 0 {
		goto as
	}
	dt = 5
at:
	switch dt {
	case 0:
		A = bs
		goto m
	default:
		n = bq
	case 5:
		goto au
	}
b:
	az = n
n:
	if az != -1 {
		goto av
	}
	aP = 0
i:
	T = aP + u
	goto d
X:
	aW = g
	goto Y
e:
	am = (al - q) >> 2
	goto k
Z:
	cZ = -1
	if uint32(j) <= uint32(w) {
		k = cZ
		goto a
	}
	if aa < J {
		goto aw
	}
	ba = aa
ax:
	bb = 0 - g
	if g <= c {
		goto ay
	}
	c0 = 2
	c1 = c << (uint(c0) % 32)
	c2 = -1
	ah = w
o:
	eS = *(*int32)(unsafe.Add(a, uint32(ah)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(K+eS&63))))
	y = ah + c3<<2
	if c3 != 0 {
		goto az
	}
	c4 = 17
aA:
	switch c4 {
	case 0:
		ah = y
		goto o
	default:
		k = c2
		goto a
	case 17:
		goto aB
	}
aa:
	cL = c
	goto ab
ae:
	ac = a1
	ad = x + (cN - g<<(uint(ab)%32)) + a0
	a2 = x + (cN - c<<(uint(ab)%32)) + a0
	r = 0
aC:
	eM = base.B2i32(r < c)
	if r < c {
		goto aD
	}
	ae = r
aE:
	if g <= ae {
		goto p
	}
	cQ = ae << 2
	a3 = ad
	a4 = L
	a5 = ae
	a6 = a2
aF:
	eN = *(*int32)(unsafe.Add(a, uint32(a4+cQ)))
	eO = *(*int32)(unsafe.Add(a, uint32(a3+cQ)))
	if eN != eO {
		goto aG
	}
	a7 = 4
	cR = a5 + 1
	if g == cR {
		goto p
	}
	a3 = a3 + a7
	a4 = a4 + a7
	a5 = cR
	a6 = a6 + a7
	goto aF
ac:
	cP = base.B2i32(uint32(j) <= uint32(a1))
	goto ad
q:
	if uint32(a9) < uint32(j) {
		x = a9
		goto j
	}
	k = aZ
	goto a
aH:
	am = (ac + (0-g)<<(uint(ab)%32) + 4 - q) >> 2
	goto k
p:
	if c <= r {
		goto r
	}
	cU = c - r
	af = r << 2
aI:
	eP = *(*int32)(unsafe.Add(a, uint32(L+af)))
	eQ = *(*int32)(unsafe.Add(a, uint32(ad+af)))
	if eP != eQ {
		goto aJ
	}
	cV = cU + -1
	if cV == 0 {
		goto r
	}
	cU = cV
	af = af + 4
	goto aI
aD:
	ae = c
	goto aE
aG:
	if r < c {
		goto aK
	}
	cS = r
aL:
	if a5 < aW {
		goto aM
	}
	cT = a6 + cS<<2
aN:
	a9 = cT
	goto q
aK:
	cS = c
	goto aL
aM:
	cT = ac + J<<2
	goto aN
r:
	goto aH
aJ:
	a8 = ac + aY
	if uint32(j) <= uint32(a8) {
		k = aZ
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a8)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(K+eR&63))))
	if ag < cM {
		goto aO
	}
	cW = ag
aP:
	if ag != 0 {
		goto aQ
	}
	cX = 0
aR:
	cY = a8 + cX<<2
	if ag == 0 {
		ac = cY
		ad = ad + aY
		a2 = a2 + aY
		r = aX
		goto aC
	}
	a9 = cY
	goto q
aO:
	cW = cM
	goto aP
aQ:
	cX = cW
	goto aR
aw:
	ba = J
	goto ax
ay:
	if 0 < c {
		goto aS
	}
	bi = w
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(bi)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(K+eX&63))))
	bj = bi + dc<<2
	if dc != 0 {
		goto aU
	}
	bk = 17
aV:
	if bk == 0 {
		bi = bj
		goto aT
	}
	if bk != 17 {
		k = cZ
		goto a
	}
	al = bj + bb<<2 + 4
	goto e
aB:
	c5 = 4
	bc = y + bb<<2 + c5
	bd = L + c1
	ai = y + c5
	be = c
aW:
	eT = *(*int32)(unsafe.Add(a, uint32(bd)))
	eU = *(*int32)(unsafe.Add(a, uint32(ai+(c1-g<<(uint(c0)%32)))))
	if eT == eU {
		goto aX
	}
	if be < aW {
		goto aY
	}
	c6 = ai
aZ:
	bh = c6
a0:
	if uint32(bh) < uint32(j) {
		ah = bh
		goto o
	}
	k = c2
	goto a
az:
	c4 = base.B2i32(uint32(j) <= uint32(y))
	goto aA
a1:
	if c < 1 {
		al = bc
		goto e
	}
	bf = bc
	bg = L
	c9 = c
a2:
	eV = *(*int32)(unsafe.Add(a, uint32(bg)))
	eW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if eV != eW {
		goto a3
	}
	da = 4
	db = c9 + -1
	if db == 0 {
		al = bc
		goto e
	}
	bf = bf + da
	bg = bg + da
	c9 = db
	goto a2
aX:
	c7 = 4
	c8 = be + 1
	if g != c8 {
		bd = bd + c7
		ai = ai + c7
		be = c8
		goto aW
	}
	goto a1
aY:
	c6 = y + J<<2
	goto aZ
a3:
	bh = y + ba<<2
	goto a0
aS:
	dd = -1
	aj = w
s:
	eY = *(*int32)(unsafe.Add(a, uint32(aj)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(K+eY&63))))
	ak = aj + de<<2
	if de != 0 {
		goto a4
	}
	df = 17
a5:
	switch df {
	case 0:
		aj = ak
		goto s
	default:
		k = dd
		goto a
	case 17:
		goto a6
	}
aU:
	bk = base.B2i32(uint32(j) <= uint32(bj))
	goto aV
a7:
	k = dd
	goto a
a6:
	dg = ak + bb<<2 + 4
	bl = dg
	bm = L
	dh = c
a8:
	eZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if eZ != e0 {
		goto a9
	}
	di = 4
	dj = dh + -1
	if dj == 0 {
		al = dg
		goto e
	}
	bl = bl + di
	bm = bm + di
	dh = dj
	goto a8
a4:
	df = base.B2i32(uint32(j) <= uint32(ak))
	goto a5
a9:
	dk = ak + ba<<2
	if uint32(dk) < uint32(j) {
		aj = dk
		goto s
	}
	goto a7
af:
	dl = -1
	goto ag
av:
	aA = l4 - u
	if aA == 1 {
		aP = aA
		goto i
	}
	bO = 1
	dZ = az
	d0 = 0
ba:
	bP = dZ + l3 + d0
	aB = q + bP<<2
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d1 = Q + e
	if i < d1 {
		goto bb
	}
	bQ = d1
bc:
	R = b + 32
	d2 = 2
	o = aB + (aV-bP)<<(uint(d2)%32)
	C = aB + i<<(uint(d2)%32) + -4
	aC = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fi = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if fi == 0 {
		goto bd
	}
	if uint32(o) <= uint32(C) {
		p = -1
		goto c
	}
	bR = i - aC
	if bR < e {
		goto be
	}
	d3 = bR
bf:
	d4 = d3 - e + 1
	aD = 2
	bS = aC << (uint(aD) % 32)
	d5 = 4
	bT = -1
	D = C
t:
	fj = *(*int32)(unsafe.Add(a, uint32(D)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(R+fj&63))))
	bU = d6 << 2
	bV = D + bU
	if d6 != 0 {
		goto bg
	}
	d7 = 5
bh:
	switch d7 {
	case 0:
		D = bV
		goto t
	default:
		p = bT
	case 5:
		goto bi
	}
c:
	aO = p
u:
	if aO == -1 {
		goto bj
	}
	eD = bO + 1
	if aA == eD {
		aP = aA
		goto i
	}
	bO = eD
	dZ = aO
	d0 = bP
	goto ba
an:
	bn = h
	goto ao
f:
	az = (ay - q) >> 2
	goto n
ap:
	dD = -1
	if uint32(l) <= uint32(z) {
		n = dD
		goto b
	}
	if an < N {
		goto bk
	}
	bB = an
bl:
	bC = 0 - h
	if h <= d {
		goto bm
	}
	dE = 2
	dF = d << (uint(dE) % 32)
	dG = -1
	au = z
v:
	e9 = *(*int32)(unsafe.Add(a, uint32(au)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(O+e9&63))))
	B = au + dH<<2
	if dH != 0 {
		goto bn
	}
	dI = 17
bo:
	switch dI {
	case 0:
		au = B
		goto v
	default:
		n = dG
		goto b
	case 17:
		goto bp
	}
aq:
	dp = d
	goto ar
au:
	ap = bs
	aq = A + (dr - h<<(uint(ao)%32)) + br
	bt = A + (dr - d<<(uint(ao)%32)) + br
	s = 0
bq:
	e3 = base.B2i32(s < d)
	if s < d {
		goto br
	}
	ar = s
bs:
	if h <= ar {
		goto w
	}
	du = ar << 2
	bu = aq
	bv = P
	bw = ar
	bx = bt
bt:
	e4 = *(*int32)(unsafe.Add(a, uint32(bv+du)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bu+du)))
	if e4 != e5 {
		goto bu
	}
	by = 4
	dv = bw + 1
	if h == dv {
		goto w
	}
	bu = bu + by
	bv = bv + by
	bw = dv
	bx = bx + by
	goto bt
as:
	dt = base.B2i32(uint32(l) <= uint32(bs))
	goto at
x:
	if uint32(bA) < uint32(l) {
		A = bA
		goto m
	}
	n = bq
	goto b
bv:
	az = (ap + (0-h)<<(uint(ao)%32) + 4 - q) >> 2
	goto n
w:
	if d <= s {
		goto y
	}
	dy = d - s
	as = s << 2
bw:
	e6 = *(*int32)(unsafe.Add(a, uint32(P+as)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aq+as)))
	if e6 != e7 {
		goto bx
	}
	dz = dy + -1
	if dz == 0 {
		goto y
	}
	dy = dz
	as = as + 4
	goto bw
br:
	ar = d
	goto bs
bu:
	if s < d {
		goto by
	}
	dw = s
bz:
	if bw < bn {
		goto bA
	}
	dx = bx + dw<<2
bB:
	bA = dx
	goto x
by:
	dw = d
	goto bz
bA:
	dx = ap + N<<2
	goto bB
y:
	goto bv
bx:
	bz = ap + bp
	if uint32(l) <= uint32(bz) {
		n = bq
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(O+e8&63))))
	if at < dq {
		goto bC
	}
	dA = at
bD:
	if at != 0 {
		goto bE
	}
	dB = 0
bF:
	dC = bz + dB<<2
	if at == 0 {
		ap = dC
		aq = aq + bp
		bt = bt + bp
		s = bo
		goto bq
	}
	bA = dC
	goto x
bC:
	dA = dq
	goto bD
bE:
	dB = dA
	goto bF
bk:
	bB = N
	goto bl
bm:
	if 0 < d {
		goto bG
	}
	bJ = z
bH:
	fe = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+fe&63))))
	bK = bJ + dQ<<2
	if dQ != 0 {
		goto bI
	}
	bL = 17
bJ:
	if bL == 0 {
		bJ = bK
		goto bH
	}
	if bL != 17 {
		n = dD
		goto b
	}
	ay = bK + bC<<2 + 4
	goto f
bp:
	dJ = 4
	bD = B + bC<<2 + dJ
	bE = P + dF
	av = B + dJ
	bF = d
bK:
	fa = *(*int32)(unsafe.Add(a, uint32(bE)))
	fb = *(*int32)(unsafe.Add(a, uint32(av+(dF-h<<(uint(dE)%32)))))
	if fa == fb {
		goto bL
	}
	if bF < bn {
		goto bM
	}
	dK = av
bN:
	bI = dK
bO:
	if uint32(bI) < uint32(l) {
		au = bI
		goto v
	}
	n = dG
	goto b
bn:
	dI = base.B2i32(uint32(l) <= uint32(B))
	goto bo
bP:
	if d < 1 {
		ay = bD
		goto f
	}
	bG = bD
	bH = P
	dN = d
bQ:
	fc = *(*int32)(unsafe.Add(a, uint32(bH)))
	fd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if fc != fd {
		goto bR
	}
	dO = 4
	dP = dN + -1
	if dP == 0 {
		ay = bD
		goto f
	}
	bG = bG + dO
	bH = bH + dO
	dN = dP
	goto bQ
bL:
	dL = 4
	dM = bF + 1
	if h != dM {
		bE = bE + dL
		av = av + dL
		bF = dM
		goto bK
	}
	goto bP
bM:
	dK = B + N<<2
	goto bN
bR:
	bI = B + bB<<2
	goto bO
bG:
	dR = -1
	aw = z
z:
	ff = *(*int32)(unsafe.Add(a, uint32(aw)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(O+ff&63))))
	ax = aw + dS<<2
	if dS != 0 {
		goto bS
	}
	dT = 17
bT:
	switch dT {
	case 0:
		aw = ax
		goto z
	default:
		n = dR
		goto b
	case 17:
		goto bU
	}
bI:
	bL = base.B2i32(uint32(l) <= uint32(bK))
	goto bJ
bV:
	n = dR
	goto b
bU:
	dU = ax + bC<<2 + 4
	bM = dU
	bN = P
	dV = d
bW:
	fg = *(*int32)(unsafe.Add(a, uint32(bN)))
	fh = *(*int32)(unsafe.Add(a, uint32(bM)))
	if fg != fh {
		goto bX
	}
	dW = 4
	dX = dV + -1
	if dX == 0 {
		ay = dU
		goto f
	}
	bM = bM + dW
	bN = bN + dW
	dV = dX
	goto bW
bS:
	dT = base.B2i32(uint32(l) <= uint32(ax))
	goto bT
bX:
	dY = ax + bB<<2
	if uint32(dY) < uint32(l) {
		aw = dY
		goto z
	}
	goto bV
bj:
	aP = bO
	goto i
bb:
	bQ = i
	goto bc
g:
	aO = (aN - aB) >> 2
	goto u
bd:
	eh = -1
	if uint32(o) <= uint32(C) {
		p = eh
		goto c
	}
	if aC < Q {
		goto bY
	}
	b4 = aC
bZ:
	b5 = 0 - i
	if i <= e {
		goto b0
	}
	ei = 2
	ej = e << (uint(ei) % 32)
	ek = -1
	aJ = C
A:
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(R+fq&63))))
	E = aJ + el<<2
	if el != 0 {
		goto b1
	}
	em = 17
b2:
	switch em {
	case 0:
		aJ = E
		goto A
	default:
		p = ek
		goto c
	case 17:
		goto b3
	}
be:
	d3 = e
	goto bf
bi:
	aE = bV
	aF = D + (d5 - i<<(uint(aD)%32)) + bU
	bW = D + (d5 - e<<(uint(aD)%32)) + bU
	t = 0
b4:
	fk = base.B2i32(t < e)
	if t < e {
		goto b5
	}
	aG = t
b6:
	if i <= aG {
		goto B
	}
	d8 = aG << 2
	bX = aF
	bY = S
	bZ = aG
	b0 = bW
b7:
	fl = *(*int32)(unsafe.Add(a, uint32(bY+d8)))
	fm = *(*int32)(unsafe.Add(a, uint32(bX+d8)))
	if fl != fm {
		goto b8
	}
	b1 = 4
	d9 = bZ + 1
	if i == d9 {
		goto B
	}
	bX = bX + b1
	bY = bY + b1
	bZ = d9
	b0 = b0 + b1
	goto b7
bg:
	d7 = base.B2i32(uint32(o) <= uint32(bV))
	goto bh
C:
	if uint32(b3) < uint32(o) {
		D = b3
		goto t
	}
	p = bT
	goto c
b9:
	aO = (aE + (0-i)<<(uint(aD)%32) + 4 - aB) >> 2
	goto u
B:
	if e <= t {
		goto D
	}
	ec = e - t
	aH = t << 2
ca:
	fn = *(*int32)(unsafe.Add(a, uint32(S+aH)))
	fo = *(*int32)(unsafe.Add(a, uint32(aF+aH)))
	if fn != fo {
		goto cb
	}
	ed = ec + -1
	if ed == 0 {
		goto D
	}
	ec = ed
	aH = aH + 4
	goto ca
b5:
	aG = e
	goto b6
b8:
	if t < e {
		goto cc
	}
	ea = t
cd:
	if bZ < bQ {
		goto ce
	}
	eb = b0 + ea<<2
cf:
	b3 = eb
	goto C
cc:
	ea = e
	goto cd
ce:
	eb = aE + Q<<2
	goto cf
D:
	goto b9
cb:
	b2 = aE + bS
	if uint32(o) <= uint32(b2) {
		p = bT
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b2)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(R+fp&63))))
	if aI < d4 {
		goto cg
	}
	ee = aI
ch:
	if aI != 0 {
		goto ci
	}
	ef = 0
cj:
	eg = b2 + ef<<2
	if aI == 0 {
		aE = eg
		aF = aF + bS
		bW = bW + bS
		t = bR
		goto b4
	}
	b3 = eg
	goto C
cg:
	ee = d4
	goto ch
ci:
	ef = ee
	goto cj
bY:
	b4 = Q
	goto bZ
b0:
	if 0 < e {
		goto ck
	}
	cc = C
cl:
	fv = *(*int32)(unsafe.Add(a, uint32(cc)))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(R+fv&63))))
	cd = cc + eu<<2
	if eu != 0 {
		goto cm
	}
	ce = 17
cn:
	if ce == 0 {
		cc = cd
		goto cl
	}
	if ce != 17 {
		p = eh
		goto c
	}
	aN = cd + b5<<2 + 4
	goto g
b3:
	en = 4
	b6 = E + b5<<2 + en
	b7 = S + ej
	aK = E + en
	b8 = e
co:
	fr = *(*int32)(unsafe.Add(a, uint32(b7)))
	fs = *(*int32)(unsafe.Add(a, uint32(aK+(ej-i<<(uint(ei)%32)))))
	if fr == fs {
		goto cp
	}
	if b8 < bQ {
		goto cq
	}
	eo = aK
cr:
	cb = eo
cs:
	if uint32(cb) < uint32(o) {
		aJ = cb
		goto A
	}
	p = ek
	goto c
b1:
	em = base.B2i32(uint32(o) <= uint32(E))
	goto b2
ct:
	if e < 1 {
		aN = b6
		goto g
	}
	b9 = b6
	ca = S
	er = e
cu:
	ft = *(*int32)(unsafe.Add(a, uint32(ca)))
	fu = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ft != fu {
		goto cv
	}
	es = 4
	et = er + -1
	if et == 0 {
		aN = b6
		goto g
	}
	b9 = b9 + es
	ca = ca + es
	er = et
	goto cu
cp:
	ep = 4
	eq = b8 + 1
	if i != eq {
		b7 = b7 + ep
		aK = aK + ep
		b8 = eq
		goto co
	}
	goto ct
cq:
	eo = E + Q<<2
	goto cr
cv:
	cb = E + b4<<2
	goto cs
ck:
	ev = -1
	aL = C
E:
	fw = *(*int32)(unsafe.Add(a, uint32(aL)))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(R+fw&63))))
	aM = aL + ew<<2
	if ew != 0 {
		goto cw
	}
	ex = 17
cx:
	switch ex {
	case 0:
		aL = aM
		goto E
	default:
		p = ev
		goto c
	case 17:
		goto cy
	}
cm:
	ce = base.B2i32(uint32(o) <= uint32(cd))
	goto cn
F:
	p = ev
	goto c
cy:
	ey = aM + b5<<2 + 4
	cf = ey
	cg = S
	ez = e
cz:
	fx = *(*int32)(unsafe.Add(a, uint32(cg)))
	fy = *(*int32)(unsafe.Add(a, uint32(cf)))
	if fx != fy {
		goto cA
	}
	eA = 4
	eB = ez + -1
	if eB == 0 {
		aN = ey
		goto g
	}
	cf = cf + eA
	cg = cg + eA
	ez = eB
	goto cz
cw:
	ex = base.B2i32(uint32(o) <= uint32(aM))
	goto cx
cA:
	eC = aM + b4<<2
	if uint32(eC) < uint32(o) {
		aL = eC
		goto E
	}
	goto F
	goto F
}
func Fn3519(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, y, L, h, i, e, n, z, N, O, P, o, au, Q, R, S int32
	var c, p, q, r, T, A, U, V, j, s, k, f, B, W, X, Y int32
	var t, av, Z, aa, ab, u, v, d, w, ac, aw, g, ad, C, ae, af int32
	var D, E, F, ag, ah, ai, aj, ak, x, ax, al, am, an, ay, G, H int32
	var az, ao, ap, l, aq, ar, I, as, J, aA, at int32
	var b int64
	_, _, _ = au, av, aw
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	y = 1
	L = y
	h = K
	i = y
	e = y
	n = K
d:
	z = 2
	N = *(*int32)(unsafe.Add(a, uint32(l0+L<<(uint(z)%32))))
	O = *(*int32)(unsafe.Add(a, uint32(l0+h<<(uint(z)%32)+n<<(uint(z)%32))))
	if uint32(N) < uint32(O) {
		goto e
	}
	if N == O {
		goto f
	}
	P = 1
	c = i
	p = i + P
	q = P
	r = 0
a:
	T = p + r
	if T < l1 {
		L = T
		h = c
		i = p
		e = q
		n = r
		goto d
	}
	A = 1
	U = 0
	V = A
	j = A
	s = U
	k = U
	f = A
g:
	B = 2
	W = *(*int32)(unsafe.Add(a, uint32(l0+k<<(uint(B)%32)+s<<(uint(B)%32))))
	X = *(*int32)(unsafe.Add(a, uint32(l0+V<<(uint(B)%32))))
	if uint32(X) <= uint32(W) {
		goto h
	}
	Y = j + s + 1
	u = Y
	v = 0
	d = k
	w = Y - k
b:
	ac = u + v
	if ac < l1 {
		V = ac
		j = u
		s = v
		k = d
		f = w
		goto g
	}
	aw = base.B2i32(d < c)
	if d < c {
		goto i
	}
	g = d
j:
	*(*int32)(unsafe.Add(a, uint32(l2+8))) = g
	ad = l2 + 12
	if d < c {
		goto k
	}
	C = w
l:
	*(*int32)(unsafe.Add(a, uint32(ad))) = C
	ae = 2
	af = g << (uint(ae) % 32)
	D = 0
	if af == D {
		x = D
		goto c
	}
	E = l0
	F = l0 + C<<(uint(ae)%32)
	ag = af
m:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah != ai {
		goto n
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		E = E + aj
		F = F + aj
		ag = ak
		goto m
	}
	x = D
c:
	ax = base.B2i32(x == 0)
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = ax
	if x == 0 {
		goto o
	}
	al = l1 - g
	if al < g {
		goto p
	}
	am = al
q:
	*(*int32)(unsafe.Add(a, uint32(ad))) = am + 1
o:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = l1
	an = l1<<2 + l0
	ay = *(*int32)(unsafe.Add(a, uint32(an+-4)))
	G = -1
	H = an + -8
r:
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if (az^ay)&63 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 0 - G
t:
	ap = 255
	if uint32(l1) < uint32(ap) {
		goto u
	}
	l = ap
v:
	b = base.I64_extend_i32_u(l) * 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(l2+80))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+72))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+64))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+56))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+48))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+40))) = b
	*(*int64)(unsafe.Add(a, uint32(l2+32))) = b
	aq = l2 + 24
	*(*int64)(unsafe.Add(a, uint32(aq))) = b
	ar = 2
	I = l0 + (l1<<(uint(ar)%32) - l<<(uint(ar)%32))
	as = l1 - l
	J = l + -1
w:
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*uint8)(unsafe.Add(a, uint32(aq+aA&63))) = uint8(J)
	at = as + 1
	if at < l1 {
		I = I + 4
		as = at
		J = J + -1
		goto w
	}
	return
e:
	S = i + n + 1
	c = h
	p = S
	q = S - h
	r = 0
	goto a
f:
	o = n + 1
	au = base.B2i32(o == e)
	if o == e {
		goto x
	}
	Q = o
y:
	if o == e {
		goto z
	}
	R = 0
A:
	c = h
	p = R + i
	q = e
	r = Q
	goto a
x:
	Q = 0
	goto y
z:
	R = e
	goto A
h:
	if X != W {
		goto B
	}
	t = s + 1
	av = base.B2i32(t == f)
	if t == f {
		goto C
	}
	Z = t
D:
	if t == f {
		goto E
	}
	aa = 0
F:
	u = aa + j
	v = Z
	d = k
	w = f
	goto b
B:
	ab = 1
	u = j + ab
	v = 0
	d = j
	w = ab
	goto b
C:
	Z = 0
	goto D
E:
	aa = f
	goto F
i:
	g = c
	goto j
k:
	C = q
	goto l
n:
	x = ah - ai
	goto c
p:
	am = g
	goto q
s:
	ao = G + -1
	if 0 < l1+ao {
		G = ao
		H = H + -4
		goto r
	}
	goto t
u:
	l = l1
	goto v
}
func Fn3597(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, be, b, bf, ad, f, g, D, E, bg, U, bh, bi, ae, w, F int32
	var bj, af, ag, ah, ai, aj, s, ak, al, bk, am, an, ao, bl, ap, bm int32
	var G, h, x, i, j, H, I, bn, V, bo, bp, aq, y, J, bq, ar int32
	var as, at, au, av, t, aw, ax, br, ay, az, aA, bs, aB, bt, K, k int32
	var L, z, aC, bu, aD, N, aE, e, aF, aG, aH, aI, aJ, W, aK, aL int32
	var aM, X, A, O, P, Q, u, bv, c, bw, aN, aO, bx, by, bz, bA int32
	var bB, bC, d, B, aP, bD, aQ, bE, aR, l, aS, bF, C, bG, R, S int32
	var bH, bI, aT, n, aU, Y, aV, aW, aX, T, bJ, bK, Z, aY, aZ, a0 int32
	var a1, a2, a3, aa, a4, bL, a5, bM, ab, o, p, q, r, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, v int32
	ac = 0
	be = m.G0
	b = be - 64
	m.G0 = b
	bf = Fn3589(m, l0+12, b+52, b+16, b+40, b+28, b+24, b+20)
	a = m.M
	if uint32(bf) < 2 {
		v = ac
		goto b
	}
	ad = 19619644
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if f == 0 {
		x = ad
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if g != 0 {
		goto l
	}
	if D < E {
		goto l
	}
	bg = Fn3457(m, f)
	a = m.M
	h = bg
c:
	if h == 0 {
		v = ac
		goto b
	}
	x = h
r:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		z = ad
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	I = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if j != 0 {
		goto n
	}
	if H < I {
		goto n
	}
	bn = Fn3457(m, i)
	a = m.M
	k = bn
d:
	if k != 0 {
		z = k
		goto m
	}
	L = 0
	o = L
	p = L
	q = L
	r = L
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		goto o
	}
	Fn2323(m, x)
	a = m.M
o:
	if o == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto i
	}
	Fn2323(m, o)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto j
	}
	Fn2323(m, q)
	a = m.M
j:
	if r == 0 {
		v = p
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		v = p
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		v = p
		goto b
	}
	Fn2323(m, r)
	a = m.M
	v = p
b:
	m.G0 = b + 64
	return v
l:
	if g < 0 {
		goto s
	}
	if D < E {
		goto t
	}
	U = E
u:
	if -1 < U {
		goto v
	}
s:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, bi, 16906276)
	a = m.M
	h = bh
	goto c
v:
	ae = 19697544
	if D < g {
		G = ae
		goto f
	}
	if E <= g {
		G = ae
		goto f
	}
	w = U - g
	F = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if F&64 == 0 {
		goto w
	}
	if F&32 == 0 {
		goto x
	}
	af = f + 20
y:
	ag = af + g
	if w != 1 {
		goto z
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	ai = ah & 255
	if ah < 0 {
		goto A
	}
	aj = ai*24 + 19724404
B:
	h = aj
	goto c
t:
	U = D
	goto u
f:
	h = G
	goto c
w:
	an = f + 28
	ao = int32(uint32(F)>>2) & 7
	if F&32 != 0 {
		ap = an
		goto C
	}
	bl = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = bl
C:
	bm = Fn3316(m, ao, ap+ao*g, w)
	a = m.M
	G = bm
	goto f
x:
	bj = *(*int32)(unsafe.Add(a, uint32(f+28)))
	af = bj
	goto y
z:
	s = Fn3297(m, w, 127)
	a = m.M
	if s != 0 {
		goto D
	}
	h = 0
	goto c
A:
	aj = ai<<5 + 19723380
	goto B
D:
	ak = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if ak&32 == 0 {
		goto E
	}
	if ak&64 != 0 {
		goto F
	}
	al = 28
G:
	am = s + al
H:
	if w == 0 {
		G = s
		goto f
	}
	base.MemoryCopy(m, am, ag, w)
	h = s
	goto c
E:
	bk = *(*int32)(unsafe.Add(a, uint32(s+28)))
	am = bk
	goto H
F:
	al = 20
	goto G
m:
	aC = 0
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bu != 0 {
		goto I
	}
	aD = 1426
J:
	N = m.T0[aD].(func(*base.Module, int32) int32)(m, b+28)
	a = m.M
	if N != 0 {
		goto K
	}
	aE = 0
	o = z
	p = aC
	q = aE
	r = aE
	goto h
n:
	if j < 0 {
		goto L
	}
	if H < I {
		goto M
	}
	V = I
N:
	if -1 < V {
		goto O
	}
L:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, bp, 16906276)
	a = m.M
	k = bo
	goto d
O:
	aq = 19697544
	if H < j {
		K = aq
		goto g
	}
	if I <= j {
		K = aq
		goto g
	}
	y = V - j
	J = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if J&64 == 0 {
		goto P
	}
	if J&32 == 0 {
		goto Q
	}
	ar = i + 20
R:
	as = ar + j
	if y != 1 {
		goto S
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	au = at & 255
	if at < 0 {
		goto T
	}
	av = au*24 + 19724404
U:
	k = av
	goto d
M:
	V = H
	goto N
g:
	k = K
	goto d
P:
	az = i + 28
	aA = int32(uint32(J)>>2) & 7
	if J&32 != 0 {
		aB = az
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = bs
V:
	bt = Fn3316(m, aA, aB+aA*j, y)
	a = m.M
	K = bt
	goto g
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(i+28)))
	ar = bq
	goto R
S:
	t = Fn3297(m, y, 127)
	a = m.M
	if t != 0 {
		goto W
	}
	k = 0
	goto d
T:
	av = au<<5 + 19723380
	goto U
W:
	aw = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if aw&32 == 0 {
		goto X
	}
	if aw&64 != 0 {
		goto Y
	}
	ax = 28
Z:
	ay = t + ax
aa:
	if y == 0 {
		K = t
		goto g
	}
	base.MemoryCopy(m, ay, as, y)
	k = t
	goto d
X:
	br = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ay = br
	goto aa
Y:
	ax = 20
	goto Z
K:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e != 0 {
		goto ab
	}
	aF = 19619644
	aG = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < aG {
		l = aF
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = aG + 1
	l = aF
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	aS = 4
	bF = m.G0
	C = bF - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = b
	bG = 0
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[60])))
	if S == bG {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[60]))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[61]))) = bI + -1
	Fn2386(m, S)
	a = m.M
	n = S
ad:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	aU = aS
	Y = n + 16
	aV = 0
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aW + 4
	aX = 1
	T = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aV&aX != 0 {
		Z = aX
		goto af
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+85))))
	Z = int32(uint32(bK&64) >> 6)
af:
	aY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aY + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(Y))) = T
	aZ = aU + -1
	if aZ != 0 {
		aU = aZ
		Y = Y + 4
		aV = Z
		goto ae
	}
	if Z == 0 {
		ab = n
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+3836)))
	a2 = a1 + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	aa = n + -8
	*(*int32)(unsafe.Add(a, uint32(a3))) = aa
	a4 = n + -4
	bL = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 | bL&3
	a5 = a0 + 3824
	bM = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = bM + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1
	*(*int32)(unsafe.Add(a, uint32(a2))) = aa
	ab = n
p:
	m.G0 = C + 16
	o = z
	p = ab
	q = N
	r = l
	goto h
I:
	aD = 1425
	goto J
ab:
	if 255 < uint32(e) {
		goto ah
	}
	if uint32(e) < 128 {
		goto ai
	}
	aH = e<<5 + 19723380
aj:
	l = aH
	goto e
ah:
	aI = 1
	if 128 <= uint32(e) {
		goto ak
	}
	aJ = 1
	A = 20
	O = aJ
	P = 0
	Q = 64
	u = aJ
k:
	if uint32(aI) < uint32(int32(uint32(A^2147483647)>>(uint(base.I32_ctz(u))%32))) {
		goto al
	}
	bv = Fn4493(m)
	a = m.M
	d = bv
a:
	if d != 0 {
		goto am
	}
	o = z
	p = aC
	q = N
	r = 0
	goto h
ai:
	aH = e*24 + 19724404
	goto aj
am:
	B = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if B&28 != 8 {
		goto an
	}
	if B&32 == 0 {
		goto ao
	}
	if B&64 != 0 {
		goto ap
	}
	aP = 28
aq:
	*(*uint16)(unsafe.Add(a, uint32(d+aP))) = uint16(e)
	l = d
	goto e
ar:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bC, 16782867)
	a = m.M
	d = bB
	goto a
ak:
	W = 28
	if !(256 <= uint32(e)) {
		aK = 1
		aL = 0
		A = W
		O = aK
		P = aL
		Q = aL
		u = aK
		goto k
	}
	if !(65536 <= uint32(e)) {
		aM = 0
		A = W
		O = aM
		P = 1
		Q = aM
		u = 2
		goto k
	}
	if 1114112 <= uint32(e) {
		goto ar
	}
	X = 0
	A = W
	O = X
	P = X
	Q = X
	u = 4
	goto k
al:
	c = Fn2589(m, A+u*2)
	a = m.M
	if c == 0 {
		bw = Fn4493(m)
		a = m.M
		d = bw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19646544
	aN = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = aN + 1
as:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aI
	aO = c + 16
	bx = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bx&-256 | u<<2 | Q | 32
	if !(127 < uint32(e)) {
		by = 0
		*(*uint8)(unsafe.Add(a, uint32(c+21))) = uint8(by)
		d = c
		goto a
	}
	if O != 0 {
		bz = 0
		*(*uint8)(unsafe.Add(a, uint32(c+29))) = uint8(bz)
		*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
		d = c
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	if P != 0 {
		bA = 0
		*(*uint16)(unsafe.Add(a, uint32(c+30))) = uint16(bA)
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	d = c
	goto a
an:
	if B&32 == 0 {
		goto at
	}
	if B&64 != 0 {
		goto au
	}
	aQ = 28
av:
	aR = d + aQ
aw:
	*(*int32)(unsafe.Add(a, uint32(aR))) = e
	l = d
	goto e
ao:
	bD = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(e)
	l = d
	goto e
ap:
	aP = 20
	goto aq
at:
	bE = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aR = bE
	goto aw
au:
	aQ = 20
	goto av
q:
	ab = 0
	goto p
ac:
	aT = Fn4590(m, 19637168, aS)
	a = m.M
	if aT != 0 {
		n = aT
		goto ad
	}
	goto q
	goto q
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, j, O, P, r, k, s, b, t, g, l, u, Q, v, w int32
	var x, n, y, c, z, h, o, A, R, B, C, D, E, F, p, G int32
	var d, S, i, H, I, J, K, L, N, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19649712 {
		goto n
	}
	if q != 19649924 {
		goto o
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j < 1 {
		goto c
	}
	if uint32(j) < 1073741824 {
		k = f
		s = j
		goto d
	}
	b = f
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 19649712 {
		goto p
	}
	if t != 19649924 {
		goto q
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l < 1 {
		goto f
	}
	if uint32(l) < 1073741824 {
		n = g
		y = l
		goto g
	}
	c = g
h:
	if l2 != 0 {
		goto r
	}
	d = 0
b:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn900(m, S, b, c, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if d == 0 {
		e = i
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		e = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		e = i
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = i
a:
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = k
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		b = l0
		goto e
	}
	k = l0
	s = r
	goto d
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, P, 16801931)
	a = m.M
	return O
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto h
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= x {
		c = l1
		goto h
	}
	n = l1
	y = x
	goto g
f:
	u = 0
	Q = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, Q, 16801931)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= v {
		e = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = u
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
r:
	z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if z == 19649712 {
		goto s
	}
	if z != 19649924 {
		goto t
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if h == 19619644 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o < 1 {
		goto k
	}
	if uint32(o) < 1073741824 {
		p = h
		G = o
		goto l
	}
	d = h
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
	d = p
	goto b
t:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= F {
		d = l2
		goto b
	}
	p = l2
	G = F
	goto l
k:
	A = 0
	R = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, R, 16801931)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= B {
		goto m
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = A
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = A
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
}
func Fn3659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, j, O, P, r, k, s, b, t, g, l, u, Q, v, w int32
	var x, n, y, c, z, h, o, A, R, B, C, D, E, F, p, G int32
	var d, i, H, I, J, K, L, N, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19649712 {
		goto n
	}
	if q != 19649924 {
		goto o
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j < 1 {
		goto c
	}
	if uint32(j) < 1073741824 {
		k = f
		s = j
		goto d
	}
	b = f
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 19649712 {
		goto p
	}
	if t != 19649924 {
		goto q
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l < 1 {
		goto f
	}
	if uint32(l) < 1073741824 {
		n = g
		y = l
		goto g
	}
	c = g
h:
	if l2 != 0 {
		goto r
	}
	d = 0
b:
	i = Fn554(m, b, c, d, 17019590)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if d == 0 {
		e = i
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		e = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		e = i
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = i
a:
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = k
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		b = l0
		goto e
	}
	k = l0
	s = r
	goto d
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, P, 16801931)
	a = m.M
	return O
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto h
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= x {
		c = l1
		goto h
	}
	n = l1
	y = x
	goto g
f:
	u = 0
	Q = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, Q, 16801931)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= v {
		e = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = u
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
r:
	z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if z == 19649712 {
		goto s
	}
	if z != 19649924 {
		goto t
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if h == 19619644 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o < 1 {
		goto k
	}
	if uint32(o) < 1073741824 {
		p = h
		G = o
		goto l
	}
	d = h
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
	d = p
	goto b
t:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= F {
		d = l2
		goto b
	}
	p = l2
	G = F
	goto l
k:
	A = 0
	R = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, R, 16801931)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= B {
		goto m
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = A
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = A
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
}
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, j, O, P, r, k, s, b, t, g, l, u, Q, v, w int32
	var x, n, y, c, z, h, o, A, R, B, C, D, E, F, p, G int32
	var d, i, H, I, J, K, L, N, e int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19649712 {
		goto n
	}
	if q != 19649924 {
		goto o
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 19619644 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j < 1 {
		goto c
	}
	if uint32(j) < 1073741824 {
		k = f
		s = j
		goto d
	}
	b = f
e:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t == 19649712 {
		goto p
	}
	if t != 19649924 {
		goto q
	}
p:
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 19619644 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if l < 1 {
		goto f
	}
	if uint32(l) < 1073741824 {
		n = g
		y = l
		goto g
	}
	c = g
h:
	if l2 != 0 {
		goto r
	}
	d = 0
b:
	i = Fn569(m, b, c, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	Fn2323(m, c)
	a = m.M
j:
	if d == 0 {
		e = i
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		e = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		e = i
		goto a
	}
	Fn2323(m, d)
	a = m.M
	e = i
a:
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	b = k
	goto e
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		b = l0
		goto e
	}
	k = l0
	s = r
	goto d
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, P, 16801931)
	a = m.M
	return O
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto h
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= x {
		c = l1
		goto h
	}
	n = l1
	y = x
	goto g
f:
	u = 0
	Q = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, Q, 16801931)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= v {
		e = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		e = u
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
r:
	z = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if z == 19649712 {
		goto s
	}
	if z != 19649924 {
		goto t
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if h == 19619644 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o < 1 {
		goto k
	}
	if uint32(o) < 1073741824 {
		p = h
		G = o
		goto l
	}
	d = h
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
	d = p
	goto b
t:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741824 <= F {
		d = l2
		goto b
	}
	p = l2
	G = F
	goto l
k:
	A = 0
	R = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn4467(m, R, 16801931)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= B {
		goto m
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto m
	}
	Fn2323(m, b)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = A
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		e = A
		goto a
	}
	Fn2323(m, c)
	a = m.M
	return 0
}
func Fn3851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, N, b, f, r, O, l, s, P, Q, R, S, T, n, U int32
	var V, t, W, X, o, c, u, d, v, Y, Z, w, x, aa, g, ab int32
	var ac, y, z, ad, h, ae, af, A, B, ag, i, ah, ai, C, D, aj int32
	var j, ak, al, E, F, am, k, an, ao, G, H, e, I, J, K, L int32
	_, _ = S, W
	if l1 == 0 {
		return 19619644
	}
	p = 16855291
	q = 0
	N = m.G0
	b = N - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(f+788)))
	if uint32(r) <= uint32(b) {
		n = q
		goto e
	}
	if uint32(b) < uint32(r+-16384) {
		n = q
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if uint32(b) < uint32(O) {
		goto l
	}
	l = f + 44
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	P = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	Q = base.I32_div_s(P-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	S = Fn4459(m, f, R, 16832682, b+16)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T + -1
m:
	n = base.B2i32(s == 0)
e:
	m.G0 = b + 112
	if n != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	o = 0
	c = Fn2865(m, X, o, o)
	a = m.M
	if c == o {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != 0 {
		goto n
	}
	d = 19619644
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+600)))
	Z = Fn2355(m, c, Y, d)
	a = m.M
	if Z == -1 {
		e = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = Fn3825(m, l0, aa)
	a = m.M
	if g == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+984)))
	ac = Fn2355(m, c, ab, g)
	a = m.M
	if ac == -1 {
		e = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = Fn1784(m, ad)
	a = m.M
	if h == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	af = Fn2355(m, c, ae, h)
	a = m.M
	if af < 0 {
		e = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	i = Fn1784(m, ag)
	a = m.M
	if i == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	ai = Fn2355(m, c, ah, i)
	a = m.M
	if ai < 0 {
		e = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	j = Fn1784(m, aj)
	a = m.M
	if j == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	al = Fn2355(m, c, ak, j)
	a = m.M
	if al < 0 {
		e = j
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = Fn1784(m, am)
	a = m.M
	if k == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	ao = Fn2355(m, c, an, k)
	a = m.M
	if ao < 0 {
		e = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto k
	}
	Fn2323(m, k)
	a = m.M
k:
	return c
b:
	return 0
l:
	U = *(*int32)(unsafe.Add(a, uint32(f+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	V = base.I32_div_s(U-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	t = b + 32
	W = Fn9512(m, t, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = u
	goto o
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
	goto d
c:
	goto d
	goto d
}
func Fn3856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, P, b, g, r, Q, l, s, R, S, T, U, V, n, W int32
	var X, t, Y, Z, o, c, u, d, v, aa, ab, w, x, y, e, z int32
	var ac, ad, A, B, ae, h, af, ag, C, D, ah, i, ai, aj, E, F int32
	var ak, j, al, am, G, H, an, k, ao, ap, I, J, f, K, L, N int32
	var O int32
	_, _ = U, Y
	if l1 == 0 {
		return 19619644
	}
	p = 16855291
	q = 0
	P = m.G0
	b = P - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	r = *(*int32)(unsafe.Add(a, uint32(g+788)))
	if uint32(r) <= uint32(b) {
		n = q
		goto e
	}
	if uint32(b) < uint32(r+-16384) {
		n = q
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if uint32(b) < uint32(Q) {
		goto l
	}
	l = g + 44
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	R = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	S = base.I32_div_s(R-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	U = Fn4459(m, g, T, 16832682, b+16)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = V + -1
m:
	n = base.B2i32(s == 0)
e:
	m.G0 = b + 112
	if n != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+592)))
	o = 0
	c = Fn2865(m, Z, o, o)
	a = m.M
	if c == o {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != 0 {
		goto n
	}
	d = 19619644
o:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
p:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+852)))
	ab = Fn2355(m, c, aa, d)
	a = m.M
	if ab == -1 {
		f = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto f
	}
	Fn2323(m, d)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if y != 0 {
		goto q
	}
	e = 19619644
r:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
s:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+620)))
	ad = Fn2355(m, c, ac, e)
	a = m.M
	if ad == -1 {
		f = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = Fn1784(m, ae)
	a = m.M
	if h == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+828)))
	ag = Fn2355(m, c, af, h)
	a = m.M
	if ag < 0 {
		f = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto h
	}
	Fn2323(m, h)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	i = Fn1784(m, ah)
	a = m.M
	if i == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+664)))
	aj = Fn2355(m, c, ai, i)
	a = m.M
	if aj < 0 {
		f = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	j = Fn1784(m, ak)
	a = m.M
	if j == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+712)))
	am = Fn2355(m, c, al, j)
	a = m.M
	if am < 0 {
		f = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = Fn1784(m, an)
	a = m.M
	if k == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+708)))
	ap = Fn2355(m, c, ao, k)
	a = m.M
	if ap < 0 {
		f = k
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto k
	}
	Fn2323(m, k)
	a = m.M
k:
	return c
b:
	return 0
l:
	W = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	X = base.I32_div_s(W-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	t = b + 32
	Y = Fn9512(m, t, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d = u
	goto o
c:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
	goto c
q:
	e = y
	goto r
d:
	goto c
	goto c
}
func Fn4358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, i, O, P, Q, R, S, T, U, V, W, X, u, v, Y, w int32
	var x, Z, f, aa, p, q, y, ab, z, A, c, j, r, n, B, ac int32
	var C, g, s, D, E, F, b, ad, G, H, t, I, ae, k, af, d int32
	var o, ag, J, K, l, h, ah, L, e int32
	var ai int64
	_, _, _, _, _ = S, X, ab, ag, ah
	N = m.G0
	i = N - 16
	m.G0 = i
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if P < 0 {
		goto k
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	S = Fn4454(m, R, 16928358, Q)
	a = m.M
	e = -1
a:
	m.G0 = i + 16
	return e
k:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if T|U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[3]))
		X = Fn4454(m, W, 16936058, V)
		a = m.M
		e = -1
		goto a
	}
	u = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(v+3720)))
	w = Y + 952
	if w == 0 {
		e = u
		goto a
	}
	x = v + 5524
	if x == 0 {
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	f = *(*int32)(unsafe.Add(a, uint32(i+8+int32(uint32(Z)>>7)&4)))
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if aa == 0 {
		goto l
	}
	p = f + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if q != 0 {
		goto m
	}
	y = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(y)
	if q != 0 {
		ab = Fn5057(m, p, -1, 1)
		a = m.M
	}
l:
	z = f + 12
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto b
	}
	c = A
c:
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if j == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if r == 19619644 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(r)))
	if n < 1 {
		goto e
	}
	if 1073741824 <= uint32(n) {
		goto d
	}
	if n == 1073741823 {
		goto o
	}
	B = n
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = B
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ac == l1 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C != 0 {
		c = C
		goto c
	}
b:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = -1
	b = Fn2575(m, 28)
	a = m.M
	if b == 0 {
		k = F
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if ad&2 == 0 {
		goto g
	}
	G = Fn3633(m, 19649256, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if G != 0 {
		goto g
	}
	Fn2578(m, b)
	a = m.M
	k = F
f:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if af == 0 {
		e = k
		goto a
	}
	d = f + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ag = base.B2i32(o == 1)
	if o == 1 {
		goto r
	}
	J = o
s:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(J)
	if o == 1 {
		e = k
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if K&1 == 0 {
		goto h
	}
	l = K
t:
	if l&2 == 0 {
		goto u
	}
	Fn5157(m, d, 1905, d)
	a = m.M
v:
	e = k
	goto a
m:
	y = q
	goto n
i:
	k = 0
	goto f
q:
	I = c + 16
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
	goto i
e:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = g
x:
	if g == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
y:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto j
	}
	Fn2323(m, j)
	a = m.M
j:
	Fn2578(m, c)
	a = m.M
	if g != 0 {
		c = g
		goto c
	}
	goto b
o:
	B = 1073741824
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	goto x
g:
	H = f + 12
	t = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if t == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = b
z:
	*(*int32)(unsafe.Add(a, uint32(H))) = b
	goto i
r:
	J = 0
	goto s
h:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	goto h
u:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ah = base.B2i32(h == l&255)
	if h == l&255 {
		goto B
	}
	L = h
C:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
	if h == l&255 {
		goto v
	}
	if h&1 != 0 {
		l = h
		goto t
	}
	goto A
B:
	L = 0
	goto C
}
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, c, aH, e, aI, aJ, o, I, J, K, L, N, aK, O, aL, aM int32
	var P, Q, b, R, aN, S, aO, T, u, U, v, w, V, W, X, x int32
	var Y, aP, Z, y, z, aa, A, B, C, aQ, g, D, aR, aS, aT, ab int32
	var ac, i, aU, ad, ae, aV, af, aW, ag, ah, aX, ai, aj, ak, aY, p int32
	var al, am, an, s, t, E, ao, ap, F, j, aq, ar, aZ, a0, a1, k int32
	var q, as, at, r, a2, l, n, au, av, f, aw, ax, a3, d, ay, a4 int32
	var a5, az, a6, a7, a8, a9, ba, aA, aB, aC, aD, G, aE, bb, aF, bc int32
	var bd, H, h int32
	_, _ = aK, aX
	aG = m.G0
	c = aG - 16
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(a, uint32(aH+3848)))
	if e != 0 {
		goto u
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[37]))
	o = Fn3310(m, 16820272)
	a = m.M
	if o == aI {
		goto d
	}
	Fn4458(m, l0, aJ, o)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	if J != 0 {
		goto d
	}
	Fn2323(m, o)
	a = m.M
d:
	R = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(aN+88)))
	if S == R {
		T = R
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aO
v:
	if T == 0 {
		goto w
	}
	h = -1
a:
	m.G0 = c + 16
	return h
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(a, uint32(a3+3888)))
	if d != 0 {
		goto x
	}
	h = 0
	goto a
y:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto l
	}
	Fn2323(m, b)
	a = m.M
	if f != 0 {
		goto b
	}
	h = 0
	goto a
w:
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto b
z:
	if b != 19619644 {
		goto A
	}
	f = 1
c:
	if l2 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if f != 0 {
		goto b
	}
	h = 0
	goto a
u:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
B:
	L = c + 12
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if N == 19611248 {
		goto C
	}
	if N != 19614240 {
		goto D
	}
C:
	aK = Fn1954(m, e, l1, L)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto m
	}
	Fn2323(m, e)
	a = m.M
m:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto z
	}
	goto d
D:
	O = Fn506(m, e, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	if O != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, _consts[63]))
	aM = Fn4474(m, aL)
	a = m.M
	if aM == 0 {
		goto f
	}
	Fn4479(m)
	a = m.M
	goto f
A:
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if u == 19619052 {
		goto E
	}
	U = 19619052
	v = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if v != 0 {
		goto F
	}
	w = u
G:
	if w != U {
		goto H
	}
	z = 1
n:
	if z == 0 {
		f = 0
		goto c
	}
E:
	aa = 8
	A = *(*int32)(unsafe.Add(a, uint32(b+aa)))
	B = 19703684
	C = c + aa
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if D == 19614240 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if aR&536870912 != 0 {
		goto g
	}
	aS = Fn2866(m, D, 19614240)
	a = m.M
	if aS != 0 {
		goto g
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	E = -1
o:
	m.G0 = g + 16
	if -1 < E {
		goto I
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto p
	}
	Fn2323(m, b)
	a = m.M
p:
	h = -1
	goto a
h:
	z = y
	goto n
F:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if X < 1 {
		y = W
		goto h
	}
	x = v + 16
	Y = X
J:
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if aP == U {
		goto K
	}
	Z = Y + -1
	if Z == 0 {
		y = W
		goto h
	}
	x = x + 4
	Y = Z
	goto J
L:
	y = 0
	goto h
H:
	V = *(*int32)(unsafe.Add(a, uint32(w+128)))
	if V != 0 {
		w = V
		goto G
	}
	goto L
K:
	z = 1
	goto n
I:
	F = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == F {
		l = F
		n = j
		goto q
	}
	if j == 19619644 {
		l = F
		n = j
		goto q
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	ar = 4
	aZ = *(*int32)(unsafe.Add(a, uint32(j+ar)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+84))))
	if a0&ar == aq {
		r = 1
		goto e
	}
	a1 = Fn2063(m, j, 19705108, c+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a1 == 0 {
		q = 1
		goto M
	}
	q = base.B2i32(k != 0) & base.B2i32(k != 19571624)
M:
	if k == 0 {
		r = q
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		r = q
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		r = q
		goto e
	}
	Fn2323(m, k)
	a = m.M
	r = q
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = r
	n = a2
q:
	if n == 0 {
		f = l
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		f = l
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		f = l
		goto c
	}
	Fn2323(m, n)
	a = m.M
	f = l
	goto c
g:
	aT = *(*int32)(unsafe.Add(a, _consts[64]))
	if aT != 19646544 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, _consts[65]))
	if ab != -1 {
		ak = ab
		goto r
	}
N:
	ac = Fn2347(m, B)
	a = m.M
	if ac != -1 {
		ak = ac
		goto r
	}
	i = Fn4477(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	if aU == ad {
		goto O
	}
	Fn4456(m, i)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	E = -1
	goto o
r:
	aY = Fn1934(m, A, B, ak, g+12)
	a = m.M
	if aY != -3 {
		goto P
	}
	s = 0
	t = -1
j:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	E = t
	goto o
O:
	ae = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ae != 19614240 {
		goto Q
	}
	ag = 17017318
	ah = ad
R:
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	aX = Fn4454(m, ah, ag, g)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
	goto i
Q:
	aV = Fn2866(m, ae, 19614240)
	a = m.M
	if aV != 0 {
		goto S
	}
	af = 17017359
T:
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = af
	ah = aW
	goto R
S:
	af = 17017318
	goto T
P:
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if p == 0 {
		al = 0
		s = al
		t = al
		goto j
	}
	am = 1
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		s = p
		t = am
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	s = p
	t = am
	goto j
l:
	if f != 0 {
		goto b
	}
	h = 0
	goto a
x:
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay == 19634640 {
		goto U
	}
	a4 = Fn2866(m, ay, 19634640)
	a = m.M
	if a4 == 0 {
		goto V
	}
U:
	a5 = Fn2691(m, d, l1)
	a = m.M
	H = a5
s:
	h = H
	goto a
V:
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if az == 19635216 {
		goto W
	}
	a6 = Fn2866(m, az, 19635216)
	a = m.M
	if a6 == 0 {
		goto t
	}
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 != 1 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a8 != 19635216 {
		goto k
	}
	a9 = Fn4594(m, d)
	a = m.M
	if a9 != 0 {
		goto k
	}
	ba = Fn4594(m, l1)
	a = m.M
	if ba == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+3836)))
	aC = aB + 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	G = d + -8
	*(*int32)(unsafe.Add(a, uint32(aD))) = G
	aE = d + -4
	bb = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD | bb&3
	aF = aA + 3824
	bc = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bc + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aB
	*(*int32)(unsafe.Add(a, uint32(aC))) = G
k:
	bd = Fn2691(m, d, l1)
	a = m.M
	H = bd
	goto s
t:
	Fn4503(m, 16937459, 3121)
	a = m.M
	H = -1
	goto s
}
func Fn4834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, c, aQ, B, q, O, C, t, aR, aS, D, aT, aU, P, aV, Q int32
	var E, i, R, S, u, T, aW, j, U, aX, aY, k, l, V, aZ, n int32
	var a0, W, X, Y, Z, aa, a1, ab, v, ac, ad, r, ae, a2, o, a3 int32
	var af, ag, w, a4, a5, e, F, ah, ai, aj, ak, G, al, a6, am, a7 int32
	var a8, a9, an, ao, H, d, x, ba, ap, bb, bc, aq, bd, I, ar, as int32
	var f, at, be, au, av, aw, bf, s, bg, y, z, bh, bi, ax, g, ay int32
	var J, az, aA, aB, A, bj, bk, K, aC, aD, aE, aF, aG, aH, L, aI int32
	var bl, aJ, bm, p, aK, aL, aM, aN, N, bn, h, bo, bp, bq, aO, br int32
	var b int32
	_, _ = a8, br
	aP = m.G0
	c = aP - 48
	m.G0 = c
	if l3 == 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	B = aQ + l2
j:
	q = 0
	O = 1
	C = Fn4625(m, l1, l2, q, l3, 19658948, O, O, q, q, c+20)
	a = m.M
	if C == q {
		b = q
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(C)))
	aR = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR+87))))
	if aS&16 != 0 {
		goto o
	}
	N = t
p:
	bn = m.G0
	h = bn - 16
	m.G0 = h
	bo = *(*int32)(unsafe.Add(a, _consts[6]))
	if N != 19619644 {
		goto q
	}
	aO = 16896318
r:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(h))) = 16864925
	br = Fn4454(m, bo, 16823403, h)
	a = m.M
	m.G0 = h + 16
	b = 0
a:
	m.G0 = c + 48
	return b
c:
	R = 19619644
	S = Fn4787(m, i, c+28)
	a = m.M
	if S&6 == 2 {
		b = R
		goto a
	}
	switch S {
	default:
	case 1:
		b = R
		goto a
	case 2:
		u = 16961565
		goto b
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	}
	w = 0
	if E == w {
		d = w
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = Fn4588(m, 19616524)
	a = m.M
	if e != 0 {
		goto v
	}
	H = 0
w:
	if H != 0 {
		d = H
		goto k
	}
	b = 0
	goto a
o:
	if B != 1 {
		goto x
	}
	E = 0
	i = t
	goto c
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&16 == 0 {
		N = D
		goto p
	}
	E = 0
	i = D
	goto c
n:
	if l1 == 0 {
		B = l2
		goto j
	}
	if l2 == 1 {
		goto y
	}
	B = l2
	goto j
x:
	P = 0
	aV = *(*int32)(unsafe.Add(a, uint32(C+4)))
	Q = Fn2345(m, aV)
	a = m.M
	if Q < P {
		b = P
		goto a
	}
	E = Q
	i = t
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	T = c + 16
	aW = m.G0
	j = aW - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	U = j + 12
	Fn3245(m, U)
	a = m.M
	aX = Fn3325(m, U, u, T)
	a = m.M
	if -1 < aX {
		goto z
	}
	Fn3249(m, j+12)
	a = m.M
	k = 0
A:
	m.G0 = j + 48
	if k == 0 {
		goto B
	}
	l = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, _consts[68]))
	n = Fn4499(m, V, aZ, k, i, l, l)
	a = m.M
	if n == l {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn4458(m, V, a0, n)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	Fn2323(m, n)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		b = l
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		b = l
		goto a
	}
	Fn2323(m, k)
	a = m.M
	b = l
	goto a
u:
	u = 16922611
	goto b
t:
	u = 16961596
	goto b
s:
	u = 16870469
	goto b
B:
	aa = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = a1 + 88
	v = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	if v == aa {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto e
	}
	Fn2323(m, v)
	a = m.M
e:
	r = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	o = Fn4499(m, ae, a2, r, i, r, r)
	a = m.M
	if o == r {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Fn4458(m, ae, a3, o)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto f
	}
	Fn2323(m, o)
	a = m.M
f:
	b = r
	goto a
z:
	aY = Fn3264(m, j+12)
	a = m.M
	k = aY
	goto A
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if x == 0 {
		f = w
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ba == 0 {
		f = w
		goto g
	}
	ap = Fn9540(m, x)
	a = m.M
	if -1 < ap {
		goto C
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bc, 16876201)
	a = m.M
	I = bb
D:
	if I != 0 {
		f = I
		goto g
	}
	if d == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto h
	}
	Fn2323(m, d)
	a = m.M
h:
	b = 0
	goto a
v:
	F = 0
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3836)))
	aj = ai + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	G = e + -8
	*(*int32)(unsafe.Add(a, uint32(ak))) = G
	al = e + -4
	a6 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | a6&3
	*(*int32)(unsafe.Add(a, uint32(e+20))) = F
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 0
	am = ah + 3824
	a7 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = G
	a8 = Fn533(m, e+16, F, a4, a5, 1, 284)
	a = m.M
	a9 = Fn2162(m, e, F)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto l
	}
	Fn2323(m, e)
	a = m.M
l:
	H = a9
	goto w
g:
	if d != 0 {
		goto E
	}
	at = 19619644
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if be != 0 {
		goto G
	}
	au = 19571624
H:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	if f != 0 {
		goto I
	}
	av = 19619644
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	aw = 3
	bf = m.G0
	s = bf - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	bg = 0
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	if z == bg {
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67]))) = bi + -1
	Fn2386(m, z)
	a = m.M
	g = z
L:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	ay = aw
	J = g + 16
	az = 0
M:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aA + 4
	aB = 1
	A = *(*int32)(unsafe.Add(a, uint32(aA)))
	if az&aB != 0 {
		K = aB
		goto N
	}
	bj = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj+85))))
	K = int32(uint32(bk&64) >> 6)
N:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
O:
	*(*int32)(unsafe.Add(a, uint32(J))) = A
	aD = ay + -1
	if aD != 0 {
		ay = aD
		J = J + 4
		az = K
		goto M
	}
	if K == 0 {
		p = g
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	L = g + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = L
	aI = g + -4
	bl = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | bl&3
	aJ = aE + 3824
	bm = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bm + 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = L
	p = g
m:
	m.G0 = s + 16
	if f == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto i
	}
	Fn2323(m, f)
	a = m.M
i:
	if d == 0 {
		b = p
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		b = p
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		b = p
		goto a
	}
	Fn2323(m, d)
	a = m.M
	b = p
	goto a
C:
	aq = 0
	bd = Fn3308(m, x, ap, 1, aq, aq)
	a = m.M
	I = bd
	goto D
E:
	at = d
	goto F
G:
	au = 19571608
	goto H
I:
	av = f
	goto J
P:
	p = 0
	goto m
K:
	ax = Fn4590(m, 19637168, aw)
	a = m.M
	if ax != 0 {
		g = ax
		goto L
	}
	goto P
q:
	bp = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	aO = bq
	goto r
}
func Fn4844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bm, b, bn, u, bo, ac, ad, n, ae, e, o, af, G, ag, H, ah int32
	var ai, aj, ak, al, am, j, bp, g, bq, br, bs, I, an, J, ao, bt int32
	var v, bu, w, bv, ap, aq, bw, bx, ar, as, by, bz, bA, bB, at, bC int32
	var bD, bE, bF, bG, p, au, bH, bI, bJ, bK, bL, K, av, bM, aw, ax int32
	var ay, k, az, aA, x, aB, aC, bN, y, aD, aE, bO, bP, z, bQ, aF int32
	var L, bR, bS, bT, aG, bU, aH, N, bV, bW, O, aI, P, bX, c, bY int32
	var bZ, b0, b1, q, b2, aJ, aK, aL, b3, b4, b5, aM, aN, Q, aO, aP int32
	var b6, b7, b8, R, aQ, S, aR, b9, ca, cb, cc, f, r, s, aS, aT int32
	var cd, T, h, ce, cf, cg, A, ch, aU, ci, cj, ck, cl, aV, cm, aW int32
	var cn, co, t, cp, cq, cr, aX, aY, aZ, B, a0, cs, a1, ct, U, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, i, V, a2, W, X, a3, a4 int32
	var a5, Y, a6, cE, a7, Z, aa, a8, cF, a9, cG, cH, cI, d, cJ, l int32
	var ba, C, bb, bc, bd, D, be, bf, bg, E, bh, bi, bj, F, bk, bl int32
	var ab, cK, cL int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bs, bu, bv, bB, bL, bP, bQ, b8, cb, cc, cr, cx, cA, cJ
	bm = m.G0
	b = bm - 96
	m.G0 = b
	if uint32(l2+-1) < 2 {
		goto o
	}
	bn = Fn4626(m, 16936551, l2, 1, 2)
	a = m.M
	if bn != 0 {
		goto o
	}
	ab = 0
p:
	m.G0 = b + 96
	return ab
z:
	cK = *(*int32)(unsafe.Add(a, _consts[69]))
	cL = Fn9480(m, cK)
	a = m.M
	Fn5228(m, cL, 1, 16795274, 16779219, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		ac = 1
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ac = base.B2i32(bo == 0)
A:
	ad = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = -1
	e = Fn2348(m, u, 16898845)
	a = m.M
	if e == ad {
		j = ae
		goto d
	}
	o = Fn2348(m, u, 16864036)
	a = m.M
	if o != 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		j = ae
		goto d
	}
	G = -1
	ag = af + G
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag == 0 {
		al = G
		am = e
		goto q
	}
	j = G
d:
	if j < 0 {
		ab = ad
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	bp = m.G0
	g = bp - 32
	m.G0 = g
	bq = *(*int32)(unsafe.Add(a, uint32(b+72)))
	br = *(*int32)(unsafe.Add(a, uint32(b+80)))
	bs = 1924
	I = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if I != 0 {
		goto C
	}
	an = 1
D:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(an)
	if I == 0 {
		goto E
	}
	Fn5082(m, 19667092)
	a = m.M
E:
	J = 0
	ao = Fn4761(m, br, bq, J)
	a = m.M
	if ao == J {
		v = J
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	v = bt
F:
	bu = 1924
	w = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	bv = base.B2i32(w == 1)
	if w == 1 {
		goto G
	}
	ap = w
H:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(ap)
	if w == 1 {
		goto I
	}
	Fn5083(m, 19667092)
	a = m.M
I:
	if v != 0 {
		goto J
	}
	p = 0
f:
	m.G0 = g + 32
	if p != 0 {
		l = p
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if au == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if bH == 0 {
		goto r
	}
	l = 0
e:
	ba = b + 64
	C = *(*int32)(unsafe.Add(a, uint32(ba)))
	if C == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto g
	}
	Fn2323(m, C)
	a = m.M
g:
	bd = b + 68
	D = *(*int32)(unsafe.Add(a, uint32(bd)))
	if D == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto h
	}
	Fn2323(m, D)
	a = m.M
h:
	bg = b + 72
	E = *(*int32)(unsafe.Add(a, uint32(bg)))
	if E == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bi
	if bi != 0 {
		goto i
	}
	Fn2323(m, E)
	a = m.M
i:
	bj = b + 76
	F = *(*int32)(unsafe.Add(a, uint32(bj)))
	if F == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto j
	}
	Fn2323(m, F)
	a = m.M
j:
	ab = l
	goto p
q:
	Fn2323(m, am)
	a = m.M
	j = al
	goto d
B:
	H = Fn4853(m, b+64, e, o, 3)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto s
	}
	Fn2323(m, e)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		j = H
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		j = H
		goto d
	}
	al = H
	am = o
	goto q
C:
	an = I
	goto D
G:
	ap = 0
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = v
	aq = 0
	bw = *(*int32)(unsafe.Add(a, uint32(b+72)))
	bx = Fn3381(m, bw)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+3864)))
	if as < aq {
		goto t
	}
	if as != 0 {
		goto K
	}
	by = Fn5357(m, ar, 256)
	a = m.M
	if by == 0 {
		goto t
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bx
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[68]))
	bB = Fn4454(m, bA, 16807907, g+16)
	a = m.M
	p = bz
	goto f
t:
	at = Fn4829(m, n, v, b+64)
	a = m.M
	if at == 0 {
		p = aq
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bD = Fn5310(m, bC)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(bD+152)))
	if bE == 0 {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+72)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+80)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	Fn5621(m, 17038389, g)
	a = m.M
L:
	p = at
	goto f
r:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bI == 0 {
		goto u
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bL = 1924
	K = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if K != 0 {
		goto M
	}
	av = 1
N:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(av)
	if K == 0 {
		goto O
	}
	Fn5082(m, 19667092)
	a = m.M
O:
	bM = *(*int32)(unsafe.Add(a, _consts[71]))
	if bM == 0 {
		goto k
	}
	aw = 0
	ax = Fn4761(m, bJ, bK, aw)
	a = m.M
	if ax == aw {
		goto k
	}
	ay = ax + 12
	k = *(*int32)(unsafe.Add(a, uint32(ay)))
	if k == 0 {
		goto k
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aA == az {
		goto P
	}
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	if x == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto l
	}
	Fn2323(m, x)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = 0
P:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(bN+16)))
	if y == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto m
	}
	Fn2323(m, y)
	a = m.M
m:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(bO+16))) = 0
	Fn2578(m, k)
	a = m.M
k:
	bP = 1924
	z = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	bQ = base.B2i32(z == 1)
	if z == 1 {
		goto Q
	}
	aF = z
R:
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(aF)
	if z == 1 {
		goto u
	}
	Fn5083(m, 19667092)
	a = m.M
u:
	L = 19619644
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	bR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	bT = 0
	aG = b + 32
	bU = m.G0
	aH = 16
	N = bU - aH
	m.G0 = N
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aG
	bW = Fn5582(m, bV, 16786121, 16963325, aG)
	a = m.M
	m.G0 = N + aH
	if bW < 0 {
		l = bT
		goto e
	}
	if ac != 0 {
		r = 0
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aI = 16848548
	P = 0
	bX = m.G0
	c = bX - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	bY = Fn5583(m, 16865454, 16873410, c+16)
	a = m.M
	if bY < P {
		f = P
		goto c
	}
	bZ = Fn3376(m, O, c+28)
	a = m.M
	if bZ != 0 {
		goto S
	}
	f = 0
c:
	m.G0 = c + 32
	if f != 0 {
		r = f
		goto v
	}
	l = 0
	goto e
M:
	av = K
	goto N
Q:
	aF = 0
	goto R
v:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aS = b + 56
	aT = b + 52
	cd = m.G0
	T = 16
	h = cd - T
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(aS))) = s
	*(*int32)(unsafe.Add(a, uint32(aT))) = s
	ce = *(*int32)(unsafe.Add(a, uint32(b+88)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(b+76)))
	A = cg + T
	ch = *(*int32)(unsafe.Add(a, uint32(b+68)))
	aU = Fn5871(m, cf, A, ch+T, r)
	a = m.M
	if aU == s {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
a:
	m.G0 = h + 16
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ == 0 {
		goto U
	}
	B = m.T0[aZ].(func(*base.Module) int32)(m)
	a = m.M
	a0 = 0
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*int32)(unsafe.Add(a, uint32(cs+88)))
	if a1 == a0 {
		U = a0
		goto V
	}
	ct = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	U = ct
V:
	if B != 0 {
		goto W
	}
	if U == 0 {
		goto X
	}
	d = 0
b:
	if r == 0 {
		l = d
		goto e
	}
	cJ = Fn9472(m, r)
	a = m.M
	l = d
	goto e
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
Y:
	b1 = Fn4657(m)
	a = m.M
	q = Fn9483(m, b0+16, aI)
	a = m.M
	Fn4658(m, b1)
	a = m.M
	b2 = 0
	aJ = base.B2i32(q != b2)
	aK = *(*int32)(unsafe.Add(a, _consts[19]))
	aL = aJ | base.B2i32(aK != 27)
	if aL != 0 {
		aM = aJ
		aN = aK
		goto Z
	}
	b3 = Fn7545(m)
	a = m.M
	if b3 == 0 {
		goto Y
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[19]))
	aM = b4
	aN = b5
Z:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP
	if aP != 0 {
		goto w
	}
	Fn2323(m, Q)
	a = m.M
w:
	if aL == 0 {
		f = 0
		goto c
	}
	if aM == 0 {
		b6 = 0
		*(*int32)(unsafe.Add(a, _consts[19])) = aN
		b7 = *(*int32)(unsafe.Add(a, _consts[32]))
		b8 = Fn4494(m, b7, O)
		a = m.M
		f = b6
		goto c
	}
	R = 0
	aQ = Fn9480(m, q)
	a = m.M
	S = Fn9165(m, aQ, 1, R)
	a = m.M
	if S < R {
		goto x
	}
	aR = S | 1
	if aR != S {
		goto aa
	}
	f = q
	goto c
x:
	ca = *(*int32)(unsafe.Add(a, _consts[32]))
	cb = Fn4497(m, ca)
	a = m.M
	cc = Fn9472(m, q)
	a = m.M
	f = R
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	b9 = Fn9165(m, aQ, 2, c)
	a = m.M
	if b9 <= -1 {
		goto x
	}
	f = q
	goto c
T:
	ci = Fn4469(m)
	a = m.M
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+88)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(b+68)))
	aV = Fn5871(m, ck, A, cl+16, r)
	a = m.M
	if aV != 0 {
		*(*int32)(unsafe.Add(a, uint32(aS))) = aV
		goto a
	}
	cm = Fn4469(m)
	a = m.M
	if cm != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+88)))
	cn = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	co = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	t = Fn3330(m, 17007920, h)
	a = m.M
	if t == 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+72)))
	cq = *(*int32)(unsafe.Add(a, uint32(b+64)))
	cr = Fn4501(m, t, cp, cq)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto a
	}
	Fn2323(m, t)
	a = m.M
	goto a
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a9 != 0 {
		goto ab
	}
	d = 0
	goto b
W:
	if U == 0 {
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = *(*int32)(unsafe.Add(a, _consts[8]))
	cA = Fn4454(m, cz, 16854486, b+16)
	a = m.M
ac:
	if B != 0 {
		goto ad
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, cC, 16802469)
	a = m.M
	i = cB
ae:
	if i != 0 {
		goto af
	}
	d = 0
	goto b
X:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[8]))
	cx = Fn4454(m, cw, 16854107, b)
	a = m.M
	d = cv
	goto b
af:
	V = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if V == 19619052 {
		goto ag
	}
	a2 = 19619052
	W = *(*int32)(unsafe.Add(a, uint32(V+172)))
	if W != 0 {
		goto ah
	}
	X = V
ai:
	if X != a2 {
		goto aj
	}
	aa = 1
y:
	if aa == 0 {
		d = i
		goto b
	}
ag:
	a8 = i + 44
	cF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cF != 0 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = B
	d = i
	goto b
ad:
	cD = Fn2273(m, B, u, 1013, 0)
	a = m.M
	i = cD
	goto ae
n:
	aa = Z
	goto y
ah:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if a5 < 1 {
		Z = a4
		goto n
	}
	Y = W + 16
	a6 = a5
ak:
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cE == a2 {
		goto al
	}
	a7 = a6 + -1
	if a7 == 0 {
		Z = a4
		goto n
	}
	Y = Y + 4
	a6 = a7
	goto ak
am:
	Z = 0
	goto n
aj:
	a3 = *(*int32)(unsafe.Add(a, uint32(X+128)))
	if a3 != 0 {
		X = a3
		goto ai
	}
	goto am
al:
	aa = 1
	goto y
ab:
	cG = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+3848)))
	if cH == 0 {
		goto z
	}
	cI = Fn4773(m, n, a9, b+64, u)
	a = m.M
	d = cI
	goto b
}
func Fn5091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, O, e, P, i, Q, R, S, T, s, t, u, f, U, v, w int32
	var x, y, g, V, d, j, z, k, A, B, l, C, D, W, n, E int32
	var X, o, Y, h, Z, F, p, aa, q, r, G, H, I, J, ab, K int32
	var L, ac, ad, ae, af, N, b int32
	_, _ = X, af
	c = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	if P < 3 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	if i == 0 {
		b = c
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q != 1 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R != 19646544 {
		b = c
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if S&3 == 0 {
		b = c
		goto a
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(i+12)))
	s = m.T0[T].(func(*base.Module, int32, int32) int32)(m, i, l0)
	a = m.M
	if s == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if t < 0 {
		goto h
	}
	u = l2 + 16
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if f != U {
		h = f
		goto d
	}
	if f == 0 {
		goto c
	}
	v = l2 + 24
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = f - w
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y != 0 {
		goto i
	}
	g = l2 + 12
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if 16777216 < d {
		goto j
	}
	j = d + 1024
k:
	z = 1
	if z < j {
		goto l
	}
	k = z
m:
	if k <= d^2147483647 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = 3
c:
	Fn5086(m, t, l2)
	a = m.M
	b = 1
a:
	m.G0 = e + 16
	return b
b:
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = N
	b = N
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	af = Fn4454(m, ae, 16806239, e)
	a = m.M
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(p) < 2147483647 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aa, 16806047)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = h + 1
	Z = 114
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Z)
	goto c
i:
	E = 1
	X = Fn9501(m, w, E, x, y)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = o
	Y = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	if Y-o < E {
		goto c
	}
	h = o
	goto d
n:
	A = k + d
	B = Fn816(m, g, A)
	a = m.M
	if -1 < B {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto e
	}
	Fn2323(m, l)
	a = m.M
e:
	if B == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l2+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = 0
	goto c
j:
	j = int32(uint32(d) >> 3)
	goto k
l:
	k = j
	goto m
p:
	W = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	n = W + 16
	*(*int32)(unsafe.Add(a, uint32(l2+24))) = n
	*(*int32)(unsafe.Add(a, uint32(l2+20))) = n + A
	h = n + x
	goto d
o:
	q = p | -2147483648
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 19636064 {
		goto q
	}
	G = p
r:
	if r == 19578504 {
		goto s
	}
	H = G
t:
	if r == 19614240 {
		goto u
	}
	I = H
v:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J + 1
w:
	ab = Fn4723(m, F, l0, I)
	a = m.M
	if -1 < ab {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	if L != 0 {
		goto b
	}
	Fn2323(m, l0)
	a = m.M
	goto b
q:
	G = q
	goto r
s:
	H = q
	goto t
u:
	I = q
	goto v
x:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ad = ac | 128
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ad)
	b = c
	goto a
}
func Fn5607(m *base.Module) int32 {
	a := m.M
	var h, i, ah, d, ai, s, aj, ak, al, am, an, j, g, ao, t, ap int32
	var aq, ar, as, at, k, u, f, v, b, w, x, y, z, e, au, A int32
	var l, n, B, o, C, D, E, F, G, H, p, I, J, K, L, N int32
	var O, P, Q, R, av, aw, S, ax, q, T, U, V, ay, W, X, Y int32
	var Z, az, aa, ab, ac, ad, r, ae, af, ag, c int32
	_, _, _ = an, at, au
	h = 0
	i = 19948792
	ah = m.G0
	d = ah - 32
	m.G0 = d
	ai = Fn2836(m, i)
	a = m.M
	s = Fn1956(m, ai, 19716948)
	a = m.M
	if s != 0 {
		goto d
	}
	aj = Fn4469(m)
	a = m.M
	if aj != 0 {
		b = 0
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d))) = 19716948
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = Fn4454(m, am, 16834592, d)
	a = m.M
	b = al
b:
	m.G0 = d + 32
	if b == 0 {
		c = h
		goto a
	}
	w = Fn1784(m, 32)
	a = m.M
	if w != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		c = h
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		c = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return c
d:
	j = 0
	g = Fn1792(m, s)
	a = m.M
	if g < j {
		b = j
		goto b
	}
	ao = Fn2836(m, i)
	a = m.M
	t = Fn1956(m, ao, 19716980)
	a = m.M
	if t != 0 {
		goto f
	}
	ap = Fn4469(m)
	a = m.M
	if ap != 0 {
		b = j
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 19716980
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = Fn4454(m, as, 16834592, d+16)
	a = m.M
	b = ar
	goto b
f:
	k = 0
	u = Fn1792(m, t)
	a = m.M
	if u < k {
		b = k
		goto b
	}
	f = Fn4590(m, i, g)
	a = m.M
	if f == 0 {
		b = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = u
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	if g == 0 {
		goto c
	}
	v = g << 2
	if v == 0 {
		goto c
	}
	base.MemoryFill(m, f+16, int32(0), v)
c:
	b = f
	goto b
e:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = w
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto g
	}
	au = Fn4493(m)
	a = m.M
	o = 0
h:
	if o != 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = z
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = z
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = o
	E = Fn1784(m, 314159)
	a = m.M
	if E != 0 {
		goto j
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		c = F
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		c = F
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = A + 1
k:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 16
	l = e + 12
	n = 2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	B = int32(uint32(n) >> 30)
	if B != 0 {
		l = l + 4
		n = B
		goto l
	}
	o = e
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = E
	p = 0
	I = Fn1784(m, p)
	a = m.M
	if I != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = p
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		c = p
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = I
	L = Fn1784(m, 1000003)
	a = m.M
	if L != 0 {
		goto n
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		c = N
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		c = N
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = L
	Q = *(*int32)(unsafe.Add(a, _consts[74]))
	R = Fn9540(m, Q)
	a = m.M
	if -1 < R {
		goto o
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aw, 16876201)
	a = m.M
	q = av
p:
	if q != 0 {
		goto q
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		c = T
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		c = T
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = q
	ay = *(*int32)(unsafe.Add(a, _consts[75]))
	W = Fn1784(m, ay)
	a = m.M
	if W != 0 {
		goto r
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		c = X
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		c = X
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
o:
	S = 0
	ax = Fn3308(m, Q, R, 1, S, S)
	a = m.M
	q = ax
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = W
	az = *(*int32)(unsafe.Add(a, _consts[76]))
	aa = Fn1784(m, az)
	a = m.M
	if aa != 0 {
		goto s
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		c = ab
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		c = ab
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aa
	r = 0
	ae = Fn1784(m, r)
	a = m.M
	if ae != 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		c = r
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		c = r
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	c = b
	goto a
}
func Fn5874(m *base.Module, l0 int32) int32 {
	a := m.M
	var ay, c, az, d, aA, aB, aC, h, E, F, aD, aE, aF, aG, G, aH int32
	var H, p, aI, aJ, aK, aL, I, q, aM, e, aN, aO, aP, aQ, k, aR int32
	var J, K, L, aS, aT, aU, N, O, r, P, Q, aV, aW, aX, s, R int32
	var t, S, aY, aZ, a0, a1, b, T, a2, U, n, V, W, a3, u, X int32
	var Y, Z, aa, a4, a5, a6, a7, ab, v, a8, w, a9, ba, bb, ac, bc int32
	var bd, be, x, ad, bf, ae, y, bg, af, bh, bi, bj, bk, ag, o, ah int32
	var bl, bm, z, ai, bn, A, bo, bp, B, i, bq, br, bs, bt, aj, bu int32
	var bv, ak, bw, bx, by, bz, bA, al, bB, bC, C, am, bD, bE, bF, an int32
	var ao, g, bG, bH, bI, bJ, ap, aq, ar, l, bK, bL, bM, D, as, at int32
	var f, au, av, aw, ax, j int32
	_, _, _, _, _, _, _, _ = aX, a0, a1, a3, bf, bp, bD, bI
	ay = m.G0
	c = ay - 208
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, uint32(l0+284)))
	d = Fn3305(m, az, -1)
	a = m.M
	if d != 0 {
		goto s
	}
	aA = Fn5392(m, c+56)
	a = m.M
	if aA == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j = aB
c:
	m.G0 = c + 208
	return j
t:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+272)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	G = c + 32
	aH = m.G0
	H = 16
	p = aH - H
	m.G0 = p
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = G
	aJ = Fn5582(m, aI, 16902027, 16963679, G)
	a = m.M
	m.G0 = p + H
	if -1 < aJ {
		goto u
	}
	aK = Fn5392(m, c+56)
	a = m.M
	if aK == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f = aL
a:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto k
	}
	Fn2323(m, d)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		j = f
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		j = f
		goto c
	}
	Fn2323(m, h)
	a = m.M
	j = f
	goto c
j:
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, aF, 1)
	a = m.M
	j = 1
	goto c
s:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+216)))
	h = Fn3305(m, aC, -1)
	a = m.M
	if h != 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto l
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto l
	}
	Fn2323(m, d)
	a = m.M
l:
	aD = Fn5392(m, c+56)
	a = m.M
	if aD == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	j = aE
	goto c
v:
	D = 0
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		f = D
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		f = D
		goto a
	}
	Fn2323(m, l)
	a = m.M
	f = D
	goto a
e:
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5378(m, bM, 1)
	a = m.M
	f = 1
	goto a
u:
	I = 16938474
	q = 0
	aM = m.G0
	e = aM - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
	aN = Fn5583(m, 16865454, 16873410, e+16)
	a = m.M
	if aN < q {
		b = q
		goto b
	}
	aO = Fn3376(m, d, e+28)
	a = m.M
	if aO != 0 {
		goto w
	}
	b = 0
b:
	m.G0 = e + 32
	if b != 0 {
		goto x
	}
	T = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	U = a2 + 88
	n = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	if n == T {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto f
	}
	Fn2323(m, n)
	a = m.M
f:
	a3 = 0
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	if X != 0 {
		Z = X
		goto y
	}
	Y = 19950300
	*(*int32)(unsafe.Add(a, _consts[77])) = Y
	Z = Y
y:
	if 76 < uint32(u) {
		goto z
	}
	aa = u
A:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[78]))))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	a6 = Fn9396(m, a4+19551316, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	a7 = m.G0
	ab = 16
	v = a7 - ab
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	a8 = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn5620(m, 19721924, a8, 17033619, c)
	a = m.M
	m.G0 = v + ab
	f = 2
	goto a
x:
	if aG == 0 {
		goto g
	}
B:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w == a9 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ac = ba
D:
	switch ac + 1 {
	case 0:
		goto g
	default:
		goto B
	case 11:
		goto E
	}
w:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+28))
F:
	aQ = Fn4657(m)
	a = m.M
	k = Fn9483(m, aP+16, I)
	a = m.M
	Fn4658(m, aQ)
	a = m.M
	aR = 0
	J = base.B2i32(k != aR)
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	L = J | base.B2i32(K != 27)
	if L != 0 {
		N = J
		O = K
		goto G
	}
	aS = Fn7545(m)
	a = m.M
	if aS == 0 {
		goto F
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[19]))
	N = aT
	O = aU
G:
	r = *(*int32)(unsafe.Add(a, uint32(e)+28))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto m
	}
	Fn2323(m, r)
	a = m.M
m:
	if L == 0 {
		b = 0
		goto b
	}
	if N == 0 {
		aV = 0
		*(*int32)(unsafe.Add(a, _consts[19])) = O
		aW = *(*int32)(unsafe.Add(a, _consts[32]))
		aX = Fn4494(m, aW, d)
		a = m.M
		b = aV
		goto b
	}
	s = 0
	R = Fn9480(m, k)
	a = m.M
	t = Fn9165(m, R, 1, s)
	a = m.M
	if t < s {
		goto n
	}
	S = t | 1
	if S != t {
		goto H
	}
	b = k
	goto b
n:
	aZ = *(*int32)(unsafe.Add(a, _consts[32]))
	a0 = Fn4497(m, aZ)
	a = m.M
	a1 = Fn9472(m, k)
	a = m.M
	b = s
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	aY = Fn9165(m, R, 2, e)
	a = m.M
	if aY <= -1 {
		goto n
	}
	b = k
	goto b
z:
	aa = 0
	goto A
g:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < bi {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = bj
o:
	if -1 < o {
		ah = o
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 8
	ah = -1
J:
	bl = Fn9173(m, ah, c+56)
	a = m.M
	if bl != 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bm&61440 != 16384 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	z = 16
	ai = c + z
	bn = m.G0
	A = bn - z
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ai
	bo = *(*int32)(unsafe.Add(a, _consts[69]))
	Fn5620(m, 19721924, bo, 17034680, ai)
	a = m.M
	m.G0 = A + z
	bp = Fn9472(m, b)
	a = m.M
	f = 1
	goto a
E:
	bc = 10
	bd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 0 <= bd {
		goto K
	}
	x = 1
L:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ad != 0 {
		y = ad
		goto M
	}
	bf = Fn9477(m, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ae == 0 {
		goto N
	}
	y = ae
M:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(bg+-8) < uint32(y) {
		goto O
	}
N:
	if x != 0 {
		goto q
	}
	Fn9470(m, b)
	a = m.M
P:
	goto g
C:
	bb = Fn9478(m, b)
	a = m.M
	ac = bb
	goto D
q:
	goto P
K:
	be = Fn9469(m, b)
	a = m.M
	x = base.B2i32(be == 0)
	goto L
O:
	af = y + -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bc)
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh & -17
	if x != 0 {
		goto Q
	}
	Fn9470(m, b)
	a = m.M
Q:
	goto q
p:
	B = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = Fn5362(m)
	a = m.M
	if bq == B {
		C = B
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bs = Fn5336(m)
	a = m.M
	if br != bs {
		C = B
		goto h
	}
	bt = Fn5362(m)
	a = m.M
	if bt == 0 {
		goto d
	}
	aj = i + 8
	bu = *(*int32)(unsafe.Add(a, uint32(aj)))
	bv = Fn5336(m)
	a = m.M
	if bu != bv {
		goto d
	}
	ak = i + 12
	bw = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bw & -3
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	by = Fn5362(m)
	a = m.M
	if by == 0 {
		goto d
	}
	bz = Fn5336(m)
	a = m.M
	if bx != bz {
		goto d
	}
	bA = Fn7546(m, i)
	a = m.M
	if -1 < bA {
		goto d
	}
	al = i + 12
	bB = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bB | 2
	am = -1
R:
	if -1 < am {
		goto S
	}
	bD = Fn9472(m, b)
	a = m.M
	bE = Fn5392(m, c+48)
	a = m.M
	if bE == 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f = bF
	goto a
I:
	bk = Fn9469(m, b)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bk == 0 {
		o = ag
		goto o
	}
	Fn9470(m, b)
	a = m.M
	o = ag
	goto o
S:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 64424509440
	an = c + 48
	if d != 0 {
		g = d
		goto r
	}
	ao = Fn3310(m, 16976304)
	a = m.M
	if ao != 0 {
		g = ao
		goto r
	}
	l = 0
T:
	if l != 0 {
		goto v
	}
	bK = Fn5392(m, c+204)
	a = m.M
	if bK == 0 {
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+204))
	f = bL
	goto a
h:
	am = C
	goto R
d:
	bC = Fn4663(m, i)
	a = m.M
	C = bC
	goto h
r:
	bG = Fn5254(m, b, g)
	a = m.M
	if bG == 0 {
		goto U
	}
	bH = Fn5375(m, b, g, an)
	a = m.M
	bI = Fn9472(m, b)
	a = m.M
	ap = bH
V:
	if d != 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto i
	}
	Fn2323(m, g)
	a = m.M
i:
	l = ap
	goto T
U:
	bJ = Fn5376(m, b, g, 1, an)
	a = m.M
	ap = bJ
	goto V
}
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, at, b, n, I, J, K, L, au, av, aw, o, ax, N, O, ay int32
	var az, aA, aB, aC, P, d, y, Q, aD, z, aE, aF, c, A, aG, aH int32
	var R, S, T, B, aI, U, V, p, q, W, X, e, C, aJ, Y, aK int32
	var f, Z, r, s, aL, aa, aM, ab, ac, j, ad, aN, aO, D, aP, E int32
	var ae, g, aQ, F, aR, aS, af, ag, G, aT, ah, ai, aj, ak, al, aU int32
	var am, an, aV, h, t, ao, ap, u, aW, aX, H, v, aY, aq, ar, k int32
	var i, aZ, as, w, a0 int32
	var l int64
	_, _, _, _, _, _ = aB, aD, aJ, aV, aY, aZ
	x = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	if l2 == x {
		goto e
	}
	if l3 != 1 {
		goto e
	}
	if l4 == 0 {
		K = l2
		goto o
	}
e:
	n = 0
	I = 1
	J = Fn4625(m, l2, l3, n, l4, 19853552, I, I, n, n, b+60)
	a = m.M
	if J == n {
		w = x
		goto c
	}
	K = J
o:
	L = 0
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	av = Fn524(m, au, b+16, L)
	a = m.M
	if av != 0 {
		w = L
		goto c
	}
	aw = m.G0
	o = aw - 16
	m.G0 = o
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if ax&2 != 0 {
		goto p
	}
	O = 16893528
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = Fn4454(m, aA, O, o)
	a = m.M
	P = az
r:
	m.G0 = o + 16
	d = l0 + 80
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 0 {
		goto s
	}
	Q = 1
t:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(Q)
	if y != 0 {
		aD = Fn5057(m, d, -1, 1)
		a = m.M
	}
	z = l0 + 8
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = Fn774(m, 32768, 0)
	a = m.M
	if c != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
v:
	h = 0
f:
	if h == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+256)))
	if t == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto d
	}
	Fn2323(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	if aW != 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79]))) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80]))) = h
x:
	H = 0
y:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aY = base.B2i32(v == 1)
	if v == 1 {
		goto z
	}
	aq = v
A:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aq)
	if v == 1 {
		w = H
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ar&1 == 0 {
		goto h
	}
	k = ar
B:
	if k&2 == 0 {
		goto C
	}
	Fn5157(m, d, 1905, d)
	a = m.M
D:
	w = H
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a0 == 0 {
		goto E
	}
	Fn519(m, b+16)
	a = m.M
E:
	m.G0 = b + 64
	return w
F:
	aC = *(*int32)(unsafe.Add(a, uint32(N+12)))
	P = aC
	goto r
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if N != 0 {
		goto F
	}
	O = 16899772
	goto q
s:
	Q = y
	goto t
i:
	aU = *(*int32)(unsafe.Add(a, uint32(P+12)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16939364
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	if am != 0 {
		goto G
	}
	an = 16890529
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	aV = Fn4454(m, aU, 16830555, b)
	a = m.M
	h = c
	goto f
u:
	A = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if A == 0 {
		R = c
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if aG == 0 {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A+20)))
	S = aH
J:
	T = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(T))) = 32768
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = S
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = aF
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, B)
	a = m.M
	aI = Fn8711(m, z, 0)
	a = m.M
	if B != 0 {
		goto K
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	S = R
	goto J
I:
	R = A + 16
	goto j
L:
	if aI == -2 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 0 {
		aj = U
		ak = 32768
		goto k
	}
	V = l0 + 24
	p = 1
	q = 32768
M:
	W = 16
	if uint32(p) < uint32(W) {
		goto N
	}
	X = W
O:
	e = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[81])))
	if q^2147483647 < e {
		goto P
	}
	if e == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+260)))
	if e < 0 {
		goto Q
	}
	if C^2147483647 < e {
		goto R
	}
	f = C + e
S:
	Z = 256
	r = c + Z
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		aa = Z
		goto T
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s+8)))
	aa = aL
T:
	if f <= aa {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+268)))
	if aM == 0 {
		j = f
		goto U
	}
	ab = base.I32_div_s(f, int32(4))
	if ab^2147483647 < f {
		goto V
	}
	ac = ab
W:
	j = ac + f
U:
	ad = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if s == 0 {
		goto X
	}
	if ad == 0 {
		goto Y
	}
	aN = Fn673(m, s, j)
	a = m.M
	if aN == 0 {
		goto b
	}
	g = -1
a:
	if g == 0 {
		goto Z
	}
P:
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, aQ, 17488352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	h = c
	goto f
K:
	Fn5299(m, B)
	a = m.M
	goto L
k:
	al = Fn776(m, c, ak-aj)
	a = m.M
	if al != 0 {
		H = al
		goto y
	}
	goto v
aa:
	aj = ai
	ak = ah
	goto k
Z:
	F = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if F == 0 {
		af = c
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if aR == 0 {
		goto ab
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F+20)))
	ag = aS
ac:
	*(*int32)(unsafe.Add(a, uint32(V))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = ag + q
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, G)
	a = m.M
	aT = Fn8711(m, z, 0)
	a = m.M
	if G != 0 {
		goto ad
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	X = p
	goto O
l:
	g = 0
	goto a
Q:
	Y = C + e
	if -1 < Y {
		f = Y
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aK, 16883831)
	a = m.M
	g = -1
	goto a
R:
	aJ = Fn4493(m)
	a = m.M
	g = -1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c+260))) = f
	goto l
V:
	ac = 0
	goto W
X:
	if ad == 0 {
		goto ae
	}
	D = Fn670(m, 0, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if D != 0 {
		goto af
	}
	g = -1
	goto a
Y:
	aO = Fn816(m, r, j)
	a = m.M
	if aO == 0 {
		goto b
	}
	g = -1
	goto a
n:
	base.MemoryCopy(m, ae, c, int32(256))
	goto b
ae:
	E = Fn770(m, 0, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	if E != 0 {
		goto ag
	}
	g = -1
	goto a
af:
	aP = *(*int32)(unsafe.Add(a, uint32(D+20)))
	ae = aP
	goto n
ag:
	ae = E + 16
	goto n
m:
	ag = af
	goto ac
ab:
	af = F + 16
	goto m
ah:
	if aT == -2 {
		goto i
	}
	ah = e + q
	ai = *(*int32)(unsafe.Add(a, uint32(V)))
	if ai == 0 {
		p = p + 1
		q = ah
		goto M
	}
	goto aa
ad:
	Fn5299(m, G)
	a = m.M
	goto ah
G:
	an = am
	goto H
g:
	goto x
w:
	Fn2582(m, h)
	a = m.M
	goto g
z:
	aq = 0
	goto A
h:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	goto h
C:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aZ = base.B2i32(i == k&255)
	if i == k&255 {
		goto aj
	}
	as = i
ak:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(as)
	if i == k&255 {
		goto D
	}
	if i&1 != 0 {
		k = i
		goto B
	}
	goto ai
aj:
	as = 0
	goto ak
}
func Fn5992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, c, f, v, w, g, x, o, y, p, q, z, A, B, r, C int32
	var Y, D, s, t, u, Z, aa, d, ab, ac, ad, E, ae, h, F, i int32
	var af, ag, ah, ai, aj, j, ak, al, am, an, ao, G, ap, aq, ar, b int32
	var H, I, as, k, J, K, L, N, at, O, P, l, Q, R, S, n int32
	var T, U, V, W, e int32
	var au int64
	_, _, _ = ae, aq, as
	X = m.G0
	c = X - 32
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	if l2 != 3 {
		goto e
	}
	if l3 == 0 {
		g = l1
		goto k
	}
e:
	f = 0
	v = 3
	w = Fn4625(m, l1, l2, f, l3, 19857040, v, v, f, f, c+12)
	a = m.M
	if w == f {
		e = f
		goto a
	}
	g = w
k:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if o == 19638356 {
		h = x
		goto f
	}
	y = 19638356
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto l
	}
	q = o
m:
	if q != y {
		goto n
	}
	t = 1
g:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if t != 0 {
		h = u
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	aa = m.G0
	d = aa - 16
	m.G0 = d
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if u != 19619644 {
		goto o
	}
	E = 16896318
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17028202
	*(*int32)(unsafe.Add(a, uint32(d))) = 16818474
	ae = Fn4454(m, ab, 16823403, d)
	a = m.M
	m.G0 = d + 16
	e = 0
a:
	m.G0 = c + 32
	return e
f:
	F = 4
	i = *(*int32)(unsafe.Add(a, uint32(g+F)))
	af = *(*int32)(unsafe.Add(a, uint32(i+F)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+84)))
	if -1 < ag {
		goto q
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if ah&64 != 0 {
		goto r
	}
q:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aj, 17027581)
	a = m.M
	e = ai
	goto a
d:
	t = s
	goto g
l:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if B < 1 {
		s = A
		goto d
	}
	r = p + 16
	C = B
s:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y == y {
		goto t
	}
	D = C + -1
	if D == 0 {
		s = A
		goto d
	}
	r = r + 4
	C = D
	goto s
u:
	s = 0
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if z != 0 {
		q = z
		goto m
	}
	goto u
t:
	t = 1
	goto g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(u+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	E = ad
	goto p
r:
	j = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(j+4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+84)))
	if -1 < al {
		goto v
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if am&64 != 0 {
		goto w
	}
v:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ao, 17027625)
	a = m.M
	e = an
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G == 19619052 {
		goto h
	}
	ap = Fn2866(m, G, 19619052)
	a = m.M
	if ap != 0 {
		goto h
	}
	aq = Fn4492(m)
	a = m.M
	b = 0
x:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if I != 0 {
		goto y
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 2185
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if N != 0 {
		goto i
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = ar
	goto x
y:
	as = Fn4359(m, I, H)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
	goto b
i:
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	at = Fn4358(m, N, h, c)
	a = m.M
	if at < 0 {
		e = L
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	P = b + 12
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if l == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto j
	}
	Fn2323(m, l)
	a = m.M
j:
	S = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	Fn2323(m, n)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = i
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = j
	e = 19619644
	goto a
	goto i
}
func Fn6060(m *base.Module, l0 int32) int32 {
	a := m.M
	var bm, q, g, e, ac, ad, bn, bo, w, ae, bp, bq, br, af, J, ag int32
	var ah, bs, bt, x, ai, bu, bv, bw, aj, K, ak, al, bx, by, y, am int32
	var bz, bA, bB, an, L, ao, ap, bC, bD, z, aq, bE, bF, bG, ar, N int32
	var O, as, P, Q, at, au, bH, A, av, bI, bJ, aw, bK, bL, ax, bM int32
	var bN, bO, bP, r, R, j, s, ay, az, S, t, T, aA, aB, o, aC int32
	var aD, aE, aF, aG, f, bQ, bR, bS, u, B, aH, bT, bU, bV, k, bW int32
	var bX, bY, bZ, b0, b1, b2, C, aI, aJ, h, aK, aL, aM, aN, D, b3 int32
	var b4, b5, b6, aO, aP, aQ, E, F, b7, b8, aR, l, aS, aT, aU, aV int32
	var U, aW, b9, aX, ca, b, d, cb, G, cc, H, cd, aY, I, ce, V int32
	var p, aZ, a0, a1, a2, W, a3, a4, a5, X, a6, a7, cf, v, a8, i int32
	var Y, a9, ba, cg, ch, bb, ci, bc, Z, cj, ck, aa, bd, be, bf, cl int32
	var ab, bg, bh, cm, cn, co, cp, cq, n, bi, bj, cr, bk, bl, c int32
	_, _ = bO, b1
	bm = m.G0
	q = bm - 16
	m.G0 = q
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	e = -1
	ac = 16932780
	ad = Fn9540(m, ac)
	a = m.M
	if e < ad {
		goto s
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bo, 16876201)
	a = m.M
	J = bn
t:
	if J == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = J
	ag = 16889865
	ah = Fn9540(m, ag)
	a = m.M
	if -1 < ah {
		goto u
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bt, 16876201)
	a = m.M
	K = bs
v:
	if K == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+16))) = K
	ak = 16940882
	al = Fn9540(m, ak)
	a = m.M
	if -1 < al {
		goto w
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, by, 16876201)
	a = m.M
	L = bx
x:
	if L == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = L
	ao = 16841352
	ap = Fn9540(m, ao)
	a = m.M
	if -1 < ap {
		goto y
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bD, 16876201)
	a = m.M
	N = bC
z:
	if N == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = N
	O = 0
	as = Fn2882(m, O, 19857236, O, l0, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		c = e
		goto a
	}
	P = 0
	Q = Fn2882(m, P, 19857256, P, l0, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+4))) = Q
	if Q == 0 {
		c = e
		goto a
	}
	at = 4
	*(*int32)(unsafe.Add(a, uint32(Q+at))) = 19638356
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	bH = m.G0
	A = bH - 16
	m.G0 = A
	av = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if av == 19619052 {
		goto i
	}
	bI = Fn2866(m, av, 19619052)
	a = m.M
	if bI != 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bJ, 16899825)
	a = m.M
	r = -1
f:
	m.G0 = A + 16
	if r < 0 {
		c = e
		goto a
	}
	R = 0
	j = Fn3310(m, 16937299)
	a = m.M
	if j == R {
		f = R
		goto b
	}
	s = Fn3310(m, 16912615)
	a = m.M
	if s != 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		f = R
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	S = 0
	if az == S {
		aG = S
		goto j
	}
	f = S
b:
	if f == 0 {
		c = e
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bQ
	bR = 0
	bS = m.G0
	u = bS - 16
	m.G0 = u
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if f == bR {
		goto B
	}
	k = Fn2348(m, f, 16840901)
	a = m.M
	if k != 0 {
		goto C
	}
	h = 0
c:
	m.G0 = u + 16
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto k
	}
	Fn2323(m, f)
	a = m.M
k:
	if h == 0 {
		c = e
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto l
	}
	Fn2323(m, h)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = Fn2836(m, D)
	a = m.M
	if b3 != 0 {
		goto m
	}
	b4 = Fn2928(m, D)
	a = m.M
	if 0 <= b4 {
		goto m
	}
	aO = -1
D:
	if aO < 0 {
		c = e
		goto a
	}
	aP = 0
	aQ = 0
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83])))
	if F == aQ {
		goto E
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[83]))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[84]))) = b8 + -1
	Fn2386(m, F)
	a = m.M
	l = F
F:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+3836)))
	aU = aT + 4
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	U = l + -8
	*(*int32)(unsafe.Add(a, uint32(aV))) = U
	aW = l + -4
	b9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV | b9&3
	*(*int32)(unsafe.Add(a, uint32(l+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aP
	aX = aS + 3824
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ca + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	*(*int32)(unsafe.Add(a, uint32(aU))) = U
	b = l
G:
	if b == 0 {
		c = e
		goto a
	}
	d = 17497984
H:
	if d&3 == 0 {
		p = d
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cb != 0 {
		goto I
	}
	a8 = d - d
J:
	i = Fn3342(m, d, a8, 0)
	a = m.M
	if i != 0 {
		goto K
	}
	Y = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < a9 {
		c = Y
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	if ba != 0 {
		c = Y
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = Y
a:
	m.G0 = q + 16
	return c
s:
	w = 0
	ae = Fn3308(m, ac, ad, 1, w, w)
	a = m.M
	if ae == w {
		af = w
		goto L
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	br = Fn3312(m, bq, ae, bp)
	a = m.M
	af = br
L:
	J = af
	goto t
u:
	x = 0
	ai = Fn3308(m, ag, ah, 1, x, x)
	a = m.M
	if ai == x {
		aj = x
		goto M
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[10]))
	bw = Fn3312(m, bv, ai, bu)
	a = m.M
	aj = bw
M:
	K = aj
	goto v
w:
	y = 0
	am = Fn3308(m, ak, al, 1, y, y)
	a = m.M
	if am == y {
		an = y
		goto N
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[10]))
	bB = Fn3312(m, bA, am, bz)
	a = m.M
	an = bB
N:
	L = an
	goto x
y:
	z = 0
	aq = Fn3308(m, ao, ap, 1, z, z)
	a = m.M
	if aq == z {
		ar = z
		goto O
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[10]))
	bG = Fn3312(m, bF, aq, bE)
	a = m.M
	ar = bG
O:
	N = ar
	goto z
i:
	if au != 0 {
		goto P
	}
	aw = -1
	bK = Fn4469(m)
	a = m.M
	if bK != 0 {
		r = aw
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, bL, 16965334)
	a = m.M
	r = aw
	goto f
P:
	ax = Fn2277(m, l0)
	a = m.M
	if ax == 0 {
		bM = *(*int32)(unsafe.Add(a, _consts[8]))
		bN = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(A))) = bN
		bO = Fn4454(m, bM, 16940840, A)
		a = m.M
		r = -1
		goto f
	}
	bP = Fn2031(m, ax, 16894206, au)
	a = m.M
	r = bP
	goto f
j:
	Fn2323(m, j)
	a = m.M
	f = aG
	goto b
A:
	t = Fn4799(m, j)
	a = m.M
	if t != 0 {
		goto Q
	}
	o = 0
g:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto n
	}
	Fn2323(m, s)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		f = o
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		f = o
		goto b
	}
	aG = o
	goto j
Q:
	T = Fn2349(m, t, s)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		o = T
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		o = T
		goto g
	}
	Fn2323(m, t)
	a = m.M
	o = T
	goto g
B:
	aH = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if aH == 0 {
		goto R
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if bT != 0 {
		h = 0
		goto c
	}
R:
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, B, bV, 16896653)
	a = m.M
	h = bU
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	bW = Fn2373(m, k)
	a = m.M
	if bW != 0 {
		goto S
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	b1 = Fn4459(m, B, b0, 16904163, u)
	a = m.M
	C = bZ
T:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		h = C
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		h = C
		goto c
	}
	Fn2323(m, k)
	a = m.M
	h = C
	goto c
S:
	b2 = Fn910(m, B, k, 16963679, q)
	a = m.M
	C = b2
	goto T
m:
	b5 = Fn2857(m, D)
	a = m.M
	b6 = Fn5134(m, l0, b5, D)
	a = m.M
	aO = b6
	goto D
U:
	b = aQ
	goto G
E:
	aR = Fn4588(m, 19608672)
	a = m.M
	if aR == 0 {
		goto U
	}
	l = aR
	goto F
V:
	if b == 0 {
		goto W
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm+87))))
	if cn&2 != 0 {
		goto X
	}
W:
	Fn4503(m, 16937432, 3284)
	a = m.M
	n = 0
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	if bj != 0 {
		goto o
	}
	Fn2323(m, b)
	a = m.M
o:
	if n != 0 {
		goto Z
	}
	c = -1
	goto a
aa:
	ab = -1
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		c = ab
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	if bh != 0 {
		c = ab
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = ab
	goto a
K:
	if i == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+84)))
	if ch&33554432 == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
ab:
	ci = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bc = b + 8
	Z = *(*int32)(unsafe.Add(a, uint32(bc)))
	if ci <= Z {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z + 1
	cj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cj+Z<<2))) = i
	aa = 0
q:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto r
	}
	Fn2323(m, i)
	a = m.M
r:
	if aa <= -1 {
		goto aa
	}
	bf = d + 28
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if cl == 0 {
		goto V
	}
	d = bf
	goto H
e:
	a8 = v - d
	goto J
d:
	aZ = p + -5
	a0 = p + -4
ad:
	a1 = 4
	a2 = aZ + a1
	W = a0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	a4 = -2139062144
	if (16843008-a3|a3)&a4 == a4 {
		aZ = a2
		a0 = W
		goto ad
	}
	a5 = a2
	X = W
ae:
	a6 = 1
	a7 = a5 + a6
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if cf != 0 {
		a5 = a7
		X = X + a6
		goto ae
	}
	v = a7
	goto e
I:
	G = d + 1
	if G&3 == 0 {
		p = G
		goto d
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cc == 0 {
		v = G
		goto e
	}
	H = d + 2
	if H&3 == 0 {
		p = H
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cd == 0 {
		v = H
		goto e
	}
	aY = 3
	I = d + aY
	if I&aY == 0 {
		p = I
		goto d
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ce == 0 {
		v = I
		goto e
	}
	V = d + 4
	if V&3 != 0 {
		v = V
		goto e
	}
	p = V
	goto d
p:
	Fn4503(m, 16937432, 569)
	a = m.M
	aa = -1
	goto q
ac:
	ck = Fn1700(m, b, i)
	a = m.M
	aa = ck
	goto q
X:
	co = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cq = Fn2802(m, co, cp)
	a = m.M
	n = cq
	goto Y
Z:
	cr = Fn5134(m, l0, 16821081, n)
	a = m.M
	if n == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto h
	}
	Fn2323(m, n)
	a = m.M
h:
	c = cr >> 31
	goto a
}
func Fn6144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, d, Q, u, R, S, h, T, U, V, i, l, v, w, c, n int32
	var o, p, W, X, Y, b, Z, aa, ab, k, q, e, x, y, z, r int32
	var A, s, B, C, ac, D, E, F, G, H, ad, ae, af, ag, I, J int32
	var K, ah, t, ai, aj, ak, f, al, L, N, O, g, am, an, ao, ap int32
	var aq, P int32
	_, _ = aj, aq
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if Q < 1 {
		h = j
		goto l
	}
	if l5 == 0 {
		goto m
	}
	u = 16
	R = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	S = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(R+j<<2))) = S
n:
	h = j + 1
l:
	if l5 == 0 {
		i = h
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	if T == 0 {
		i = h
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	V = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(U+h<<2))) = V
	i = h + 1
d:
	if l2 == 0 {
		g = i
		goto e
	}
	if l3 < 1 {
		g = i
		goto e
	}
	l = d + 24
	v = d + 20
	w = 0
	c = i
	n = w
	o = l2
	p = w
o:
	switch l1 + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	b = Y
f:
	Z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if b == Z {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == aa {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if b == ab {
		goto b
	}
	switch b + -10 {
	case 0, 3:
		goto b
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+28)))
	q = 0
	e = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if e < e {
		r = e
		goto g
	}
	if e <= -1 {
		goto r
	}
	r = e
g:
	A = r - q
	if 1 <= A {
		goto s
	}
	H = -1
t:
	if H < 0 {
		f = c
		goto c
	}
b:
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ad == 3 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if b != ae {
		goto u
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if af == 0 {
		goto h
	}
	if l5 == 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(ag+c<<2))) = b
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = I
	f = c + I
c:
	if l5 == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(al+f<<2))) = b
x:
	L = 1
	N = f + L
	O = p + L
	if O < l3 {
		c = N
		n = n + 4
		o = o + 2
		p = O
		goto o
	}
	g = N
e:
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if am == 0 {
		P = g
		goto i
	}
	if l5 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(an+g<<2))) = ao
	return g + 1
i:
	return P
j:
	P = -1
	goto i
a:
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = Fn1228(m, ap)
	a = m.M
	goto j
m:
	if j == 2147483647 {
		goto a
	}
	goto n
q:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	b = X
	goto f
p:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2+p))))
	b = W
	goto f
r:
	x = e + e
	y = 0
	if y < x {
		goto z
	}
	z = y
A:
	r = z
	goto g
z:
	z = x
	goto A
s:
	s = *(*int32)(unsafe.Add(a, uint32(k+16)))
	B = int32(uint32(s)>>2) & 7
	if s&32 == 0 {
		goto B
	}
	if s&64 != 0 {
		goto C
	}
	C = 28
D:
	D = k + C
E:
	E = -1
	F = Fn3378(m, D+B*q, B, A, b, 1)
	a = m.M
	if F == E {
		goto F
	}
	G = F + q
G:
	H = G
	goto t
B:
	ac = *(*int32)(unsafe.Add(a, uint32(k+28)))
	D = ac
	goto E
C:
	C = 20
	goto D
F:
	G = E
	goto G
k:
	if t != -1 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aj = Fn4454(m, ai, 16794245, 0)
	a = m.M
	goto j
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	t = ah
	goto k
u:
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == K {
		t = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	f = c
	goto c
v:
	if c == 2147483647 {
		goto a
	}
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	f = c + J
	goto c
H:
	if l5 == 0 {
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(ak+c<<2))) = t
J:
	f = c + 1
	goto c
I:
	if c == 2147483647 {
		goto a
	}
	goto J
w:
	if f == 2147483647 {
		goto a
	}
	goto x
y:
	if 2147483645 < g {
		goto a
	}
	return g + 2
}
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f == 0 {
		goto c
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if q == 0 {
		goto h
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if s == 0 {
		goto i
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if u == 0 {
		goto j
	}
	v = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	if v != 0 {
		b = v
		goto a
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if w == 0 {
		goto k
	}
	x = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	if x != 0 {
		b = x
		goto a
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if y == 0 {
		goto l
	}
	z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, y, l2)
	a = m.M
	if z != 0 {
		b = z
		goto a
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if A == 0 {
		goto m
	}
	B = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if C == 0 {
		goto n
	}
	D = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, C, l2)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
n:
	E = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if E == 0 {
		goto o
	}
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, E, l2)
	a = m.M
	if F != 0 {
		b = F
		goto a
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if G == 0 {
		goto p
	}
	H = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, G, l2)
	a = m.M
	if H != 0 {
		b = H
		goto a
	}
p:
	I = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if I == 0 {
		goto q
	}
	J = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, I, l2)
	a = m.M
	if J != 0 {
		b = J
		goto a
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(c+64)))
	if K == 0 {
		goto r
	}
	L = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, K, l2)
	a = m.M
	if L != 0 {
		b = L
		goto a
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if N == 0 {
		goto s
	}
	O = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, N, l2)
	a = m.M
	if O != 0 {
		b = O
		goto a
	}
s:
	P = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if P == 0 {
		goto t
	}
	Q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, P, l2)
	a = m.M
	if Q != 0 {
		b = Q
		goto a
	}
t:
	b = 0
a:
	return b
}
func Fn6293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, d, i, u, v, A, B, e, w, ax, f, x, ay, az, aA, C int32
	var D, n, j, aB, E, F, aC, G, aD, H, I, aE, J, K, L, aF int32
	var aG, b, N, O, P, Q, aH, aI, aJ, aK, aL, o, R, S, T, p int32
	var U, aM, aN, V, aO, aP, aQ, aR, q, W, X, r, Y, Z, aa, ab int32
	var ac, aS, ad, aT, ae, y, l, aU, g, z, aV, aW, aX, af, ag, s int32
	var k, aY, ah, ai, aZ, aj, a0, ak, al, a1, am, an, ao, a2, a3, c int32
	var ap, a4, a5, a6, a7, t, aq, ar, as, at, a8, au, a9, av, h int32
	_, _, _, _, _, _, _ = aE, aF, aL, aR, a1, a2, a7
	aw = m.G0
	d = aw - 48
	m.G0 = d
	i = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
l:
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
m:
	e = Fn2800(m, u, v)
	a = m.M
	if e == 0 {
		h = i
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	ax = m.G0
	f = ax - 16
	m.G0 = f
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if x == 19614240 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if ay&536870912 != 0 {
		goto e
	}
	az = Fn2866(m, x, 19614240)
	a = m.M
	if az != 0 {
		goto e
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	b = 0
c:
	m.G0 = f + 16
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto i
	}
	Fn2323(m, e)
	a = m.M
i:
	if b == 0 {
		goto n
	}
	P = 4
	Q = *(*int32)(unsafe.Add(a, uint32(b+P)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if aH&P == 0 {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if aI == 2 {
		goto p
	}
o:
	aJ = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, _consts[37]))
	aL = Fn4454(m, aK, 16824902, d+16)
	a = m.M
	h = i
a:
	m.G0 = d + 48
	return h
e:
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aA != 19646544 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if C != -1 {
		L = C
		goto j
	}
q:
	D = Fn2347(m, e)
	a = m.M
	if D != -1 {
		L = D
		goto j
	}
	n = 0
	j = Fn4477(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(j+4)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if aB == E {
		goto r
	}
	Fn4456(m, j)
	a = m.M
	b = n
	goto c
j:
	aF = Fn1934(m, w, e, L, f+12)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = aG
	goto c
r:
	F = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if F != 19614240 {
		goto s
	}
	H = 17017318
	I = E
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	aE = Fn4454(m, I, H, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		b = n
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		b = n
		goto c
	}
	Fn2323(m, j)
	a = m.M
	b = n
	goto c
s:
	aC = Fn2866(m, F, 19614240)
	a = m.M
	if aC != 0 {
		goto u
	}
	G = 17017359
v:
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G
	I = aD
	goto t
u:
	G = 17017318
	goto v
b:
	h = 0
	goto a
n:
	ac = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(aS+88)))
	if ad == ac {
		ae = ac
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = aT
w:
	if ae != 0 {
		h = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = m.G0
	g = aU - 16
	m.G0 = g
	z = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if z == 19614240 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if aV&536870912 != 0 {
		goto f
	}
	aW = Fn2866(m, z, 19614240)
	a = m.M
	if aW != 0 {
		goto f
	}
	Fn4503(m, 16937485, 2624)
	a = m.M
	c = 0
d:
	m.G0 = g + 16
	if c == 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ap+87))))
	if a4&16 != 0 {
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[37]))
	a7 = Fn4454(m, a6, 16824652, d)
	a = m.M
	h = i
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(b+20)))
	R = 4
	S = *(*int32)(unsafe.Add(a, uint32(o+R)))
	T = 16
	p = *(*int32)(unsafe.Add(a, uint32(b+T)))
	U = *(*int32)(unsafe.Add(a, uint32(p+R)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if aM&T == 0 {
		goto z
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if aN&16 != 0 {
		goto A
	}
z:
	V = 12
	aO = *(*int32)(unsafe.Add(a, uint32(S+V)))
	aP = *(*int32)(unsafe.Add(a, uint32(U+V)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aO
	aQ = *(*int32)(unsafe.Add(a, _consts[37]))
	aR = Fn4454(m, aQ, 17007492, d+32)
	a = m.M
	h = i
	goto a
A:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto g
	}
	Fn2323(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto h
	}
	Fn2323(m, r)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto b
x:
	at = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if au == at {
		av = at
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	av = a9
D:
	if av != 0 {
		h = i
		goto a
	}
	goto b
f:
	aX = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aX != 19646544 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if af != -1 {
		ao = af
		goto k
	}
E:
	ag = Fn2347(m, l)
	a = m.M
	if ag != -1 {
		ao = ag
		goto k
	}
	s = 0
	k = Fn4477(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if aY == ah {
		goto F
	}
	Fn4456(m, k)
	a = m.M
	c = s
	goto d
k:
	a2 = Fn1934(m, y, l, ao, g+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = a3
	goto d
F:
	ai = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ai != 19614240 {
		goto G
	}
	ak = 17017318
	al = ah
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	a1 = Fn4454(m, al, ak, g)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		c = s
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		c = s
		goto d
	}
	Fn2323(m, k)
	a = m.M
	c = s
	goto d
G:
	aZ = Fn2866(m, ai, 19614240)
	a = m.M
	if aZ != 0 {
		goto I
	}
	aj = 17017359
J:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = aj
	al = a0
	goto H
I:
	aj = 17017318
	goto J
y:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if t == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto b
	}
	Fn2323(m, t)
	a = m.M
	goto b
}
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, b, af, D, r, ag, s, k, ah, E, ai, F, aj, ak, al, G int32
	var am, an, f, ao, c, ap, p, aq, ar, as, g, H, at, I, au, J int32
	var av, i, K, aw, ax, q, L, d, ay, az, aA, aB, h, N, aC, O int32
	var P, Q, l, e, t, u, v, aD, aE, w, R, x, S, y, T, U int32
	var V, W, z, X, Y, Z, j, aa, aF, ab, n, aG, ac, A, B, aH int32
	var ad, C, aI, aJ, o int32
	_, _ = ax, aJ
	ae = m.G0
	b = ae - 16
	m.G0 = b
	af = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	D = l1 + 92
	r = *(*int32)(unsafe.Add(a, uint32(D)))
	if af-r < l2 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = r + l2
	ag = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	c = ag + r
l:
	if 4 < uint32(l2) {
		goto m
	}
	g = l2
c:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g == 1 {
		i = H
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	I = at<<8 | H
	if g == 2 {
		i = I
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	J = au<<16 | I
	if g == 3 {
		i = J
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	i = av<<24 | J
f:
	K = -1
	if K < i {
		goto n
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = Fn4454(m, aw, 16817007, b)
	a = m.M
b:
	o = -1
e:
	m.G0 = b + 16
	return o
k:
	s = b + 8
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1+92)))
	if k <= l2^2147483647 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, ah, 17013340)
	a = m.M
	f = -1
a:
	if f < 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = ao
	goto l
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	if E < 0 {
		goto j
	}
	if E <= k {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, ai, 16897631)
	a = m.M
	f = -1
	goto a
j:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+108)))
	if ak != 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn4467(m, al, 16927231)
	a = m.M
	f = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1+100))) = -1
	F = *(*int32)(unsafe.Add(a, uint32(l1+104)))
	*(*int32)(unsafe.Add(a, uint32(l1+88))) = F
	if F-k < l2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = k + l2
	aj = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + k
	f = l2
	goto a
q:
	G = Fn6311(m, l0, l1, l2)
	a = m.M
	if !(0 <= G) {
		f = -1
		goto a
	}
	if !(uint32(l2) <= uint32(G)) {
		am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		Fn4467(m, am, 16927231)
		a = m.M
		f = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1+92))) = l2
	an = *(*int32)(unsafe.Add(a, uint32(l1+80)))
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	f = l2
	goto a
n:
	q = i | i>>31
	L = 1048576
	if uint32(q) < uint32(L) {
		goto r
	}
	d = L
s:
	if -1 < d {
		goto t
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, az, 16883995)
	a = m.M
	l = ay
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l == 0 {
		o = K
		goto e
	}
	t = d
	v = 0
	e = t
	u = v
u:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = Fn6300(m, l0, l1, aD+u+16, e-u)
	a = m.M
	if -1 < aE {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto b
	}
	x = -1
	S = R + x
	*(*int32)(unsafe.Add(a, uint32(w))) = S
	if S != 0 {
		o = x
		goto e
	}
	Fn2323(m, w)
	a = m.M
	o = x
	goto e
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if ap != 0 {
		goto d
	}
	p = 4
	if l2 == 5 {
		g = p
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if aq != 0 {
		goto d
	}
	if l2 == 6 {
		g = p
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if ar != 0 {
		goto d
	}
	if l2 == 7 {
		g = p
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	if as != 0 {
		goto d
	}
	g = p
	goto c
r:
	d = q
	goto s
t:
	if d == 0 {
		l = 19690960
		goto g
	}
	if !(uint32(d) < 2147483631) {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4467(m, aB, 16905618)
		a = m.M
		l = aA
		goto g
	}
	h = Fn2589(m, d+17)
	a = m.M
	if h == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19575216
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = N + 1
x:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = d
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d+16))) = uint8(aC)
	P = h
y:
	Q = P
z:
	l = Q
	goto g
w:
	O = Fn4493(m)
	a = m.M
	if O != 0 {
		P = O
		goto y
	}
	Q = 0
	goto z
A:
	Z = 8
	j = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = j + Z
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	aG = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if n != aG {
		ad = aa
		C = n
		goto B
	}
	ac = int32(uint32(n)>>3) + 6
	if uint32(n^2147483647) < uint32(ac) {
		goto h
	}
	A = ac + n
	if 536870911 < uint32(A) {
		goto h
	}
	B = Fn2581(m, aa, A<<2)
	a = m.M
	if B == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j+24))) = A
	*(*int32)(unsafe.Add(a, uint32(j+12))) = B
	aH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ad = B
	C = aH
B:
	*(*int32)(unsafe.Add(a, uint32(ab))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(ad+C<<2))) = aF
	o = 0
	goto e
v:
	if q <= e {
		goto A
	}
	y = b + 12
	T = q - e
	if e < T {
		goto C
	}
	U = T
D:
	V = U + e
	W = Fn816(m, y, V)
	a = m.M
	if -1 < W {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	if Y != 0 {
		goto i
	}
	Fn2323(m, z)
	a = m.M
i:
	if 0 <= W {
		t = V
		v = e
		e = t
		u = v
		goto u
	}
	goto b
C:
	U = e
	goto D
h:
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = Fn1228(m, aI)
	a = m.M
	goto b
	goto b
}
func Fn6333(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, q, r, d, s, t, u, e, v, w, x, f, y, z int32
	var A, g, B, C, D, h, E, F, G, i, H, I, J, j, K, L int32
	var N, b, O, k, n, P, X, l, Q, R, S, Y, T, U, V, W int32
	var Z, aa int32
	o = l0 + 32
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = q
			if q != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	r = l0 + 28
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	u = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = w
			if w != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	x = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = z
			if z != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	A = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = C
			if C != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	D = l0 + 80
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = F
			if F != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	G = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = I
			if I != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	J = l0 + 84
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = L
			if L != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	N = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(N)))
	if b == 0 {
	} else {
		O = 0
		*(*int32)(unsafe.Add(a, uint32(N))) = O
		k = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if k+-1 < O {
			T = k
		} else {
			n = k<<3 + -8
			P = k
			for {
				X = *(*int32)(unsafe.Add(a, uint32(b+12)))
				l = *(*int32)(unsafe.Add(a, uint32(X+n)))
				if l == 0 {
				} else {
					Q = *(*int32)(unsafe.Add(a, uint32(l)))
					if 1073741823 < Q {
					} else {
						R = Q + -1
						*(*int32)(unsafe.Add(a, uint32(l))) = R
						if R != 0 {
						} else {
							Fn2323(m, l)
							a = m.M
						}
					}
				}
				S = P + -1
				if 0 < S {
					n = n + -8
					P = S
					continue
				}
				break
				break
			}
			Y = *(*int32)(unsafe.Add(a, uint32(b+8)))
			T = Y
		}
		U = 0
		*(*int32)(unsafe.Add(a, uint32(b+4))) = U
		V = b + 12
		W = T << 3
		if W == U {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(V)))
			base.MemoryFill(m, Z, int32(0), W)
		}
		aa = *(*int32)(unsafe.Add(a, uint32(V)))
		Fn2582(m, aa)
		a = m.M
		Fn2582(m, b)
		a = m.M
	}
	return 0
}
func Fn6522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aB, b, aC, L, aD, N, H, aE, o, O, P, Q, aF, aG, q int32
	var v, R, aH, aI, aJ, g, aK, aL, aM, aN, aO, aP, aQ, w, S, T int32
	var h, aR, U, V, W, x, aS, i, aT, aU, X, I, aV, Y, f, aW int32
	var r, aX, s, y, Z, aY, aZ, a0, j, a1, a2, a3, a4, a5, a6, a7 int32
	var z, aa, ab, c, ac, ad, ae, af, ag, t, ah, ai, d, A, a8, aj int32
	var B, C, a9, u, D, ak, ba, bb, bc, k, bd, be, bf, bg, bh, bi int32
	var bj, E, al, am, e, J, an, l, bk, K, ao, F, ap, aq, ar, as int32
	var at, au, av, aw, n, ax, ay, az, aA, p int32
	_, _, _ = aP, a6, bi
	G = 0
	aB = m.G0
	b = aB - 48
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	L = b + 32
	aD = m.G0
	N = 16
	H = aD - N
	m.G0 = H
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = L
	o = Fn922(m, aE, G, aC, L)
	a = m.M
	m.G0 = H + N
	if o == 0 {
		p = G
		goto b
	}
	if o != 19619644 {
		x = 0
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	P = 16
	Q = b + P
	aF = 0
	aG = m.G0
	q = aG - P
	m.G0 = q
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if O == aF {
		goto o
	}
	g = Fn2348(m, O, 16938889)
	a = m.M
	if g != 0 {
		goto p
	}
	h = 0
c:
	m.G0 = q + 16
	if h != 0 {
		x = h
		goto i
	}
	aR = 0
	U = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < U {
		p = aR
		goto b
	}
	V = 0
	W = U + -1
	*(*int32)(unsafe.Add(a, _consts[59])) = W
	if W != 0 {
		p = V
		goto b
	}
	az = 19619644
	aA = V
q:
	Fn2323(m, az)
	a = m.M
	p = aA
b:
	m.G0 = b + 48
	return p
i:
	aS = *(*int32)(unsafe.Add(a, uint32(l1+152)))
	i = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	if i != 0 {
		goto r
	}
	d = x
g:
	if d != 0 {
		goto s
	}
	n = 0
f:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		p = n
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		p = n
		goto b
	}
	az = o
	aA = n
	goto q
o:
	R = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if R == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if aH != 0 {
		h = 0
		goto c
	}
t:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, v, aJ, 16896653)
	a = m.M
	h = aI
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Q
	aK = Fn2373(m, g)
	a = m.M
	if aK != 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = Fn4459(m, v, aO, 16904163, q)
	a = m.M
	w = aN
v:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		h = w
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		h = w
		goto c
	}
	Fn2323(m, g)
	a = m.M
	h = w
	goto c
u:
	aQ = Fn910(m, v, g, 16963679, Q)
	a = m.M
	w = aQ
	goto v
r:
	if x != 0 {
		f = x
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16938474
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	aU = m.G0
	X = 16
	I = aU - X
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = Fn910(m, aV, aT, 16823176, b)
	a = m.M
	m.G0 = I + X
	if Y != 0 {
		f = Y
		goto j
	}
	t = 0
k:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = t
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		d = t
		goto g
	}
	Fn2323(m, i)
	a = m.M
	d = t
	goto g
j:
	aW = Fn6524(m, l0, i, f)
	a = m.M
	if aW != 0 {
		t = f
		goto k
	}
	r = 0
	aX = m.G0
	s = aX - 16
	m.G0 = s
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if f == r {
		goto w
	}
	j = Fn2348(m, f, 16891558)
	a = m.M
	if j != 0 {
		goto x
	}
	c = 0
d:
	m.G0 = s + 16
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto l
	}
	Fn2323(m, f)
	a = m.M
l:
	if c == 0 {
		t = r
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto m
	}
	Fn2323(m, c)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = l2
	n = i
	goto f
w:
	Z = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if Z == 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if aY != 0 {
		c = 0
		goto d
	}
z:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, y, a0, 16896653)
	a = m.M
	c = aZ
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	a1 = Fn2373(m, j)
	a = m.M
	if a1 != 0 {
		goto A
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[6]))
	a6 = Fn4459(m, y, a5, 16904163, s)
	a = m.M
	z = a4
B:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		c = z
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		c = z
		goto d
	}
	Fn2323(m, j)
	a = m.M
	c = z
	goto d
A:
	a7 = Fn910(m, y, j, r, r)
	a = m.M
	z = a7
	goto B
s:
	A = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = a8 + 88
	B = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = A
	C = 0
	a9 = m.G0
	u = a9 - 16
	m.G0 = u
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == C {
		goto C
	}
	k = Fn2348(m, d, 16891558)
	a = m.M
	if k != 0 {
		goto D
	}
	e = 0
e:
	m.G0 = u + 16
	if B == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	an = J + 88
	l = *(*int32)(unsafe.Add(a, uint32(an)))
	if l != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = B
n:
	if e == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto h
	}
	Fn2323(m, e)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		n = A
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		n = A
		goto f
	}
	Fn2323(m, d)
	a = m.M
	n = A
	goto f
C:
	ak = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if ak == 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if ba != 0 {
		e = 0
		goto e
	}
F:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4466(m, D, bc, 16896653)
	a = m.M
	e = bb
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C
	bd = Fn2373(m, k)
	a = m.M
	if bd != 0 {
		goto G
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	bi = Fn4459(m, D, bh, 16904163, u)
	a = m.M
	E = bg
H:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		e = E
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		e = E
		goto e
	}
	Fn2323(m, k)
	a = m.M
	e = E
	goto e
G:
	bj = Fn910(m, D, k, C, C)
	a = m.M
	E = bj
	goto H
a:
	goto n
E:
	bk = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bk == 0 {
		goto I
	}
	K = J + 88
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	Fn1187(m, l, B)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = l
	if F == ao {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	if aq != 0 {
		goto a
	}
	Fn2323(m, F)
	a = m.M
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(J+88))) = B
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto a
	}
	Fn2323(m, l)
	a = m.M
	goto a
}
func Fn6560(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) float64 {
	a := m.M
	var Y, g, e, C, q, Z, D, E, F, b, G, H, I, J, r, K int32
	var h, L, N, i, O, P, Q int32
	var aa, ab, j, ac, ad, ae, af, ag, R, k, s, S, T, ah, l, t float64
	var ai, aj, n, u, ak, v, w, f, x, al, o, y, am, U, p, z float64
	var A, V, c, W, B, X, an, d float64
	_ = aa
	Y = m.G0
	g = Y - 16
	m.G0 = g
	if base.F64_ne(base.F64_abs(l2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	d = l2
a:
	m.G0 = g + 16
	return d
d:
	if l3 != 0 {
		d = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	if !(2 <= l0) {
		d = l2
		goto a
	}
	if base.F64_ne(l2, float64(0)) == 0 {
		d = l2
		goto a
	}
	e = g + 12
	C = 2047
	q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l2))>>52)) & C
	if q == C {
		goto b
	}
	if q != 0 {
		goto e
	}
	if base.F64_ne(l2, float64(0)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1024 < D {
		goto g
	}
	E = 3
	F = l0 & E
	if uint32(l0+-1) < uint32(E) {
		K = 0
		goto h
	}
	b = l1
	G = 0
i:
	ab = *(*float64)(unsafe.Add(a, uint32(b)))
	j = float64(4.49423283715579e+307)
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_mul(ab, j)
	H = b + 8
	ac = *(*float64)(unsafe.Add(a, uint32(H)))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_mul(ac, j)
	I = b + 16
	ad = *(*float64)(unsafe.Add(a, uint32(I)))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_mul(ad, j)
	J = b + 24
	ae = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_mul(ae, j)
	r = G + 4
	if l0&2147483644 != r {
		b = b + 32
		G = r
		goto i
	}
	if F == 0 {
		goto j
	}
	K = r
h:
	h = l1 + K<<3
	L = F
k:
	af = *(*float64)(unsafe.Add(a, uint32(h)))
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_mul(af, float64(4.49423283715579e+307))
	N = L + -1
	if N != 0 {
		h = h + 8
		L = N
		goto k
	}
j:
	ag = Fn6560(m, l0, l1, base.F64_mul(l2, float64(4.49423283715579e+307)), 0)
	a = m.M
	d = base.F64_mul(ag, float64(2.2250738585072014e-308))
	goto a
b:
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(e))) = q + -1022
	goto b
f:
	aa = Fn9435(m, base.F64_mul(l2, float64(1.8446744073709552e+19)), e)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + -64
	goto c
g:
	R = float64(1)
	k = Fn9450(m, R, 0-D)
	a = m.M
	i = l1
	O = l0 & 2147483646
	s = R
	S = float64(0)
	T = float64(0)
l:
	ah = *(*float64)(unsafe.Add(a, uint32(i)))
	l = base.F64_mul(k, ah)
	t = base.F64_mul(l, l)
	ai = Fn9433(m, l, l, base.F64_neg(t))
	a = m.M
	aj = *(*float64)(unsafe.Add(a, uint32(i+8)))
	n = base.F64_mul(k, aj)
	u = base.F64_mul(n, n)
	ak = Fn9433(m, n, n, base.F64_neg(u))
	a = m.M
	v = base.F64_add(base.F64_add(T, ai), ak)
	w = base.F64_add(s, t)
	f = base.F64_add(w, u)
	x = base.F64_add(base.F64_add(S, base.F64_add(t, base.F64_sub(s, w))), base.F64_add(u, base.F64_sub(w, f)))
	P = i + 16
	Q = O + -2
	if Q != 0 {
		i = P
		O = Q
		s = f
		S = x
		T = v
		goto l
	}
	if l0&1 != 0 {
		goto m
	}
	p = f
	z = x
	A = v
n:
	V = float64(-1)
	c = base.F64_sqrt(base.F64_add(base.F64_add(p, V), base.F64_add(A, z)))
	W = base.F64_neg(c)
	B = base.F64_mul(c, W)
	X = base.F64_add(p, B)
	an = Fn9433(m, W, c, base.F64_neg(B))
	a = m.M
	d = base.F64_div(base.F64_add(c, base.F64_div(base.F64_add(base.F64_add(X, V), base.F64_add(base.F64_add(A, an), base.F64_add(z, base.F64_add(B, base.F64_sub(p, X))))), base.F64_add(c, c))), k)
	goto a
m:
	al = *(*float64)(unsafe.Add(a, uint32(P)))
	o = base.F64_mul(k, al)
	y = base.F64_mul(o, o)
	am = Fn9433(m, o, o, base.F64_neg(y))
	a = m.M
	U = base.F64_add(f, y)
	p = U
	z = base.F64_add(x, base.F64_add(y, base.F64_sub(f, U)))
	A = base.F64_add(v, am)
	goto n
}
func Fn6578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, l, U, n, g, v, w, h, o, p, V, x, W, y, X, z int32
	var A, q, Y, B, Z, C, aa, D, j, ab, E, ac, F, ad, G, r int32
	var ae, H, af, I, ag, J, K, s, ah, ai, L, aj, N, b, O, c int32
	var ak, P, d, al, Q, e, am, R, k, t, an, S, f, i, u float64
	T = m.G0
	l = T - 16
	m.G0 = l
	if l3 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	n = U + l2
e:
	g = 0
	v = 2
	w = Fn4625(m, l1, l2, g, l3, 19868528, v, v, g, g, l)
	a = m.M
	if w == g {
		c = g
		goto a
	}
	h = w
	o = n + -2
j:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if V != 19603868 {
		goto k
	}
	ak = *(*float64)(unsafe.Add(a, uint32(p+8)))
	d = ak
f:
	A = 4
	q = *(*int32)(unsafe.Add(a, uint32(h+A)))
	Y = *(*int32)(unsafe.Add(a, uint32(q+A)))
	if Y != 19603868 {
		goto l
	}
	al = *(*float64)(unsafe.Add(a, uint32(q+8)))
	e = al
g:
	if o != 0 {
		goto m
	}
	f = float64(1e-09)
	i = float64(0)
c:
	if base.F64_lt(f, float64(0)) != 0 {
		goto d
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(d, e) != 0 {
		goto n
	}
	b = 1
b:
	if b != 0 {
		goto o
	}
	O = 19571624
p:
	c = O
a:
	m.G0 = l + 16
	return c
i:
	if l1 == 0 {
		n = l2
		goto e
	}
	if l2 == 2 {
		h = l1
		o = 0
		goto j
	}
	n = l2
	goto e
k:
	P = Fn1450(m, p)
	a = m.M
	if base.F64_ne(P, float64(-1)) != 0 {
		d = P
		goto f
	}
	x = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if y == x {
		z = x
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = X
q:
	if z == 0 {
		d = float64(-1)
		goto f
	}
	c = 0
	goto a
l:
	Q = Fn1450(m, q)
	a = m.M
	if base.F64_ne(Q, float64(-1)) != 0 {
		e = Q
		goto g
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if C == B {
		D = B
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = aa
r:
	if D == 0 {
		e = float64(-1)
		goto g
	}
	c = 0
	goto a
d:
	s = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ah, 16884679)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if L == s {
		N = s
		goto s
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = aj
s:
	if N != 0 {
		c = s
		goto a
	}
	b = -1
	goto b
m:
	j = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if j != 0 {
		goto t
	}
	t = float64(1e-09)
u:
	r = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ae = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if ae != 19603868 {
		goto v
	}
	an = *(*float64)(unsafe.Add(a, uint32(r+8)))
	f = t
	i = an
	goto c
t:
	ab = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ab != 19603868 {
		goto w
	}
	am = *(*float64)(unsafe.Add(a, uint32(j+8)))
	k = am
h:
	if o == 1 {
		f = k
		i = float64(0)
		goto c
	}
	t = k
	goto u
w:
	R = Fn1450(m, j)
	a = m.M
	if base.F64_ne(R, float64(-1)) != 0 {
		k = R
		goto h
	}
	E = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if F == E {
		G = E
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ad
x:
	if G == 0 {
		k = float64(-1)
		goto h
	}
	c = 0
	goto a
v:
	S = Fn1450(m, r)
	a = m.M
	if base.F64_ne(S, float64(-1)) != 0 {
		f = t
		i = S
		goto c
	}
	H = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if I == H {
		J = H
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ag
y:
	if J == 0 {
		goto d
	}
	c = 0
	goto a
n:
	K = 0
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		b = K
		goto b
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		b = K
		goto b
	}
	u = base.F64_abs(base.F64_sub(e, d))
	if base.F64_le(u, base.F64_abs(base.F64_mul(e, f))) != 0 {
		b = 1
		goto b
	}
	if base.F64_le(u, base.F64_abs(base.F64_mul(d, f))) != 0 {
		b = 1
		goto b
	}
	b = base.F64_le(u, i)
	goto b
o:
	O = 19571608
	goto p
}
func Fn6617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, b, i, ab, aW, n, ac, ad, aX, L, aY, ae, aZ, af, a0, ag int32
	var ah, a1, ai, C, aj, ak, a2, N, al, am, D, v, E, an, O, ao int32
	var ap, F, w, G, P, a3, aq, H, ar, a4, I, Q, a5, a6, J, a7 int32
	var as, o, at, au int32
	var a8, a9, R, av, aw, ax, ay, S, az, T, aA, ba, bb int64
	var bc, bd, be, d, c, aB, aC, aD, aE, g, aF, p, q, r, j, aG float64
	var aH, k, l, U, aI, aJ, aK, aL, x, V, aM, y, W, aN, K, bf float64
	var bg, bh, bi, z, bj, X, f, aO, bk, h, bl, s, bm, bn, bo, A float64
	var bp, Y, e, t, u, bq, aP, br, aQ, aR, bs, B, aS, aT, aU, bt float64
	var bu, Z, aa float64
	_ = a2
	aV = m.G0
	b = aV - 32
	m.G0 = b
	i = b + 16
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ab == 19579228 {
		goto n
	}
	aW = Fn2866(m, ab, 19579228)
	a = m.M
	if aW == 0 {
		goto o
	}
n:
	a8 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(i))) = a9
c:
	d = *(*float64)(unsafe.Add(a, uint32(b)+24))
	c = *(*float64)(unsafe.Add(a, uint32(b)+16))
	L = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if ae == L {
		af = L
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = aZ
p:
	if af != 0 {
		au = L
		goto q
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto r
	}
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto s
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = a0
	aB = base.F64_copysign(float64(1), c)
	if base.F64_eq(c, float64(0)) != 0 {
		goto t
	}
	if base.F64_eq(aB, float64(1)) != 0 {
		goto u
	}
	ag = 1
v:
	C = ag
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto w
	}
	aD = base.F64_copysign(float64(1), d)
	if base.F64_eq(d, float64(0)) != 0 {
		goto x
	}
	if base.F64_eq(aD, float64(1)) != 0 {
		goto y
	}
	aj = 1
z:
	H = aj
e:
	ar = C*112 + 17550352 + H<<4
	bt = *(*float64)(unsafe.Add(a, uint32(ar)+8))
	bu = *(*float64)(unsafe.Add(a, uint32(ar)))
	Z = bt
	aa = bu
A:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*float64)(unsafe.Add(a, uint32(b))) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = Z
	a4 = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28])))
	if Q == a4 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[28]))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29]))) = a6 + -1
	o = Q
h:
	Fn2386(m, o)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o+16))) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(o+8))) = bb
	at = o
C:
	au = at
q:
	m.G0 = b + 32
	return au
o:
	n = Fn1056(m, l1)
	a = m.M
	if n == 0 {
		goto D
	}
	bc = *(*float64)(unsafe.Add(a, uint32(n+16)))
	bd = *(*float64)(unsafe.Add(a, uint32(n+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto i
	}
	Fn2323(m, n)
	a = m.M
i:
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bc
	*(*float64)(unsafe.Add(a, uint32(i))) = bd
	goto c
D:
	aX = Fn4469(m)
	a = m.M
	if aX != 0 {
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(i))) = -4616189618054758400
		goto c
	}
	be = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(i))) = be
	goto c
x:
	if base.F64_eq(aD, float64(1)) != 0 {
		goto E
	}
	aq = 2
F:
	H = aq
	goto e
s:
	g = base.F64_abs(d)
	if base.F64_gt(base.F64_abs(c), float64(4.4942328371557893e+307)) != 0 {
		goto G
	}
	if base.F64_gt(g, float64(4.4942328371557893e+307)) == 0 {
		goto H
	}
G:
	aF = float64(0.5)
	p = base.F64_abs(base.F64_mul(c, aF))
	q = base.F64_abs(base.F64_mul(d, aF))
	a2 = base.B2i32(uint64(base.I64_reinterpret_f64(p)) < uint64(base.I64_reinterpret_f64(q)))
	if uint64(base.I64_reinterpret_f64(p)) < uint64(base.I64_reinterpret_f64(q)) {
		goto I
	}
	r = q
J:
	R = base.I64_reinterpret_f64(r)
	av = int64(uint64(R) >> 52)
	if av == 2047 {
		aN = r
		goto j
	}
	if uint64(base.I64_reinterpret_f64(p)) < uint64(base.I64_reinterpret_f64(q)) {
		goto K
	}
	j = p
L:
	if base.B2i32(R == 0) == 0 {
		goto M
	}
	K = j
f:
	bf = Fn9440(m, K)
	a = m.M
	if base.F64_eq(c, c)&base.F64_eq(g, g) != 0 {
		goto N
	}
	f = base.F64_add(g, c)
a:
	aT = base.F64_copysign(base.F64_add(bf, float64(1.3862943611198906)), base.F64_neg(d))
	aU = f
O:
	a3 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = a3
	Z = aT
	aa = aU
	goto A
r:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = a1
	if base.F64_eq(c, c) != 0 {
		goto P
	}
	C = 6
	goto d
t:
	if base.F64_eq(aB, float64(1)) != 0 {
		goto Q
	}
	ah = 2
R:
	C = ah
	goto d
u:
	ag = 4
	goto v
Q:
	ah = 3
	goto R
P:
	aC = float64(1)
	if base.F64_eq(base.F64_copysign(aC, c), aC) != 0 {
		goto S
	}
	ai = 0
T:
	C = ai
	goto d
S:
	ai = 5
	goto T
w:
	if base.F64_eq(d, d) != 0 {
		goto U
	}
	H = 6
	goto e
y:
	aj = 4
	goto z
U:
	aE = float64(1)
	if base.F64_eq(base.F64_copysign(aE, d), aE) != 0 {
		goto V
	}
	ak = 0
W:
	H = ak
	goto e
V:
	ak = 5
	goto W
H:
	an = b + 16
	aO = float64(1)
	Fn6618(m, an, base.F64_sub(aO, c), base.F64_neg(d))
	a = m.M
	bk = *(*float64)(unsafe.Add(a, uint32(b)+24))
	h = *(*float64)(unsafe.Add(a, uint32(b)+16))
	Fn6618(m, an, base.F64_add(c, aO), d)
	a = m.M
	bl = *(*float64)(unsafe.Add(a, uint32(b)+24))
	s = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_eq(s, s)&base.F64_eq(h, h) != 0 {
		goto X
	}
	e = base.F64_add(h, s)
b:
	t = base.F64_sub(base.F64_mul(s, bk), base.F64_mul(bl, h))
	u = base.F64_abs(t)
	aA = base.I64_reinterpret_f64(t)
	P = base.I32_wrap_i64(int64(uint64(aA)>>52)) & 2047
	if uint32(P) < 1049 {
		goto Y
	}
	bq = Fn9440(m, u)
	a = m.M
	B = base.F64_add(bq, float64(0.6931471805599453))
g:
	if aA < 0 {
		goto Z
	}
	aS = B
aa:
	aT = aS
	aU = base.F64_add(e, e)
	goto O
j:
	K = aN
	goto f
I:
	r = p
	goto J
K:
	j = q
	goto L
M:
	aw = base.I64_reinterpret_f64(j)
	ax = int64(uint64(aw) >> 52)
	if ax == 2047 {
		K = j
		goto f
	}
	if !(base.I32_wrap_i64(ax)-base.I32_wrap_i64(av) < 65) {
		K = base.F64_add(p, q)
		goto f
	}
	if uint64(aw) < 6908521828386340864 {
		goto ab
	}
	aG = float64(1.90109156629516e-211)
	k = base.F64_mul(r, aG)
	l = base.F64_mul(j, aG)
	U = float64(5.260135901548374e+210)
k:
	aI = base.F64_mul(l, l)
	aJ = base.F64_mul(k, k)
	aK = float64(1.34217729e+08)
	aL = base.F64_mul(k, aK)
	x = base.F64_add(aL, base.F64_sub(k, aL))
	V = base.F64_sub(k, x)
	aM = base.F64_mul(l, aK)
	y = base.F64_add(aM, base.F64_sub(l, aM))
	W = base.F64_sub(l, y)
	aN = base.F64_mul(U, base.F64_sqrt(base.F64_add(aI, base.F64_add(aJ, base.F64_add(base.F64_add(base.F64_mul(V, V), base.F64_add(base.F64_mul(base.F64_add(x, x), V), base.F64_sub(base.F64_mul(x, x), aJ))), base.F64_add(base.F64_mul(W, W), base.F64_add(base.F64_mul(base.F64_add(y, y), W), base.F64_sub(base.F64_mul(y, y), aI))))))))
	goto j
ab:
	if 2580562586483294207 < uint64(R) {
		k = r
		l = j
		U = float64(1)
		goto k
	}
	aH = float64(5.260135901548374e+210)
	k = base.F64_mul(r, aH)
	l = base.F64_mul(j, aH)
	U = float64(1.90109156629516e-211)
	goto k
N:
	ay = base.I64_reinterpret_f64(c)
	N = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	al = base.I32_wrap_i64(ay)
	if N+-1072693248|al == 0 {
		bg = Fn9411(m, g)
		a = m.M
		f = bg
		goto a
	}
	am = int32(uint32(N)>>30) & 2
	S = base.I64_reinterpret_f64(g)
	D = am | base.I32_wrap_i64(int64(uint64(S)>>63))
	v = base.I32_wrap_i64(int64(uint64(S)>>32)) & 2147483647
	if v|base.I32_wrap_i64(S) != 0 {
		goto ac
	}
	switch D {
	default:
		X = g
	case 2:
		goto ad
	case 3:
		goto ae
	}
l:
	f = X
	goto a
af:
	bj = *(*float64)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[85])))
	X = bj
	goto l
ag:
	if v == 2146435072 {
		goto ah
	}
	if uint32(v) <= uint32(E+67108864) {
		goto ai
	}
ah:
	f = base.F64_copysign(float64(1.5707963267948966), g)
	goto a
ae:
	f = float64(-3.141592653589793)
	goto a
ad:
	f = float64(3.141592653589793)
	goto a
ac:
	E = N & 2147483647
	if E|al == 0 {
		f = base.F64_copysign(float64(1.5707963267948966), g)
		goto a
	}
	if E != 2146435072 {
		goto ag
	}
	if v != 2146435072 {
		goto af
	}
	bh = *(*float64)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[86])))
	f = bh
	goto a
ai:
	if am == 0 {
		goto aj
	}
	if uint32(v+67108864) < uint32(E) {
		z = float64(0)
		goto ak
	}
aj:
	bi = Fn9411(m, base.F64_abs(base.F64_div(g, c)))
	a = m.M
	z = bi
ak:
	switch D {
	default:
		X = z
		goto l
	case 1:
		goto al
	case 2:
		goto am
	case 3:
	}
	f = base.F64_add(base.F64_add(z, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
am:
	f = base.F64_sub(float64(3.141592653589793), base.F64_add(z, float64(-1.2246467991473532e-16)))
	goto a
al:
	f = base.F64_neg(z)
	goto a
X:
	az = base.I64_reinterpret_f64(s)
	O = base.I32_wrap_i64(int64(uint64(az) >> 32))
	ao = base.I32_wrap_i64(az)
	if O+-1072693248|ao == 0 {
		bm = Fn9411(m, h)
		a = m.M
		e = bm
		goto b
	}
	ap = int32(uint32(O)>>30) & 2
	T = base.I64_reinterpret_f64(h)
	F = ap | base.I32_wrap_i64(int64(uint64(T)>>63))
	w = base.I32_wrap_i64(int64(uint64(T)>>32)) & 2147483647
	if w|base.I32_wrap_i64(T) != 0 {
		goto an
	}
	switch F {
	default:
		Y = h
	case 2:
		goto ao
	case 3:
		goto ap
	}
m:
	e = Y
	goto b
aq:
	bp = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[85])))
	Y = bp
	goto m
ar:
	if w == 2146435072 {
		goto as
	}
	if uint32(w) <= uint32(G+67108864) {
		goto at
	}
as:
	e = base.F64_copysign(float64(1.5707963267948966), h)
	goto b
ap:
	e = float64(-3.141592653589793)
	goto b
ao:
	e = float64(3.141592653589793)
	goto b
an:
	G = O & 2147483647
	if G|ao == 0 {
		e = base.F64_copysign(float64(1.5707963267948966), h)
		goto b
	}
	if G != 2146435072 {
		goto ar
	}
	if w != 2146435072 {
		goto aq
	}
	bn = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[86])))
	e = bn
	goto b
at:
	if ap == 0 {
		goto au
	}
	if uint32(w+67108864) < uint32(G) {
		A = float64(0)
		goto av
	}
au:
	bo = Fn9411(m, base.F64_abs(base.F64_div(h, s)))
	a = m.M
	A = bo
av:
	switch F {
	default:
		Y = A
		goto m
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
	}
	e = base.F64_add(base.F64_add(A, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
ax:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(A, float64(-1.2246467991473532e-16)))
	goto b
aw:
	e = base.F64_neg(A)
	goto b
Y:
	if !(uint32(P) < 1024) {
		aP = float64(1)
		br = Fn9440(m, base.F64_add(base.F64_add(u, u), base.F64_div(aP, base.F64_add(u, base.F64_sqrt(base.F64_add(base.F64_mul(t, t), aP))))))
		a = m.M
		B = br
		goto g
	}
	if uint32(P) < 997 {
		B = u
		goto g
	}
	aQ = base.F64_mul(t, t)
	aR = float64(1)
	bs = Fn9442(m, base.F64_add(u, base.F64_div(aQ, base.F64_add(base.F64_sqrt(base.F64_add(aQ, aR)), aR))))
	a = m.M
	B = bs
	goto g
Z:
	aS = base.F64_neg(B)
	goto aa
E:
	aq = 3
	goto F
B:
	J = Fn2589(m, 24)
	a = m.M
	if J == 0 {
		a7 = Fn4493(m)
		a = m.M
		at = a7
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 19579228
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < as {
		o = J
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = as + 1
	o = J
	goto h
}
func Fn6619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aT, c, h, aa, aU, l, ab, ac, aV, K, aW, ad, aX, ae, aY, af int32
	var ag, aZ, ah, B, ai, aj, a0, L, ak, al, C, u, D, am, N, an int32
	var ao, E, v, F, O, a1, ap, G, aq, a2, H, P, a3, a4, I, a5 int32
	var ar, n, as, at int32
	var a6, a7, Q, au, av, aw, ax, R, ay, S, az, a8, a9 int64
	var ba, bb, bc, b, d, aA, aB, aC, aD, aE, o, p, q, i, aF, aG float64
	var j, k, T, aH, aI, aJ, aK, w, U, aL, x, V, aM, J, bd, be float64
	var bf, bg, y, bh, W, f, bi, g, bj, r, bk, bl, bm, z, bn, X float64
	var e, s, t, bo, aN, bp, aO, aP, bq, A, aQ, aR, aS, br, bs, Y float64
	var Z float64
	_ = a0
	aT = m.G0
	c = aT - 32
	m.G0 = c
	h = c + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa == 19579228 {
		goto n
	}
	aU = Fn2866(m, aa, 19579228)
	a = m.M
	if aU == 0 {
		goto o
	}
n:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(h))) = a7
c:
	b = *(*float64)(unsafe.Add(a, uint32(c)+24))
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	K = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if ad == K {
		ae = K
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = aX
p:
	if ae != 0 {
		at = K
		goto q
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto r
	}
	if uint64(base.I64_reinterpret_f64(b)<<1) < 18437736874454810624 {
		goto s
	}
	aY = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = aY
	aA = base.F64_copysign(float64(1), d)
	if base.F64_eq(d, float64(0)) != 0 {
		goto t
	}
	if base.F64_eq(aA, float64(1)) != 0 {
		goto u
	}
	af = 1
v:
	B = af
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto w
	}
	aC = base.F64_copysign(float64(1), b)
	if base.F64_eq(b, float64(0)) != 0 {
		goto x
	}
	if base.F64_eq(aC, float64(1)) != 0 {
		goto y
	}
	ai = 1
z:
	G = ai
e:
	aq = B*112 + 17551920 + G<<4
	br = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	bs = *(*float64)(unsafe.Add(a, uint32(aq)))
	Y = br
	Z = bs
A:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = Z
	*(*float64)(unsafe.Add(a, uint32(c))) = Z
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = Y
	a2 = 0
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	P = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	if P == a2 {
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28]))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[29]))) = a4 + -1
	n = P
h:
	Fn2386(m, n)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n+16))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(n+8))) = a9
	as = n
C:
	at = as
q:
	m.G0 = c + 32
	return at
o:
	l = Fn1056(m, l1)
	a = m.M
	if l == 0 {
		goto D
	}
	ba = *(*float64)(unsafe.Add(a, uint32(l+16)))
	bb = *(*float64)(unsafe.Add(a, uint32(l+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto i
	}
	Fn2323(m, l)
	a = m.M
i:
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ba
	*(*float64)(unsafe.Add(a, uint32(h))) = bb
	goto c
D:
	aV = Fn4469(m)
	a = m.M
	if aV != 0 {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(h))) = -4616189618054758400
		goto c
	}
	bc = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(h))) = bc
	goto c
x:
	if base.F64_eq(aC, float64(1)) != 0 {
		goto E
	}
	ap = 2
F:
	G = ap
	goto e
s:
	if base.F64_gt(base.F64_abs(d), float64(4.4942328371557893e+307)) != 0 {
		goto G
	}
	if base.F64_gt(base.F64_abs(b), float64(4.4942328371557893e+307)) == 0 {
		goto H
	}
G:
	aE = float64(0.5)
	o = base.F64_abs(base.F64_mul(d, aE))
	p = base.F64_abs(base.F64_mul(b, aE))
	a0 = base.B2i32(uint64(base.I64_reinterpret_f64(o)) < uint64(base.I64_reinterpret_f64(p)))
	if uint64(base.I64_reinterpret_f64(o)) < uint64(base.I64_reinterpret_f64(p)) {
		goto I
	}
	q = p
J:
	Q = base.I64_reinterpret_f64(q)
	au = int64(uint64(Q) >> 52)
	if au == 2047 {
		aM = q
		goto j
	}
	if uint64(base.I64_reinterpret_f64(o)) < uint64(base.I64_reinterpret_f64(p)) {
		goto K
	}
	i = o
L:
	if base.B2i32(Q == 0) == 0 {
		goto M
	}
	J = i
f:
	bd = Fn9440(m, J)
	a = m.M
	if base.F64_eq(d, d)&base.F64_eq(b, b) != 0 {
		goto N
	}
	f = base.F64_add(b, d)
a:
	aR = f
	aS = base.F64_add(bd, float64(1.3862943611198906))
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = a1
	Y = aR
	Z = aS
	goto A
r:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = aZ
	if base.F64_eq(d, d) != 0 {
		goto P
	}
	B = 6
	goto d
t:
	if base.F64_eq(aA, float64(1)) != 0 {
		goto Q
	}
	ag = 2
R:
	B = ag
	goto d
u:
	af = 4
	goto v
Q:
	ag = 3
	goto R
P:
	aB = float64(1)
	if base.F64_eq(base.F64_copysign(aB, d), aB) != 0 {
		goto S
	}
	ah = 0
T:
	B = ah
	goto d
S:
	ah = 5
	goto T
w:
	if base.F64_eq(b, b) != 0 {
		goto U
	}
	G = 6
	goto e
y:
	ai = 4
	goto z
U:
	aD = float64(1)
	if base.F64_eq(base.F64_copysign(aD, b), aD) != 0 {
		goto V
	}
	aj = 0
W:
	G = aj
	goto e
V:
	aj = 5
	goto W
H:
	am = c + 16
	Fn6618(m, am, base.F64_add(d, float64(-1)), b)
	a = m.M
	bi = *(*float64)(unsafe.Add(a, uint32(c)+16))
	g = *(*float64)(unsafe.Add(a, uint32(c)+24))
	Fn6618(m, am, base.F64_add(d, float64(1)), b)
	a = m.M
	bj = *(*float64)(unsafe.Add(a, uint32(c)+24))
	r = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(r, r)&base.F64_eq(g, g) != 0 {
		goto X
	}
	e = base.F64_add(g, r)
b:
	s = base.F64_add(base.F64_mul(bi, r), base.F64_mul(g, bj))
	t = base.F64_abs(s)
	az = base.I64_reinterpret_f64(s)
	O = base.I32_wrap_i64(int64(uint64(az)>>52)) & 2047
	if uint32(O) < 1049 {
		goto Y
	}
	bo = Fn9440(m, t)
	a = m.M
	A = base.F64_add(bo, float64(0.6931471805599453))
g:
	if az < 0 {
		goto Z
	}
	aQ = A
aa:
	aR = base.F64_add(e, e)
	aS = aQ
	goto O
j:
	J = aM
	goto f
I:
	q = o
	goto J
K:
	i = p
	goto L
M:
	av = base.I64_reinterpret_f64(i)
	aw = int64(uint64(av) >> 52)
	if aw == 2047 {
		J = i
		goto f
	}
	if !(base.I32_wrap_i64(aw)-base.I32_wrap_i64(au) < 65) {
		J = base.F64_add(o, p)
		goto f
	}
	if uint64(av) < 6908521828386340864 {
		goto ab
	}
	aF = float64(1.90109156629516e-211)
	j = base.F64_mul(q, aF)
	k = base.F64_mul(i, aF)
	T = float64(5.260135901548374e+210)
k:
	aH = base.F64_mul(k, k)
	aI = base.F64_mul(j, j)
	aJ = float64(1.34217729e+08)
	aK = base.F64_mul(j, aJ)
	w = base.F64_add(aK, base.F64_sub(j, aK))
	U = base.F64_sub(j, w)
	aL = base.F64_mul(k, aJ)
	x = base.F64_add(aL, base.F64_sub(k, aL))
	V = base.F64_sub(k, x)
	aM = base.F64_mul(T, base.F64_sqrt(base.F64_add(aH, base.F64_add(aI, base.F64_add(base.F64_add(base.F64_mul(U, U), base.F64_add(base.F64_mul(base.F64_add(w, w), U), base.F64_sub(base.F64_mul(w, w), aI))), base.F64_add(base.F64_mul(V, V), base.F64_add(base.F64_mul(base.F64_add(x, x), V), base.F64_sub(base.F64_mul(x, x), aH))))))))
	goto j
ab:
	if 2580562586483294207 < uint64(Q) {
		j = q
		k = i
		T = float64(1)
		goto k
	}
	aG = float64(5.260135901548374e+210)
	j = base.F64_mul(q, aG)
	k = base.F64_mul(i, aG)
	T = float64(1.90109156629516e-211)
	goto k
N:
	ax = base.I64_reinterpret_f64(d)
	L = base.I32_wrap_i64(int64(uint64(ax) >> 32))
	ak = base.I32_wrap_i64(ax)
	if L+-1072693248|ak == 0 {
		be = Fn9411(m, b)
		a = m.M
		f = be
		goto a
	}
	al = int32(uint32(L)>>30) & 2
	R = base.I64_reinterpret_f64(b)
	C = al | base.I32_wrap_i64(int64(uint64(R)>>63))
	u = base.I32_wrap_i64(int64(uint64(R)>>32)) & 2147483647
	if u|base.I32_wrap_i64(R) != 0 {
		goto ac
	}
	switch C {
	default:
		W = b
	case 2:
		goto ad
	case 3:
		goto ae
	}
l:
	f = W
	goto a
af:
	bh = *(*float64)(unsafe.Add(a, uint32(C<<3)+uint32(_consts[85])))
	W = bh
	goto l
ag:
	if u == 2146435072 {
		goto ah
	}
	if uint32(u) <= uint32(D+67108864) {
		goto ai
	}
ah:
	f = base.F64_copysign(float64(1.5707963267948966), b)
	goto a
ae:
	f = float64(-3.141592653589793)
	goto a
ad:
	f = float64(3.141592653589793)
	goto a
ac:
	D = L & 2147483647
	if D|ak == 0 {
		f = base.F64_copysign(float64(1.5707963267948966), b)
		goto a
	}
	if D != 2146435072 {
		goto ag
	}
	if u != 2146435072 {
		goto af
	}
	bf = *(*float64)(unsafe.Add(a, uint32(C<<3)+uint32(_consts[86])))
	f = bf
	goto a
ai:
	if al == 0 {
		goto aj
	}
	if uint32(u+67108864) < uint32(D) {
		y = float64(0)
		goto ak
	}
aj:
	bg = Fn9411(m, base.F64_abs(base.F64_div(b, d)))
	a = m.M
	y = bg
ak:
	switch C {
	default:
		W = y
		goto l
	case 1:
		goto al
	case 2:
		goto am
	case 3:
	}
	f = base.F64_add(base.F64_add(y, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
am:
	f = base.F64_sub(float64(3.141592653589793), base.F64_add(y, float64(-1.2246467991473532e-16)))
	goto a
al:
	f = base.F64_neg(y)
	goto a
X:
	ay = base.I64_reinterpret_f64(r)
	N = base.I32_wrap_i64(int64(uint64(ay) >> 32))
	an = base.I32_wrap_i64(ay)
	if N+-1072693248|an == 0 {
		bk = Fn9411(m, g)
		a = m.M
		e = bk
		goto b
	}
	ao = int32(uint32(N)>>30) & 2
	S = base.I64_reinterpret_f64(g)
	E = ao | base.I32_wrap_i64(int64(uint64(S)>>63))
	v = base.I32_wrap_i64(int64(uint64(S)>>32)) & 2147483647
	if v|base.I32_wrap_i64(S) != 0 {
		goto an
	}
	switch E {
	default:
		X = g
	case 2:
		goto ao
	case 3:
		goto ap
	}
m:
	e = X
	goto b
aq:
	bn = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[85])))
	X = bn
	goto m
ar:
	if v == 2146435072 {
		goto as
	}
	if uint32(v) <= uint32(F+67108864) {
		goto at
	}
as:
	e = base.F64_copysign(float64(1.5707963267948966), g)
	goto b
ap:
	e = float64(-3.141592653589793)
	goto b
ao:
	e = float64(3.141592653589793)
	goto b
an:
	F = N & 2147483647
	if F|an == 0 {
		e = base.F64_copysign(float64(1.5707963267948966), g)
		goto b
	}
	if F != 2146435072 {
		goto ar
	}
	if v != 2146435072 {
		goto aq
	}
	bl = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[86])))
	e = bl
	goto b
at:
	if ao == 0 {
		goto au
	}
	if uint32(v+67108864) < uint32(F) {
		z = float64(0)
		goto av
	}
au:
	bm = Fn9411(m, base.F64_abs(base.F64_div(g, r)))
	a = m.M
	z = bm
av:
	switch E {
	default:
		X = z
		goto m
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
	}
	e = base.F64_add(base.F64_add(z, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
ax:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(z, float64(-1.2246467991473532e-16)))
	goto b
aw:
	e = base.F64_neg(z)
	goto b
Y:
	if !(uint32(O) < 1024) {
		aN = float64(1)
		bp = Fn9440(m, base.F64_add(base.F64_add(t, t), base.F64_div(aN, base.F64_add(t, base.F64_sqrt(base.F64_add(base.F64_mul(s, s), aN))))))
		a = m.M
		A = bp
		goto g
	}
	if uint32(O) < 997 {
		A = t
		goto g
	}
	aO = base.F64_mul(s, s)
	aP = float64(1)
	bq = Fn9442(m, base.F64_add(t, base.F64_div(aO, base.F64_add(base.F64_sqrt(base.F64_add(aO, aP)), aP))))
	a = m.M
	A = bq
	goto g
Z:
	aQ = base.F64_neg(A)
	goto aa
E:
	ap = 3
	goto F
B:
	I = Fn2589(m, 24)
	a = m.M
	if I == 0 {
		a5 = Fn4493(m)
		a = m.M
		as = a5
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 19579228
	ar = *(*int32)(unsafe.Add(a, _consts[30]))
	if 1073741823 < ar {
		n = I
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = ar + 1
	n = I
	goto h
}
func Fn6951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ad, w, d, x, ae, y, z, A, B, g, r, af, ag, ah, h, s int32
	var C, D, ai, aj, t, i, l, E, F, G, u, n, c, ak, j, e int32
	var al, am, an, H, ao, ap, I, J, f, K, L, N, v, O, P, Q int32
	var R, S, T, U, V, k, aq, W, X, Y, o, Z, aa, ab, ac, p int32
	var q, b int32
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ad != l0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = w & -2
	if d != 19619644 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = x&-2 | base.B2i32(ae == 19608672)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	z = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < z {
		b = y
		goto a
	}
	A = 0
	B = z + -1
	*(*int32)(unsafe.Add(a, _consts[59])) = B
	if B != 0 {
		b = A
		goto a
	}
	p = A
	q = 19619644
c:
	Fn2323(m, q)
	a = m.M
	b = p
a:
	return b
e:
	n = -1
	c = Fn2349(m, l1, l4)
	a = m.M
	if c == 0 {
		b = n
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, _consts[87]))
	if j == 0 {
		goto n
	}
	e = Fn594(m, ak, 16903895)
	a = m.M
	if e != 0 {
		goto o
	}
	f = 0
p:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto f
	}
	Fn2323(m, j)
	a = m.M
f:
	if f != 0 {
		goto q
	}
n:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		b = n
		goto a
	}
	v = -1
	O = N + v
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O == 0 {
		p = v
		q = c
		goto c
	}
	b = v
	goto a
m:
	if w&1 == 0 {
		goto e
	}
	g = 2147483647
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&2 != 0 {
		goto r
	}
	Fn4503(m, 16937432, 1095)
	a = m.M
	i = -1
b:
	if !(0 <= i) {
		return -1
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		b = 0
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		b = E
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	u = 0
	if G == u {
		p = u
		q = l
		goto c
	}
	b = u
	goto a
r:
	if d != r {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+8)))
	h = Fn1703(m, d, 0, ah)
	a = m.M
	if h != 0 {
		goto t
	}
	i = -1
	goto b
d:
	i = t
	goto b
s:
	if r != 0 {
		goto u
	}
	ai = Fn1708(m, d, g, g, 0)
	a = m.M
	i = ai
	goto b
t:
	s = Fn1708(m, d, g, g, h)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		t = s
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		t = s
		goto d
	}
	Fn2323(m, h)
	a = m.M
	i = s
	goto b
u:
	aj = Fn1708(m, d, g, g, r)
	a = m.M
	t = aj
	goto d
q:
	if c == 19619644 {
		goto v
	}
	P = Fn547(m, c, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto g
	}
	Fn2323(m, f)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	if P != 0 {
		k = P
		goto i
	}
	b = n
	goto a
o:
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&2 == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	H = an
x:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ap = Fn3437(m, j, H, ao)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto j
	}
	Fn2323(m, e)
	a = m.M
j:
	f = ap
	goto p
w:
	H = e + 16
	goto x
i:
	aq = Fn2355(m, l1, l4, k)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto k
	}
	Fn2323(m, k)
	a = m.M
k:
	if aq < 0 {
		b = n
		goto a
	}
	Y = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == Y {
		b = Y
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		b = Z
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	ac = 0
	if ab != 0 {
		b = ac
		goto a
	}
	p = ac
	q = o
	goto c
v:
	U = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, _consts[59])) = V
	if V != 0 {
		goto l
	}
	Fn2323(m, 19619644)
	a = m.M
l:
	k = f
	goto i
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, be, bf, b, bg, bh, bi, i, bj, aa, ab, ac, ad, bk, z, A int32
	var ae, bl, j, af, ag, bm, ah, k, ai, aj, ak, bn, al, bo, am, l int32
	var an, ao, bp, n, ap, bq, o, br, B, bs, aq, ar, C, as, at, bt int32
	var D, bu, au, bv, bw, bx, by, p, av, bz, bA, bB, aw, E, q, F int32
	var G, ax, ay, az, H, aA, bC, aB, I, J, r, aC, bD, s, bE, K int32
	var bF, aD, aE, L, aF, aG, bG, N, bH, aH, bI, bJ, bK, bL, t, aI int32
	var bM, bN, bO, aJ, bP, bQ, aK, bR, c, bS, bT, bU, aL, bV, O, aM int32
	var aN, bW, f, bX, bY, u, aO, aP, v, bZ, b0, d, b1, aQ, aR, P int32
	var aS, w, aT, aU, Q, aV, R, aW, aX, aY, x, aZ, b2, a0, b3, S int32
	var a1, b4, T, U, e, a2, a3, a4, V, g, a5, W, a6, y, b5, a7 int32
	var X, h, a8, a9, ba, bb, b6, bc, Y, b7, bd int32
	var b8, b9 int64
	_, _, _, _, _, _, _, _ = by, bA, bL, bN, bV, bY, b1, b4
	if l2 == 2 {
		goto v
	}
	Z = 2
	be = Fn4626(m, 16786608, l2, Z, Z)
	a = m.M
	if be == 0 {
		return 0
	}
v:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn509(m, bf)
	a = m.M
	if b == 0 {
		goto w
	}
	if b != 0 {
		goto x
	}
	Fn4503(m, 16937622, 714)
	a = m.M
d:
	ah = -1
y:
	k = ah
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	if k != -1 {
		l = k
		goto g
	}
w:
	ak = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if al == ak {
		am = ak
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bo
z:
	if am == 0 {
		goto A
	}
	return 0
g:
	an = 4
	ao = l1 + an
	bp = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	ap = 19879096
	bq = m.G0
	o = bq - 16
	m.G0 = o
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if br&2 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+448)))
	if B == 0 {
		goto B
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if bs == ap {
		p = B
		goto i
	}
B:
	aq = *(*int32)(unsafe.Add(a, uint32(n+172)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	if ar < 2 {
		goto h
	}
	C = aq + 20
	as = ar + -1
C:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(at+85))))
	if bt&2 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(at+448)))
	if D == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D+44)))
	if bu == ap {
		p = D
		goto i
	}
j:
	au = as + -1
	if au != 0 {
		C = C + 4
		as = au
		goto C
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bv
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	by = Fn4454(m, bx, 16899538, o)
	a = m.M
	p = bw
i:
	m.G0 = o + 16
	av = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if av == 19619052 {
		goto k
	}
	bz = Fn2866(m, av, 19619052)
	a = m.M
	if bz != 0 {
		goto k
	}
	bA = Fn4492(m)
	a = m.M
	aw = 0
D:
	E = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	q = *(*int32)(unsafe.Add(a, uint32(aw+52)))
	if E == q {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if F != 0 {
		goto E
	}
	G = E
F:
	if G != q {
		goto G
	}
	J = 1
m:
	if J != 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aC = 19879096
	bD = m.G0
	s = bD - 16
	m.G0 = s
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if bE&2 == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(r+448)))
	if K == 0 {
		goto H
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K+44)))
	if bF == aC {
		t = K
		goto o
	}
H:
	aD = *(*int32)(unsafe.Add(a, uint32(r+172)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	if aE < 2 {
		goto n
	}
	L = aD + 20
	aF = aE + -1
I:
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aG+85))))
	if bG&2 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(aG+448)))
	if N == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N+44)))
	if bH == aC {
		t = N
		goto o
	}
p:
	aH = aF + -1
	if aH != 0 {
		L = L + 4
		aF = aH
		goto I
	}
n:
	bI = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[6]))
	bL = Fn4454(m, bK, 16899538, s)
	a = m.M
	t = bJ
o:
	m.G0 = s + 16
	aI = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if aI == 19619052 {
		goto q
	}
	bM = Fn2866(m, aI, 19619052)
	a = m.M
	if bM != 0 {
		goto q
	}
	bN = Fn4492(m)
	a = m.M
	aJ = 0
J:
	bP = *(*int32)(unsafe.Add(a, uint32(aJ+52)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bR = m.G0
	c = bR - 16
	m.G0 = c
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	if aK != 19619644 {
		goto K
	}
	aL = 16896318
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16982844
	*(*int32)(unsafe.Add(a, uint32(c))) = 16786608
	bV = Fn4454(m, bS, 16823403, c)
	a = m.M
	m.G0 = c + 16
	return 0
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg+87))))
	if bh&1 == 0 {
		bi = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, bi, 16928100)
		a = m.M
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(i)) {
		bj = *(*int32)(unsafe.Add(a, uint32(b+12)))
		k = bj * (1 - i&3)
		goto e
	}
	aa = 3
	ab = int32(uint32(i) >> (uint(aa) % 32))
	ac = i & aa
	ad = ab<<2 + b
	bk = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	z = bk
	A = ad + 4
	ae = ab + -1
M:
	if 3 < uint32(z) {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	j = bl | z<<30
	af = ae + -1
	if 0 < af {
		z = j
		A = A + -4
		ae = af
		goto M
	}
	if j < 0 {
		goto N
	}
	k = j * (1 - ac)
	goto e
a:
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, bm, 16800745)
	a = m.M
	goto d
N:
	if uint32(ac) < 2 {
		goto a
	}
	ag = -2147483648
	if j == ag {
		ah = ag
		goto y
	}
	goto a
A:
	l = -1
	goto g
k:
	bB = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aw = bB
	goto D
l:
	O = *(*int32)(unsafe.Add(a, uint32(ao)))
	aM = l0 + 20
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto O
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	u = bW
P:
	aO = 0
	aP = l0 + 20
	v = *(*int32)(unsafe.Add(a, uint32(aP)))
	if v == aO {
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(v+8)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aR = bZ
	P = v
	aS = b0
R:
	w = aS + 1
	if w <= aR {
		goto r
	}
	aT = 3
	if w < 9 {
		goto S
	}
	aU = 6
T:
	Q = w>>(uint(aT)%32) + w + aU
	if 536870911 < uint32(Q) {
		goto s
	}
	aV = 1
	if uint32(aV) < uint32(Q) {
		goto U
	}
	R = aV
V:
	aW = R << 2
	aX = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if aX == P+16 {
		goto W
	}
	aY = Fn2581(m, aX, aW)
	a = m.M
	if aY != 0 {
		S = aY
		goto b
	}
s:
	b4 = Fn4493(m)
	a = m.M
	T = -1
t:
	if T < 0 {
		bd = aO
		goto X
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = *(*int32)(unsafe.Add(a, uint32(U+4)))
	a2 = u + l
	a3 = 0
	if a3 < a2 {
		goto Y
	}
	a4 = a3
Z:
	if l < 0 {
		goto aa
	}
	V = l
ab:
	if V < u {
		goto ac
	}
	g = u
ad:
	if e <= g {
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U+12)))
	W = (e - g) & 3
	if W == 0 {
		X = e
		goto ae
	}
	a6 = W
	y = e<<2 + a5 + -4
af:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y+4))) = b5
	a7 = a6 + -1
	if a7 != 0 {
		a6 = a7
		y = y + -4
		goto af
	}
	X = e - W
ae:
	if 4294967292 < uint32(g-e) {
		goto u
	}
	h = X<<2 + a5 + -16
	a8 = X
ag:
	b8 = *(*int64)(unsafe.Add(a, uint32(h+8)))
	*(*int64)(unsafe.Add(a, uint32(h+12))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h+4))) = b9
	a9 = a8 + -4
	if g < a9 {
		h = h + -16
		a8 = a9
		goto ag
	}
u:
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ba {
		bc = e
		Y = U
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ba + 1
	bb = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b6 = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = b6
	Y = bb
ah:
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = bc + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(b7+g<<2))) = O
	bd = 19619644
X:
	return bd
c:
	J = I
	goto m
E:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if az < 1 {
		I = ay
		goto c
	}
	H = F + 16
	aA = az
ai:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if bC == q {
		goto aj
	}
	aB = aA + -1
	if aB == 0 {
		I = ay
		goto c
	}
	H = H + 4
	aA = aB
	goto ai
ak:
	I = base.B2i32(q == 19638760)
	goto c
G:
	ax = *(*int32)(unsafe.Add(a, uint32(G+128)))
	if ax != 0 {
		G = ax
		goto F
	}
	goto ak
aj:
	J = 1
	goto m
q:
	bO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aJ = bO
	goto J
K:
	bT = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	aL = bU
	goto L
O:
	f = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM))) = f
	if f == 0 {
		bX = *(*int32)(unsafe.Add(a, _consts[1]))
		bY = Fn1228(m, bX)
		a = m.M
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+12))) = f + 16
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 4
	u = 0
	goto P
Q:
	d = Fn2579(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP))) = d
	if d == 0 {
		b1 = Fn4493(m)
		a = m.M
		T = -1
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+12))) = d + 16
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aQ
	aR = aQ
	P = d
	aS = 0
	goto R
r:
	T = 0
	goto t
S:
	aU = aT
	goto T
U:
	R = Q
	goto V
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = S
	*(*int32)(unsafe.Add(a, uint32(a1+8))) = R
	goto r
W:
	x = Fn2579(m, aW)
	a = m.M
	if x == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	a0 = b2 << 2
	if a0 == 0 {
		S = x
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	base.MemoryCopy(m, x, b3, a0)
	S = x
	goto b
Y:
	a4 = a2
	goto Z
aa:
	V = a4
	goto ab
ac:
	g = V
	goto ad
}
func Fn6976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, T, g, j, U, aH, k, aI, s, aJ, V, W, t, X, Y, aK int32
	var u, aL, Z, aM, aN, aO, aP, l, aa, aQ, aR, aS, ab, v, n, w int32
	var x, ac, ad, ae, y, af, aT, ag, z, A, o, ah, aU, p, aV, B int32
	var aW, ai, aj, C, ak, al, aX, D, aY, am, aZ, a0, a1, a2, q, an int32
	var a3, a4, a5, ao, a6, a7, a8, d, a9, ba, bb, ap, bc, E, bd, aq int32
	var F, G, h, be, e, ar, H, as, at, au, I, J, av, K, bf, L int32
	var bg, bh, bi, aw, N, b, r, ax, i, ay, O, P, Q, R, az, aA int32
	var bj, aB, S, f, aC, aD, aE, aF, c int32
	var bk, bl int64
	_, _, _, _, _, _ = aP, aR, a2, a4, bc, bi
	aG = m.G0
	T = 16
	g = aG - T
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = 19879096
	aH = m.G0
	k = aH - T
	m.G0 = k
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if aI&2 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if s == 0 {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s+44)))
	if aJ == U {
		l = s
		goto f
	}
s:
	V = *(*int32)(unsafe.Add(a, uint32(j+172)))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if W < 2 {
		goto e
	}
	t = V + 20
	X = W + -1
t:
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Y+85))))
	if aK&2 == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(Y+448)))
	if u == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if aL == U {
		l = u
		goto f
	}
g:
	Z = X + -1
	if Z != 0 {
		t = t + 4
		X = Z
		goto t
	}
e:
	aM = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	aP = Fn4454(m, aO, 16899538, k)
	a = m.M
	l = aN
f:
	m.G0 = k + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aa == 19619052 {
		goto h
	}
	aQ = Fn2866(m, aa, 19619052)
	a = m.M
	if aQ != 0 {
		goto h
	}
	aR = Fn4492(m)
	a = m.M
	ab = 0
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if v == n {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto v
	}
	x = v
w:
	if x != n {
		goto x
	}
	A = 1
j:
	if A != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ah = 19879096
	aU = m.G0
	p = aU - 16
	m.G0 = p
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o+85))))
	if aV&2 == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+448)))
	if B == 0 {
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B+44)))
	if aW == ah {
		q = B
		goto l
	}
y:
	ai = *(*int32)(unsafe.Add(a, uint32(o+172)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if aj < 2 {
		goto k
	}
	C = ai + 20
	ak = aj + -1
z:
	al = *(*int32)(unsafe.Add(a, uint32(C)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(al+85))))
	if aX&2 == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(al+448)))
	if D == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D+44)))
	if aY == ah {
		q = D
		goto l
	}
m:
	am = ak + -1
	if am != 0 {
		C = C + 4
		ak = am
		goto z
	}
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = Fn4454(m, a1, 16899538, p)
	a = m.M
	q = a0
l:
	m.G0 = p + 16
	an = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if an == 19619052 {
		goto n
	}
	a3 = Fn2866(m, an, 19619052)
	a = m.M
	if a3 != 0 {
		goto n
	}
	a4 = Fn4492(m)
	a = m.M
	ao = 0
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	a8 = m.G0
	d = a8 - 16
	m.G0 = d
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != 19619644 {
		goto B
	}
	ap = 16896318
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16789738
	*(*int32)(unsafe.Add(a, uint32(d))) = 16884202
	bc = Fn4454(m, a9, 16823403, d)
	a = m.M
	m.G0 = d + 16
	c = 0
a:
	m.G0 = g + 16
	return c
h:
	aS = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ab = aS
	goto u
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if E == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if bd < 1 {
		goto b
	}
	aq = 0
	F = E
	G = aq
	h = aq
D:
	be = *(*int32)(unsafe.Add(a, uint32(F+12)))
	e = *(*int32)(unsafe.Add(a, uint32(be+G)))
	if e == l1 {
		N = F
		b = h
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
E:
	H = Fn2344(m, e, l1, 2)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto p
	}
	Fn2323(m, e)
	a = m.M
p:
	if H != 0 {
		goto F
	}
	au = 0
G:
	if H < 0 {
		goto H
	}
	I = au
I:
	if I == 0 {
		goto J
	}
	if I == 2 {
		L = h
		goto c
	}
	c = 0
	goto a
d:
	A = z
	goto j
v:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if ae < 1 {
		z = ad
		goto d
	}
	y = w + 16
	af = ae
K:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if aT == n {
		goto L
	}
	ag = af + -1
	if ag == 0 {
		z = ad
		goto d
	}
	y = y + 4
	af = ag
	goto K
M:
	z = base.B2i32(n == 19638760)
	goto d
x:
	ac = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if ac != 0 {
		x = ac
		goto w
	}
	goto M
L:
	A = 1
	goto j
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ao = a5
	goto A
B:
	ba = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	ap = bb
	goto C
o:
	r = 19619644
	ax = N + 4
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	if i <= b {
		c = r
		goto a
	}
	ay = i + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	P = *(*int32)(unsafe.Add(a, uint32(O+b<<2)))
	if ay <= b {
		goto q
	}
	Q = (i + (b ^ -1)) & 3
	if Q == 0 {
		S = b
		goto N
	}
	R = O + b<<2
	az = Q
O:
	aA = R + 4
	bj = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	aB = az + -1
	if aB != 0 {
		R = aA
		az = aB
		goto O
	}
	S = b + Q
N:
	if uint32(i-b+-2) < 3 {
		goto q
	}
	f = O + S<<2
	aC = S ^ -1 + i
P:
	bk = *(*int64)(unsafe.Add(a, uint32(f+4)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(f+12)))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = bl
	aD = aC + -4
	if aD != 0 {
		f = f + 16
		aC = aD
		goto P
	}
q:
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		c = r
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	if aF != 0 {
		c = r
		goto a
	}
	Fn2323(m, P)
	a = m.M
	c = r
	goto a
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aw != 0 {
		N = aw
		b = L
		goto o
	}
	c = 19619644
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	bi = Fn4454(m, bh, 16960562, g)
	a = m.M
	c = bg
	goto a
c:
	if H != 0 {
		goto Q
	}
	goto b
r:
	L = h + 1
	goto c
J:
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if J == 0 {
		goto r
	}
	av = 4
	K = h + 1
	bf = *(*int32)(unsafe.Add(a, uint32(J+av)))
	if bf <= K {
		L = K
		goto c
	}
	F = J
	G = G + av
	h = K
	goto D
F:
	au = 2
	goto G
H:
	I = 1
	goto I
	goto r
}
func Fn7122(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, f, s, L, N, O, b, t, e, u, v, w, x, d, n, y int32
	var g, l, z, A, c, B, o, C, p, D, E, P, F, q, G, Q int32
	var R, r, S, T, U, V, h, i, W, H, I, J, X, k int32
	var j int64
	_, _ = N, T
	K = m.G0
	f = K - 256
	m.G0 = f
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 19619052 {
		goto c
	}
	L = Fn2866(m, s, 19619052)
	a = m.M
	if L != 0 {
		goto c
	}
	N = Fn4492(m)
	a = m.M
	b = 0
f:
	t = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	e = Fn2580(m, t, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	u = -1
	if e == 0 {
		k = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 18219088
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 18183632
	*(*int32)(unsafe.Add(a, uint32(e))) = 16981210
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 18224800
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 18222304
	v = 12
	*(*int32)(unsafe.Add(a, uint32(e+v))) = 16784164
	w = b + 4
	x = 2
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	d = Fn2580(m, x, 40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+v))) = d
	if d == 0 {
		k = u
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3150
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 3151
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = j
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 16981210
	y = b + 12
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g+68))) = j
	*(*int64)(unsafe.Add(a, uint32(g+56))) = j
	*(*int64)(unsafe.Add(a, uint32(g+44))) = j
	*(*int32)(unsafe.Add(a, uint32(g+64))) = 3152
	*(*int32)(unsafe.Add(a, uint32(g+76))) = n
	*(*int32)(unsafe.Add(a, uint32(g+52))) = 3153
	*(*int32)(unsafe.Add(a, uint32(g+40))) = 16983694
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l < 1 {
		goto d
	}
	z = l & 7
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(l) < 8 {
		C = 0
		goto g
	}
	c = A
	B = 0
h:
	*(*int32)(unsafe.Add(a, uint32(c+316))) = b
	*(*int32)(unsafe.Add(a, uint32(c+276))) = b
	*(*int32)(unsafe.Add(a, uint32(c+236))) = b
	*(*int32)(unsafe.Add(a, uint32(c+196))) = b
	*(*int32)(unsafe.Add(a, uint32(c+156))) = b
	*(*int32)(unsafe.Add(a, uint32(c+116))) = b
	*(*int32)(unsafe.Add(a, uint32(c+76))) = b
	*(*int32)(unsafe.Add(a, uint32(c+36))) = b
	o = B + 8
	if l&2147483640 != o {
		c = c + 320
		B = o
		goto h
	}
	if z == 0 {
		goto d
	}
	C = o
g:
	p = C*40 + A + 36
	D = z
i:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	E = D + -1
	if E != 0 {
		p = p + 40
		D = E
		goto i
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P < 1 {
		k = n
		goto a
	}
	F = 0
	q = F
	G = F
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	base.MemoryFill(m, f, int32(0), int32(256))
	R = 24432
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(f))) = 1634557791
	r = Q + q
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = Fn9535(m, f|6, S)
	a = m.M
	if r != 0 {
		goto k
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, V, 16840984)
	a = m.M
	i = U
e:
	W = Fn5134(m, l0, f, i)
	a = m.M
	if i == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto b
	}
	Fn2323(m, i)
	a = m.M
b:
	if W <= -1 {
		k = -1
		goto a
	}
	J = G + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if J < X {
		q = q + 12
		G = J
		goto j
	}
	k = 0
a:
	m.G0 = f + 256
	return k
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = O
	goto f
k:
	h = Fn4588(m, 19576388)
	a = m.M
	if h == 0 {
		i = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 16850347
	*(*int32)(unsafe.Add(a, uint32(h+8))) = r
	i = h
	goto e
}
func Fn7314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, an, v, ao, ap, A, g, aq, ar, B, C, as, D, b, w, at int32
	var E, F, au, av, n, d, aw, G, x, y, ax, o, ay, H, az, i int32
	var I, J, j, p, K, L, N, z, O, aA, aB, P, Q, aC, k, aD int32
	var aE, aF, aG, aH, c, q, R, S, aI, aJ, T, aK, h, U, V, W int32
	var aL, e, X, Y, r, Z, aa, aM, ab, s, ac, ad, ae, af, t, ag int32
	var ah, ai, aj, l, u, ak, aN, al, aO, aP, f int32
	am = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if am != 0 {
		an = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		Fn4467(m, an, 16890637)
		a = m.M
		return 0
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if -1 < ao {
		goto i
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2+87))))
	if ap&64 == 0 {
		goto i
	}
	A = 0
	g = Fn888(m, l2)
	a = m.M
	if g == A {
		f = A
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1+52)))
	if aq != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+4)))
	b = g
	w = ar
j:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if at&64 != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto k
	}
	Fn2323(m, b)
	a = m.M
k:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, av, 16796576)
	a = m.M
	return au
b:
	return f
i:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < D {
		b = l2
		w = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D + 1
	b = l2
	w = v
	goto j
o:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto l
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto l
	}
	Fn2323(m, g)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Fn4467(m, as, 16890637)
	a = m.M
	return 0
p:
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	if b == n {
		c = n
		goto a
	}
	if d == 0 {
		c = n
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	G = *(*int32)(unsafe.Add(a, uint32(aw+84)))
	if G&67108864 == 0 {
		goto q
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = Fn4006(m, y, 2)
	a = m.M
	if ax == x {
		goto r
	}
	o = y + 88
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	i = Fn3310(m, 16900528)
	a = m.M
	if i == H {
		goto d
	}
	Fn4458(m, y, az, i)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	j = 0
	Fn4471(m, 16900479, j)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if p == j {
		c = j
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		c = j
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		c = j
		goto a
	}
	Fn2323(m, p)
	a = m.M
	q = 0
e:
	if q != 0 {
		goto s
	}
	l = b
f:
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = l
	u = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if u == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = 2
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = u
	aN = Fn7313(m, l0, l1)
	a = m.M
	if aN == -1 {
		f = n
		goto b
	}
	al = l1 + 58
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	aP = aO | 1
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aP)
	f = 19619644
	goto b
s:
	R = 16892182
	S = Fn9540(m, R)
	a = m.M
	if -1 < S {
		goto t
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aJ, 16876201)
	a = m.M
	h = aI
u:
	if h != 0 {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		f = U
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		f = U
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	q = c
	goto e
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if aC&64 != 0 {
		goto w
	}
	k = b
x:
	aD = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+84)))
	if -1 < aE {
		goto c
	}
	if -1 < G {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if aF&1073741824 == 0 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if aG&64 == 0 {
		goto c
	}
	aH = Fn2866(m, k, d)
	a = m.M
	q = aH
	goto e
r:
	N = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if N < 1 {
		c = x
		goto a
	}
	z = d + 16
	O = N
y:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	aB = Fn4470(m, b, aA)
	a = m.M
	if aB != 0 {
		goto z
	}
	P = O + -1
	if P == 0 {
		c = x
		goto a
	}
	z = z + 4
	O = P
	goto y
z:
	q = 1
	goto e
c:
	c = base.B2i32(k == d)
	goto a
w:
	k = Q
	goto x
v:
	aL = *(*int32)(unsafe.Add(a, _consts[37]))
	e = Fn903(m, aL, h)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto n
	}
	Fn2323(m, h)
	a = m.M
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto A
	}
	Z = 0
	if 1073741823 < r {
		f = Z
		goto b
	}
	aa = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		f = Z
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
t:
	T = 0
	aK = Fn3308(m, R, S, 1, T, T)
	a = m.M
	h = aK
	goto u
A:
	if 1073741823 < r {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
B:
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(e+32))) = uint8(aM)
	ab = e + 28
	s = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b
	if s == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto g
	}
	Fn2323(m, s)
	a = m.M
g:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 1
C:
	af = e + 24
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b
	if t == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto h
	}
	Fn2323(m, t)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		l = e
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		l = e
		goto f
	}
	Fn2323(m, b)
	a = m.M
	l = e
	goto f
}
func Fn7330(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, p, q, c, r, s, t, d, u, v, w, e, x, y int32
	var z, f, A, B, C, g, D, E, F, h, G, H, I, i, J, K int32
	var L, j, N, O, P, k, Q, R, S, l, T, U, V int32
	n = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	q = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	t = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	w = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = y
			if y != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	z = l0 + 32
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = B
			if B != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	C = l0 + 24
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = E
			if E != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	F = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = H
			if H != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	I = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(I)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = K
			if K != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	L = l0 + 40
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(L))) = 0
		N = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = O
			if O != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	P = l0 + 44
	k = *(*int32)(unsafe.Add(a, uint32(P)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(P))) = 0
		Q = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = R
			if R != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	S = l0 + 48
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = U
			if U != 0 {
			} else {
				Fn2323(m, l)
				a = m.M
			}
		}
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+57))) = uint8(V)
	Fn2068(m, l0)
	a = m.M
	return V
}
func Fn7522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, r, s, k, ab, l, e, t, u, v, w, x, y, z, A int32
	var ac, n, B, f, C, ad, o, p, g, D, b, E, ae, af, F, ag int32
	var G, ah, H, ai, I, h, J, K, aj, i, ak, L, N, al, am, an int32
	var ao, O, ap, aq, c, ar, j, P, as, at, Q, au, R, av, S, T int32
	var U, V, W, X, Y, Z, aa int32
	_ = ao
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	if d == 0 {
		goto j
	}
	q = 0
	if base.B2i32(l2 != q)&base.B2i32(d == 7) == q {
		goto k
	}
j:
	if l2 != 0 {
		goto l
	}
	r = l1 + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		e = s
		goto m
	}
	k = 0
	ab = Fn2902(m, l0)
	a = m.M
	l = Fn7530(m, ab, l1, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	if l == k {
		p = k
		goto c
	}
	e = l
m:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t <= 1073741823 {
		goto n
	}
	b = e
a:
	if b != 0 {
		goto o
	}
	E = 0
	ae = *(*int32)(unsafe.Add(a, _consts[89]))
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if F == E {
		G = E
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ag
p:
	ah = Fn4470(m, G, ae)
	a = m.M
	if ah != 0 {
		goto q
	}
	return -1
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	return -1
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
k:
	if d != 7 {
		goto s
	}
	return 0
o:
	aj = m.G0
	i = aj - 16
	m.G0 = i
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if ak&2 != 0 {
		goto t
	}
	N = 16893528
u:
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = Fn4454(m, an, N, i)
	a = m.M
	O = am
v:
	m.G0 = i + 16
	ap = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+36)))
	c = Fn2349(m, b, aq)
	a = m.M
	if c == 0 {
		goto b
	}
	ar = m.G0
	j = ar - 16
	m.G0 = j
	P = Fn1789(m, c, j+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if as == 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, at, 16876685)
	a = m.M
w:
	m.G0 = j + 16
	if P != -1 {
		goto x
	}
	Q = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if R == Q {
		S = Q
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = av
y:
	if S != 0 {
		goto r
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	return base.B2i32(P&61440 == l3)
d:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
z:
	b = g
	goto a
c:
	b = p
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if u != 0 {
		g = u
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	if v == 0 {
		goto A
	}
	y = base.B2i32(v == 7)
B:
	if y != 0 {
		goto C
	}
	z = l1 + 20
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		f = A
		goto i
	}
	ac = Fn2902(m, l0)
	a = m.M
	n = Fn7530(m, ac, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	if n != 0 {
		f = n
		goto i
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = B
	b = B
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	b = e
	goto a
A:
	w = 0
	x = Fn7522(m, l0, l1, w, 40960)
	a = m.M
	if x == -1 {
		p = w
		goto c
	}
	y = x
	goto B
C:
	ad = Fn2902(m, l0)
	a = m.M
	o = Fn7530(m, ad, l1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = o
	if o != 0 {
		g = o
		goto d
	}
	p = 0
	goto c
i:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = f
	g = f
	goto d
q:
	H = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	I = ai + 88
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	if h == H {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	return 0
t:
	L = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if L != 0 {
		O = L
		goto v
	}
	N = 16899772
	goto u
s:
	if l3 == 16384 {
		return base.B2i32(d == 3)
	}
	return base.B2i32(d == 4)
}
func Fn7527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, au, o, av, z, A, aw, ax, ay, az, B, aA, b, C, aB int32
	var aC, aD, D, E, aE, aF, aG, aH, aI, F, aJ, s, G, H, aK, aL int32
	var aM, aN, aO, aP, h, i, I, J, K, t, p, c, aQ, aR, aS, aT int32
	var aU, d, L, aV, N, O, P, Q, R, S, T, U, g, V, W, X int32
	var aW, q, aX, Y, Z, aY, aZ, a0, a1, aa, a2, e, ab, a3, a4, a5 int32
	var ac, ad, a6, a7, a8, a9, ba, ae, bb, u, af, ag, bc, bd, be, bf int32
	var bg, bh, j, ah, k, ai, aj, bi, r, bj, ak, al, bk, bl, bm, bn int32
	var am, bo, f, an, bp, bq, br, ao, ap, bs, bt, bu, bv, bw, aq, bx int32
	var v, ar, as, by, bz, bA, bB, bC, bD, l, w, n, at int32
	_, _, _, _, _, _ = az, aN, a1, bf, bn, bB
	if l2 != 0 {
		goto o
	}
	x = l0 + 20
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		i = y
		goto p
	}
	au = m.G0
	o = au - 16
	m.G0 = o
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if av&2 != 0 {
		goto q
	}
	A = 16893528
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	az = Fn4454(m, ay, A, o)
	a = m.M
	B = ax
s:
	m.G0 = o + 16
	aA = m.G0
	b = aA - 160
	m.G0 = b
	C = 12
	aB = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	aC = Fn3376(m, aB, b+C)
	a = m.M
	if aC != 0 {
		goto t
	}
	h = 0
e:
	m.G0 = b + 160
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	if h == 0 {
		w = 0
		goto c
	}
	i = h
p:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I <= 1073741823 {
		goto u
	}
	return i
d:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
v:
	return n
c:
	return w
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if J != 0 {
		n = J
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if K == 0 {
		goto w
	}
	V = base.B2i32(K == 7)
x:
	if V != 0 {
		goto y
	}
	W = l0 + 20
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		k = X
		goto f
	}
	aW = m.G0
	q = aW - 16
	m.G0 = q
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aX&2 != 0 {
		goto z
	}
	Z = 16893528
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	a1 = Fn4454(m, a0, Z, q)
	a = m.M
	aa = aZ
B:
	m.G0 = q + 16
	a2 = m.G0
	e = a2 - 160
	m.G0 = e
	ab = 12
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	a4 = Fn3376(m, a3, e+ab)
	a = m.M
	if a4 != 0 {
		goto C
	}
	j = 0
g:
	m.G0 = e + 160
	*(*int32)(unsafe.Add(a, uint32(W))) = j
	if j != 0 {
		k = j
		goto f
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = ah
	return ah
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if z != 0 {
		B = z
		goto s
	}
	A = 16899772
	goto r
t:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = aD + 16
	E = l0 + 40
	aE = *(*int32)(unsafe.Add(a, uint32(E)))
	aF = Fn4657(m)
	a = m.M
	if aE == -2 {
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	aH = Fn9252(m, aG, D, b+16, 1)
	a = m.M
	F = aH
E:
	Fn4658(m, aF)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[19]))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	if H != 0 {
		goto h
	}
	Fn2323(m, s)
	a = m.M
h:
	if F == 0 {
		goto F
	}
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = aJ
	aL = *(*int32)(unsafe.Add(a, _consts[32]))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aN = Fn4494(m, aL, aM)
	a = m.M
	h = aK
	goto e
D:
	aI = Fn9278(m, D, b+16)
	a = m.M
	F = aI
	goto E
F:
	aO = *(*int32)(unsafe.Add(a, uint32(B+12)))
	aP = Fn7477(m, aO, b+16)
	a = m.M
	h = aP
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	return i
w:
	t = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if p == t {
		goto G
	}
	if 0&base.B2i32(p == 7) == 0 {
		goto H
	}
G:
	c = Fn7527(m, l0, l1, t)
	a = m.M
	if c != 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[89]))
	aR = Fn4474(m, aQ)
	a = m.M
	if aR != 0 {
		goto J
	}
	g = -1
a:
	if g == -1 {
		w = t
		goto c
	}
	V = g
	goto x
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto i
	}
	Fn2323(m, c)
	a = m.M
i:
	g = -1
	goto a
K:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
	goto b
H:
	if p != 7 {
		goto L
	}
	g = 0
	goto a
I:
	aS = Fn2902(m, l1)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+36)))
	d = Fn2349(m, c, aU)
	a = m.M
	if d == 0 {
		goto b
	}
	L = Fn1790(m, d)
	a = m.M
	if L != -1 {
		goto M
	}
	aV = Fn4469(m)
	a = m.M
	if aV != 0 {
		goto K
	}
M:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	Fn2323(m, d)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	g = base.B2i32(L&61440 == 40960)
	goto a
J:
	Fn4479(m)
	a = m.M
	g = 0
	goto a
L:
	g = base.B2i32(p == 4)
	goto a
y:
	aj = 16
	bi = m.G0
	r = bi - aj
	m.G0 = r
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if bj&2 != 0 {
		goto N
	}
	al = 16893528
O:
	bk = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	bn = Fn4454(m, bm, al, r)
	a = m.M
	am = bl
P:
	m.G0 = r + 16
	bo = m.G0
	f = bo - 160
	m.G0 = f
	an = 12
	bp = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	bq = Fn3376(m, bp, f+an)
	a = m.M
	if bq != 0 {
		goto Q
	}
	l = 0
l:
	m.G0 = f + 160
	*(*int32)(unsafe.Add(a, uint32(l0+aj))) = l
	if l != 0 {
		n = l
		goto d
	}
	w = 0
	goto c
f:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	n = k
	goto d
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if Y != 0 {
		aa = Y
		goto B
	}
	Z = 16899772
	goto A
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = a5 + 16
	ad = l0 + 40
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a7 = Fn4657(m)
	a = m.M
	if a6 == -2 {
		goto S
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a9 = Fn9252(m, a8, ac, e+16, 1)
	a = m.M
	ae = a9
T:
	Fn4658(m, a7)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, _consts[19]))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto m
	}
	Fn2323(m, u)
	a = m.M
m:
	if ae == 0 {
		goto U
	}
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = bb
	bd = *(*int32)(unsafe.Add(a, _consts[32]))
	be = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bf = Fn4494(m, bd, be)
	a = m.M
	j = bc
	goto g
S:
	ba = Fn9278(m, ac, e+16)
	a = m.M
	ae = ba
	goto T
U:
	bg = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	bh = Fn7477(m, bg, e+16)
	a = m.M
	j = bh
	goto g
N:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if ak != 0 {
		am = ak
		goto P
	}
	al = 16899772
	goto O
Q:
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = br + 16
	ap = l0 + 40
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	bt = Fn4657(m)
	a = m.M
	if bs == -2 {
		goto V
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ap)))
	bv = Fn9252(m, bu, ao, f+16, 0)
	a = m.M
	aq = bv
W:
	Fn4658(m, bt)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, _consts[19]))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto n
	}
	Fn2323(m, v)
	a = m.M
n:
	if aq == 0 {
		goto X
	}
	by = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = bx
	bz = *(*int32)(unsafe.Add(a, _consts[32]))
	bA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bB = Fn4494(m, bz, bA)
	a = m.M
	l = by
	goto l
V:
	bw = Fn9277(m, ao, f+16)
	a = m.M
	aq = bw
	goto W
X:
	bC = *(*int32)(unsafe.Add(a, uint32(am+12)))
	bD = Fn7477(m, bC, f+16)
	a = m.M
	l = bD
	goto l
}
func Fn7629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aN, e, d, p, ac, q, r, ad, ae, af, s, ag, aO, ah, t, u int32
	var v, ai, w, x, aj, ak, al, y, am, aP, an, z, A, B, ao, C int32
	var D, ap, aq, ar, E, as, aQ, at, F, G, H, au, I, J, av, aw int32
	var ax, K, ay, aR, az, L, N, aS, aA, O, aT, aB, f, aU, aV, g int32
	var aW, aC, P, l, aX, aY, aZ, aD, a0, aE, h, a1, a2, i, n, a3 int32
	var a4, a5, aF, Q, a6, a7, a8, a9, R, ba, j, S, aG, T, U, aH int32
	var aI, aJ, V, aK, bb, aL, W, X, bc, aM, bd, b, be, bf, bg, bh int32
	var bi, Y, Z, aa, ab, bj, k, bk, bl, o, c int32
	_ = a8
	aN = m.G0
	e = aN - 16
	m.G0 = e
	d = 19620436
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 19900044 {
		c = d
		goto a
	}
	ac = 19900044
	q = *(*int32)(unsafe.Add(a, uint32(p+172)))
	if q != 0 {
		goto o
	}
	r = p
p:
	if r != ac {
		goto q
	}
	u = 1
j:
	if u != 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 19900044 {
		c = d
		goto a
	}
	ai = 19900044
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto r
	}
	x = v
s:
	if x != ai {
		goto t
	}
	A = 1
k:
	if A != 0 {
		c = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B == 19897952 {
		goto u
	}
	ao = 19897952
	C = *(*int32)(unsafe.Add(a, uint32(B+172)))
	if C != 0 {
		goto v
	}
	D = B
w:
	if D != ao {
		goto x
	}
	G = 1
l:
	if G == 0 {
		c = d
		goto a
	}
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 19897952 {
		goto y
	}
	au = 19897952
	I = *(*int32)(unsafe.Add(a, uint32(H+172)))
	if I != 0 {
		goto z
	}
	J = H
A:
	if J != au {
		goto B
	}
	N = 1
m:
	if N == 0 {
		goto C
	}
y:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	O = aS<<8 | aA
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	f = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[90])))
	if uint32(aB) < 3 {
		g = f
		goto b
	}
	if aA&3 != 0 {
		g = f
		goto b
	}
	aU = base.I32_rem_u_s(O, int32(100))
	if aU == 0 {
		goto D
	}
	g = f + 1
b:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	P = aW<<8 | aC
	l = O + -1
	aX = base.I32_div_s(l, int32(4))
	aY = base.I32_div_s(l, int32(-100))
	aZ = base.I32_div_s(l, int32(400))
	aD = aX + aT + l*365 + aY + aZ + g
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	h = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[90])))
	if uint32(aE) < 3 {
		i = h
		goto c
	}
	if aC&3 != 0 {
		i = h
		goto c
	}
	a1 = base.I32_rem_u_s(P, int32(100))
	if a1 == 0 {
		goto E
	}
	i = h + 1
c:
	n = P + -1
	a3 = base.I32_div_s(n, int32(4))
	a4 = base.I32_div_s(n, int32(-100))
	a5 = base.I32_div_s(n, int32(400))
	aF = a3 + a0 + n*365 + a4 + a5 + i
	Q = aD - aF
	if uint32(Q+999999999) < 1999999999 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 999999999
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = Fn4454(m, a7, 16935353, e)
	a = m.M
	c = a6
a:
	m.G0 = e + 16
	return c
d:
	u = t
	goto j
o:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if af < 1 {
		t = ae
		goto d
	}
	s = q + 16
	ag = af
G:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if aO == ac {
		goto H
	}
	ah = ag + -1
	if ah == 0 {
		t = ae
		goto d
	}
	s = s + 4
	ag = ah
	goto G
I:
	t = 0
	goto d
q:
	ad = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if ad != 0 {
		r = ad
		goto p
	}
	goto I
H:
	u = 1
	goto j
e:
	A = z
	goto k
r:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if al < 1 {
		z = ak
		goto e
	}
	y = w + 16
	am = al
J:
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP == ai {
		goto K
	}
	an = am + -1
	if an == 0 {
		z = ak
		goto e
	}
	y = y + 4
	am = an
	goto J
L:
	z = 0
	goto e
t:
	aj = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if aj != 0 {
		x = aj
		goto s
	}
	goto L
K:
	A = 1
	goto k
f:
	G = F
	goto l
v:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if ar < 1 {
		F = aq
		goto f
	}
	E = C + 16
	as = ar
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if aQ == ao {
		goto N
	}
	at = as + -1
	if at == 0 {
		F = aq
		goto f
	}
	E = E + 4
	as = at
	goto M
O:
	F = 0
	goto f
x:
	ap = *(*int32)(unsafe.Add(a, uint32(D+128)))
	if ap != 0 {
		D = ap
		goto w
	}
	goto O
N:
	G = 1
	goto l
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if S == 19897088 {
		goto P
	}
	aG = 19897088
	T = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if T != 0 {
		goto Q
	}
	U = S
R:
	if U != aG {
		goto S
	}
	X = 1
n:
	if X == 0 {
		c = d
		goto a
	}
P:
	bc = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aM = 0
	bd = m.G0
	b = bd - 32
	m.G0 = b
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = be<<8 | bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM - bc + bh
	bi = Fn7595(m, b+28, b+24, b+20)
	a = m.M
	if bi < 0 {
		o = aM
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ab != 19897952 {
		goto T
	}
	bj = Fn7579(m, aa, Z, Y, 19897952)
	a = m.M
	o = bj
g:
	m.G0 = b + 32
	c = o
	goto a
h:
	N = L
	goto m
z:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ax < 1 {
		L = aw
		goto h
	}
	K = I + 16
	ay = ax
U:
	aR = *(*int32)(unsafe.Add(a, uint32(K)))
	if aR == au {
		goto V
	}
	az = ay + -1
	if az == 0 {
		L = aw
		goto h
	}
	K = K + 4
	ay = az
	goto U
W:
	L = 0
	goto h
B:
	av = *(*int32)(unsafe.Add(a, uint32(J+128)))
	if av != 0 {
		J = av
		goto A
	}
	goto W
V:
	N = 1
	goto m
D:
	aV = base.I32_rem_u_s(O, int32(400))
	if aV != 0 {
		g = f
		goto b
	}
	g = f + 1
	goto b
E:
	a2 = base.I32_rem_u_s(P, int32(400))
	if a2 != 0 {
		i = h
		goto c
	}
	i = h + 1
	goto c
F:
	if aD != aF {
		goto X
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[91]))
	if a9 == 19897088 {
		c = 19897396
		goto a
	}
X:
	R = 0
	ba = *(*int32)(unsafe.Add(a, _consts[92]))
	j = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, 19897088, R)
	a = m.M
	if j == R {
		c = R
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(j+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+12))) = Q
	*(*int32)(unsafe.Add(a, uint32(j+8))) = -1
	c = j
	goto a
i:
	X = W
	goto n
Q:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if aJ < 1 {
		W = aI
		goto i
	}
	V = T + 16
	aK = aJ
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	if bb == aG {
		goto Z
	}
	aL = aK + -1
	if aL == 0 {
		W = aI
		goto i
	}
	V = V + 4
	aK = aL
	goto Y
aa:
	W = 0
	goto i
S:
	aH = *(*int32)(unsafe.Add(a, uint32(U+128)))
	if aH != 0 {
		U = aH
		goto R
	}
	goto aa
Z:
	X = 1
	goto n
T:
	if ab == 19900044 {
		k = 0
		bk = Fn7580(m, aa, Z, Y, k, k, k, k, 19619644, k, 19900044)
		a = m.M
		o = bk
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	bl = Fn909(m, ab, 16873617, b)
	a = m.M
	o = bl
	goto g
}
func Fn7679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, aG, U, aH, aI, j, aJ, aK, aL, y, J, V, p, q, W int32
	var k, s, K, X, aM, z, aN, aO, aP, A, Y, aQ, Z, aR, aa, ab int32
	var L, l, ac, aS, B, aT, aU, aV, C, ad, aW, ae, aX, af, ag, N int32
	var r, ah, aY, D, aZ, a0, a1, E, ai, a2, aj, a3, ak, al, O, t int32
	var am, a4, F, a5, a6, a7, G, an, a8, ao, a9, ap, aq, ar, H, P int32
	var Q, ba, bb, I, bc, bd, be, R, as, bf, at, bg, au, d, e, f int32
	var g, c, h, av, bh, aw, bi, S, u, ax, v, w, bj, ay, az, aA int32
	var T, bk, n, o, aB, aC, aD, aE, x, i int32
	aF = m.G0
	b = aF - 64
	m.G0 = b
	if l3 != 0 {
		goto q
	}
	U = 0
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if aH != 0 {
		goto s
	}
	j = 19619644
t:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	if l1 == 0 {
		goto e
	}
	if 5 < uint32(l2) {
		goto e
	}
	if l3 == 0 {
		k = l1
		goto u
	}
e:
	q = 0
	W = Fn4625(m, l1, l2, q, l3, 19899232, q, 5, q, q, b+32)
	a = m.M
	if W == q {
		i = q
		goto b
	}
	k = W
u:
	s = aK<<8 | aJ<<16 | aL
	K = U + l2
	if K == 0 {
		d = s
		e = V
		f = J
		g = y
		c = p
		h = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == 0 {
		L = K
		l = V
		goto f
	}
	aM = m.G0
	z = aM - 16
	m.G0 = z
	aN = Fn1789(m, X, z+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aO == 0 {
		A = aN
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aP, 16788227)
	a = m.M
	A = -1
v:
	m.G0 = z + 16
	if A != -1 {
		goto g
	}
	Y = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ+88)))
	if Z == Y {
		aa = Y
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = aR
w:
	if aa == 0 {
		goto g
	}
	i = 0
b:
	m.G0 = b + 64
	return i
q:
	aG = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	U = aG
	goto r
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = aI
	goto t
a:
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if av != 19898828 {
		goto x
	}
	bh = Fn7583(m, e, f, g, d, h, c, 19898828)
	a = m.M
	i = bh
	goto b
f:
	ac = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ac == 0 {
		N = L
		r = J
		goto h
	}
	aS = m.G0
	B = aS - 16
	m.G0 = B
	aT = Fn1789(m, ac, B+12)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if aU == 0 {
		C = aT
		goto y
	}
	aV = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, aV, 16788227)
	a = m.M
	C = -1
y:
	m.G0 = B + 16
	if C != -1 {
		goto i
	}
	ad = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(aW+88)))
	if ae == ad {
		af = ad
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = aX
z:
	if af == 0 {
		goto i
	}
	i = 0
	goto b
g:
	ab = K + -1
	if ab == 0 {
		d = s
		e = A
		f = J
		g = y
		c = p
		h = j
		goto a
	}
	L = ab
	l = A
	goto f
h:
	ah = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if ah == 0 {
		O = N
		t = y
		goto j
	}
	aY = m.G0
	D = aY - 16
	m.G0 = D
	aZ = Fn1789(m, ah, D+12)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a0 == 0 {
		E = aZ
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a1, 16788227)
	a = m.M
	E = -1
A:
	m.G0 = D + 16
	if E != -1 {
		goto k
	}
	ai = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+88)))
	if aj == ai {
		ak = ai
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = a3
B:
	if ak == 0 {
		goto k
	}
	i = 0
	goto b
i:
	ag = L + -1
	if ag == 0 {
		d = s
		e = l
		f = C
		g = y
		c = p
		h = j
		goto a
	}
	N = ag
	r = C
	goto h
j:
	am = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if am == 0 {
		ar = O
		H = s
		goto l
	}
	a4 = m.G0
	F = a4 - 16
	m.G0 = F
	a5 = Fn1789(m, am, F+12)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a6 == 0 {
		G = a5
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, a7, 16788227)
	a = m.M
	G = -1
C:
	m.G0 = F + 16
	if G != -1 {
		goto m
	}
	an = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(a8+88)))
	if ao == an {
		ap = an
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = a9
D:
	if ap == 0 {
		goto m
	}
	i = 0
	goto b
k:
	al = N + -1
	if al == 0 {
		d = s
		e = l
		f = r
		g = E
		c = p
		h = j
		goto a
	}
	O = al
	t = E
	goto j
l:
	P = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if P == 0 {
		Q = j
		goto n
	}
	if ar != 1 {
		Q = P
		goto n
	}
	d = H
	e = l
	f = r
	g = t
	c = p
	h = P
	goto a
m:
	aq = O + -1
	if aq == 0 {
		d = G
		e = l
		f = r
		g = t
		c = p
		h = j
		goto a
	}
	ar = aq
	H = G
	goto l
n:
	ba = *(*int32)(unsafe.Add(a, uint32(k+20)))
	bb = m.G0
	I = bb - 16
	m.G0 = I
	bc = Fn1789(m, ba, I+12)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bd == 0 {
		R = bc
		goto E
	}
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4467(m, be, 16788227)
	a = m.M
	R = -1
E:
	m.G0 = I + 16
	if R != -1 {
		d = H
		e = l
		f = r
		g = t
		c = R
		h = Q
		goto a
	}
	as = 0
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*int32)(unsafe.Add(a, uint32(bf+88)))
	if at == as {
		au = as
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = bg
F:
	if au == 0 {
		d = H
		e = l
		f = r
		g = t
		c = -1
		h = Q
		goto a
	}
	i = 0
	goto b
x:
	aw = 16
	*(*int32)(unsafe.Add(a, uint32(b+aw))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bi = m.G0
	S = bi - aw
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = b
	u = Fn5130(m, 16963168, b)
	a = m.M
	if u != 0 {
		goto G
	}
	x = 0
c:
	m.G0 = S + 16
	i = x
	goto b
G:
	if c != 0 {
		goto H
	}
	T = 0
I:
	bk = Fn901(m, av, u, T)
	a = m.M
	n = T
	o = bk
d:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto o
	}
	Fn2323(m, u)
	a = m.M
o:
	if n == 0 {
		x = o
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		x = o
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		x = o
		goto c
	}
	Fn2323(m, n)
	a = m.M
	x = o
	goto c
H:
	ax = 0
	v = Fn1927(m)
	a = m.M
	if v == 0 {
		n = 0
		o = ax
		goto d
	}
	w = Fn1784(m, c)
	a = m.M
	if w == 0 {
		n = v
		o = ax
		goto d
	}
	bj = Fn2031(m, v, 16921998, w)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto p
	}
	Fn2323(m, w)
	a = m.M
p:
	aA = 0
	if bj < aA {
		n = v
		o = aA
		goto d
	}
	T = v
	goto I
}
func Fn8082(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, b, p, q, r, c, s, t, u, d, v, w, x, e, y int32
	var z, A, f, B, C, D, g, E, F, G, h, H, I, J, i, K int32
	var L, N, j, O, P, Q, k, R, S, T, l, U, V int32
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
	o = l0 + 20
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b == n {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	r = l0 + 24
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	u = l0 + 28
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	x = l0 + 32
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	A = l0 + 36
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = C
			if C != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	D = l0 + 68
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = F
			if F != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	G = l0 + 76
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = I
			if I != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	J = l0 + 84
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = L
			if L != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	N = l0 + 40
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(N))) = 0
		O = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = P
			if P != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	Q = l0 + 96
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Q))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = S
			if S != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	T = l0 + 104
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(T))) = 0
		U = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = V
			if V != 0 {
			} else {
				Fn2323(m, l)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, o, i, Z, bs, E, aa, ab, bt, ac, F, bu, ad, ae, x, af int32
	var G, ag, H, bv, y, z, bw, bx, ah, e, ai, aj, ak, al, am, I int32
	var an, by, ao, bz, c, ap, J, K, bA, bB, bC, aq, ar, bD, L, N int32
	var O, j, g, as, bE, A, B, bF, bG, at, au, av, P, aw, ax, f int32
	var bH, bI, bJ, bK, ay, az, aA, aB, Q, aC, bL, aD, bM, C, k, aE int32
	var p, aF, aG, bN, h, aH, aI, bO, bP, aJ, aK, aL, q, bQ, r, bR int32
	var aM, aN, l, bS, aO, aP, bT, aQ, bU, aR, aS, bV, aT, R, aU, aV int32
	var bW, s, d, aW, bX, bY, aX, bZ, b0, b1, b2, b3, aY, aZ, a0, a1 int32
	var S, a2, b4, a3, b5, b6, T, b7, b8, a4, a5, a6, t, b9, u, ca int32
	var a7, a8, n, cb, a9, ba, cc, bb, cd, bc, bd, ce, be, U, bf, bg int32
	var cf, v, bh, bi, cg, bj, V, W, X, ch, ci, bk, D, bl, bm, w int32
	var bn, bo, bp, Y, bq, b int32
	_, _ = bV, ce
	br = m.G0
	o = br - 16
	m.G0 = o
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = i + 200
	bs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bs != 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aa = 0
	ab = E + 152
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, E, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac
	F = -1
	if ac == aa {
		b = F
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, E, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+204))) = ad
	if ad != 0 {
		goto h
	}
	ae = i + 200
	x = *(*int32)(unsafe.Add(a, uint32(ae)))
	if x == 0 {
		b = F
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		b = F
		goto a
	}
	G = -1
	ag = af + G
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	if ag != 0 {
		b = G
		goto a
	}
	Fn2323(m, x)
	a = m.M
	b = G
a:
	m.G0 = o + 16
	return b
h:
	H = -1
	bv = 0
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55])))
	if z == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[55]))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56]))) = bx + -1
	Fn2386(m, z)
	a = m.M
	e = z
v:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	I = e + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = I
	an = e + -4
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | by&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = ai
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ai
	ao = aj + 3824
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = I
	c = e
w:
	if c == 0 {
		b = H
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	J = *(*int32)(unsafe.Add(a, uint32(i+200)))
	K = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if bA&32 != 0 {
		goto x
	}
	if K == 19614240 {
		goto y
	}
	bB = Fn2866(m, K, 19614240)
	a = m.M
	if bB == 0 {
		goto z
	}
y:
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bC, 16789825)
	a = m.M
	L = -1
i:
	if L < 0 {
		w = 0
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	if N != 0 {
		goto A
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ah = Fn4588(m, 19611248)
	a = m.M
	if ah != 0 {
		e = ah
		goto v
	}
	Fn1928(m, 19614452)
	a = m.M
	c = 0
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	b = 0
	goto a
j:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto k
	}
	Fn2323(m, c)
	a = m.M
k:
	if w == 0 {
		b = H
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		b = H
		goto a
	}
	Y = -1
	bq = bp + Y
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		b = Y
		goto a
	}
	Fn2323(m, w)
	a = m.M
	b = Y
	goto a
x:
	aq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aq {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
C:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
D:
	bD = Fn1946(m, ap, J, c)
	a = m.M
	L = bD
	goto i
z:
	Fn4503(m, 16937485, 2799)
	a = m.M
	L = -1
	goto i
A:
	O = 0
	j = Fn3633(m, 19649256, l0, O)
	a = m.M
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(N+200)))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
E:
	bE = 0
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	if B == bE {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94]))) = bG + -1
	Fn2386(m, B)
	a = m.M
	f = B
G:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = g
	*(*int32)(unsafe.Add(a, uint32(f+16))) = j
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	bH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH+85))))
	if bI&64 != 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+85))))
	if bK&64 == 0 {
		C = f
		goto b
	}
H:
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	az = *(*int32)(unsafe.Add(a, uint32(ay+3836)))
	aA = az + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	Q = f + -8
	*(*int32)(unsafe.Add(a, uint32(aB))) = Q
	aC = f + -4
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB | bL&3
	aD = ay + 3824
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bM + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	*(*int32)(unsafe.Add(a, uint32(aA))) = Q
	k = f
I:
	if k == 0 {
		goto e
	}
	aE = 0
	p = Fn2236(m, 19919432, k, aE, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto l
	}
	Fn2323(m, k)
	a = m.M
l:
	if p == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N+204)))
	h = Fn3633(m, 19649256, bN, p)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto m
	}
	Fn2323(m, p)
	a = m.M
m:
	if h != 0 {
		goto J
	}
e:
	bO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = bP + 88
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bO
	aL = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = *(*int32)(unsafe.Add(a, uint32(i+200)))
	bQ = m.G0
	r = bQ - 16
	m.G0 = r
	bR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bR != 19646544 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aM != -1 {
		aV = aM
		goto n
	}
K:
	aN = Fn2347(m, q)
	a = m.M
	if aN != -1 {
		aV = aN
		goto n
	}
	l = Fn4477(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	if bS == aO {
		goto L
	}
	Fn4456(m, l)
	a = m.M
	s = -1
c:
	m.G0 = r + 16
	if s < 0 {
		bh = aK
		bi = O
		goto o
	}
	W = aK
	X = O
p:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	bk = ci + 88
	D = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = W
	if D == ch {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto f
	}
	Fn2323(m, D)
	a = m.M
f:
	w = X
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(o))) = l0
	cg = m.G0
	bj = 16
	V = cg - bj
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = o
	Fn4472(m, 16961194, o, 0)
	a = m.M
	m.G0 = V + bj
	W = bh
	X = bi
	goto p
J:
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aW == 19634640 {
		goto M
	}
	bX = Fn2866(m, aW, 19634640)
	a = m.M
	if bX == 0 {
		goto N
	}
M:
	bY = Fn2691(m, d, h)
	a = m.M
	T = bY
q:
	if -1 < T {
		goto B
	}
	b7 = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = b8 + 88
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = b7
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = *(*int32)(unsafe.Add(a, uint32(i+200)))
	b9 = m.G0
	u = b9 - 16
	m.G0 = u
	ca = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if ca != 19646544 {
		goto O
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if a7 != -1 {
		bg = a7
		goto r
	}
O:
	a8 = Fn2347(m, t)
	a = m.M
	if a8 != -1 {
		bg = a8
		goto r
	}
	n = Fn4477(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if cb == a9 {
		goto P
	}
	Fn4456(m, n)
	a = m.M
	v = -1
d:
	m.G0 = u + 16
	if 0 <= v {
		W = a5
		X = h
		goto p
	}
	bh = a5
	bi = h
	goto o
b:
	k = C
	goto I
F:
	at = Fn4590(m, 19637168, 2)
	a = m.M
	if at != 0 {
		f = at
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto s
	}
	Fn2323(m, j)
	a = m.M
s:
	P = 0
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		C = P
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		C = P
		goto b
	}
	Fn2323(m, g)
	a = m.M
	C = P
	goto b
n:
	bW = Fn1970(m, aL, q, aV)
	a = m.M
	s = bW
	goto c
L:
	aP = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if aP != 19614240 {
		goto Q
	}
	aR = 17017318
	aS = aO
R:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	bV = Fn4454(m, aS, aR, r)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		s = -1
		goto c
	}
	R = -1
	aU = aT + R
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	if aU != 0 {
		s = R
		goto c
	}
	Fn2323(m, l)
	a = m.M
	s = R
	goto c
Q:
	bT = Fn2866(m, aP, 19614240)
	a = m.M
	if bT != 0 {
		goto S
	}
	aQ = 17017359
T:
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = aQ
	aS = bU
	goto R
S:
	aQ = 17017318
	goto T
N:
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aX == 19635216 {
		goto U
	}
	bZ = Fn2866(m, aX, 19635216)
	a = m.M
	if bZ == 0 {
		goto t
	}
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0 != 1 {
		goto t
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if b1 != 19635216 {
		goto g
	}
	b2 = Fn4594(m, d)
	a = m.M
	if b2 != 0 {
		goto g
	}
	b3 = Fn4594(m, h)
	a = m.M
	if b3 == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+3836)))
	a0 = aZ + 4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	S = d + -8
	*(*int32)(unsafe.Add(a, uint32(a1))) = S
	a2 = d + -4
	b4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 | b4&3
	a3 = aY + 3824
	b5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a0))) = S
g:
	b6 = Fn2691(m, d, h)
	a = m.M
	T = b6
	goto q
t:
	Fn4503(m, 16937459, 3121)
	a = m.M
	T = -1
	goto q
r:
	cf = Fn1970(m, a6, t, bg)
	a = m.M
	v = cf
	goto d
P:
	ba = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if ba != 19614240 {
		goto V
	}
	bc = 17017318
	bd = a9
W:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	ce = Fn4454(m, bd, bc, u)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		v = -1
		goto d
	}
	U = -1
	bf = be + U
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		v = U
		goto d
	}
	Fn2323(m, n)
	a = m.M
	v = U
	goto d
V:
	cc = Fn2866(m, ba, 19614240)
	a = m.M
	if cc != 0 {
		goto X
	}
	bb = 17017359
Y:
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = bb
	bd = cd
	goto W
X:
	bb = 17017318
	goto Y
}
func Fn8450(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, bi, d, al, bj, bk, am, bl, bm, bn, bo, H, bp, e, an, bq int32
	var br, ao, bs, bt, bu, bv, I, bw, f, ap, bx, by, aq, bz, bA, bB int32
	var bC, J, bD, g, ar, bE, bF, as, bG, bH, bI, bJ, K, bK, h, at int32
	var bL, bM, au, bN, bO, bP, bQ, L, bR, i, av, bS, bT, aw, bU, bV int32
	var bW, bX, N, bY, j, ax, bZ, b0, ay, b1, b2, b3, b4, O, b5, k int32
	var az, b6, b7, aA, b8, b9, ca, cb, P, cc, l, aB, cd, ce, aC, cf int32
	var cg, ch, ci, Q, cj, n, aD, ck, cl, aE, cm, cn, co, cp, R, cq int32
	var o, aF, cr, cs, aG, ct, cu, cv, cw, S, cx, p, aH, cy, cz, aI int32
	var cA, cB, cC, cD, T, cE, q, aJ, cF, cG, aK, cH, cI, cJ, cK, U int32
	var cL, r, aL, cM, cN, aM, cO, cP, cQ, cR, V, cS, s, aN, cT, cU int32
	var aO, cV, cW, cX, cY, W, cZ, t, aP, c0, c1, aQ, c2, c3, c4, c5 int32
	var X, c6, u, aR, c7, c8, aS, c9, da, db, dc, Y, dd, v, aT, de int32
	var df, aU, dg, dh, di, dj, Z, dk, w, aV, dl, dm, aW, dn, do, dp int32
	var dq, aa, dr, x, aX, ds, dt, aY, du, dv, dw, dx, ab, dy, y, aZ int32
	var dz, dA, a0, dB, dC, dD, dE, ac, dF, z, a1, dG, dH, a2, dI, dJ int32
	var dK, dL, ad, a3, dM, A, a4, dN, dO, a5, dP, dQ, dR, dS, ae, dT int32
	var B, a6, dU, dV, a7, dW, dX, dY, dZ, af, d0, C, a8, d1, d2, a9 int32
	var d3, d4, d5, d6, ag, d7, D, ba, d8, d9, bb, ea, eb, ec, ed, ah int32
	var ee, E, bc, ef, eg, bd, eh, ei, ej, ek, ai, el, F, be, em, en int32
	var bf, eo, ep, eq, er, aj, es, G, bg, et, eu, bh, ev, ew, ex, ey int32
	var ak, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bn, bu, bB, bI, bP, bW, b3, ca, ch, co, cv, cC, cJ, cQ, cX, c4
	_, _, _, _, _, _, _, _, _, _, _, _, _ = db, di, dp, dw, dD, dK, dR, dY, d5, ec, ej, eq, ex
	c = -1
	bi = m.G0
	d = bi - 16
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if al == 19619052 {
		goto b
	}
	bj = Fn2866(m, al, 19619052)
	a = m.M
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bk, 16899825)
	a = m.M
	H = -1
c:
	m.G0 = d + 16
	if H < 0 {
		b = c
		goto a
	}
	bp = m.G0
	e = bp - 16
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if an == 19619052 {
		goto d
	}
	bq = Fn2866(m, an, 19619052)
	a = m.M
	if bq != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, br, 16899825)
	a = m.M
	I = -1
e:
	m.G0 = e + 16
	if I < 0 {
		b = c
		goto a
	}
	bw = m.G0
	f = bw - 16
	m.G0 = f
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ap == 19619052 {
		goto f
	}
	bx = Fn2866(m, ap, 19619052)
	a = m.M
	if bx != 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, by, 16899825)
	a = m.M
	J = -1
g:
	m.G0 = f + 16
	if J < 0 {
		b = c
		goto a
	}
	bD = m.G0
	g = bD - 16
	m.G0 = g
	ar = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ar == 19619052 {
		goto h
	}
	bE = Fn2866(m, ar, 19619052)
	a = m.M
	if bE != 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bF, 16899825)
	a = m.M
	K = -1
i:
	m.G0 = g + 16
	if K < 0 {
		b = c
		goto a
	}
	bK = m.G0
	h = bK - 16
	m.G0 = h
	at = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if at == 19619052 {
		goto j
	}
	bL = Fn2866(m, at, 19619052)
	a = m.M
	if bL != 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bM, 16899825)
	a = m.M
	L = -1
k:
	m.G0 = h + 16
	if L < 0 {
		b = c
		goto a
	}
	bR = m.G0
	i = bR - 16
	m.G0 = i
	av = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if av == 19619052 {
		goto l
	}
	bS = Fn2866(m, av, 19619052)
	a = m.M
	if bS != 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, bT, 16899825)
	a = m.M
	N = -1
m:
	m.G0 = i + 16
	if N < 0 {
		b = c
		goto a
	}
	bY = m.G0
	j = bY - 16
	m.G0 = j
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ax == 19619052 {
		goto n
	}
	bZ = Fn2866(m, ax, 19619052)
	a = m.M
	if bZ != 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, b0, 16899825)
	a = m.M
	O = -1
o:
	m.G0 = j + 16
	if O < 0 {
		b = c
		goto a
	}
	b5 = m.G0
	k = b5 - 16
	m.G0 = k
	az = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if az == 19619052 {
		goto p
	}
	b6 = Fn2866(m, az, 19619052)
	a = m.M
	if b6 != 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, b7, 16899825)
	a = m.M
	P = -1
q:
	m.G0 = k + 16
	if P < 0 {
		b = c
		goto a
	}
	cc = m.G0
	l = cc - 16
	m.G0 = l
	aB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aB == 19619052 {
		goto r
	}
	cd = Fn2866(m, aB, 19619052)
	a = m.M
	if cd != 0 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ce, 16899825)
	a = m.M
	Q = -1
s:
	m.G0 = l + 16
	if Q < 0 {
		b = c
		goto a
	}
	cj = m.G0
	n = cj - 16
	m.G0 = n
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aD == 19619052 {
		goto t
	}
	ck = Fn2866(m, aD, 19619052)
	a = m.M
	if ck != 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cl, 16899825)
	a = m.M
	R = -1
u:
	m.G0 = n + 16
	if R < 0 {
		b = c
		goto a
	}
	cq = m.G0
	o = cq - 16
	m.G0 = o
	aF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aF == 19619052 {
		goto v
	}
	cr = Fn2866(m, aF, 19619052)
	a = m.M
	if cr != 0 {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cs, 16899825)
	a = m.M
	S = -1
w:
	m.G0 = o + 16
	if S < 0 {
		b = c
		goto a
	}
	cx = m.G0
	p = cx - 16
	m.G0 = p
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aH == 19619052 {
		goto x
	}
	cy = Fn2866(m, aH, 19619052)
	a = m.M
	if cy != 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cz, 16899825)
	a = m.M
	T = -1
y:
	m.G0 = p + 16
	if T < 0 {
		b = c
		goto a
	}
	cE = m.G0
	q = cE - 16
	m.G0 = q
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aJ == 19619052 {
		goto z
	}
	cF = Fn2866(m, aJ, 19619052)
	a = m.M
	if cF != 0 {
		goto z
	}
	cG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cG, 16899825)
	a = m.M
	U = -1
A:
	m.G0 = q + 16
	if U < 0 {
		b = c
		goto a
	}
	cL = m.G0
	r = cL - 16
	m.G0 = r
	aL = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aL == 19619052 {
		goto B
	}
	cM = Fn2866(m, aL, 19619052)
	a = m.M
	if cM != 0 {
		goto B
	}
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cN, 16899825)
	a = m.M
	V = -1
C:
	m.G0 = r + 16
	if V < 0 {
		b = c
		goto a
	}
	cS = m.G0
	s = cS - 16
	m.G0 = s
	aN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aN == 19619052 {
		goto D
	}
	cT = Fn2866(m, aN, 19619052)
	a = m.M
	if cT != 0 {
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, cU, 16899825)
	a = m.M
	W = -1
E:
	m.G0 = s + 16
	if W < 0 {
		b = c
		goto a
	}
	cZ = m.G0
	t = cZ - 16
	m.G0 = t
	aP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aP == 19619052 {
		goto F
	}
	c0 = Fn2866(m, aP, 19619052)
	a = m.M
	if c0 != 0 {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, c1, 16899825)
	a = m.M
	X = -1
G:
	m.G0 = t + 16
	if X < 0 {
		b = c
		goto a
	}
	c6 = m.G0
	u = c6 - 16
	m.G0 = u
	aR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aR == 19619052 {
		goto H
	}
	c7 = Fn2866(m, aR, 19619052)
	a = m.M
	if c7 != 0 {
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, c8, 16899825)
	a = m.M
	Y = -1
I:
	m.G0 = u + 16
	if Y < 0 {
		b = c
		goto a
	}
	dd = m.G0
	v = dd - 16
	m.G0 = v
	aT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aT == 19619052 {
		goto J
	}
	de = Fn2866(m, aT, 19619052)
	a = m.M
	if de != 0 {
		goto J
	}
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, df, 16899825)
	a = m.M
	Z = -1
K:
	m.G0 = v + 16
	if Z < 0 {
		b = c
		goto a
	}
	dk = m.G0
	w = dk - 16
	m.G0 = w
	aV = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aV == 19619052 {
		goto L
	}
	dl = Fn2866(m, aV, 19619052)
	a = m.M
	if dl != 0 {
		goto L
	}
	dm = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, dm, 16899825)
	a = m.M
	aa = -1
M:
	m.G0 = w + 16
	if aa < 0 {
		b = c
		goto a
	}
	dr = m.G0
	x = dr - 16
	m.G0 = x
	aX = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aX == 19619052 {
		goto N
	}
	ds = Fn2866(m, aX, 19619052)
	a = m.M
	if ds != 0 {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, dt, 16899825)
	a = m.M
	ab = -1
O:
	m.G0 = x + 16
	if ab < 0 {
		b = c
		goto a
	}
	dy = m.G0
	y = dy - 16
	m.G0 = y
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aZ == 19619052 {
		goto P
	}
	dz = Fn2866(m, aZ, 19619052)
	a = m.M
	if dz != 0 {
		goto P
	}
	dA = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, dA, 16899825)
	a = m.M
	ac = -1
Q:
	m.G0 = y + 16
	if ac < 0 {
		b = c
		goto a
	}
	dF = m.G0
	z = dF - 16
	m.G0 = z
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a1 == 19619052 {
		goto R
	}
	dG = Fn2866(m, a1, 19619052)
	a = m.M
	if dG != 0 {
		goto R
	}
	dH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, dH, 16899825)
	a = m.M
	ad = -1
S:
	m.G0 = z + 16
	if ad < 0 {
		b = c
		goto a
	}
	a3 = 19619052
	dM = m.G0
	A = dM - 16
	m.G0 = A
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a4 == a3 {
		goto T
	}
	dN = Fn2866(m, a4, 19619052)
	a = m.M
	if dN != 0 {
		goto T
	}
	dO = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, dO, 16899825)
	a = m.M
	ae = -1
U:
	m.G0 = A + 16
	if ae < 0 {
		b = c
		goto a
	}
	dT = m.G0
	B = dT - 16
	m.G0 = B
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a6 == 19619052 {
		goto V
	}
	dU = Fn2866(m, a6, 19619052)
	a = m.M
	if dU != 0 {
		goto V
	}
	dV = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, dV, 16899825)
	a = m.M
	af = -1
W:
	m.G0 = B + 16
	if af < 0 {
		b = c
		goto a
	}
	d0 = m.G0
	C = d0 - 16
	m.G0 = C
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a8 == 19619052 {
		goto X
	}
	d1 = Fn2866(m, a8, 19619052)
	a = m.M
	if d1 != 0 {
		goto X
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, d2, 16899825)
	a = m.M
	ag = -1
Y:
	m.G0 = C + 16
	if ag < 0 {
		b = c
		goto a
	}
	d7 = m.G0
	D = d7 - 16
	m.G0 = D
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ba == 19619052 {
		goto Z
	}
	d8 = Fn2866(m, ba, 19619052)
	a = m.M
	if d8 != 0 {
		goto Z
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, d9, 16899825)
	a = m.M
	ah = -1
aa:
	m.G0 = D + 16
	if ah < 0 {
		b = c
		goto a
	}
	ee = m.G0
	E = ee - 16
	m.G0 = E
	bc = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bc == 19619052 {
		goto ab
	}
	ef = Fn2866(m, bc, 19619052)
	a = m.M
	if ef != 0 {
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, eg, 16899825)
	a = m.M
	ai = -1
ac:
	m.G0 = E + 16
	if ai < 0 {
		b = c
		goto a
	}
	el = m.G0
	F = el - 16
	m.G0 = F
	be = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if be == 19619052 {
		goto ad
	}
	em = Fn2866(m, be, 19619052)
	a = m.M
	if em != 0 {
		goto ad
	}
	en = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, en, 16899825)
	a = m.M
	aj = -1
ae:
	m.G0 = F + 16
	if aj < 0 {
		b = c
		goto a
	}
	es = m.G0
	G = es - 16
	m.G0 = G
	bg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if bg == 19619052 {
		goto af
	}
	et = Fn2866(m, bg, 19619052)
	a = m.M
	if et != 0 {
		goto af
	}
	eu = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, eu, 16899825)
	a = m.M
	ak = -1
ag:
	m.G0 = G + 16
	b = ak >> 31
a:
	return b
b:
	am = Fn2277(m, l0)
	a = m.M
	if am == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[8]))
		bm = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = bm
		bn = Fn4454(m, bl, 16940840, d)
		a = m.M
		H = -1
		goto c
	}
	bo = Fn2031(m, am, 16894380, 19602000)
	a = m.M
	H = bo
	goto c
d:
	ao = Fn2277(m, l0)
	a = m.M
	if ao == 0 {
		bs = *(*int32)(unsafe.Add(a, _consts[8]))
		bt = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e))) = bt
		bu = Fn4454(m, bs, 16940840, e)
		a = m.M
		I = -1
		goto e
	}
	bv = Fn2031(m, ao, 16894458, 19618264)
	a = m.M
	I = bv
	goto e
f:
	aq = Fn2277(m, l0)
	a = m.M
	if aq == 0 {
		bz = *(*int32)(unsafe.Add(a, _consts[8]))
		bA = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(f))) = bA
		bB = Fn4454(m, bz, 16940840, f)
		a = m.M
		J = -1
		goto g
	}
	bC = Fn2031(m, aq, 16894727, 19618264)
	a = m.M
	J = bC
	goto g
h:
	as = Fn2277(m, l0)
	a = m.M
	if as == 0 {
		bG = *(*int32)(unsafe.Add(a, _consts[8]))
		bH = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = bH
		bI = Fn4454(m, bG, 16940840, g)
		a = m.M
		K = -1
		goto i
	}
	bJ = Fn2031(m, as, 16894649, 19576388)
	a = m.M
	K = bJ
	goto i
j:
	au = Fn2277(m, l0)
	a = m.M
	if au == 0 {
		bN = *(*int32)(unsafe.Add(a, _consts[8]))
		bO = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(h))) = bO
		bP = Fn4454(m, bN, 16940840, h)
		a = m.M
		L = -1
		goto k
	}
	bQ = Fn2031(m, au, 16894584, 19576648)
	a = m.M
	L = bQ
	goto k
l:
	aw = Fn2277(m, l0)
	a = m.M
	if aw == 0 {
		bU = *(*int32)(unsafe.Add(a, _consts[8]))
		bV = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(i))) = bV
		bW = Fn4454(m, bU, 16940840, i)
		a = m.M
		N = -1
		goto m
	}
	bX = Fn2031(m, aw, 16894354, 19579924)
	a = m.M
	N = bX
	goto m
n:
	ay = Fn2277(m, l0)
	a = m.M
	if ay == 0 {
		b1 = *(*int32)(unsafe.Add(a, _consts[8]))
		b2 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(j))) = b2
		b3 = Fn4454(m, b1, 16940840, j)
		a = m.M
		O = -1
		goto o
	}
	b4 = Fn2031(m, ay, 16894672, 19578504)
	a = m.M
	O = b4
	goto o
p:
	aA = Fn2277(m, l0)
	a = m.M
	if aA == 0 {
		b8 = *(*int32)(unsafe.Add(a, _consts[8]))
		b9 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = b9
		ca = Fn4454(m, b8, 16940840, k)
		a = m.M
		P = -1
		goto q
	}
	cb = Fn2031(m, aA, 16894625, 19601172)
	a = m.M
	P = cb
	goto q
r:
	aC = Fn2277(m, l0)
	a = m.M
	if aC == 0 {
		cf = *(*int32)(unsafe.Add(a, _consts[8]))
		cg = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = cg
		ch = Fn4454(m, cf, 16940840, l)
		a = m.M
		Q = -1
		goto s
	}
	ci = Fn2031(m, aC, 16894256, 19635696)
	a = m.M
	Q = ci
	goto s
t:
	aE = Fn2277(m, l0)
	a = m.M
	if aE == 0 {
		cm = *(*int32)(unsafe.Add(a, _consts[8]))
		cn = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(n))) = cn
		co = Fn4454(m, cm, 16940840, n)
		a = m.M
		R = -1
		goto u
	}
	cp = Fn2031(m, aE, 16894639, 19605132)
	a = m.M
	R = cp
	goto u
v:
	aG = Fn2277(m, l0)
	a = m.M
	if aG == 0 {
		ct = *(*int32)(unsafe.Add(a, _consts[8]))
		cu = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(o))) = cu
		cv = Fn4454(m, ct, 16940840, o)
		a = m.M
		S = -1
		goto w
	}
	cw = Fn2031(m, aG, 16894124, 19604592)
	a = m.M
	S = cw
	goto w
x:
	aI = Fn2277(m, l0)
	a = m.M
	if aI == 0 {
		cA = *(*int32)(unsafe.Add(a, _consts[8]))
		cB = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = cB
		cC = Fn4454(m, cA, 16940840, p)
		a = m.M
		T = -1
		goto y
	}
	cD = Fn2031(m, aI, 16894561, 19605664)
	a = m.M
	T = cD
	goto y
z:
	aK = Fn2277(m, l0)
	a = m.M
	if aK == 0 {
		cH = *(*int32)(unsafe.Add(a, _consts[8]))
		cI = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(q))) = cI
		cJ = Fn4454(m, cH, 16940840, q)
		a = m.M
		U = -1
		goto A
	}
	cK = Fn2031(m, aK, 16894385, 19600612)
	a = m.M
	U = cK
	goto A
B:
	aM = Fn2277(m, l0)
	a = m.M
	if aM == 0 {
		cO = *(*int32)(unsafe.Add(a, _consts[8]))
		cP = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(r))) = cP
		cQ = Fn4454(m, cO, 16940840, r)
		a = m.M
		V = -1
		goto C
	}
	cR = Fn2031(m, aM, 16823157, 19600108)
	a = m.M
	V = cR
	goto C
D:
	aO = Fn2277(m, l0)
	a = m.M
	if aO == 0 {
		cV = *(*int32)(unsafe.Add(a, _consts[8]))
		cW = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(s))) = cW
		cX = Fn4454(m, cV, 16940840, s)
		a = m.M
		W = -1
		goto E
	}
	cY = Fn2031(m, aO, 16894290, 19580476)
	a = m.M
	W = cY
	goto E
F:
	aQ = Fn2277(m, l0)
	a = m.M
	if aQ == 0 {
		c2 = *(*int32)(unsafe.Add(a, _consts[8]))
		c3 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(t))) = c3
		c4 = Fn4454(m, c2, 16940840, t)
		a = m.M
		X = -1
		goto G
	}
	c5 = Fn2031(m, aQ, 16894764, 19605664)
	a = m.M
	X = c5
	goto G
H:
	aS = Fn2277(m, l0)
	a = m.M
	if aS == 0 {
		c9 = *(*int32)(unsafe.Add(a, _consts[8]))
		da = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(u))) = da
		db = Fn4454(m, c9, 16940840, u)
		a = m.M
		Y = -1
		goto I
	}
	dc = Fn2031(m, aS, 16894216, 19608144)
	a = m.M
	Y = dc
	goto I
J:
	aU = Fn2277(m, l0)
	a = m.M
	if aU == 0 {
		dg = *(*int32)(unsafe.Add(a, _consts[8]))
		dh = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(v))) = dh
		di = Fn4454(m, dg, 16940840, v)
		a = m.M
		Z = -1
		goto K
	}
	dj = Fn2031(m, aU, 16894145, 19581728)
	a = m.M
	Z = dj
	goto K
L:
	aW = Fn2277(m, l0)
	a = m.M
	if aW == 0 {
		dn = *(*int32)(unsafe.Add(a, _consts[8]))
		do = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(w))) = do
		dp = Fn4454(m, dn, 16940840, w)
		a = m.M
		aa = -1
		goto M
	}
	dq = Fn2031(m, aW, 16894333, 19580204)
	a = m.M
	aa = dq
	goto M
N:
	aY = Fn2277(m, l0)
	a = m.M
	if aY == 0 {
		du = *(*int32)(unsafe.Add(a, _consts[8]))
		dv = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = dv
		dw = Fn4454(m, du, 16940840, x)
		a = m.M
		ab = -1
		goto O
	}
	dx = Fn2031(m, aY, 16894359, 19579712)
	a = m.M
	ab = dx
	goto O
P:
	a0 = Fn2277(m, l0)
	a = m.M
	if a0 == 0 {
		dB = *(*int32)(unsafe.Add(a, _consts[8]))
		dC = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(y))) = dC
		dD = Fn4454(m, dB, 16940840, y)
		a = m.M
		ac = -1
		goto Q
	}
	dE = Fn2031(m, a0, 16894734, 19577000)
	a = m.M
	ac = dE
	goto Q
R:
	a2 = Fn2277(m, l0)
	a = m.M
	if a2 == 0 {
		dI = *(*int32)(unsafe.Add(a, _consts[8]))
		dJ = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(z))) = dJ
		dK = Fn4454(m, dI, 16940840, z)
		a = m.M
		ad = -1
		goto S
	}
	dL = Fn2031(m, a2, 16894413, 19581192)
	a = m.M
	ad = dL
	goto S
T:
	a5 = Fn2277(m, l0)
	a = m.M
	if a5 == 0 {
		dP = *(*int32)(unsafe.Add(a, _consts[8]))
		dQ = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(A))) = dQ
		dR = Fn4454(m, dP, 16940840, A)
		a = m.M
		ae = -1
		goto U
	}
	dS = Fn2031(m, a5, 16894661, a3)
	a = m.M
	ae = dS
	goto U
V:
	a7 = Fn2277(m, l0)
	a = m.M
	if a7 == 0 {
		dW = *(*int32)(unsafe.Add(a, _consts[8]))
		dX = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(B))) = dX
		dY = Fn4454(m, dW, 16940840, B)
		a = m.M
		af = -1
		goto W
	}
	dZ = Fn2031(m, a7, 16894616, 19619832)
	a = m.M
	af = dZ
	goto W
X:
	a9 = Fn2277(m, l0)
	a = m.M
	if a9 == 0 {
		d3 = *(*int32)(unsafe.Add(a, _consts[8]))
		d4 = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(C))) = d4
		d5 = Fn4454(m, d3, 16940840, C)
		a = m.M
		ag = -1
		goto Y
	}
	d6 = Fn2031(m, a9, 16894745, 19620224)
	a = m.M
	ag = d6
	goto Y
Z:
	bb = Fn2277(m, l0)
	a = m.M
	if bb == 0 {
		ea = *(*int32)(unsafe.Add(a, _consts[8]))
		eb = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(D))) = eb
		ec = Fn4454(m, ea, 16940840, D)
		a = m.M
		ah = -1
		goto aa
	}
	ed = Fn2031(m, bb, 16913470, 19619432)
	a = m.M
	ah = ed
	goto aa
ab:
	bd = Fn2277(m, l0)
	a = m.M
	if bd == 0 {
		eh = *(*int32)(unsafe.Add(a, _consts[8]))
		ei = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(E))) = ei
		ej = Fn4454(m, eh, 16940840, E)
		a = m.M
		ai = -1
		goto ac
	}
	ek = Fn2031(m, bd, 16894602, 19851308)
	a = m.M
	ai = ek
	goto ac
ad:
	bf = Fn2277(m, l0)
	a = m.M
	if bf == 0 {
		eo = *(*int32)(unsafe.Add(a, _consts[8]))
		ep = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(F))) = ep
		eq = Fn4454(m, eo, 16940840, F)
		a = m.M
		aj = -1
		goto ae
	}
	er = Fn2031(m, bf, 16894574, 19648964)
	a = m.M
	aj = er
	goto ae
af:
	bh = Fn2277(m, l0)
	a = m.M
	if bh == 0 {
		ev = *(*int32)(unsafe.Add(a, _consts[8]))
		ew = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(G))) = ew
		ex = Fn4454(m, ev, 16940840, G)
		a = m.M
		ak = -1
		goto ag
	}
	ey = Fn2031(m, bh, 16894311, 19580768)
	a = m.M
	ak = ey
	goto ag
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, au, b, B, av, k, C, aw, ax, ay, az, aA, aB, D, E, aC int32
	var aD, F, aE, aF, G, aG, l, aH, r, aI, H, I, s, J, K, aJ int32
	var t, aK, L, aL, aM, aN, aO, n, u, N, aP, O, aQ, P, Q, R int32
	var aR, o, g, S, aS, v, T, U, aT, aU, aV, aW, V, aX, aY, aZ int32
	var j, W, X, e, Y, a0, Z, a1, aa, a2, a3, a4, ab, ac, ad, ae int32
	var a5, p, q, a6, a7, af, f, ag, ah, ai, aj, ak, w, al, a8, am int32
	var a9, h, ba, c, an, ao, bb, x, ap, aq, y, ar, z, as, A, at int32
	var d int32
	_, _, _ = aO, aZ, a4
	i = 0
	au = m.G0
	b = au - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	B = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	av = m.G0
	k = av - B
	m.G0 = k
	if l1 == i {
		goto c
	}
	C = 4
	aw = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ax&C == 0 {
		goto c
	}
	if l2 == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+84)))
	if az&536870912 == 0 {
		goto c
	}
i:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	aA = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = Fn4610(m, l1+16, aA, l2, 0, 16905336, 19922080, k+12)
	a = m.M
	D = aB
j:
	m.G0 = k + 16
	if D == 0 {
		d = i
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E != 0 {
		goto k
	}
	F = 0
l:
	if F != 0 {
		goto m
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, aF, 16904237)
	a = m.M
	d = aE
a:
	m.G0 = b + 32
	return d
c:
	Fn4503(m, 16938006, 1435)
	a = m.M
	D = 0
	goto j
m:
	G = 19920880
	aG = m.G0
	l = aG - 16
	m.G0 = l
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aH&2 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if r == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if aI == G {
		n = r
		goto f
	}
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if I < 2 {
		goto e
	}
	s = H + 20
	J = I + -1
o:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(K+85))))
	if aJ&2 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(K+448)))
	if t == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t+44)))
	if aK == G {
		n = t
		goto f
	}
g:
	L = J + -1
	if L != 0 {
		s = s + 4
		J = L
		goto o
	}
e:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[6]))
	aO = Fn4454(m, aN, 16899538, l)
	a = m.M
	n = aM
f:
	m.G0 = l + 16
	if n == 0 {
		d = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if u == 0 {
		d = i
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N != 19619644 {
		goto p
	}
	ad = 4266
	ae = -1
q:
	a5 = 0
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	if q == a5 {
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56]))) = a7 + -1
	Fn2386(m, q)
	a = m.M
	f = q
s:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3836)))
	aj = ai + 4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	w = f + -8
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	al = f + -4
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak | a8&3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = ag
	*(*int32)(unsafe.Add(a, uint32(f+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = ag
	am = ah + 3824
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	h = f
t:
	if h == 0 {
		d = i
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if c != 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if an <= 1073741823 {
		goto v
	}
	d = 0
	goto a
k:
	aC = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+64)))
	F = base.B2i32(aD != 0)
	goto l
p:
	aP = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aP+48)))
	if O != 0 {
		goto w
	}
	P = 0
x:
	if P == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	aR = m.G0
	o = aR - 16
	m.G0 = o
	g = Fn509(m, Q)
	a = m.M
	if g != 0 {
		goto z
	}
	e = -1
d:
	m.G0 = o + 16
	if e != -1 {
		goto A
	}
	Y = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(a0+88)))
	if Z == Y {
		aa = Y
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	aa = a1
B:
	if aa != 0 {
		d = 0
		goto a
	}
A:
	a4 = base.B2i32(e < 1)
	if e < 1 {
		goto C
	}
	ab = 4268
D:
	if e < 1 {
		goto E
	}
	ac = e
F:
	ad = ab
	ae = ac
	goto q
y:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, a3, 16895603)
	a = m.M
	d = a2
	goto a
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(O+132)))
	P = base.B2i32(aQ != 0)
	goto x
z:
	S = Fn1792(m, g)
	a = m.M
	if S != -1 {
		j = S
		goto h
	}
	aS = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if T == aS {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if U == 0 {
		goto b
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	aV = Fn4470(m, U, aU)
	a = m.M
	if aV == aT {
		goto b
	}
	Fn4460(m, v)
	a = m.M
	if R != 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aW&3 == 2 {
		goto H
	}
	V = 2147483647
I:
	j = V
h:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		e = j
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		e = j
		goto d
	}
	Fn2323(m, g)
	a = m.M
	e = j
	goto d
b:
	j = -1
	goto h
G:
	aX = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	aZ = Fn4459(m, v, R, 16846570, o)
	a = m.M
	goto b
H:
	V = -2147483648
	goto I
C:
	ab = 4267
	goto D
E:
	ac = 0
	goto F
r:
	af = Fn4588(m, 19611248)
	a = m.M
	if af != 0 {
		f = af
		goto s
	}
	Fn1928(m, 19614452)
	a = m.M
	h = 0
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = h
	*(*int32)(unsafe.Add(a, uint32(c+28))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+12))) = c
	*(*int32)(unsafe.Add(a, uint32(c+8))) = c
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bb
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ap + 1
J:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c+52))) = aq
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aq
	*(*int32)(unsafe.Add(a, uint32(c+44))) = x
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ae
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = y
	z = *(*int32)(unsafe.Add(a, uint32(u+20)))
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = as + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c+60))) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = at + 1
M:
	*(*int64)(unsafe.Add(a, uint32(c+68))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+64))) = A
	d = c
	goto a
v:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		d = 0
		goto a
	}
	Fn2323(m, h)
	a = m.M
	d = 0
	goto a
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, aB, b, w, N, x, O, aC, c, n, P, d, aD, o, aE, aF int32
	var aG, y, Q, z, R, aH, aI, S, A, T, U, B, aJ, e, V, W int32
	var X, Y, C, Z, aa, p, aK, f, q, ab, g, aL, r, aM, aN, aO int32
	var D, ac, E, ad, aP, aQ, ae, af, aR, h, s, ag, i, aS, t, aT int32
	var aU, aV, F, ah, G, ai, aW, aX, aj, aY, j, u, ak, k, aZ, v int32
	var a0, a1, a2, H, al, I, am, a3, a4, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, ax, J, l, ay, K, az, aA int64
	var a5, a6, a7, a8, a9, ba, bb, bc int64
	L = 0
	aB = m.G0
	b = aB - 416
	m.G0 = b
	base.MemoryFill(m, b+16, L, int32(128))
	ao = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ao
	ap = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ap
	aq = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aq
	ar = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ar
	as = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = as
	at = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = at
	au = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = au
	av = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(l1&255|l5<<8&65280|16842752) ^ av
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 128
	if l5 == L {
		goto f
	}
	if 127 < uint32(l5) {
		goto g
	}
	w = 128 - l5
h:
	if w == 0 {
		goto i
	}
	base.MemoryFill(m, b+288+l5, int32(0), w)
i:
	if l5 == 0 {
		goto j
	}
	base.MemoryCopy(m, b+288, l4, l5)
j:
	N = 16
	x = 0
	aw = 128
	O = b + 288
	Fn8830(m, b+N, b+144, base.B2i32(l3 == x), x, aw, 0, O)
	a = m.M
	aC = m.G0
	c = aC - N
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	n = base.I32_wrap_i64(aw)
	if n == x {
		goto a
	}
	P = n & 3
	if uint32(n) < 4 {
		Q = 0
		goto k
	}
	d = 0
l:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+d))) = uint8(o)
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aE+d+1))) = uint8(o)
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aF+d+2))) = uint8(o)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(aG+d+3))) = uint8(o)
	y = d + 4
	if n&-4 != y {
		d = y
		goto l
	}
	if P == 0 {
		goto a
	}
	Q = y
k:
	z = Q
	R = P
m:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+z))) = uint8(aI)
	S = R + -1
	if S != 0 {
		z = z + 1
		R = S
		goto m
	}
a:
	if l3 != 0 {
		A = b + 272
		goto b
	}
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	if l1 == 0 {
		goto o
	}
	base.MemoryCopy(m, l0, b+288, l1)
o:
	aK = m.G0
	f = aK - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b + 288
	q = base.I32_wrap_i64(int64(64))
	if q == 0 {
		goto c
	}
	ab = q & 3
	if uint32(q) < 4 {
		ac = 0
		goto p
	}
	g = 0
q:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+g))) = uint8(r)
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(aM+g+1))) = uint8(r)
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(aN+g+2))) = uint8(r)
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*uint8)(unsafe.Add(a, uint32(aO+g+3))) = uint8(r)
	D = g + 4
	if q&-4 != D {
		g = D
		goto q
	}
	if ab == 0 {
		goto c
	}
	ac = D
p:
	E = ac
	ad = ab
r:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(aP+E))) = uint8(aQ)
	ae = ad + -1
	if ae != 0 {
		E = E + 1
		ad = ae
		goto r
	}
c:
	af = 16
	aR = m.G0
	h = aR - af
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + af
	s = base.I32_wrap_i64(int64(128))
	if s == 0 {
		goto d
	}
	ag = s & 3
	if uint32(s) < 4 {
		ah = 0
		goto s
	}
	i = 0
t:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(aS+i))) = uint8(t)
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aT+i+1))) = uint8(t)
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aU+i+2))) = uint8(t)
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(aV+i+3))) = uint8(t)
	F = i + 4
	if s&-4 != F {
		i = F
		goto t
	}
	if ag == 0 {
		goto d
	}
	ah = F
s:
	G = ah
	ai = ag
u:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+G))) = uint8(aX)
	aj = ai + -1
	if aj != 0 {
		G = G + 1
		ai = aj
		goto u
	}
d:
	aY = m.G0
	j = aY - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + 144
	u = base.I32_wrap_i64(int64(128))
	if u == 0 {
		goto e
	}
	ak = u & 3
	if uint32(u) < 4 {
		al = 0
		goto v
	}
	k = 0
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+k))) = uint8(v)
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(a0+k+1))) = uint8(v)
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(a1+k+2))) = uint8(v)
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(a2+k+3))) = uint8(v)
	H = k + 4
	if u&-4 != H {
		k = H
		goto w
	}
	if ak == 0 {
		goto e
	}
	al = H
v:
	I = al
	am = ak
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+I))) = uint8(a4)
	an = am + -1
	if an != 0 {
		I = I + 1
		am = an
		goto x
	}
e:
	m.G0 = b + 416
	return
b:
	J = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	l = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	T = b + 16
	U = b + 144
	B = 0
	aJ = m.G0
	e = aJ - 128
	m.G0 = e
	V = int32(uint32(l3) >> 7)
	W = l3 & 127
	X = base.B2i32(W == B) & base.B2i32(V != B)
	Y = V - X
	if Y == B {
		goto y
	}
	C = l2
	ay = 0
z:
	Z = 0
	K = ay + 128
	az = K&4294967168 + l
	Fn8830(m, T, U, Z, Z, az, int64(uint64(l&(az^-1))>>63)+J, C)
	a = m.M
	if base.I64_extend_i32_u(Y)<<7 != K {
		C = C + 128
		ay = K
		goto z
	}
y:
	aa = 128
	base.MemoryFill(m, e, int32(0), aa)
	if X != 0 {
		goto A
	}
	p = W
B:
	if p == 0 {
		goto C
	}
	base.MemoryCopy(m, e, l2+l3-p, p)
C:
	aA = l + base.I64_extend_i32_u(l3)
	Fn8830(m, T, U, 1, 0, aA, int64(uint64(l&(aA^-1))>>63)+J, e)
	a = m.M
	Fn8841(m, e, 128)
	a = m.M
	m.G0 = e + 128
	goto n
f:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ax
	A = b + 288
	goto b
g:
	w = 0
	goto h
A:
	p = aa
	goto B
}
func Fn8850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ax, b, E, s, t, F, G, u, ay, az, aA, H, I, aB, aC, aD int32
	var J, K, aE, aF, aG, L, N, aH, aI, aJ, O, v, w, P, Q, x int32
	var aK, aL, aM, R, S, aN, aO, aP, T, U, aQ, aR, aS, V, W, aT int32
	var aU, aV, X, k, aW, c, Y, aX, aY, aZ, g, l, y, a0, a1, Z int32
	var aa, ab, ac, ad, z, ae, af, ag, A, a2, d, ah, a3, a4, a5, h int32
	var n, B, a6, a7, ai, aj, ak, al, am, o, a8, e, an, a9, ba, bb int32
	var i, p, C, bc, bd, ao, ap, aq, ar, q, be, f, as, bf, bg, bh int32
	var j, r, D, bi, bj, at, au, av, aw int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	_, _, _, _ = a1, a7, bd, bj
	ax = m.G0
	b = ax - 544
	m.G0 = b
	E = 104
	base.MemoryFill(m, b+432, int32(0), E)
	if uint32(E) < uint32(l2) {
		goto v
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b+432, l1, l2)
e:
	base.MemoryFill(m, b+320, int32(54), int32(104))
	s = -104
w:
	t = b + 320 + s
	F = 104
	G = t + F
	u = b + 432 + s
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u+F))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aA = ay ^ az
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aA)
	H = 105
	I = t + H
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u+H))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aD = aB ^ aC
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aD)
	J = 106
	K = t + J
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u+J))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aG = aE ^ aF
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aG)
	L = 107
	N = t + L
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(u+L))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aJ)
	O = s + 4
	if O != 0 {
		s = O
		goto w
	}
	base.MemoryFill(m, b+208, int32(92), int32(104))
	v = -104
x:
	w = b + 208 + v
	P = 104
	Q = w + P
	x = b + 432 + v
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x+P))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aM)
	R = 105
	S = w + R
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x+R))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aP)
	T = 106
	U = w + T
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+T))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aS)
	V = 107
	W = w + V
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x+V))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aV)
	X = v + 4
	if X != 0 {
		v = X
		goto x
	}
	base.MemoryFill(m, b, int32(0), int32(200))
	if l4 != 0 {
		goto y
	}
	Fn8798(m, 10, b, b+320, 104)
	a = m.M
z:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	base.MemoryFill(m, b, int32(0), int32(200))
	o = b + 208
	a8 = m.G0
	e = a8 - 288
	m.G0 = e
	an = 2
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	bb = base.I32_div_u_s(1*a9, ba)
	i = 0
	p = o
	C = o
A:
	if uint32(bb) <= uint32(i) {
		goto B
	}
	base.MemoryFill(m, e+32, int32(0), int32(256))
	switch an {
	case 0, 5:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(e))) = 16938329
	bc = *(*int32)(unsafe.Add(a, _consts[69]))
	bd = Fn9489(m, bc, 17035231, e)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8813(m, b+432, l1, l2)
	a = m.M
	goto e
y:
	k = b + 320
	aW = m.G0
	c = aW - 288
	m.G0 = c
	Y = 2
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	aZ = base.I32_div_u_s(1*aX, aY)
	g = 0
	l = k
	y = k
H:
	if uint32(aZ) <= uint32(g) {
		goto I
	}
	base.MemoryFill(m, c+32, int32(0), int32(256))
	switch Y {
	case 0, 5:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(c))) = 16938329
	a0 = *(*int32)(unsafe.Add(a, _consts[69]))
	a1 = Fn9489(m, a0, 17035231, c)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ad = 104
	z = base.I32_div_u_s(l4, ad)
	ae = z + -1
	af = l4 - z*ad
	ag = base.B2i32(103 < uint32(l4)) & base.B2i32(af == 0)
	if ag != 0 {
		goto P
	}
	A = z
Q:
	a2 = m.G0
	d = a2 - 288
	m.G0 = d
	ah = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	a5 = base.I32_div_u_s(A*a3, a4)
	h = 0
	n = l3
	B = l3
R:
	if uint32(a5) <= uint32(h) {
		goto S
	}
	base.MemoryFill(m, d+32, int32(0), int32(256))
	switch ah {
	case 0, 5:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(d))) = 16938329
	a6 = *(*int32)(unsafe.Add(a, _consts[69]))
	a7 = Fn9489(m, a6, 17035231, d)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 288
	goto O
a:
	Fn8797(m, c+32, b)
	a = m.M
	g = g + 1
	l = l + 136
	y = y + 144
	goto H
Y:
	base.MemoryCopy(m, c+32, l, int32(136))
	goto a
f:
	base.MemoryCopy(m, c+32, ac, int32(168))
	goto a
N:
	ac = k + g*168
	goto f
g:
	base.MemoryCopy(m, c+32, ab, int32(72))
	goto a
M:
	ab = k + g*72
	goto g
h:
	base.MemoryCopy(m, c+32, aa, int32(104))
	goto a
L:
	aa = k + g*104
	goto h
i:
	base.MemoryCopy(m, c+32, Z, int32(144))
	goto a
K:
	Z = y
	goto i
J:
	switch Y {
	default:
		goto Y
	case 1:
		Z = k + g*136
		goto i
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
	}
	ac = l
	goto f
aa:
	ab = l
	goto g
Z:
	aa = l
	goto h
P:
	A = ae
	goto Q
ab:
	if ag != 0 {
		goto ac
	}
	am = af
ad:
	Fn8798(m, 10, b, l3+A*104, am)
	a = m.M
	goto z
S:
	m.G0 = d + 288
	goto ab
b:
	Fn8797(m, d+32, b)
	a = m.M
	h = h + 1
	n = n + 136
	B = B + 144
	goto R
ae:
	base.MemoryCopy(m, d+32, n, int32(136))
	goto b
j:
	base.MemoryCopy(m, d+32, al, int32(168))
	goto b
X:
	al = l3 + h*168
	goto j
k:
	base.MemoryCopy(m, d+32, ak, int32(72))
	goto b
W:
	ak = l3 + h*72
	goto k
l:
	base.MemoryCopy(m, d+32, aj, int32(104))
	goto b
V:
	aj = l3 + h*104
	goto l
m:
	base.MemoryCopy(m, d+32, ai, int32(144))
	goto b
U:
	ai = B
	goto m
T:
	switch ah {
	default:
		goto ae
	case 1:
		ai = l3 + h*136
		goto m
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
	}
	al = n
	goto j
ag:
	ak = n
	goto k
af:
	aj = n
	goto l
ac:
	am = ae*-104 + l4
	goto ad
ah:
	q = b + 320
	be = m.G0
	f = be - 288
	m.G0 = f
	as = 2
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	bh = base.I32_div_u_s(0*bf, bg)
	j = 0
	r = q
	D = q
ai:
	if uint32(bh) <= uint32(j) {
		goto aj
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch as {
	case 0, 5:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(f))) = 16938329
	bi = *(*int32)(unsafe.Add(a, _consts[69]))
	bj = Fn9489(m, bi, 17035231, f)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = e + 288
	goto ah
c:
	Fn8797(m, e+32, b)
	a = m.M
	i = i + 1
	p = p + 136
	C = C + 144
	goto A
ap:
	base.MemoryCopy(m, e+32, p, int32(136))
	goto c
n:
	base.MemoryCopy(m, e+32, ar, int32(168))
	goto c
G:
	ar = o + i*168
	goto n
o:
	base.MemoryCopy(m, e+32, aq, int32(72))
	goto c
F:
	aq = o + i*72
	goto o
p:
	base.MemoryCopy(m, e+32, ap, int32(104))
	goto c
E:
	ap = o + i*104
	goto p
q:
	base.MemoryCopy(m, e+32, ao, int32(144))
	goto c
D:
	ao = C
	goto q
C:
	switch an {
	default:
		goto ap
	case 1:
		ao = o + i*136
		goto q
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
	}
	ar = p
	goto n
ar:
	aq = p
	goto o
aq:
	ap = p
	goto p
as:
	Fn8798(m, 10, b, b+320, 48)
	a = m.M
	bq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bv
	m.G0 = b + 544
	return
aj:
	m.G0 = f + 288
	goto as
d:
	Fn8797(m, f+32, b)
	a = m.M
	j = j + 1
	r = r + 136
	D = D + 144
	goto ai
at:
	base.MemoryCopy(m, f+32, r, int32(136))
	goto d
r:
	base.MemoryCopy(m, f+32, aw, int32(168))
	goto d
ao:
	aw = q + j*168
	goto r
s:
	base.MemoryCopy(m, f+32, av, int32(72))
	goto d
an:
	av = q + j*72
	goto s
t:
	base.MemoryCopy(m, f+32, au, int32(104))
	goto d
am:
	au = q + j*104
	goto t
u:
	base.MemoryCopy(m, f+32, at, int32(144))
	goto d
al:
	at = D
	goto u
ak:
	switch as {
	default:
		goto at
	case 1:
		at = q + j*136
		goto u
	case 2:
		goto au
	case 3:
		goto av
	case 4:
	}
	aw = r
	goto r
av:
	av = r
	goto s
au:
	au = r
	goto t
}
func Fn8973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, c, f, b, H, g, d, I, J, K, h, L, N, O, i, P int32
	var Q, j, R, k, S, T, U, l, V, W, X, n, Y, Z, aa, o int32
	var ab, ac, ad, p, ae, af, ag, q, ah, ai, aj, r, ak, al, am, s int32
	var an, ao, ap, t, aq, u, ar, as, at, v, au, av, aw, w, ax, ay int32
	var az, x, aA, aB, aC, y, aD, aE, aF, z, aG, aH, aI, A, aJ, aK int32
	var aL, B, aM, aN, aO, C, aP, aQ, aR, D, aS, aT, e, aU, E, aV int32
	var aW, F, aX int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = I, N, Q, T, W, Z, ac, af, ai, al, ao, ap, as, av, ay, aB
	_, _, _, _, _, _, _, _ = aE, aH, aK, aN, aQ, aT, aW, aX
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 17038680
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	if l6 != 0 {
		goto c
	}
	f = 16957597
d:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	b = *(*int32)(unsafe.Add(a, _consts[69]))
	H = m.G0
	g = 16
	d = H - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	I = Fn9572(m, b, 17031211, c)
	a = m.M
	m.G0 = d + g
	if l3-l2 < 25 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+576)))
	if 2 < uint32(J) {
		goto b
	}
	if uint32(l2+10) <= uint32(l2) {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	h = *(*int32)(unsafe.Add(a, uint32((K^128)<<2)+uint32(_consts[96])))
	L = Fn9540(m, h)
	a = m.M
	N = Fn9501(m, h, 1, L, b)
	a = m.M
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1))))
	i = *(*int32)(unsafe.Add(a, uint32((O^128)<<2)+uint32(_consts[96])))
	P = Fn9540(m, i)
	a = m.M
	Q = Fn9501(m, i, 1, P, b)
	a = m.M
	j = 2
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2+j))))
	k = *(*int32)(unsafe.Add(a, uint32((R^128)<<(uint(j)%32))+uint32(_consts[96])))
	S = Fn9540(m, k)
	a = m.M
	T = Fn9501(m, k, 1, S, b)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2+3))))
	l = *(*int32)(unsafe.Add(a, uint32((U^128)<<2)+uint32(_consts[96])))
	V = Fn9540(m, l)
	a = m.M
	W = Fn9501(m, l, 1, V, b)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l2+4))))
	n = *(*int32)(unsafe.Add(a, uint32((X^128)<<2)+uint32(_consts[96])))
	Y = Fn9540(m, n)
	a = m.M
	Z = Fn9501(m, n, 1, Y, b)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2+5))))
	o = *(*int32)(unsafe.Add(a, uint32((aa^128)<<2)+uint32(_consts[96])))
	ab = Fn9540(m, o)
	a = m.M
	ac = Fn9501(m, o, 1, ab, b)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2+6))))
	p = *(*int32)(unsafe.Add(a, uint32((ad^128)<<2)+uint32(_consts[96])))
	ae = Fn9540(m, p)
	a = m.M
	af = Fn9501(m, p, 1, ae, b)
	a = m.M
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2+7))))
	q = *(*int32)(unsafe.Add(a, uint32((ag^128)<<2)+uint32(_consts[96])))
	ah = Fn9540(m, q)
	a = m.M
	ai = Fn9501(m, q, 1, ah, b)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+8))))
	r = *(*int32)(unsafe.Add(a, uint32((aj^128)<<2)+uint32(_consts[96])))
	ak = Fn9540(m, r)
	a = m.M
	al = Fn9501(m, r, 1, ak, b)
	a = m.M
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2+9))))
	s = *(*int32)(unsafe.Add(a, uint32((am^128)<<2)+uint32(_consts[96])))
	an = Fn9540(m, s)
	a = m.M
	ao = Fn9501(m, s, 1, an, b)
	a = m.M
e:
	ap = Fn9501(m, 16944281, 4, 1, b)
	a = m.M
	t = l3 + -10
	if uint32(l3) <= uint32(t) {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = *(*int32)(unsafe.Add(a, uint32((aq^128)<<2)+uint32(_consts[96])))
	ar = Fn9540(m, u)
	a = m.M
	as = Fn9501(m, u, 1, ar, b)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-9))))
	v = *(*int32)(unsafe.Add(a, uint32((at^128)<<2)+uint32(_consts[96])))
	au = Fn9540(m, v)
	a = m.M
	av = Fn9501(m, v, 1, au, b)
	a = m.M
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-8))))
	w = *(*int32)(unsafe.Add(a, uint32((aw^128)<<2)+uint32(_consts[96])))
	ax = Fn9540(m, w)
	a = m.M
	ay = Fn9501(m, w, 1, ax, b)
	a = m.M
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-7))))
	x = *(*int32)(unsafe.Add(a, uint32((az^128)<<2)+uint32(_consts[96])))
	aA = Fn9540(m, x)
	a = m.M
	aB = Fn9501(m, x, 1, aA, b)
	a = m.M
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-6))))
	y = *(*int32)(unsafe.Add(a, uint32((aC^128)<<2)+uint32(_consts[96])))
	aD = Fn9540(m, y)
	a = m.M
	aE = Fn9501(m, y, 1, aD, b)
	a = m.M
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-5))))
	z = *(*int32)(unsafe.Add(a, uint32((aF^128)<<2)+uint32(_consts[96])))
	aG = Fn9540(m, z)
	a = m.M
	aH = Fn9501(m, z, 1, aG, b)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-4))))
	A = *(*int32)(unsafe.Add(a, uint32((aI^128)<<2)+uint32(_consts[96])))
	aJ = Fn9540(m, A)
	a = m.M
	aK = Fn9501(m, A, 1, aJ, b)
	a = m.M
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-3))))
	B = *(*int32)(unsafe.Add(a, uint32((aL^128)<<2)+uint32(_consts[96])))
	aM = Fn9540(m, B)
	a = m.M
	aN = Fn9501(m, B, 1, aM, b)
	a = m.M
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-2))))
	C = *(*int32)(unsafe.Add(a, uint32((aO^128)<<2)+uint32(_consts[96])))
	aP = Fn9540(m, C)
	a = m.M
	aQ = Fn9501(m, C, 1, aP, b)
	a = m.M
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l3+-1))))
	D = *(*int32)(unsafe.Add(a, uint32((aR^128)<<2)+uint32(_consts[96])))
	aS = Fn9540(m, D)
	a = m.M
	aT = Fn9501(m, D, 1, aS, b)
	a = m.M
a:
	aX = Fn9501(m, 17038508, 2, 1, b)
	a = m.M
	m.G0 = c + 32
	return
c:
	f = 16962471
	goto d
b:
	if uint32(l3) <= uint32(l2) {
		goto a
	}
	e = l2
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	E = *(*int32)(unsafe.Add(a, uint32((aU^128)<<2)+uint32(_consts[96])))
	aV = Fn9540(m, E)
	a = m.M
	aW = Fn9501(m, E, 1, aV, b)
	a = m.M
	F = e + 1
	if F != l3 {
		e = F
		goto f
	}
	goto a
	goto a
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ag, c, h, d, v, w, K, l, ah, x, p, y, L, z, N, ai int32
	var b, O, A, P, q, aj, ak, al, am, an, Q, R, S, n, B, T int32
	var i, ao, U, V, W, C, ap, r, s, f, e, aq, ar, X, Y, Z int32
	var j, D, aa, E, F, t, o, g, k, G, H, ab, as, ac, u, I int32
	var ad, ae, af, J int32
	var at int64
	ag = m.G0
	c = ag - 528
	m.G0 = c
	if l1 != 0 {
		goto h
	}
	J = 0
c:
	m.G0 = c + 528
	return J
h:
	h = l2
	d = 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 37 {
		goto j
	}
	if v == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+d<<2))) = v
	ac = h
	u = d + 1
l:
	if uint32(u) < uint32(l1) {
		h = ac + 4
		d = u
		goto i
	}
	I = u
m:
	if I == l1 {
		goto n
	}
	ad = I
o:
	ae = 0
	af = ad
p:
	*(*int32)(unsafe.Add(a, uint32(l0+af<<2))) = 0
	J = ae
	goto c
k:
	ae = d
	af = d
	goto p
j:
	w = 0
	K = 4
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	switch l + -45 {
	case 0, 3:
		goto d
	case 1, 2:
		x = K
		p = l
		y = w
		goto e
	default:
	}
	if l == 95 {
		goto d
	}
	x = K
	p = l
	y = 0
e:
	if p == 43 {
		goto q
	}
	L = 0
r:
	z = h + x + L
	N = c + 12
	ai = m.G0
	b = ai - 192
	m.G0 = b
	O = 128
	base.MemoryFill(m, b, int32(0), O)
	A = b + O | 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 60
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4612
	P = z + -4
s:
	q = P + 4
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = Fn9525(m, aj)
	a = m.M
	if ak != 0 {
		P = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	Fn9520(m, b, 0)
	a = m.M
	at = Fn9522(m, b, 10, 1, 4294967295)
	a = m.M
	if N == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = al - am + an
	if Q != 0 {
		goto u
	}
	R = z
v:
	*(*int32)(unsafe.Add(a, uint32(N))) = R
t:
	m.G0 = b + 192
	S = base.I32_wrap_i64(at)
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	T = B + -67
	if 22 < uint32(T) {
		i = w
		goto b
	}
	if int32(1)<<(uint(T)%32)&4194329 == 0 {
		i = w
		goto b
	}
	if S != 0 {
		i = S
		goto b
	}
	i = base.B2i32(n != z)
b:
	switch B + -69 {
	case 0, 10:
		goto w
	default:
		U = n
		V = B
	}
x:
	W = Fn9382(m, c+416, c+524, V, l3, l4, y)
	a = m.M
	if W == 0 {
		I = d
		goto m
	}
	C = 16
	ap = m.G0
	r = ap - C
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	s = Fn9457(m, c+C, r+12, 100, 0)
	a = m.M
	m.G0 = r + C
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = s
	if s != -1 {
		goto y
	}
	J = 0
	goto c
d:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	x = 8
	p = ah
	y = l
	goto e
q:
	L = 4
	goto r
u:
	R = q + Q<<2
	goto v
w:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	U = n + 4
	V = ao
	goto x
y:
	if i != 0 {
		goto z
	}
	o = c + 16
	g = d
	k = s
a:
	G = l1 - g
	if uint32(k) < uint32(G) {
		H = k
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = G
	H = G
A:
	if H == 0 {
		goto f
	}
	ab = H << 2
	if ab == 0 {
		goto f
	}
	base.MemoryCopy(m, l0+g<<2, o, ab)
f:
	as = *(*int32)(unsafe.Add(a, uint32(c)+524))
	ac = U
	u = as + g
	goto l
z:
	f = c + 16
	e = s
B:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	switch aq + -43 {
	case 0, 2:
		goto g
	default:
	case 5:
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = e
	X = 43
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if p != X {
		goto E
	}
	if 8099 < Y {
		Z = X
		goto F
	}
E:
	if -1901 < Y {
		j = d
		D = i
		goto G
	}
	Z = 45
F:
	*(*int32)(unsafe.Add(a, uint32(l0+d<<2))) = Z
	j = d + 1
	D = i + -1
G:
	if uint32(D) <= uint32(e) {
		o = f
		g = j
		k = e
		goto a
	}
	if uint32(l1) <= uint32(j) {
		o = f
		g = j
		k = e
		goto a
	}
	aa = j
	E = D + -1
	F = l0 + j<<2
H:
	*(*int32)(unsafe.Add(a, uint32(F))) = 48
	t = aa + 1
	if uint32(E) <= uint32(e) {
		o = f
		g = t
		k = e
		goto a
	}
	if uint32(t) < uint32(l1) {
		aa = t
		E = E + -1
		F = F + 4
		goto H
	}
	o = f
	g = t
	k = e
	goto a
g:
	f = f + 4
	e = e + -1
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ar == 0 {
		goto D
	}
	goto g
n:
	ad = l1 + -1
	goto o
}
func Fn9407(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var h, c, i, b, j, k, l, a, g, f, n, o float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>32)) & 2147483647
	if uint32(e) < 1072693248 {
		goto b
	}
	if e+-1072693248|base.I32_wrap_i64(d) != 0 {
		goto c
	}
	if -1 < d {
		goto d
	}
	h = float64(3.141592653589793)
e:
	return h
b:
	if 1071644671 < uint32(e) {
		goto f
	}
	if uint32(e) < 1012924417 {
		o = float64(1.5707963267948966)
		goto a
	}
	c = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), l0), float64(1.5707963267948966))
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
d:
	h = float64(0)
	goto e
a:
	return o
f:
	if !(-1 < d) {
		i = float64(1)
		b = base.F64_mul(base.F64_add(l0, i), float64(0.5))
		j = base.F64_sqrt(b)
		k = base.F64_sub(float64(1.5707963267948966), base.F64_add(j, base.F64_add(base.F64_mul(j, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), i))), float64(-6.123233995736766e-17))))
		return base.F64_add(k, k)
	}
	l = float64(1)
	a = base.F64_mul(base.F64_sub(l, l0), float64(0.5))
	g = base.F64_sqrt(a)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	n = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), l)), g), base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(g, f))), f)
	o = base.F64_add(n, n)
	goto a
}
func Fn9423(m *base.Module, l0 int32, l1 float64) float64 {
	b := m.M
	var f, c, a, u, v, k, l, N, O, P, w, x, y, Q, R, g float64
	var o, S, T, U, V, W, z, X, A, d, n, Y, Z, aa, B, C float64
	var D, ab, ac, h, p, ad, ae, af, ag, ah, E, ai, F, e float64
	var q, r, aj, G, s, t, ak, H int64
	var i, I, al, J, j, K, am, L int32
	_, _ = al, am
	f = base.F64_abs(l1)
	if !(1072955391 < uint32(l0)) {
		c = base.F64_add(f, float64(-1))
		return base.F64_sub(float64(0.15493708848953247), base.F64_div(base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-0.002166375594868791)), float64(0.035478304325618236))), float64(-0.11089469428239668))), float64(0.31834661990116175))), float64(-0.3722078760357013))), float64(0.41485611868374833))), float64(-0.0023621185607526594)), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.011984499846799107)), float64(0.01363708391202905))), float64(0.12617121980876164))), float64(0.07182865441419627))), float64(0.540397917702171))), float64(0.10642088040084423))), float64(1))))
	}
	a = base.F64_div(float64(1), base.F64_mul(l1, l1))
	if 1074191212 < uint32(l0) {
		goto c
	}
	u = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-0.0604244152148581)), float64(6.570249770319282))), float64(108.63500554177944))), float64(429.00814002756783))), float64(645.3872717332679))), float64(434.56587747522923))), float64(137.65775414351904))), float64(19.651271667439257))
	v = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-9.814329344169145)), float64(-81.2874355063066))), float64(-184.60509290671104))), float64(-162.39666946257347))), float64(-62.375332450326006))), float64(-10.558626225323291))), float64(-0.6938585727071818))), float64(-0.009864944034847148))
d:
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(f) & 9223372032559808512)
	l = base.F64_add(base.F64_mul(base.F64_sub(k, f), base.F64_add(f, k)), base.F64_div(v, base.F64_add(base.F64_mul(a, u), float64(1))))
	q = base.I64_reinterpret_f64(l)
	i = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	if 63 <= uint32(i+-969) {
		goto e
	}
	I = i
f:
	al = 0
	P = *(*float64)(unsafe.Add(b, _consts[97]))
	w = *(*float64)(unsafe.Add(b, _consts[98]))
	x = base.F64_add(base.F64_mul(l, P), w)
	y = base.F64_sub(x, w)
	Q = *(*float64)(unsafe.Add(b, _consts[99]))
	R = *(*float64)(unsafe.Add(b, _consts[100]))
	g = base.F64_add(base.F64_mul(y, Q), base.F64_add(base.F64_mul(y, R), l))
	o = base.F64_mul(g, g)
	S = *(*float64)(unsafe.Add(b, _consts[101]))
	T = *(*float64)(unsafe.Add(b, _consts[102]))
	U = *(*float64)(unsafe.Add(b, _consts[103]))
	V = *(*float64)(unsafe.Add(b, _consts[104]))
	r = base.I64_reinterpret_f64(x)
	J = base.I32_wrap_i64(r) << 4 & 2032
	W = *(*float64)(unsafe.Add(b, uint32(J)+uint32(_consts[105])))
	z = base.F64_add(base.F64_mul(base.F64_mul(o, o), base.F64_add(base.F64_mul(g, S), T)), base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(g, U), V)), base.F64_add(W, g)))
	aj = *(*int64)(unsafe.Add(b, uint32(J)+uint32(_consts[106])))
	G = aj + r<<45
	if I != 0 {
		goto g
	}
	X = Fn9429(m, z, G, r)
	b = m.M
	d = X
a:
	n = base.F64_sub(float64(-0.5625), base.F64_mul(k, k))
	s = base.I64_reinterpret_f64(n)
	j = base.I32_wrap_i64(int64(uint64(s)>>52)) & 2047
	if 63 <= uint32(j+-969) {
		goto h
	}
	K = j
i:
	am = 0
	aa = *(*float64)(unsafe.Add(b, _consts[97]))
	B = *(*float64)(unsafe.Add(b, _consts[98]))
	C = base.F64_add(base.F64_mul(n, aa), B)
	D = base.F64_sub(C, B)
	ab = *(*float64)(unsafe.Add(b, _consts[99]))
	ac = *(*float64)(unsafe.Add(b, _consts[100]))
	h = base.F64_add(base.F64_mul(D, ab), base.F64_add(base.F64_mul(D, ac), n))
	p = base.F64_mul(h, h)
	ad = *(*float64)(unsafe.Add(b, _consts[101]))
	ae = *(*float64)(unsafe.Add(b, _consts[102]))
	af = *(*float64)(unsafe.Add(b, _consts[103]))
	ag = *(*float64)(unsafe.Add(b, _consts[104]))
	t = base.I64_reinterpret_f64(C)
	L = base.I32_wrap_i64(t) << 4 & 2032
	ah = *(*float64)(unsafe.Add(b, uint32(L)+uint32(_consts[105])))
	E = base.F64_add(base.F64_mul(base.F64_mul(p, p), base.F64_add(base.F64_mul(h, ad), ae)), base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(h, af), ag)), base.F64_add(ah, h)))
	ak = *(*int64)(unsafe.Add(b, uint32(L)+uint32(_consts[106])))
	H = ak + t<<45
	if K != 0 {
		goto j
	}
	ai = Fn9429(m, E, H, t)
	b = m.M
	e = ai
b:
	return base.F64_div(base.F64_mul(d, e), f)
c:
	u = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-22.44095244658582)), float64(474.52854120695537))), float64(2553.0504064331644))), float64(3199.8582195085955))), float64(1536.729586084437))), float64(325.7925129965739))), float64(30.33806074348246))
	v = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-483.5191916086514)), float64(-1025.0951316110772))), float64(-637.5664433683896))), float64(-160.63638485582192))), float64(-17.757954917754752))), float64(-0.799283237680523))), float64(-0.0098649429247001))
	goto d
e:
	if !(969 <= uint32(i)) {
		d = float64(1)
		goto a
	}
	if uint32(i) < 1033 {
		I = 0
		goto f
	}
	if q == -4503599627370496 {
		d = float64(0)
		goto a
	}
	if i == 2047 {
		d = base.F64_add(l, float64(1))
		goto a
	}
	if !(-1 < q) {
		N = Fn9426(m, 0)
		b = m.M
		d = N
		goto a
	}
	O = Fn9427(m, 0)
	b = m.M
	d = O
	goto a
g:
	A = base.F64_reinterpret_i64(G)
	d = base.F64_add(base.F64_mul(A, z), A)
	goto a
h:
	if !(969 <= uint32(j)) {
		e = float64(1)
		goto b
	}
	if uint32(j) < 1033 {
		K = 0
		goto i
	}
	if s == -4503599627370496 {
		e = float64(0)
		goto b
	}
	if j == 2047 {
		e = base.F64_add(n, float64(1))
		goto b
	}
	if !(-1 < s) {
		Y = Fn9426(m, 0)
		b = m.M
		e = Y
		goto b
	}
	Z = Fn9427(m, 0)
	b = m.M
	e = Z
	goto b
j:
	F = base.F64_reinterpret_i64(H)
	e = base.F64_add(base.F64_mul(F, E), F)
	goto b
}
func Fn9432(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(e) < 1078159482 {
		goto e
	}
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto a
	}
	if 0 <= h {
		goto f
	}
	return float64(-1)
a:
	return l
c:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b != 0 {
		goto g
	}
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
h:
	if uint32(e) < 1016070144 {
		l = l0
		goto a
	}
	a = l0
	b = 0
	j = float64(0)
	goto c
b:
	p = base.F64_sub(f, g)
	a = p
	b = i
	j = base.F64_sub(base.F64_sub(f, p), g)
	goto c
d:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	i = n
	f = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	g = base.F64_mul(o, float64(1.9082149292705877e-10))
	goto b
e:
	if uint32(e) < 1071001155 {
		goto h
	}
	if 1072734897 < uint32(e) {
		goto d
	}
	if h < 0 {
		goto i
	}
	i = 1
	f = base.F64_add(l0, float64(-0.6931471803691238))
	g = float64(1.9082149292705877e-10)
	goto b
f:
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto d
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
i:
	i = -1
	f = base.F64_add(l0, float64(0.6931471803691238))
	g = float64(-1.9082149292705877e-10)
	goto b
g:
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if uint32(b) < 57 {
		goto l
	}
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto m
	}
	w = base.F64_mul(k, v)
n:
	return base.F64_add(w, float64(-1))
k:
	if base.F64_lt(a, float64(-0.25)) == 0 {
		goto o
	}
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
j:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
l:
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(b^1023) << 52)
	if 19 < uint32(b) {
		goto p
	}
	y = base.F64_add(base.F64_sub(float64(1), x), base.F64_sub(a, d))
q:
	l = base.F64_mul(y, v)
	goto a
m:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto n
p:
	y = base.F64_add(base.F64_sub(a, base.F64_add(d, x)), float64(1))
	goto q
}
