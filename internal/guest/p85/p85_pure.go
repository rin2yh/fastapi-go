//go:build !arm64 && !amd64

package p85

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p84"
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
	Fn4734(m, 16797950, 17037819)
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
	bU = Fn89(m, l0, bQ, bR, ac, bS, ae, 16887607, X)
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
	Fn4116(m, bD, 16915269)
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
	Fn3722(m, f)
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
	cd = Fn89(m, l0, b9, ca, au, cb, aw, 16886728, ap)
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
	ch = Fn4805(m)
	a = m.M
	ci = Fn3721(m, ch, 1)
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
	cm = Fn4805(m)
	a = m.M
	cn = Fn3721(m, cm, 1)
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
	cT = Fn89(m, l0, cJ, cK, a0, cO, a2, 16994489, aY)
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
	cX = Fn4805(m)
	a = m.M
	cY = Fn3721(m, cX, 1)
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
	c2 = Fn4805(m)
	a = m.M
	c3 = Fn3721(m, c2, 1)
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
	dt = Fn89(m, l0, dp, dq, bv, dr, bx, 16994489, bp)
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
	z = Fn3509(m, aL, 1, cu, ct, cw, cx, cy)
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
	cA = Fn4117(m)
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
	E = Fn3509(m, bh, 1, da, c9, dc, dd, de)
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
	dg = Fn4117(m)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, aW, 16915269)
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
	Fn3722(m, h)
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
	S = Fn759(m, a7)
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
	bd = Fn3510(m, T, 1, a8, a9, ba, bb, bc)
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
	d = Fn4698(m, b5, 36)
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
	c = Fn4698(m, bL, 36)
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
	Fn4734(m, 16797950, 17037819)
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
	Fn4116(m, aW, 16915269)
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
	Fn3722(m, h)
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
	S = Fn759(m, a7)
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
	bd = Fn3510(m, T, 1, a8, a9, ba, bb, bc)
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
	d = Fn4698(m, b5, 36)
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
	c = Fn4698(m, bL, 36)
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
	Fn4734(m, 16797950, 17037819)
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
	aZ = Fn66(m, 1, 33, l0)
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
	Fn4116(m, a2, 16891746)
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
	Fn4116(m, aS, 16915269)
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
	Fn3722(m, g)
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
	n = Fn4698(m, a0, 8)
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
	Fn4116(m, bA, 16891746)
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
	Fn4734(m, 16797950, 17037819)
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
	bg = Fn66(m, 1, 33, l0)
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
	Fn4116(m, a8, 16915269)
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
	Fn3722(m, i)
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
	bt = Fn89(m, l0, bq, bp, aD, bo, aF, 16858568, f)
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
	p = Fn4698(m, by, 8)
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
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if r != 20217284 {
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
	if r != 20227892 {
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
	ad = 16966076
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
	a1 = Fn4108(m, l0, a0, 16857192, c+16)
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
	aE = Fn2158(m, l1, 20277132, n+12)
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
	Fn2144(m, f)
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
	Fn4115(m, O, aJ, 16809518)
	a = m.M
	j = aI
b:
	m.G0 = n + 16
	if j == 0 {
		i = s
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aK == 20227892 {
		goto z
	}
	aL = m.G0
	o = aL - 16
	m.G0 = o
	aM = Fn2158(m, l2, 20277132, o+12)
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
	Fn2144(m, g)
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
	Fn4115(m, W, aR, 16888066)
	a = m.M
	k = aQ
c:
	m.G0 = o + 16
	if k == 0 {
		i = s
		goto a
	}
z:
	aS = Fn591(m, l1, l2)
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
	w = base.B2i32(l2 == 20217688)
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
	Fn2144(m, f)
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
	Fn2144(m, g)
	a = m.M
	k = z
	goto c
r:
	h = Fn2628(m, e, 20281688)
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
	am = 16966076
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
	bd = Fn4108(m, l0, bc, 16857192, d+16)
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
	Fn2144(m, h)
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
	a5 = Fn12657(m, ag, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	A = e + 16
	ai = ah
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	aj = Fn589(m, l0, l1, a6)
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
	l = Fn862(m, h, l1)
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
	Fn2144(m, h)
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
	bh = Fn12657(m, ap, 80, 16857148, d)
	a = m.M
	Fn4734(m, 16893317, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	B = Fn2163(m, l)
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
	Fn2144(m, l)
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
	bn = Fn2627(m, l1, e)
	a = m.M
	ay = bn
L:
	i = ay
	goto a
m:
	bo = Fn590(m, l1, 16809518)
	a = m.M
	if bo == 0 {
		D = C
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bp == 20227892 {
		goto M
	}
	bq = Fn590(m, e, 16888066)
	a = m.M
	if bq == 0 {
		D = C
		goto n
	}
M:
	br = Fn591(m, l1, e)
	a = m.M
	D = br
n:
	ay = D
	goto L
}
func Fn637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn638(m, l2, l3, ct)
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
	Fn638(m, l2, l3, cZ)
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
func Fn734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn735(m, l2, l3, ct)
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
	Fn735(m, l2, l3, cZ)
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
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn791(m, l2, l3, ct)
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
	Fn791(m, l2, l3, cZ)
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
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	az = Fn4245(m, 16787869, l2, 1, 2)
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
	d = Fn507(m, aA)
	a = m.M
	if d == 0 {
		goto p
	}
	if d != 0 {
		goto q
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, d)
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
	aN = Fn4103(m, aM, 16940143, i+16)
	a = m.M
	c = aL
	goto a
q:
	aB = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&1 == 0 {
		aD = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aD, 16951298)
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
	Fn4116(m, aH, 16803312)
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
	if a0 != 20154224 {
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
	if u == 20152128 {
		J = t
		goto B
	}
	ad = 20152128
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
	aR = Fn4103(m, aQ, 16939545, i)
	a = m.M
	c = aP
	goto a
F:
	aU = m.G0
	e = aU - 16
	m.G0 = e
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	if I != 20198636 {
		goto H
	}
	ak = 16920033
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 17002421
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16787869
	aY = Fn4103(m, aV, 16847981, e)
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
	if a8 != 20154224 {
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
	Fn4116(m, a2, 16907759)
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
		j = a3*24 + 20268852
		goto b
	}
Q:
	if b == 0 {
		j = 20268832
		goto b
	}
	if !(uint32(b) < 2147483631) {
		a4 = 0
		a5 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, a5, 16928966)
		a = m.M
		j = a4
		goto b
	}
	f = Fn2372(m, b+17)
	a = m.M
	if f == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = am + 1
S:
	Fn2197(m, f)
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
	an = Fn4137(m)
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
	Fn4116(m, bg, 16907759)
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
	Fn4116(m, ba, 16907759)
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
		k = bb*24 + 20268852
		goto c
	}
aa:
	if b == 0 {
		k = 20268832
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bd, 16928966)
		a = m.M
		k = bc
		goto c
	}
	g = Fn2372(m, b+17)
	a = m.M
	if g == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ap + 1
ac:
	Fn2197(m, g)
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
	aq = Fn4137(m)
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
		n = 20268832
		goto h
	}
	if !(uint32(l) < 2147483631) {
		bh = 0
		bi = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bi, 16928966)
		a = m.M
		n = bh
		goto h
	}
	h = Fn2372(m, l+17)
	a = m.M
	if h == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ar + 1
af:
	Fn2197(m, h)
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
	as = Fn4137(m)
	a = m.M
	if as != 0 {
		at = as
		goto ag
	}
	au = 0
	goto ah
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ay = Fn4245(m, 16787863, l2, 1, 2)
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
	d = Fn507(m, az)
	a = m.M
	if d == 0 {
		goto p
	}
	if d != 0 {
		goto q
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, d)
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
	aM = Fn4103(m, aL, 16940055, i+16)
	a = m.M
	c = aK
	goto a
q:
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&1 == 0 {
		aC = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aC, 16951298)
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
	Fn4116(m, aG, 16803312)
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
	if aZ != 20154224 {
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
	if v == 20152128 {
		J = u
		goto B
	}
	ad = 20152128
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
	aQ = Fn4103(m, aP, 16939453, i)
	a = m.M
	c = aO
	goto a
F:
	aT = m.G0
	e = aT - 16
	m.G0 = e
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	if I != 20198636 {
		goto H
	}
	ak = 16920033
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 17002421
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16787863
	aX = Fn4103(m, aU, 16847981, e)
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
	if a7 != 20154224 {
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
	Fn4116(m, a1, 16907759)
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
		j = a2*24 + 20268852
		goto b
	}
Q:
	if b == 0 {
		j = 20268832
		goto b
	}
	if !(uint32(b) < 2147483631) {
		a3 = 0
		a4 = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, a4, 16928966)
		a = m.M
		j = a3
		goto b
	}
	f = Fn2372(m, b+17)
	a = m.M
	if f == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20154224
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = am + 1
S:
	Fn2197(m, f)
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
	an = Fn4137(m)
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
	Fn4116(m, bf, 16907759)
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
	Fn4116(m, a9, 16907759)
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
		k = ba*24 + 20268852
		goto c
	}
aa:
	if b == 0 {
		k = 20268832
		goto c
	}
	if !(uint32(b) < 2147483631) {
		bb = 0
		bc = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bc, 16928966)
		a = m.M
		k = bb
		goto c
	}
	g = Fn2372(m, b+17)
	a = m.M
	if g == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20154224
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ap {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ap + 1
ac:
	Fn2197(m, g)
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
	aq = Fn4137(m)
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
		n = 20268832
		goto h
	}
	if !(uint32(l) < 2147483631) {
		bg = 0
		bh = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, bh, 16928966)
		a = m.M
		n = bg
		goto h
	}
	h = Fn2372(m, l+17)
	a = m.M
	if h == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20154224
	ar = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = ar + 1
af:
	Fn2197(m, h)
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
	as = Fn4137(m)
	a = m.M
	if as != 0 {
		at = as
		goto ag
	}
	au = 0
	goto ah
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aH = Fn865(m, l0, l1)
	a = m.M
	l = aH
	goto c
h:
	L = 0
	aF = *(*int32)(unsafe.Add(a, _consts[8]))
	n = Fn3052(m, 16920368)
	a = m.M
	if n == L {
		goto d
	}
	Fn4107(m, l0, aF, n)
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
	Fn2144(m, n)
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
	g = Fn4648(m, l2, P)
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
	aQ = Fn850(m, l0, l1, ag, ai&2147483647, 0)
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
	Fn2144(m, J)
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
	Fn2365(m, d)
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
	Q = Fn2362(m, g<<2)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	aJ = Fn4137(m)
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
	R = Fn4649(m, c+8, c+4)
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
	Fn4116(m, aL, 16802958)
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
	Fn2144(m, y)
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
	Fn2365(m, i)
	a = m.M
	goto l
A:
	Z = 0
	Fn4653(m, c+8, c+4, Z, o^-1+g)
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
	a0 = Fn850(m, l0, l1, d, z&2147483647, 0)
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
	aT = Fn4108(m, l0, al, 16878702, e+16)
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
	Fn2144(m, j)
	a = m.M
p:
	D = 0
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 == D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l1
	aW = Fn4133(m, l0, ao, 16797469, e+48)
	a = m.M
	h = D
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	aU = Fn4108(m, l0, al, 16878656, e)
	a = m.M
	h = C
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	aX = Fn4133(m, l0, ao, 16797426, e+32)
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
	Fn2144(m, s)
	a = m.M
f:
	p = Fn3064(m, 16878702, b)
	a = m.M
	if p == 0 {
		goto g
	}
	Fn4107(m, l0, a2, p)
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
	Fn2144(m, p)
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
	Fn2144(m, k)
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
	Fn4134(m, l0, a6, 16797469, ay)
	a = m.M
	m.G0 = H + G
	f = a5
	goto a
}
func Fn927(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = 20199428
	if uint32(l2+-4) < 4294967294 {
		b = q
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if am != 20157512 {
		b = q
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if an != 20157512 {
		b = q
		goto a
	}
	x = 84
	ao = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	y = Fn2162(m, ao, ap, 2)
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aB)
d:
	j = g + 12
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1+d<<1+128))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(p)
	u = p & 255
	if 232 < uint32(u) {
		goto k
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aN)
e:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if R != aZ {
		c = f
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(R&255)+uint32(_consts[11]))))
	S = d + a0 + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if S < a1 {
		d = S
		goto i
	}
h:
	k = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn948(m, a2)
	a = m.M
	if e == k {
		b = k
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	l = Fn948(m, a3)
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
	Fn2144(m, e)
	a = m.M
	b = k
a:
	m.G0 = g + 16
	return b
b:
	if l2 == c {
		goto m
	}
	n = 20150632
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[12]))))
	if J != 0 {
		K = J
		goto s
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))))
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
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[10]))))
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[12]))))
	if P != 0 {
		Q = P
		goto x
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[10]))))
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aR)
	goto e
l:
	V = Fn2162(m, e, l, 2)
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
	Fn2144(m, e)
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
	Fn2144(m, l)
	a = m.M
g:
	if V < 1 {
		h = V
		goto c
	}
	aa = 16
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+aa)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ab = Fn2162(m, a4, a5, 2)
	a = m.M
	if ab < 1 {
		h = ab
		goto c
	}
	ac = 72
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+ac)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+ac)))
	ad = Fn2162(m, a6, a7, 2)
	a = m.M
	if ad < 1 {
		h = ad
		goto c
	}
	ae = 2
	af = 92
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+af)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+af)))
	ag = Fn2162(m, a8, a9, ae)
	a = m.M
	if ag < 1 {
		h = ag
		goto c
	}
	ah = 20
	ba = *(*int32)(unsafe.Add(a, uint32(l0+ah)))
	bb = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	ai = Fn2162(m, ba, bb, 2)
	a = m.M
	if 0 < ai {
		c = ae
		goto b
	}
	h = ai
	goto c
m:
	n = 20150616
	goto n
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[13])) = 18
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
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[14]))))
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
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[14]))))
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
	*(*int32)(unsafe.Add(a, _consts[13])) = ax
	be = Fn5202(m, c, d+44)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if az != c {
		H = be
		goto p
	}
	bf = Fn5194(m, c, d+44)
	a = m.M
	H = bf
p:
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	if L != 48 {
		goto q
	}
	aA = Fn4137(m)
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
	aM = Fn4118(m, R, aJ)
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
	Fn2144(m, n)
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
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[14]))))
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
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[14]))))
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
	aD = Fn4103(m, aC, 17045176, d)
	a = m.M
	f = float64(-1)
	goto g
i:
	if x == c {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
		aE = *(*int32)(unsafe.Add(a, _consts[3]))
		aF = Fn4103(m, aE, 17045176, d+16)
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
	Fn4116(m, bd, 16902474)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = aO
	bg = Fn5202(m, b, e+44)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aQ != b {
		I = bg
		goto C
	}
	bh = Fn5194(m, b, e+44)
	a = m.M
	I = bh
C:
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	if W != 48 {
		goto D
	}
	aR = Fn4137(m)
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
	a3 = Fn4118(m, ab, a0)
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
	Fn2144(m, o)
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
	aU = Fn4103(m, aT, 17045176, e)
	a = m.M
	t = float64(-1)
	goto k
l:
	if B == b {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
		aV = *(*int32)(unsafe.Add(a, _consts[3]))
		aW = Fn4103(m, aV, 17045176, e+16)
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
func Fn985(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[13])) = aO
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 20158236 {
		goto s
	}
	T = 20158236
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
	if n == 20158236 {
		goto x
	}
	Z = 20158236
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
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a3 != 18 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, a4, 16875756)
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
	if C == 20158236 {
		goto l
	}
	ar = 20158236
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
	d = 20199428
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
	if t == 20182860 {
		goto K
	}
	af = 20182860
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
	aM = Fn1696(m, an)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(al))) = aM
	z = 0
	if base.F64_ne(aM, float64(-1)) != 0 {
		B = z
		goto o
	}
	aV = Fn4117(m)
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
	ao = 20199428
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < ap {
		A = ao
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ap + 1
	A = ao
	goto d
l:
	bi = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I == 20182860 {
		goto Y
	}
	ax = 20182860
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
	aN = Fn1696(m, aF)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aD))) = aN
	P = 0
	if base.F64_ne(aN, float64(-1)) != 0 {
		R = P
		goto q
	}
	a1 = Fn4117(m)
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
	aG = 20199428
	aH = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < aH {
		Q = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = aH + 1
	Q = aG
	goto g
C:
	bf = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+16))
	a5 = 0
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if S == a5 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = a7 + -1
	c = S
r:
	Fn2197(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+16))) = bf
	*(*float64)(unsafe.Add(a, uint32(c+8))) = bg
	d = c
	goto a
al:
	f = Fn2372(m, 24)
	a = m.M
	if f == 0 {
		a8 = *(*int32)(unsafe.Add(a, _consts[1]))
		a9 = Fn1132(m, a8)
		a = m.M
		d = a9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20158236
	aJ = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aJ {
		c = f
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aJ + 1
	c = f
	goto r
}
func Fn986(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[13])) = aO
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 20158236 {
		goto s
	}
	T = 20158236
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
	if n == 20158236 {
		goto x
	}
	Z = 20158236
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
	a3 = *(*int32)(unsafe.Add(a, _consts[13]))
	if a3 != 18 {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, a4, 16875756)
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
	if C == 20158236 {
		goto l
	}
	ar = 20158236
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
	d = 20199428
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
	if t == 20182860 {
		goto K
	}
	af = 20182860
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
	aM = Fn1696(m, an)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(al))) = aM
	z = 0
	if base.F64_ne(aM, float64(-1)) != 0 {
		B = z
		goto o
	}
	aV = Fn4117(m)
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
	ao = 20199428
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < ap {
		A = ao
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = ap + 1
	A = ao
	goto d
l:
	bi = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bj
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I == 20182860 {
		goto Y
	}
	ax = 20182860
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
	aN = Fn1696(m, aF)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aD))) = aN
	P = 0
	if base.F64_ne(aN, float64(-1)) != 0 {
		R = P
		goto q
	}
	a1 = Fn4117(m)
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
	aG = 20199428
	aH = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < aH {
		Q = aG
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = aH + 1
	Q = aG
	goto g
C:
	bf = *(*float64)(unsafe.Add(a, uint32(b)+24))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+16))
	a5 = 0
	e = *(*int32)(unsafe.Add(a, _consts[17]))
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	if S == a5 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = a7 + -1
	c = S
r:
	Fn2197(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+16))) = bf
	*(*float64)(unsafe.Add(a, uint32(c+8))) = bg
	d = c
	goto a
al:
	f = Fn2372(m, 24)
	a = m.M
	if f == 0 {
		a8 = *(*int32)(unsafe.Add(a, _consts[1]))
		a9 = Fn1132(m, a8)
		a = m.M
		d = a9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20158236
	aJ = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < aJ {
		c = f
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = aJ + 1
	c = f
	goto r
}
func Fn1193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn2144(m, o)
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
	Fn2144(m, p)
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
	Fn2144(m, q)
	a = m.M
g:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	al = ak
s:
	return al
r:
	if l4 == 20198636 {
		e = b
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+8)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ao = *(*int32)(unsafe.Add(a, _consts[21]))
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
	if s == 20158236 {
		c = j
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i+72)))
	if ar != 0 {
		c = j
		goto a
	}
	as = Fn2627(m, s, 20158236)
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
	d = Fn507(m, l4)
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
	Fn2144(m, l)
	a = m.M
i:
	if l5 == 0 {
		goto c
	}
	if l5 == 20198636 {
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
	Fn2144(m, n)
	a = m.M
c:
	if uint32(am+-2) <= 3 {
		goto x
	}
	e = b
	goto b
t:
	z = Fn1656(m, d)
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
	ax = Fn4118(m, B, aw)
	a = m.M
	if ax == av {
		goto d
	}
	Fn4109(m, t)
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
	Fn2144(m, d)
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
	aB = Fn4108(m, t, y, 16871016, k)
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
	Fn4147(m, 16960884, 557)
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
	Fn2144(m, b)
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
	if U != 20216096 {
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
	aF = Fn2575(m, b+16, x-w)
	a = m.M
	W = aF
	goto q
}
func Fn1397(m *base.Module, l0 int32) {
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
		aj = *(*int32)(unsafe.Add(a, _consts[17]))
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
					Fn2144(m, b)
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
					Fn2144(m, c)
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
						Fn2144(m, d)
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
							Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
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
				Fn2144(m, i)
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
				Fn2144(m, j)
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
				Fn2144(m, k)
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
		av = *(*int32)(unsafe.Add(a, _consts[17]))
		ad = av + 3824
		aw = *(*int32)(unsafe.Add(a, uint32(ad)))
		*(*int32)(unsafe.Add(a, uint32(ad))) = aw + -1
	}
	ax = *(*int32)(unsafe.Add(a, _consts[17]))
	ae = ax + 3752
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ae))) = af + -1
	}
	Fn2375(m, l0+(Y<<17>>31-base.B2i32(Y&24 != 0))<<3)
	a = m.M
	return
}
func Fn1633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ac = Fn4245(m, 16873848, l2, p, 1)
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
	c = Fn507(m, ad)
	a = m.M
	if c == 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
	Fn4147(m, 16960771, 714)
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
	Fn2144(m, c)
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
	ao = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, ao, 16788032)
	a = m.M
	return an
a:
	return o
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&1 == 0 {
		ag = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ag, 16951298)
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
	Fn4116(m, ak, 16803312)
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
		aq = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4116(m, aq, 16929426)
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
	Fn2144(m, k)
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
	Fn2365(m, W)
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
	ab = Fn2364(m, at, n<<2)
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
	av = Fn1132(m, au)
	a = m.M
	return d
}
func Fn1867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = Fn4245(m, 16798665, r, s, 1)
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
	v = Fn2372(m, u+K)
	a = m.M
	if v != 0 {
		goto o
	}
	aO = Fn4137(m)
	a = m.M
	b = aO
p:
	if b == 0 {
		f = l
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	S = *(*int32)(unsafe.Add(a, uint32(R+3836)))
	T = S + 4
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	w = b + -8
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	V = b + -4
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U | aS&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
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
	if Y == 20190240 {
		goto q
	}
	if Y != 20193232 {
		goto r
	}
q:
	aU = Fn1825(m, b, h, 1, 0)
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
	Fn4218(m, d)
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
	Fn2197(m, d)
	a = m.M
z:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aR&4 == 0 {
		goto A
	}
	Fn1893(m, d, l0)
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
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l
	goto z
h:
	Fn2144(m, b)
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
	Z = Fn2158(m, h, 20292876, o+12)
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
	Fn2144(m, p)
	a = m.M
c:
	m.G0 = o + 16
	if Z < 0 {
		goto t
	}
	if Z != 0 {
		aW = Fn1825(m, b, h, 1, 0)
		a = m.M
		x = aW
		goto g
	}
	aX = Fn1838(m, b, h, 1)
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
	if q == 20193232 {
		goto F
	}
	ai = 20193232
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
	Fn4116(m, a1, 16792923)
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
	if a8 != 20225472 {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ar != -1 {
		G = ar
		goto k
	}
N:
	as = Fn2165(m, c)
	a = m.M
	if as != -1 {
		G = as
		goto k
	}
	g = Fn4125(m)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	if a9 == at {
		goto O
	}
	Fn4105(m, g)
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
	Fn2144(m, c)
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
	Fn2144(m, e)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 2799
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = Fn4108(m, a4, a5, 16879944, i)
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
	if bd != 20193444 {
		goto S
	}
	be = Fn1805(m, b, c, G, e)
	a = m.M
	k = be
	goto b
O:
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if au != 20193232 {
		goto T
	}
	aw = 17036955
	ax = at
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g
	bc = Fn4103(m, ax, aw, j)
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
	Fn2144(m, g)
	a = m.M
	goto d
T:
	ba = Fn2627(m, au, 20193232)
	a = m.M
	if ba != 0 {
		goto V
	}
	av = 17036996
W:
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	aw = av
	ax = bb
	goto U
V:
	av = 17036955
	goto W
S:
	bf = Fn1806(m, b, c, G, e)
	a = m.M
	k = bf
	goto b
}
func Fn1917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aD = Fn4245(m, 16798312, o, t, 1)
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
	w = Fn2372(m, v+N)
	a = m.M
	if w != 0 {
		goto m
	}
	aJ = Fn4137(m)
	a = m.M
	b = aJ
n:
	if b == 0 {
		e = p
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = S
	if j == S {
		aa = l1
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if T == 20190240 {
		goto o
	}
	if T != 20193232 {
		goto p
	}
o:
	aN = Fn1825(m, b, k, 1, 0)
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
	Fn2144(m, b)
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
	if l0 != 20193232 {
		i = H
		j = 1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 20193232 {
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
	Fn4218(m, d)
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
	Fn2197(m, d)
	a = m.M
x:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if aM&4 == 0 {
		goto y
	}
	Fn1893(m, d, l0)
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
	Fn2197(m, d)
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
	if aT != 20225472 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if af != -1 {
		B = af
		goto i
	}
D:
	ag = Fn2165(m, c)
	a = m.M
	if ag != -1 {
		B = ag
		goto i
	}
	g = Fn4125(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if aU == ah {
		goto E
	}
	Fn4105(m, g)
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
	Fn2144(m, c)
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
	Fn2144(m, f)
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
	U = Fn2158(m, k, 20292876, r+12)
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
	Fn2144(m, s)
	a = m.M
f:
	m.G0 = r + 16
	if U < 0 {
		goto r
	}
	if U != 0 {
		aP = Fn1825(m, b, k, 1, 0)
		a = m.M
		x = aP
		goto h
	}
	aQ = Fn1838(m, b, k, 1)
	a = m.M
	x = aQ
	goto h
d:
	ax = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn2144(m, b)
	a = m.M
	return 0
i:
	aY = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if aY != 20193444 {
		goto G
	}
	aZ = Fn1805(m, b, c, B, f)
	a = m.M
	n = aZ
	goto c
E:
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ai != 20193232 {
		goto H
	}
	ak = 17036955
	al = ah
I:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	aX = Fn4103(m, al, ak, l)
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
	Fn2144(m, g)
	a = m.M
	goto e
H:
	aV = Fn2627(m, ai, 20193232)
	a = m.M
	if aV != 0 {
		goto J
	}
	aj = 17036996
K:
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = aj
	al = aW
	goto I
J:
	aj = 17036955
	goto K
G:
	a0 = Fn1806(m, b, c, B, f)
	a = m.M
	n = a0
	goto c
}
func Fn1954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, G, j, k, H, I, J, l, K, au, L, n, o, f, av, N int32
	var p, q, O, P, Q, r, R, aw, S, s, t, ax, b, u, T, v int32
	var w, U, V, W, x, X, ay, Y, y, z, Z, aa, ab, A, B, ac int32
	var ad, az, ae, aA, af, ag, ah, C, D, ai, c, aj, d, ak, al, am int32
	var an, ao, ap, aq, aB, aC, aD, aE, ar, E, as, F, g, e, at, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20193912 {
		goto o
	}
	G = 20193912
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
		return 20199428
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20193232 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+84)))
	if av&536870912 != 0 {
		goto c
	}
	N = 20193232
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
	return 20199428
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
	return 20199428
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
	ax = *(*int32)(unsafe.Add(a, _consts[23]))
	b = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if b == 0 {
		return 0
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20193912 {
		goto C
	}
	T = 20193912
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
	if b != 20150632 {
		goto j
	}
	return 20150632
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
	if b == 20150616 {
		return 20150616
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
	Fn2144(m, b)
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
	al = Fn2162(m, c, d, 2)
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
	Fn2144(m, c)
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
	Fn2144(m, d)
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
	aE = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn4116(m, aE, 16885410)
	a = m.M
	return aD
b:
	if g == base.B2i32(l2 == 2) {
		goto P
	}
	e = 20150632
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
	e = 20150616
	goto Q
}
func Fn2049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4116(m, cF, 16907360)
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
	Fn4116(m, ch, 16811488)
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
	Fn4147(m, 16960771, 714)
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
	cx = Fn4103(m, cw, 16969546, cv)
	a = m.M
	return -1
k:
	cr = 0
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	ct = Fn4103(m, cs, 17003319, cr)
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
		Fn4116(m, ck, 16951298)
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
	Fn4116(m, co, 16803312)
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
func Fn2068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = Fn4103(m, W, 16839653, g)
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
	Fn4116(m, Z, 16809288)
	a = m.M
	f = Y
	goto b
m:
	c = 942
	goto a
k:
	c = 941
	goto a
j:
	c = 940
	goto a
i:
	c = 939
	goto a
l:
	c = 938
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
	N = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn4116(m, ag, 16905528)
	a = m.M
	f = af
	goto b
o:
	s = 0
	h = *(*int32)(unsafe.Add(a, _consts[17]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if i == s {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32]))) = ab + -1
	Fn2197(m, i)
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
	t = 20197468
	u = 0
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	v = *(*int32)(unsafe.Add(a, _consts[34]))
	if n&4 == u {
		y = v
		goto t
	}
	w = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = *(*int32)(unsafe.Add(a, uint32(w+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = ac + ad
	y = v + x<<2 + (x+3)&-4 + 4
t:
	d = Fn4221(m, y, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != u))<<3)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = t
	z = *(*int32)(unsafe.Add(a, _consts[36]))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = z + 1
u:
	Fn2197(m, d)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if ae&4 == 0 {
		goto g
	}
	Fn1893(m, d, t)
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
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	if k != B {
		ah = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))) = ah
		ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
		*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = ai + -1
		Fn2197(m, k)
		a = m.M
		b = k
		goto c
	}
	C = 20197256
	D = 0
	p = *(*int32)(unsafe.Add(a, _consts[26]))
	E = *(*int32)(unsafe.Add(a, _consts[27]))
	if p&4 == D {
		H = E
		goto v
	}
	F = *(*int32)(unsafe.Add(a, _consts[28]))
	aj = *(*int32)(unsafe.Add(a, uint32(F+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(F+12)))
	G = aj + ak
	H = E + G<<2 + (G+3)&-4 + 4
v:
	e = Fn4221(m, H, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != D))<<3)
	a = m.M
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = C
	I = *(*int32)(unsafe.Add(a, _consts[29]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = I + 1
w:
	Fn2197(m, e)
	a = m.M
	al = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if al&4 == 0 {
		goto h
	}
	Fn1893(m, e, C)
	a = m.M
h:
	if e == 0 {
		f = B
		goto b
	}
	b = e
	goto c
}
func Fn2171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn3052(m, 16797512)
	a = m.M
	if g == W {
		goto e
	}
	Fn4107(m, d, X, g)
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
	Fn2144(m, g)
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
	ac = Fn4103(m, ab, 17044123, b)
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
	Fn1104(m, e, h)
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
	Fn2144(m, i)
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
	Fn2144(m, e)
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
	af = Fn3053(m, ad, ae, 0)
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
	Fn2144(m, n)
	a = m.M
	c = l
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if ah == 0 {
		goto l
	}
	I = Fn3114(m, j, 0)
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
	Fn2144(m, o)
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
	Fn2144(m, j)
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
	T = 16893998
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	ar = Fn4103(m, aq, 17036688, b+32)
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
	Fn2144(m, r)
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
	R = 16893998
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = Fn4103(m, an, 17036743, b+16)
	a = m.M
	goto c
r:
	R = 16875613
	goto s
p:
	T = 16875613
	goto q
}
func Fn2617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, e, x, ad, y, z, n, A, b, ae, f, B, af, C, D, o int32
	var E, ag, ah, F, ai, G, g, aj, p, q, H, I, J, h, ak, K int32
	var L, N, r, O, s, i, P, Q, al, am, c, R, an, S, j, ao int32
	var t, u, T, U, V, k, ap, W, X, Y, v, Z, w, l, aa, ab int32
	var aq, ar, d int32
	_, _ = aj, ao
	ac = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if ac != 0 {
		d = 1
		goto a
	}
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if x&4096 == e {
		d = e
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l1+206))))
	if 999 < uint32(ad) {
		d = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 1 {
		S = x
		goto g
	}
	n = y + 16
	A = z
h:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if ae != 0 {
		c = 1
		goto b
	}
	f = 0
	B = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if B&4096 == f {
		c = f
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b+206))))
	if 999 < uint32(af) {
		c = f
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+168)))
	D = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if D < 1 {
		G = B
		goto i
	}
	o = C + 16
	E = D
j:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	ah = Fn2617(m, l0, ag)
	a = m.M
	if ah == 0 {
		c = f
		goto b
	}
	F = E + -1
	if F != 0 {
		o = o + 4
		E = F
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+84)))
	G = ai
i:
	if G&256 == 0 {
		goto k
	}
l:
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	if 131070 < uint32(g) {
		c = f
		goto b
	}
	aj = 5888
	p = g + 1
	q = *(*int32)(unsafe.Add(a, _consts[37]))
	if q == g {
		goto m
	}
	H = q
n:
	*(*int32)(unsafe.Add(a, _consts[37])) = H
	if q != g {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	J = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if J != 0 {
		N = J
		r = I
		O = p
		goto c
	}
	s = I
	i = p
d:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = i
	P = 1
	Q = b + 206
	al = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	am = al + P
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(s+i&4095<<2)+uint32(_consts[38]))) = b
	c = P
b:
	if c == 0 {
		d = e
		goto a
	}
	R = A + -1
	if R != 0 {
		n = n + 4
		A = R
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	S = an
g:
	if S&256 == 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, _consts[37]))
	if 131070 < uint32(j) {
		d = e
		goto a
	}
	ao = 5888
	t = j + 1
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	if u == j {
		goto q
	}
	T = u
r:
	*(*int32)(unsafe.Add(a, _consts[37])) = T
	if u != j {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	V = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if V != 0 {
		Y = V
		v = U
		Z = t
		goto e
	}
	w = U
	l = t
f:
	*(*int32)(unsafe.Add(a, uint32(l1+192))) = l
	aa = 1
	ab = l1 + 206
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	ar = aq + aa
	*(*uint16)(unsafe.Add(a, uint32(ab))) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(w+l&4095<<2)+uint32(_consts[38]))) = l1
	d = aa
a:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(r+N&4095<<2)+uint32(_consts[38]))) = 0
	s = r
	i = O
	goto d
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	if h == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))) = h + 1
	ak = 0
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	L = *(*int32)(unsafe.Add(a, uint32(b+192)))
	if L == ak {
		s = K
		i = h
		goto d
	}
	N = L
	r = K
	O = h
	goto c
m:
	H = p
	goto n
e:
	*(*int32)(unsafe.Add(a, uint32(v+Y&4095<<2)+uint32(_consts[38]))) = 0
	w = v
	l = Z
	goto f
o:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	if k == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39]))) = k + 1
	ap = 0
	W = *(*int32)(unsafe.Add(a, _consts[17]))
	X = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	if X == ap {
		w = W
		l = k
		goto f
	}
	Y = X
	v = W
	Z = k
	goto e
q:
	T = t
	goto r
}
func Fn2644(m *base.Module, l0 int32) int32 {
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
	Z = Fn4103(m, Y, 17050084, f)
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
	aa = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = *(*int32)(unsafe.Add(a, uint32(b+180)))
	z = ab + -1
	q = aa + z*28
	A = q + 91548
	if 10 < uint32(z) {
		goto l
	}
	B = q + 97240
m:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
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
	ag = Fn2667(m, b, F, F)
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
	al = Fn4103(m, ak, 16917552, f+16)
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
	n = 20217688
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
	am = Fn2740(m, G)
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
	if d != 20217688 {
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
	Fn4116(m, au, 16798107)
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
	if c == 20217688 {
		g = b
		i = d
		goto b
	}
	goto c
	goto c
}
func Fn2996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		aQ = Fn1132(m, aP)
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
	j = 20275416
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
	g = 20275416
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
	Fn4116(m, aT, 16786371)
	a = m.M
	j = aS
	goto a
Q:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, a1, 16786321)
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
		aU = Fn4137(m)
		a = m.M
		j = aU
		goto a
	}
	c = Fn2372(m, r+n*(i+1))
	a = m.M
	if c == 0 {
		aV = Fn4137(m)
		a = m.M
		j = aV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20225472
	af = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = af + 1
R:
	Fn2197(m, c)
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
	h = 20275416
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
	as = Fn3041(m, X, f)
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
	bh = Fn3043(m, g, O, bf, O, bg, O)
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
	Fn2144(m, P)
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
	Fn4116(m, a6, 16786371)
	a = m.M
	g = a5
	goto b
W:
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, be, 16786321)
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
		a7 = Fn4137(m)
		a = m.M
		g = a7
		goto b
	}
	d = Fn2372(m, s+p*(f+1))
	a = m.M
	if d == 0 {
		a8 = Fn4137(m)
		a = m.M
		g = a8
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20225472
	ao = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = ao + 1
X:
	Fn2197(m, d)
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
	bw = Fn3043(m, h, T, bu, T, bv, T)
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
	Fn2144(m, U)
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
	Fn4116(m, bl, 16786371)
	a = m.M
	h = bk
	goto c
aa:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, bt, 16786321)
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
		bm = Fn4137(m)
		a = m.M
		h = bm
		goto c
	}
	e = Fn2372(m, t+q*(k+1))
	a = m.M
	if e == 0 {
		bn = Fn4137(m)
		a = m.M
		h = bn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	ax = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = ax + 1
ab:
	Fn2197(m, e)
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
func Fn3228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn3229(m, l2, l3, ct)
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
	Fn3229(m, l2, l3, cZ)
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
func Fn3234(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn3317(m *base.Module, l0 int32) int32 {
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
	bf = Fn3309(m, l0+12, b+52, b+16, b+40, b+28, b+24, b+20)
	a = m.M
	if uint32(bf) < 2 {
		v = ac
		goto b
	}
	ad = 20198636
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
	bg = Fn3182(m, f)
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
	bn = Fn3182(m, i)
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
	Fn2144(m, x)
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
	Fn2144(m, o)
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
	Fn2144(m, q)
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
	Fn2144(m, r)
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
	bi = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, bi, 16929449)
	a = m.M
	h = bh
	goto c
v:
	ae = 20275416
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
	aj = ai*24 + 20302276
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
	bm = Fn3056(m, ao, ap+ao*g, w)
	a = m.M
	G = bm
	goto f
x:
	bj = *(*int32)(unsafe.Add(a, uint32(f+28)))
	af = bj
	goto y
z:
	s = Fn3042(m, w, 127)
	a = m.M
	if s != 0 {
		goto D
	}
	h = 0
	goto c
A:
	aj = ai<<5 + 20301252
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
	aD = 1425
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
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4116(m, bp, 16929449)
	a = m.M
	k = bo
	goto d
O:
	aq = 20275416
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
	av = au*24 + 20302276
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
	bt = Fn3056(m, aA, aB+aA*j, y)
	a = m.M
	K = bt
	goto g
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(i+28)))
	ar = bq
	goto R
S:
	t = Fn3042(m, y, 127)
	a = m.M
	if t != 0 {
		goto W
	}
	k = 0
	goto d
T:
	av = au<<5 + 20301252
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
	aF = 20198636
	aG = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < aG {
		l = aF
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = aG + 1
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
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[43])))
	if S == bG {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[43]))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44]))) = bI + -1
	Fn2197(m, S)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[17]))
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
	aD = 1424
	goto J
ab:
	if 255 < uint32(e) {
		goto ah
	}
	if uint32(e) < 128 {
		goto ai
	}
	aH = e<<5 + 20301252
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
	bv = Fn4137(m)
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
	aH = e*24 + 20302276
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
	Fn4116(m, bC, 16786321)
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
	c = Fn2372(m, A+u*2)
	a = m.M
	if c == 0 {
		bw = Fn4137(m)
		a = m.M
		d = bw
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20225472
	aN = *(*int32)(unsafe.Add(a, _consts[41]))
	if 1073741823 < aN {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = aN + 1
as:
	Fn2197(m, c)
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
	aT = Fn4222(m, 20216096, aS)
	a = m.M
	if aT != 0 {
		n = aT
		goto ad
	}
	goto q
	goto q
}
func Fn4017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	S = Fn4103(m, R, 16951556, Q)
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
		X = Fn4103(m, W, 16959207, V)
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
		ab = Fn4595(m, p, -1, 1)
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
	if r == 20198636 {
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
	b = Fn2358(m, 28)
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
	G = Fn3353(m, 20228184, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if G != 0 {
		goto g
	}
	Fn2361(m, b)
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
	Fn4674(m, d, 1904, d)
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
	Fn2144(m, j)
	a = m.M
j:
	Fn2361(m, c)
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
	Fn4734(m, 16895877, 16953874)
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
func Fn4404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, _consts[24]))
	o = Fn3052(m, 16844668)
	a = m.M
	if o == aI {
		goto d
	}
	Fn4107(m, l0, aJ, o)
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
	Fn2144(m, o)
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
	Fn2144(m, b)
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
	if b != 20198636 {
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
	if N == 20190240 {
		goto C
	}
	if N != 20193232 {
		goto D
	}
C:
	aK = Fn1799(m, e, l1, L)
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
	Fn2144(m, e)
	a = m.M
m:
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto z
	}
	goto d
D:
	O = Fn504(m, e, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	if O != 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, _consts[45]))
	aM = Fn4122(m, aL)
	a = m.M
	if aM == 0 {
		goto f
	}
	Fn4127(m)
	a = m.M
	goto f
A:
	u = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if u == 20198044 {
		goto E
	}
	U = 20198044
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
	B = 20281556
	C = c + aa
	aQ = m.G0
	g = aQ - 16
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if D == 20193232 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if aR&536870912 != 0 {
		goto g
	}
	aS = Fn2627(m, D, 20193232)
	a = m.M
	if aS != 0 {
		goto g
	}
	Fn4147(m, 16960634, 2568)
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
	Fn2144(m, b)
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
	if j == 20198636 {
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
	a1 = Fn1902(m, j, 20282980, c+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a1 == 0 {
		q = 1
		goto M
	}
	q = base.B2i32(k != 0) & base.B2i32(k != 20150632)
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
	Fn2144(m, k)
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
	Fn2144(m, n)
	a = m.M
	f = l
	goto c
g:
	aT = *(*int32)(unsafe.Add(a, _consts[46]))
	if aT != 20225472 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, _consts[47]))
	if ab != -1 {
		ak = ab
		goto r
	}
N:
	ac = Fn2165(m, B)
	a = m.M
	if ac != -1 {
		ak = ac
		goto r
	}
	i = Fn4125(m)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	if aU == ad {
		goto O
	}
	Fn4105(m, i)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	E = -1
	goto o
r:
	aY = Fn1781(m, A, B, ak, g+12)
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
	if ae != 20193232 {
		goto Q
	}
	ag = 17036955
	ah = ad
R:
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	aX = Fn4103(m, ah, ag, g)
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
	Fn2144(m, i)
	a = m.M
	goto i
Q:
	aV = Fn2627(m, ae, 20193232)
	a = m.M
	if aV != 0 {
		goto S
	}
	af = 17036996
T:
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = af
	ah = aW
	goto R
S:
	af = 17036955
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
	if ay == 20213584 {
		goto U
	}
	a4 = Fn2627(m, ay, 20213584)
	a = m.M
	if a4 == 0 {
		goto V
	}
U:
	a5 = Fn2470(m, d, l1)
	a = m.M
	H = a5
s:
	h = H
	goto a
V:
	az = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if az == 20214160 {
		goto W
	}
	a6 = Fn2627(m, az, 20214160)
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
	if a8 != 20214160 {
		goto k
	}
	a9 = Fn4225(m, d)
	a = m.M
	if a9 != 0 {
		goto k
	}
	ba = Fn4225(m, l1)
	a = m.M
	if ba == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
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
	bd = Fn2470(m, d, l1)
	a = m.M
	H = bd
	goto s
t:
	Fn4147(m, 16960608, 3121)
	a = m.M
	H = -1
	goto s
}
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	C = Fn4244(m, l1, l2, q, l3, 20236820, O, O, q, q, c+20)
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
	if N != 20198636 {
		goto q
	}
	aO = 16920033
r:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(h))) = 16889369
	br = Fn4103(m, bo, 16847981, h)
	a = m.M
	m.G0 = h + 16
	b = 0
a:
	m.G0 = c + 48
	return b
c:
	R = 20198636
	S = Fn4386(m, i, c+28)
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
		u = 16983107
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
	e = Fn4220(m, 20195516)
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
	Q = Fn2163(m, aV)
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
	Fn2994(m, U)
	a = m.M
	aX = Fn3065(m, U, u, T)
	a = m.M
	if -1 < aX {
		goto z
	}
	Fn2998(m, j+12)
	a = m.M
	k = 0
A:
	m.G0 = j + 48
	if k == 0 {
		goto B
	}
	l = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, _consts[50]))
	n = Fn4143(m, V, aZ, k, i, l, l)
	a = m.M
	if n == l {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn4107(m, V, a0, n)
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
	Fn2144(m, n)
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
	Fn2144(m, k)
	a = m.M
	b = l
	goto a
u:
	u = 16945859
	goto b
t:
	u = 16983138
	goto b
s:
	u = 16894884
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
	Fn2144(m, v)
	a = m.M
e:
	r = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	a2 = *(*int32)(unsafe.Add(a, _consts[50]))
	o = Fn4143(m, ae, a2, r, i, r, r)
	a = m.M
	if o == r {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	Fn4107(m, ae, a3, o)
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
	Fn2144(m, o)
	a = m.M
f:
	b = r
	goto a
z:
	aY = Fn3011(m, j+12)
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
	ap = Fn12685(m, x)
	a = m.M
	if -1 < ap {
		goto C
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bc, 16900328)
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
	Fn2144(m, d)
	a = m.M
h:
	b = 0
	goto a
v:
	F = 0
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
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
	a8 = Fn518(m, e+16, F, a4, a5, 1, 284)
	a = m.M
	a9 = Fn1996(m, e, F)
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
	Fn2144(m, e)
	a = m.M
l:
	H = a9
	goto w
g:
	if d != 0 {
		goto E
	}
	at = 20198636
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if be != 0 {
		goto G
	}
	au = 20150632
H:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	if f != 0 {
		goto I
	}
	av = 20198636
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	aw = 3
	bf = m.G0
	s = bf - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = c
	bg = 0
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	if z == bg {
		goto K
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48]))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49]))) = bi + -1
	Fn2197(m, z)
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
	aE = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn2144(m, f)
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
	Fn2144(m, d)
	a = m.M
	b = p
	goto a
C:
	aq = 0
	bd = Fn3050(m, x, ap, 1, aq, aq)
	a = m.M
	I = bd
	goto D
E:
	at = d
	goto F
G:
	au = 20150616
	goto H
I:
	av = f
	goto J
P:
	p = 0
	goto m
K:
	ax = Fn4222(m, 20216096, aw)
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
func Fn4438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bn = Fn4245(m, 16959700, l2, 1, 2)
	a = m.M
	if bn != 0 {
		goto o
	}
	ab = 0
p:
	m.G0 = b + 96
	return ab
z:
	cK = *(*int32)(unsafe.Add(a, _consts[51]))
	cL = Fn12625(m, cK)
	a = m.M
	Fn4723(m, cL, 1, 16798323, 16782772, -1)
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
	e = Fn2166(m, u, 16922543)
	a = m.M
	if e == ad {
		j = ae
		goto d
	}
	o = Fn2166(m, u, 16888545)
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if I != 0 {
		goto C
	}
	an = 1
D:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(an)
	if I == 0 {
		goto E
	}
	Fn4610(m, 20244964)
	a = m.M
E:
	J = 0
	ao = Fn4367(m, br, bq, J)
	a = m.M
	if ao == J {
		v = J
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	v = bt
F:
	bu = 1924
	w = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bv = base.B2i32(w == 1)
	if w == 1 {
		goto G
	}
	ap = w
H:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(ap)
	if w == 1 {
		goto I
	}
	Fn4611(m, 20244964)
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
	Fn2144(m, C)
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
	Fn2144(m, D)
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
	Fn2144(m, E)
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
	Fn2144(m, F)
	a = m.M
j:
	ab = l
	goto p
q:
	Fn2144(m, am)
	a = m.M
	j = al
	goto d
B:
	H = Fn4447(m, b+64, e, o, 3)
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
	Fn2144(m, e)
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
	bx = Fn3115(m, bw)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[17]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+3864)))
	if as < aq {
		goto t
	}
	if as != 0 {
		goto K
	}
	by = Fn4824(m, ar, 256)
	a = m.M
	if by == 0 {
		goto t
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bx
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[50]))
	bB = Fn4103(m, bA, 16810184, g+16)
	a = m.M
	p = bz
	goto f
t:
	at = Fn4423(m, n, v, b+64)
	a = m.M
	if at == 0 {
		p = aq
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bD = Fn4789(m, bC)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(bD+152)))
	if bE == 0 {
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+72)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+80)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(g))) = bF
	Fn5039(m, 17059143, g)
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if K != 0 {
		goto M
	}
	av = 1
N:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(av)
	if K == 0 {
		goto O
	}
	Fn4610(m, 20244964)
	a = m.M
O:
	bM = *(*int32)(unsafe.Add(a, _consts[53]))
	if bM == 0 {
		goto k
	}
	aw = 0
	ax = Fn4367(m, bJ, bK, aw)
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
	Fn2144(m, x)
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
	Fn2144(m, y)
	a = m.M
m:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(bO+16))) = 0
	Fn2361(m, k)
	a = m.M
k:
	bP = 1924
	z = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bQ = base.B2i32(z == 1)
	if z == 1 {
		goto Q
	}
	aF = z
R:
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(aF)
	if z == 1 {
		goto u
	}
	Fn4611(m, 20244964)
	a = m.M
u:
	L = 20198636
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
	bW = Fn5018(m, bV, 16789285, 16984725, aG)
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
	aI = 16873088
	P = 0
	bX = m.G0
	c = bX - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	bY = Fn5019(m, 16889973, 16897744, c+16)
	a = m.M
	if bY < P {
		f = P
		goto c
	}
	bZ = Fn3110(m, O, c+28)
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
	aU = Fn5265(m, cf, A, ch+T, r)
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
	cJ = Fn12617(m, r)
	a = m.M
	l = d
	goto e
S:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
Y:
	b1 = Fn4272(m)
	a = m.M
	q = Fn12628(m, b0+16, aI)
	a = m.M
	Fn4273(m, b1)
	a = m.M
	b2 = 0
	aJ = base.B2i32(q != b2)
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	aL = aJ | base.B2i32(aK != 27)
	if aL != 0 {
		aM = aJ
		aN = aK
		goto Z
	}
	b3 = Fn6923(m)
	a = m.M
	if b3 == 0 {
		goto Y
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[13]))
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
	Fn2144(m, Q)
	a = m.M
w:
	if aL == 0 {
		f = 0
		goto c
	}
	if aM == 0 {
		b6 = 0
		*(*int32)(unsafe.Add(a, _consts[13])) = aN
		b7 = *(*int32)(unsafe.Add(a, _consts[54]))
		b8 = Fn4138(m, b7, O)
		a = m.M
		f = b6
		goto c
	}
	R = 0
	aQ = Fn12625(m, q)
	a = m.M
	S = Fn12311(m, aQ, 1, R)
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
	ca = *(*int32)(unsafe.Add(a, _consts[54]))
	cb = Fn4141(m, ca)
	a = m.M
	cc = Fn12617(m, q)
	a = m.M
	f = R
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	b9 = Fn12311(m, aQ, 2, c)
	a = m.M
	if b9 <= -1 {
		goto x
	}
	f = q
	goto c
T:
	ci = Fn4117(m)
	a = m.M
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b+88)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(b+68)))
	aV = Fn5265(m, ck, A, cl+16, r)
	a = m.M
	if aV != 0 {
		*(*int32)(unsafe.Add(a, uint32(aS))) = aV
		goto a
	}
	cm = Fn4117(m)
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
	t = Fn3070(m, 17027395, h)
	a = m.M
	if t == 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+72)))
	cq = *(*int32)(unsafe.Add(a, uint32(b+64)))
	cr = Fn4145(m, t, cp, cq)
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
	Fn2144(m, t)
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
	cA = Fn4103(m, cz, 16878966, b+16)
	a = m.M
ac:
	if B != 0 {
		goto ad
	}
	cB = 0
	cC = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, cC, 16804775)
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
	cx = Fn4103(m, cw, 16878587, b)
	a = m.M
	d = cv
	goto b
af:
	V = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if V == 20198044 {
		goto ag
	}
	a2 = 20198044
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
	cD = Fn2101(m, B, u, 1013, 0)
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
	cI = Fn4378(m, n, a9, b+64, u)
	a = m.M
	d = cI
	goto b
}
func Fn4616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if R != 20225472 {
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
	Fn4612(m, t, l2)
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
	af = Fn4103(m, ae, 16808625, e)
	a = m.M
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(p) < 2147483647 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aa, 16808488)
	a = m.M
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = h + 1
	Z = 114
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Z)
	goto c
i:
	E = 1
	X = Fn12646(m, w, E, x, y)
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
	B = Fn779(m, g, A)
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
	Fn2144(m, l)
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
	if r == 20214992 {
		goto q
	}
	G = p
r:
	if r == 20157512 {
		goto s
	}
	H = G
t:
	if r == 20193232 {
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
	ab = Fn4336(m, F, l0, I)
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
	Fn2144(m, l0)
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
func Fn5030(m *base.Module) int32 {
	a := m.M
	var h, i, ah, d, ai, s, aj, ak, al, am, an, j, g, ao, t, ap int32
	var aq, ar, as, at, k, u, f, v, b, w, x, y, z, e, au, A int32
	var l, n, B, o, C, D, E, F, G, H, p, I, J, K, L, N int32
	var O, P, Q, R, av, aw, S, ax, q, T, U, V, ay, W, X, Y int32
	var Z, az, aa, ab, ac, ad, r, ae, af, ag, c int32
	_, _, _ = an, at, au
	h = 0
	i = 20538032
	ah = m.G0
	d = ah - 32
	m.G0 = d
	ai = Fn2608(m, i)
	a = m.M
	s = Fn1801(m, ai, 20294820)
	a = m.M
	if s != 0 {
		goto d
	}
	aj = Fn4117(m)
	a = m.M
	if aj != 0 {
		b = 0
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(d))) = 20294820
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = Fn4103(m, am, 16858998, d)
	a = m.M
	b = al
b:
	m.G0 = d + 32
	if b == 0 {
		c = h
		goto a
	}
	w = Fn1648(m, 32)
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
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return c
d:
	j = 0
	g = Fn1656(m, s)
	a = m.M
	if g < j {
		b = j
		goto b
	}
	ao = Fn2608(m, i)
	a = m.M
	t = Fn1801(m, ao, 20294852)
	a = m.M
	if t != 0 {
		goto f
	}
	ap = Fn4117(m)
	a = m.M
	if ap != 0 {
		b = j
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 20294852
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = Fn4103(m, as, 16858998, d+16)
	a = m.M
	b = ar
	goto b
f:
	k = 0
	u = Fn1656(m, t)
	a = m.M
	if u < k {
		b = k
		goto b
	}
	f = Fn4222(m, i, g)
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
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto g
	}
	au = Fn4137(m)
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
	Fn2144(m, b)
	a = m.M
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = o
	E = Fn1648(m, 314159)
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
	Fn2144(m, b)
	a = m.M
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	A = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = A + 1
k:
	Fn2197(m, e)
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
	I = Fn1648(m, p)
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
	Fn2144(m, b)
	a = m.M
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = I
	L = Fn1648(m, 1000003)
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
	Fn2144(m, b)
	a = m.M
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = L
	Q = *(*int32)(unsafe.Add(a, _consts[57]))
	R = Fn12685(m, Q)
	a = m.M
	if -1 < R {
		goto o
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aw, 16900328)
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
	Fn2144(m, b)
	a = m.M
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(b+36))) = q
	ay = *(*int32)(unsafe.Add(a, _consts[58]))
	W = Fn1648(m, ay)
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
	Fn2144(m, b)
	a = m.M
	return 0
o:
	S = 0
	ax = Fn3050(m, Q, R, 1, S, S)
	a = m.M
	q = ax
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = W
	az = *(*int32)(unsafe.Add(a, _consts[59]))
	aa = Fn1648(m, az)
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
	Fn2144(m, b)
	a = m.M
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = aa
	r = 0
	ae = Fn1648(m, r)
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
	Fn2144(m, b)
	a = m.M
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	c = b
	goto a
}
func Fn5217(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, I, l, J, c, n, o, K, p, L, d, q, r, N int32
	var s, O, e, t, u, P, v, Q, f, w, x, R, y, S, g, z int32
	var A, T, B, U, h, C, D, V, E, W, i, F, G, X, H, Y int32
	j = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = j
	if b == j {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k < 8 {
		goto i
	}
	Fn2365(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62])))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[62]))) = n
	if c == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 7 < o {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	p = K + o<<2
	L = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61]))) = c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63]))) = q
	if d == q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if 7 < r {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[17]))
	s = N + r<<2
	O = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61]))) = d
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = t
	if e == t {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if 7 < u {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[17]))
	v = P + u<<2
	Q = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61]))) = e
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = w
	if f == w {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if 7 < x {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[17]))
	y = R + x<<2
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61]))) = f
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66])))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = z
	if g == z {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if 7 < A {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	B = T + A<<2
	U = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[61]))) = g
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = C
	if h == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if 7 < D {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	E = V + D<<2
	W = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[61]))) = h
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68]))) = F
	if i == F {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if 7 < G {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, _consts[17]))
	H = X + G<<2
	Y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[61]))) = i
	return
i:
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	l = I + k<<2
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61]))) = b
	goto a
j:
	Fn2365(m, c)
	a = m.M
	goto b
k:
	Fn2365(m, d)
	a = m.M
	goto c
l:
	Fn2365(m, e)
	a = m.M
	goto d
m:
	Fn2365(m, f)
	a = m.M
	goto e
n:
	Fn2365(m, g)
	a = m.M
	goto f
o:
	Fn2365(m, h)
	a = m.M
	goto g
h:
	return
p:
	Fn2365(m, i)
	a = m.M
	goto h
}
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	J = Fn4244(m, l2, l3, n, l4, 20431424, I, I, n, n, b+60)
	a = m.M
	if J == n {
		w = x
		goto c
	}
	K = J
o:
	L = 0
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	av = Fn516(m, au, b+16, L)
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
	O = 16917258
q:
	ay = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = Fn4103(m, aA, O, o)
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
		aD = Fn4595(m, d, -1, 1)
		a = m.M
	}
	z = l0 + 8
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = Fn743(m, 32768, 0)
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
	Fn2144(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, _consts[17]))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69])))
	if aW != 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69]))) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70]))) = h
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
	Fn4674(m, d, 1904, d)
	a = m.M
D:
	w = H
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if a0 == 0 {
		goto E
	}
	Fn515(m, b+16)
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
	O = 16923433
	goto q
s:
	Q = y
	goto t
i:
	aU = *(*int32)(unsafe.Add(a, uint32(P+12)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16962484
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	if am != 0 {
		goto G
	}
	an = 16914299
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	aV = Fn4103(m, aU, 16855065, b)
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
	Fn4764(m, B)
	a = m.M
	aI = Fn8084(m, z, 0)
	a = m.M
	if B != 0 {
		goto K
	}
	Fn4734(m, 16956018, 17037819)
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
	e = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[71])))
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
	aN = Fn643(m, s, j)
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
	Fn4116(m, aQ, 17512544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = -1
	h = c
	goto f
K:
	Fn4781(m, B)
	a = m.M
	goto L
k:
	al = Fn744(m, c, ak-aj)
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
	Fn4764(m, G)
	a = m.M
	aT = Fn8084(m, z, 0)
	a = m.M
	if G != 0 {
		goto ad
	}
	Fn4734(m, 16956018, 17037819)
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
	Fn4116(m, aK, 16907595)
	a = m.M
	g = -1
	goto a
R:
	aJ = Fn4137(m)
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
	D = Fn640(m, 0, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = D
	if D != 0 {
		goto af
	}
	g = -1
	goto a
Y:
	aO = Fn779(m, r, j)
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
	E = Fn740(m, 0, j)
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
	Fn4781(m, G)
	a = m.M
	goto ah
G:
	an = am
	goto H
g:
	goto x
w:
	Fn2365(m, h)
	a = m.M
	goto g
z:
	aq = 0
	goto A
h:
	Fn4734(m, 16895877, 16953874)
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
func Fn5442(m *base.Module, l0 int32) int32 {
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
	ac = 16956163
	ad = Fn12685(m, ac)
	a = m.M
	if e < ad {
		goto s
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bo, 16900328)
	a = m.M
	J = bn
t:
	if J == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = J
	ag = 16913635
	ah = Fn12685(m, ag)
	a = m.M
	if -1 < ah {
		goto u
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bt, 16900328)
	a = m.M
	K = bs
v:
	if K == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+16))) = K
	ak = 16964425
	al = Fn12685(m, ak)
	a = m.M
	if -1 < al {
		goto w
	}
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, by, 16900328)
	a = m.M
	L = bx
x:
	if L == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = L
	ao = 16865655
	ap = Fn12685(m, ao)
	a = m.M
	if -1 < ap {
		goto y
	}
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bD, 16900328)
	a = m.M
	N = bC
z:
	if N == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = N
	O = 0
	as = Fn2642(m, O, 20435108, O, l0, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		c = e
		goto a
	}
	P = 0
	Q = Fn2642(m, P, 20435128, P, l0, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+4))) = Q
	if Q == 0 {
		c = e
		goto a
	}
	at = 4
	*(*int32)(unsafe.Add(a, uint32(Q+at))) = 20217284
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	bH = m.G0
	A = bH - 16
	m.G0 = A
	av = *(*int32)(unsafe.Add(a, uint32(l0+at)))
	if av == 20198044 {
		goto i
	}
	bI = Fn2627(m, av, 20198044)
	a = m.M
	if bI != 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bJ, 16923486)
	a = m.M
	r = -1
f:
	m.G0 = A + 16
	if r < 0 {
		c = e
		goto a
	}
	R = 0
	j = Fn3052(m, 16960448)
	a = m.M
	if j == R {
		f = R
		goto b
	}
	s = Fn3052(m, 16935679)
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
	k = Fn2166(m, f, 16865250)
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
	Fn2144(m, f)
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
	Fn2144(m, h)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = Fn2608(m, D)
	a = m.M
	if b3 != 0 {
		goto m
	}
	b4 = Fn2678(m, D)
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
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	if F == aQ {
		goto E
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[72]))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73]))) = b8 + -1
	Fn2197(m, F)
	a = m.M
	l = F
F:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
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
	d = 17522176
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
	i = Fn3082(m, d, a8, 0)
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
	Fn2144(m, b)
	a = m.M
	c = Y
a:
	m.G0 = q + 16
	return c
s:
	w = 0
	ae = Fn3050(m, ac, ad, 1, w, w)
	a = m.M
	if ae == w {
		af = w
		goto L
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[17]))
	br = Fn3053(m, bq, ae, bp)
	a = m.M
	af = br
L:
	J = af
	goto t
u:
	x = 0
	ai = Fn3050(m, ag, ah, 1, x, x)
	a = m.M
	if ai == x {
		aj = x
		goto M
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[17]))
	bw = Fn3053(m, bv, ai, bu)
	a = m.M
	aj = bw
M:
	K = aj
	goto v
w:
	y = 0
	am = Fn3050(m, ak, al, 1, y, y)
	a = m.M
	if am == y {
		an = y
		goto N
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[17]))
	bB = Fn3053(m, bA, am, bz)
	a = m.M
	an = bB
N:
	L = an
	goto x
y:
	z = 0
	aq = Fn3050(m, ao, ap, 1, z, z)
	a = m.M
	if aq == z {
		ar = z
		goto O
	}
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[17]))
	bG = Fn3053(m, bF, aq, bE)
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
	bK = Fn4117(m)
	a = m.M
	if bK != 0 {
		r = aw
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, bL, 16986391)
	a = m.M
	r = aw
	goto f
P:
	ax = Fn2105(m, l0)
	a = m.M
	if ax == 0 {
		bM = *(*int32)(unsafe.Add(a, _consts[8]))
		bN = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(A))) = bN
		bO = Fn4103(m, bM, 16964383, A)
		a = m.M
		r = -1
		goto f
	}
	bP = Fn1870(m, ax, 16917936, au)
	a = m.M
	r = bP
	goto f
j:
	Fn2144(m, j)
	a = m.M
	f = aG
	goto b
A:
	t = Fn4396(m, j)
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
	Fn2144(m, s)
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
	T = Fn2167(m, t, s)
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
	Fn2144(m, t)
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
	Fn4115(m, B, bV, 16920368)
	a = m.M
	h = bU
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	bW = Fn2184(m, k)
	a = m.M
	if bW != 0 {
		goto S
	}
	bX = *(*int32)(unsafe.Add(a, uint32(k+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	b1 = Fn4108(m, B, b0, 16927714, u)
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
	Fn2144(m, k)
	a = m.M
	h = C
	goto c
S:
	b2 = Fn868(m, B, k, 16985065, q)
	a = m.M
	C = b2
	goto T
m:
	b5 = Fn2619(m, D)
	a = m.M
	b6 = Fn4654(m, l0, b5, D)
	a = m.M
	aO = b6
	goto D
U:
	b = aQ
	goto G
E:
	aR = Fn4220(m, 20187664)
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
	Fn4147(m, 16960581, 3284)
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
	Fn2144(m, b)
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
	Fn2144(m, b)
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
	Fn2144(m, i)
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
	Fn4147(m, 16960581, 569)
	a = m.M
	aa = -1
	goto q
ac:
	ck = Fn1566(m, b, i)
	a = m.M
	aa = ck
	goto q
X:
	co = *(*int32)(unsafe.Add(a, uint32(b+12)))
	cp = *(*int32)(unsafe.Add(a, uint32(b+8)))
	cq = Fn2575(m, co, cp)
	a = m.M
	n = cq
	goto Y
Z:
	cr = Fn4654(m, l0, 16845477, n)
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
	Fn2144(m, n)
	a = m.M
h:
	c = cr >> 31
	goto a
}
func Fn5526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aq = Fn1132(m, ap)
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
	F = Fn3112(m, D+B*q, B, A, b, 1)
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
	aj = Fn4103(m, ai, 16797353, 0)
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
func Fn5631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn2574(m, u, v)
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
	if x == 20193232 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x+84)))
	if ay&536870912 != 0 {
		goto e
	}
	az = Fn2627(m, x, 20193232)
	a = m.M
	if az != 0 {
		goto e
	}
	Fn4147(m, 16960634, 2624)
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
	Fn2144(m, e)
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
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = Fn4103(m, aK, 16849480, d+16)
	a = m.M
	h = i
a:
	m.G0 = d + 48
	return h
e:
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aA != 20225472 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if C != -1 {
		L = C
		goto j
	}
q:
	D = Fn2165(m, e)
	a = m.M
	if D != -1 {
		L = D
		goto j
	}
	n = 0
	j = Fn4125(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(j+4)))
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	if aB == E {
		goto r
	}
	Fn4105(m, j)
	a = m.M
	b = n
	goto c
j:
	aF = Fn1781(m, w, e, L, f+12)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = aG
	goto c
r:
	F = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if F != 20193232 {
		goto s
	}
	H = 17036955
	I = E
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	aE = Fn4103(m, I, H, f)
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
	Fn2144(m, j)
	a = m.M
	b = n
	goto c
s:
	aC = Fn2627(m, F, 20193232)
	a = m.M
	if aC != 0 {
		goto u
	}
	G = 17036996
v:
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	H = G
	I = aD
	goto t
u:
	G = 17036955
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
	if z == 20193232 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if aV&536870912 != 0 {
		goto f
	}
	aW = Fn2627(m, z, 20193232)
	a = m.M
	if aW != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2624)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[24]))
	a7 = Fn4103(m, a6, 16849230, d)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[24]))
	aR = Fn4103(m, aQ, 17026967, d+32)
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
	Fn2144(m, q)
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
	Fn2144(m, r)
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
	if aX != 20225472 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if af != -1 {
		ao = af
		goto k
	}
E:
	ag = Fn2165(m, l)
	a = m.M
	if ag != -1 {
		ao = ag
		goto k
	}
	s = 0
	k = Fn4125(m)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	if aY == ah {
		goto F
	}
	Fn4105(m, k)
	a = m.M
	c = s
	goto d
k:
	a2 = Fn1781(m, y, l, ao, g+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = a3
	goto d
F:
	ai = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ai != 20193232 {
		goto G
	}
	ak = 17036955
	al = ah
H:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	a1 = Fn4103(m, al, ak, g)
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
	Fn2144(m, k)
	a = m.M
	c = s
	goto d
G:
	aZ = Fn2627(m, ai, 20193232)
	a = m.M
	if aZ != 0 {
		goto I
	}
	aj = 17036996
J:
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = aj
	al = a0
	goto H
I:
	aj = 17036955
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
	Fn2144(m, t)
	a = m.M
	goto b
}
func Fn5715(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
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
				Fn2144(m, i)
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
				Fn2144(m, j)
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
							Fn2144(m, l)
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
		Fn2365(m, aa)
		a = m.M
		Fn2365(m, b)
		a = m.M
	}
	return 0
}
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = Fn4244(m, l1, l2, g, l3, 20446400, v, v, g, g, l)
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
	if V != 20182860 {
		goto k
	}
	ak = *(*float64)(unsafe.Add(a, uint32(p+8)))
	d = ak
f:
	A = 4
	q = *(*int32)(unsafe.Add(a, uint32(h+A)))
	Y = *(*int32)(unsafe.Add(a, uint32(q+A)))
	if Y != 20182860 {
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
	O = 20150632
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
	P = Fn1341(m, p)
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
	Q = Fn1341(m, q)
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
	Fn4116(m, ah, 16908415)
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
	if ae != 20182860 {
		goto v
	}
	an = *(*float64)(unsafe.Add(a, uint32(r+8)))
	f = t
	i = an
	goto c
t:
	ab = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ab != 20182860 {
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
	R = Fn1341(m, j)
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
	S = Fn1341(m, r)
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
	O = 20150616
	goto p
}
func Fn5999(m *base.Module, l0 int32, l1 int32) int32 {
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
	if ab == 20158236 {
		goto n
	}
	aW = Fn2627(m, ab, 20158236)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = a0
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
	ar = C*112 + 17574544 + H<<4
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
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	Q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	if Q == a4 {
		goto B
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18]))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19]))) = a6 + -1
	o = Q
h:
	Fn2197(m, o)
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
	n = Fn974(m, l1)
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
	Fn2144(m, n)
	a = m.M
i:
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = bc
	*(*float64)(unsafe.Add(a, uint32(i))) = bd
	goto c
D:
	aX = Fn4117(m)
	a = m.M
	if aX != 0 {
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(i))) = -4616189618054758400
		goto c
	}
	be = Fn1341(m, l1)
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
	bf = Fn12586(m, K)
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
	*(*int32)(unsafe.Add(a, _consts[13])) = a3
	Z = aT
	aa = aU
	goto A
r:
	a1 = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = a1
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
	Fn6000(m, an, base.F64_sub(aO, c), base.F64_neg(d))
	a = m.M
	bk = *(*float64)(unsafe.Add(a, uint32(b)+24))
	h = *(*float64)(unsafe.Add(a, uint32(b)+16))
	Fn6000(m, an, base.F64_add(c, aO), d)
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
	bq = Fn12586(m, u)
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
		bg = Fn12557(m, g)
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
	bj = *(*float64)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[74])))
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
	bh = *(*float64)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[75])))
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
	bi = Fn12557(m, base.F64_abs(base.F64_div(g, c)))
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
		bm = Fn12557(m, h)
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
	bp = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[74])))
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
	bn = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[75])))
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
	bo = Fn12557(m, base.F64_abs(base.F64_div(h, s)))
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
		br = Fn12586(m, base.F64_add(base.F64_add(u, u), base.F64_div(aP, base.F64_add(u, base.F64_sqrt(base.F64_add(base.F64_mul(t, t), aP))))))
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
	bs = Fn12588(m, base.F64_add(u, base.F64_div(aQ, base.F64_add(base.F64_sqrt(base.F64_add(aQ, aR)), aR))))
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
	J = Fn2372(m, 24)
	a = m.M
	if J == 0 {
		a7 = Fn4137(m)
		a = m.M
		at = a7
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 20158236
	as = *(*int32)(unsafe.Add(a, _consts[20]))
	if 1073741823 < as {
		o = J
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = as + 1
	o = J
	goto h
}
func Fn6504(m *base.Module, l0 int32) int32 {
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
	if s == 20198044 {
		goto c
	}
	L = Fn2627(m, s, 20198044)
	a = m.M
	if L != 0 {
		goto c
	}
	N = Fn4136(m)
	a = m.M
	b = 0
f:
	t = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	e = Fn2363(m, t, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	u = -1
	if e == 0 {
		k = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 18243280
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 18207824
	*(*int32)(unsafe.Add(a, uint32(e))) = 17000317
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 18248992
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 18246496
	v = 12
	*(*int32)(unsafe.Add(a, uint32(e+v))) = 16787545
	w = b + 4
	x = 2
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	d = Fn2363(m, x, 40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+v))) = d
	if d == 0 {
		k = u
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3148
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 3149
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = j
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 17000317
	y = b + 12
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(g+68))) = j
	*(*int64)(unsafe.Add(a, uint32(g+56))) = j
	*(*int64)(unsafe.Add(a, uint32(g+44))) = j
	*(*int32)(unsafe.Add(a, uint32(g+64))) = 3150
	*(*int32)(unsafe.Add(a, uint32(g+76))) = n
	*(*int32)(unsafe.Add(a, uint32(g+52))) = 3151
	*(*int32)(unsafe.Add(a, uint32(g+40))) = 17002669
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
	T = Fn12680(m, f|6, S)
	a = m.M
	if r != 0 {
		goto k
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, V, 16865333)
	a = m.M
	i = U
e:
	W = Fn4654(m, l0, f, i)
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
	Fn2144(m, i)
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
	h = Fn4220(m, 20155396)
	a = m.M
	if h == 0 {
		i = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+12))) = 16874846
	*(*int32)(unsafe.Add(a, uint32(h+8))) = r
	i = h
	goto e
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		Fn4116(m, an, 16914407)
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
	g = Fn849(m, l2)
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
	Fn2144(m, b)
	a = m.M
k:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, av, 16799587)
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
	Fn2144(m, g)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Fn4116(m, as, 16914407)
	a = m.M
	return 0
p:
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[76]))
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
	ax = Fn3721(m, y, 2)
	a = m.M
	if ax == x {
		goto r
	}
	o = y + 88
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	i = Fn3052(m, 16924155)
	a = m.M
	if i == H {
		goto d
	}
	Fn4107(m, y, az, i)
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
	Fn2144(m, i)
	a = m.M
d:
	j = 0
	Fn4119(m, 16924106, j)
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
	Fn2144(m, p)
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
	aN = Fn6695(m, l0, l1)
	a = m.M
	if aN == -1 {
		f = n
		goto b
	}
	al = l1 + 58
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	aP = aO | 1
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aP)
	f = 20198636
	goto b
s:
	R = 16915947
	S = Fn12685(m, R)
	a = m.M
	if -1 < S {
		goto t
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aJ, 16900328)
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
	Fn2144(m, b)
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
	aH = Fn2627(m, k, d)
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
	aB = Fn4118(m, b, aA)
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
	aL = *(*int32)(unsafe.Add(a, _consts[24]))
	e = Fn862(m, aL, h)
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
	Fn2144(m, h)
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
	Fn2144(m, b)
	a = m.M
	return 0
t:
	T = 0
	aK = Fn3050(m, R, S, 1, T, T)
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
	Fn2144(m, s)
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
	Fn2144(m, t)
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
	Fn2144(m, b)
	a = m.M
	l = e
	goto f
}
func Fn6712(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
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
				Fn2144(m, i)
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
				Fn2144(m, j)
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
				Fn2144(m, k)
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
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+57))) = uint8(V)
	Fn1907(m, l0)
	a = m.M
	return V
}
func Fn7003(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = 20199428
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 20477916 {
		c = d
		goto a
	}
	ac = 20477916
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
	if v == 20477916 {
		c = d
		goto a
	}
	ai = 20477916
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
	if B == 20475824 {
		goto u
	}
	ao = 20475824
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
	if H == 20475824 {
		goto y
	}
	au = 20475824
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
	f = *(*int32)(unsafe.Add(a, uint32(aB<<2)+uint32(_consts[77])))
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
	h = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[77])))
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
	a8 = Fn4103(m, a7, 16958502, e)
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
	if S == 20474960 {
		goto P
	}
	aG = 20474960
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
	bi = Fn6969(m, b+28, b+24, b+20)
	a = m.M
	if bi < 0 {
		o = aM
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ab != 20475824 {
		goto T
	}
	bj = Fn6953(m, aa, Z, Y, 20475824)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[78]))
	if a9 == 20474960 {
		c = 20475268
		goto a
	}
X:
	R = 0
	ba = *(*int32)(unsafe.Add(a, _consts[79]))
	j = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, 20474960, R)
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
	if ab == 20477916 {
		k = 0
		bk = Fn6954(m, aa, Z, Y, k, k, k, k, 20198636, k, 20477916)
		a = m.M
		o = bk
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	bl = Fn867(m, ab, 16897951, b)
	a = m.M
	o = bl
	goto g
}
func Fn7456(m *base.Module, l0 int32) int32 {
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
				Fn2144(m, b)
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
				Fn2144(m, c)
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
				Fn2144(m, d)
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
				Fn2144(m, e)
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
				Fn2144(m, f)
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
				Fn2144(m, g)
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
				Fn2144(m, h)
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
				Fn2144(m, i)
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
				Fn2144(m, j)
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
				Fn2144(m, k)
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
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2144(m, x)
	a = m.M
	b = G
a:
	m.G0 = o + 16
	return b
h:
	H = -1
	bv = 0
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	if z == bv {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80]))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[81]))) = bx + -1
	Fn2197(m, z)
	a = m.M
	e = z
v:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[17]))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+3836)))
	al = ak + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	I = e + -8
	*(*int32)(unsafe.Add(a, uint32(am))) = I
	an = e + -4
	by = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = am | by&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = ai
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20193444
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
	if K == 20193232 {
		goto y
	}
	bB = Fn2627(m, K, 20193232)
	a = m.M
	if bB == 0 {
		goto z
	}
y:
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bC, 16792923)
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
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ah = Fn4220(m, 20190240)
	a = m.M
	if ah != 0 {
		e = ah
		goto v
	}
	Fn1777(m, 20193444)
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
	Fn2144(m, c)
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
	Fn2144(m, w)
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
	bD = Fn1792(m, ap, J, c)
	a = m.M
	L = bD
	goto i
z:
	Fn4147(m, 16960634, 2799)
	a = m.M
	L = -1
	goto i
A:
	O = 0
	j = Fn3353(m, 20228184, l0, O)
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
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82])))
	if B == bE {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[82]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[83]))) = bG + -1
	Fn2197(m, B)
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
	ay = *(*int32)(unsafe.Add(a, _consts[17]))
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
	p = Fn2068(m, 20497304, k, aE, aE)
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
	Fn2144(m, k)
	a = m.M
l:
	if p == 0 {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(N+204)))
	h = Fn3353(m, 20228184, bN, p)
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
	Fn2144(m, p)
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
	if bR != 20225472 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aM != -1 {
		aV = aM
		goto n
	}
K:
	aN = Fn2165(m, q)
	a = m.M
	if aN != -1 {
		aV = aN
		goto n
	}
	l = Fn4125(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aO = *(*int32)(unsafe.Add(a, _consts[6]))
	if bS == aO {
		goto L
	}
	Fn4105(m, l)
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
	Fn2144(m, D)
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
	Fn4120(m, 16982736, o, 0)
	a = m.M
	m.G0 = V + bj
	W = bh
	X = bi
	goto p
J:
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aW == 20213584 {
		goto M
	}
	bX = Fn2627(m, aW, 20213584)
	a = m.M
	if bX == 0 {
		goto N
	}
M:
	bY = Fn2470(m, d, h)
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
	if ca != 20225472 {
		goto O
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if a7 != -1 {
		bg = a7
		goto r
	}
O:
	a8 = Fn2165(m, t)
	a = m.M
	if a8 != -1 {
		bg = a8
		goto r
	}
	n = Fn4125(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(n+4)))
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	if cb == a9 {
		goto P
	}
	Fn4105(m, n)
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
	at = Fn4222(m, 20216096, 2)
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
	Fn2144(m, j)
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
	Fn2144(m, g)
	a = m.M
	C = P
	goto b
n:
	bW = Fn1813(m, aL, q, aV)
	a = m.M
	s = bW
	goto c
L:
	aP = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	if aP != 20193232 {
		goto Q
	}
	aR = 17036955
	aS = aO
R:
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	bV = Fn4103(m, aS, aR, r)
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
	Fn2144(m, l)
	a = m.M
	s = R
	goto c
Q:
	bT = Fn2627(m, aP, 20193232)
	a = m.M
	if bT != 0 {
		goto S
	}
	aQ = 17036996
T:
	bU = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = aQ
	aS = bU
	goto R
S:
	aQ = 17036955
	goto T
N:
	aX = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aX == 20214160 {
		goto U
	}
	bZ = Fn2627(m, aX, 20214160)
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
	if b1 != 20214160 {
		goto g
	}
	b2 = Fn4225(m, d)
	a = m.M
	if b2 != 0 {
		goto g
	}
	b3 = Fn4225(m, h)
	a = m.M
	if b3 == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, _consts[17]))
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
	b6 = Fn2470(m, d, h)
	a = m.M
	T = b6
	goto q
t:
	Fn4147(m, 16960608, 3121)
	a = m.M
	T = -1
	goto q
r:
	cf = Fn1813(m, a6, t, bg)
	a = m.M
	v = cf
	goto d
P:
	ba = *(*int32)(unsafe.Add(a, uint32(a6+4)))
	if ba != 20193232 {
		goto V
	}
	bc = 17036955
	bd = a9
W:
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	ce = Fn4103(m, bd, bc, u)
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
	Fn2144(m, n)
	a = m.M
	v = U
	goto d
V:
	cc = Fn2627(m, ba, 20193232)
	a = m.M
	if cc != 0 {
		goto X
	}
	bb = 17036996
Y:
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	bc = bb
	bd = cd
	goto W
X:
	bb = 17036955
	goto Y
}
func Fn7824(m *base.Module, l0 int32) int32 {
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
	if al == 20198044 {
		goto b
	}
	bj = Fn2627(m, al, 20198044)
	a = m.M
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bk, 16923486)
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
	if an == 20198044 {
		goto d
	}
	bq = Fn2627(m, an, 20198044)
	a = m.M
	if bq != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, br, 16923486)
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
	if ap == 20198044 {
		goto f
	}
	bx = Fn2627(m, ap, 20198044)
	a = m.M
	if bx != 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, by, 16923486)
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
	if ar == 20198044 {
		goto h
	}
	bE = Fn2627(m, ar, 20198044)
	a = m.M
	if bE != 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bF, 16923486)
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
	if at == 20198044 {
		goto j
	}
	bL = Fn2627(m, at, 20198044)
	a = m.M
	if bL != 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bM, 16923486)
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
	if av == 20198044 {
		goto l
	}
	bS = Fn2627(m, av, 20198044)
	a = m.M
	if bS != 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bT, 16923486)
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
	if ax == 20198044 {
		goto n
	}
	bZ = Fn2627(m, ax, 20198044)
	a = m.M
	if bZ != 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, b0, 16923486)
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
	if az == 20198044 {
		goto p
	}
	b6 = Fn2627(m, az, 20198044)
	a = m.M
	if b6 != 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, b7, 16923486)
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
	if aB == 20198044 {
		goto r
	}
	cd = Fn2627(m, aB, 20198044)
	a = m.M
	if cd != 0 {
		goto r
	}
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ce, 16923486)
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
	if aD == 20198044 {
		goto t
	}
	ck = Fn2627(m, aD, 20198044)
	a = m.M
	if ck != 0 {
		goto t
	}
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cl, 16923486)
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
	if aF == 20198044 {
		goto v
	}
	cr = Fn2627(m, aF, 20198044)
	a = m.M
	if cr != 0 {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cs, 16923486)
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
	if aH == 20198044 {
		goto x
	}
	cy = Fn2627(m, aH, 20198044)
	a = m.M
	if cy != 0 {
		goto x
	}
	cz = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cz, 16923486)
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
	if aJ == 20198044 {
		goto z
	}
	cF = Fn2627(m, aJ, 20198044)
	a = m.M
	if cF != 0 {
		goto z
	}
	cG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cG, 16923486)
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
	if aL == 20198044 {
		goto B
	}
	cM = Fn2627(m, aL, 20198044)
	a = m.M
	if cM != 0 {
		goto B
	}
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cN, 16923486)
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
	if aN == 20198044 {
		goto D
	}
	cT = Fn2627(m, aN, 20198044)
	a = m.M
	if cT != 0 {
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cU, 16923486)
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
	if aP == 20198044 {
		goto F
	}
	c0 = Fn2627(m, aP, 20198044)
	a = m.M
	if c0 != 0 {
		goto F
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c1, 16923486)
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
	if aR == 20198044 {
		goto H
	}
	c7 = Fn2627(m, aR, 20198044)
	a = m.M
	if c7 != 0 {
		goto H
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, c8, 16923486)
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
	if aT == 20198044 {
		goto J
	}
	de = Fn2627(m, aT, 20198044)
	a = m.M
	if de != 0 {
		goto J
	}
	df = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, df, 16923486)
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
	if aV == 20198044 {
		goto L
	}
	dl = Fn2627(m, aV, 20198044)
	a = m.M
	if dl != 0 {
		goto L
	}
	dm = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dm, 16923486)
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
	if aX == 20198044 {
		goto N
	}
	ds = Fn2627(m, aX, 20198044)
	a = m.M
	if ds != 0 {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dt, 16923486)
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
	if aZ == 20198044 {
		goto P
	}
	dz = Fn2627(m, aZ, 20198044)
	a = m.M
	if dz != 0 {
		goto P
	}
	dA = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dA, 16923486)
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
	if a1 == 20198044 {
		goto R
	}
	dG = Fn2627(m, a1, 20198044)
	a = m.M
	if dG != 0 {
		goto R
	}
	dH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dH, 16923486)
	a = m.M
	ad = -1
S:
	m.G0 = z + 16
	if ad < 0 {
		b = c
		goto a
	}
	a3 = 20198044
	dM = m.G0
	A = dM - 16
	m.G0 = A
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a4 == a3 {
		goto T
	}
	dN = Fn2627(m, a4, 20198044)
	a = m.M
	if dN != 0 {
		goto T
	}
	dO = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dO, 16923486)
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
	if a6 == 20198044 {
		goto V
	}
	dU = Fn2627(m, a6, 20198044)
	a = m.M
	if dU != 0 {
		goto V
	}
	dV = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, dV, 16923486)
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
	if a8 == 20198044 {
		goto X
	}
	d1 = Fn2627(m, a8, 20198044)
	a = m.M
	if d1 != 0 {
		goto X
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, d2, 16923486)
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
	if ba == 20198044 {
		goto Z
	}
	d8 = Fn2627(m, ba, 20198044)
	a = m.M
	if d8 != 0 {
		goto Z
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, d9, 16923486)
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
	if bc == 20198044 {
		goto ab
	}
	ef = Fn2627(m, bc, 20198044)
	a = m.M
	if ef != 0 {
		goto ab
	}
	eg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, eg, 16923486)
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
	if be == 20198044 {
		goto ad
	}
	em = Fn2627(m, be, 20198044)
	a = m.M
	if em != 0 {
		goto ad
	}
	en = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, en, 16923486)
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
	if bg == 20198044 {
		goto af
	}
	et = Fn2627(m, bg, 20198044)
	a = m.M
	if et != 0 {
		goto af
	}
	eu = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, eu, 16923486)
	a = m.M
	ak = -1
ag:
	m.G0 = G + 16
	b = ak >> 31
a:
	return b
b:
	am = Fn2105(m, l0)
	a = m.M
	if am == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[8]))
		bm = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d))) = bm
		bn = Fn4103(m, bl, 16964383, d)
		a = m.M
		H = -1
		goto c
	}
	bo = Fn1870(m, am, 16918110, 20180992)
	a = m.M
	H = bo
	goto c
d:
	ao = Fn2105(m, l0)
	a = m.M
	if ao == 0 {
		bs = *(*int32)(unsafe.Add(a, _consts[8]))
		bt = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(e))) = bt
		bu = Fn4103(m, bs, 16964383, e)
		a = m.M
		I = -1
		goto e
	}
	bv = Fn1870(m, ao, 16918188, 20197256)
	a = m.M
	I = bv
	goto e
f:
	aq = Fn2105(m, l0)
	a = m.M
	if aq == 0 {
		bz = *(*int32)(unsafe.Add(a, _consts[8]))
		bA = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(f))) = bA
		bB = Fn4103(m, bz, 16964383, f)
		a = m.M
		J = -1
		goto g
	}
	bC = Fn1870(m, aq, 16918457, 20197256)
	a = m.M
	J = bC
	goto g
h:
	as = Fn2105(m, l0)
	a = m.M
	if as == 0 {
		bG = *(*int32)(unsafe.Add(a, _consts[8]))
		bH = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = bH
		bI = Fn4103(m, bG, 16964383, g)
		a = m.M
		K = -1
		goto i
	}
	bJ = Fn1870(m, as, 16918379, 20155396)
	a = m.M
	K = bJ
	goto i
j:
	au = Fn2105(m, l0)
	a = m.M
	if au == 0 {
		bN = *(*int32)(unsafe.Add(a, _consts[8]))
		bO = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(h))) = bO
		bP = Fn4103(m, bN, 16964383, h)
		a = m.M
		L = -1
		goto k
	}
	bQ = Fn1870(m, au, 16918314, 20155656)
	a = m.M
	L = bQ
	goto k
l:
	aw = Fn2105(m, l0)
	a = m.M
	if aw == 0 {
		bU = *(*int32)(unsafe.Add(a, _consts[8]))
		bV = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(i))) = bV
		bW = Fn4103(m, bU, 16964383, i)
		a = m.M
		N = -1
		goto m
	}
	bX = Fn1870(m, aw, 16918084, 20158932)
	a = m.M
	N = bX
	goto m
n:
	ay = Fn2105(m, l0)
	a = m.M
	if ay == 0 {
		b1 = *(*int32)(unsafe.Add(a, _consts[8]))
		b2 = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(j))) = b2
		b3 = Fn4103(m, b1, 16964383, j)
		a = m.M
		O = -1
		goto o
	}
	b4 = Fn1870(m, ay, 16918402, 20157512)
	a = m.M
	O = b4
	goto o
p:
	aA = Fn2105(m, l0)
	a = m.M
	if aA == 0 {
		b8 = *(*int32)(unsafe.Add(a, _consts[8]))
		b9 = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = b9
		ca = Fn4103(m, b8, 16964383, k)
		a = m.M
		P = -1
		goto q
	}
	cb = Fn1870(m, aA, 16918355, 20180164)
	a = m.M
	P = cb
	goto q
r:
	aC = Fn2105(m, l0)
	a = m.M
	if aC == 0 {
		cf = *(*int32)(unsafe.Add(a, _consts[8]))
		cg = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = cg
		ch = Fn4103(m, cf, 16964383, l)
		a = m.M
		Q = -1
		goto s
	}
	ci = Fn1870(m, aC, 16917986, 20214624)
	a = m.M
	Q = ci
	goto s
t:
	aE = Fn2105(m, l0)
	a = m.M
	if aE == 0 {
		cm = *(*int32)(unsafe.Add(a, _consts[8]))
		cn = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(n))) = cn
		co = Fn4103(m, cm, 16964383, n)
		a = m.M
		R = -1
		goto u
	}
	cp = Fn1870(m, aE, 16918369, 20184124)
	a = m.M
	R = cp
	goto u
v:
	aG = Fn2105(m, l0)
	a = m.M
	if aG == 0 {
		ct = *(*int32)(unsafe.Add(a, _consts[8]))
		cu = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(o))) = cu
		cv = Fn4103(m, ct, 16964383, o)
		a = m.M
		S = -1
		goto w
	}
	cw = Fn1870(m, aG, 16917854, 20183584)
	a = m.M
	S = cw
	goto w
x:
	aI = Fn2105(m, l0)
	a = m.M
	if aI == 0 {
		cA = *(*int32)(unsafe.Add(a, _consts[8]))
		cB = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = cB
		cC = Fn4103(m, cA, 16964383, p)
		a = m.M
		T = -1
		goto y
	}
	cD = Fn1870(m, aI, 16918291, 20184656)
	a = m.M
	T = cD
	goto y
z:
	aK = Fn2105(m, l0)
	a = m.M
	if aK == 0 {
		cH = *(*int32)(unsafe.Add(a, _consts[8]))
		cI = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(q))) = cI
		cJ = Fn4103(m, cH, 16964383, q)
		a = m.M
		U = -1
		goto A
	}
	cK = Fn1870(m, aK, 16918115, 20179604)
	a = m.M
	U = cK
	goto A
B:
	aM = Fn2105(m, l0)
	a = m.M
	if aM == 0 {
		cO = *(*int32)(unsafe.Add(a, _consts[8]))
		cP = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(r))) = cP
		cQ = Fn4103(m, cO, 16964383, r)
		a = m.M
		V = -1
		goto C
	}
	cR = Fn1870(m, aM, 16847640, 20179100)
	a = m.M
	V = cR
	goto C
D:
	aO = Fn2105(m, l0)
	a = m.M
	if aO == 0 {
		cV = *(*int32)(unsafe.Add(a, _consts[8]))
		cW = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(s))) = cW
		cX = Fn4103(m, cV, 16964383, s)
		a = m.M
		W = -1
		goto E
	}
	cY = Fn1870(m, aO, 16918020, 20159484)
	a = m.M
	W = cY
	goto E
F:
	aQ = Fn2105(m, l0)
	a = m.M
	if aQ == 0 {
		c2 = *(*int32)(unsafe.Add(a, _consts[8]))
		c3 = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(t))) = c3
		c4 = Fn4103(m, c2, 16964383, t)
		a = m.M
		X = -1
		goto G
	}
	c5 = Fn1870(m, aQ, 16918494, 20184656)
	a = m.M
	X = c5
	goto G
H:
	aS = Fn2105(m, l0)
	a = m.M
	if aS == 0 {
		c9 = *(*int32)(unsafe.Add(a, _consts[8]))
		da = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(u))) = da
		db = Fn4103(m, c9, 16964383, u)
		a = m.M
		Y = -1
		goto I
	}
	dc = Fn1870(m, aS, 16917946, 20187136)
	a = m.M
	Y = dc
	goto I
J:
	aU = Fn2105(m, l0)
	a = m.M
	if aU == 0 {
		dg = *(*int32)(unsafe.Add(a, _consts[8]))
		dh = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(v))) = dh
		di = Fn4103(m, dg, 16964383, v)
		a = m.M
		Z = -1
		goto K
	}
	dj = Fn1870(m, aU, 16917875, 20160736)
	a = m.M
	Z = dj
	goto K
L:
	aW = Fn2105(m, l0)
	a = m.M
	if aW == 0 {
		dn = *(*int32)(unsafe.Add(a, _consts[8]))
		do = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(w))) = do
		dp = Fn4103(m, dn, 16964383, w)
		a = m.M
		aa = -1
		goto M
	}
	dq = Fn1870(m, aW, 16918063, 20159212)
	a = m.M
	aa = dq
	goto M
N:
	aY = Fn2105(m, l0)
	a = m.M
	if aY == 0 {
		du = *(*int32)(unsafe.Add(a, _consts[8]))
		dv = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(x))) = dv
		dw = Fn4103(m, du, 16964383, x)
		a = m.M
		ab = -1
		goto O
	}
	dx = Fn1870(m, aY, 16918089, 20158720)
	a = m.M
	ab = dx
	goto O
P:
	a0 = Fn2105(m, l0)
	a = m.M
	if a0 == 0 {
		dB = *(*int32)(unsafe.Add(a, _consts[8]))
		dC = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(y))) = dC
		dD = Fn4103(m, dB, 16964383, y)
		a = m.M
		ac = -1
		goto Q
	}
	dE = Fn1870(m, a0, 16918464, 20156008)
	a = m.M
	ac = dE
	goto Q
R:
	a2 = Fn2105(m, l0)
	a = m.M
	if a2 == 0 {
		dI = *(*int32)(unsafe.Add(a, _consts[8]))
		dJ = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(z))) = dJ
		dK = Fn4103(m, dI, 16964383, z)
		a = m.M
		ad = -1
		goto S
	}
	dL = Fn1870(m, a2, 16918143, 20160200)
	a = m.M
	ad = dL
	goto S
T:
	a5 = Fn2105(m, l0)
	a = m.M
	if a5 == 0 {
		dP = *(*int32)(unsafe.Add(a, _consts[8]))
		dQ = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(A))) = dQ
		dR = Fn4103(m, dP, 16964383, A)
		a = m.M
		ae = -1
		goto U
	}
	dS = Fn1870(m, a5, 16918391, a3)
	a = m.M
	ae = dS
	goto U
V:
	a7 = Fn2105(m, l0)
	a = m.M
	if a7 == 0 {
		dW = *(*int32)(unsafe.Add(a, _consts[8]))
		dX = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(B))) = dX
		dY = Fn4103(m, dW, 16964383, B)
		a = m.M
		af = -1
		goto W
	}
	dZ = Fn1870(m, a7, 16918346, 20198824)
	a = m.M
	af = dZ
	goto W
X:
	a9 = Fn2105(m, l0)
	a = m.M
	if a9 == 0 {
		d3 = *(*int32)(unsafe.Add(a, _consts[8]))
		d4 = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(C))) = d4
		d5 = Fn4103(m, d3, 16964383, C)
		a = m.M
		ag = -1
		goto Y
	}
	d6 = Fn1870(m, a9, 16918475, 20199216)
	a = m.M
	ag = d6
	goto Y
Z:
	bb = Fn2105(m, l0)
	a = m.M
	if bb == 0 {
		ea = *(*int32)(unsafe.Add(a, _consts[8]))
		eb = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(D))) = eb
		ec = Fn4103(m, ea, 16964383, D)
		a = m.M
		ah = -1
		goto aa
	}
	ed = Fn1870(m, bb, 16936753, 20198424)
	a = m.M
	ah = ed
	goto aa
ab:
	bd = Fn2105(m, l0)
	a = m.M
	if bd == 0 {
		eh = *(*int32)(unsafe.Add(a, _consts[8]))
		ei = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(E))) = ei
		ej = Fn4103(m, eh, 16964383, E)
		a = m.M
		ai = -1
		goto ac
	}
	ek = Fn1870(m, bd, 16918332, 20429180)
	a = m.M
	ai = ek
	goto ac
ad:
	bf = Fn2105(m, l0)
	a = m.M
	if bf == 0 {
		eo = *(*int32)(unsafe.Add(a, _consts[8]))
		ep = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(F))) = ep
		eq = Fn4103(m, eo, 16964383, F)
		a = m.M
		aj = -1
		goto ae
	}
	er = Fn1870(m, bf, 16918304, 20227892)
	a = m.M
	aj = er
	goto ae
af:
	bh = Fn2105(m, l0)
	a = m.M
	if bh == 0 {
		ev = *(*int32)(unsafe.Add(a, _consts[8]))
		ew = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(G))) = ew
		ex = Fn4103(m, ev, 16964383, G)
		a = m.M
		ak = -1
		goto ag
	}
	ey = Fn1870(m, bh, 16918041, 20159776)
	a = m.M
	ak = ey
	goto ag
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn8203(m, b+N, b+144, base.B2i32(l3 == x), x, aw, 0, O)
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
	Fn8203(m, T, U, Z, Z, az, int64(uint64(l&(az^-1))>>63)+J, C)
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
	Fn8203(m, T, U, 1, 0, aA, int64(uint64(l&(aA^-1))>>63)+J, e)
	a = m.M
	Fn8214(m, e, 128)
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
func Fn8223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn8171(m, 10, b, b+320, 104)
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
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 16961452
	bc = *(*int32)(unsafe.Add(a, _consts[51]))
	bd = Fn12634(m, bc, 17055801, e)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8186(m, b+432, l1, l2)
	a = m.M
	goto e
y:
	k = b + 320
	aW = m.G0
	c = aW - 288
	m.G0 = c
	Y = 2
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16961452
	a0 = *(*int32)(unsafe.Add(a, _consts[51]))
	a1 = Fn12634(m, a0, 17055801, c)
	a = m.M
	Fn12462(m, 253)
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
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 16961452
	a6 = *(*int32)(unsafe.Add(a, _consts[51]))
	a7 = Fn12634(m, a6, 17055801, d)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.G0 = c + 288
	goto O
a:
	Fn8170(m, c+32, b)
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
	Fn8171(m, 10, b, l3+A*104, am)
	a = m.M
	goto z
S:
	m.G0 = d + 288
	goto ab
b:
	Fn8170(m, d+32, b)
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
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 16961452
	bi = *(*int32)(unsafe.Add(a, _consts[51]))
	bj = Fn12634(m, bi, 17055801, f)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.G0 = e + 288
	goto ah
c:
	Fn8170(m, e+32, b)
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
	Fn8171(m, 10, b, b+320, 48)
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
	Fn8170(m, f+32, b)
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
func Fn8596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, b, ac, e, y, k, n, ad, o, z, A, h, B, ae, af, p int32
	var ag, q, C, c, D, r, E, ah, ai, F, aj, s, G, t, H, f int32
	var u, I, ak, al, J, v, K, g, w, L, am, an, N, ao, ap, l int32
	var O, aq, ar, P, Q, R, S, i, d, T, U, V, W, x, X, as int32
	var at, Y, Z, au, j, aa int32
	ab = m.G0
	b = ab - 16
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ac
b:
	y = e & 3
n:
	if y == 3 {
		goto n
	}
	switch y {
	default:
	case 1:
		goto o
	case 2:
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == e {
		goto p
	}
	O = l
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if l != e {
		e = l
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar != 0 {
		goto r
	}
	Q = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	R = P & 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if R != 1 {
		goto t
	}
	S = P + -1
	if S == 0 {
		goto f
	}
	i = S
u:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if d == T {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(V)
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = W + -1
	if W != V {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if x == 0 {
		goto g
	}
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(X)
	as = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if as == X {
		goto g
	}
	Fn12725(m, x)
	a = m.M
g:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if at == 2 {
		goto w
	}
	if d == -1 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y + -1
	if Y != 1 {
		goto c
	}
	Fn12725(m, d)
	a = m.M
c:
	if U != 0 {
		i = U
		goto u
	}
f:
	m.G0 = b + 16
	return
v:
	Fn8672(m, 19631636, 43, 19762216)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Z = 0
	au = m.G0
	j = au - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 20089660
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 4
	aa = 19630168
	Fn9160(m, Z, j+8, aa, j+12, aa, Z, b, 19762232)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	k = e
x:
	n = *(*int32)(unsafe.Add(a, _consts[85]))
	if 2 < uint32(n) {
		goto y
	}
	ad = Fn11390(m, n)
	a = m.M
	A = ad
z:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == k {
		goto A
	}
	B = h
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k & -4
	if h != k {
		goto C
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if af != 0 {
		goto D
	}
E:
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	if 2 < uint32(p) {
		goto F
	}
	ag = Fn11390(m, p)
	a = m.M
	c = ag
G:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + -1
	if D != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r == 0 {
		goto h
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(E)
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ah == E {
		goto h
	}
	Fn12725(m, r)
	a = m.M
h:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if ai == 2 {
		goto H
	}
	if c == -1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + -1
	if F != 1 {
		goto d
	}
	Fn12725(m, c)
	a = m.M
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aj == 0 {
		goto E
	}
D:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G + -1
	if G == 1 {
		goto i
	}
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ap
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if w == 0 {
		goto j
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(L)
	am = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if am == L {
		goto j
	}
	Fn12725(m, w)
	a = m.M
j:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if an == 2 {
		goto I
	}
	if g == -1 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N + -1
	if N != 1 {
		goto k
	}
	Fn12725(m, g)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ao
	goto b
J:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K + -1
	if K != 1 {
		goto e
	}
	goto i
C:
	if h&3 != 1 {
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + -1
	if H != 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if u == 0 {
		goto l
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(I)
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ak == I {
		goto l
	}
	Fn12725(m, u)
	a = m.M
l:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if al == 2 {
		goto L
	}
	if f == -1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J + -1
	if J != 1 {
		goto a
	}
	Fn12725(m, f)
	a = m.M
a:
	k = h
	goto x
m:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	o = n + -8
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	if z <= -1 {
		goto m
	}
	A = o
	goto z
A:
	B = b + 4 | 1
	goto B
F:
	q = p + -8
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
	if C <= -1 {
		goto m
	}
	c = q
	goto G
H:
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	goto J
L:
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	O = e + 1
	goto q
r:
	Q = 2
	goto s
w:
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var v, a, w, g, h, i, j, k, x, y, z, l, A, B, C, c int32
	var D, n int32
	var d, o, p, q, r, e, s, t, u, f, E int64
	_ = w
	v = m.G0
	a = v - 96
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	w = base.B2i32(l2 == 1)
	if l2 == 1 {
		g = 3
	} else {
		g = 4
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = g
	if l2 == 1 {
		h = 19764901
	} else {
		h = 19764904
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = h
	i = *(*int32)(unsafe.Add(b, uint32(l1)+36))
	j = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if i != j {
		l = *(*int32)(unsafe.Add(b, uint32(l1)+24))
		if l == 0 {
			s = base.I64_extend_i32_u(int32(4606)) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = s | base.I64_extend_i32_u(l1)
			Fn8591(m, a+64, 17040219, a+24)
			b = m.M
			t = s
		} else {
			*(*int32)(unsafe.Add(b, uint32(a)+88)) = l
			A = *(*int32)(unsafe.Add(b, uint32(l1)+28))
			*(*int32)(unsafe.Add(b, uint32(a)+92)) = A
			e = base.I64_extend_i32_u(int32(4606)) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = e | base.I64_extend_i32_u(l1)
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+88)
			Fn8591(m, a+64, 17040216, a+24)
			b = m.M
			t = e
		}
		*(*int32)(unsafe.Add(b, uint32(a)+88)) = j
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = t | base.I64_extend_i32_u(a+16)
		u = 32
		f = base.I64_extend_i32_u(int32(4630)) << (uint(u) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = f | base.I64_extend_i32_u(a+12)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = f | base.I64_extend_i32_u(a+88)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = f | base.I64_extend_i32_u(l1+36)
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(int32(4631))<<(uint(u)%64) | base.I64_extend_i32_u(a+64)
		Fn8591(m, a+76, 16889795, a+24)
		b = m.M
		B = *(*int32)(unsafe.Add(b, uint32(a)+64))
		if B == 0 {
		} else {
			C = *(*int32)(unsafe.Add(b, uint32(a)+68))
			Fn12726(m, C)
			b = m.M
		}
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l1)+24))
		if k == 0 {
			o = base.I64_extend_i32_u(int32(4606)) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = o | base.I64_extend_i32_u(l1)
			Fn8591(m, a+64, 17040219, a+24)
			b = m.M
			p = o
		} else {
			*(*int32)(unsafe.Add(b, uint32(a)+88)) = k
			x = *(*int32)(unsafe.Add(b, uint32(l1)+28))
			*(*int32)(unsafe.Add(b, uint32(a)+92)) = x
			d = base.I64_extend_i32_u(int32(4606)) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+32)) = d | base.I64_extend_i32_u(l1)
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = d | base.I64_extend_i32_u(a+88)
			Fn8591(m, a+64, 17040216, a+24)
			b = m.M
			p = d
		}
		*(*int32)(unsafe.Add(b, uint32(a)+88)) = i
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = p | base.I64_extend_i32_u(a+16)
		q = 32
		r = base.I64_extend_i32_u(int32(4630)) << (uint(q) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = r | base.I64_extend_i32_u(a+12)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = r | base.I64_extend_i32_u(a+88)
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(int32(4631))<<(uint(q)%64) | base.I64_extend_i32_u(a+64)
		Fn8591(m, a+76, 16889746, a+24)
		b = m.M
		y = *(*int32)(unsafe.Add(b, uint32(a)+64))
		if y == 0 {
		} else {
			z = *(*int32)(unsafe.Add(b, uint32(a)+68))
			Fn12726(m, z)
			b = m.M
		}
	}
	c = Fn12723(m, 12)
	b = m.M
	if c != 0 {
		D = *(*int32)(unsafe.Add(b, uint32(a)+84))
		*(*int32)(unsafe.Add(b, uint32(c)+8)) = D
		E = *(*int64)(unsafe.Add(b, uint32(a)+76))
		*(*int64)(unsafe.Add(b, uint32(c))) = E
		n = 0
		*(*uint8)(unsafe.Add(b, uint32(l0)+28)) = uint8(n)
		*(*int32)(unsafe.Add(b, uint32(l0)+24)) = 19764056
		*(*int32)(unsafe.Add(b, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(b, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
		m.G0 = a + 96
		return
	}
	Fn11121(m, 12, 4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, R, h, S, T, s, t, d, u, U, v, n, V, w, x int32
	var y, W, X, z, i, Y, Z, aa, ab, e, A, B, ac, ad, ae, af int32
	var j, C, ag, D, c, ah, ai, f, o, E, aj, ak, al, F, G, am int32
	var an, g, p, H, ao, ap, aq, I, J, q, K, r, L, N, k, ar int32
	var O int32
	var as, P, l, at, au, av, aw, ax, ay, az int64
	Q = m.G0
	b = Q - 64
	m.G0 = b
	R = m.G0
	h = R - 16
	m.G0 = h
	if l1 != 0 {
		goto j
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	l = -1
d:
	m.G0 = h + 16
	if l != -1 {
		goto e
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	z = X + 88
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	if i == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, _consts[86]))
	if Z == 2 {
		goto k
	}
	aa = 0
	ab = m.G0
	e = ab - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aa
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 63
	ac = *(*int32)(unsafe.Add(a, _consts[86]))
	if ac != 2 {
		goto l
	}
	Fn4273(m, B)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = A
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ae == ad {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = e + 16
k:
	af = *(*int32)(unsafe.Add(a, _consts[89]))
	if Y == af {
		goto m
	}
	j = b + 24
	C = 0
	ag = m.G0
	D = 48
	c = ag - D
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(C)
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ah)
	Fn11411(m, c+36, c+47)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = aw
	m.G0 = c + D
	ai = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ai == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if o == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 0 {
		goto o
	}
	m.T0[E].(func(*base.Module, int32))(m, o)
	a = m.M
o:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aj != 0 {
		Fn12726(m, o)
		a = m.M
	}
a:
	Fn8823(m, b+16, l1)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if am != 0 {
		goto p
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 64
	return
q:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if an == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == 0 {
		goto s
	}
	m.T0[H].(func(*base.Module, int32))(m, p)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ao != 0 {
		Fn12726(m, p)
		a = m.M
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4643))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+4, 16777665, b+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto h
	}
	Fn2144(m, r)
	a = m.M
h:
	k = Fn12723(m, 12)
	a = m.M
	if k == 0 {
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ar
	az = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(k))) = az
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto g
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+84)))
	s = T & 16777216
	if s != 0 {
		d = l1
		goto i
	}
	t = Fn507(m, l1)
	a = m.M
	if t != 0 {
		d = t
		goto i
	}
	l = -1
	goto d
i:
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(u) {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_s(U * (1 - u&3))
	w = 0
v:
	if s != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	as = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if w != 0 {
		goto w
	}
	P = as
x:
	l = P
	goto d
u:
	v = 8
	n = 1
	V = Fn1664(m, d, h+v, v, n, n, n)
	a = m.M
	w = int32(uint32(V) >> 31)
	goto v
w:
	P = -1
	goto x
l:
	Fn11406(m, e+4)
	a = m.M
	goto f
n:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(ak < al) {
		Fn8601(m, f)
		a = m.M
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
r:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(ap < aq) {
		Fn8601(m, g)
		a = m.M
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
}
func Fn8725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, w, Y, Z, x, k, aa, ab, ac, ad, f, y, z, ae, af int32
	var ag, ah, l, A, ai, B, c, aj, g, n, C, o, e, D, ak, p int32
	var E, F, G, H, al, I, u, am, an, J, q, ao, ap, aq, ar, h int32
	var K, L, as, at, au, av, r, N, aw, O, d, ax, v, P, Q, R int32
	var S, i, s, T, t, U, V, j, W, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	var aQ, aR int64
	_ = ay
	X = m.G0
	b = X - 96
	m.G0 = b
	w = Fn2153(m, l1)
	a = m.M
	if w != 0 {
		goto g
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	x = Z + 88
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	if k == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, _consts[86]))
	if ab == 2 {
		goto i
	}
	ac = 0
	ad = m.G0
	f = ad - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = ac
	z = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 95
	ae = *(*int32)(unsafe.Add(a, _consts[86]))
	if ae != 2 {
		goto j
	}
	Fn4273(m, z)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = y
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ag == af {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = f + 16
i:
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	if aa == ah {
		goto k
	}
	l = b + 56
	A = 0
	ai = m.G0
	B = 48
	c = ai - B
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(A)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aj)
	Fn11411(m, c+36, c+47)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l))) = aD
	m.G0 = c + B
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	o = b + 56
	aE = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn8816(m, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
m:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if ak&2 == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+440)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		I = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
	u = p
o:
	if u != 0 {
		goto p
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	J = an + 88
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	if q == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
	if ap == 2 {
		goto r
	}
	aq = 0
	ar = m.G0
	h = ar - 16
	m.G0 = h
	K = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aq
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 95
	as = *(*int32)(unsafe.Add(a, _consts[86]))
	if as != 2 {
		goto s
	}
	Fn4273(m, L)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = K
	au = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if au == at {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = h + 16
r:
	av = *(*int32)(unsafe.Add(a, _consts[89]))
	if ao == av {
		goto t
	}
	r = b + 56
	N = 0
	aw = m.G0
	O = 48
	d = aw - O
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(N)
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(ax)
	Fn11411(m, d+36, d+47)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = aL
	m.G0 = d + O
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	t = b + 56
	aM = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	Fn8816(m, b)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	j = Fn12723(m, 20)
	a = m.M
	if j == 0 {
		goto v
	}
	W = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = az
	aQ = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(j))) = aR
a:
	m.G0 = b + 96
	return
v:
	Fn8571(m, 1, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = b + 56
	n = Fn12722(m, 8)
	a = m.M
	if n != 0 {
		goto w
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
j:
	Fn11406(m, f+4)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19765396
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(C)
	goto l
q:
	i = b + 56
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto x
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4643))<<32 | base.I64_extend_i32_u(b+44)
	Fn8591(m, l0, 16997175, b+48)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	if Q != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
f:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
c:
	u = I
	goto o
n:
	F = *(*int32)(unsafe.Add(a, uint32(e+12)))
	G = Fn12692(m, F, 46)
	a = m.M
	if G != 0 {
		goto y
	}
	H = F
z:
	al = Fn3052(m, H)
	a = m.M
	I = al
	goto c
y:
	H = G + 1
	goto z
s:
	Fn11406(m, h+4)
	a = m.M
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	goto u
}
func Fn8773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, b, i, e, w, x, y, p, q, r, s, z, A, f, V, t int32
	var j, W, X, Y, d, B, Z, k, C, D, E, F, aa, G, u, ab int32
	var ac, H, l, ad, ae, af, ag, g, I, J, ah, ai, aj, ak, n, K int32
	var al, L, c, am, v, N, O, P, Q, h, o, R, S, T int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int64
	U = m.G0
	b = U - 96
	m.G0 = b
	i = Fn2152(m, l1)
	a = m.M
	if i == 0 {
		goto g
	}
	Fn8802(m, b+48, i)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if x == -1 {
		goto h
	}
	q = e
	r = x
	s = w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
a:
	m.G0 = b + 96
	return
i:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = b + 56
	V = m.G0
	t = V - 16
	m.G0 = t
	j = Fn4125(m)
	a = m.M
	if j == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	if X == 2 {
		goto l
	}
	Fn8564(m, t+15)
	a = m.M
l:
	Y = *(*int32)(unsafe.Add(a, _consts[89]))
	if W == Y {
		goto m
	}
	Fn8565(m, f, j)
	a = m.M
n:
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	an = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn8816(m, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if Z&2 == 0 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+440)))
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < C {
		G = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
	u = k
q:
	if u != 0 {
		goto r
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ac + 88
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	if l == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = *(*int32)(unsafe.Add(a, _consts[86]))
	if ae == 2 {
		goto t
	}
	af = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	I = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = af
	J = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 95
	ah = *(*int32)(unsafe.Add(a, _consts[86]))
	if ah != 2 {
		goto u
	}
	Fn4273(m, J)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = I
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aj == ai {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = g + 16
t:
	ak = *(*int32)(unsafe.Add(a, _consts[89]))
	if ad == ak {
		goto i
	}
	n = b + 56
	K = 0
	al = m.G0
	L = 48
	c = al - L
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(K)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(am)
	Fn11411(m, c+36, c+47)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = au
	m.G0 = c + L
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	av = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	Fn8816(m, b)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 23
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19598774
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
h:
	if e == 0 {
		y = 0
		q = y
		r = y
		s = 1
		goto b
	}
	p = Fn12723(m, e)
	a = m.M
	if p == 0 {
		goto j
	}
	if e == 0 {
		goto w
	}
	base.MemoryCopy(m, p, w, e)
w:
	q = e
	r = e
	s = p
	goto b
m:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8566(m, f)
	a = m.M
	goto n
s:
	h = b + 56
	o = Fn12722(m, 8)
	a = m.M
	if o != 0 {
		goto x
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4643))<<32 | base.I64_extend_i32_u(b+44)
	Fn8591(m, l0, 16997147, b+48)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if O != 0 {
		goto f
	}
	Fn2144(m, v)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
c:
	u = G
	goto q
p:
	D = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = Fn12692(m, D, 46)
	a = m.M
	if E != 0 {
		goto y
	}
	F = D
z:
	aa = Fn3052(m, F)
	a = m.M
	G = aa
	goto c
y:
	F = E + 1
	goto z
u:
	Fn11406(m, g+4)
	a = m.M
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(o))) = 19765396
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(R)
	goto v
}
func Fn8799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, b, J, e, K, r, v, h, w, k, s, x, i, y, l, L int32
	var c, N, O, n, j, z, o, A, P, Q, R, g, t, B, S, T int32
	var U, C, D, V, E, p, F, W, X, G, f, Y, q, u, Z, d int32
	var aa, ab, ac, ad, ae, af, H int64
	I = m.G0
	b = I - 80
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch J {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 178956971 <= uint32(e) {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = e * 12
	if r != 0 {
		goto h
	}
	h = 4
	w = 0
i:
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
k:
	if w != 0 {
		Fn12726(m, h)
		a = m.M
	}
c:
	m.G0 = b + 80
	return
l:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Z = m.G0
	d = Z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	H = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(H)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(H)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8571(m, 4, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		goto o
	}
	u = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
h:
	v = Fn12723(m, r)
	a = m.M
	if v == 0 {
		goto n
	}
	h = v
	w = e
	goto i
j:
	k = h
	s = K
	x = e
p:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
q:
	l = b + 16
	L = m.G0
	c = L - 32
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if O&64 != 0 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, _consts[93]))
	j = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741824 <= j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = j + 1
	if j == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = z + 1
s:
	o = Fn12722(m, 8)
	a = m.M
	if o == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19764944
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
u:
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ad
	m.G0 = c + 32
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 48
	P = Fn8814(m, b+16, b+60)
	a = m.M
	if P != 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	ae = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B == 0 {
		goto w
	}
	m.T0[B].(func(*base.Module, int32))(m, t)
	a = m.M
w:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if S != 0 {
		Fn12726(m, t)
		a = m.M
	}
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	af = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(k))) = af
	E = x + -1
	if E != 0 {
		k = k + 12
		s = s + 4
		x = E
		goto p
	}
	Fn8796(m, l0, h, e, 19775650, 1)
	a = m.M
	p = h
	F = e
x:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if W != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(p+4)))
		Fn12726(m, X)
		a = m.M
	}
	G = F + -1
	if G != 0 {
		p = p + 12
		F = G
		goto x
	}
	goto k
t:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8565(m, c, i)
	a = m.M
	goto u
v:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(T < U) {
		Fn8601(m, g)
		a = m.M
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = Fn12723(m, f)
	a = m.M
	if q == 0 {
		goto l
	}
	if f == 0 {
		u = q
		goto d
	}
	base.MemoryCopy(m, q, Y, f)
	u = q
	goto d
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, aa, ab, s, y, ac, ad, z, l, A, B, ae, g, af, ag int32
	var e, C, ah, n, D, E, F, G, ai, H, t, aj, ak, I, o, al int32
	var am, an, ao, h, J, K, ap, aq, ar, as, p, L, at, N, c, au int32
	var q, av, O, aw, ax, u, P, Q, i, r, R, j, v, ay, az, f int32
	var S, aA, aB, aC, T, U, w, x, V, W, d, X, Y, k int32
	var aD, aE, aF, aG int64
	Z = m.G0
	b = Z - 64
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa != 1 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if ab != 1 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if y != 0 {
		goto h
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ad + 88
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	if l == ac {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	Fn4156(m, l0, l0, 0)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if ah&2 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+432)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		H = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	t = n
k:
	if t != 0 {
		goto l
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	I = ak + 88
	o = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	if o == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	am = *(*int32)(unsafe.Add(a, _consts[86]))
	if am == 2 {
		goto n
	}
	an = 0
	ao = m.G0
	h = ao - 16
	m.G0 = h
	J = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = an
	K = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b + 63
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
	if ap != 2 {
		goto o
	}
	Fn4273(m, K)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = J
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ar == aq {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = h + 16
n:
	as = *(*int32)(unsafe.Add(a, _consts[89]))
	if al == as {
		goto p
	}
	p = b + 24
	L = 0
	at = m.G0
	N = 48
	c = at - N
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(L)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(au)
	Fn11411(m, c+36, c+47)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aG
	m.G0 = c + N
q:
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	az = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	f = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, l2, 19765484, 20)
	a = m.M
	if ay == 0 {
		d = f
		goto a
	}
	if v == 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S == 0 {
		goto s
	}
	m.T0[S].(func(*base.Module, int32))(m, v)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aA == 0 {
		d = f
		goto a
	}
	Fn12726(m, v)
	a = m.M
	d = f
a:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		k = d
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		k = d
		goto b
	}
	Fn2144(m, e)
	a = m.M
	k = d
b:
	m.G0 = b + 64
	return k
p:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4640))<<32 | base.I64_extend_i32_u(b+12)
	w = Fn8682(m, l2, l3, 16997175, b+16)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < V {
		d = w
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = W
	if W != 0 {
		d = w
		goto a
	}
	Fn2144(m, x)
	a = m.M
	d = w
	goto a
m:
	i = b + 24
	r = Fn12722(m, 8)
	a = m.M
	if r != 0 {
		goto t
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8802(m, b+16, q)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	u = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, l2, O, aw)
	a = m.M
	if !(av < 1) {
		Fn12726(m, O)
		a = m.M
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		k = u
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		k = u
		goto b
	}
	Fn2144(m, q)
	a = m.M
	k = u
	goto b
h:
	af = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(s+12)))
	Fn8567(m, y, af, ag)
	a = m.M
	goto c
g:
	ae = m.G0
	g = ae - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = H
	goto k
j:
	E = *(*int32)(unsafe.Add(a, uint32(e+12)))
	F = Fn12692(m, E, 46)
	a = m.M
	if F != 0 {
		goto u
	}
	G = E
v:
	ai = Fn3052(m, G)
	a = m.M
	H = ai
	goto d
u:
	G = F + 1
	goto v
o:
	Fn11406(m, h+4)
	a = m.M
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765396
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(R)
	goto q
r:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[87]))
	if !(aB < aC) {
		Fn8601(m, j)
		a = m.M
		d = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		d = f
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		d = f
		goto a
	}
	Fn2144(m, j)
	a = m.M
	d = f
	goto a
}
func Fn8916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, b, ad, h, ae, z, af, ag, f, A, B, ah, C, ai, D, aj int32
	var E, ak, F, al, am, G, H, an, ao, I, ap, aq, J, o, ar, as int32
	var at, au, i, K, L, av, aw, ax, ay, p, N, az, O, d, aA, j int32
	var q, P, r, Q, aB, aC, R, s, aD, aE, aF, aG, k, S, T, aH int32
	var aI, aJ, aK, t, U, aL, V, e, aM, l, u, W, v, g, aN, aO int32
	var c, aP, aQ, X, aR, aS, n, w, aT, aU, aV, x, aW, aX, Y, Z int32
	var aa, ab, aY, aZ, a0, y int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int64
	var bx, by, bz, bA, bB, bC, bD int64
	_ = aN
	ac = m.G0
	b = ac - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19582851
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(b))) = 19582823
	ad = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 159
	if ad != 2 {
		goto i
	}
	G = 20539408
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn586(m, ao, H, an)
	a = m.M
	if -1 < I {
		goto k
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aq + 88
	o = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	if o == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)+4))
	as = *(*int32)(unsafe.Add(a, _consts[86]))
	if as == 2 {
		goto m
	}
	at = 0
	au = m.G0
	i = au - 16
	m.G0 = i
	K = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = at
	L = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 159
	av = *(*int32)(unsafe.Add(a, _consts[86]))
	if av != 2 {
		goto n
	}
	Fn4273(m, L)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = K
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ax == aw {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = i + 16
m:
	ay = *(*int32)(unsafe.Add(a, _consts[89]))
	if ar == ay {
		goto o
	}
	p = b + 80
	N = 0
	az = m.G0
	O = 48
	d = az - O
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(N)
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aA)
	Fn11411(m, d+36, d+47)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = ba
	m.G0 = d + O
p:
	r = b + 80
	bb = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
e:
	y = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 160
	return
q:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g = b + 16
	aN = 0
	aO = m.G0
	c = aO - 96
	m.G0 = c
	br = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = br
	aP = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if aP == 2 {
		X = 20507956
		goto s
	}
	aQ = Fn8648(m, 20507952, c+48)
	a = m.M
	X = aQ
s:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Fn2167(m, aR, aS)
	a = m.M
	if n != 0 {
		goto t
	}
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aU = *(*int32)(unsafe.Add(a, _consts[86]))
	if aU == 2 {
		goto v
	}
	Fn8564(m, c+95)
	a = m.M
v:
	aV = *(*int32)(unsafe.Add(a, _consts[89]))
	if aT == aV {
		goto w
	}
	Fn8565(m, c+16, w)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	x = c + 16
	bs = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bv
b:
	m.G0 = c + 96
	ab = 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aY != ab {
		goto y
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bC
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	y = ab
	goto a
f:
	v = b + 120
	bn = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bq
	goto e
z:
	l = b + 120
	u = Fn12722(m, 8)
	a = m.M
	if u != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	goto e
i:
	h = b + 16
	ae = 20539404
	z = b + 60
	af = 0
	ag = m.G0
	f = ag - 64
	m.G0 = f
	A = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = af
	B = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	a1 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(f))) = a1
	ah = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ah
	C = 20539408
	ai = *(*int32)(unsafe.Add(a, _consts[94]))
	if ai != 2 {
		goto C
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	Fn4273(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[87])) = A
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aj == D {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = f + 64
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if al != 0 {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = am
	goto j
C:
	Fn9145(m, f+24, ae, f)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if a2 == 1 {
		a3 = *(*int64)(unsafe.Add(a, uint32(f)+56))
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = a3
		a4 = *(*int64)(unsafe.Add(a, uint32(f)+48))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = a4
		a5 = *(*int64)(unsafe.Add(a, uint32(f)+40))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = a5
		a6 = *(*int64)(unsafe.Add(a, uint32(f)+32))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = a6
		*(*int32)(unsafe.Add(a, uint32(h))) = 1
		goto c
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	ak = *(*int32)(unsafe.Add(a, _consts[95]))
	if ak != 0 {
		goto D
	}
	F = E
E:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	goto c
D:
	F = C
	goto E
k:
	if I == 1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	y = 0
	goto a
l:
	j = b + 80
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11406(m, i+4)
	a = m.M
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(P)
	goto p
F:
	Q = Fn501(m, H)
	a = m.M
	if -1 < Q {
		goto r
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	R = aC + 88
	s = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aB
	if s == 0 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = *(*int32)(unsafe.Add(a, _consts[86]))
	if aE == 2 {
		goto H
	}
	aF = 0
	aG = m.G0
	k = aG - 16
	m.G0 = k
	S = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aF
	T = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 159
	aH = *(*int32)(unsafe.Add(a, _consts[86]))
	if aH != 2 {
		goto I
	}
	Fn4273(m, T)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = S
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aJ == aI {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = k + 16
H:
	aK = *(*int32)(unsafe.Add(a, _consts[89]))
	if aD == aK {
		goto q
	}
	t = b + 120
	U = 0
	aL = m.G0
	V = 48
	e = aL - V
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(U)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(aM)
	Fn11411(m, e+36, e+47)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(t))) = bi
	m.G0 = e + V
	goto f
I:
	Fn11406(m, k+4)
	a = m.M
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(u))) = 19765396
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(W)
	goto f
h:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto b
	}
	Fn2144(m, n)
	a = m.M
	goto b
J:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	goto h
w:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if n == 20198636 {
		goto J
	}
	Fn8860(m, c+48, n)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aW == 0 {
		goto K
	}
	bw = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bz
	Y = 1
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	goto h
u:
	Fn8566(m, c+16)
	a = m.M
	goto x
K:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	Y = 0
	goto L
y:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	y = 0
	goto a
}
func Fn9367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, b, U, V, W, f, w, x, X, Y, Z, aa, l, ab, n, y int32
	var z, A, ac, h, B, i, o, C, D, ad, ae, j, E, af, e, p int32
	var F, q, G, ag, H, r, s, ah, ai, aj, ak, al, t, I, J, am int32
	var c, k, an, ao, ap, K, aq, L, ar, d, as, at, au, g, N, O int32
	var av, aw, ax, ay, P, Q, az, aA, u, v int32
	var aB, aC, aD, aE, aF, R, S int64
	_ = an
	T = m.G0
	b = T - 128
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	u = 0
	v = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 128
	return
f:
	U = *(*int32)(unsafe.Add(a, _consts[98]))
	if U == 2 {
		goto g
	}
	V = 0
	W = m.G0
	f = W - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = V
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b + 127
	X = *(*int32)(unsafe.Add(a, _consts[98]))
	if X != 2 {
		goto h
	}
	Fn4273(m, x)
	a = m.M
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = w
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if Z == Y {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = f + 16
g:
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	if aa == -1 {
		goto i
	}
	l = 0
	ab = *(*int32)(unsafe.Add(a, _consts[105]))
	n = *(*int32)(unsafe.Add(a, _consts[106]))
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(y)
	z = 46
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	Fn9372(m, b+16, b+28)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A == l {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = Fn12723(m, 32)
	a = m.M
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 4
	aB = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	i = B
	o = 12
	C = h
l:
	Fn9372(m, b+8, b+80)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if i != ae {
		t = C
		goto d
	}
	j = b + 68
	E = 1
	af = m.G0
	e = af - 16
	m.G0 = e
	p = E + i
	if uint32(E) <= uint32(p) {
		goto n
	}
	F = 0
	Fn8633(m, F, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9391(m, f+4)
	a = m.M
	goto c
a:
	as = *(*int32)(unsafe.Add(a, _consts[102]))
	if as == 2 {
		goto o
	}
	at = 0
	au = m.G0
	g = au - 16
	m.G0 = g
	N = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = at
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 80
	av = *(*int32)(unsafe.Add(a, _consts[102]))
	if av != 2 {
		goto p
	}
	Fn4273(m, O)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = N
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if ax == aw {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = g + 16
o:
	ay = 0
	P = *(*int32)(unsafe.Add(a, _consts[103]))
	Q = *(*int32)(unsafe.Add(a, _consts[104]))
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az == ay {
		u = Q
		v = P
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn12726(m, aA)
	a = m.M
	u = Q
	v = P
	goto b
q:
	Fn8571(m, 1, 6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ar = m.G0
	d = ar - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	S = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S | base.I64_extend_i32_u(d+8)
	Fn8594(m, 16778798, d+16, 19599488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9373(m, b+80, L, 2, 19631681, 1)
	a = m.M
	if aq == 0 {
		goto a
	}
	Fn12726(m, L)
	a = m.M
	goto a
i:
	k = Fn12723(m, 6)
	a = m.M
	if k == 0 {
		goto q
	}
	an = 0
	ao = int32(*(*uint16)(unsafe.Add(a, _consts[100])))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	K = 6
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	goto a
m:
	if 1 < uint32(i) {
		goto r
	}
	am = m.G0
	c = am - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	R = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = R | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = R | base.I64_extend_i32_u(c+8)
	Fn8594(m, 16778798, c+16, 19599488)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = t + o
	*(*int32)(unsafe.Add(a, uint32(I))) = ad
	*(*int32)(unsafe.Add(a, uint32(I+-4))) = D
	J = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	i = J
	o = o + 8
	C = t
	goto l
s:
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = al
	goto d
n:
	q = 4
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H = G << 1
	if uint32(p) < uint32(H) {
		goto t
	}
	r = p
u:
	if uint32(r) < uint32(q) {
		goto v
	}
	s = r
w:
	Fn8635(m, e+q, G, ag, s, 4, 8)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ah != 1 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	r = H
	goto u
v:
	s = q
	goto w
x:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak
	m.G0 = e + 16
	goto s
p:
	Fn9392(m, g+4)
	a = m.M
	goto e
}
func Fn9471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, b, G, H, k, I, J, e, l, n, K, L, N, O, o int32
	var P, Q, d, i, p, j, q, R, f, r, S, g, c, s, T, U int32
	var t, u, h, v, w, x, y, z, A, B, C, D int32
	var V, W, X, Y, Z, aa int64
	_ = E
	E = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	V = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = V
	G = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if G == 2 {
		o = 20511532
		goto g
	}
	H = 20511528
	k = b + 48
	I = 0
	J = m.G0
	e = J - 32
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = I
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	W = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	L = *(*int32)(unsafe.Add(a, _consts[108]))
	if L != 2 {
		goto h
	}
	Fn4273(m, n)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = l
	O = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if O == N {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = e + 32
	o = 20511532
g:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9468(m, b+8, P, o)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q != 1 {
		goto i
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
h:
	Fn8670(m, H, e+8)
	a = m.M
	goto b
j:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8672(m, 19631636, 43, 19608928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		j = i
		goto l
	}
	p = i + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	j = p
l:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q != 0 {
		goto m
	}
	g = j
	c = 0
c:
	if 1073741823 < g {
		goto d
	}
	s = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	if c == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if U&32 != 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741824 <= t {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = t + 1
o:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
p:
	h = Fn12723(m, 8)
	a = m.M
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
m:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = *(*int32)(unsafe.Add(a, uint32(R+q<<2+-4)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		g = j
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	g = S
	c = f
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	Fn9226(m, l0, b+8, l2, l3)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn9486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, E, F, b, G, H, l, I, J, d, n, o, K, L, N, O int32
	var p, P, Q, R, q, S, T, e, r, s, U, V, W, X, t, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, u, aj, ak, al, v, c int32
	var f, w, am, k, h, an, ao, ap, aq, i, ar, j, x, as, g, at int32
	var au, av, aw, y, ax, ay, az, aA, aB, aC, aD, aE, z, A, aF, aG int32
	var aH, B, C int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	var aY int64
	_, _ = E, P
	D = l3
	E = 0
	F = m.G0
	b = F - 176
	m.G0 = b
	aI = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aI
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if G == 2 {
		p = 20505668
		goto h
	}
	H = 20505664
	l = b + 128
	I = 0
	J = m.G0
	d = J - 32
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = I
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	aJ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aJ
	L = *(*int32)(unsafe.Add(a, _consts[111]))
	if L != 2 {
		goto i
	}
	Fn4273(m, o)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = n
	O = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if O == N {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = d + 32
	p = 20505668
h:
	P = 0
	aK = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aK
	Q = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 175
	if Q == 2 {
		t = 20505684
		goto j
	}
	R = 20505680
	q = b + 128
	S = 0
	T = m.G0
	e = T - 32
	m.G0 = e
	r = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = S
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	aL = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aL
	V = *(*int32)(unsafe.Add(a, _consts[113]))
	if V != 2 {
		goto k
	}
	Fn4273(m, s)
	a = m.M
	W = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = r
	X = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if X == W {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = e + 32
	t = 20505684
j:
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn9511(m, b+128, Z, aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ab != 1 {
		goto l
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aO
	ac = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+136))
	u = ad
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aj
	aP = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aR
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
a:
	m.G0 = b + 176
	return
i:
	Fn8670(m, H, d+8)
	a = m.M
	goto e
k:
	Fn8670(m, R, e+8)
	a = m.M
	goto f
n:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(aG)
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
b:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(D)
	goto a
g:
	if v == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	f = Fn3114(m, c, b+128)
	a = m.M
	if f != 0 {
		goto o
	}
	w = b + 56
	am = m.G0
	k = am - 16
	m.G0 = k
	h = Fn4125(m)
	a = m.M
	if h == 0 {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, _consts[86]))
	if ao == 2 {
		goto q
	}
	Fn8564(m, k+15)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, _consts[89]))
	if an == ap {
		goto r
	}
	Fn8565(m, w, h)
	a = m.M
s:
	m.G0 = k + 16
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	i = b + 60
	aS = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aU
	ar = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ar
t:
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aE)
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
u:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = al
	goto g
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ae == 1 {
		af = *(*int32)(unsafe.Add(a, uint32(b)+136))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
		v = 1
		goto g
	}
	if l2 == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn9511(m, b+8, ag, Y)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah != 1 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = ai
	goto m
o:
	j = b + 88
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	as = m.G0
	g = as - 16
	m.G0 = g
	switch x + -5 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn9351(m, b+96, 16963339, g+8)
	a = m.M
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aB)
d:
	m.G0 = g + 16
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if aD != 1 {
		goto n
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	goto t
r:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8566(m, w)
	a = m.M
	goto s
x:
	aC = 512
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aC)
	goto d
w:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	y = f + 4
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aw^1651666790|(ax^25705) != 0 {
		goto y
	}
	ay = 256
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ay)
	goto d
v:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if at^1869376609|(au^119) != 0 {
		goto c
	}
	av = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(av)
	goto d
y:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if az^1869506409|(aA^25970) == 0 {
		goto x
	}
	goto c
	goto c
}
func Fn9499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a5, b, e, c, aE, aF, aj, aG, aH, aI, av, aJ, ak, aK, aL, aw int32
	var a6, a7, ax, ay, az, aM, aN, aO, aP, aQ, aA, aR, aS, a8, a9, aT int32
	var ba, bb int32
	var bc, aU, bd, be, aB, aV, aW, bf, bg, bh, bi, al, am, ae, af, u int64
	var v, w, x, y, z, A, ag, ah, n, bj, bk, bl, f, B, C, D int64
	var E, F, G, H, bm, bn, g, o, bo, aX, bp, h, I, J, K, L int64
	var N, O, P, aY, bq, i, p, aZ, a0, br, j, Q, R, S, T, U int64
	var V, W, bs, k, q, a1, t, ai, an, ao, ap, aq, ar, as, at, r int64
	var l, X, Y, Z, aa, ab, ac, ad, d, s, aC, aD, a2, a3, au, a4 int64
	_ = bb
	a5 = m.G0
	b = a5 - 32
	m.G0 = b
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bc
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	bd = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	e = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	aB = (aU + base.I64_extend_i32_u(c)) * 6364136223846793005
	if 8 < uint32(c) {
		goto g
	}
	if 1 < uint32(c) {
		goto h
	}
	aV = 0
	if c != 1 {
		al = aV
		am = aV
		goto a
	}
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	al = aW
	am = aW
a:
	ae = *(*int64)(unsafe.Add(a, uint32(b)))
	af = ae ^ al
	u = 56
	v = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ah = ag ^ am
	n = (af<<(uint(u)%64) | af&v<<(uint(w)%64) | (af&x<<(uint(y)%64) | af&z<<(uint(A)%64)) | (int64(uint64(ae)>>(uint(A)%64))&z | int64(uint64(ae)>>(uint(y)%64))&x | (int64(uint64(ae)>>(uint(w)%64))&v | int64(uint64(ae)>>(uint(u)%64))))) * (ah ^ -1)
	bj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(n<<(uint(u)%64)|n&v<<(uint(w)%64)|(n&x<<(uint(y)%64)|n&z<<(uint(A)%64))|(int64(uint64(n)>>(uint(A)%64))&z|int64(uint64(n)>>(uint(y)%64))&x|(int64(uint64(n)>>(uint(w)%64))&v|int64(uint64(n)>>(uint(u)%64))))^(bj+aB)^(ah<<(uint(u)%64)|ah&v<<(uint(w)%64)|(ah&x<<(uint(y)%64)|ah&z<<(uint(A)%64))|(int64(uint64(ag)>>(uint(A)%64))&z|int64(uint64(ag)>>(uint(y)%64))&x|(int64(uint64(ag)>>(uint(w)%64))&v|int64(uint64(ag)>>(uint(u)%64)))))*af, int64(23))
c:
	ai = t ^ 255
	an = 56
	ao = 65280
	ap = 40
	aq = 16711680
	ar = 24
	as = 4278190080
	at = 8
	r = (ai<<(uint(an)%64) | ai&ao<<(uint(ap)%64) | (ai&aq<<(uint(ar)%64) | ai&as<<(uint(at)%64)) | (int64(uint64(t)>>(uint(at)%64))&as | int64(uint64(t)>>(uint(ar)%64))&aq | (int64(uint64(t)>>(uint(ap)%64))&ao | int64(uint64(t)>>(uint(an)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(an)%64) | r&ao<<(uint(ap)%64) | (r&aq<<(uint(ar)%64) | r&as<<(uint(at)%64)) | (int64(uint64(r)>>(uint(at)%64))&as | int64(uint64(r)>>(uint(ar)%64))&aq | (int64(uint64(r)>>(uint(ap)%64))&ao | int64(uint64(r)>>(uint(an)%64)))) ^ ai*3278503208170049880
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = (d<<(uint(X)%64) | d&Y<<(uint(Z)%64) | (d&aa<<(uint(ab)%64) | d&ac<<(uint(ad)%64)) | (int64(uint64(d)>>(uint(ad)%64))&ac | int64(uint64(d)>>(uint(ab)%64))&aa | (int64(uint64(d)>>(uint(Z)%64))&Y | int64(uint64(d)>>(uint(X)%64))))) * (l ^ -1)
	aC = base.I64_rotl((l<<(uint(X)%64)|l&Y<<(uint(Z)%64)|(l&aa<<(uint(ab)%64)|l&ac<<(uint(ad)%64))|(int64(uint64(l)>>(uint(ad)%64))&ac|int64(uint64(l)>>(uint(ab)%64))&aa|(int64(uint64(l)>>(uint(Z)%64))&Y|int64(uint64(l)>>(uint(X)%64)))))*d^(s<<(uint(X)%64)|s&Y<<(uint(Z)%64)|(s&aa<<(uint(ab)%64)|s&ac<<(uint(ad)%64))|(int64(uint64(s)>>(uint(ad)%64))&ac|int64(uint64(s)>>(uint(ab)%64))&aa|(int64(uint64(s)>>(uint(Z)%64))&Y|int64(uint64(s)>>(uint(X)%64))))), d)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = av & base.I32_wrap_i64(aC)
	aK = 0
i:
	aD = *(*int64)(unsafe.Add(a, uint32(aJ+ak)))
	a2 = aD ^ int64(uint64(aC)>>25)&127*72340172838076673
	a3 = (a2 ^ -1) & (a2 + -72340172838076673) & -9187201950435737472
	if a3 == 0 {
		goto j
	}
	au = a3
k:
	aL = aJ + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(au)))>>3)+ak)&av)*12
	aw = *(*int32)(unsafe.Add(a, uint32(aL+-12)))
	if aw == l2 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	if a6 != c {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	ax = 0
	if c == ax {
		aA = ax
		goto e
	}
	ay = a7
	az = e
	aM = c
m:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if aN != aO {
		goto n
	}
	aP = 1
	aQ = aM + -1
	if aQ != 0 {
		ay = ay + aP
		az = az + aP
		aM = aQ
		goto m
	}
	aA = ax
e:
	if aA == 0 {
		goto d
	}
l:
	a4 = (au + -1) & au
	if a4 != 0 {
		au = a4
		goto k
	}
j:
	if aD&(aD<<1)&-9187201950435737472 != 0 {
		goto o
	}
	aR = aK + 8
	ak = (ak + aR) & av
	aK = aR
	goto i
g:
	if 16 < uint32(c) {
		goto p
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bl = *(*int64)(unsafe.Add(a, uint32(e)))
	f = bk ^ bl
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(e+c+-8)))
	g = bm ^ bn
	o = (f<<(uint(B)%64) | f&C<<(uint(D)%64) | (f&E<<(uint(F)%64) | f&G<<(uint(H)%64)) | (int64(uint64(f)>>(uint(H)%64))&G | int64(uint64(f)>>(uint(F)%64))&E | (int64(uint64(f)>>(uint(D)%64))&C | int64(uint64(f)>>(uint(B)%64))))) * (g ^ -1)
	bo = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(o<<(uint(B)%64)|o&C<<(uint(D)%64)|(o&E<<(uint(F)%64)|o&G<<(uint(H)%64))|(int64(uint64(o)>>(uint(H)%64))&G|int64(uint64(o)>>(uint(F)%64))&E|(int64(uint64(o)>>(uint(D)%64))&C|int64(uint64(o)>>(uint(B)%64))))^(bo+aB)^(g<<(uint(B)%64)|g&C<<(uint(D)%64)|(g&E<<(uint(F)%64)|g&G<<(uint(H)%64))|(int64(uint64(g)>>(uint(H)%64))&G|int64(uint64(g)>>(uint(F)%64))&E|(int64(uint64(g)>>(uint(D)%64))&C|int64(uint64(g)>>(uint(B)%64)))))*f, int64(23))
	goto c
h:
	aE = e + c
	if !(3 < uint32(c)) {
		bf = int64(*(*uint8)(unsafe.Add(a, uint32(aE+-1))))
		bg = int64(*(*uint16)(unsafe.Add(a, uint32(e))))
		al = bg
		am = bf
		goto a
	}
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(aE+-4))))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	al = bi
	am = bh
	goto a
p:
	aX = *(*int64)(unsafe.Add(a, uint32(b)))
	aF = e + c + -16
	bp = *(*int64)(unsafe.Add(a, uint32(aF)))
	h = aX ^ bp
	I = 56
	J = 65280
	K = 40
	L = 16711680
	N = 24
	O = 4278190080
	P = 8
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	i = aY ^ bq
	p = (h<<(uint(I)%64) | h&J<<(uint(K)%64) | (h&L<<(uint(N)%64) | h&O<<(uint(P)%64)) | (int64(uint64(h)>>(uint(P)%64))&O | int64(uint64(h)>>(uint(N)%64))&L | (int64(uint64(h)>>(uint(K)%64))&J | int64(uint64(h)>>(uint(I)%64))))) * (i ^ -1)
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aj = e
	aG = c
	a0 = base.I64_rotl(p<<(uint(I)%64)|p&J<<(uint(K)%64)|(p&L<<(uint(N)%64)|p&O<<(uint(P)%64))|(int64(uint64(p)>>(uint(P)%64))&O|int64(uint64(p)>>(uint(N)%64))&L|(int64(uint64(p)>>(uint(K)%64))&J|int64(uint64(p)>>(uint(I)%64))))^(aZ+aB)^(i<<(uint(I)%64)|i&J<<(uint(K)%64)|(i&L<<(uint(N)%64)|i&O<<(uint(P)%64))|(int64(uint64(i)>>(uint(P)%64))&O|int64(uint64(i)>>(uint(N)%64))&L|(int64(uint64(i)>>(uint(K)%64))&J|int64(uint64(i)>>(uint(I)%64)))))*h, int64(23))
q:
	br = *(*int64)(unsafe.Add(a, uint32(aj)))
	j = aX ^ br
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	U = 24
	V = 4278190080
	W = 8
	bs = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	k = aY ^ bs
	q = (j<<(uint(Q)%64) | j&R<<(uint(S)%64) | (j&T<<(uint(U)%64) | j&V<<(uint(W)%64)) | (int64(uint64(j)>>(uint(W)%64))&V | int64(uint64(j)>>(uint(U)%64))&T | (int64(uint64(j)>>(uint(S)%64))&R | int64(uint64(j)>>(uint(Q)%64))))) * (k ^ -1)
	a1 = base.I64_rotl(q<<(uint(Q)%64)|q&R<<(uint(S)%64)|(q&T<<(uint(U)%64)|q&V<<(uint(W)%64))|(int64(uint64(q)>>(uint(W)%64))&V|int64(uint64(q)>>(uint(U)%64))&T|(int64(uint64(q)>>(uint(S)%64))&R|int64(uint64(q)>>(uint(Q)%64))))^(a0+aZ)^(k<<(uint(Q)%64)|k&R<<(uint(S)%64)|(k&T<<(uint(U)%64)|k&V<<(uint(W)%64))|(int64(uint64(k)>>(uint(W)%64))&V|int64(uint64(k)>>(uint(U)%64))&T|(int64(uint64(k)>>(uint(S)%64))&R|int64(uint64(k)>>(uint(Q)%64)))))*j, int64(23))
	aH = 16
	aI = aG + -16
	if uint32(aH) < uint32(aI) {
		aj = aj + aH
		aG = aI
		a0 = a1
		goto q
	}
	t = a1
	goto c
b:
	m.G0 = b + 32
	return
o:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ba != 0 {
		goto r
	}
	bb = Fn10138(m, l1, l1+16)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = aC
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aL
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aS + -1
	if aS != 1 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a8 == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn12725(m, a9)
	a = m.M
s:
	if l2 == -1 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aT + -1
	if aT != 1 {
		goto f
	}
	Fn12725(m, l2)
	a = m.M
f:
	goto b
n:
	aA = aN - aO
	goto e
}
func Fn9632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ao, b, E, i, e, F, o, p, ap, aq, G, f, H, I, J, ar int32
	var K, L, N, O, P, w, Q, as, R, at, d, S, T, l, q, au int32
	var av, x, r, y, g, s, z, h, aw, ax, U, ay, V, A, az, aA int32
	var t, aB, aC, W, u, aD, aE, aF, aG, j, X, Y, aH, aI, aJ, aK int32
	var Z, aL, aa, c, aM, k, v, ab, ac, ad, B, ae, af, C, ag, D int32
	var ah, ai, aj, ak, al, aN, n, am, an int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int64
	ao = m.G0
	b = ao - 96
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if -1 < e {
		goto n
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
a:
	if d == 0 {
		goto o
	}
	if e == 0 {
		r = i
		goto p
	}
	S = e << 2
	T = 0
	l = T
	q = T
q:
	if S == l {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(i+l)))
	*(*int32)(unsafe.Add(a, uint32(au+l))) = av
	x = l + 4
	if S != x {
		l = x
		q = q + 1
		goto q
	}
	r = i + x
p:
	y = i + e<<2
	if r == y {
		goto b
	}
	g = b + 56
	s = r
	z = i + e<<2 - r + -4
s:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	if h == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+84)))
	if ax&33554432 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
t:
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	V = d + 8
	A = *(*int32)(unsafe.Add(a, uint32(V)))
	if ay <= A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = A + 1
	az = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(az+A<<2))) = h
	t = 0
d:
	if -1 < t {
		goto e
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	W = aC + 88
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aB
	if u == 0 {
		goto v
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aE = *(*int32)(unsafe.Add(a, _consts[86]))
	if aE == 2 {
		goto w
	}
	aF = 0
	aG = m.G0
	j = aG - 16
	m.G0 = j
	X = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aF
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 95
	aH = *(*int32)(unsafe.Add(a, _consts[86]))
	if aH != 2 {
		goto x
	}
	Fn4273(m, Y)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = X
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if aJ == aI {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = j + 16
w:
	aK = *(*int32)(unsafe.Add(a, _consts[89]))
	if aD == aK {
		goto y
	}
	Z = 0
	aL = m.G0
	aa = 48
	c = aL - aa
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Z)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aM)
	Fn11411(m, c+36, c+47)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = aR
	m.G0 = c + aa
	aS = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
e:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	B = s + 4
	if t < 0 {
		goto h
	}
	if B != y {
		s = B
		z = z + -4
		goto s
	}
b:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	if E == an {
		goto i
	}
z:
	Fn12726(m, i)
	a = m.M
i:
	m.G0 = b + 96
	return
o:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	F = 0
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	if p == F {
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73]))) = aq + -1
	Fn2197(m, p)
	a = m.M
	f = p
B:
	if e != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
D:
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	w = f + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = w
	Q = f + -4
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | as&3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e
	*(*int32)(unsafe.Add(a, uint32(f+8))) = e
	R = L + 3824
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = w
	d = f
	goto a
j:
	d = K
	goto a
A:
	G = Fn4220(m, 20187664)
	a = m.M
	if G == 0 {
		K = F
		goto j
	}
	f = G
	goto B
C:
	H = Fn2363(m, e, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = H
	if H != 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	ar = Fn4137(m)
	a = m.M
	K = ar
	goto j
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	if e == q {
		goto b
	}
	ak = 8
	al = 12
	aN = m.G0
	n = aN - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + al
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + ak
	am = 20102848
	Fn9160(m, 0, n+ak, am, n+al, am, 19759108, 205, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	if y == B {
		goto E
	}
	C = s + 4
	ag = int32(uint32(z) >> 2)
F:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	if ai != 0 {
		goto m
	}
	Fn2144(m, D)
	a = m.M
m:
	aj = ag + -1
	if aj != 0 {
		C = C + 4
		ag = aj
		goto F
	}
E:
	if E != 0 {
		goto z
	}
	goto i
c:
	Fn4147(m, 16960581, 569)
	a = m.M
	t = -1
	goto d
u:
	aA = Fn1566(m, d, h)
	a = m.M
	t = aA
	goto d
v:
	k = b + 16
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11406(m, j+4)
	a = m.M
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ab)
	goto e
	goto h
}
func Fn9800(m *base.Module, l0 int32) {
	a := m.M
	var b, s, j, t, f, k, u, l, n, v, w, o, x, y, p, z int32
	var A, Y, Z, B, C, aa, c, ab, ac, D, E, F, G, H, q, I int32
	var g, ad, ae, J, K, L, d, af, ag, N, O, P, Q, h, R, S int32
	var T, e, U, V, ah int32
	var ai, r, aj, W, X, i int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if j == 0 {
		} else {
			t = j << 4
			if t+j == -25 {
			} else {
				Fn12726(m, s-t+-16)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if f == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+68))
		if k == 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if u == 0 {
			} else {
				ai = *(*int64)(unsafe.Add(a, uint32(f)))
				l = f
				n = f + 8
				v = u
				r = (ai ^ -1) & -9187201950435737472
				for {
					if r != 0 {
						p = l
						z = n
						i = r
					} else {
						w = l
						o = n
						for {
							x = o + 8
							y = w + -128
							aj = *(*int64)(unsafe.Add(a, uint32(o)))
							W = -9187201950435737472
							X = aj & W
							if X == W {
								w = y
								o = x
								continue
							}
							break
							break
						}
						p = y
						z = x
						i = X ^ -9187201950435737472
					}
					A = p - base.I32_wrap_i64(base.I64_ctz(i))<<1&240
					Y = *(*int32)(unsafe.Add(a, uint32(A+-16)))
					if Y == 0 {
					} else {
						Z = *(*int32)(unsafe.Add(a, uint32(A+-12)))
						Fn12726(m, Z)
						a = m.M
					}
					B = v + -1
					if B != 0 {
						l = p
						n = z
						v = B
						r = (i + -1) & i
						continue
					}
					break
					break
				}
			}
			C = k << 4
			if C+k == -25 {
			} else {
				aa = *(*int32)(unsafe.Add(a, uint32(b)+64))
				Fn12726(m, aa-C+-16)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c == 0 {
	} else {
		ab = 0
		ac = *(*int32)(unsafe.Add(a, _consts[87]))
		if ab < ac {
			D = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < D {
			} else {
				E = D + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = E
				if E != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
		} else {
			Fn8601(m, c)
			a = m.M
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F == -1 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(b)+128))
		H = *(*int32)(unsafe.Add(a, uint32(b)+132))
		if H == 0 {
		} else {
			q = G
			I = H
			for {
				g = *(*int32)(unsafe.Add(a, uint32(q)))
				ad = 0
				ae = *(*int32)(unsafe.Add(a, _consts[87]))
				if ad < ae {
					J = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < J {
					} else {
						K = J + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = K
						if K != 0 {
						} else {
							Fn2144(m, g)
							a = m.M
						}
					}
				} else {
					Fn8601(m, g)
					a = m.M
				}
				L = I + -1
				if L != 0 {
					q = q + 8
					I = L
					continue
				}
				break
				break
			}
		}
		if F == 0 {
		} else {
			Fn12726(m, G)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if d == 0 {
	} else {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[87]))
		if af < ag {
			N = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < N {
			} else {
				O = N + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = O
				if O != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
		} else {
			Fn8601(m, d)
			a = m.M
		}
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q == 0 {
	} else {
		h = P
		R = Q
		for {
			S = *(*int32)(unsafe.Add(a, uint32(h)))
			T = *(*int32)(unsafe.Add(a, uint32(S)))
			*(*int32)(unsafe.Add(a, uint32(S))) = T + -1
			if T != 1 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(h)))
				Fn9752(m, e+8)
				a = m.M
				if e == -1 {
				} else {
					U = *(*int32)(unsafe.Add(a, uint32(e)+4))
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = U + -1
					if U != 1 {
					} else {
						Fn12725(m, e)
						a = m.M
					}
				}
			}
			V = R + -1
			if V != 0 {
				h = h + 4
				R = V
				continue
			}
			break
			break
		}
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah == 0 {
	} else {
		Fn12726(m, P)
		a = m.M
	}
	Fn12726(m, b)
	a = m.M
	return
}
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	a := m.M
	var aO, e, G, y, H, I, J, K, L, o, z, p, N, O, j, aP int32
	var P, r, Q, aQ, aR, R, S, T, U, s, V, aS, aT, A, W, B int32
	var aU, aV, aW, aX, X, Y, b, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, c, d, aY, aZ, a0, q, a1, i, f, ak, al, t, k, a2 int32
	var a3, h, am, an, a4, ao, a5, ap, aq, a6 int32
	var ar, as, u, v, w, at, x, au, av, aw float64
	var ax, g, C, a7, ay, az, aA, D, l, aB, aC, n, aD, aE, a8, aF int64
	var E, a9, ba, aG, aH, F, aI, bb, aJ, aK, aL, aM, aN int64
	aO = m.G0
	e = aO - 48
	m.G0 = e
	if base.F64_ne(l2, l2) != 0 {
		goto j
	}
	ar = base.F64_floor(l2)
	if l3&255 == 2 {
		goto k
	}
	G = l3
l:
	y = G & 255
	if y == 1 {
		goto m
	}
	as = float64(1e+06)
n:
	u = base.F64_mul(base.F64_sub(l2, ar), as)
	ax = base.I64_reinterpret_f64(u)
	H = base.I32_wrap_i64(int64(uint64(ax)>>52)) & 2047
	if 1074 < uint32(H) {
		av = u
		goto d
	}
	if 1021 < uint32(H) {
		goto o
	}
	aw = base.F64_mul(u, float64(0))
p:
	g = base.I64_trunc_sat_f64_s(ar)
	switch y {
	default:
		o = y
		l = g
	case 1:
		goto q
	case 2:
		goto r
	}
c:
	z = 39
	p = o + base.I32_trunc_sat_f64_u(aw)
	if uint32(p) < uint32(o) {
		k = z
		goto b
	}
	if 1000000 <= uint32(p) {
		goto s
	}
	n = l
	O = p
t:
	j = e + 8
	if n < -62167219200 {
		goto u
	}
	if 253402300799 < n {
		goto v
	}
	aD = n + 62167219200
	aE = base.I64_div_u_s(aD, int64(31536000))
	a8 = base.I64_div_u_s(aD, int64(86400))
	if n < -62135683200 {
		aG = 0
		goto w
	}
	aF = -1
	E = aE + aF
	a9 = base.I64_div_u_s(E, int64(100))
	ba = base.I64_div_u_s(E, int64(400))
	aG = int64(uint64(E)>>2) - a9 + ba ^ aF
w:
	aP = base.I32_rem_u_s(base.I32_wrap_i64(a8), int32(365))
	P = base.I32_wrap_i64(aG + base.I64_extend_i32_u(aP))
	r = base.I32_wrap_i64(aE)
	Q = r & 65535
	aQ = base.I32_rem_u_s(Q, int32(100))
	if aQ == 0 {
		goto x
	}
	R = r & 3
y:
	S = P + 1
	if 32767 <= uint32(P&65535) {
		goto z
	}
	X = base.B2i32(R == 0)
	Y = r
	b = S
A:
	if X != 0 {
		goto B
	}
	Z = b & 65535
	if uint32(Z) < 32 {
		goto C
	}
	if uint32(Z) < 60 {
		goto D
	}
	aa = b & 65535
	if uint32(aa) < 91 {
		goto E
	}
	if uint32(aa) < 121 {
		goto F
	}
	ab = b & 65535
	if uint32(ab) < 152 {
		goto G
	}
	if uint32(ab) < 182 {
		goto H
	}
	ac = b & 65535
	if uint32(ac) < 213 {
		goto I
	}
	if uint32(ac) < 244 {
		goto J
	}
	ad = b & 65535
	if uint32(ad) < 274 {
		goto K
	}
	if uint32(ad) < 305 {
		goto L
	}
	if uint32(b&65535) < 335 {
		goto M
	}
	c = 786432
	d = b + -78
a:
	aH = 86400
	F = base.I64_rem_s(n, aH)
	if F < 0 {
		goto N
	}
	aI = F
O:
	*(*uint32)(unsafe.Add(a, uint32(j)+8)) = uint32(aI)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d<<24 | c | Y&65535
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aY)
e:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aZ == 0 {
		goto P
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	k = a0
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[114])))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[115]))))
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = am + 1
R:
	an = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a2
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
f:
	m.G0 = e + 48
	return
Q:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 8589934591
	ao = 60
	a5 = base.I32_rem_u_s(t, ao)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(a5)
	ap = 3600
	aq = base.I32_div_u_s(t, ap)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aq)
	a6 = base.I32_div_u_s((t-aq*ap)&65535, ao)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(a6)
	goto f
P:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(t) <= 86399 {
		goto S
	}
	k = z
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19579394
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 24
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -2147483575
	q = e + 8
	a1 = m.G0
	i = a1 - 48
	m.G0 = i
	f = Fn12722(m, 72)
	a = m.M
	if f == 0 {
		goto T
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	al = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	bb = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bb
	aJ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(q)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aN
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = aN
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = aK
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = i + 48
	goto f
k:
	G = base.F64_gt(base.F64_abs(l2), float64(2e+10))
	goto l
m:
	as = float64(1000)
	goto n
d:
	aw = av
	goto p
o:
	v = base.F64_abs(u)
	w = base.F64_sub(base.F64_add(base.F64_add(v, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), v)
	if base.F64_gt(w, float64(0.5)) == 0 {
		goto V
	}
	x = base.F64_add(base.F64_add(v, w), float64(-1))
g:
	if ax < 0 {
		goto W
	}
	au = x
X:
	av = au
	goto d
V:
	at = base.F64_add(v, w)
	if base.F64_le(w, float64(-0.5)) == 0 {
		x = at
		goto g
	}
	x = base.F64_add(at, float64(1))
	goto g
W:
	au = base.F64_neg(x)
	goto X
r:
	if -1 < g {
		ay = g
		goto h
	}
	if g != int64(-9223372036854775807-1) {
		goto Y
	}
	k = 37
	goto b
q:
	C = base.I64_rem_s(g, int64(1000))
	I = base.I32_wrap_i64(C) * 1000
	if C < 0 {
		goto Z
	}
	J = I
aa:
	a7 = base.I64_div_s(g, int64(1000))
	o = J
	l = C>>63 + a7
	goto c
Z:
	J = I + 1000000
	goto aa
h:
	if uint64(ay) < 20000000001 {
		o = 0
		l = g
		goto c
	}
	az = 1000
	aA = base.I64_div_s(g, az)
	D = g - aA*az
	K = base.I32_wrap_i64(D) * 1000
	if D < 0 {
		goto ab
	}
	L = K
ac:
	o = L
	l = D>>63 + aA
	goto c
Y:
	ay = 0 - g
	goto h
ab:
	L = K + 1000000
	goto ac
s:
	N = base.I32_div_u_s(p, int32(1000000))
	aB = base.I64_extend_i32_u(N)
	aC = l + aB
	if base.B2i32(aB < 0)^base.B2i32(aC < l) != 0 {
		k = z
		goto b
	}
	n = aC
	O = p - N*1000000
	goto t
v:
	aW = 38
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aW)
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aX)
	goto e
u:
	aU = 37
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aU)
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aV)
	goto e
x:
	aR = base.I32_rem_u_s(Q, int32(400))
	R = aR
	goto y
z:
	T = r
	U = S
ad:
	s = T + -1
	V = s & 65535
	aS = base.I32_rem_u_s(V, int32(100))
	if aS == 0 {
		goto ae
	}
	A = s & 3
af:
	if A != 0 {
		goto ag
	}
	W = 366
ah:
	B = base.I32_extend16_s(W + U)
	if B < 1 {
		T = s
		U = B
		goto ad
	}
	X = base.B2i32(A == 0)
	Y = s
	b = B
	goto A
ae:
	aT = base.I32_rem_u_s(V, int32(400))
	A = aT
	goto af
ag:
	W = 365
	goto ah
ai:
	c = 655360
	d = b + -18
	goto a
aj:
	c = 589824
	d = b + 12
	goto a
ak:
	c = 524288
	d = b + 43
	goto a
al:
	c = 458752
	d = b + 74
	goto a
am:
	c = 393216
	d = b + 104
	goto a
an:
	c = 327680
	d = b + -121
	goto a
ao:
	c = 262144
	d = b + -91
	goto a
ap:
	c = 196608
	d = b + -60
	goto a
aq:
	c = 131072
	d = b + -31
	goto a
ar:
	c = 65536
	d = b
	goto a
L:
	c = 655360
	d = b + -17
	goto a
K:
	c = 589824
	d = b + 13
	goto a
J:
	c = 524288
	d = b + 44
	goto a
I:
	c = 458752
	d = b + 75
	goto a
H:
	c = 393216
	d = b + 105
	goto a
G:
	c = 327680
	d = b + -120
	goto a
F:
	c = 262144
	d = b + -90
	goto a
E:
	c = 196608
	d = b + -59
	goto a
D:
	c = 131072
	d = b + -31
	goto a
C:
	c = 65536
	d = b
	goto a
i:
	c = 720896
	d = aj
	goto a
B:
	ae = b & 65535
	if uint32(ae) < 32 {
		goto ar
	}
	if uint32(ae) < 61 {
		goto aq
	}
	af = b & 65535
	if uint32(af) < 92 {
		goto ap
	}
	if uint32(af) < 122 {
		goto ao
	}
	ag = b & 65535
	if uint32(ag) < 153 {
		goto an
	}
	if uint32(ag) < 183 {
		goto am
	}
	ah = b & 65535
	if uint32(ah) < 214 {
		goto al
	}
	if uint32(ah) < 245 {
		goto ak
	}
	ai = b & 65535
	if uint32(ai) < 275 {
		goto aj
	}
	if uint32(ai) < 306 {
		goto ai
	}
	if uint32(b&65535) < 336 {
		goto as
	}
	c = 786432
	d = b + -79
	goto a
M:
	aj = b + -48
	goto i
as:
	aj = b + -49
	goto i
N:
	aI = F + aH
	goto O
T:
	Fn8571(m, 8, 72)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10200(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, p, d, h, l, N, u, q, O, v, P, b, c, j, w, Q int32
	var R, x, e, f, g, k, y, z, r, A, B, C, D, E, F, G int32
	var S, H, I, J, K, s, i, L, T, U, o, n int32
	t = 0
	p = l1 + l2
	if l2 != 0 {
		goto g
	}
	e = l1
	f = t
	g = 0
b:
	if e == p {
		o = f
		n = g
		goto e
	}
	k = p
h:
	y = -1
	z = k + y
	r = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if y < r {
		s = z
		i = r
		goto i
	}
	A = k + -2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = base.I32_extend8_s(B)
	if C < -64 {
		goto j
	}
	J = A
	K = B & 31
k:
	s = J
	i = K<<6 | r&63
i:
	if uint32(i+-9) < 5 {
		goto c
	}
	if i == 32 {
		goto c
	}
	if uint32(i) < 133 {
		goto a
	}
	L = int32(uint32(i) >> 8)
	switch L + -22 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto a
	case 10:
		goto m
	case 26:
		goto n
	default:
	}
	if L != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[116]))))
	if U&1 == 0 {
		goto a
	}
c:
	if e != s {
		k = s
		goto h
	}
	o = f
	n = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o - n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1 + n
	return
g:
	d = l1
	h = t
o:
	l = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if l <= -1 {
		goto p
	}
	b = d + 1
	c = l & 255
f:
	j = b - d + h
	if uint32(c+-9) < 5 {
		goto d
	}
	if c == 32 {
		goto d
	}
	if uint32(c) < 133 {
		e = b
		f = j
		g = h
		goto b
	}
	w = int32(uint32(c) >> 8)
	switch w + -22 {
	case 0:
		goto q
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		e = b
		f = j
		g = h
		goto b
	case 10:
		goto r
	case 26:
		goto s
	default:
	}
	if w != 0 {
		e = b
		f = j
		g = h
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c&255)+uint32(_consts[116]))))
	if Q&1 == 0 {
		e = b
		f = j
		g = h
		goto b
	}
d:
	if b != p {
		d = b
		h = j
		goto o
	}
	x = 0
	o = x
	n = x
	goto e
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	u = N & 63
	q = l & 31
	if !(4294967263 < uint32(l)) {
		b = d + 2
		c = q<<6 | u
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	v = u<<6 | O&63
	if !(4294967280 <= uint32(l)) {
		b = d + 3
		c = v | q<<12
		goto f
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	b = d + 4
	c = v<<6 | P&63 | q<<18&1835008
	goto f
r:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c&255)+uint32(_consts[116]))))
	if R&2 == 0 {
		e = b
		f = j
		g = h
		goto b
	}
	goto d
s:
	if c != 12288 {
		e = b
		f = j
		g = h
		goto b
	}
	goto d
q:
	if c != 5760 {
		e = b
		f = j
		g = h
		goto b
	}
	goto d
t:
	o = f - e + k
	n = g
	goto e
j:
	D = k + -3
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = base.I32_extend8_s(E)
	if F < -64 {
		goto u
	}
	H = D
	I = E & 15
v:
	J = H
	K = I<<6 | C&63
	goto k
u:
	G = k + -4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = G
	I = S&7<<6 | F&63
	goto v
a:
	goto t
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[116]))))
	if T&2 != 0 {
		goto c
	}
	goto a
n:
	if i == 12288 {
		goto c
	}
	goto a
l:
	if i == 5760 {
		goto c
	}
	goto a
	goto a
}
func Fn10297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, u, N, o, O, P, v, f, Q, R, S, T, d, w int32
	var x, U, V, W, X, g, y, Y, z, c, Z, h, A, i, aa, ab int32
	var B, p, C, j, q, D, r, s, E, e, k, F, ac, t, l, G int32
	var ad, H, ae, af, I, J, n, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	K = m.G0
	b = K - 128
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if L != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = u + 1
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = Fn862(m, N, l2)
	a = m.M
	if o != 0 {
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	v = P + 88
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if f == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	if R == 2 {
		goto l
	}
	S = 0
	T = m.G0
	d = T - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = S
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 127
	U = *(*int32)(unsafe.Add(a, _consts[86]))
	if U != 2 {
		goto m
	}
	Fn4273(m, x)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = w
	W = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if W == V {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = d + 16
l:
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	if Q == X {
		goto n
	}
	g = b + 88
	y = 0
	Y = m.G0
	z = 48
	c = Y - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Z)
	Fn11411(m, c+36, c+47)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ak
	m.G0 = c + z
c:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	if J != 0 {
		goto e
	}
	Fn2144(m, l2)
	a = m.M
e:
	if o != 0 {
		goto o
	}
	n = b + 88
	al = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
p:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	Fn10417(m, l0, b+48, l2)
	a = m.M
q:
	m.G0 = b + 128
	return
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	goto f
a:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if l == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 1
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10416(m, b+8, ae, b+48)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af == 0 {
		goto f
	}
	goto p
n:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	t = ac
	goto a
t:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = b + 88
	k = Fn12722(m, 8)
	a = m.M
	if k != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if h == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A < 1073741824 {
		p = h
		C = A
		goto h
	}
	j = h
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
w:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r != 0 {
		goto x
	}
	t = 0
	goto a
m:
	Fn11406(m, d+4)
	a = m.M
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	j = p
	goto b
v:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		j = 0
		goto b
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[87]))
	if ab <= aa {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		j = i
		goto b
	}
	p = i
	C = B
	goto h
x:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E < 1073741824 {
		goto s
	}
	t = s
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	goto c
}
func Fn10328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, c, K, e, f, n, L, h, i, g, N, o, O, p, q int32
	var r, P, Q, s, t, j, R, S, T, U, u, k, d, v, w, V int32
	var W, l, x, X, y, z, A, B, C, D int32
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, E, F, G, H, I int64
	_, _ = S, U
	J = m.G0
	b = J - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == -1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	e = K
e:
	if e == 0 {
		goto a
	}
	if e <= -1 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == e {
		goto g
	}
	n = f
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if f != e {
		e = f
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if L != 3 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h+20)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if p == -1 {
		goto i
	}
	q = 8
j:
	r = p + q
	P = Fn8720(m, i, o, r)
	a = m.M
	if P == 0 {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+136)))
	s = Q + 1
	t = 255
	if uint32(s) < uint32(t) {
		goto l
	}
	j = t
m:
	*(*uint8)(unsafe.Add(a, uint32(i)+136)) = uint8(j)
	if uint32(j) <= 49 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = 0
	Y = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	u = R
o:
	k = *(*int32)(unsafe.Add(a, uint32(u)))
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	w = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ai
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + -1
	if y != 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if uint32(z) < 2 {
		goto b
	}
	switch z + -2 {
	default:
	case 1:
		goto s
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8672(m, 19631636, 43, 19581624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = e + 1
	goto h
n:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn10267(m, l0, V+8, W, h)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(h+20)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+136)))
	X = x - base.B2i32(x != 0)
	*(*uint8)(unsafe.Add(a, uint32(l)+136)) = uint8(X)
	Fn8793(m, l, o, r)
	a = m.M
	goto r
k:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = 0
	ad = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	u = T
	goto o
i:
	q = 0
	goto j
l:
	j = s
	goto m
c:
	m.G0 = b + 96
	return
b:
	if c == -1 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + -1
	if D != 1 {
		goto d
	}
	Fn12725(m, c)
	a = m.M
d:
	goto c
s:
	A = c + 8
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
	if C != 1 {
		goto b
	}
	Fn9750(m, A)
	a = m.M
	goto b
}
func Fn10422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, j, k, f, l, n, o, c, H, I, p, q, g, r, s int32
	var t, d, J, K, u, v, h, w, x, y, z, A, e, L, b, B int32
	var i, N, C, D int32
	var E, O int64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if G&4 != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = j + 1
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
d:
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return
f:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o != 2 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if I&4 != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = p + 1
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
k:
	g = Fn12723(m, 8)
	a = m.M
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 20216096
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	return
a:
	return
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
h:
	A = 8
	e = l0 + A
	L = m.G0
	b = L - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	E = base.I64_extend_i32_u(int32(4630)) << 32
	B = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+B)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+A)
	Fn8591(m, b+36, 16778685, b+16)
	a = m.M
	i = Fn12722(m, B)
	a = m.M
	if i != 0 {
		goto n
	}
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
o:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if K&32 != 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < u {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = u + 1
p:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
q:
	h = Fn12723(m, 8)
	a = m.M
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	x = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(i))) = O
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765564
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(C)
	m.G0 = b + 48
	goto r
}
func Fn10567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, y, Q, R, S, T, U, e, V, h, o, z, A int32
	var B, C, W, p, i, X, Y, Z, D, aa, ab, f, ac, j, q, r int32
	var c, E, F, ad, ae, k, af, l, n, s, G, g, H, ag, t, u int32
	var v, w, I, x, J, K, ah, ai, d int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, L int64
	var av float64
	N = m.G0
	b = N - 144
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn10425(m, b+24, O, l2)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == -1 {
		goto h
	}
	Fn9637(m, b+24)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == -2 {
		goto j
	}
	Fn10607(m, l0, l1, l3)
	a = m.M
b:
	m.G0 = b + 144
	return
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	Fn10249(m, l0, R+8, l3, l4)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn10717(m, b+64, l0, T)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if e != 0 {
		goto k
	}
	o = 1
c:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = Fn2152(m, A)
	a = m.M
	if B != 0 {
		goto l
	}
	C = b + 72
	W = m.G0
	p = W - 16
	m.G0 = p
	i = Fn4125(m)
	a = m.M
	if i == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Y = *(*int32)(unsafe.Add(a, _consts[86]))
	if Y == 2 {
		goto n
	}
	Fn8564(m, p+15)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, _consts[89]))
	if X == Z {
		goto o
	}
	Fn8565(m, C, i)
	a = m.M
p:
	m.G0 = p + 16
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	D = 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	aa = Fn8801(m, A, b+24, b+12, 19618064)
	a = m.M
	if aa != 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	as = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	f = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if f != 0 {
		goto s
	}
	q = 1
d:
	r = Fn12723(m, 72)
	a = m.M
	if r == 0 {
		goto t
	}
	c = b + 24
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if E < 0 {
		goto u
	}
	F = 3
v:
	switch F {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483648
a:
	K = b + 64
	Fn10560(m, K, b+24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = au
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	base.MemoryCopy(m, r, K, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
t:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ai = m.G0
	d = ai - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 143
	L = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(L)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(L)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	h = Fn12723(m, e)
	a = m.M
	if h == 0 {
		goto E
	}
	if e == 0 {
		o = h
		goto c
	}
	base.MemoryCopy(m, h, V, e)
	o = h
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	D = z
	goto q
o:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8566(m, C)
	a = m.M
	goto p
s:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	j = Fn12723(m, f)
	a = m.M
	if j == 0 {
		goto D
	}
	if f == 0 {
		q = j
		goto d
	}
	base.MemoryCopy(m, j, ac, f)
	q = j
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	goto a
e:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8633(m, 1, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn8633(m, 4, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
	if J < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	goto a
B:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	if 0 <= I {
		goto F
	}
	goto e
A:
	G = -1
	g = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if ag != G {
		goto I
	}
	u = H
	v = G
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483644
	av = *(*float64)(unsafe.Add(a, uint32(l3)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = av
	goto a
y:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k != 0 {
		goto J
	}
	s = 4
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483646
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483647
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ad)
	goto a
u:
	F = E ^ -2147483648
	goto v
J:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	l = k << 2
	n = Fn12722(m, l)
	a = m.M
	if n == 0 {
		goto H
	}
	if l == 0 {
		s = n
		goto g
	}
	base.MemoryCopy(m, n, af, l)
	s = n
	goto g
I:
	if g == 0 {
		u = 1
		v = 0
		goto f
	}
	t = Fn12722(m, g)
	a = m.M
	if t == 0 {
		goto G
	}
	if g == 0 {
		goto K
	}
	base.MemoryCopy(m, t, H, g)
K:
	u = t
	v = g
	goto f
}
func Fn10663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, q, e, b, f, j, r, c, o, g, k, s, h, l, d, i int32
	var n int32
	var t, u, v, w, x, y, z, A, B, C int64
	_ = r
	p = 0
	q = m.G0
	e = q - 80
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l5)+37)) = uint8(p)
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto e
	}
	if l4 == 0 {
		j = 1
		goto a
	}
	f = Fn12723(m, l4)
	a = m.M
	if f == 0 {
		goto f
	}
	if l4 == 0 {
		j = f
		goto a
	}
	base.MemoryCopy(m, f, l3, l4)
	j = f
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	r = 0
	t = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, _consts[131]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967296
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto g
	}
	o = 1
	if l4 == 0 {
		k = o
		goto b
	}
	g = Fn12723(m, l4)
	a = m.M
	if g == 0 {
		goto h
	}
	if l4 == 0 {
		k = g
		goto b
	}
	base.MemoryCopy(m, g, l3, l4)
	k = g
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	s = 0
	y = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y
	z = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z
	A = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	B = *(*int64)(unsafe.Add(a, _consts[136]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = B
	C = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 4294967296
	if l2 == s {
		l = o
		goto c
	}
	h = Fn12723(m, l2)
	a = m.M
	if h == 0 {
		goto i
	}
	if l2 == 0 {
		l = h
		goto c
	}
	base.MemoryCopy(m, h, l1, l2)
	l = h
c:
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto j
	}
	if l4 == 0 {
		n = 1
		goto d
	}
	i = Fn12723(m, l4)
	a = m.M
	if i == 0 {
		goto k
	}
	if l4 == 0 {
		n = i
		goto d
	}
	base.MemoryCopy(m, i, l3, l4)
	n = i
d:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -2147483632
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn9637(m, e+40)
	a = m.M
	Fn9637(m, e)
	a = m.M
	m.G0 = e + 80
	return
k:
	Fn8571(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8571(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8571(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ay, az, b, aA, c, aB, E, F, G, H, v, I, J, K, r, L int32
	var N, j, O, P, k, w, x, aC, aD, aE, aF, Q, aG, y, R, S int32
	var aH, T, U, V, f, W, l, n, aI, e, aJ, o, X, p, aK, Y int32
	var z, s, Z, aa, ab, ac, ad, ae, g, af, aL, t, aM, aN, ag, ah int32
	var ai, aO, A, B, C, aj, ak, al, am, an, aP, aQ, aR, ao, h, aS int32
	var aT, ap, aU, aV, d, aW, aq, D, q, u, aX, aY, ar, as, aZ, a0 int32
	var at, au, av, aw, a1, a2, a3, i, ax int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj int64
	var bk, bl, bm, bn, bo int64
	ay = 0
	az = m.G0
	b = az - 544
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l4)+37)) = uint8(ay)
	aA = m.G0
	c = aA - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + l3
	Fn10622(m, c+24, c+4)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aB != -1 {
		goto e
	}
	E = 0
	T = E
	U = 8
	V = E
f:
	f = Fn12722(m, 20)
	a = m.M
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	m.G0 = c + 64
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	l = b + 24
	n = b + 12
	aI = m.G0
	e = aI - 48
	m.G0 = e
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aJ != 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if p != 0 {
		goto i
	}
	ae = 8
j:
	g = Fn12722(m, 20)
	a = m.M
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967297
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = af + -1
	if af != 1 {
		goto l
	}
	Fn9647(m, e+8)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
m:
	m.G0 = e + 48
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if t != 0 {
		goto n
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	A = aM
	B = 2
	C = aN
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aj
	an = b + 40 | 4
	base.MemoryCopy(m, b+292, an, int32(196))
	*(*uint8)(unsafe.Add(a, uint32(b)+501)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+500)) = uint8(C)
	aP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = aP
	bb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bb
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[138])))
	if aQ == 3 {
		ap = 20513440
		goto p
	}
	aR = m.G0
	ao = 16
	h = aR - ao
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 19604416
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	Fn8573(m, b+504, 20513400, 4898, 19579904, 17, h+4)
	a = m.M
	m.G0 = h + ao
	aS = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aS != 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ap = aT
p:
	aU = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn8599(m, b+504, 20217688, aU)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if aV != 0 {
		goto r
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+508))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	base.MemoryCopy(m, d+28, an, int32(196))
	*(*int32)(unsafe.Add(a, uint32(d)+240)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+237)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(d)+236)) = uint8(C)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+232)) = aW
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+224)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	ax = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	m.G0 = b + 544
	return
g:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8633(m, 8, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = F - G
	v = int32(uint32(H)>>2) + base.B2i32(H&3 != 0)
	if 268435454 < uint32(v) {
		goto b
	}
	I = 3
	if uint32(I) < uint32(v) {
		goto u
	}
	J = I
v:
	K = J + 1
	r = K << 4
	if 2147483641 <= uint32(r) {
		goto b
	}
	L = 0
	if r == L {
		j = 8
		O = L
		goto w
	}
	N = Fn12722(m, r)
	a = m.M
	if N == 0 {
		goto t
	}
	j = N
	O = K
w:
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j))) = a5
	P = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = G
	k = P
	w = 16
	x = j
x:
	Fn10622(m, c+48, c+40)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if aC == -1 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != aD {
		y = x
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Q = aE - aF
	Fn8631(m, c+12, k, int32(uint32(Q)>>2)+base.B2i32(Q&3 != 0)+1, 8, 16)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = aG
z:
	R = y + w
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(R))) = a7
	S = k + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	k = S
	w = w + 16
	x = y
	goto x
u:
	J = v
	goto v
y:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = k
	U = x
	V = aH
	goto f
k:
	Fn8571(m, 4, 20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8633(m, 8, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aL
	ba = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ba
	goto m
i:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Y = p << 4
	z = Fn12722(m, Y)
	a = m.M
	if z == 0 {
		goto A
	}
	s = 0
	Z = p
B:
	aa = e + 32
	Fn10559(m, aa, aK+s)
	a = m.M
	ab = 16
	Fn10560(m, e+ab, aa)
	a = m.M
	ac = z + s
	a8 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(ac))) = a9
	ad = Z + -1
	if ad != 0 {
		s = s + ab
		Z = ad
		goto B
	}
	ae = z
	goto j
n:
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ag + 1
	if !(ag < 0) {
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
		Fn10418(m, b+40, 19579904, 17, t, l4, ah, ai)
		a = m.M
		aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
		A = ai
		B = aO
		C = ah
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a3 = m.G0
	i = a3 - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19579904
	Fn11408(m, b+512)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8594(m, 16963262, i+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bd = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bg
	aq = b + 272
	D = b + 492
	q = *(*int32)(unsafe.Add(a, uint32(aq)+216))
	if q == 0 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[87]))
	if aX < aY {
		goto D
	}
	Fn8601(m, q)
	a = m.M
c:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[87]))
	if aZ < a0 {
		goto d
	}
	Fn8601(m, u)
	a = m.M
a:
	a1 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if a1 == 2 {
		goto E
	}
	Fn10420(m, b+288)
	a = m.M
E:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+292)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bo
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a2
	ax = 1
	goto s
C:
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw + -1
	if aw != 1 {
		goto a
	}
	Fn9647(m, D)
	a = m.M
	goto a
d:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto a
	}
	Fn2144(m, u)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
	goto c
}
func Fn10862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, L, u, N, o, O, P, v, f, Q, R, S, T, d, w int32
	var x, U, V, W, X, g, y, Y, z, c, Z, h, A, i, aa, ab int32
	var B, p, C, j, q, D, r, s, E, e, k, F, ac, t, l, G int32
	var ad, H, ae, af, I, J, n, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	K = m.G0
	b = K - 128
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if L != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = u + 1
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = Fn862(m, N, l2)
	a = m.M
	if o != 0 {
		goto c
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	v = P + 88
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	if f == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	if R == 2 {
		goto l
	}
	S = 0
	T = m.G0
	d = T - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = S
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 127
	U = *(*int32)(unsafe.Add(a, _consts[86]))
	if U != 2 {
		goto m
	}
	Fn4273(m, x)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = w
	W = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if W == V {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = d + 16
l:
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	if Q == X {
		goto n
	}
	g = b + 88
	y = 0
	Y = m.G0
	z = 48
	c = Y - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Z)
	Fn11411(m, c+36, c+47)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = ak
	m.G0 = c + z
c:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	if J != 0 {
		goto e
	}
	Fn2144(m, l2)
	a = m.M
e:
	if o != 0 {
		goto o
	}
	n = b + 88
	al = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
p:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	Fn10417(m, l0, b+48, l2)
	a = m.M
q:
	m.G0 = b + 128
	return
f:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	goto f
a:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if l == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+13)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + 1
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn10416(m, b+8, ae, b+48)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af == 0 {
		goto f
	}
	goto p
n:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	t = ac
	goto a
t:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e = b + 88
	k = Fn12722(m, 8)
	a = m.M
	if k != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if h == 0 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A < 1073741824 {
		p = h
		C = A
		goto h
	}
	j = h
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
w:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r != 0 {
		goto x
	}
	t = 0
	goto a
m:
	Fn11406(m, d+4)
	a = m.M
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	j = p
	goto b
v:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		j = 0
		goto b
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[87]))
	if ab <= aa {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		j = i
		goto b
	}
	p = i
	C = B
	goto h
x:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E < 1073741824 {
		goto s
	}
	t = s
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	goto c
}
func Fn10991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, p, X, Y, Z, aa, j, q, v, ab, w, x, y, z, A int32
	var B, ac, r, s, C, D, E, ad, ae, af, ag, h, ah, ai, F, G int32
	var k, H, aj, ak, al, am, c, an, ao, ap, I, e, aq, ar, J, as int32
	var at, K, au, av, aw, d, ax, ay, L, az, aA, N, O, P, l, Q int32
	var aB, aC, R, t, n, i, aD, aE, S, o, T, U, aF, f, aG, aH int32
	var V, aI, aJ, aK, u, aL, g int32
	var aM int64
	_, _ = ab, aI
	W = m.G0
	b = W - 192
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[87]))
	if p <= -1 {
		goto g
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = p + 1
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if Y == X {
		goto h
	}
	Z = 0
	aa = m.G0
	j = aa - 16
	m.G0 = j
	q = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if q == 1 {
		goto i
	}
	v = q
j:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(v)
	if q != 1 {
		goto b
	}
	ab = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	x = 1
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(w)
	if w == x {
		goto k
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	if z == y {
		goto l
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[142]))
	ac = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, _consts[143])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[141])) = A
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(A)
	r = y
m:
	s = *(*int32)(unsafe.Add(a, uint32(B+r)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, s)
	a = m.M
d:
	E = r + 4
	if z<<2 != E {
		r = E
		goto m
	}
	if ac == 0 {
		goto b
	}
	Fn12725(m, B)
	a = m.M
b:
	m.G0 = j + 16
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	Fn8626(m, b+48, 19597020, l1, l2, l3, b+4, 1)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if aM != 1 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = ag
	n = af
	i = ae
e:
	if t != 1 {
		goto o
	}
	if n != 0 {
		goto p
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	S = aE + 88
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = i
	if o == aD {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto a
	}
	Fn2144(m, o)
	a = m.M
a:
	V = 0
q:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aJ + -1
	m.G0 = b + 192
	return V
r:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aL = m.G0
	g = aL - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(g))) = 19579831
	Fn11408(m, b+160)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16963262, g+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G0
	u = aK - 16
	m.G0 = u
	if p != -1 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, u+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	v = Z
	goto j
l:
	ad = 0
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(ad)
	goto b
k:
	Fn10203(m, j+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if ai&32 != 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = F + 1
w:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = G + 1
x:
	k = Fn12723(m, 8)
	a = m.M
	if k == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 20190240
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(H)
	Fn8641(m, b+16, 19594872, 5, b+48)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = al
	n = ak
	i = aj
	goto e
v:
	Fn10491(m, b+48, l0+8)
	a = m.M
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	if ao == 3 {
		J = 20514768
		goto y
	}
	ap = m.G0
	I = 16
	e = ap - I
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 19606232
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	Fn8573(m, b+152, 20514728, 4600, 19579831, 12, e+4)
	a = m.M
	m.G0 = e + I
	aq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aq != 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+156))
	J = ar
y:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn8599(m, b+152, 20217688, as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if at != 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+156))
	base.MemoryCopy(m, K+8, b+48, int32(104))
	V = K
	goto q
u:
	am = m.G0
	c = am - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19759420
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19759500
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	au = *(*int32)(unsafe.Add(a, uint32(b)+184))
	av = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	d = b + 48
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ax == 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn12725(m, ay)
	a = m.M
A:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if uint32(L) < 2 {
		goto c
	}
	switch L + -2 {
	default:
	case 1:
		goto B
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	t = aw
	n = av
	i = au
	goto e
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if N == -1 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+96))
	P = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if P == 0 {
		goto D
	}
	l = O + 20
	Q = P
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	if aB == 0 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn12725(m, aC)
	a = m.M
F:
	R = Q + -1
	if R != 0 {
		l = l + 72
		Q = R
		goto E
	}
D:
	if N == 0 {
		goto f
	}
	Fn12725(m, O)
	a = m.M
f:
	goto C
B:
	az = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if az == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+76))
	Fn12725(m, aA)
	a = m.M
	goto c
p:
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(i+12)))
	Fn8567(m, n, aG, aH)
	a = m.M
	goto a
o:
	aF = m.G0
	f = aF - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8594(m, 16780778, f+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11248(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, b, n, W, X, Y, Z, g, o, w, aa, x, y, z, A, B int32
	var C, ab, p, q, D, E, F, ac, ad, e, h, ae, G, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, i, at, H, au, j int32
	var r, av, aw, k, ax, I, f, s, ay, az, t, aA, c, J, u, K int32
	var L, N, aB, aC, aD, aE, v, O, aF, aG, P, l, Q, R, aH, d int32
	var aI, aJ, S, aK, aL int32
	var aM, aN, aO, aP, T, U int64
	var aQ float64
	_, _ = aa, aK
	V = m.G0
	b = V - 112
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[87]))
	if n <= -1 {
		goto e
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = n + 1
	X = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if X == W {
		goto f
	}
	Y = 0
	Z = m.G0
	g = Z - 16
	m.G0 = g
	o = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if o == 1 {
		goto g
	}
	w = o
h:
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(w)
	if o != 1 {
		goto b
	}
	aa = 0
	x = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	y = 1
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(x)
	if x == y {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[141]))
	if A == z {
		goto j
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[142]))
	ab = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int64)(unsafe.Add(a, _consts[143])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[141])) = B
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(B)
	p = z
k:
	q = *(*int32)(unsafe.Add(a, uint32(C+p)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, q)
	a = m.M
c:
	F = p + 4
	if A<<2 != F {
		p = F
		goto k
	}
	if ab == 0 {
		goto b
	}
	Fn12725(m, C)
	a = m.M
b:
	m.G0 = g + 16
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = ad
l:
	if e == -1 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = base.B2i32(h == e)
	if h == e {
		goto n
	}
	G = h
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	if ae == 0 {
		e = h
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn11247(m, b+8, af, ag)
	a = m.M
	aM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aM != 1 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+17))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+59)) = ai
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+45)))
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+32))
	an = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + -1
	J = an
	u = am
	K = al
	U = aN
	L = ao
	N = ap
q:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(K)
	aB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+59))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*uint16)(unsafe.Add(a, uint32(b)+45)) = uint16(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	if u != 1 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O != 0 {
		goto s
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aG + 88
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	if l == aF {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
a:
	S = 0
t:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = aL + -1
	m.G0 = b + 112
	return S
u:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aA = m.G0
	c = aA - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 111
	T = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(T)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(T)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G0
	t = az - 16
	m.G0 = t
	if n != -1 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, t+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = Y
	goto h
j:
	ac = 0
	*(*uint8)(unsafe.Add(a, _consts[140])) = uint8(ac)
	goto b
i:
	Fn10203(m, g+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+16))
	au = 0
	j = *(*int32)(unsafe.Add(a, _consts[17]))
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	if r == au {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145]))) = aw + -1
	f = r
d:
	Fn2197(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = aQ
	s = f
z:
	if s == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + -1
	S = s
	goto t
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 80
	ar = Fn8815(m, b+92, 19766285, 24)
	a = m.M
	if ar != 0 {
		goto w
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	i = Fn12723(m, 12)
	a = m.M
	if i == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(i))) = aP
	H = 0
	J = i
	u = 1
	K = H
	U = 0
	L = 19765380
	N = H
	goto q
n:
	G = e + 1
	goto o
y:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		ax = Fn4137(m)
		a = m.M
		s = ax
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20182860
	I = *(*int32)(unsafe.Add(a, _consts[146]))
	if 1073741823 < I {
		f = k
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = I + 1
	f = k
	goto d
x:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aI = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Fn8567(m, O, aI, aJ)
	a = m.M
	goto a
r:
	aH = m.G0
	d = aH - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16780778, d+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bY, d, bZ, b, e, f, b0, q, l, b1, r, h, s, n, aj, t int32
	var ak, I, J, u, al, i, v, c, b2, w, o, b3, x, j, y, p int32
	var am, z, an, K, L, A, ao, k, B, N, ap, C, aq, O, b4, b5 int32
	var P, Q, R, ar, as, at, au, av, S, aw, T int32
	var U, V, ax, b6, W, b7, X, b8, ay, b9, Y, ca, cb, az, aA, aB int64
	var cc, aC, aD, aE, aF, aG, aH, cd, ce, cf, cg, Z, aI, aJ, aK, aL int64
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, ch, aa, ci, ab int64
	var cj, aY, ck, ac, cl, ad, cm, aZ, cn, ae, co, cp, a0, a1, a2, cq int64
	var a3, a4, a5, a6, a7, a8, cr, cs, ct, cu, af, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, cv, ag, cw, ah, cx int64
	var bp, cy, cz, bq, cA, br, D, cB, bs, bt, E, bu, cC, bv, g, bw int64
	var bx, F, by, bz, bA, bB, G, bC, bD, bE, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, ai, bV, bW, H, bX int64
	_, _ = b1, b3
	bY = m.G0
	d = bY - 80
	m.G0 = d
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bZ != 0 {
		goto c
	}
	T = 0
a:
	m.G0 = d + 80
	return T
c:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ax
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = V
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = V ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = V ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U ^ 8317987319222330741
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = l2
	b = d + 8
	e = d + 76
	f = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b0 + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q != 0 {
		goto d
	}
	n = 0
e:
	aj = f - n
	t = aj & 7
	ak = aj & -8
	if uint32(ak) <= uint32(n) {
		u = n
		goto f
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ce = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cg = *(*int64)(unsafe.Add(a, uint32(b)))
	I = n
	Z = ce
	aI = cd
	aJ = cf
	aK = cg
g:
	aL = *(*int64)(unsafe.Add(a, uint32(e+I)))
	aM = aJ ^ aL
	aN = aI + aM
	aO = Z + aK
	aP = base.I64_rotl(Z, int64(13)) ^ aO
	aQ = aN + aP
	aR = aQ ^ base.I64_rotl(aP, int64(17))
	aS = aN ^ base.I64_rotl(aM, int64(16))
	aT = 32
	aU = aS + base.I64_rotl(aO, aT)
	aV = base.I64_rotl(aS, int64(21)) ^ aU
	aW = base.I64_rotl(aQ, aT)
	aX = aU ^ aL
	J = I + 8
	if uint32(J) < uint32(ak) {
		I = J
		Z = aR
		aI = aW
		aJ = aV
		aK = aX
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	u = J
f:
	al = 4
	if uint32(al) <= uint32(t) {
		goto h
	}
	i = 0
	aa = 0
i:
	if uint32(t) <= uint32(i|1) {
		v = i
		ab = aa
		goto j
	}
	ci = int64(*(*uint16)(unsafe.Add(a, uint32(e+u+i))))
	v = i | 2
	ab = ci<<(uint(base.I64_extend_i32_u(i<<3))%64) | aa
j:
	if uint32(t) <= uint32(v) {
		aY = ab
		goto k
	}
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(e+(v+u)))))
	aY = cj<<(uint(base.I64_extend_i32_u(v<<3))%64) | ab
k:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
l:
	c = d + 8
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b2 + l2
	w = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if w != 0 {
		goto m
	}
	p = 0
n:
	am = l2 - p
	z = am & 7
	an = am & -8
	if uint32(an) <= uint32(p) {
		A = p
		goto o
	}
	cr = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cs = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ct = *(*int64)(unsafe.Add(a, uint32(c)+24))
	cu = *(*int64)(unsafe.Add(a, uint32(c)))
	K = p
	af = cs
	a9 = cr
	ba = ct
	bb = cu
p:
	bc = *(*int64)(unsafe.Add(a, uint32(l1+K)))
	bd = ba ^ bc
	be = a9 + bd
	bf = af + bb
	bg = base.I64_rotl(af, int64(13)) ^ bf
	bh = be + bg
	bi = bh ^ base.I64_rotl(bg, int64(17))
	bj = be ^ base.I64_rotl(bd, int64(16))
	bk = 32
	bl = bj + base.I64_rotl(bf, bk)
	bm = base.I64_rotl(bj, int64(21)) ^ bl
	bn = base.I64_rotl(bh, bk)
	bo = bl ^ bc
	L = K + 8
	if uint32(L) < uint32(an) {
		K = L
		af = bi
		a9 = bn
		ba = bm
		bb = bo
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bm
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(c))) = bo
	A = L
o:
	ao = 4
	if uint32(ao) <= uint32(z) {
		goto q
	}
	k = 0
	ag = 0
r:
	if uint32(z) <= uint32(k|1) {
		B = k
		ah = ag
		goto s
	}
	cw = int64(*(*uint16)(unsafe.Add(a, uint32(l1+A+k))))
	B = k | 2
	ah = cw<<(uint(base.I64_extend_i32_u(k<<3))%64) | ag
s:
	if uint32(z) <= uint32(B) {
		bp = ah
		goto t
	}
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(l1+(B+A)))))
	bp = cx<<(uint(base.I64_extend_i32_u(B<<3))%64) | ah
t:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bp
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
u:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(d)+64)))
	cz = *(*int64)(unsafe.Add(a, uint32(d)+56))
	bq = cy<<56 | cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	br = bq ^ cA
	D = 16
	cB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bs = br + cB
	bt = base.I64_rotl(br, D) ^ bs
	E = 21
	bu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bv = bu + cC
	g = 32
	bw = bt + base.I64_rotl(bv, g)
	bx = base.I64_rotl(bt, E) ^ bw
	F = 13
	by = base.I64_rotl(bu, F) ^ bv
	bz = bs + by
	bA = bx + (base.I64_rotl(bz, g) ^ 255)
	bB = base.I64_rotl(bx, D) ^ bA
	G = 17
	bC = bz ^ base.I64_rotl(by, G)
	bD = bw ^ bq + bC
	bE = bB + base.I64_rotl(bD, g)
	bF = base.I64_rotl(bB, E) ^ bE
	bG = bD ^ base.I64_rotl(bC, F)
	bH = bG + bA
	bI = bF + base.I64_rotl(bH, g)
	bJ = base.I64_rotl(bF, D) ^ bI
	bK = bH ^ base.I64_rotl(bG, G)
	bL = bK + bE
	bM = bJ + base.I64_rotl(bL, g)
	bN = base.I64_rotl(bJ, E) ^ bM
	bO = base.I64_rotl(bK, F) ^ bL
	bP = bO + bI
	bQ = bN + base.I64_rotl(bP, g)
	bR = base.I64_rotl(bO, G) ^ bP
	bS = base.I64_rotl(bR, F) ^ (bR + bM)
	bT = bS + bQ
	bU = base.I64_rotl(base.I64_rotl(bN, D)^bQ, E) ^ base.I64_rotl(bS, G) ^ int64(uint64(bT)>>(uint(g)%64)) ^ bT
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = N & base.I32_wrap_i64(bU)
	aq = 0
v:
	ai = *(*int64)(unsafe.Add(a, uint32(ap+C)))
	bV = ai ^ int64(uint64(bU)>>25)&127*72340172838076673
	bW = (bV ^ -1) & (bV + -72340172838076673) & -9187201950435737472
	if bW == 0 {
		goto w
	}
	H = bW
x:
	O = ap + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(H)))>>3)+C)&N)*12
	b4 = *(*int32)(unsafe.Add(a, uint32(O+-8)))
	if l2 != b4 {
		goto y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(O+-12)))
	P = 0
	if l2 == P {
		S = P
		goto b
	}
	Q = l1
	R = b5 + 8
	ar = l2
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if as != at {
		goto A
	}
	au = 1
	av = ar + -1
	if av != 0 {
		Q = Q + au
		R = R + au
		ar = av
		goto z
	}
	S = P
b:
	if S == 0 {
		goto B
	}
y:
	bX = (H + -1) & H
	if bX != 0 {
		H = bX
		goto x
	}
w:
	if ai&(ai<<1)&-9187201950435737472 == 0 {
		goto C
	}
	T = 0
	goto a
d:
	l = 8 - q
	b1 = base.B2i32(uint32(f) < uint32(l))
	if uint32(f) < uint32(l) {
		goto D
	}
	r = l
E:
	if 4 <= uint32(r) {
		goto F
	}
	h = 0
	W = 0
G:
	if uint32(r) <= uint32(h|1) {
		s = h
		X = W
		goto H
	}
	b7 = int64(*(*uint16)(unsafe.Add(a, uint32(e+h))))
	s = h | 2
	X = b7<<(uint(base.I64_extend_i32_u(h<<3))%64) | W
H:
	if uint32(r) <= uint32(s) {
		ay = X
		goto I
	}
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	ay = b8<<(uint(base.I64_extend_i32_u(s<<3))%64) | X
I:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	Y = b9 | ay<<(uint(base.I64_extend_i32_u(q<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	if uint32(f) < uint32(l) {
		goto J
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	az = cb ^ Y
	aA = ca + az
	aB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cc = *(*int64)(unsafe.Add(a, uint32(b)))
	aC = aB + cc
	aD = base.I64_rotl(aB, int64(13)) ^ aC
	aE = aA + aD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE ^ base.I64_rotl(aD, int64(17))
	aF = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(aE, aF)
	aG = aA ^ base.I64_rotl(az, int64(16))
	aH = aG + base.I64_rotl(aC, aF)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(aG, int64(21)) ^ aH
	*(*int64)(unsafe.Add(a, uint32(b))) = aH ^ Y
	n = l
	goto e
F:
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	h = 4
	W = b6
	goto G
D:
	r = f
	goto E
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + f
	goto l
h:
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(e+u))))
	i = al
	aa = ch
	goto i
m:
	o = 8 - w
	b3 = base.B2i32(uint32(l2) < uint32(o))
	if uint32(l2) < uint32(o) {
		goto K
	}
	x = o
L:
	if 4 <= uint32(x) {
		goto M
	}
	j = 0
	ac = 0
N:
	if uint32(x) <= uint32(j|1) {
		y = j
		ad = ac
		goto O
	}
	cl = int64(*(*uint16)(unsafe.Add(a, uint32(l1+j))))
	y = j | 2
	ad = cl<<(uint(base.I64_extend_i32_u(j<<3))%64) | ac
O:
	if uint32(x) <= uint32(y) {
		aZ = ad
		goto P
	}
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(l1+y))))
	aZ = cm<<(uint(base.I64_extend_i32_u(y<<3))%64) | ad
P:
	cn = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ae = cn | aZ<<(uint(base.I64_extend_i32_u(w<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ae
	if uint32(l2) < uint32(o) {
		goto Q
	}
	co = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cp = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a0 = cp ^ ae
	a1 = co + a0
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	cq = *(*int64)(unsafe.Add(a, uint32(c)))
	a3 = a2 + cq
	a4 = base.I64_rotl(a2, int64(13)) ^ a3
	a5 = a1 + a4
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a5 ^ base.I64_rotl(a4, int64(17))
	a6 = 32
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_rotl(a5, a6)
	a7 = a1 ^ base.I64_rotl(a0, int64(16))
	a8 = a7 + base.I64_rotl(a3, a6)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_rotl(a7, int64(21)) ^ a8
	*(*int64)(unsafe.Add(a, uint32(c))) = a8 ^ ae
	p = o
	goto n
M:
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	j = 4
	ac = ck
	goto N
K:
	x = l2
	goto L
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = w + l2
	goto u
q:
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(l1+A))))
	k = ao
	ag = cv
	goto r
B:
	T = O + -4
	goto a
A:
	S = as - at
	goto b
C:
	aw = aq + 8
	C = (C + aw) & N
	aq = aw
	goto v
}
func Fn11651(m *base.Module, l0 int32) {
	a := m.M
	var i, J, b, j, d, k, r, l, f, n, s, t, o, p, q, u int32
	var K, L, v, w, N, c, x, O, g, y, z, A, B, P, h, C int32
	var D, E, F, e int32
	var G, H, I, Q, R, S, T, U int64
	i = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn11667(m, b, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == i {
		goto c
	}
	k = d << 3
	r = d << 1
	l = i
	f = 0
d:
	if d == f {
		goto e
	}
	n = j + l
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	t = n + 4
	o = *(*int32)(unsafe.Add(a, uint32(t)))
	p = o + r
	if uint32(p) < uint32(o) {
		goto a
	}
	if 2147483646 < uint32(p) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	q = s + r
	if 2147483646 < uint32(q) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	u = l + 8
	if k != u {
		l = u
		f = f + 1
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(K) <= uint32(d) {
		goto b
	}
	if d != 0 {
		goto g
	}
h:
	Fn12726(m, j)
	a = m.M
	x = 4
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(O) <= uint32(g) {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto k
	}
	Fn12726(m, y)
	a = m.M
	B = 8
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(P) <= uint32(h) {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h != 0 {
		goto n
	}
	Fn12726(m, C)
	a = m.M
	F = 4
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
m:
	e = Fn12723(m, 48)
	a = m.M
	if e == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967297
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
q:
	m.G0 = b + 48
	return
p:
	Fn11121(m, 48, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(q)
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19772188
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 40
	I = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(I)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(I)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19772204)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8672(m, 19631636, 43, 19769300)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483647
	w = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(int32(uint32(o-s)>>(uint(w)%32)) + w)
	Fn11668(m, b)
	a = m.M
	goto q
g:
	v = Fn12728(m, j, k)
	a = m.M
	if v != 0 {
		x = v
		goto i
	}
	Fn8571(m, 4, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d) < uint32(L) {
		goto h
	}
	goto b
k:
	z = g << 5
	A = Fn12728(m, y, z)
	a = m.M
	if A != 0 {
		B = A
		goto l
	}
	Fn8571(m, 8, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = h * 12
	E = Fn12728(m, C, D)
	a = m.M
	if E != 0 {
		F = E
		goto o
	}
	Fn8571(m, 4, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, X, b, w, x, y, h, z, Y, Z, d, f, A, g, B, i int32
	var C, D, aa, ab, E, j, k, F, ac, l, G, H, c, I, ad, e int32
	var n, J, o, K, ae, L, p, q, af, ag, ah, ai, N, r, O, P int32
	var Q, R, S, T, aj, s, t, u, U, ak, V, W, al, am int32
	var an, ao, ap, aq int64
	v = 0
	X = m.G0
	b = X - 400
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	x = *(*int32)(unsafe.Add(a, uint32(w)+324))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y < v {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(w)+324))
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if z == 0 {
		d = v
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+z<<3+-4)))
	d = Z
d:
	if 1073741823 < uint32(d) {
		goto a
	}
	f = d << 2
	if 2147483645 <= uint32(f) {
		goto a
	}
	if f != 0 {
		goto e
	}
	g = 4
	B = 0
f:
	if uint32(d) < 2 {
		goto g
	}
	i = f + -4
	if i == 0 {
		goto h
	}
	base.MemoryFill(m, g, int32(0), i)
h:
	C = i + g
i:
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
j:
	D = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if aa == D {
		U = D
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+324))
	j = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if j != 0 {
		goto l
	}
	k = 0
	s = k
	t = k
	u = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	U = s
k:
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an^2|ao == 0 {
		V = 2
		goto m
	}
	Fn11694(m, b+16, l1)
	a = m.M
	Fn11694(m, b+208, l1+656)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+384))
	V = ak
m:
	W = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = U
	ap = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = ap
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = al
	base.MemoryCopy(m, l0+216, b+16, int32(368))
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 2
	aq = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = aq
	am = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = am
	m.G0 = b + 400
	return
n:
	Fn8571(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = Fn12723(m, f)
	a = m.M
	if A == 0 {
		goto n
	}
	g = A
	B = d
	goto f
g:
	if d == 0 {
		goto j
	}
	C = g
	goto i
l:
	F = 0
	ac = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ac+j<<3+-4)))
	G = j << 1
	H = l - G
	if uint32(l) < uint32(H) {
		goto o
	}
	c = H
p:
	if uint32(G) < uint32(l) {
		goto q
	}
	s = F
	t = 0
	u = c
	goto b
o:
	c = F
	goto p
q:
	I = 4
	ad = m.G0
	e = ad - 16
	m.G0 = e
	n = c + 0
	if uint32(c) <= uint32(n) {
		goto r
	}
	J = 0
	Fn8633(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = 2
	P = N + r<<(uint(O)%32)
	if uint32(c) < uint32(O) {
		S = r
		T = P
		goto t
	}
	Q = c<<2 + -4
	if Q == 0 {
		goto u
	}
	base.MemoryFill(m, P, int32(0), Q)
u:
	R = r + c
	S = R + -1
	T = N + R<<2 + -4
t:
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	s = aj
	t = S + 1
	u = c
	goto b
r:
	o = 4
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = K << 1
	if uint32(n) < uint32(L) {
		goto v
	}
	p = n
w:
	if uint32(p) < uint32(o) {
		goto x
	}
	q = p
y:
	Fn11529(m, e+o, K, ae, q, I, I)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af != 1 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	p = L
	goto w
x:
	q = o
	goto y
z:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	m.G0 = e + 16
	goto s
}
func Fn11815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, v, w, x, h, y, X, Y, d, f, z, g, A, i, B int32
	var C, Z, aa, D, j, k, E, ab, l, F, G, c, H, ac, e, n int32
	var I, o, J, ad, K, p, q, ae, af, ag, ah, L, r, N, O, P int32
	var Q, R, S, ai, s, t, u, T, aj, U, V, ak, al int32
	var am, an, ao, ap int64
	W = m.G0
	b = W - 400
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	w = *(*int32)(unsafe.Add(a, uint32(v)+324))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x <= -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)+324))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if y != 0 {
		goto d
	}
	d = 0
e:
	if 1073741823 < uint32(d) {
		goto a
	}
	f = d << 2
	if 2147483645 <= uint32(f) {
		goto a
	}
	if f != 0 {
		goto f
	}
	g = 4
	A = 0
g:
	if uint32(d) < 2 {
		goto h
	}
	i = f + -4
	if i == 0 {
		goto i
	}
	base.MemoryFill(m, g, int32(0), i)
i:
	B = i + g
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
k:
	C = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if Z == C {
		T = C
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	D = *(*int32)(unsafe.Add(a, uint32(aa)+324))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if j != 0 {
		goto m
	}
	k = 0
	s = k
	t = k
	u = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	T = s
l:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am^2|an == 0 {
		U = 2
		goto n
	}
	Fn11694(m, b+16, l1)
	a = m.M
	Fn11694(m, b+208, l1+656)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+384))
	U = aj
n:
	V = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = T
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = ao
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = ak
	base.MemoryCopy(m, l0+216, b+16, int32(368))
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 2
	ap = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = ap
	al = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = al
	m.G0 = b + 400
	return
o:
	Fn8571(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+y<<3+-4)))
	d = Y
	goto e
f:
	z = Fn12723(m, f)
	a = m.M
	if z == 0 {
		goto o
	}
	g = z
	A = d
	goto g
h:
	if d == 0 {
		goto k
	}
	B = g
	goto j
m:
	E = 0
	ab = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ab+j<<3+-4)))
	F = j << 1
	G = l - F
	if uint32(l) < uint32(G) {
		goto p
	}
	c = G
q:
	if uint32(F) < uint32(l) {
		goto r
	}
	s = E
	t = 0
	u = c
	goto b
p:
	c = E
	goto q
r:
	H = 4
	ac = m.G0
	e = ac - 16
	m.G0 = e
	n = c + 0
	if uint32(c) <= uint32(n) {
		goto s
	}
	I = 0
	Fn8633(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 2
	O = L + r<<(uint(N)%32)
	if uint32(c) < uint32(N) {
		R = r
		S = O
		goto u
	}
	P = c<<2 + -4
	if P == 0 {
		goto v
	}
	base.MemoryFill(m, O, int32(0), P)
v:
	Q = r + c
	R = Q + -1
	S = L + Q<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ai
	t = R + 1
	u = c
	goto b
s:
	o = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = J << 1
	if uint32(n) < uint32(K) {
		goto w
	}
	p = n
x:
	if uint32(p) < uint32(o) {
		goto y
	}
	q = p
z:
	Fn11529(m, e+o, J, ad, q, H, H)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae != 1 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, af, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	p = K
	goto x
y:
	q = o
	goto z
A:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	m.G0 = e + 16
	goto t
}
func Fn11885(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, b, v, w, x, h, y, X, Y, d, f, z, g, A, i, B int32
	var C, Z, aa, D, j, k, E, ab, l, F, G, c, H, ac, e, n int32
	var I, o, J, ad, K, p, q, ae, af, ag, ah, L, r, N, O, P int32
	var Q, R, S, ai, s, t, u, T, aj, U, V, ak, al int32
	var am, an, ao, ap int64
	W = m.G0
	b = W - 400
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+1700))
	w = *(*int32)(unsafe.Add(a, uint32(v)+324))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x <= -1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(v)+324))
	y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if y != 0 {
		goto d
	}
	d = 0
e:
	if 1073741823 < uint32(d) {
		goto a
	}
	f = d << 2
	if 2147483645 <= uint32(f) {
		goto a
	}
	if f != 0 {
		goto f
	}
	g = 4
	A = 0
g:
	if uint32(d) < 2 {
		goto h
	}
	i = f + -4
	if i == 0 {
		goto i
	}
	base.MemoryFill(m, g, int32(0), i)
i:
	B = i + g
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
k:
	C = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+1380))
	if Z == C {
		T = C
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+1416))
	D = *(*int32)(unsafe.Add(a, uint32(aa)+324))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if j != 0 {
		goto m
	}
	k = 0
	s = k
	t = k
	u = k
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	T = s
l:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am^2|an == 0 {
		U = 2
		goto n
	}
	Fn11694(m, b+16, l1)
	a = m.M
	Fn11694(m, b+208, l1+656)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+384))
	U = aj
n:
	V = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = T
	ao = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = ao
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = ak
	base.MemoryCopy(m, l0+216, b+16, int32(368))
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 2
	ap = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = ap
	al = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = al
	m.G0 = b + 400
	return
o:
	Fn8571(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+y<<3+-4)))
	d = Y
	goto e
f:
	z = Fn12723(m, f)
	a = m.M
	if z == 0 {
		goto o
	}
	g = z
	A = d
	goto g
h:
	if d == 0 {
		goto k
	}
	B = g
	goto j
m:
	E = 0
	ab = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = *(*int32)(unsafe.Add(a, uint32(ab+j<<3+-4)))
	F = j << 1
	G = l - F
	if uint32(l) < uint32(G) {
		goto p
	}
	c = G
q:
	if uint32(F) < uint32(l) {
		goto r
	}
	s = E
	t = 0
	u = c
	goto b
p:
	c = E
	goto q
r:
	H = 4
	ac = m.G0
	e = ac - 16
	m.G0 = e
	n = c + 0
	if uint32(c) <= uint32(n) {
		goto s
	}
	I = 0
	Fn8633(m, I, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 2
	O = L + r<<(uint(N)%32)
	if uint32(c) < uint32(N) {
		R = r
		S = O
		goto u
	}
	P = c<<2 + -4
	if P == 0 {
		goto v
	}
	base.MemoryFill(m, O, int32(0), P)
v:
	Q = r + c
	R = Q + -1
	S = L + Q<<2 + -4
u:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	s = ai
	t = R + 1
	u = c
	goto b
s:
	o = 4
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = J << 1
	if uint32(n) < uint32(K) {
		goto w
	}
	p = n
x:
	if uint32(p) < uint32(o) {
		goto y
	}
	q = p
z:
	Fn11529(m, e+o, J, ad, q, H, H)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ae != 1 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, af, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	p = K
	goto x
y:
	q = o
	goto z
A:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	m.G0 = e + 16
	goto t
}
func Fn12075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, d, x, T, y, U, z, b, u, v, f, A, c, g, h, B int32
	var C, i, j, D, E, k, l, F, G, n, o, H, I, p, q, J int32
	var K, r, s, L, N, V, W, X, O, P, Q, R, Y, e, Z, t int32
	var w, aa, ab int32
	var ac, ad, ae, af, ag int64
	S = m.G0
	d = S - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if T != 0 {
		goto e
	}
	y = 1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	switch U {
	default:
		b = 19831118
		u = 0
		v = y
		f = y
	case 1:
		goto f
	case 2:
		goto g
	}
b:
	A = f << 1
	c = Fn12723(m, A)
	a = m.M
	if c == 0 {
		goto h
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if uint32(h) < uint32(g) {
		goto i
	}
	B = h
j:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(B)
	if uint32(g) < uint32(h) {
		goto k
	}
	C = h
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	if v != 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if uint32(j) < uint32(i) {
		goto m
	}
	D = j
n:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(D)
	if uint32(i) < uint32(j) {
		goto o
	}
	E = j
p:
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(E)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if uint32(l) < uint32(k) {
		goto q
	}
	F = l
r:
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(F)
	if uint32(k) < uint32(l) {
		goto s
	}
	G = l
t:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(G)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if uint32(o) < uint32(n) {
		goto u
	}
	H = o
v:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(H)
	if uint32(n) < uint32(o) {
		goto w
	}
	I = o
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(I)
	if u != 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if uint32(q) < uint32(p) {
		goto y
	}
	J = q
z:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(J)
	if uint32(p) < uint32(q) {
		goto A
	}
	K = q
B:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(K)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if uint32(s) < uint32(r) {
		goto C
	}
	L = s
D:
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(L)
	if uint32(r) < uint32(s) {
		goto E
	}
	N = s
F:
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(N)
c:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	Fn11584(m, d)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if W != 0 {
		goto G
	}
H:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x)+23)))
	if X == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O == 0 {
		goto a
	}
	P = 1
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = -1
	Y = int32(*(*int8)(unsafe.Add(a, uint32(Q+O<<(uint(P)%32)+R))))
	if R < Y {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		w = P
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = Fn12723(m, e)
	a = m.M
	if t == 0 {
		goto I
	}
	if e == 0 {
		w = t
		goto d
	}
	base.MemoryCopy(m, t, Z, e)
	w = t
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aa)
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = ae
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab != 0 {
		Fn12726(m, Q)
		a = m.M
	}
J:
	m.G0 = d + 16
	return
G:
	Fn12081(m, d)
	a = m.M
	goto H
h:
	Fn8571(m, 1, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8594(m, 19830320, 83, 19830364)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = 19831148
	u = 1
	v = 0
	f = 4
	goto b
f:
	z = 0
	b = 19831134
	u = z
	v = z
	f = 6
	goto b
i:
	B = g
	goto j
k:
	C = g
	goto l
m:
	D = i
	goto n
o:
	E = i
	goto p
q:
	F = k
	goto r
s:
	G = k
	goto t
u:
	H = n
	goto v
w:
	I = n
	goto x
y:
	J = p
	goto z
A:
	K = p
	goto B
C:
	L = r
	goto D
E:
	N = r
	goto F
a:
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto J
I:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5771
	P = z + -4
s:
	q = P + 4
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	ak = Fn12670(m, aj)
	a = m.M
	if ak != 0 {
		P = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	Fn12665(m, b, 0)
	a = m.M
	at = Fn12667(m, b, 10, 1, 4294967295)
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
	W = Fn12528(m, c+416, c+524, V, l3, l4, y)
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
	s = Fn12603(m, c+C, r+12, 100, 0)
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
func Fn12578(m *base.Module, l0 float64) float64 {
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
