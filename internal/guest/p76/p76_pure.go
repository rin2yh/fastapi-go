//go:build !arm64 && !amd64

package p76

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p75"
	"math"
	"unsafe"
)

func Fn256(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, aj, l, t, ak, al, bF, am, an, ao, ap, bG, bH, aq, ar, bI int32
	var n, u, as, at, bJ, au, av, aw, ax, bK, bL, bM, ay, az, bN, bO int32
	var v, bP, w, bQ, bR, bS, bT, aA, aB, bU, bV, bW, aC, H, aD, bX int32
	var bY, bZ, I, b0, b1, b2, aE, b, aF, b3, aG, J, o, x, aH, aI int32
	var b4, aJ, aK, aL, aM, b5, b6, b7, K, b8, b9, ca, aN, aO, cb, cc int32
	var cd, L, ce, aP, cf, aQ, aR, aS, aT, cg, ch, y, ci, z, cj, ck int32
	var cl, cm, aU, aV, cn, co, cp, aW, N, aX, cq, cr, cs, O, ct, cu int32
	var cv, aY, e, aZ, cw, P, a0, p, a1, Q, R, q, S, T, cx, a2 int32
	var cy, a3, cz, a4, a5, cA, cB, r, a6, a7, a8, a9, cC, cD, cE, U int32
	var cF, ba, cG, bb, bc, bd, be, bf, cH, cI, A, cJ, B, cK, cL, cM int32
	var cN, bg, bh, cO, cP, cQ, bi, V, bj, cR, cS, cT, W, cU, cV, cW int32
	var bk, f, bl, cX, c, h, X, cY, cZ, Y, c0, Z, i, c1, d, bm int32
	var bn, g, bo, C, D, c2, E, c3, c4, c5, c6, bp, c7, c8, bq, c9 int32
	var aa, br, F, bs, bt, da, db, bu, G, dc, dd, ab, de, df, dg, j int32
	var dh, ac, bv, k, ad, ae, bw, di, bx, dj, dk, dl, dm, dn, by, bz int32
	var bA, do, bB, dp, dq, s, dr, bC, bD, ds, dt, du, af, dv, dw, dx int32
	var dy, dz, dA, dB, ag, ah, bE, dC int32
	_, _, _, _, _, _ = b9, cB, cZ, c0, c1, dA
	ai = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	if aj == 4000 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if l != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bH != 0 {
		ah = 0
		goto e
	}
	aq = l0 + 88
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + 1
	bI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar == 4000 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto F
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bG, 16915269)
	a = m.M
	goto j
E:
	t = m.G0
	ak = *(*int32)(unsafe.Add(a, uint32(l+788)))
	al = 8192
	if uint32(ak+al) < uint32(t) {
		ap = 0
		goto G
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l+792)))
	if bF != 0 {
		an = 1
		ao = ak
		goto H
	}
	Fn3722(m, l)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l+788)))
	an = base.B2i32(uint32(t) <= uint32(am+al))
	ao = am
H:
	ap = an & base.B2i32(uint32(ao+-16384) <= uint32(t))
G:
	m.G0 = t
	if ap == 0 {
		goto j
	}
	goto i
e:
	bE = l0 + 88
	dC = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dC + -1
	return ah
l:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bL == 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ag = bM
m:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = ag + -1
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bI
	ah = 0
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bK = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bK, 16915269)
	a = m.M
	goto l
F:
	u = m.G0
	as = *(*int32)(unsafe.Add(a, uint32(n+788)))
	at = 8192
	if uint32(as+at) < uint32(u) {
		ax = 0
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if bJ != 0 {
		av = 1
		aw = as
		goto K
	}
	Fn3722(m, n)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n+788)))
	av = base.B2i32(uint32(u) <= uint32(au+at))
	aw = au
K:
	ax = av & base.B2i32(uint32(aw+-16384) <= uint32(u))
J:
	m.G0 = u
	if ax == 0 {
		goto l
	}
	goto k
I:
	ay = l0 + 88
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az + 1
	if az == 4000 {
		goto L
	}
	bN = Fn4805(m)
	a = m.M
	bO = Fn3721(m, bN, 1)
	a = m.M
	if bO == 0 {
		goto M
	}
L:
	Fn95(m, l0)
	a = m.M
M:
	v = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bP != 0 {
		b = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if w != bQ {
		goto o
	}
	bR = Fn64(m, l0)
	a = m.M
	if -1 < bR {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	b = 0
a:
	aF = l0 + 88
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = b3 + -1
	aG = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b == 0 {
		ag = J
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = J + 1
	if J == 4000 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if o != 0 {
		goto O
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(bT+w<<2)))
	aB = 16
	bU = *(*int32)(unsafe.Add(a, uint32(aA+aB)))
	bV = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	bW = Fn70(m, l0, aB)
	a = m.M
	if bW == 0 {
		goto r
	}
	aC = Fn210(m, l0)
	a = m.M
	if aC == 0 {
		goto r
	}
	H = Fn76(m, l0)
	a = m.M
	if H == 0 {
		b = v
		goto a
	}
	aD = 20
	bX = *(*int32)(unsafe.Add(a, uint32(H+aD)))
	bY = *(*int32)(unsafe.Add(a, uint32(H+24)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+aD)))
	I = Fn3509(m, aC, 1, bV, bU, bX, bY, bZ)
	a = m.M
	if I == 0 {
		goto P
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 == 0 {
		b = I
		goto a
	}
P:
	b1 = Fn4117(m)
	a = m.M
	if b1 == 0 {
		b = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto p
N:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bS != 0 {
		b = v
		goto a
	}
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b2 != 0 {
		b = v
		goto a
	}
	aE = Fn171(m, l0)
	a = m.M
	if aE != 0 {
		b = aE
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = w
	goto p
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b6 != 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = Fn2362(m, 4)
	a = m.M
	if K != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b8 = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = Fn1132(m, b8)
	a = m.M
d:
	dB = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ag = dB + -1
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, b5, 16915269)
	a = m.M
	goto s
O:
	x = m.G0
	aH = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aI = 8192
	if uint32(aH+aI) < uint32(x) {
		aM = 0
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o+792)))
	if b4 != 0 {
		aK = 1
		aL = aH
		goto S
	}
	Fn3722(m, o)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(o+788)))
	aK = base.B2i32(uint32(x) <= uint32(aJ+aI))
	aL = aJ
S:
	aM = aK & base.B2i32(uint32(aL+-16384) <= uint32(x))
R:
	m.G0 = x
	if aM == 0 {
		goto s
	}
	goto q
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ca != 0 {
		goto d
	}
	aN = 12
	aO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cb = *(*int32)(unsafe.Add(a, uint32(l0+aN)))
	if aO != cb {
		L = aO
		goto T
	}
	cc = Fn64(m, l0)
	a = m.M
	if cc < 0 {
		goto U
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = cd
T:
	ce = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(ce+L<<2)))
	cf = *(*int32)(unsafe.Add(a, uint32(aP)))
	if cf != aN {
		aQ = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = L + 1
	aQ = aP
V:
	aR = aQ
W:
	if aR == 0 {
		goto t
	}
	aS = l0 + 88
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT + 1
	if aT == 4000 {
		goto X
	}
	cg = Fn4805(m)
	a = m.M
	ch = Fn3721(m, cg, 1)
	a = m.M
	if ch == 0 {
		goto Y
	}
X:
	Fn95(m, l0)
	a = m.M
Y:
	y = 0
	ci = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ci != 0 {
		e = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != cj {
		goto u
	}
	ck = Fn64(m, l0)
	a = m.M
	if -1 < ck {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
v:
	e = 0
b:
	aZ = l0 + 88
	cw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cw + -1
	if e == 0 {
		goto t
	}
	P = 0
	a0 = 1
	p = K
	a1 = e
	Q = P
	R = P
	q = a0
	S = P
	T = a0
aa:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cx == 0 {
		goto w
	}
	a2 = 0
	cy = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*int32)(unsafe.Add(a, uint32(cy+88)))
	if a3 == a2 {
		a4 = a2
		goto ab
	}
	cz = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	a4 = cz
ab:
	if a4 == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, p)
	a = m.M
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = X
	cY = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(c) < 1073741825 {
		goto ac
	}
	cZ = Fn4137(m)
	a = m.M
	d = 0
g:
	if d == 0 {
		goto ad
	}
	if c < 1 {
		goto x
	}
	bm = c & 3
	if uint32(c) < 4 {
		br = 0
		goto ae
	}
	bn = 0
	g = bn
	bo = bn
af:
	C = 4
	D = d + C
	c2 = *(*int32)(unsafe.Add(a, uint32(D)))
	E = h + g
	c3 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c2+g))) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(D)))
	c5 = *(*int32)(unsafe.Add(a, uint32(E+C)))
	*(*int32)(unsafe.Add(a, uint32(c4+g+C))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(D)))
	bp = 8
	c7 = *(*int32)(unsafe.Add(a, uint32(E+bp)))
	*(*int32)(unsafe.Add(a, uint32(c6+g+bp))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(D)))
	bq = 12
	c9 = *(*int32)(unsafe.Add(a, uint32(E+bq)))
	*(*int32)(unsafe.Add(a, uint32(c8+g+bq))) = c9
	aa = bo + C
	if c&2147483644 != aa {
		g = g + 16
		bo = aa
		goto af
	}
	if bm == 0 {
		goto x
	}
	br = aa
ae:
	F = br << 2
	bs = bm
ag:
	bt = 4
	da = *(*int32)(unsafe.Add(a, uint32(d+bt)))
	db = *(*int32)(unsafe.Add(a, uint32(h+F)))
	*(*int32)(unsafe.Add(a, uint32(da+F))) = db
	bu = bs + -1
	if bu != 0 {
		F = F + bt
		bs = bu
		goto ag
	}
x:
	Fn2365(m, h)
	a = m.M
	G = l0 + 88
	dc = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dc + -1
	if d != 0 {
		goto ah
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ab = Fn3603(m, 1, dd)
	a = m.M
	if ab != 0 {
		goto ai
	}
	s = 0
h:
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dr + -1
	if s == 0 {
		goto n
	}
	bC = 12
	bD = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ds = *(*int32)(unsafe.Add(a, uint32(l0+bC)))
	if bD != ds {
		af = bD
		goto aj
	}
	dt = Fn64(m, l0)
	a = m.M
	if dt < 0 {
		goto ak
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = du
aj:
	dv = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+af<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx != bC {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = af + 1
y:
	dy = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dy != 0 {
		goto n
	}
	ah = s
	goto e
t:
	c = 0
	h = K
	X = b7
	goto f
U:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aR = 0
	goto W
u:
	cm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(cm+z<<2)))
	aV = 16
	cn = *(*int32)(unsafe.Add(a, uint32(aU+aV)))
	co = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	cp = Fn70(m, l0, aV)
	a = m.M
	if cp == 0 {
		goto z
	}
	aW = Fn210(m, l0)
	a = m.M
	if aW == 0 {
		goto z
	}
	N = Fn76(m, l0)
	a = m.M
	if N == 0 {
		e = y
		goto b
	}
	aX = 20
	cq = *(*int32)(unsafe.Add(a, uint32(N+aX)))
	cr = *(*int32)(unsafe.Add(a, uint32(N+24)))
	cs = *(*int32)(unsafe.Add(a, uint32(l0+aX)))
	O = Fn3509(m, aW, 1, co, cn, cq, cr, cs)
	a = m.M
	if O == 0 {
		goto al
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ct == 0 {
		e = O
		goto b
	}
al:
	cu = Fn4117(m)
	a = m.M
	if cu == 0 {
		e = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto v
Z:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cl != 0 {
		e = y
		goto b
	}
	goto u
z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	cv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cv != 0 {
		e = y
		goto b
	}
	aY = Fn171(m, l0)
	a = m.M
	if aY != 0 {
		e = aY
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	goto v
w:
	if q+-1 == T {
		goto am
	}
	r = p
	a6 = T
an:
	*(*int32)(unsafe.Add(a, uint32(r+S))) = a1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0+a8)))
	if a9 != cC {
		U = a9
		goto ao
	}
	cD = Fn64(m, l0)
	a = m.M
	if cD < 0 {
		goto ap
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = cE
ao:
	cF = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(cF+U<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cG != a8 {
		bb = 0
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = U + 1
	bb = ba
aq:
	bc = bb
ar:
	if bc == 0 {
		c = q
		h = r
		X = a7
		goto f
	}
	bd = 1
	be = l0 + 88
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bf + bd
	if bf == 4000 {
		goto as
	}
	cH = Fn4805(m)
	a = m.M
	cI = Fn3721(m, cH, 1)
	a = m.M
	if cI == 0 {
		goto at
	}
as:
	Fn95(m, l0)
	a = m.M
at:
	A = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cJ != 0 {
		f = A
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B != cK {
		goto A
	}
	cL = Fn64(m, l0)
	a = m.M
	if -1 < cL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
B:
	f = 0
c:
	bl = l0 + 88
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = cX + -1
	if f == 0 {
		c = q
		h = r
		X = a7
		goto f
	}
	p = r
	a1 = f
	Q = Q + 2
	R = R + 8
	q = q + bd
	S = S + 4
	T = a6
	goto aa
am:
	a5 = Fn2364(m, p, R)
	a = m.M
	if a5 != 0 {
		r = a5
		a6 = Q
		goto an
	}
	Fn2365(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cA = *(*int32)(unsafe.Add(a, _consts[0]))
	cB = Fn1132(m, cA)
	a = m.M
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bc = 0
	goto ar
A:
	cN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(cN+B<<2)))
	bh = 16
	cO = *(*int32)(unsafe.Add(a, uint32(bg+bh)))
	cP = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	cQ = Fn70(m, l0, bh)
	a = m.M
	if cQ == 0 {
		goto C
	}
	bi = Fn210(m, l0)
	a = m.M
	if bi == 0 {
		goto C
	}
	V = Fn76(m, l0)
	a = m.M
	if V == 0 {
		f = A
		goto c
	}
	bj = 20
	cR = *(*int32)(unsafe.Add(a, uint32(V+bj)))
	cS = *(*int32)(unsafe.Add(a, uint32(V+24)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0+bj)))
	W = Fn3509(m, bi, 1, cP, cO, cR, cS, cT)
	a = m.M
	if W == 0 {
		goto av
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cU == 0 {
		f = W
		goto c
	}
av:
	cV = Fn4117(m)
	a = m.M
	if cV == 0 {
		f = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto B
au:
	cM = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cM != 0 {
		f = A
		goto c
	}
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	cW = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cW != 0 {
		f = A
		goto c
	}
	bk = Fn171(m, l0)
	a = m.M
	if bk != 0 {
		f = bk
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	goto B
ad:
	Fn2365(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = Fn1132(m, dz)
	a = m.M
	goto d
ac:
	if c != 0 {
		goto aw
	}
	Y = 0
ax:
	if !(uint32(Y) < 4294967284) {
		c0 = Fn4137(m)
		a = m.M
		d = 0
		goto g
	}
	Z = Y + 12
	i = Fn4698(m, cY, Z)
	a = m.M
	if i != 0 {
		goto ay
	}
	c1 = Fn4137(m)
	a = m.M
	d = 0
	goto g
aw:
	Y = c<<2 + -4
	goto ax
ay:
	if Z == 0 {
		goto az
	}
	base.MemoryFill(m, i, int32(0), Z)
az:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	d = i
	goto g
ah:
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = Fn3603(m, df+1, dg)
	a = m.M
	if j != 0 {
		goto aA
	}
	s = 0
	goto h
ai:
	de = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	*(*int32)(unsafe.Add(a, uint32(de))) = b
	s = ab
	goto h
aA:
	dh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = b
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac < 2 {
		goto D
	}
	if ac == 2 {
		bz = 1
		goto aB
	}
	bv = ac + -1
	k = 4
	ad = 0
aC:
	ae = 4
	bw = j + ae
	di = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = d + ae
	dj = *(*int32)(unsafe.Add(a, uint32(bx)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(di+k))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bw)))
	dm = *(*int32)(unsafe.Add(a, uint32(bx)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+k)))
	*(*int32)(unsafe.Add(a, uint32(dl+k+ae))) = dn
	by = ad + 2
	if bv&-2 != by {
		k = k + 8
		ad = by
		goto aC
	}
	if bv&1 == 0 {
		goto D
	}
	bz = ad + 3
aB:
	bA = 4
	do = *(*int32)(unsafe.Add(a, uint32(j+bA)))
	bB = bz << 2
	dp = *(*int32)(unsafe.Add(a, uint32(d+bA)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+bB+-4)))
	*(*int32)(unsafe.Add(a, uint32(do+bB))) = dq
D:
	s = j
	goto h
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto y
}
func Fn268(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, i, q, W, X, a4, Y, Z, aa, ab, a5, a6, ac, ad, a7 int32
	var j, r, ae, af, a8, ag, ah, ai, aj, a9, ba, bb, y, ak, z, k int32
	var s, al, am, bc, an, ao, ap, aq, bd, be, bf, A, bg, bh, bi, ar int32
	var as, bj, bk, bl, B, bm, at, bn, au, av, aw, C, ax, l, ay, D int32
	var E, n, F, G, bo, az, bp, aA, bq, aB, aC, br, bs, o, aD, aE int32
	var aF, aG, bt, bu, bv, H, bw, aH, bx, aI, aJ, aK, b, e, I, by int32
	var bz, J, bA, K, f, bB, c, aL, aM, d, aN, t, u, bC, v, bD int32
	var bE, bF, bG, aO, bH, bI, aP, bJ, L, aQ, w, aR, aS, bK, bL, aT int32
	var x, bM, bN, N, bO, bP, bQ, g, bR, O, aU, h, P, Q, aV, bS int32
	var aW, bT, bU, bV, bW, bX, aX, aY, aZ, bY, a0, bZ, b0, p, b1, a1 int32
	var a2, b2, b3, b4, R, b5, b6, b7, b8, b9, ca, cb, S, T, a3, cc int32
	_, _, _, _, _, _ = bh, bs, bz, bA, bB, ca
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		T = 0
		goto b
	}
	ac = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ad == 4000 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, a5, 16915269)
	a = m.M
	goto g
s:
	q = m.G0
	W = *(*int32)(unsafe.Add(a, uint32(i+788)))
	X = 8192
	if uint32(W+X) < uint32(q) {
		ab = 0
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if a4 != 0 {
		Z = 1
		aa = W
		goto v
	}
	Fn3722(m, i)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Z = base.B2i32(uint32(q) <= uint32(Y+X))
	aa = Y
v:
	ab = Z & base.B2i32(uint32(aa+-16384) <= uint32(q))
u:
	m.G0 = q
	if ab == 0 {
		goto g
	}
	goto f
b:
	a3 = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cc + -1
	return T
i:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	S = bb
j:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = S + -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a7
	T = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, a9, 16915269)
	a = m.M
	goto i
t:
	r = m.G0
	ae = *(*int32)(unsafe.Add(a, uint32(j+788)))
	af = 8192
	if uint32(ae+af) < uint32(r) {
		aj = 0
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if a8 != 0 {
		ah = 1
		ai = ae
		goto y
	}
	Fn3722(m, j)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ah = base.B2i32(uint32(r) <= uint32(ag+af))
	ai = ag
y:
	aj = ah & base.B2i32(uint32(ai+-16384) <= uint32(r))
x:
	m.G0 = r
	if aj == 0 {
		goto i
	}
	goto h
w:
	y = Fn261(m, l0)
	a = m.M
	ak = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	if y == 0 {
		S = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = z + 1
	if z == 4000 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto z
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2362(m, 4)
	a = m.M
	if A != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = Fn1132(m, bg)
	a = m.M
a:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	S = cb + -1
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bd, 16915269)
	a = m.M
	goto m
z:
	s = m.G0
	al = *(*int32)(unsafe.Add(a, uint32(k+788)))
	am = 8192
	if uint32(al+am) < uint32(s) {
		aq = 0
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bc != 0 {
		ao = 1
		ap = al
		goto C
	}
	Fn3722(m, k)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ao = base.B2i32(uint32(s) <= uint32(an+am))
	ap = an
C:
	aq = ao & base.B2i32(uint32(ap+-16384) <= uint32(s))
B:
	m.G0 = s
	if aq == 0 {
		goto m
	}
	goto l
A:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		goto a
	}
	ar = 12
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	if as != bj {
		B = as
		goto D
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bl
D:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(bm+B<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(at)))
	if bn != ar {
		au = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	au = at
F:
	av = au
G:
	if av == 0 {
		goto n
	}
	aw = Fn261(m, l0)
	a = m.M
	if aw == 0 {
		goto n
	}
	C = 0
	ax = 1
	l = A
	ay = aw
	D = C
	E = C
	n = ax
	F = C
	G = ax
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo == 0 {
		goto o
	}
	az = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if aA == az {
		aB = az
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bq
I:
	if aB == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, l)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto J
	}
	bz = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto K
	}
	if b < 1 {
		goto p
	}
	aL = b & 3
	if uint32(b) < 4 {
		aQ = 0
		goto L
	}
	aM = 0
	d = aM
	aN = aM
M:
	t = 4
	u = c + t
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	v = e + d
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bC+d))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bE+d+t))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = 8
	bH = *(*int32)(unsafe.Add(a, uint32(v+aO)))
	*(*int32)(unsafe.Add(a, uint32(bG+d+aO))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = 12
	bJ = *(*int32)(unsafe.Add(a, uint32(v+aP)))
	*(*int32)(unsafe.Add(a, uint32(bI+d+aP))) = bJ
	L = aN + t
	if b&2147483644 != L {
		d = d + 16
		aN = L
		goto M
	}
	if aL == 0 {
		goto p
	}
	aQ = L
L:
	w = aQ << 2
	aR = aL
N:
	aS = 4
	bK = *(*int32)(unsafe.Add(a, uint32(c+aS)))
	bL = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(bK+w))) = bL
	aT = aR + -1
	if aT != 0 {
		w = w + aS
		aR = aT
		goto N
	}
p:
	Fn2365(m, e)
	a = m.M
	x = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + -1
	if c != 0 {
		goto O
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3603(m, 1, bN)
	a = m.M
	if N != 0 {
		goto P
	}
	p = 0
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b1 + -1
	if p == 0 {
		goto k
	}
	a1 = 12
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+a1)))
	if a2 != b2 {
		R = a2
		goto Q
	}
	b3 = Fn64(m, l0)
	a = m.M
	if b3 < 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = b4
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+R<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != a1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 != 0 {
		goto k
	}
	T = p
	goto b
n:
	b = 0
	e = A
	I = bf
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = 0
	goto G
o:
	if n+-1 == G {
		goto S
	}
	o = l
	aD = G
T:
	*(*int32)(unsafe.Add(a, uint32(o+F))) = ay
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aF = 12
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	if aG != bt {
		H = aG
		goto U
	}
	bu = Fn64(m, l0)
	a = m.M
	if bu < 0 {
		goto V
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = bv
U:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(bw+H<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bx != aF {
		aI = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aI = aH
W:
	aJ = aI
X:
	if aJ == 0 {
		b = n
		e = o
		I = aE
		goto c
	}
	aK = Fn261(m, l0)
	a = m.M
	if aK == 0 {
		b = n
		e = o
		I = aE
		goto c
	}
	l = o
	ay = aK
	D = D + 2
	E = E + 8
	n = n + 1
	F = F + 4
	G = aD
	goto H
S:
	aC = Fn2364(m, l, E)
	a = m.M
	if aC != 0 {
		o = aC
		aD = D
		goto T
	}
	Fn2365(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = Fn1132(m, br)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aJ = 0
	goto X
K:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = Fn1132(m, b9)
	a = m.M
	goto a
J:
	if b != 0 {
		goto Y
	}
	J = 0
Z:
	if !(uint32(J) < 4294967284) {
		bA = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	K = J + 12
	f = Fn4698(m, by, K)
	a = m.M
	if f != 0 {
		goto aa
	}
	bB = Fn4137(m)
	a = m.M
	c = 0
	goto d
Y:
	J = b<<2 + -4
	goto Z
aa:
	if K == 0 {
		goto ab
	}
	base.MemoryFill(m, f, int32(0), K)
ab:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
O:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bP+1, bQ)
	a = m.M
	if g != 0 {
		goto ac
	}
	p = 0
	goto e
P:
	bO = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = y
	p = N
	goto e
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = y
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O < 2 {
		goto r
	}
	if O == 2 {
		aY = 1
		goto ad
	}
	aU = O + -1
	h = 4
	P = 0
ae:
	Q = 4
	aV = g + Q
	bS = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = c + Q
	bT = *(*int32)(unsafe.Add(a, uint32(aW)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bS+h))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(aV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+h)))
	*(*int32)(unsafe.Add(a, uint32(bV+h+Q))) = bX
	aX = P + 2
	if aU&-2 != aX {
		h = h + 8
		P = aX
		goto ae
	}
	if aU&1 == 0 {
		goto r
	}
	aY = P + 3
ad:
	aZ = 4
	bY = *(*int32)(unsafe.Add(a, uint32(g+aZ)))
	a0 = aY << 2
	bZ = *(*int32)(unsafe.Add(a, uint32(c+aZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+a0+-4)))
	*(*int32)(unsafe.Add(a, uint32(bY+a0))) = b0
r:
	p = g
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
}
func Fn307(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, ad, j, w, ae, af, bL, ag, ah, ai, aj, bM, bN, ak, al, bO int32
	var k, x, am, an, bP, ao, ap, aq, ar, bQ, bR, bS, as, at, bT, bU int32
	var au, bV, av, bW, aw, ax, bX, bY, bZ, ay, b0, l, b1, az, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, aA, ca, cb, E, aB, cc, aC, e, aD, cd int32
	var aE, F, n, y, aF, aG, ce, aH, aI, aJ, aK, cf, cg, ch, G, ci int32
	var cj, ck, aL, aM, cl, cm, cn, H, co, aN, cp, aO, aP, aQ, aR, cq int32
	var cr, aS, cs, aT, ct, aU, aV, cu, cv, cw, aW, cx, o, cy, aX, cz int32
	var cA, cB, cC, cD, cE, cF, cG, aY, cH, cI, I, aZ, cJ, a0, p, a1 int32
	var cK, J, a2, q, a3, K, L, r, N, O, cL, a4, cM, a5, cN, a6 int32
	var a7, cO, cP, s, a8, a9, ba, bb, cQ, cR, cS, P, cT, bc, cU, bd int32
	var be, bf, bg, bh, cV, cW, bi, cX, bj, cY, bk, bl, cZ, c0, c1, bm int32
	var c2, t, c3, bn, c4, c5, c6, c7, c8, c9, da, db, bo, dc, dd, Q int32
	var bp, de, bq, u, br, df, b, f, R, dg, dh, S, di, T, g, dj int32
	var c, bs, bt, d, bu, z, A, dk, B, dl, dm, dn, do, bv, dp, dq int32
	var bw, dr, U, bx, C, by, bz, ds, dt, bA, D, du, dv, V, dw, dx int32
	var dy, h, dz, W, bB, i, X, Y, bC, dA, bD, dB, dC, dD, dE, dF int32
	var bE, bF, bG, dG, bH, dH, dI, v, dJ, bI, bJ, dK, dL, dM, Z, dN int32
	var dO, dP, dQ, dR, dS, dT, aa, ab, bK, dU int32
	_, _, _, _, _, _ = cj, cP, dh, di, dj, dS
	ac = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	if ad == 4000 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto H
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bN != 0 {
		ab = 0
		goto b
	}
	ak = l0 + 88
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if al == 4000 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto I
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bM, 16915269)
	a = m.M
	goto m
H:
	w = m.G0
	ae = *(*int32)(unsafe.Add(a, uint32(j+788)))
	af = 8192
	if uint32(ae+af) < uint32(w) {
		aj = 0
		goto J
	}
	bL = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if bL != 0 {
		ah = 1
		ai = ae
		goto K
	}
	Fn3722(m, j)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ah = base.B2i32(uint32(w) <= uint32(ag+af))
	ai = ag
K:
	aj = ah & base.B2i32(uint32(ai+-16384) <= uint32(w))
J:
	m.G0 = w
	if aj == 0 {
		goto m
	}
	goto l
b:
	bK = l0 + 88
	dU = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = dU + -1
	return ab
o:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aa = bS
p:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aa + -1
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bO
	ab = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bQ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bQ, 16915269)
	a = m.M
	goto o
I:
	x = m.G0
	am = *(*int32)(unsafe.Add(a, uint32(k+788)))
	an = 8192
	if uint32(am+an) < uint32(x) {
		ar = 0
		goto M
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bP != 0 {
		ap = 1
		aq = am
		goto N
	}
	Fn3722(m, k)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ap = base.B2i32(uint32(x) <= uint32(ao+an))
	aq = ao
N:
	ar = ap & base.B2i32(uint32(aq+-16384) <= uint32(x))
M:
	m.G0 = x
	if ar == 0 {
		goto o
	}
	goto n
L:
	as = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 1
	if at == 4000 {
		goto O
	}
	bT = Fn4805(m)
	a = m.M
	bU = Fn3721(m, bT, 1)
	a = m.M
	if bU == 0 {
		goto P
	}
O:
	Fn95(m, l0)
	a = m.M
P:
	au = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bV != 0 {
		e = au
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if bW == 0 {
		goto r
	}
	aw = l0 + 88
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax + 1
	if ax == 4000 {
		goto Q
	}
	bX = Fn4805(m)
	a = m.M
	bY = Fn3721(m, bX, 1)
	a = m.M
	if bY == 0 {
		goto R
	}
Q:
	Fn95(m, l0)
	a = m.M
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bZ != 0 {
		goto s
	}
	ay = l0 + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	l = Fn70(m, l0, 35)
	a = m.M
	if l == 0 {
		goto t
	}
	b1 = Fn210(m, l0)
	a = m.M
	if b1 == 0 {
		goto t
	}
	az = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[2]))
	b3 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l+16)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l+24)))
	Fn198(m, l0, b2, b3, b4, b5, b6, 16916553, az)
	a = m.M
	b7 = Fn4117(m)
	a = m.M
	if b7 == az {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
s:
	aB = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = cc + -1
	aC = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = av
	e = aC
c:
	aD = l0 + 88
	cd = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = cd + -1
	aE = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	if e == 0 {
		aa = F
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = F + 1
	if F == 4000 {
		goto u
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n != 0 {
		goto T
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	E = Fn255(m, l0)
	a = m.M
	if E != 0 {
		e = E
		goto c
	}
	aC = E
	goto S
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = av
	aA = l0 + 88
	ca = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ca + -1
	cb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cb != 0 {
		e = au
		goto c
	}
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(ay))) = b0
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if b8 == 0 {
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b9 != 0 {
		goto s
	}
	Fn257(m, l0)
	a = m.M
	goto d
v:
	cg = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = Fn2362(m, 4)
	a = m.M
	if G != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = Fn1132(m, ci)
	a = m.M
a:
	dT = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aa = dT + -1
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cf = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, cf, 16915269)
	a = m.M
	goto v
T:
	y = m.G0
	aF = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aG = 8192
	if uint32(aF+aG) < uint32(y) {
		aK = 0
		goto V
	}
	ce = *(*int32)(unsafe.Add(a, uint32(n+792)))
	if ce != 0 {
		aI = 1
		aJ = aF
		goto W
	}
	Fn3722(m, n)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(n+788)))
	aI = base.B2i32(uint32(y) <= uint32(aH+aG))
	aJ = aH
W:
	aK = aI & base.B2i32(uint32(aJ+-16384) <= uint32(y))
V:
	m.G0 = y
	if aK == 0 {
		goto v
	}
	goto u
U:
	ck = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ck != 0 {
		goto a
	}
	aL = 12
	aM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cl = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	if aM != cl {
		H = aM
		goto X
	}
	cm = Fn64(m, l0)
	a = m.M
	if cm < 0 {
		goto Y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = cn
X:
	co = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(co+H<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cp != aL {
		aO = 0
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aO = aN
Z:
	aP = aO
aa:
	if aP == 0 {
		goto w
	}
	aQ = l0 + 88
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR + 1
	if aR == 4000 {
		goto ab
	}
	cq = Fn4805(m)
	a = m.M
	cr = Fn3721(m, cq, 1)
	a = m.M
	if cr == 0 {
		goto ac
	}
ab:
	Fn95(m, l0)
	a = m.M
ac:
	aS = 0
	cs = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cs != 0 {
		p = aS
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ct == 0 {
		goto x
	}
	aU = l0 + 88
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + 1
	if aV == 4000 {
		goto ad
	}
	cu = Fn4805(m)
	a = m.M
	cv = Fn3721(m, cu, 1)
	a = m.M
	if cv == 0 {
		goto ae
	}
ad:
	Fn95(m, l0)
	a = m.M
ae:
	cw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cw != 0 {
		goto y
	}
	aW = l0 + 8
	cx = *(*int32)(unsafe.Add(a, uint32(aW)))
	o = Fn70(m, l0, 35)
	a = m.M
	if o == 0 {
		goto z
	}
	cy = Fn210(m, l0)
	a = m.M
	if cy == 0 {
		goto z
	}
	aX = 0
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	cA = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(o+16)))
	cC = *(*int32)(unsafe.Add(a, uint32(o+20)))
	cD = *(*int32)(unsafe.Add(a, uint32(o+24)))
	Fn198(m, l0, cz, cA, cB, cC, cD, 16916553, aX)
	a = m.M
	cE = Fn4117(m)
	a = m.M
	if cE == aX {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
y:
	aZ = l0 + 88
	cJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cJ + -1
	a0 = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aT
	p = a0
e:
	a1 = l0 + 88
	cK = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = cK + -1
	if p == 0 {
		goto w
	}
	J = 0
	a2 = 1
	q = G
	a3 = p
	K = J
	L = J
	r = a2
	N = J
	O = a2
ag:
	cL = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cL == 0 {
		goto A
	}
	a4 = 0
	cM = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(cM+88)))
	if a5 == a4 {
		a6 = a4
		goto ah
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = cN
ah:
	if a6 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, q)
	a = m.M
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R
	dg = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto ai
	}
	dh = Fn4137(m)
	a = m.M
	c = 0
h:
	if c == 0 {
		goto aj
	}
	if b < 1 {
		goto B
	}
	bs = b & 3
	if uint32(b) < 4 {
		bx = 0
		goto ak
	}
	bt = 0
	d = bt
	bu = bt
al:
	z = 4
	A = c + z
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	B = f + d
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(dk+d))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	dn = *(*int32)(unsafe.Add(a, uint32(B+z)))
	*(*int32)(unsafe.Add(a, uint32(dm+d+z))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	bv = 8
	dp = *(*int32)(unsafe.Add(a, uint32(B+bv)))
	*(*int32)(unsafe.Add(a, uint32(do+d+bv))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = 12
	dr = *(*int32)(unsafe.Add(a, uint32(B+bw)))
	*(*int32)(unsafe.Add(a, uint32(dq+d+bw))) = dr
	U = bu + z
	if b&2147483644 != U {
		d = d + 16
		bu = U
		goto al
	}
	if bs == 0 {
		goto B
	}
	bx = U
ak:
	C = bx << 2
	by = bs
am:
	bz = 4
	ds = *(*int32)(unsafe.Add(a, uint32(c+bz)))
	dt = *(*int32)(unsafe.Add(a, uint32(f+C)))
	*(*int32)(unsafe.Add(a, uint32(ds+C))) = dt
	bA = by + -1
	if bA != 0 {
		C = C + bz
		by = bA
		goto am
	}
B:
	Fn2365(m, f)
	a = m.M
	D = l0 + 88
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = du + -1
	if c != 0 {
		goto an
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	V = Fn3603(m, 1, dv)
	a = m.M
	if V != 0 {
		goto ao
	}
	v = 0
i:
	dJ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ + -1
	if v == 0 {
		goto q
	}
	bI = 12
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	dK = *(*int32)(unsafe.Add(a, uint32(l0+bI)))
	if bJ != dK {
		Z = bJ
		goto ap
	}
	dL = Fn64(m, l0)
	a = m.M
	if dL < 0 {
		goto aq
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = dM
ap:
	dN = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+Z<<2)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dP != bI {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = Z + 1
C:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dQ != 0 {
		goto q
	}
	ab = v
	goto b
w:
	b = 0
	f = G
	R = ch
	goto g
Y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aP = 0
	goto aa
x:
	I = Fn255(m, l0)
	a = m.M
	if I != 0 {
		p = I
		goto e
	}
	a0 = I
	goto af
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aT
	aY = l0 + 88
	cH = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cH + -1
	cI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cI != 0 {
		p = aS
		goto e
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(aW))) = cx
	cF = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cF == 0 {
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cG != 0 {
		goto y
	}
	Fn257(m, l0)
	a = m.M
	goto f
A:
	if r+-1 == O {
		goto ar
	}
	s = q
	a8 = O
as:
	*(*int32)(unsafe.Add(a, uint32(s+N))) = a3
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ba = 12
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0+ba)))
	if bb != cQ {
		P = bb
		goto at
	}
	cR = Fn64(m, l0)
	a = m.M
	if cR < 0 {
		goto au
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = cS
at:
	cT = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(cT+P<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if cU != ba {
		bd = 0
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P + 1
	bd = bc
av:
	be = bd
aw:
	if be == 0 {
		b = r
		f = s
		R = a9
		goto g
	}
	bf = 1
	bg = l0 + 88
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh + bf
	if bh == 4000 {
		goto ax
	}
	cV = Fn4805(m)
	a = m.M
	cW = Fn3721(m, cV, 1)
	a = m.M
	if cW == 0 {
		goto ay
	}
ax:
	Fn95(m, l0)
	a = m.M
ay:
	bi = 0
	cX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cX != 0 {
		u = bi
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cY = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cY == 0 {
		goto D
	}
	bk = l0 + 88
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl + 1
	if bl == 4000 {
		goto az
	}
	cZ = Fn4805(m)
	a = m.M
	c0 = Fn3721(m, cZ, 1)
	a = m.M
	if c0 == 0 {
		goto aA
	}
az:
	Fn95(m, l0)
	a = m.M
aA:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c1 != 0 {
		goto E
	}
	bm = l0 + 8
	c2 = *(*int32)(unsafe.Add(a, uint32(bm)))
	t = Fn70(m, l0, 35)
	a = m.M
	if t == 0 {
		goto F
	}
	c3 = Fn210(m, l0)
	a = m.M
	if c3 == 0 {
		goto F
	}
	bn = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[2]))
	c5 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	c6 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	c7 = *(*int32)(unsafe.Add(a, uint32(t+20)))
	c8 = *(*int32)(unsafe.Add(a, uint32(t+24)))
	Fn198(m, l0, c4, c5, c6, c7, c8, 16916553, bn)
	a = m.M
	c9 = Fn4117(m)
	a = m.M
	if c9 == bn {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
E:
	bp = l0 + 88
	de = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = de + -1
	bq = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bj
	u = bq
j:
	br = l0 + 88
	df = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = df + -1
	if u == 0 {
		b = r
		f = s
		R = a9
		goto g
	}
	q = s
	a3 = u
	K = K + 2
	L = L + 8
	r = r + bf
	N = N + 4
	O = a8
	goto ag
ar:
	a7 = Fn2364(m, q, L)
	a = m.M
	if a7 != 0 {
		s = a7
		a8 = K
		goto as
	}
	Fn2365(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	cO = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = Fn1132(m, cO)
	a = m.M
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	be = 0
	goto aw
D:
	Q = Fn255(m, l0)
	a = m.M
	if Q != 0 {
		u = Q
		goto j
	}
	bq = Q
	goto aB
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = bj
	bo = l0 + 88
	dc = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = dc + -1
	dd = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if dd != 0 {
		u = bi
		goto j
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(bm))) = c2
	da = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if da == 0 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if db != 0 {
		goto E
	}
	Fn257(m, l0)
	a = m.M
	goto k
aj:
	Fn2365(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	dR = *(*int32)(unsafe.Add(a, _consts[0]))
	dS = Fn1132(m, dR)
	a = m.M
	goto a
ai:
	if b != 0 {
		goto aC
	}
	S = 0
aD:
	if !(uint32(S) < 4294967284) {
		di = Fn4137(m)
		a = m.M
		c = 0
		goto h
	}
	T = S + 12
	g = Fn4698(m, dg, T)
	a = m.M
	if g != 0 {
		goto aE
	}
	dj = Fn4137(m)
	a = m.M
	c = 0
	goto h
aC:
	S = b<<2 + -4
	goto aD
aE:
	if T == 0 {
		goto aF
	}
	base.MemoryFill(m, g, int32(0), T)
aF:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	c = g
	goto h
an:
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn3603(m, dx+1, dy)
	a = m.M
	if h != 0 {
		goto aG
	}
	v = 0
	goto i
ao:
	dw = *(*int32)(unsafe.Add(a, uint32(V+4)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = e
	v = V
	goto i
aG:
	dz = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = e
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W < 2 {
		goto G
	}
	if W == 2 {
		bF = 1
		goto aH
	}
	bB = W + -1
	i = 4
	X = 0
aI:
	Y = 4
	bC = h + Y
	dA = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = c + Y
	dB = *(*int32)(unsafe.Add(a, uint32(bD)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB+i+-4)))
	*(*int32)(unsafe.Add(a, uint32(dA+i))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(bC)))
	dE = *(*int32)(unsafe.Add(a, uint32(bD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+i)))
	*(*int32)(unsafe.Add(a, uint32(dD+i+Y))) = dF
	bE = X + 2
	if bB&-2 != bE {
		i = i + 8
		X = bE
		goto aI
	}
	if bB&1 == 0 {
		goto G
	}
	bF = X + 3
aH:
	bG = 4
	dG = *(*int32)(unsafe.Add(a, uint32(h+bG)))
	bH = bF << 2
	dH = *(*int32)(unsafe.Add(a, uint32(c+bG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH+bH+-4)))
	*(*int32)(unsafe.Add(a, uint32(dG+bH))) = dI
G:
	v = h
	goto i
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto C
}
func Fn348(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, i, q, W, X, a4, Y, Z, aa, ab, a5, a6, ac, ad, a7 int32
	var j, r, ae, af, a8, ag, ah, ai, aj, a9, ba, bb, y, ak, z, k int32
	var s, al, am, bc, an, ao, ap, aq, bd, be, bf, A, bg, bh, bi, ar int32
	var as, bj, bk, bl, B, bm, at, bn, au, av, aw, C, ax, l, ay, D int32
	var E, n, F, G, bo, az, bp, aA, bq, aB, aC, br, bs, o, aD, aE int32
	var aF, aG, bt, bu, bv, H, bw, aH, bx, aI, aJ, aK, b, e, I, by int32
	var bz, J, bA, K, f, bB, c, aL, aM, d, aN, t, u, bC, v, bD int32
	var bE, bF, bG, aO, bH, bI, aP, bJ, L, aQ, w, aR, aS, bK, bL, aT int32
	var x, bM, bN, N, bO, bP, bQ, g, bR, O, aU, h, P, Q, aV, bS int32
	var aW, bT, bU, bV, bW, bX, aX, aY, aZ, bY, a0, bZ, b0, p, b1, a1 int32
	var a2, b2, b3, b4, R, b5, b6, b7, b8, b9, ca, cb, S, T, a3, cc int32
	_, _, _, _, _, _ = bh, bs, bz, bA, bB, ca
	U = l0 + 88
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + 1
	if V == 4000 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a6 != 0 {
		T = 0
		goto b
	}
	ac = l0 + 88
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ad == 4000 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if j != 0 {
		goto t
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, a5, 16915269)
	a = m.M
	goto g
s:
	q = m.G0
	W = *(*int32)(unsafe.Add(a, uint32(i+788)))
	X = 8192
	if uint32(W+X) < uint32(q) {
		ab = 0
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if a4 != 0 {
		Z = 1
		aa = W
		goto v
	}
	Fn3722(m, i)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i+788)))
	Z = base.B2i32(uint32(q) <= uint32(Y+X))
	aa = Y
v:
	ab = Z & base.B2i32(uint32(aa+-16384) <= uint32(q))
u:
	m.G0 = q
	if ab == 0 {
		goto g
	}
	goto f
b:
	a3 = l0 + 88
	cc = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cc + -1
	return T
i:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ba == 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	S = bb
j:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = S + -1
k:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = a7
	T = 0
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a9 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, a9, 16915269)
	a = m.M
	goto i
t:
	r = m.G0
	ae = *(*int32)(unsafe.Add(a, uint32(j+788)))
	af = 8192
	if uint32(ae+af) < uint32(r) {
		aj = 0
		goto x
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+792)))
	if a8 != 0 {
		ah = 1
		ai = ae
		goto y
	}
	Fn3722(m, j)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j+788)))
	ah = base.B2i32(uint32(r) <= uint32(ag+af))
	ai = ag
y:
	aj = ah & base.B2i32(uint32(ai+-16384) <= uint32(r))
x:
	m.G0 = r
	if aj == 0 {
		goto i
	}
	goto h
w:
	y = Fn369(m, l0)
	a = m.M
	ak = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(ak)))
	if y == 0 {
		S = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = z + 1
	if z == 4000 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if k != 0 {
		goto z
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn2362(m, 4)
	a = m.M
	if A != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	bh = Fn1132(m, bg)
	a = m.M
a:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	S = cb + -1
	goto j
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bd, 16915269)
	a = m.M
	goto m
z:
	s = m.G0
	al = *(*int32)(unsafe.Add(a, uint32(k+788)))
	am = 8192
	if uint32(al+am) < uint32(s) {
		aq = 0
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k+792)))
	if bc != 0 {
		ao = 1
		ap = al
		goto C
	}
	Fn3722(m, k)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(k+788)))
	ao = base.B2i32(uint32(s) <= uint32(an+am))
	ap = an
C:
	aq = ao & base.B2i32(uint32(ap+-16384) <= uint32(s))
B:
	m.G0 = s
	if aq == 0 {
		goto m
	}
	goto l
A:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bi != 0 {
		goto a
	}
	ar = 12
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	if as != bj {
		B = as
		goto D
	}
	bk = Fn64(m, l0)
	a = m.M
	if bk < 0 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = bl
D:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(bm+B<<2)))
	bn = *(*int32)(unsafe.Add(a, uint32(at)))
	if bn != ar {
		au = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B + 1
	au = at
F:
	av = au
G:
	if av == 0 {
		goto n
	}
	aw = Fn369(m, l0)
	a = m.M
	if aw == 0 {
		goto n
	}
	C = 0
	ax = 1
	l = A
	ay = aw
	D = C
	E = C
	n = ax
	F = C
	G = ax
H:
	bo = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bo == 0 {
		goto o
	}
	az = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(bp+88)))
	if aA == az {
		aB = az
		goto I
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bq
I:
	if aB == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Fn2365(m, l)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I
	by = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto J
	}
	bz = Fn4137(m)
	a = m.M
	c = 0
d:
	if c == 0 {
		goto K
	}
	if b < 1 {
		goto p
	}
	aL = b & 3
	if uint32(b) < 4 {
		aQ = 0
		goto L
	}
	aM = 0
	d = aM
	aN = aM
M:
	t = 4
	u = c + t
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	v = e + d
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(bC+d))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = *(*int32)(unsafe.Add(a, uint32(v+t)))
	*(*int32)(unsafe.Add(a, uint32(bE+d+t))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = 8
	bH = *(*int32)(unsafe.Add(a, uint32(v+aO)))
	*(*int32)(unsafe.Add(a, uint32(bG+d+aO))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	aP = 12
	bJ = *(*int32)(unsafe.Add(a, uint32(v+aP)))
	*(*int32)(unsafe.Add(a, uint32(bI+d+aP))) = bJ
	L = aN + t
	if b&2147483644 != L {
		d = d + 16
		aN = L
		goto M
	}
	if aL == 0 {
		goto p
	}
	aQ = L
L:
	w = aQ << 2
	aR = aL
N:
	aS = 4
	bK = *(*int32)(unsafe.Add(a, uint32(c+aS)))
	bL = *(*int32)(unsafe.Add(a, uint32(e+w)))
	*(*int32)(unsafe.Add(a, uint32(bK+w))) = bL
	aT = aR + -1
	if aT != 0 {
		w = w + aS
		aR = aT
		goto N
	}
p:
	Fn2365(m, e)
	a = m.M
	x = l0 + 88
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bM + -1
	if c != 0 {
		goto O
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = Fn3603(m, 1, bN)
	a = m.M
	if N != 0 {
		goto P
	}
	p = 0
e:
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b1 + -1
	if p == 0 {
		goto k
	}
	a1 = 12
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+a1)))
	if a2 != b2 {
		R = a2
		goto Q
	}
	b3 = Fn64(m, l0)
	a = m.M
	if b3 < 0 {
		goto R
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = b4
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+R<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != a1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = R + 1
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b8 != 0 {
		goto k
	}
	T = p
	goto b
n:
	b = 0
	e = A
	I = bf
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = 0
	goto G
o:
	if n+-1 == G {
		goto S
	}
	o = l
	aD = G
T:
	*(*int32)(unsafe.Add(a, uint32(o+F))) = ay
	aE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aF = 12
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bt = *(*int32)(unsafe.Add(a, uint32(l0+aF)))
	if aG != bt {
		H = aG
		goto U
	}
	bu = Fn64(m, l0)
	a = m.M
	if bu < 0 {
		goto V
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = bv
U:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(bw+H<<2)))
	bx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bx != aF {
		aI = 0
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	aI = aH
W:
	aJ = aI
X:
	if aJ == 0 {
		b = n
		e = o
		I = aE
		goto c
	}
	aK = Fn369(m, l0)
	a = m.M
	if aK == 0 {
		b = n
		e = o
		I = aE
		goto c
	}
	l = o
	ay = aK
	D = D + 2
	E = E + 8
	n = n + 1
	F = F + 4
	G = aD
	goto H
S:
	aC = Fn2364(m, l, E)
	a = m.M
	if aC != 0 {
		o = aC
		aD = D
		goto T
	}
	Fn2365(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	bs = Fn1132(m, br)
	a = m.M
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aJ = 0
	goto X
K:
	Fn2365(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = Fn1132(m, b9)
	a = m.M
	goto a
J:
	if b != 0 {
		goto Y
	}
	J = 0
Z:
	if !(uint32(J) < 4294967284) {
		bA = Fn4137(m)
		a = m.M
		c = 0
		goto d
	}
	K = J + 12
	f = Fn4698(m, by, K)
	a = m.M
	if f != 0 {
		goto aa
	}
	bB = Fn4137(m)
	a = m.M
	c = 0
	goto d
Y:
	J = b<<2 + -4
	goto Z
aa:
	if K == 0 {
		goto ab
	}
	base.MemoryFill(m, f, int32(0), K)
ab:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	c = f
	goto d
O:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = Fn3603(m, bP+1, bQ)
	a = m.M
	if g != 0 {
		goto ac
	}
	p = 0
	goto e
P:
	bO = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = y
	p = N
	goto e
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = y
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O < 2 {
		goto r
	}
	if O == 2 {
		aY = 1
		goto ad
	}
	aU = O + -1
	h = 4
	P = 0
ae:
	Q = 4
	aV = g + Q
	bS = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = c + Q
	bT = *(*int32)(unsafe.Add(a, uint32(aW)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(bS+h))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(aV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aW)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+h)))
	*(*int32)(unsafe.Add(a, uint32(bV+h+Q))) = bX
	aX = P + 2
	if aU&-2 != aX {
		h = h + 8
		P = aX
		goto ae
	}
	if aU&1 == 0 {
		goto r
	}
	aY = P + 3
ad:
	aZ = 4
	bY = *(*int32)(unsafe.Add(a, uint32(g+aZ)))
	a0 = aY << 2
	bZ = *(*int32)(unsafe.Add(a, uint32(c+aZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+a0+-4)))
	*(*int32)(unsafe.Add(a, uint32(bY+a0))) = b0
r:
	p = g
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto q
}
func Fn1176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, W, b, X, h, Y, i, x, Z, aa, ab, ac, ad, ae, y, af int32
	var z, A, ag, B, ah, n, ai, aj, o, ak, al, C, am, D, e, p int32
	var q, E, r, F, s, G, t, an, ao, ap, aq, ar, as, at, H, j int32
	var I, au, av, J, aw, ax, ay, az, aA, aB, aC, aD, K, L, f, aE int32
	var u, N, aF, c, v, O, aG, P, k, Q, R, g, S, T, w, U int32
	var aH, d int32
	var V int64
	_, _, _, _ = aq, ar, aw, aC
	l = 0
	W = m.G0
	b = W - 48
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	h = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	Y = m.G0
	i = Y - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b + 32
	x = 4
	Z = *(*int32)(unsafe.Add(a, uint32(l1+x)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&x != 0 {
		goto h
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ac, 16924329)
	a = m.M
	y = ab
i:
	m.G0 = i + 16
	if y == 0 {
		d = l
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if ag&32 != 0 {
		n = z
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if B == 0 {
		n = z
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B+12)))
	n = base.B2i32(ah != 0)
e:
	if n != 0 {
		goto j
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aj, 16935574)
	a = m.M
	d = ai
a:
	m.G0 = b + 48
	return d
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = Fn4230(m, l1, l1+16, ad, 16963672, i+12, 0)
	a = m.M
	y = ae
	goto i
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(o+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&6 != 0 {
		D = o
		e = 0
		goto f
	}
	C = Fn2153(m, o)
	a = m.M
	if C != 0 {
		goto k
	}
	d = 0
	goto a
f:
	p = Fn570(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	if p == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if q == 0 {
		goto l
	}
	if q < 1 {
		goto m
	}
	E = 0
	r = 16
	F = E
	s = E
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t = *(*int32)(unsafe.Add(a, uint32(G+r)))
	if t == 0 {
		k = G
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(t+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&64 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	ap = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = Fn4103(m, ap, 16878352, b)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P == 0 {
		goto d
	}
	k = P
o:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	g = 0
	if e == g {
		d = g
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		d = g
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		d = g
		goto a
	}
	Fn2144(m, e)
	a = m.M
	d = g
	goto a
k:
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	D = am
	e = C
	goto f
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = w
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c+44))) = e
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aH
	d = c
	goto a
l:
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aG, 16935019)
	a = m.M
	goto b
c:
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	if f != 0 {
		goto r
	}
	u = aE
s:
	N = 0
	aF = *(*int32)(unsafe.Add(a, uint32(u+152)))
	c = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, u, N)
	a = m.M
	if c == N {
		goto b
	}
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c+16))) = V
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = v
	*(*int64)(unsafe.Add(a, uint32(c+24))) = V
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(v)
	if l1 == v {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = O + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l1
	goto g
m:
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 == aD {
		goto v
	}
	K = l0
w:
	if l0 != h {
		goto x
	}
	L = l0
y:
	f = L
	goto c
z:
	if l0 != h {
		goto A
	}
	if j&1 == 0 {
		f = l0
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, au, 16873659)
	a = m.M
	goto b
p:
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[9]))
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	H = Fn586(m, at, t, as)
	a = m.M
	if H < 0 {
		goto b
	}
	j = base.B2i32(H == 0) | F
	I = s + 1
	if q != I {
		r = r + 4
		F = j
		s = I
		goto n
	}
	goto z
A:
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	if l0 != av {
		goto B
	}
	if j&1 != 0 {
		goto C
	}
	J = h
D:
	f = J
	goto c
B:
	if j&1 == 0 {
		f = l0
		goto c
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = Fn589(m, ay, l0, ax)
	a = m.M
	switch az + 1 {
	case 0:
		goto b
	default:
		f = l0
		goto c
	case 2:
		goto E
	}
C:
	J = l0
	goto D
E:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = Fn4103(m, aB, 17044781, b+16)
	a = m.M
	goto b
v:
	K = h
	goto w
x:
	L = K
	goto y
r:
	u = f
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 20309452
	goto g
}
func Fn1550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, bC, c, b, z, an, ao, T, ap, bD, A, aq, ar, B, C, as int32
	var at, v, bE, au, bF, bG, U, av, aw, k, V, bH, bI, W, n, bJ int32
	var X, g, ax, ay, az, Y, aA, Z, aB, aC, bK, aD, aE, aF, aG, h int32
	var aH, aI, bL, aJ, aa, aK, bM, o, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, D, aL, p, w, E, bW, ab, bX, bY, aM, x, F, bZ, aN, aO int32
	var aP, aQ, aR, q, aS, aT, b0, aU, aV, aW, b1, aX, b2, G, d, b3 int32
	var i, aY, aZ, a0, b4, a1, b5, b6, l, a2, ac, a3, ad, ae, a4, a5 int32
	var a6, af, a7, b7, a8, ag, ah, b8, ai, b9, ca, H, a9, ba, I, J int32
	var bb, bc, y, cb, bd, cc, cd, aj, be, bf, r, K, bg, L, N, bh int32
	var bi, s, bj, bk, bl, ce, O, bm, bn, bo, bp, bq, cf, br, cg, ch int32
	var t, bs, ci, cj, P, Q, bt, bu, bv, u, bw, bx, e, ak, by, bz int32
	var j, R, bA, bB, al, am, f int32
	_, _ = bQ, bU
	S = 0
	bC = m.G0
	c = bC - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	b = Fn1544(m, l0, l1, c+8)
	a = m.M
	if b != 0 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z == 0 {
		f = S
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		f = S
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	T = 0
	if ao == T {
		al = z
		am = T
		goto i
	}
	f = T
b:
	m.G0 = c + 16
	return f
i:
	Fn2144(m, al)
	a = m.M
	f = am
	goto b
u:
	ap = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	if ap != 20190240 {
		goto v
	}
	bD = m.G0
	A = bD - 16
	m.G0 = A
	aq = -1
	ar = Fn2165(m, l2)
	a = m.M
	if ar == aq {
		k = aq
		goto c
	}
	B = Fn1781(m, l3, l2, ar, A+12)
	a = m.M
	if B != -3 {
		goto w
	}
	k = -1
c:
	m.G0 = A + 16
	if k != 0 {
		e = k
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		e = k
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if bI == 20187136 {
		goto x
	}
	j = b
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		f = j
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bA {
		f = j
		goto b
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bB
	if bB != 0 {
		f = j
		goto b
	}
	al = R
	am = j
	goto i
p:
	ak = 0
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < by {
		j = ak
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	if bz != 0 {
		j = ak
		goto d
	}
	Fn2144(m, b)
	a = m.M
	j = ak
	goto d
a:
	if e <= -1 {
		goto p
	}
	j = b
	goto d
g:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		e = u
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bx
	if bx != 0 {
		e = u
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = u
	goto a
y:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bv
	u = bv
	goto g
v:
	bl = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	if bl == 0 {
		goto z
	}
	ce = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	if ce != 0 {
		goto A
	}
z:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != 0 {
		goto B
	}
	f = b
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if C != l1 {
		k = 0
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1
C:
	if l1 == b {
		goto j
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3+16))))
	if at == 0 {
		goto D
	}
	Fn1789(m, at, 1, l3, l2, b)
	a = m.M
D:
	v = *(*int32)(unsafe.Add(a, uint32(l3+24)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	if bE == 0 {
		goto E
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	if au == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(au+B<<2+4))) = b
j:
	U = 1
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		k = U
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		k = U
		goto c
	}
	Fn2144(m, C)
	a = m.M
	k = U
	goto c
E:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	*(*int32)(unsafe.Add(a, uint32(int32(int64(v)+int64(int32(1)<<(uint(bG)%32)))+B*12+28))) = b
	goto j
F:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	*(*int32)(unsafe.Add(a, uint32(int32(int64(v)+int64(int32(1)<<(uint(bF)%32)))+B<<3+24))) = b
	goto j
x:
	W = l1
G:
	n = *(*int32)(unsafe.Add(a, uint32(W+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bJ == 20187136 {
		W = n
		goto G
	}
	X = 0
	g = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if g < g {
		Y = g
		goto q
	}
	if g <= -1 {
		goto H
	}
	Y = g
q:
	aA = Y - X
	if 1 <= aA {
		goto I
	}
	h = -1
J:
	if -1 < h {
		goto K
	}
	aH = -1
	if h != aH {
		goto L
	}
	aI = 0
M:
	e = aI
	goto a
K:
	bL = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if g+(h^-1) == bL {
		goto N
	}
	j = b
	goto d
H:
	ax = g + g
	ay = 0
	if ay < ax {
		goto O
	}
	az = ay
P:
	Y = az
	goto q
O:
	az = ax
	goto P
I:
	Z = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aB = int32(uint32(Z)>>2) & 7
	if Z&32 == 0 {
		goto Q
	}
	if Z&64 != 0 {
		goto R
	}
	aC = 28
S:
	aD = n + aC
T:
	aE = -1
	aF = Fn3112(m, aD+aB*X, aB, aA, 46, -1)
	a = m.M
	if aF == aE {
		goto U
	}
	aG = aF + X
V:
	h = aG
	goto J
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(n+28)))
	aD = bK
	goto T
R:
	aC = 20
	goto S
U:
	aG = aE
	goto V
L:
	aI = aH
	goto M
N:
	aJ = W + 12
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = 1
	bM = m.G0
	o = bM - 32
	m.G0 = o
	bN = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN+87))))
	if bO&16 != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	bP = *(*int32)(unsafe.Add(a, _consts[6]))
	bQ = Fn4103(m, bP, 16974082, o)
	a = m.M
	D = -1
r:
	m.G0 = o + 32
	if 0 < D {
		goto X
	}
	if D != 0 {
		goto Y
	}
	aL = 0
Z:
	e = aL
	goto a
X:
	p = *(*int32)(unsafe.Add(a, uint32(aJ)))
	w = 0
	E = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if h < E {
		goto aa
	}
	bW = Fn3182(m, p)
	a = m.M
	d = bW
e:
	if d == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(b3+3848)))
	if i == 0 {
		goto y
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aY + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	aZ = c + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a0 == 20190240 {
		goto ac
	}
	if a0 != 20193232 {
		goto ad
	}
ac:
	b4 = Fn1799(m, i, d, aZ)
	a = m.M
	l = b4
k:
	if l < 1 {
		K = l
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	if ac == 20198044 {
		ai = a2
		goto ae
	}
	a3 = 20198044
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if ad != 0 {
		goto af
	}
	ae = ac
ag:
	if ae != a3 {
		goto ah
	}
	ah = 1
t:
	if ah == 0 {
		K = l
		goto s
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = b8
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if b9 != l3 {
		L = l
		N = ai
		goto ai
	}
	ca = m.G0
	H = ca - 16
	m.G0 = H
	a9 = -1
	ba = Fn2165(m, l2)
	a = m.M
	if ba == a9 {
		r = a9
		goto f
	}
	I = Fn1781(m, l3, l2, ba, H+12)
	a = m.M
	if I != -3 {
		goto aj
	}
	r = -1
f:
	m.G0 = H + 16
	K = r
s:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bg == 0 {
		s = K
		goto l
	}
	L = K
	N = bg
ai:
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		s = L
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		s = L
		goto l
	}
	Fn2144(m, N)
	a = m.M
	s = L
l:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		u = s
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		u = s
		goto g
	}
	Fn2144(m, i)
	a = m.M
	u = s
	goto g
W:
	bR = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+87))))
	if bS&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(o)+16)) = l2
		bT = *(*int32)(unsafe.Add(a, _consts[6]))
		bU = Fn4103(m, bT, 16974082, o+16)
		a = m.M
		D = -1
		goto r
	}
	bV = Fn3161(m, aa, l2, h+aK, g, aK)
	a = m.M
	D = bV
	goto r
Y:
	aL = -1
	goto Z
aa:
	if h < E {
		goto ak
	}
	ab = E
al:
	if !(-1 < ab) {
		bX = 0
		bY = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, bY, 16929449)
		a = m.M
		d = bX
		goto e
	}
	aM = 20275416
	if h < w {
		G = aM
		goto h
	}
	if E <= w {
		G = aM
		goto h
	}
	x = ab - w
	F = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if F&64 == 0 {
		goto am
	}
	if F&32 == 0 {
		goto an
	}
	aN = p + 20
ao:
	aO = aN + w
	if x != 1 {
		goto ap
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	aQ = aP & 255
	if aP < 0 {
		goto aq
	}
	aR = aQ*24 + 20302276
ar:
	d = aR
	goto e
ak:
	ab = h
	goto al
h:
	d = G
	goto e
am:
	aV = p + 28
	aW = int32(uint32(F)>>2) & 7
	if F&32 != 0 {
		aX = aV
		goto as
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = b1
as:
	b2 = Fn3056(m, aW, aX+aW*w, x)
	a = m.M
	G = b2
	goto h
an:
	bZ = *(*int32)(unsafe.Add(a, uint32(p+28)))
	aN = bZ
	goto ao
ap:
	q = Fn3042(m, x, 127)
	a = m.M
	if q != 0 {
		goto at
	}
	d = 0
	goto e
aq:
	aR = aQ<<5 + 20301252
	goto ar
at:
	aS = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if aS&32 == 0 {
		goto au
	}
	if aS&64 != 0 {
		goto av
	}
	aT = 28
aw:
	aU = q + aT
ax:
	if x == 0 {
		G = q
		goto h
	}
	base.MemoryCopy(m, aU, aO, x)
	d = q
	goto e
au:
	b0 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	aU = b0
	goto ax
av:
	aT = 20
	goto aw
ad:
	a1 = Fn504(m, i, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1
	if a1 != 0 {
		l = 1
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[11]))
	b6 = Fn4122(m, b5)
	a = m.M
	if b6 == 0 {
		l = -1
		goto k
	}
	Fn4127(m)
	a = m.M
	l = 0
	goto k
m:
	ah = ag
	goto t
af:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if a6 < 1 {
		ag = a5
		goto m
	}
	af = ad + 16
	a7 = a6
ay:
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b7 == a3 {
		goto az
	}
	a8 = a7 + -1
	if a8 == 0 {
		ag = a5
		goto m
	}
	af = af + 4
	a7 = a8
	goto ay
aA:
	ag = 0
	goto m
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(ae+128)))
	if a4 != 0 {
		ae = a4
		goto ag
	}
	goto aA
az:
	ah = 1
	goto t
aj:
	J = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if J != V {
		r = 0
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bb {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 1
aB:
	if V == b {
		goto n
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l3+16))))
	if bc == 0 {
		goto aC
	}
	Fn1789(m, bc, 1, l3, l2, b)
	a = m.M
aC:
	y = *(*int32)(unsafe.Add(a, uint32(l3+24)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	if cb == 0 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3+28)))
	if bd == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bd+I<<2+4))) = b
n:
	aj = 1
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		r = aj
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		r = aj
		goto f
	}
	Fn2144(m, J)
	a = m.M
	r = aj
	goto f
aD:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*int32)(unsafe.Add(a, uint32(int32(int64(y)+int64(int32(1)<<(uint(cd)%32)))+I*12+28))) = b
	goto n
aE:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	*(*int32)(unsafe.Add(a, uint32(int32(int64(y)+int64(int32(1)<<(uint(cc)%32)))+I<<3+24))) = b
	goto n
A:
	bo = 4
	bp = c + bo
	bq = *(*int32)(unsafe.Add(a, uint32(l3+bo)))
	if bq == 20190240 {
		goto aF
	}
	if bq != 20193232 {
		goto aG
	}
aF:
	cf = Fn1799(m, l3, l2, bp)
	a = m.M
	t = cf
o:
	if t < 1 {
		e = t
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bs != l1 {
		P = bs
		Q = t
		goto aH
	}
	ci = Fn510(m, l3, l2, b)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = cj
	Q = ci
aH:
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bt {
		e = Q
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bu
	if bu != 0 {
		e = Q
		goto a
	}
	Fn2144(m, P)
	a = m.M
	e = Q
	goto a
B:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(bm <= 1073741823) {
		f = b
		goto b
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn == 0 {
		al = O
		am = b
		goto i
	}
	f = b
	goto b
aG:
	br = Fn504(m, l3, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp))) = br
	if br != 0 {
		t = 1
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, _consts[11]))
	ch = Fn4122(m, cg)
	a = m.M
	if ch == 0 {
		t = -1
		goto o
	}
	Fn4127(m)
	a = m.M
	t = 0
	goto o
}
func Fn1665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, d, Z, aa, x, h, ab, ac, ad, ae, af, r, y, z, ag, ah int32
	var c, j, ai, A, B, s, C, g, aj, e, k, ak, al, am, an, l int32
	var D, E, F, G, H, ao, ap, aq, t, n, I, ar, as, u, J, K int32
	var at, L, i, N, v, O, P, Q, o, R, p, S, q, T, U, au int32
	var b, V, W, X, f int32
	var w int64
	_, _, _, _ = Z, ad, ah, ar
	Y = m.G0
	d = Y - 16
	m.G0 = d
	if l0 == 0 {
		goto i
	}
	if -1 < l2 {
		goto j
	}
i:
	Z = 0
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = 16960771
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1293
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = Fn4108(m, ab, ac, 16879944, h)
	a = m.M
	m.G0 = h + x
	f = -1
b:
	m.G0 = d + 16
	return f
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = *(*int32)(unsafe.Add(a, uint32(ae+84)))
	r = af & 16777216
	if r != 0 {
		c = l0
		goto f
	}
	y = -1
	if l3 == y {
		goto g
	}
	if l3&16 == 0 {
		goto g
	}
	z = Fn507(m, l0)
	a = m.M
	if z != 0 {
		c = z
		goto f
	}
	f = -1
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l3 == -1 {
		goto d
	}
	if l3&8 == 0 {
		goto d
	}
	if j&3 != 2 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ai, 16791196)
	a = m.M
	A = -1
	if r != 0 {
		f = A
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		f = A
		goto b
	}
	s = -1
	C = B + s
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C == 0 {
		X = s
		goto h
	}
	f = s
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	ah = Fn4103(m, ag, 16976927, d)
	a = m.M
	f = y
	goto b
h:
	Fn2144(m, c)
	a = m.M
	f = X
	goto b
d:
	g = l3 & 3
	if 15 < uint32(j) {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e = aj * (1 - j&3)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	if l2 != 0 {
		goto l
	}
	b = 4
a:
	if r != 0 {
		f = b
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = b
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = b
		goto b
	}
	X = b
	goto h
k:
	if l2 == 0 {
		u = j
		goto m
	}
	I = 0
	ar = Fn1664(m, c, l1, l2, base.B2i32(g != I), 1, I)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	u = as
m:
	J = int32(uint32(u) >> 3)
	if J != 0 {
		goto n
	}
	w = 0
o:
	L = base.I32_wrap_i64(int64(uint64(w) >> 3))
	i = L + 1
	if l2 == 0 {
		b = i
		goto a
	}
	if l2 != L {
		b = i
		goto a
	}
	if w&7 != 0 {
		b = i
		goto a
	}
	N = l2 + -1
	if u&3 != 2 {
		goto p
	}
	if g != 0 {
		goto q
	}
	v = 128
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	P = base.B2i32(v == O)
	if l2 == 1 {
		q = P
		goto e
	}
	if v != O {
		q = P
		goto e
	}
	if g != 0 {
		goto s
	}
	Q = 0
t:
	o = 1
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if o < N {
		goto v
	}
	p = base.B2i32(Q == R)
w:
	S = o + 1
	if l2 <= S {
		q = p
		goto e
	}
	if p != 0 {
		o = S
		goto u
	}
	q = p
e:
	if q != 0 {
		goto x
	}
	T = i
y:
	b = T
	goto a
l:
	if 4 < uint32(l2) {
		goto z
	}
	if g != 0 {
		goto A
	}
	k = l1 + l2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(k+-1))) = uint8(ak)
	if l2 == 1 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	*(*uint8)(unsafe.Add(a, uint32(k+-2))) = uint8(al)
	if l2 == 2 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	*(*uint8)(unsafe.Add(a, uint32(k+-3))) = uint8(am)
	if l2 == 3 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*uint8)(unsafe.Add(a, uint32(k+-4))) = uint8(an)
c:
	l = 4
	if l2 == l {
		b = l
		goto a
	}
	D = l2 << 3
	E = -1
	if uint32(e>>(uint(D+E)%32)+E) <= 4294967293 {
		goto B
	}
	b = l2
	goto a
z:
	F = e >> 31
	if g == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	G = 4
	H = l2 + -4
	if H == 0 {
		b = G
		goto a
	}
	base.MemoryFill(m, l1+4, F, H)
	b = G
	goto a
A:
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, l1, d+12, l2)
	goto c
B:
	if e < 1 {
		b = l
		goto a
	}
	if int32(uint32(e)>>(uint(D)%32)) != 0 {
		b = l
		goto a
	}
	b = int32(uint32(l3^-1)>>2)&1 + l2
	goto a
C:
	ao = int32(uint32(e) >> 8)
	ap = int32(uint32(e) >> 16)
	aq = int32(uint32(e) >> 24)
	t = l2 + -4
	if t == 0 {
		goto D
	}
	base.MemoryFill(m, l1, F, t)
D:
	n = l1 + t
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(n+2))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ap)
	b = 4
	goto a
n:
	K = J + -1
	at = *(*int32)(unsafe.Add(a, uint32(c+K<<2+12)))
	w = base.I64_extend_i32_u(K)*30 + base.I64_extend_i32_u(32-base.I32_clz(at))
	goto o
p:
	if g != 0 {
		goto E
	}
	U = 0
F:
	au = int32(*(*int8)(unsafe.Add(a, uint32(l1+U))))
	if -1 < au {
		b = i
		goto a
	}
	b = int32(uint32(l3^-1)>>2)&1 + l2
	goto a
q:
	v = 0
	goto r
s:
	Q = 128
	goto t
v:
	p = base.B2i32(R == 0)
	goto w
x:
	T = l2
	goto y
E:
	U = N
	goto F
}
func Fn1829(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, o, e, f, p, q, g, r, F, s, h, i, G, H, I, J int32
	var t, j, b, K, L, N, u, v, O, k, w, P, l, x, y, z int32
	var c, A, n, B, C, D, E int32
	_ = L
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20193232 {
		goto a
	}
	o = 20193232
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != o {
		goto f
	}
a:
	h = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	I = base.I32_div_u_s(int32(2)<<(uint(H)%32), int32(3))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if J != 0 {
		goto g
	}
	t = 12
h:
	j = int32(int64(int32(1)<<(uint(G)%32))+int64(I*t)) + 20
	b = Fn2362(m, j)
	a = m.M
	if b != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = Fn1132(m, K)
	a = m.M
	return b
b:
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if q < 1 {
		goto b
	}
	g = e + 16
	r = q
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == o {
		goto a
	}
	s = r + -1
	if s == 0 {
		goto b
	}
	g = g + 4
	r = s
	goto j
f:
	p = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if p != 0 {
		f = p
		goto e
	}
	goto b
i:
	if j == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, b, N, j)
k:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if v < 1 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	k = int32(int64(b) + int64(int32(1)<<(uint(O)%32)))
	w = k + 24
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(P+6))))
	if l != 0 {
		goto m
	}
	x = k + 28
n:
	if l != 0 {
		goto o
	}
	y = w
p:
	if l != 0 {
		goto q
	}
	z = 3
r:
	c = u
	A = v
s:
	n = *(*int32)(unsafe.Add(a, uint32(x+c)))
	if n == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(y+c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
c:
	E = A + -1
	if E != 0 {
		c = c + z<<2
		A = E
		goto s
	}
l:
	return b
g:
	t = 8
	goto h
m:
	x = w
	goto n
o:
	y = k + 20
	goto p
q:
	z = 2
	goto r
}
func Fn1838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bf, f, k, K, e, t, L, N, O, bg, bh, bi, P, Q, p, R int32
	var S, bj, bk, bl, bm, u, g, v, T, U, z, V, W, X, Y, h int32
	var Z, aa, l, d, ab, bn, bo, ac, bp, ad, bq, ae, br, A, bs, af int32
	var n, q, bt, ag, ah, bu, bv, ai, w, aj, ak, B, al, i, bw, C int32
	var am, x, an, ao, ap, aq, D, ar, bx, as, by, at, b, au, bz, bA int32
	var av, bB, aw, c, E, ax, ay, az, bC, F, bD, r, bE, aA, aB, o int32
	var bF, aC, aD, bG, aE, bH, aF, aG, bI, aH, aI, aJ, aK, aL, G, aM int32
	var H, bJ, bK, bL, s, aN, aO, aP, aQ, aR, bM, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, I, bN, a5, bO, a6, a7, bP, bQ int32
	var a8, a9, ba, bb, J, bc, j, bd, be, y int32
	_, _ = bI, bQ
	bf = m.G0
	f = bf - 32
	m.G0 = f
	k = Fn571(m, l1)
	a = m.M
	if k != 0 {
		goto y
	}
	y = -1
g:
	m.G0 = f + 32
	return y
y:
	K = Fn572(m, k)
	a = m.M
	if K == 0 {
		goto j
	}
	e = K
	t = 0
z:
	if e != 0 {
		goto A
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if O == L {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if bg != 0 {
		l = L
		goto c
	}
B:
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, N, bi, 16920368)
	a = m.M
	d = bh
h:
	if d != 0 {
		goto C
	}
	ab = 0
	bn = *(*int32)(unsafe.Add(a, _consts[6]))
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*int32)(unsafe.Add(a, uint32(bo+88)))
	if ac == ab {
		ad = ab
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = bp
D:
	bq = Fn4118(m, ad, bn)
	a = m.M
	if bq == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	ae = 0
	br = m.G0
	A = br - 16
	m.G0 = A
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	af = bs + 88
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	if n == ae {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = f
	q = Fn3064(m, 16935479, f)
	a = m.M
	if q == 0 {
		goto k
	}
	bt = Fn1145(m, n, q)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto l
	}
	Fn2144(m, q)
	a = m.M
l:
	if bt < 0 {
		goto k
	}
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = bv + 88
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = n
	if w == bu {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto a
	}
	Fn2144(m, w)
	a = m.M
a:
	m.G0 = A + 16
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto m
	}
	Fn2144(m, e)
	a = m.M
m:
	ba = -1
	if d == 0 {
		j = ba
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		j = ba
		goto e
	}
	J = -1
	bc = bb + J
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		j = J
		goto e
	}
	Fn2144(m, d)
	a = m.M
	j = J
e:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		y = j
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		y = j
		goto g
	}
	Fn2144(m, k)
	a = m.M
	y = j
	goto g
n:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	bP = *(*int32)(unsafe.Add(a, _consts[7]))
	bQ = Fn4103(m, bP, 16951444, f+16)
	a = m.M
	goto b
j:
	I = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(bN+88)))
	if a5 == I {
		a6 = I
		goto E
	}
	bO = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = bO
E:
	if a6 != 0 {
		goto F
	}
	a7 = I
G:
	j = a7
	goto e
C:
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ar = d + 4
	bx = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(bx+84)))
	if as&33554432 != 0 {
		goto H
	}
	if D != 2 {
		goto n
	}
	at = d + 16
I:
	b = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		av = as
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+84)))
	av = bA
J:
	if av&33554432 == 0 {
		goto K
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aw = bB + 4
L:
	c = *(*int32)(unsafe.Add(a, uint32(aw)))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		ay = E
		goto M
	}
	ax = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = ax
M:
	if l2 == 0 {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < az {
		F = ay
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = az + 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	F = bC
O:
	if 1073741823 < F {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
P:
	bD = m.G0
	r = bD - 16
	m.G0 = r
	bE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bE != 20225472 {
		goto Q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if aA != -1 {
		H = aA
		goto o
	}
Q:
	aB = Fn2165(m, b)
	a = m.M
	if aB != -1 {
		H = aB
		goto o
	}
	o = Fn4125(m)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	if bF == aC {
		goto R
	}
	Fn4105(m, o)
	a = m.M
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto p
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		s = -1
		goto f
	}
	G = -1
	aM = aL + G
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		s = G
		goto f
	}
	Fn2144(m, c)
	a = m.M
	s = G
f:
	m.G0 = r + 16
	if -1 < s {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	if aO != 0 {
		goto r
	}
	Fn2144(m, b)
	a = m.M
r:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
c:
	d = l
	goto h
A:
	P = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if P == 20187664 {
		goto S
	}
	if P != 20216096 {
		goto T
	}
S:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
	d = e
	goto h
T:
	p = Fn571(m, e)
	a = m.M
	if p != 0 {
		goto U
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	bk = Fn4121(m, S, bj)
	a = m.M
	if bk == R {
		l = R
		goto c
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, S, bm, 16927293)
	a = m.M
	d = bl
	goto h
U:
	u = 0
	g = Fn1558(m, u)
	a = m.M
	if g == u {
		h = u
		goto d
	}
	v = Fn1575(m, g, p)
	a = m.M
	if v != 0 {
		goto V
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		h = u
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	z = 0
	if U == z {
		X = z
		Y = g
		goto s
	}
	h = z
d:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		l = h
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		l = h
		goto c
	}
	Fn2144(m, p)
	a = m.M
	l = h
	goto c
s:
	Fn2144(m, Y)
	a = m.M
	h = X
	goto d
V:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(V <= 1073741823) {
		h = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		h = g
		goto d
	}
	X = g
	Y = v
	goto s
k:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	al = B + 88
	i = *(*int32)(unsafe.Add(a, uint32(al)))
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(al))) = n
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bw == 0 {
		goto W
	}
	C = B + 88
	am = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = am
	Fn1104(m, i, n)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	if x == am {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto a
	}
	Fn2144(m, x)
	a = m.M
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(B+88))) = n
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
H:
	if D != 2 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+12)))
	at = by
	goto I
K:
	aw = d + 20
	goto L
q:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		goto t
	}
	Fn2144(m, b)
	a = m.M
t:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto u
	}
	Fn2144(m, c)
	a = m.M
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto v
	}
	Fn2144(m, d)
	a = m.M
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto w
	}
	Fn2144(m, e)
	a = m.M
w:
	a4 = Fn572(m, k)
	a = m.M
	if a4 != 0 {
		e = a4
		t = t + 1
		goto z
	}
	goto j
N:
	aR = 0
	bM = Fn1839(m, l0, b, c, aR, aR)
	a = m.M
	if -1 < bM {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto x
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto x
	}
	Fn2144(m, b)
	a = m.M
x:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
o:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bJ != 20193444 {
		goto X
	}
	bK = Fn1805(m, l0, b, H, c)
	a = m.M
	s = bK
	goto f
R:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aD != 20193232 {
		goto Y
	}
	aF = 17036955
	aG = aC
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	bI = Fn4103(m, aG, aF, r)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto i
	}
	Fn2144(m, o)
	a = m.M
	goto i
Y:
	bG = Fn2627(m, aD, 20193232)
	a = m.M
	if bG != 0 {
		goto aa
	}
	aE = 17036996
ab:
	bH = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = aE
	aG = bH
	goto Z
aa:
	aE = 17036955
	goto ab
X:
	bL = Fn1806(m, l0, b, H, c)
	a = m.M
	s = bL
	goto f
F:
	a7 = -1
	goto G
}
func Fn2033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, b, aO, aP, aQ, aR, u, aS, i, N, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, p, O, a1, a2, a3, a4, a5, a6, f, P, Q, a7, a8, R int32
	var a9, q, k, S, ba, v, T, U, bb, bc, bd, be, V, bf, bg, bh int32
	var l, W, X, n, Y, Z, bi, aa, bj, ab, w, ac, bk, r, bl, ad int32
	var x, bm, bn, bo, bp, bq, y, ae, af, br, o, bs, bt, bu, bv, bw int32
	var bx, by, ag, bz, ah, ai, bA, c, bB, aj, bC, bD, bE, bF, z, bG int32
	var bH, bI, bJ, bK, bL, ak, bM, bN, bO, bP, al, am, bQ, bR, an, A int32
	var ao, bS, bT, ap, bU, aq, B, ar, bV, bW, as, C, at, bX, bY, au int32
	var bZ, av, D, aw, b0, b1, E, F, ax, b2, b3, ay, G, b4, b5, b6 int32
	var b7, b8, az, d, s, aA, aB, aC, aD, aE, aF, e, H, t, b9, ca int32
	var I, cb, aG, J, cc, cd, ce, cf, cg, K, aH, aI, ch, ci, cj, aJ int32
	var ck, cl, cm, cn, co, L, aK, aL, cp, g, aM, cq, cr, cs, h, ct int32
	var j int32
	var cu, cv, cw, cx, cy int64
	_, _, _, _, _, _ = aX, bh, bn, ce, cm, cs
	aN = m.G0
	b = aN - 112
	m.G0 = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if aO&1 != 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP+8))))
	if aQ&1 == 0 {
		goto v
	}
u:
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aR, 16798968)
	a = m.M
a:
	j = -1
b:
	m.G0 = b + 112
	return j
v:
	u = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	i = u + base.B2i32(aS == 64)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		goto f
	}
	if N != 90 {
		goto w
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if aT == 0 {
		goto l
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if aU != 0 {
		goto f
	}
l:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if aY == 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aZ, 16782504)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	aW = *(*int32)(unsafe.Add(a, _consts[12]))
	aX = Fn4103(m, aW, 16858485, b)
	a = m.M
	goto a
w:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if aV == 0 {
		goto l
	}
	goto f
x:
	if l2 == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, a0, 16782633)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if p != 0 {
		goto y
	}
	if l1 == 20214836 {
		goto z
	}
	O = 4
	a1 = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1+87))))
	if a2&O == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a3 != 0 {
		goto m
	}
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a5 = Fn2034(m, l0, a4, l2, i)
	a = m.M
	j = a5
	goto b
y:
	f = l0 + 28
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+48)))
	if Q == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q+132)))
	if a7 == 0 {
		goto n
	}
	if p < 2 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, a8, 16948926)
	a = m.M
	goto a
m:
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, a6, 16782586)
	a = m.M
	goto a
n:
	if P != 20214992 {
		goto B
	}
	if p != 1 {
		goto C
	}
	bt = Fn516(m, l2, b+68, 284)
	a = m.M
	if bt < 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	bu = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bv
	cv = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	bw = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	cw = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 16
	bx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if ag == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 20
	bz = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bz
D:
	ah = b + 24
	ai = 0
	bA = m.G0
	c = bA - 16
	m.G0 = c
	bB = Fn2527(m, l1, c+12, c+8, c+4)
	a = m.M
	if ai <= bB {
		goto E
	}
	ak = -1
F:
	m.G0 = c + 16
	if 0 <= ak {
		goto G
	}
	al = -1
H:
	Fn515(m, b+68)
	a = m.M
	j = al
	goto b
A:
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	a9 = m.G0
	q = a9 - 16
	m.G0 = q
	k = Fn507(m, l1)
	a = m.M
	if k != 0 {
		goto I
	}
	n = -1
g:
	m.G0 = q + 16
	if n != -1 {
		w = n
		goto J
	}
	Y = -1
	Z = 0
	bi = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(bi+88)))
	if aa == Z {
		ab = Z
		goto K
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = bj
K:
	if ab != 0 {
		j = Y
		goto b
	}
	w = Y
J:
	ac = 0
	bk = m.G0
	r = bk - 16
	m.G0 = r
	bl = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ad = *(*int32)(unsafe.Add(a, uint32(bl)))
	x = w>>31&ad + w
	if x < ac {
		goto L
	}
	if x < ad {
		goto M
	}
L:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	bn = Fn4103(m, bm, 16957047, r)
	a = m.M
	o = ac
h:
	m.G0 = r + 16
	if o == 0 {
		j = -1
		goto b
	}
	bs = Fn2034(m, l0, o, l2, i)
	a = m.M
	j = bs
	goto b
I:
	S = Fn1656(m, k)
	a = m.M
	if S != -1 {
		l = S
		goto o
	}
	ba = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if T == ba {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if U == 0 {
		goto e
	}
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[13]))
	bd = Fn4118(m, U, bc)
	a = m.M
	if bd == bb {
		goto e
	}
	Fn4109(m, v)
	a = m.M
	if R != 0 {
		goto N
	}
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be&3 == 2 {
		goto O
	}
	V = 2147483647
P:
	l = V
o:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		n = l
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		n = l
		goto g
	}
	Fn2144(m, k)
	a = m.M
	n = l
	goto g
e:
	l = -1
	goto o
N:
	bf = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	bh = Fn4108(m, v, R, 16871016, q)
	a = m.M
	goto e
O:
	V = -2147483648
	goto P
M:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	y = bo + bq*x
	ae = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if ae == 0 {
		o = y
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af < 0 {
		o = y
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	o = br + af
	goto h
p:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if p <= b6 {
		goto Q
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b7, 16948926)
	a = m.M
	goto a
R:
	b5 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, b5, 16783972)
	a = m.M
	goto a
q:
	b4 = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, b4, 17002518)
	a = m.M
	goto a
B:
	ar = 4
	bV = *(*int32)(unsafe.Add(a, uint32(l1+ar)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+87))))
	if bW&ar == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 1 <= as {
		goto S
	}
	D = 1
r:
	if D != 0 {
		goto p
	}
	aw = 4
	b0 = *(*int32)(unsafe.Add(a, uint32(l1+aw)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0+87))))
	if b1&aw == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if E == 0 {
		goto j
	}
	if 1 <= E {
		goto T
	}
	G = 1
s:
	if G == 0 {
		goto R
	}
	goto q
C:
	am = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+am)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+87))))
	if bR&am == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 1 <= an {
		goto U
	}
	B = 1
t:
	if B == 0 {
		goto q
	}
	goto p
G:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM * bO
	bP = Fn2035(m, l0, b+24, b+68)
	a = m.M
	al = bP
	goto H
E:
	aj = b + 52
	bC = *(*int32)(unsafe.Add(a, uint32(aj)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = Fn2528(m, bD, c+12, c+8, bE)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b+56)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bF
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bJ + bH*bG
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bK * bL
	ak = ai
	goto F
k:
	B = 0
	goto t
U:
	A = l1 + 16
	ao = an
V:
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(bT+48)))
	if ap == 0 {
		goto k
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ap+132)))
	if bU == 0 {
		goto k
	}
	aq = ao + -1
	if aq != 0 {
		A = A + 4
		ao = aq
		goto V
	}
	B = 1
	goto t
i:
	D = 0
	goto r
S:
	C = l1 + 16
	at = as
W:
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+4)))
	au = *(*int32)(unsafe.Add(a, uint32(bY+48)))
	if au == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(au+132)))
	if bZ == 0 {
		goto i
	}
	av = at + -1
	if av != 0 {
		C = C + 4
		at = av
		goto W
	}
	D = 1
	goto r
j:
	G = 0
	goto s
T:
	F = l1 + 16
	ax = E
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+4)))
	if b3 != 20214992 {
		goto j
	}
	ay = ax + -1
	if ay != 0 {
		F = F + 4
		ax = ay
		goto X
	}
	G = 1
	goto s
Q:
	b8 = m.G0
	az = 48
	d = b8 - az
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	if aA < s {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if s < 1 {
		h = aB
		goto c
	}
	aC = l0 + 56
	aD = l0 + 60
	aE = l0 + 64
	aF = 0
	e = aF
	H = aB
	t = aF
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1+16+e)))
	ca = *(*int32)(unsafe.Add(a, _consts[10]))
	I = Fn505(m, b9, ca)
	a = m.M
	if I == -1 {
		goto aa
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aC)))
	aG = *(*int32)(unsafe.Add(a, uint32(cb+e)))
	J = I>>31&aG + I
	if J < 0 {
		goto ab
	}
	if J < aG {
		goto ac
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t + 1
	cc = 0
	cd = *(*int32)(unsafe.Add(a, _consts[10]))
	ce = Fn4103(m, cd, 16957047, d+32)
	a = m.M
	h = cc
c:
	m.G0 = d + 48
	if h == 0 {
		goto a
	}
	ct = Fn2034(m, l0, h, l2, i)
	a = m.M
	j = ct
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	cq = 0
	cr = *(*int32)(unsafe.Add(a, _consts[6]))
	cs = Fn4103(m, cr, 16923772, d)
	a = m.M
	h = cq
	goto c
d:
	if g != 0 {
		goto ad
	}
	h = 0
	goto c
aa:
	ci = Fn4117(m)
	a = m.M
	if ci == 0 {
		goto ae
	}
	h = 0
	goto c
ac:
	cf = *(*int32)(unsafe.Add(a, uint32(aD)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+e)))
	K = H + cg*J
	aH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aH == 0 {
		g = K
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH+e)))
	if aI < 0 {
		g = K
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(K)))
	g = ch + aI
	goto d
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(aC)))
	aJ = *(*int32)(unsafe.Add(a, uint32(cj+e)))
	if !(0 < aJ) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = t + 1
		ck = 0
		cl = *(*int32)(unsafe.Add(a, _consts[10]))
		cm = Fn4103(m, cl, 16957047, d+16)
		a = m.M
		h = ck
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aD)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+e)))
	L = H + co*(aJ+-1)
	aK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aK == 0 {
		g = L
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK+e)))
	if aL < 0 {
		g = L
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	g = cp + aL
	goto d
ad:
	aM = t + 1
	if s != aM {
		e = e + 4
		H = g
		t = aM
		goto Z
	}
	h = g
	goto c
}
func Fn2236(m *base.Module, l0 int32) {
	a := m.M
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var w, x, y, z, A, B, C, D, f, g, h, i, E, F, G, H int32
	var I, J, b, K, L, c, N, O, P, Q, R, S, T, d, U, V int32
	var e, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, j, k, l, ao, ap, aq, ar, as, at, au, av, n, o int32
	var p, aw, ax, ay, az, aA, aB, aC, q, r, s, aD, aE, aF, aG, aH int32
	var aI, t, u, v, aJ, aK, a9, ba, bb, bc, aL, bd, be, bf, bg, bh int32
	var bi, bj, bk, aM, aN, aO, aP, aQ, aR, bl, aS int32
	aT = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aW = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = aT
	x = aU
	y = aV
	z = aW
	A = aX
	B = aY
	C = aZ
	D = a0
	f = a1
	g = a2
	h = a3
	i = a4
	E = a5
	F = a6
	G = a7
	H = a8
	I = -2
	for {
		J = E + f
		b = 16
		K = base.I32_rotl(w^J, b)
		L = K + A
		c = 12
		N = base.I32_rotl(L^f, c)
		O = N + J
		P = H + i
		Q = base.I32_rotl(z^P, b)
		R = Q + D
		S = base.I32_rotl(R^i, c)
		T = S + P
		d = 8
		U = base.I32_rotl(T^Q, d)
		V = U + R
		e = 7
		W = base.I32_rotl(V^S, e)
		X = O + W
		Y = F + g
		Z = base.I32_rotl(x^Y, b)
		aa = Z + B
		ab = base.I32_rotl(aa^g, c)
		ac = ab + Y
		ad = base.I32_rotl(ac^Z, d)
		ae = base.I32_rotl(X^ad, b)
		af = G + h
		ag = base.I32_rotl(y^af, b)
		ah = ag + C
		ai = base.I32_rotl(ah^h, c)
		aj = ai + af
		ak = base.I32_rotl(aj^ag, d)
		al = ak + ah
		am = ae + al
		an = base.I32_rotl(am^W, c)
		j = an + X
		k = base.I32_rotl(j^ae, d)
		l = k + am
		ao = base.I32_rotl(l^an, e)
		ap = base.I32_rotl(O^K, d)
		aq = ap + L
		ar = base.I32_rotl(aq^N, e)
		as = ar + ac
		at = base.I32_rotl(as^ak, b)
		au = at + V
		av = base.I32_rotl(au^ar, c)
		n = av + as
		o = base.I32_rotl(n^at, d)
		p = o + au
		aw = base.I32_rotl(p^av, e)
		ax = ad + aa
		ay = base.I32_rotl(ax^ab, e)
		az = ay + aj
		aA = base.I32_rotl(az^U, b)
		aB = aq + aA
		aC = base.I32_rotl(aB^ay, c)
		q = aC + az
		r = base.I32_rotl(q^aA, d)
		s = r + aB
		aD = base.I32_rotl(s^aC, e)
		aE = base.I32_rotl(al^ai, e)
		aF = aE + T
		aG = base.I32_rotl(ap^aF, b)
		aH = aG + ax
		aI = base.I32_rotl(aH^aE, c)
		t = aI + aF
		u = base.I32_rotl(t^aG, d)
		v = u + aH
		aJ = base.I32_rotl(v^aI, e)
		aK = I + 2
		if uint32(aK) < 18 {
			w = u
			x = k
			y = o
			z = r
			A = s
			B = v
			C = l
			D = p
			f = aw
			g = aD
			h = aJ
			i = ao
			E = j
			F = n
			G = q
			H = t
			I = aK
			continue
		}
		break
		break
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0+64))) = a9 + t
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+68))) = ba + q
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = bb + n
	bc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+76))) = bc + j
	aL = 16
	bd = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	*(*int32)(unsafe.Add(a, uint32(l0+80))) = bd + ao
	be = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = be + aJ
	bf = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bf + aD
	bg = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(l0+92))) = bg + aw
	bh = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = bh + p
	bi = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = bi + l
	*(*int32)(unsafe.Add(a, uint32(l0+128))) = aL
	bj = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(l0+104))) = bj + v
	bk = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(l0+108))) = bk + s
	aM = l0 + 48
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = aN + r
	aP = l0 + 52
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(l0+116))) = aQ + o
	aR = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = aR + k
	bl = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = bl + u
	if aO != 0 {
	} else {
		aS = aQ + 1
		*(*int32)(unsafe.Add(a, uint32(aP))) = aS
		if aS != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+56))) = aR + 1
		}
	}
	return
}
func Fn3059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, T, U, V, W, X, x, Y, y, at, z, A, d, B, e, g int32
	var h, Z, au, C, av, aa, ab, f, i, aw, ax, ay, az, D, ac, n int32
	var o, E, F, G, ad, ae, H, p, af, I, ag, q, J, ah, ai, r int32
	var aj, b, j, aA, aB, aC, aD, ak, K, L, al, am, N, aE, aF, aG int32
	var aH, s, O, t, P, k, l, u, an, Q, v, ao, R, ap, w, S int32
	var aq, ar, c int32
	if l1 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 != as {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if T&64 == 0 {
		goto h
	}
	return 127
d:
	if l1 != l2 {
		goto i
	}
	return 127
h:
	U = 2
	V = int32(uint32(T)>>(uint(U)%32)) & 7
	if V == U {
		goto j
	}
	W = 1114111
k:
	if V == 1 {
		goto l
	}
	X = W
m:
	return X
j:
	W = 65535
	goto k
l:
	X = 255
	goto m
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if x&64 != 0 {
		return 127
	}
	Y = l0 + 28
	y = int32(uint32(x)>>2) & 7
	if x&32 != 0 {
		z = Y
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = at
n:
	A = y * l1
	d = z + A
	B = y * l2
	e = z + B
	switch y + -1 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	g = d
r:
	if uint32(g) < uint32(e) {
		goto s
	}
	return 127
a:
	return c
o:
	r = d + (B-A)&-8
	if uint32(d) < uint32(r) {
		goto t
	}
	k = 127
	l = d
	u = -128
b:
	if uint32(e) <= uint32(l) {
		c = k
		goto a
	}
	an = k
	Q = l
	v = u
u:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if v&ao == 0 {
		S = an
		aq = v
		goto e
	}
	R = v
v:
	if R != -128 {
		goto w
	}
	ap = 255
	w = -256
x:
	if w&ao == 0 {
		S = ap
		aq = w
		goto e
	}
	R = w
	goto v
q:
	aa = d + (B-A)&-16
	if uint32(d) < uint32(aa) {
		goto y
	}
	F = 127
	G = d
	ad = -128
z:
	if uint32(e) <= uint32(G) {
		c = F
		goto a
	}
	ae = F
	H = G
	p = ad
A:
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if af&p == 0 {
		J = ae
		ah = p
		goto f
	}
	I = p
B:
	if I != -128 {
		goto C
	}
	ag = 255
	q = -256
D:
	if q&af == 0 {
		J = ag
		ah = q
		goto f
	}
	I = q
	goto B
p:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if g&3 == 0 {
		goto E
	}
	C = g
F:
	av = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if -1 < av {
		g = C + 1
		goto r
	}
	c = 255
	goto a
E:
	h = g
G:
	Z = h + 4
	if uint32(e) < uint32(Z) {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au&-2139062144 == 0 {
		h = Z
		goto G
	}
	return 255
H:
	if h != e {
		C = h
		goto F
	}
	return 127
y:
	ab = 127
	f = d
	i = -128
I:
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	az = *(*int32)(unsafe.Add(a, uint32(f+12)))
	D = aw | ax | ay | az
	if D&i == 0 {
		n = ab
		o = i
		goto g
	}
	ac = 1114111
	if i == -128 {
		goto J
	}
	if i == -65536 {
		c = ac
		goto a
	}
K:
	if 65536 <= uint32(D) {
		c = ac
		goto a
	}
	n = 65535
	o = -65536
g:
	E = f + 16
	if uint32(E) < uint32(aa) {
		ab = n
		f = E
		i = o
		goto I
	}
	F = n
	G = E
	ad = o
	goto z
J:
	if 256 <= uint32(D) {
		goto K
	}
	n = 255
	o = -256
	goto g
f:
	ai = H + 4
	if uint32(e) <= uint32(ai) {
		c = J
		goto a
	}
	ae = J
	H = ai
	p = ah
	goto A
L:
	c = 1114111
	goto a
C:
	if I == -65536 {
		goto L
	}
	ag = 65535
	q = -65536
	goto D
t:
	aj = 127
	b = d
	j = -128
M:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	ak = aA | aB | aC | aD
	if ak&j&65535 == 0 {
		s = aj
		O = b
		t = j
		goto c
	}
	if j == -128 {
		goto N
	}
	if j != -256 {
		goto O
	}
	return 65535
P:
	k = s
	l = P
	u = t
	goto b
c:
	P = O + 8
	if uint32(P) < uint32(r) {
		aj = s
		b = P
		j = t
		goto M
	}
	goto P
Q:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b+14))))
	if 256 <= uint32(aE|aF|aG|aH) {
		c = K
		goto a
	}
	s = 255
	O = L
	t = -256
	goto c
O:
	al = 65535
	am = -65536
	N = b + 8
	if uint32(r) <= uint32(N) {
		k = al
		l = N
		u = am
		goto b
	}
	s = al
	O = N
	t = am
	goto c
N:
	K = 65535
	if 256 <= uint32(ak&K) {
		c = K
		goto a
	}
	L = b + 8
	if uint32(L) < uint32(r) {
		goto Q
	}
	k = 255
	l = L
	u = -256
	goto b
R:
	c = S
	goto a
e:
	ar = Q + 2
	if uint32(ar) < uint32(e) {
		an = S
		Q = ar
		v = aq
		goto u
	}
	goto R
S:
	return 65535
w:
	if R == -256 {
		goto S
	}
	ap = 65535
	w = -65536
	goto x
}
func Fn3152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, r, J, i, K, j, aA, L, aB, s, aC, aD, N, O, t, b int32
	var P, Q, R, S, k, l, aE, T, aF, U, aG, aH, V, u, v, W int32
	var n, X, o, aI, w, aJ, aK, aL, Y, Z, x, aM, aN, p, y, z int32
	var aa, ab, A, B, ac, aO, ad, ae, af, ag, ah, c, d, aP, ai, aQ int32
	var aj, aR, aS, aT, aU, aV, aW, ak, C, al, D, E, aX, am, q, F int32
	var G, an, ao, H, I, ap, aY, aq, ar, as, at, au, e, f, aZ, av int32
	var a0, aw, a1, ax, a2, ay, a3, a4, a5, a6, az, g int32
	if l3 != 2 {
		goto e
	}
	if 1073741823 < uint32(l2) {
		goto b
	}
	h = Fn2362(m, l2<<1)
	a = m.M
	if h == 0 {
		goto b
	}
	r = l1 + l2
	J = l1 + l2&1073741820
	if uint32(l1) < uint32(J) {
		goto f
	}
	q = l1
	F = l1
	G = h
g:
	if uint32(r) <= uint32(q) {
		g = h
		goto a
	}
	an = r - F
	ao = an & 7
	if ao != 0 {
		goto h
	}
	at = G
	au = q
i:
	if 4294967288 < uint32(F-r) {
		g = h
		goto a
	}
	e = at
	f = au
j:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aZ)
	av = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+av))) = uint16(a0)
	aw = 4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+av))))
	*(*uint16)(unsafe.Add(a, uint32(e+aw))) = uint16(a1)
	ax = 6
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+ax))) = uint16(a2)
	ay = 8
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+aw))))
	*(*uint16)(unsafe.Add(a, uint32(e+ay))) = uint16(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+ax))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(a6)
	az = f + ay
	if az != q+an {
		e = e + 16
		f = az
		goto j
	}
	g = h
a:
	return g
c:
	if uint32(R) <= uint32(C) {
		g = b
		goto a
	}
	D = C
	E = al
k:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	am = D + 2
	if uint32(am) < uint32(R) {
		D = am
		E = E + 4
		goto k
	}
	g = b
	goto a
d:
	if uint32(v) <= uint32(p) {
		g = b
		goto a
	}
	aa = v - y
	ab = aa & 7
	if ab != 0 {
		goto l
	}
	ag = z
	ah = p
m:
	if 4294967288 < uint32(y-v) {
		g = b
		goto a
	}
	c = ag
	d = ah
n:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	ai = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*int32)(unsafe.Add(a, uint32(c+ai))) = aQ
	aj = 8
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = aR
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d+ai))))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = aW
	ak = d + aj
	if ak != p+aa {
		c = c + 32
		d = ak
		goto n
	}
	g = b
	goto a
b:
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	aN = Fn1132(m, aM)
	a = m.M
	g = aN
	goto a
e:
	if 536870911 < uint32(l2) {
		goto b
	}
	b = Fn2362(m, l2<<2)
	a = m.M
	if b == 0 {
		goto b
	}
	P = l2 & 536870908
	if l0 != 2 {
		goto o
	}
	Q = 1
	R = l1 + l2<<(uint(Q)%32)
	S = l1 + P<<(uint(Q)%32)
	if uint32(l1) < uint32(S) {
		goto p
	}
	C = l1
	al = b
	goto c
f:
	i = l1
	K = l1
	j = h
q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aA)
	L = 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	*(*uint16)(unsafe.Add(a, uint32(j+L))) = uint16(aB)
	s = 4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i+L))))
	*(*uint16)(unsafe.Add(a, uint32(j+s))) = uint16(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	*(*uint16)(unsafe.Add(a, uint32(j+6))) = uint16(aD)
	N = K + s
	O = j + 8
	t = i + s
	if uint32(t) < uint32(J) {
		i = t
		K = N
		j = O
		goto q
	}
	q = t
	F = N
	G = O
	goto g
o:
	v = l1 + l2
	W = l1 + P
	if uint32(l1) < uint32(W) {
		goto r
	}
	p = l1
	y = l1
	z = b
	goto d
p:
	k = l1
	l = b
s:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	T = 4
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	*(*int32)(unsafe.Add(a, uint32(l+T))) = aF
	U = 8
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(k+T))))
	*(*int32)(unsafe.Add(a, uint32(l+U))) = aG
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(k+6))))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aH
	V = l + 16
	u = k + U
	if uint32(u) < uint32(S) {
		k = u
		l = V
		goto s
	}
	C = u
	al = V
	goto c
r:
	n = l1
	X = l1
	o = b
t:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	w = 4
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	*(*int32)(unsafe.Add(a, uint32(o+w))) = aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = aL
	Y = X + w
	Z = o + 16
	x = n + w
	if uint32(x) < uint32(W) {
		n = x
		X = Y
		o = Z
		goto t
	}
	p = x
	y = Y
	z = Z
	goto d
l:
	A = z
	B = p
	ac = ab
u:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	ad = A + 4
	ae = B + 1
	af = ac + -1
	if af != 0 {
		A = ad
		B = ae
		ac = af
		goto u
	}
	ag = ad
	ah = ae
	goto m
h:
	H = G
	I = q
	ap = ao
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aY)
	aq = H + 2
	ar = I + 1
	as = ap + -1
	if as != 0 {
		H = aq
		I = ar
		ap = as
		goto v
	}
	at = aq
	au = ar
	goto i
}
func Fn3188(m *base.Module, l0 int32) {
	a := m.M
	var d, L, b, a8, dj, an, ao, N, a9, O, ba, dk, ap, dl, bb, dm int32
	var s, aa, P, f, bc, dn, do, dp, dq, bd, be, bf, aq, ar, dr, ds int32
	var dt, du, ab, as, ac, at, bg, dv, t, bh, Q, u, bi, dw, dx, dy int32
	var dz, au, ad, ae, av, bj, aw, ax, bk, af, ay, bl, bm, az, ag, bn int32
	var bo, aA, bp, ah, R, S, bq, ai, aB, br, bs, aC, aj, bt, bu, aD int32
	var bv, aE, k, bw, aF, bx, by, bz, aG, T, ak, al, am, v, dA, dB int32
	var dC, e, dD, bA, bB, dE, dF, aH, dG, dH, dI, dJ, c, p, l, q int32
	var bC, dK, bD, bE, n, o, w, r, bF, dL, bG, bH, bI, dM, bJ, dN int32
	var bK, bL, bM, dO, aI, bN, U, bO, bP, x, y, dP, bQ, dQ, bR, dR int32
	var dS, bS, aJ, aK, z, bT, bU, aL, aM, bV, dT, bW, bX, bY, bZ, b0 int32
	var g, h, dU, b1, dV, b2, dW, b3, dX, b4, dY, dZ, d0, d1, b5, b6 int32
	var d2, b7, b8, b9, d3, aN, ca, V, cb, cc, A, B, d4, cd, d5, d6 int32
	var d7, ce, aO, aP, C, cf, cg, aQ, aR, ch, d8, ci, cj, ck, cl, cm int32
	var i, j, d9, cn, ea, co, eb, ec, ed, ee, ef, eg, cp, cq, eh, cr int32
	var cs, ct, ei, cu, cv, cw, W, cx, cy, D, E, ej, cz, ek, cA, el int32
	var em, cB, aS, cC, aT, aU, aV, en, cD, cE, eo, cF, cG, ep, cH, cI int32
	var cJ, X, cK, cL, F, G, eq, cM, er, cN, es, et, cO, aW, cP, aX int32
	var aY, aZ, eu, cQ, cR, ev, cS, cT, ew, cU, cV, cW, Y, cX, cY, H int32
	var I, ex, cZ, ey, ez, eA, c0, a0, c1, a1, a2, a3, eB, c2, c3, eC int32
	var c4, c5, c6, eD, c7, c8, c9, Z, da, db, J, K, eE, dc, eF, dd int32
	var eG, eH, de, a4, df, a5, a6, a7, eI, dg, dh, di int32
	_ = dM
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if L&64 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch int32(uint32(L)>>2)&7 + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	bg = d + 28
	if L&32 != 0 {
		t = bg
		goto r
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bg)))
	t = dv
r:
	bh = t + b&1073741820<<2
	if uint32(t) < uint32(bh) {
		goto s
	}
	bj = -128
	aw = t
	ax = 127
t:
	bk = t + b<<2
	if uint32(bk) <= uint32(aw) {
		k = ax
		goto d
	}
	af = bj
	ay = aw
	bl = ax
u:
	bm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bm&af == 0 {
		bo = af
		aA = bl
		goto v
	}
	az = af
w:
	if az != -128 {
		goto x
	}
	ag = -256
	bn = 255
y:
	if ag&bm != 0 {
		az = ag
		goto w
	}
	bo = ag
	aA = bn
v:
	bp = ay + 4
	if uint32(bk) <= uint32(bp) {
		k = aA
		goto d
	}
	af = bo
	ay = bp
	bl = aA
	goto u
b:
	return
d:
	if b != 0 {
		goto z
	}
	c = 20275416
c:
	if c == 0 {
		goto f
	}
	p = 0
	if b == p {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+16)))
	q = l & 32
	if q == 0 {
		goto A
	}
	if l&64 != 0 {
		goto B
	}
	bC = 28
C:
	bD = d + bC
D:
	bE = 7
	n = int32(uint32(l)>>2) & bE
	o = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = int32(uint32(o)>>2) & bE
	r = o & 32
	if r == 0 {
		goto E
	}
	if o&64 != 0 {
		goto F
	}
	bF = 28
G:
	bG = c + bF
H:
	if n != w {
		goto I
	}
	bH = n * b
	if bH == 0 {
		goto f
	}
	bI = n * p
	base.MemoryCopy(m, bG+bI, bD+bI, bH)
f:
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dh {
		goto h
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = di
	if di != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto b
e:
	bq = s + b<<1
	if uint32(bq) <= uint32(R) {
		aE = S
		goto J
	}
	ai = ah
	aB = R
	br = S
K:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if ai&bs == 0 {
		bu = ai
		aD = br
		goto L
	}
	aC = ai
M:
	if aC != -128 {
		goto N
	}
	aj = -256
	bt = 255
O:
	if aj&bs != 0 {
		aC = aj
		goto M
	}
	bu = aj
	aD = bt
L:
	bv = aB + 2
	if uint32(bv) < uint32(bq) {
		ai = bu
		aB = bv
		br = aD
		goto K
	}
	aE = aD
J:
	if 256 <= uint32(aE) {
		goto b
	}
	k = aE
	goto d
q:
	bb = d + 28
	if L&32 != 0 {
		s = bb
		goto P
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bb)))
	s = dm
P:
	aa = s + b&2147483644<<1
	if uint32(s) < uint32(aa) {
		goto Q
	}
	ah = -128
	R = s
	S = 127
	goto e
p:
	a8 = d + 28
	if L&32 != 0 {
		an = a8
		goto R
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a8)))
	an = dj
R:
	ao = an + b
	N = an
S:
	a9 = 127
	if uint32(ao) <= uint32(N) {
		k = a9
		goto d
	}
	if N&3 == 0 {
		goto T
	}
	ap = N
U:
	dl = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if -1 < dl {
		N = ap + 1
		goto S
	}
	goto b
T:
	O = N
V:
	ba = O + 4
	if uint32(ao) < uint32(ba) {
		goto W
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if dk&-2139062144 == 0 {
		O = ba
		goto V
	}
	goto b
W:
	if O == ao {
		k = a9
		goto d
	}
	ap = O
	goto U
Q:
	P = -128
	f = s
	bc = 127
X:
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(f+2))))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(f+4))))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(f+6))))
	bd = dn | do | dp | dq
	if bd&P&65535 == 0 {
		ab = P
		as = f
		ac = bc
		goto i
	}
	if P == -128 {
		goto Y
	}
	if P == -256 {
		goto b
	}
	be = 65535
	bf = -65536
	aq = f + 8
	if uint32(aa) <= uint32(aq) {
		ah = bf
		R = aq
		S = be
		goto e
	}
	ab = bf
	as = aq
	ac = be
i:
	at = as + 8
	if uint32(aa) <= uint32(at) {
		ah = ab
		R = at
		S = ac
		goto e
	}
	P = ab
	f = at
	bc = ac
	goto X
Y:
	if 256 <= uint32(bd&65535) {
		goto b
	}
	ar = f + 8
	if !(uint32(ar) < uint32(aa)) {
		ah = -256
		R = ar
		S = 255
		goto e
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(f+10))))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(f+8))))
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(f+12))))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(f+14))))
	if 256 <= uint32(dr|ds|dt|du) {
		goto b
	}
	ab = -256
	as = ar
	ac = 255
	goto i
s:
	Q = -128
	u = t
	bi = 127
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(u+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	dy = *(*int32)(unsafe.Add(a, uint32(u+8)))
	dz = *(*int32)(unsafe.Add(a, uint32(u+12)))
	au = dw | dx | dy | dz
	if au&Q == 0 {
		ad = Q
		ae = bi
		goto j
	}
	if Q == -128 {
		goto aa
	}
	if Q == -65536 {
		goto b
	}
ab:
	if 65536 <= uint32(au) {
		goto b
	}
	ad = -65536
	ae = 65535
j:
	av = u + 16
	if uint32(av) < uint32(bh) {
		Q = ad
		u = av
		bi = ae
		goto Z
	}
	bj = ad
	aw = av
	ax = ae
	goto t
aa:
	if 256 <= uint32(au) {
		goto ab
	}
	ad = -256
	ae = 255
	goto j
x:
	if az == -65536 {
		goto b
	}
	ag = -65536
	bn = 65535
	goto y
N:
	if aC == -256 {
		goto b
	}
	aj = -65536
	bt = 65535
	goto O
z:
	if 128 <= uint32(k) {
		goto ac
	}
	bw = 1
	T = 20
	ak = bw
	al = 0
	am = 64
	v = bw
g:
	if -1 < b {
		goto ad
	}
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dB, 16786371)
	a = m.M
	c = dA
	goto c
ae:
	dI = 0
	dJ = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, dJ, 16786321)
	a = m.M
	c = dI
	goto c
ac:
	aF = 28
	if !(256 <= uint32(k)) {
		bx = 1
		by = 0
		T = aF
		ak = bx
		al = by
		am = by
		v = bx
		goto g
	}
	if !(65536 <= uint32(k)) {
		bz = 0
		T = aF
		ak = bz
		al = 1
		am = bz
		v = 2
		goto g
	}
	if 1114112 <= uint32(k) {
		goto ae
	}
	aG = 0
	T = aF
	ak = aG
	al = aG
	am = aG
	v = 4
	goto g
ad:
	if !(uint32(b) < uint32(int32(uint32(T^2147483647)>>(uint(base.I32_ctz(v))%32)))) {
		dC = Fn4137(m)
		a = m.M
		c = dC
		goto c
	}
	e = Fn2372(m, T+v*(b+1))
	a = m.M
	if e == 0 {
		dD = Fn4137(m)
		a = m.M
		c = dD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20225472
	bA = *(*int32)(unsafe.Add(a, _consts[14]))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bA + 1
af:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	bB = e + 16
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dE&-256 | v<<2 | am | 32
	if !(127 < uint32(k)) {
		dF = 0
		*(*uint8)(unsafe.Add(a, uint32(e+20+b))) = uint8(dF)
		c = e
		goto c
	}
	aH = e + 28
	if ak != 0 {
		dG = 0
		*(*uint8)(unsafe.Add(a, uint32(aH+b))) = uint8(dG)
		*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
		c = e
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e+20))) = 0
	if al != 0 {
		dH = 0
		*(*uint16)(unsafe.Add(a, uint32(aH+b<<1))) = uint16(dH)
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aH+b<<2))) = 0
	c = e
	goto c
a:
	goto f
A:
	dK = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bD = dK
	goto D
B:
	bC = 20
	goto C
E:
	dL = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bG = dL
	goto H
F:
	bF = 20
	goto G
I:
	dM = base.B2i32(n != 1)
	if n != 1 {
		goto k
	}
	if w != 2 {
		goto k
	}
	if r == 0 {
		goto ag
	}
	if o&64 != 0 {
		goto ah
	}
	bJ = 28
ai:
	bK = c + bJ
aj:
	bL = 0
	if q == bL {
		goto ak
	}
	if l&64 != 0 {
		goto al
	}
	bM = 28
am:
	aI = d + bM
an:
	bN = bK + bL
	U = aI + p
	bO = U + b
	bP = U + b&-4
	if uint32(bP) <= uint32(U) {
		aK = bN
		z = U
		goto ao
	}
	x = bN
	y = U
ap:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(dP)
	bQ = 2
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	*(*uint16)(unsafe.Add(a, uint32(x+bQ))) = uint16(dQ)
	bR = 4
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(y+bQ))))
	*(*uint16)(unsafe.Add(a, uint32(x+bR))) = uint16(dR)
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	*(*uint16)(unsafe.Add(a, uint32(x+6))) = uint16(dS)
	bS = x + 8
	aJ = y + bR
	if uint32(aJ) < uint32(bP) {
		x = bS
		y = aJ
		goto ap
	}
	aK = bS
	z = aJ
ao:
	if uint32(bO) <= uint32(z) {
		goto a
	}
	bT = b + p + aI
	bU = (bT - z) & 7
	if bU != 0 {
		goto aq
	}
	bZ = z
	b0 = aK
ar:
	if 4294967288 < uint32(z-bT) {
		goto a
	}
	g = bZ
	h = b0
as:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(dU)
	b1 = 2
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	*(*uint16)(unsafe.Add(a, uint32(h+b1))) = uint16(dV)
	b2 = 4
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(g+b1))))
	*(*uint16)(unsafe.Add(a, uint32(h+b2))) = uint16(dW)
	b3 = 6
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	*(*uint16)(unsafe.Add(a, uint32(h+b3))) = uint16(dX)
	b4 = 8
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(g+b2))))
	*(*uint16)(unsafe.Add(a, uint32(h+b4))) = uint16(dY)
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(dZ)
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+b3))))
	*(*uint16)(unsafe.Add(a, uint32(h+12))) = uint16(d0)
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	*(*uint16)(unsafe.Add(a, uint32(h+14))) = uint16(d1)
	b5 = g + b4
	if uint32(b5) < uint32(bO) {
		g = b5
		h = h + 16
		goto as
	}
	goto a
k:
	if n != 1 {
		goto l
	}
	if w != 4 {
		goto l
	}
	if r == 0 {
		goto at
	}
	if o&64 != 0 {
		goto au
	}
	b6 = 28
av:
	b7 = c + b6
aw:
	b8 = 0
	if q == b8 {
		goto ax
	}
	if l&64 != 0 {
		goto ay
	}
	b9 = 28
az:
	aN = d + b9
aA:
	ca = b7 + b8
	V = aN + p
	cb = V + b
	cc = V + b&-4
	if uint32(cc) <= uint32(V) {
		aP = ca
		C = V
		goto aB
	}
	A = ca
	B = V
aC:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	cd = 4
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	*(*int32)(unsafe.Add(a, uint32(A+cd))) = d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	*(*int32)(unsafe.Add(a, uint32(A+8))) = d6
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	*(*int32)(unsafe.Add(a, uint32(A+12))) = d7
	ce = A + 16
	aO = B + cd
	if uint32(aO) < uint32(cc) {
		A = ce
		B = aO
		goto aC
	}
	aP = ce
	C = aO
aB:
	if uint32(cb) <= uint32(C) {
		goto a
	}
	cf = b + p + aN
	cg = (cf - C) & 7
	if cg != 0 {
		goto aD
	}
	cl = C
	cm = aP
aE:
	if 4294967288 < uint32(C-cf) {
		goto a
	}
	i = cl
	j = cm
aF:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	cn = 4
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	*(*int32)(unsafe.Add(a, uint32(j+cn))) = ea
	co = 8
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	*(*int32)(unsafe.Add(a, uint32(j+co))) = eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ec
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(i+cn))))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = ed
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*int32)(unsafe.Add(a, uint32(j+20))) = ee
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	*(*int32)(unsafe.Add(a, uint32(j+24))) = ef
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*int32)(unsafe.Add(a, uint32(j+28))) = eg
	cp = i + co
	if uint32(cp) < uint32(cb) {
		i = cp
		j = j + 32
		goto aF
	}
	goto a
ag:
	dN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bK = dN
	goto aj
ah:
	bJ = 20
	goto ai
ak:
	dO = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aI = dO
	goto an
al:
	bM = 20
	goto am
aq:
	aL = z
	aM = aK
	bV = bU
aG:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(dT)
	bW = aM + 2
	bX = aL + 1
	bY = bV + -1
	if bY != 0 {
		aL = bX
		aM = bW
		bV = bY
		goto aG
	}
	bZ = bX
	b0 = bW
	goto ar
l:
	if n != 2 {
		goto m
	}
	if w != 4 {
		goto m
	}
	if r == 0 {
		goto aH
	}
	if o&64 != 0 {
		goto aI
	}
	cq = 28
aJ:
	cr = c + cq
aK:
	cs = 0
	if q == cs {
		goto aL
	}
	if l&64 != 0 {
		goto aM
	}
	ct = 28
aN:
	cu = d + ct
aO:
	cv = cr + cs
	cw = 1
	W = cu + 0
	cx = W + b<<(uint(cw)%32)
	cy = W + b&2147483644<<(uint(cw)%32)
	if uint32(cy) <= uint32(W) {
		cC = cv
		aT = W
		goto aP
	}
	D = cv
	E = W
aQ:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	*(*int32)(unsafe.Add(a, uint32(D))) = ej
	cz = 4
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(E+2))))
	*(*int32)(unsafe.Add(a, uint32(D+cz))) = ek
	cA = 8
	el = int32(*(*uint16)(unsafe.Add(a, uint32(E+cz))))
	*(*int32)(unsafe.Add(a, uint32(D+cA))) = el
	em = int32(*(*uint16)(unsafe.Add(a, uint32(E+6))))
	*(*int32)(unsafe.Add(a, uint32(D+12))) = em
	cB = D + 16
	aS = E + cA
	if uint32(aS) < uint32(cy) {
		D = cB
		E = aS
		goto aQ
	}
	cC = cB
	aT = aS
aP:
	if uint32(cx) <= uint32(aT) {
		goto a
	}
	aU = cC
	aV = aT
aR:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	*(*int32)(unsafe.Add(a, uint32(aU))) = en
	cD = aV + 2
	if uint32(cD) < uint32(cx) {
		aU = aU + 4
		aV = cD
		goto aR
	}
	goto a
at:
	d2 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	b7 = d2
	goto aw
au:
	b6 = 20
	goto av
ax:
	d3 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aN = d3
	goto aA
ay:
	b9 = 20
	goto az
aD:
	aQ = C
	aR = aP
	ch = cg
aS:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*int32)(unsafe.Add(a, uint32(aR))) = d8
	ci = aR + 4
	cj = aQ + 1
	ck = ch + -1
	if ck != 0 {
		aQ = cj
		aR = ci
		ch = ck
		goto aS
	}
	cl = cj
	cm = ci
	goto aE
m:
	if n != 2 {
		goto n
	}
	if w != 1 {
		goto n
	}
	if r == 0 {
		goto aT
	}
	if o&64 != 0 {
		goto aU
	}
	cE = 28
aV:
	cF = c + cE
aW:
	if q == 0 {
		goto aX
	}
	if l&64 != 0 {
		goto aY
	}
	cG = 28
aZ:
	cH = d + cG
a0:
	cI = cF + p
	cJ = 1
	X = cH + 0
	cK = X + b<<(uint(cJ)%32)
	cL = X + b&2147483644<<(uint(cJ)%32)
	if uint32(cL) <= uint32(X) {
		cP = cI
		aX = X
		goto a1
	}
	F = cI
	G = X
a2:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(eq)
	cM = 2
	er = int32(*(*uint8)(unsafe.Add(a, uint32(G+cM))))
	*(*uint8)(unsafe.Add(a, uint32(F+1))) = uint8(er)
	cN = 4
	es = int32(*(*uint8)(unsafe.Add(a, uint32(G+cN))))
	*(*uint8)(unsafe.Add(a, uint32(F+cM))) = uint8(es)
	et = int32(*(*uint8)(unsafe.Add(a, uint32(G+6))))
	*(*uint8)(unsafe.Add(a, uint32(F+3))) = uint8(et)
	cO = F + cN
	aW = G + 8
	if uint32(aW) < uint32(cL) {
		F = cO
		G = aW
		goto a2
	}
	cP = cO
	aX = aW
a1:
	if uint32(cK) <= uint32(aX) {
		goto a
	}
	aY = cP
	aZ = aX
a3:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(eu)
	cQ = aZ + 2
	if uint32(cQ) < uint32(cK) {
		aY = aY + 1
		aZ = cQ
		goto a3
	}
	goto a
aH:
	eh = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cr = eh
	goto aK
aI:
	cq = 20
	goto aJ
aL:
	ei = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cu = ei
	goto aO
aM:
	ct = 20
	goto aN
n:
	if n != 4 {
		goto o
	}
	if w != 1 {
		goto o
	}
	if r == 0 {
		goto a4
	}
	if o&64 != 0 {
		goto a5
	}
	cR = 28
a6:
	cS = c + cR
a7:
	if q == 0 {
		goto a8
	}
	if l&64 != 0 {
		goto a9
	}
	cT = 28
ba:
	cU = d + cT
bb:
	cV = cS + p
	cW = 2
	Y = cU + 0
	cX = Y + b<<(uint(cW)%32)
	cY = Y + b&1073741820<<(uint(cW)%32)
	if uint32(cY) <= uint32(Y) {
		c1 = cV
		a1 = Y
		goto bc
	}
	H = cV
	I = Y
bd:
	ex = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ex)
	cZ = 4
	ey = *(*int32)(unsafe.Add(a, uint32(I+cZ)))
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(I+8)))
	*(*uint8)(unsafe.Add(a, uint32(H+2))) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(eA)
	c0 = H + cZ
	a0 = I + 16
	if uint32(a0) < uint32(cY) {
		H = c0
		I = a0
		goto bd
	}
	c1 = c0
	a1 = a0
bc:
	if uint32(cX) <= uint32(a1) {
		goto a
	}
	a2 = c1
	a3 = a1
be:
	eB = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(eB)
	c2 = a3 + 4
	if uint32(c2) < uint32(cX) {
		a2 = a2 + 1
		a3 = c2
		goto be
	}
	goto a
aT:
	eo = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cF = eo
	goto aW
aU:
	cE = 20
	goto aV
aX:
	ep = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cH = ep
	goto a0
aY:
	cG = 20
	goto aZ
o:
	if r == 0 {
		goto bf
	}
	if o&64 != 0 {
		goto bg
	}
	c3 = 28
bh:
	c4 = c + c3
bi:
	c5 = 0
	if q == c5 {
		goto bj
	}
	if l&64 != 0 {
		goto bk
	}
	c6 = 28
bl:
	c7 = d + c6
bm:
	c8 = c4 + c5
	c9 = 2
	Z = c7 + 0
	da = Z + b<<(uint(c9)%32)
	db = Z + b&1073741820<<(uint(c9)%32)
	if uint32(db) <= uint32(Z) {
		df = c8
		a5 = Z
		goto bn
	}
	J = c8
	K = Z
bo:
	eE = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(eE)
	dc = 4
	eF = *(*int32)(unsafe.Add(a, uint32(K+dc)))
	*(*uint16)(unsafe.Add(a, uint32(J+2))) = uint16(eF)
	dd = 8
	eG = *(*int32)(unsafe.Add(a, uint32(K+dd)))
	*(*uint16)(unsafe.Add(a, uint32(J+dc))) = uint16(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*uint16)(unsafe.Add(a, uint32(J+6))) = uint16(eH)
	de = J + dd
	a4 = K + 16
	if uint32(a4) < uint32(db) {
		J = de
		K = a4
		goto bo
	}
	df = de
	a5 = a4
bn:
	if uint32(da) <= uint32(a5) {
		goto a
	}
	a6 = df
	a7 = a5
bp:
	eI = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(eI)
	dg = a7 + 4
	if uint32(dg) < uint32(da) {
		a6 = a6 + 2
		a7 = dg
		goto bp
	}
	goto a
a4:
	ev = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cS = ev
	goto a7
a5:
	cR = 20
	goto a6
a8:
	ew = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cU = ew
	goto bb
a9:
	cT = 20
	goto ba
bf:
	eC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	c4 = eC
	goto bi
bg:
	c3 = 20
	goto bh
bj:
	eD = *(*int32)(unsafe.Add(a, uint32(d+28)))
	c7 = eD
	goto bm
bk:
	c6 = 20
	goto bl
}
func Fn3919(m *base.Module, l0 int32) {
	a := m.M
	var r, b, s, t, u, c, v, w, d, x, y, z, e, A, B, C int32
	var f, D, E, F, g, G, H, I, h, J, K, L, i, N, O, P int32
	var j, Q, R, S, k, T, U, V, l, W, X, Y, n, Z, aa, ab int32
	var o, ac, ad, ae, p, af, ag, ah, q, ai, aj int32
	r = l0 + 28
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = t
			if t != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	u = l0 + 32
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = y
			if y != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	z = l0 + 720
	e = *(*int32)(unsafe.Add(a, uint32(z)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = B
			if B != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	C = l0 + 724
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = E
			if E != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	F = l0 + 728
	g = *(*int32)(unsafe.Add(a, uint32(F)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = H
			if H != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	I = l0 + 732
	h = *(*int32)(unsafe.Add(a, uint32(I)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(I))) = 0
		J = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = K
			if K != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	L = l0 + 736
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(L))) = 0
		N = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = O
			if O != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	P = l0 + 744
	j = *(*int32)(unsafe.Add(a, uint32(P)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(P))) = 0
		Q = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = R
			if R != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	S = l0 + 740
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(S))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = U
			if U != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	V = l0 + 748
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(V))) = 0
		W = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = X
			if X != 0 {
			} else {
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	Y = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(Y))) = 0
		Z = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aa
			if aa != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	ab = l0 + 12
	o = *(*int32)(unsafe.Add(a, uint32(ab)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ab))) = 0
		ac = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ad
			if ad != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	ae = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(ae)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ae))) = 0
		af = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = ag
			if ag != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
	}
	ah = l0 + 20
	q = *(*int32)(unsafe.Add(a, uint32(ah)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ah))) = 0
		ai = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < ai {
		} else {
			aj = ai + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = aj
			if aj != 0 {
			} else {
				Fn2144(m, q)
				a = m.M
			}
		}
	}
	Fn2365(m, l0)
	a = m.M
	return
}
func Fn4512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ak, f, al, am, an, ao, ap, i, aq, ar, as, j, h, b, k, l int32
	var at, n, o, d, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, e, c, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, g int32
	_, _, _ = ap, as, aM
	ak = m.G0
	f = ak - 32
	m.G0 = f
	al = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if al < am {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	ap = Fn4103(m, ao, 17049414, f+16)
	a = m.M
	g = -1
a:
	m.G0 = f + 32
	return g
b:
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	if 5 < l1 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+l1<<2)+uint32(_consts[16])))
	if aq == 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = l1
		ar = *(*int32)(unsafe.Add(a, _consts[7]))
		as = Fn4103(m, ar, 16915105, f)
		a = m.M
		g = -1
		goto a
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if j != 0 {
		b = j
		goto d
	}
	h = Fn2362(m, 84)
	a = m.M
	if h == 0 {
		goto e
	}
	base.MemoryFill(m, h, int32(0), int32(84))
	*(*int32)(unsafe.Add(a, uint32(l0+112))) = h
	b = h
d:
	k = 2
	l = l1 << (uint(k) % 32)
	at = *(*int32)(unsafe.Add(a, uint32(i+l)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b+l+36))) = at
	n = 0
	o = 1
	d = o << (uint(l1) % 32)
	p = b + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if d&q != 0 {
		goto f
	}
	r = n
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = b + 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if d&u != 0 {
		goto h
	}
	v = 0
i:
	w = b + 3
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if d&x != 0 {
		goto j
	}
	y = 0
k:
	z = b + 4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if d&A != 0 {
		goto l
	}
	B = 0
m:
	C = b + 5
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if d&D != 0 {
		goto n
	}
	E = 0
o:
	F = b + 6
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if d&G != 0 {
		goto p
	}
	H = 0
q:
	I = b + 7
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if d&J != 0 {
		goto r
	}
	K = 0
s:
	L = b + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if d&N != 0 {
		goto t
	}
	O = 0
u:
	P = b + 9
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if d&Q != 0 {
		goto v
	}
	R = 0
w:
	S = b + 10
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if d&T != 0 {
		goto x
	}
	U = 0
y:
	V = b + 11
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if d&W != 0 {
		goto z
	}
	X = 0
A:
	Y = b + 12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if d&Z != 0 {
		goto B
	}
	aa = 0
C:
	ab = b + 13
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if d&ac != 0 {
		goto D
	}
	ad = 0
E:
	ae = b + 14
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if d&af != 0 {
		goto F
	}
	ag = 0
G:
	ah = b + 15
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if d&ai != 0 {
		goto H
	}
	aj = 0
I:
	if r|int32(uint32(s)>>(uint(l1)%32))&1|v|y|B|E|H|K|O|R|U|X|aa|ad|ag|aj == l2 {
		g = n
		goto a
	}
	e = int32(int64(d) ^ int64(int32(-1)))
	c = 1
	au = int32(int64(s&e) | int64(l2&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	av = int32(int64(ai&e) | int64(int32(uint32(l2)>>15)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(av)
	aw = int32(int64(af&e) | int64(int32(uint32(l2)>>14)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(aw)
	ax = int32(int64(ac&e) | int64(int32(uint32(l2)>>13)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(ax)
	ay = int32(int64(Z&e) | int64(int32(uint32(l2)>>12)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ay)
	az = int32(int64(W&e) | int64(int32(uint32(l2)>>11)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(az)
	aA = int32(int64(T&e) | int64(int32(uint32(l2)>>10)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aA)
	aB = int32(int64(Q&e) | int64(int32(uint32(l2)>>9)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(aB)
	aC = int32(int64(N&e) | int64(int32(uint32(l2)>>8)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aC)
	aD = int32(int64(J&e) | int64(int32(uint32(l2)>>7)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aD)
	aE = int32(int64(G&e) | int64(int32(uint32(l2)>>6)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aE)
	aF = int32(int64(D&e) | int64(int32(uint32(l2)>>5)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aF)
	aG = int32(int64(A&e) | int64(int32(uint32(l2)>>4)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aG)
	aH = int32(int64(x&e) | int64(int32(uint32(l2)>>3)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aH)
	aI = int32(int64(u&e) | int64(int32(uint32(l2)>>2)&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aI)
	aJ = int32(int64(q&e) | int64(int32(uint32(l2)>>(uint(c)%32))&c<<(uint(l1)%32)))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aJ)
	aK = Fn4510(m, l0, i)
	a = m.M
	g = aK
	goto a
e:
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = Fn1132(m, aL)
	a = m.M
	g = -1
	goto a
f:
	r = k
	goto g
h:
	v = 4
	goto i
j:
	y = 8
	goto k
l:
	B = 16
	goto m
n:
	E = 32
	goto o
p:
	H = 64
	goto q
r:
	K = 128
	goto s
t:
	O = 256
	goto u
v:
	R = 512
	goto w
x:
	U = 1024
	goto y
z:
	X = 2048
	goto A
B:
	aa = 4096
	goto C
D:
	ad = 8192
	goto E
F:
	ag = 16384
	goto G
H:
	aj = 32768
	goto I
}
func Fn4593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, a5, x, g, y, a6, a7, z, a8, a9, K, ba, bb, A, L, bc int32
	var N, O, P, Q, R, e, bd, be, r, s, bf, bg, S, T, B, k int32
	var U, V, W, X, Y, C, Z, bh, aa, bi, d, D, ab, ac, l, E int32
	var ad, bj, ae, bk, af, ag, bl, ah, n, F, ai, bm, aj, ak, bn, al int32
	var bo, am, bp, an, G, H, ao, bq, br, ap, aq, bs, ar, b, as, at int32
	var c, bt, au, bu, bv, av, bw, aw, bx, ax, by, ay, bz, az, bA, aA int32
	var bB, aB, bC, aC, bD, aD, bE, aE, bF, aF, bG, aG, bH, aH, bI, aI int32
	var aJ, aK, aL, bJ, bK, t, bL, aM, aN, aO, o, h, bM, aP, aQ, I int32
	var aR, aS, bN, u, bO, aT, aU, aV, p, i, bP, aW, bQ, aX, J, aY int32
	var aZ, a0, bR, v, bS, a1, a2, a3, q, j, bT, a4, f int32
	_, _, _, _, _, _, _, _, _, _, _ = bb, bc, bK, bL, bM, bN, bO, bP, bR, bS, bT
	w = 0
	a5 = m.G0
	x = 16
	g = a5 - x
	m.G0 = g
	y = -1
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = m.G0
	z = a7 - x
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	a8 = Fn5018(m, a6, 16936596, w, w)
	a = m.M
	m.G0 = z + x
	if a8 < 0 {
		f = y
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))))
	if a9 == 4 {
		goto n
	}
	K = 0
	ba = Fn4604(m, l0+114053, 1894, K)
	a = m.M
	if ba < K {
		f = y
		goto a
	}
n:
	bb = 920
	A = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if A != 0 {
		goto o
	}
	L = 1
p:
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(L)
	if A == 0 {
		goto q
	}
	bc = Fn4595(m, 20243960, -1, 0)
	a = m.M
q:
	N = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if N != 0 {
		goto r
	}
	e = 0
s:
	if e != 0 {
		goto t
	}
	d = 20309452
c:
	if d == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if D == 0 {
		goto e
	}
	ab = 0
	ac = base.B2i32(l1 != ab)
	if l2 == ab {
		goto v
	}
	l = D
	E = e<<2 + d + 12
w:
	ad = l + 76
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = l1
	ae = l + 84
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < af {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = af + 1
x:
	*(*int32)(unsafe.Add(a, uint32(ae))) = l2
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	ag = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19]))) = ac - base.B2i32(bj != 0) + bl
	ah = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ah != 0 {
		l = ah
		E = E + -4
		goto w
	}
e:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if bp == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+3696)))
	if an == 0 {
		goto d
	}
	G = an
y:
	H = *(*int32)(unsafe.Add(a, uint32(G+56)))
	if H == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(H+24)))
	if ao == 0 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ao+25))))
	if bq == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ap = br & -2
	aq = g + 12
	bs = m.G0
	ar = bs - 16
	m.G0 = ar
	b = *(*int32)(unsafe.Add(a, uint32(ap+112)))
	if b != 0 {
		goto z
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = as
	aJ = as
A:
	m.G0 = ar + 16
	if aJ <= -1 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aK&64 != 0 {
		goto b
	}
	aL = aK | 64
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aL
	bJ = Fn4512(m, ap, 7, aL)
	a = m.M
	if bJ == 0 {
		goto b
	}
B:
	bK = 920
	t = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bL = base.B2i32(t == 1)
	if t == 1 {
		goto C
	}
	aM = t
D:
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(aM)
	if t == 1 {
		goto f
	}
	aN = 20243960
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aO&1 == 0 {
		goto g
	}
	o = aO
E:
	if o&2 == 0 {
		goto F
	}
	Fn4674(m, aN, 1904, aN)
	a = m.M
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		f = -1
		goto a
	}
	I = -1
	aR = aQ + I
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		f = I
		goto a
	}
	a0 = I
G:
	Fn2144(m, d)
	a = m.M
	f = a0
a:
	m.G0 = g + 16
	return f
o:
	L = A
	goto p
r:
	O = N
	P = 0
H:
	Q = P + 1
	R = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if R != 0 {
		O = R
		P = Q
		goto H
	}
	e = Q
	goto s
u:
	bR = 920
	v = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bS = base.B2i32(v == 1)
	if v == 1 {
		goto I
	}
	a1 = v
J:
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(a1)
	if v == 1 {
		goto h
	}
	a2 = 20243960
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if a3&1 == 0 {
		goto i
	}
	q = a3
K:
	if q&2 == 0 {
		goto L
	}
	Fn4674(m, a2, 1904, a2)
	a = m.M
h:
	f = y
	goto a
t:
	if !(-1 < e) {
		Fn4147(m, 16960884, 40)
		a = m.M
		d = 0
		goto c
	}
	if 20 < uint32(e) {
		goto M
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	r = be + e<<3
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	if s == bd {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20]))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21]))) = bg + -1
	Fn2197(m, s)
	a = m.M
	B = s
N:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = -1
	k = B
O:
	U = e << 2
	if U == 0 {
		goto P
	}
	base.MemoryFill(m, k+16, int32(0), U)
P:
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = *(*int32)(unsafe.Add(a, uint32(V+3836)))
	X = W + 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	C = k + -8
	*(*int32)(unsafe.Add(a, uint32(Y))) = C
	Z = k + -4
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y | bh&3
	aa = V + 3824
	bi = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bi + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	d = k
	goto c
k:
	d = 0
	goto c
Q:
	T = Fn4137(m)
	a = m.M
	if T != 0 {
		k = T
		goto O
	}
	goto k
j:
	S = Fn4222(m, 20216096, e)
	a = m.M
	if S != 0 {
		B = S
		goto N
	}
	goto k
M:
	if 536870907 < uint32(e) {
		goto Q
	}
	goto j
v:
	n = D
	F = e<<2 + d + 12
R:
	ai = n + 84
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	ak = n + 76
	bn = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = l1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	al = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[19]))) = ac - base.B2i32(bn != aj) + bo
	am = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if am != 0 {
		n = am
		F = F + -4
		goto R
	}
	goto e
d:
	bN = 920
	u = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bO = base.B2i32(u == 1)
	if u == 1 {
		goto S
	}
	aT = u
T:
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(aT)
	if u == 1 {
		goto l
	}
	aU = 20243960
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if aV&1 == 0 {
		goto m
	}
	p = aV
U:
	if p&2 == 0 {
		goto V
	}
	Fn4674(m, aU, 1904, aU)
	a = m.M
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if bQ != 0 {
		goto W
	}
	aX = 0
X:
	J = Fn4511(m, 7, aX)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		f = J
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		f = J
		goto a
	}
	a0 = J
	goto G
b:
	aS = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if aS != 0 {
		G = aS
		goto y
	}
	goto d
z:
	at = 0
	c = 128
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if c&bt != 0 {
		goto Y
	}
	au = at
Z:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c&bv != 0 {
		goto aa
	}
	av = 0
ab:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if c&bw != 0 {
		goto ac
	}
	aw = 0
ad:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if c&bx != 0 {
		goto ae
	}
	ax = 0
af:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if c&by != 0 {
		goto ag
	}
	ay = 0
ah:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if c&bz != 0 {
		goto ai
	}
	az = 0
aj:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if c&bA != 0 {
		goto ak
	}
	aA = 0
al:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if c&bB != 0 {
		goto am
	}
	aB = 0
an:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if c&bC != 0 {
		goto ao
	}
	aC = 0
ap:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c&bD != 0 {
		goto aq
	}
	aD = 0
ar:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if c&bE != 0 {
		goto as
	}
	aE = 0
at:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if c&bF != 0 {
		goto au
	}
	aF = 0
av:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if c&bG != 0 {
		goto aw
	}
	aG = 0
ax:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if c&bH != 0 {
		goto ay
	}
	aH = 0
az:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if c&bI != 0 {
		goto aA
	}
	aI = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(aq))) = au | int32(uint32(bu)>>7)&1 | av | aw | ax | ay | az | aA | aB | aC | aD | aE | aF | aG | aH | aI
	aJ = at
	goto A
Y:
	au = 2
	goto Z
aa:
	av = 4
	goto ab
ac:
	aw = 8
	goto ad
ae:
	ax = 16
	goto af
ag:
	ay = 32
	goto ah
ai:
	az = 64
	goto aj
ak:
	aA = 128
	goto al
am:
	aB = 256
	goto an
ao:
	aC = 512
	goto ap
aq:
	aD = 1024
	goto ar
as:
	aE = 2048
	goto at
au:
	aF = 4096
	goto av
aw:
	aG = 8192
	goto ax
ay:
	aH = 16384
	goto az
aA:
	aI = 32768
	goto aB
C:
	aM = 0
	goto D
g:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	goto g
F:
	h = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bM = base.B2i32(h == o&255)
	if h == o&255 {
		goto aD
	}
	aP = h
aE:
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(aP)
	if h == o&255 {
		goto f
	}
	if h&1 != 0 {
		o = h
		goto E
	}
	goto aC
aD:
	aP = 0
	goto aE
S:
	aT = 0
	goto T
m:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	goto m
V:
	i = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bP = base.B2i32(i == p&255)
	if i == p&255 {
		goto aG
	}
	aW = i
aH:
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(aW)
	if i == p&255 {
		goto l
	}
	if i&1 != 0 {
		p = i
		goto U
	}
	goto aF
aG:
	aW = 0
	goto aH
W:
	aX = 27823
	goto X
I:
	a1 = 0
	goto J
i:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	goto i
L:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	bT = base.B2i32(j == q&255)
	if j == q&255 {
		goto aJ
	}
	a4 = j
aK:
	*(*uint8)(unsafe.Add(a, _consts[18])) = uint8(a4)
	if j == q&255 {
		goto h
	}
	if j&1 != 0 {
		q = j
		goto K
	}
	goto aI
aJ:
	a4 = 0
	goto aK
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, l, n, an, o, D, E, F, c, g, f, G, H, p, ao, q int32
	var I, r, ap, aq, J, K, L, ar, as, N, O, P, at, au, Q, s int32
	var R, av, aw, S, T, t, ax, U, V, ay, az, W, X, u, aA, Y int32
	var Z, aB, aC, aa, ab, v, aD, w, ac, aE, aF, ad, d, b, ae, h int32
	var af, ag, ah, aG, x, i, j, k, aH, ai, y, z, aI, aj, ak, A int32
	var al, B, aJ, aK, am, e int32
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C != 0 {
		goto e
	}
	c = l0
	g = 0
f:
	switch l2 {
	case 0:
		goto g
	default:
	case 2:
		goto h
	case 8:
		goto i
	case 16:
		goto j
	}
	if uint32(l2+-37) < 4294967261 {
		goto k
	}
	d = c
	b = l2
a:
	ae = d + -1
l:
	h = ae + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af == 48 {
		ae = h
		goto l
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[22]))))
	if uint32(b) <= uint32(ag) {
		ak = h
		A = 0
		goto m
	}
	ah = b << 2
	aG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[23])))
	x = h
	i = aG
	j = 0
	k = ag
n:
	if i < 1 {
		goto o
	}
	y = k + j*b
p:
	z = x + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[22]))))
	if uint32(aj) < uint32(b) {
		x = z
		i = i + -1
		j = y
		k = aj
		goto n
	}
	ak = z
	A = y
m:
	if l1 == 0 {
		e = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak
	return A
e:
	l = l0
	n = C
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n&255<<2)+uint32(_consts[24]))))
	if an&8 == 0 {
		E = l
		F = n
		goto r
	}
	o = l + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if D != 0 {
		l = o
		n = D
		goto q
	}
	E = o
	F = 0
r:
	c = E
	g = base.B2i32(F&255 == 48)
	goto f
b:
	return e
k:
	am = 0
	if l1 == am {
		e = am
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 0
h:
	ab = 2
	if g == 0 {
		d = c
		b = ab
		goto a
	}
	v = c + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aD|32 == 98 {
		goto s
	}
	d = v
	b = ab
	goto a
i:
	X = 8
	if g == 0 {
		d = c
		b = X
		goto a
	}
	u = c + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aA|32 == 111 {
		goto t
	}
	d = u
	b = X
	goto a
j:
	T = 16
	if g == 0 {
		d = c
		b = T
		goto a
	}
	t = c + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ax|32 == 120 {
		goto u
	}
	d = t
	b = T
	goto a
g:
	if g == 0 {
		d = c
		b = 10
		goto a
	}
	f = c + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch G + -66 {
	case 0, 32:
		goto v
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		q = f
		goto d
	case 13, 45:
		goto w
	case 22, 54:
		goto x
	default:
	}
	if G != 48 {
		q = f
		goto d
	}
	H = f
y:
	p = H + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ao == 48 {
		H = p
		goto y
	}
	q = p
d:
	I = q + -1
z:
	r = I + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap<<2)+uint32(_consts[24]))))
	if aq&8 != 0 {
		I = r
		goto z
	}
	J = 0
	if l1 == J {
		e = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	return 0
v:
	s = 2
	R = c + s
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[22]))))
	if uint32(aw) < uint32(s) {
		d = R
		b = s
		goto a
	}
	S = 0
	if l1 == S {
		e = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return 0
w:
	O = 8
	P = c + 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[22]))))
	if uint32(au) < uint32(O) {
		d = P
		b = O
		goto a
	}
	Q = 0
	if l1 == Q {
		e = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return 0
x:
	K = 16
	L = c + 2
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[22]))))
	if uint32(as) < uint32(K) {
		d = L
		b = K
		goto a
	}
	N = 0
	if l1 == N {
		e = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return 0
u:
	U = 16
	V = c + 2
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[22]))))
	if uint32(az) < uint32(U) {
		d = V
		b = U
		goto a
	}
	W = 0
	if l1 == W {
		e = W
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	return 0
t:
	Y = 8
	Z = c + 2
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[22]))))
	if uint32(aC) < uint32(Y) {
		d = Z
		b = Y
		goto a
	}
	aa = 0
	if l1 == aa {
		e = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	return 0
s:
	w = 2
	ac = c + w
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[22]))))
	if uint32(aF) < uint32(w) {
		d = ac
		b = w
		goto a
	}
	ad = 0
	if l1 == ad {
		e = ad
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	return 0
c:
	if l1 == 0 {
		goto A
	}
	al = x + -1
B:
	B = al + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[22]))))
	if uint32(aK) < uint32(b) {
		al = B
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
A:
	*(*int32)(unsafe.Add(a, _consts[25])) = 68
	e = -1
	goto b
o:
	if i < 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[26])))
	if uint32(aH) < uint32(j) {
		goto c
	}
	ai = k + j*b
	if uint32(ai) < uint32(k) {
		goto c
	}
	y = ai
	goto p
}
func Fn4719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, be, bf, bg, bh, R, x, bi, bj, p, bk, bl, bm, bn, bo int32
	var bp, bq, S, br, bs, bt, T, bu, bv, bw, y, bx, by, q, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, C, bI, U, V, W, X, Y, Z, bJ int32
	var e, aa, bK, c, bL, bM, bN, bO, ab, bP, bQ, bR, ac, bS, bT, ad int32
	var bU, bV, ae, bW, bX, bY, f, af, bZ, d, b0, b1, b2, b3, ag, b4 int32
	var b5, b6, ah, b7, b8, ai, b9, ca, aj, cb, ak, cc, cd, ce, al, am int32
	var k, i, an, D, cf, l, r, ao, z, s, cg, ch, ap, aq, ar, ci int32
	var cj, ck, as, at, au, av, aw, cl, cm, ax, cn, co, ay, az, cp, aA int32
	var aB, aC, E, A, aD, j, F, aE, cq, n, t, aF, B, u, cr, cs int32
	var aG, aH, aI, ct, cu, cv, aJ, aK, aL, aM, aN, cw, cx, aO, cy, cz int32
	var aP, cA, aQ, aR, cB, cC, cD, aS, cE, o, cF, cG, h, cH, g, cI int32
	var aT, cJ, cK, cL, cM, aU, G, aV, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var v, cV, aW, cW, cX, cY, w, cZ, c0, c1, H, I, J, K, L, N int32
	var O, P int32
	var c2, c3, aX, aY, c4, c5, aZ, c6, c7, a0, a1, c8, c9, a2, da, db int64
	var dc, dd, de, df, a3, dg, dh, a4, di, dj, dk, dl, dm, dn, a5, Q int64
	var a6, a7, a8, a9, ba, do, dp, dq, dr, ds, dt, bb, bc int64
	bd = m.G0
	b = bd - 368
	m.G0 = b
	if l1 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16986361
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16905267
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	m.G0 = b + 368
	return
t:
	be = 0
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bf == be {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
v:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aY
w:
	bH = *(*int32)(unsafe.Add(a, _consts[28]))
	if bH != 0 {
		goto h
	}
	C = b + 16
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch bI + -2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(C))) = 1
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b+44))) = V
	*(*int32)(unsafe.Add(a, uint32(b+32))) = V
	*(*int64)(unsafe.Add(a, uint32(b+24))) = -1
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b+36))) = 0
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if W == -1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
z:
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if X == -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = X
A:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Y == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Y
B:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if Z == -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if bJ != 0 {
		goto D
	}
	e = b + 320
	aa = b + 16
	bK = m.G0
	c = bK - 80
	m.G0 = c
	if aa != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16986358
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16786662
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
a:
	m.G0 = c + 80
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if ak == 0 {
		goto h
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+324))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+332))
	L = cc
	N = ak
	O = ce
	P = cd
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l0))) = N
	goto d
h:
	al = 0
	base.MemoryFill(m, b+40, al, int32(268))
	Q = -1
	*(*int64)(unsafe.Add(a, uint32(b+44))) = Q
	am = -1
	*(*int32)(unsafe.Add(a, uint32(b+36))) = am
	a6 = 8589934591
	*(*int64)(unsafe.Add(a, uint32(b+28))) = a6
	*(*int64)(unsafe.Add(a, uint32(b+52))) = Q
	*(*int64)(unsafe.Add(a, uint32(b+308))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b+316))) = al
	*(*int32)(unsafe.Add(a, uint32(b+208))) = am
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b+200))) = k
	*(*int64)(unsafe.Add(a, uint32(b+220))) = Q
	*(*int64)(unsafe.Add(a, uint32(b+60))) = a6
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b+148))) = a7
	*(*int32)(unsafe.Add(a, uint32(b+136))) = k
	a8 = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b+20))) = a8
	*(*int64)(unsafe.Add(a, uint32(b+156))) = a7
	*(*int64)(unsafe.Add(a, uint32(b+172))) = a8
	*(*int32)(unsafe.Add(a, uint32(b+228))) = k
	*(*int32)(unsafe.Add(a, uint32(b+184))) = k
	*(*int32)(unsafe.Add(a, uint32(b+164))) = k
	*(*int32)(unsafe.Add(a, uint32(b+180))) = k
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+100))) = k
	i = b + 352
	an = 16
	D = b + an
	cf = m.G0
	l = cf - an
	m.G0 = l
	Fn4467(m, D)
	a = m.M
	r = 17280724
F:
	ao = *(*int32)(unsafe.Add(a, uint32(r+-32)))
	z = l1 + ao
	s = D + ao
	cg = *(*int32)(unsafe.Add(a, uint32(r+-28)))
	switch cg {
	default:
	case 2:
		goto G
	case 4, 5, 6, 7, 8, 9:
		goto H
	case 10, 11:
		goto I
	case 12:
		goto J
	}
	cm = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
e:
	co = *(*int32)(unsafe.Add(a, uint32(r)))
	if co != 0 {
		r = r + 36
		goto F
	}
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(i))) = a9
l:
	m.G0 = l + 16
	ay = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if ay != 0 {
		w = ay
		goto c
	}
	Fn4480(m, b+352, b+16, 0)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if az != 0 {
		w = az
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, _consts[29]))
	if cp == 0 {
		goto K
	}
	aA = 0
	aB = 1
	aC = 16916078
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if E != 0 {
		goto L
	}
	H = aC
	I = aB
	J = aA
	K = 16914486
m:
	Fn4467(m, b+16)
	a = m.M
	L = H
	N = I
	O = J
	P = K
	goto k
M:
	bv = 0
	bw = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bw)
	y = b + 352
	bx = 20243040
	by = m.G0
	q = by - 16
	m.G0 = q
	bz = *(*int32)(unsafe.Add(a, _consts[30]))
	bA = *(*int32)(unsafe.Add(a, _consts[31]))
	bB = *(*int32)(unsafe.Add(a, _consts[32]))
	bC = *(*int32)(unsafe.Add(a, _consts[33]))
	bD = *(*int32)(unsafe.Add(a, _consts[34]))
	if bD == bv {
		goto N
	}
	base.MemoryCopy(m, bx, int32(17302736), int32(182168))
	*(*int64)(unsafe.Add(a, _consts[35])) = 8750607829840520312
N:
	Fn4887(m, q, 20252344)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if bE == 0 {
		goto O
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(y))) = c5
P:
	m.G0 = q + 16
	bG = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bG == 0 {
		goto w
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c7
	goto j
u:
	bg = 0
	bh = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bh)
	R = 16
	x = b + R
	bi = 20243040
	bj = m.G0
	p = bj - R
	m.G0 = p
	bk = *(*int32)(unsafe.Add(a, _consts[30]))
	bl = *(*int32)(unsafe.Add(a, _consts[31]))
	bm = *(*int32)(unsafe.Add(a, _consts[32]))
	bn = *(*int32)(unsafe.Add(a, _consts[33]))
	bo = *(*int32)(unsafe.Add(a, _consts[34]))
	if bo == bg {
		goto Q
	}
	base.MemoryCopy(m, bi, int32(17302736), int32(182168))
	*(*int64)(unsafe.Add(a, _consts[35])) = 8750607829840520312
Q:
	Fn4887(m, p, 20252344)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if bp == 0 {
		goto R
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(x))) = c3
S:
	m.G0 = p + 16
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S == 0 {
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	goto d
R:
	*(*int32)(unsafe.Add(a, _consts[31])) = bl
	*(*int32)(unsafe.Add(a, _consts[32])) = bm
	*(*int32)(unsafe.Add(a, _consts[33])) = bn
	Fn4688(m, 20248856)
	a = m.M
	bq = Fn5115(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = bk
	*(*int32)(unsafe.Add(a, _consts[36])) = bq
	*(*int32)(unsafe.Add(a, _consts[34])) = 1
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = aX
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = aX
	goto S
T:
	T = 0
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	if bu == T {
		goto M
	}
	goto v
O:
	*(*int32)(unsafe.Add(a, _consts[31])) = bA
	*(*int32)(unsafe.Add(a, _consts[32])) = bB
	*(*int32)(unsafe.Add(a, _consts[33])) = bC
	Fn4688(m, 20248856)
	a = m.M
	bF = Fn5115(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[30])) = bz
	*(*int32)(unsafe.Add(a, _consts[36])) = bF
	*(*int32)(unsafe.Add(a, _consts[34])) = 1
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = aZ
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aZ
	goto P
y:
	*(*int32)(unsafe.Add(a, uint32(C))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+52))) = 0
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b+36))) = a1
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b+44))) = 1
	*(*int64)(unsafe.Add(a, uint32(b+28))) = a1
	goto i
x:
	*(*int64)(unsafe.Add(a, uint32(C))) = 4294967298
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b+52))) = U
	*(*int64)(unsafe.Add(a, uint32(b+28))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b+24))) = U
	a0 = -1
	*(*int64)(unsafe.Add(a, uint32(b+44))) = a0
	*(*int64)(unsafe.Add(a, uint32(b+36))) = a0
	goto i
D:
	*(*int64)(unsafe.Add(a, uint32(b)+340)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bY
	f = b + 320
	af = b + 16
	bZ = m.G0
	d = bZ - 80
	m.G0 = d
	if af != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16986358
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16786662
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
b:
	m.G0 = d + 80
	goto j
E:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if bL != 0 {
		goto V
	}
	bM = 0
	bN = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bN)
	Fn4754(m, c+24, 20243040)
	a = m.M
	c8 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = c8
	bO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bO
	ab = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ab != bM {
		*(*int32)(unsafe.Add(a, uint32(e))) = ab
		c9 = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = c9
		bP = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bP
		goto a
	}
V:
	bQ = *(*int32)(unsafe.Add(a, _consts[28]))
	if bQ != 0 {
		a2 = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = a2
		*(*int64)(unsafe.Add(a, uint32(e))) = a2
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
	Fn4689(m, c+8, c+24, aa)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = da
	bR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bR
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = ac
		db = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = db
		bS = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bS
		goto a
	}
	Fn4694(m, c+8, c+24, 0)
	a = m.M
	dc = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dc
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bT
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = ad
		dd = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = dd
		bU = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bU
		goto a
	}
	Fn4695(m, c+8, c+24)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = de
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bV
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = ae
		df = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(e)+4)) = df
		bW = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = bW
		goto a
	}
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = a3
	*(*int64)(unsafe.Add(a, _consts[37])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a3
	goto a
U:
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if b0 != 0 {
		goto W
	}
	b1 = 0
	b2 = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(b2)
	Fn4754(m, d+24, 20243040)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dg
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = b3
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ag != b1 {
		*(*int32)(unsafe.Add(a, uint32(f))) = ag
		dh = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(f)+4)) = dh
		b4 = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = b4
		goto b
	}
W:
	b5 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b5 != 0 {
		a4 = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = a4
		*(*int64)(unsafe.Add(a, uint32(f))) = a4
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 1
	Fn4689(m, d+8, d+24, af)
	a = m.M
	di = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = di
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = b6
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = ah
		dj = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(f)+4)) = dj
		b7 = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = b7
		goto b
	}
	Fn4694(m, d+8, d+24, b+336)
	a = m.M
	dk = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dk
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = b8
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = ai
		dl = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(f)+4)) = dl
		b9 = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = b9
		goto b
	}
	Fn4695(m, d+8, d+24)
	a = m.M
	dm = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dm
	ca = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ca
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj != 0 {
		*(*int32)(unsafe.Add(a, uint32(f))) = aj
		dn = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(f)+4)) = dn
		cb = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb
		goto b
	}
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = a5
	*(*int64)(unsafe.Add(a, _consts[37])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a5
	goto b
n:
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn2361(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	goto e
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cl = Fn4462(m, s, z, 0)
	a = m.M
	if -1 < cl {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16783067
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto l
I:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	aq = 0
	Fn4718(m, l, D, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if ar == aq {
		goto X
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = ci
	au = cj
	av = ck
	aw = ar
Y:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	goto l
G:
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	goto e
X:
	if ap == 0 {
		ax = 0
		goto n
	}
	as = Fn2366(m, ap)
	a = m.M
	if as != 0 {
		ax = as
		goto n
	}
	at = 0
	au = 16952822
	av = 16902907
	aw = 1
	goto Y
c:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+364))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+360))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	H = c1
	I = w
	J = cZ
	K = c0
	goto m
o:
	cF = *(*int32)(unsafe.Add(a, uint32(o+8)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[38])))
	if cG == 0 {
		goto p
	}
	h = b + 16
	cH = m.G0
	g = cH - 48
	m.G0 = g
	cI = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aT = cI + 3720
	cJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+900)))
	if cK != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16947216
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 16888596
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
f:
	m.G0 = g + 48
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aW == 0 {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cY
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	goto d
K:
	aR = b + 16
	Fn4720(m, b+352, b+12, aR)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(b)+364))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+356))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn4467(m, aR)
	a = m.M
	if aS != 0 {
		L = cD
		N = aS
		O = cB
		P = cC
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = cE
	goto o
L:
	A = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if A == 0 {
		H = aC
		I = aB
		J = aA
		K = 16865989
		goto m
	}
	Fn4479(m, b+352, b+16, 20243040)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if aD != 0 {
		w = aD
		goto c
	}
	j = b + 352
	F = A + 4136
	aE = 16
	cq = m.G0
	n = cq - aE
	m.G0 = n
	Fn4467(m, F)
	a = m.M
	t = 17280724
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(t+-32)))
	B = b + aE + aF
	u = F + aF
	cr = *(*int32)(unsafe.Add(a, uint32(t+-28)))
	switch cr {
	default:
	case 2:
		goto ab
	case 4, 5, 6, 7, 8, 9:
		goto ac
	case 10, 11:
		goto ad
	case 12:
		goto ae
	}
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
g:
	cz = *(*int32)(unsafe.Add(a, uint32(t)))
	if cz != 0 {
		t = t + 36
		goto aa
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(j))) = ba
q:
	m.G0 = n + 16
	aP = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if aP != 0 {
		w = aP
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	if cA == 0 {
		goto af
	}
	Fn4678(m, b+352, A+4136)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if aQ != 0 {
		w = aQ
		goto c
	}
af:
	Fn4467(m, b+16)
	a = m.M
	o = E
	goto o
r:
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn2361(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	goto g
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cw = Fn4462(m, u, B, 0)
	a = m.M
	if -1 < cw {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16783067
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto q
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	aH = 0
	Fn4718(m, n, F, aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if aI == aH {
		goto ag
	}
	ct = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = ct
	aL = cu
	aM = cv
	aN = aI
ah:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	goto q
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	goto g
ag:
	if aG == 0 {
		aO = 0
		goto r
	}
	aJ = Fn2366(m, aG)
	a = m.M
	if aJ != 0 {
		aO = aJ
		goto r
	}
	aK = 0
	aL = 16952822
	aM = 16902907
	aN = 1
	goto ah
p:
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0))) = bc
	goto d
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(aT)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+904)))
	if cM == 0 {
		goto ai
	}
	aU = o + 8
	G = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = G + 4136
	cN = *(*int32)(unsafe.Add(a, uint32(G+3720)))
	Fn4479(m, g+32, aV, cN)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if cO == 0 {
		goto aj
	}
	do = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dp
	Fn4459(m, g+16)
	a = m.M
	v = -1
s:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v & 16888374
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v & 16916054
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32(v) >> 31)
	goto f
ai:
	Fn4722(m, g+32, o)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if cV == 0 {
		goto ak
	}
	ds = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(h))) = dt
	goto f
aj:
	cP = *(*int32)(unsafe.Add(a, uint32(aU)))
	cQ = Fn4809(m)
	a = m.M
	if cP != cQ {
		goto al
	}
	Fn4678(m, g+32, aV)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if cR != 0 {
		dq = *(*int64)(unsafe.Add(a, uint32(g)+40))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(g)+32))
		*(*int64)(unsafe.Add(a, uint32(g))) = dr
		Fn4459(m, g)
		a = m.M
		v = -1
		goto s
	}
al:
	cS = *(*int32)(unsafe.Add(a, uint32(o+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[41]))) = cT
	cU = Fn5026(m, o)
	a = m.M
	v = cU >> 31
	goto s
ak:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(h))) = bb
	goto f
}
func Fn4723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a5, h, a6, a7, a8, a9, ba, bb, bc, n, bd, o, be, Y, p, bf int32
	var G, e, Z, aa, ab, ac, H, ad, ae, af, I, ag, ah, bg, i, J int32
	var ai, aj, bh, bi, bj, bk, bl, bm, bn, q, bo, r, bp, ak, s, bq int32
	var K, f, al, am, an, ao, L, ap, aq, ar, N, as, at, br, j, O int32
	var au, av, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, aw, bE int32
	var bF, bG, ax, bH, t, bI, u, P, Q, v, bJ, w, R, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, S, c, ay, x, az, b, aA, T int32
	var cb, aB, y, cc, cd, ce, cf, cg, ch, ci, cj, aC, ck, U, aD, aE int32
	var z, aF, aG, g, aH, aI, aJ, aK, d, aL, aM, aN, aO, aP, k, cl int32
	var cm, A, B, aQ, aR, C, aS, aT, D, aU, aV, V, aW, aX, cn, co int32
	var cp, cq, cr, cs, ct, cu, aY, cv, aZ, W, X, cw, l, cx, a0, cy int32
	var cz, a1, E, a2, a3, a4, cA, cB, cC, F, cD, cE, cF, cG int32
	_, _, _, _, _, _, _, _ = bK, cg, cq, cs, cz, cA, cC, cG
	a5 = m.G0
	h = a5 - 16
	m.G0 = h
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if a6 != 0 {
		goto A
	}
	a7 = 0
	a8 = 1
	*(*uint8)(unsafe.Add(a, _consts[42])) = uint8(a8)
	if l1 == a7 {
		goto j
	}
B:
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = a9
	ba = Fn12336(m, l0, 17052848, 20)
	a = m.M
	if -1 < ba {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, _consts[25]))
	if bb == 27 {
		goto B
	}
C:
	if l2 == 0 {
		goto p
	}
	if l2&3 == 0 {
		e = l2
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bc != 0 {
		goto D
	}
	J = l2 - l2
E:
	ai = 2147483647
	if uint32(J) < uint32(ai) {
		goto F
	}
	aj = ai
q:
	bh = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bh
	bi = Fn12336(m, l0, l2, aj)
	a = m.M
	if -1 < bi {
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, _consts[25]))
	if bj == 27 {
		goto q
	}
r:
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bk
	bl = Fn12336(m, l0, 17053073, 2)
	a = m.M
	if -1 < bl {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, _consts[25]))
	if bm == 27 {
		goto r
	}
p:
	if l3 == 0 {
		goto s
	}
	if l3&3 == 0 {
		f = l3
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if bn != 0 {
		goto G
	}
	O = l3 - l3
H:
	au = 2147483647
	if uint32(O) < uint32(au) {
		goto I
	}
	av = au
t:
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bs
	bt = Fn12336(m, l0, l3, av)
	a = m.M
	if -1 < bt {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, _consts[25]))
	if bu == 27 {
		goto t
	}
k:
	by = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = by
	bz = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < bz {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, _consts[25]))
	if bA == 27 {
		goto k
	}
j:
	bB = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bB
	bC = Fn12336(m, l0, 17052984, 22)
	a = m.M
	if -1 < bC {
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, _consts[25]))
	if bD == 27 {
		goto j
	}
J:
	aw = *(*int32)(unsafe.Add(a, _consts[43]))
	if aw == 0 {
		goto K
	}
L:
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bE
	bF = Fn12336(m, l0, 16785684, 21)
	a = m.M
	if -1 < bF {
		goto M
	}
	bG = *(*int32)(unsafe.Add(a, _consts[25]))
	if bG == 27 {
		goto L
	}
M:
	ax = 0
	bH = m.G0
	t = bH - 16
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+15)) = uint8(ax)
	bI = *(*int32)(unsafe.Add(a, _consts[46]))
	u = aw
	P = t + 15
	Q = ax
u:
	v = P + -1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+u&15))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bJ)
	w = Q + 1
	R = int32(uint32(u) >> 4)
	if R != 0 {
		u = R
		P = v
		Q = w
		goto u
	}
	if w < 8 {
		u = R
		P = v
		Q = w
		goto u
	}
	bK = Fn5242(m, l0, v, w)
	a = m.M
	m.G0 = t + 16
N:
	bL = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bL
	bM = Fn12336(m, l0, 17041889, 1)
	a = m.M
	if -1 < bM {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, _consts[25]))
	if bN == 27 {
		goto N
	}
a:
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = b7
	b8 = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < b8 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b9 == 27 {
		goto a
	}
O:
	ca = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, _consts[45]))
	if S != 0 {
		ay = S
		goto P
	}
	if c == 0 {
		F = ca
		goto g
	}
	ay = c
P:
	x = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	if c == 0 {
		F = x
		goto g
	}
	if c != S {
		F = x
		goto g
	}
	az = c + 88
	b = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	if b == 0 {
		goto d
	}
	aA = 20299796
	T = h + 12
	cb = m.G0
	aB = 16
	y = cb - aB
	m.G0 = y
	cc = *(*int32)(unsafe.Add(a, _consts[47]))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+87))))
	if cd&aB != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	ce = 0
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	cg = Fn4103(m, cf, 17050044, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	U = -1
v:
	m.G0 = y + 16
	if -1 < U {
		goto h
	}
	aD = 0
	aE = c + 88
	z = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	if z == aD {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto h
	}
	Fn2144(m, z)
	a = m.M
h:
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g == 0 {
		goto R
	}
	if g != 20198636 {
		goto S
	}
R:
	if g == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto l
	}
	Fn2144(m, g)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	if aK != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	cn = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cn
	co = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < co {
		goto T
	}
	cp = *(*int32)(unsafe.Add(a, _consts[25]))
	if cp == 27 {
		goto d
	}
T:
	cq = Fn5147(m, l0, x, c, 0)
	a = m.M
U:
	Fn4736(m, l0, x)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, _consts[48]))
	if cr == 0 {
		goto V
	}
	Fn6781(m)
	a = m.M
	cs = 5656
	ct = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn5124(m, ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn5122(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[48])) = 0
V:
	aY = *(*int32)(unsafe.Add(a, _consts[49]))
	if aY == 0 {
		goto W
	}
	Fn5122(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
W:
	cv = *(*int32)(unsafe.Add(a, _consts[50]))
	if cv == 0 {
		goto X
	}
	aZ = 0
	W = aZ
	X = aZ
Y:
	cw = *(*int32)(unsafe.Add(a, _consts[50]))
	l = cw + W
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if cx == 0 {
		goto Z
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	cy = *(*int32)(unsafe.Add(a, uint32(l+20)))
	cz = Fn8062(m, X, cy)
	a = m.M
	a1 = l + 4
	E = *(*int32)(unsafe.Add(a, uint32(a1)))
	if E == a0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto m
	}
	Fn2144(m, E)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = -1
Z:
	a4 = X + 1
	if a4 != 65 {
		W = W + 32
		X = a4
		goto Y
	}
	cA = 5664
	cB = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn2365(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
X:
	Fn6782(m)
	a = m.M
	cC = Fn4726(m)
	a = m.M
A:
	if -1 < l4 {
		goto aa
	}
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cD = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = cD
	cE = Fn12336(m, l0, 17063705, 1)
	a = m.M
	if -1 < cE {
		goto ab
	}
	cF = *(*int32)(unsafe.Add(a, _consts[25]))
	if cF == 27 {
		goto g
	}
ab:
	cG = Fn5147(m, l0, F, c, 0)
	a = m.M
	Fn4736(m, l0, F)
	a = m.M
	if -1 < l4 {
		goto ac
	}
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = i - l2
	goto E
b:
	Z = e + -5
	aa = e + -4
ad:
	ab = 4
	ac = Z + ab
	H = aa + ab
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = -2139062144
	if (16843008-ad|ad)&ae == ae {
		Z = ac
		aa = H
		goto ad
	}
	af = ac
	I = H
ae:
	ag = 1
	ah = af + ag
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bg != 0 {
		af = ah
		I = I + ag
		goto ae
	}
	i = ah
	goto e
D:
	n = l2 + 1
	if n&3 == 0 {
		e = n
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bd == 0 {
		i = n
		goto e
	}
	o = l2 + 2
	if o&3 == 0 {
		e = o
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if be == 0 {
		i = o
		goto e
	}
	Y = 3
	p = l2 + Y
	if p&Y == 0 {
		e = p
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bf == 0 {
		i = p
		goto e
	}
	G = l2 + 4
	if G&3 != 0 {
		i = G
		goto e
	}
	e = G
	goto b
F:
	aj = J
	goto q
s:
	bv = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bv
	bw = Fn12336(m, l0, 16997129, 17)
	a = m.M
	if -1 < bw {
		goto af
	}
	bx = *(*int32)(unsafe.Add(a, _consts[25]))
	if bx == 27 {
		goto s
	}
af:
	goto k
f:
	O = j - l3
	goto H
c:
	al = f + -5
	am = f + -4
ag:
	an = 4
	ao = al + an
	L = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = L
		goto ag
	}
	ar = ao
	N = L
ah:
	as = 1
	at = ar + as
	br = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if br != 0 {
		ar = at
		N = N + as
		goto ah
	}
	j = at
	goto f
G:
	q = l3 + 1
	if q&3 == 0 {
		f = q
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bo == 0 {
		j = q
		goto f
	}
	r = l3 + 2
	if r&3 == 0 {
		f = r
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bp == 0 {
		j = r
		goto f
	}
	ak = 3
	s = l3 + ak
	if s&ak == 0 {
		f = s
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bq == 0 {
		j = s
		goto f
	}
	K = l3 + 4
	if K&3 != 0 {
		j = K
		goto f
	}
	f = K
	goto c
I:
	av = O
	goto t
K:
	bO = *(*int32)(unsafe.Add(a, _consts[44]))
	if bO == 0 {
		goto ai
	}
aj:
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bP
	bQ = Fn12336(m, l0, 16947250, 11)
	a = m.M
	if -1 < bQ {
		goto ak
	}
	bR = *(*int32)(unsafe.Add(a, _consts[25]))
	if bR == 27 {
		goto aj
	}
ak:
	goto a
ai:
	bS = *(*int32)(unsafe.Add(a, _consts[29]))
	if bS == 0 {
		goto al
	}
am:
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bT
	bU = Fn12336(m, l0, 16947245, 16)
	a = m.M
	if -1 < bU {
		goto an
	}
	bV = *(*int32)(unsafe.Add(a, _consts[25]))
	if bV == 27 {
		goto am
	}
an:
	goto a
al:
	bW = *(*int32)(unsafe.Add(a, _consts[28]))
	if bW == 0 {
		goto ao
	}
ap:
	bX = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = bX
	bY = Fn12336(m, l0, 16946985, 14)
	a = m.M
	if -1 < bY {
		goto aq
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[25]))
	if bZ == 27 {
		goto ap
	}
aq:
	goto a
ao:
	b0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b0 == 0 {
		goto w
	}
ar:
	b1 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = b1
	b2 = Fn12336(m, l0, 16900903, 15)
	a = m.M
	if -1 < b2 {
		goto as
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b3 == 27 {
		goto ar
	}
as:
	goto a
w:
	b4 = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = b4
	b5 = Fn12336(m, l0, 16876589, 7)
	a = m.M
	if -1 < b5 {
		goto at
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[25]))
	if b6 == 27 {
		goto w
	}
at:
	goto a
Q:
	ch = 0
	ci = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(cj+3840)))
	if aC == 0 {
		*(*int32)(unsafe.Add(a, uint32(T))) = 0
		U = ch
		goto v
	}
	ck = Fn1799(m, aC, aA, T)
	a = m.M
	U = ck
	goto v
S:
	Fn4847(m, b, b, 0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if d == 0 {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
x:
	if d == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	if aP != 0 {
		goto y
	}
	Fn2144(m, b)
	a = m.M
y:
	k = 0
	cl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cm = m.G0
	A = cm - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cl
	B = Fn873(m, 20290124, A+12, -2147483647, k)
	a = m.M
	if B != 0 {
		goto au
	}
	C = -1
o:
	m.G0 = A + 16
	if -1 < C {
		goto i
	}
	aS = 0
	aT = c + 88
	D = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS
	if D == aS {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aV
	if aV != 0 {
		goto i
	}
	Fn2144(m, D)
	a = m.M
i:
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aX
	if aX != 0 {
		goto z
	}
	Fn2144(m, V)
	a = m.M
z:
	if base.B2i32(d != k)&base.B2i32(d != 20198636) != 0 {
		goto U
	}
	goto d
au:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		C = k
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		C = k
		goto o
	}
	Fn2144(m, B)
	a = m.M
	C = k
	goto o
aa:
	Fn12462(m, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn12462(m, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, d, u, v, V, n, W, X, w, Y, Z, aa, x, ab, ac int32
	var ad, e, c, ae, af, ag, ah, ai, o, aj, p, y, ak, al, z, am int32
	var A, B, an, ao, C, ap, D, aq, ar, as, at, au, av, aw, E, i int32
	var ax, ay, F, az, G, q, aA, aB, r, H, s, I, aC, l, aD, J int32
	var aE, aF, aG, K, aH, L, N, aI, aJ, aK, aL, O, aM, aN, P, t int32
	var f, g, Q, aO, aP, aQ, j, R, S, T, aR, k, aS, aT, aU, h int32
	var aV, aW, aX, aY, aZ, a0 int64
	U = m.G0
	b = U - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(d+40)))
	switch u + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		e = d
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if c != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e+40)))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	o = 0
	aj = Fn4968(m, l0, 20276912, 3, l2, b+16)
	a = m.M
	if aj == o {
		h = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
n:
	*(*int32)(unsafe.Add(a, uint32(e+84))) = p
	if ai != 1 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al&16777216 != 0 {
		goto b
	}
	z = l0 + 4
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = 60
	B = am + A
	an = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	ao = an | 128
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(ao)
	C = e + A
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	D = 16
	aq = ap | D
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	as = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	au = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	aw = Fn4969(m, l0, 20277540, D, av, b)
	a = m.M
	if aw != 0 {
		goto b
	}
	h = o
a:
	m.G0 = b + 80
	return h
f:
	if n&1024 != 0 {
		e = d
		goto d
	}
	W = n | 1024
	*(*uint16)(unsafe.Add(a, uint32(d+60))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	w = 32
	Y = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	Z = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	x = l0 + 4
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	ac = Fn4969(m, l0, 20277648, 16, ab, b+w)
	a = m.M
	if ac != 0 {
		goto o
	}
	h = 0
	goto a
l:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d+60))))
	n = V
	goto f
k:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+60))))
	if v&2048 != 0 {
		n = v
		goto f
	}
	e = d
	goto d
o:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	e = ad
	goto d
b:
	if u == 0 {
		goto p
	}
	aG = Fn4966(m, l0, l1)
	a = m.M
	P = aG
q:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = t
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	g = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if g == t {
		goto g
	}
	Q = g + -1
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&2 != 0 {
		goto r
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	k = -1
c:
	if k < 0 {
		h = t
		goto a
	}
	if g == 1 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+g<<2+-8)))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = aU
g:
	h = P
	goto a
m:
	E = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == E {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+84)))
	if ay&33554432 == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
s:
	az = *(*int32)(unsafe.Add(a, uint32(i+16)))
	G = i + 8
	q = *(*int32)(unsafe.Add(a, uint32(G)))
	if az <= q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = q + 1
	aA = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(aA+q<<2))) = c
	r = 0
i:
	if r < 0 {
		h = E
		goto a
	}
	H = l0 + 4
	s = *(*int32)(unsafe.Add(a, uint32(H)))
	if s == 0 {
		goto e
	}
	I = 64
	aC = *(*int32)(unsafe.Add(a, uint32(s+I)))
	*(*int32)(unsafe.Add(a, uint32(c+I))) = aC
	l = *(*int32)(unsafe.Add(a, uint32(s+36)))
	if l == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if aD == 1 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = l
e:
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	aE = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if aE != 2 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aF
	goto b
h:
	Fn4147(m, 16960581, 569)
	a = m.M
	r = -1
	goto i
t:
	aB = Fn1566(m, i, c)
	a = m.M
	r = aB
	goto i
p:
	K = l0 + 4
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	L = 60
	N = aH + L
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	aJ = aI | 8192
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(aJ)
	aK = Fn4966(m, l0, l1)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(K)))
	O = aL + L
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	aN = aM & 57343
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(aN)
	P = aK
	goto q
r:
	if f != 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	j = Fn1569(m, f, 0, aQ)
	a = m.M
	if j != 0 {
		goto w
	}
	k = -1
	goto c
j:
	k = R
	goto c
v:
	aR = Fn1574(m, f, Q, g, 0)
	a = m.M
	k = aR
	goto c
w:
	R = Fn1574(m, f, Q, g, j)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
	k = R
	goto c
}
func Fn5473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var a4, b, t, V, W, X, Y, x, a5, y, a6, Z, aa, a7, a8, a9 int32
	var ba, ab, F, ac, bb, G, k, u, ad, ae, H, v, I, af, ag, p int32
	var ah, ai, aj, ak, al, l, bc, bd, be, bf, bg, z, am, bh, bi, an int32
	var bj, ao, bk, ap, j, bl, bm, bn, aq, bo, ar, as, at, au, d, n int32
	var av, A, B, bp, bq, aw, e, ax, ay, az, br, aA, aB, aC, aD, aE int32
	var J, aF, bs, aG, bt, f, aH, bu, aI, K, L, bv, bw, aJ, bx, aK int32
	var by, bz, bA, aL, N, bB, g, C, bC, bD, bE, q, aM, aN, O, aO int32
	var aP, aQ, aR, P, aS, aT, bF, aU, bG, D, i, bH, bI, bJ, bK, bL int32
	var o, aV, bM, aW, w, Q, r, bN, bO, R, S, aX, aY, bP, bQ, bR int32
	var aZ, a0, a1, T, bS, h, E, bT, bU, bV, s, U, a2, a3, c int32
	_ = ba
	a4 = m.G0
	b = a4 - 48
	m.G0 = b
	if l2 == 0 {
		goto j
	}
	if l3 != 1 {
		goto j
	}
	if l4 == 0 {
		X = l2
		goto s
	}
j:
	t = 0
	V = 1
	W = Fn4244(m, l2, l3, t, l4, 20435956, V, V, t, t, b+40)
	a = m.M
	if W == t {
		c = t
		goto a
	}
	X = W
s:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	a5 = m.G0
	y = a5 - 16
	m.G0 = y
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if a6&2 != 0 {
		goto t
	}
	aa = 16917258
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a7
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[6]))
	ba = Fn4103(m, a9, aa, y)
	a = m.M
	ab = a8
v:
	m.G0 = y + 16
	F = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ac = F + 8
	bb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bb != 0 {
		goto k
	}
	G = 0
	k = Fn3052(m, 16784736)
	a = m.M
	if k == G {
		l = G
		goto c
	}
	u = Fn3052(m, 16860742)
	a = m.M
	if u != 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		l = G
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	H = 0
	if ae == H {
		al = H
		goto l
	}
	l = H
c:
	*(*int32)(unsafe.Add(a, uint32(ac))) = l
	if l != 0 {
		goto k
	}
	c = 0
a:
	m.G0 = b + 48
	return c
k:
	bc = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+87))))
	if bd&1 != 0 {
		goto x
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bf, 16870438)
	a = m.M
	c = be
	goto a
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if Z != 0 {
		ab = Z
		goto v
	}
	aa = 16923433
	goto u
l:
	Fn2144(m, k)
	a = m.M
	l = al
	goto c
w:
	v = Fn4396(m, k)
	a = m.M
	if v != 0 {
		goto y
	}
	p = 0
f:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto m
	}
	Fn2144(m, u)
	a = m.M
m:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		l = p
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		l = p
		goto c
	}
	al = p
	goto l
y:
	I = Fn2167(m, v, u)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		p = I
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ag
	if ag != 0 {
		p = I
		goto f
	}
	Fn2144(m, v)
	a = m.M
	p = I
	goto f
x:
	bg = m.G0
	z = bg - 16
	m.G0 = z
	am = Fn1653(m, Y, z+12)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bh == 0 {
		goto z
	}
	bi = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bi, 16900847)
	a = m.M
z:
	m.G0 = z + 16
	if am != -1 {
		goto A
	}
	an = 0
	bj = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = *(*int32)(unsafe.Add(a, uint32(bj+88)))
	if ao == an {
		ap = an
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = bk
B:
	if ap != 0 {
		c = 0
		goto a
	}
A:
	j = 0
	bl = *(*int32)(unsafe.Add(a, uint32(F+20)))
	bm = Fn2158(m, l0, bl, b+44)
	a = m.M
	if bm < j {
		c = j
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bn != 0 {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < aq {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = aq + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 20198636
C:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	switch bo + -66 {
	case 0:
		goto E
	default:
	case 6:
		goto F
	case 7, 10:
		goto G
	case 15:
		goto H
	case 24:
		goto I
	case 32:
		au = 1
		goto n
	case 34:
		goto J
	case 35:
		goto K
	case 36:
		goto L
	case 38:
		goto M
	case 39, 42:
		goto N
	case 47:
		goto O
	case 51, 53:
		goto P
	}
	d = -1
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if am < 3 {
		goto Q
	}
	if d != -1 {
		goto R
	}
Q:
	if -1 < n {
		goto S
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	f = 0
o:
	if f == 0 {
		goto e
	}
	aH = l0 + 8
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bu < 1 {
		goto T
	}
	aI = 0
	K = aI
	L = aI
U:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	aJ = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, l0, K)
	a = m.M
	if aJ == 0 {
		goto V
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(bx+L))) = aJ
	aK = K + 1
	by = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aK < by {
		K = aK
		L = L + 4
		goto U
	}
T:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	aL = 16985045
	N = 0
	bB = m.G0
	g = bB - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aL
	C = Fn4648(m, aL, N)
	a = m.M
	if C < N {
		q = N
		goto g
	}
	if C != 0 {
		goto W
	}
	q = 20198636
g:
	m.G0 = g + 16
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto p
	}
	Fn2144(m, f)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aO {
		c = q
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	if aP != 0 {
		c = q
		goto a
	}
	Fn2144(m, O)
	a = m.M
	c = q
	goto a
n:
	d = au
	goto b
O:
	au = 12
	goto n
N:
	d = 8
	goto b
M:
	d = 4
	goto b
H:
	d = 10
	goto b
G:
	d = 6
	goto b
F:
	d = 2
	goto b
I:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if ar == 100 {
		goto X
	}
	as = -1
Y:
	if ar == 102 {
		goto Z
	}
	at = as
aa:
	d = at
	goto b
J:
	d = 16
	goto b
L:
	d = 14
	goto b
K:
	d = 26
	goto b
P:
	d = 20
	goto b
E:
	d = 0
	goto b
X:
	as = 24
	goto Y
Z:
	at = 22
	goto aa
R:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aU = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	bG = base.I32_div_s(int32(2147483647), aU)
	if bG < n {
		goto ab
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = aU * n
	if -1 < i {
		goto ac
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bI, 16907759)
	a = m.M
	r = bH
d:
	R = r
ad:
	if R != 0 {
		goto ae
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		c = j
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aY
	if aY != 0 {
		c = j
		goto a
	}
	Fn2144(m, S)
	a = m.M
	c = j
	goto a
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		c = j
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aT
	if aT != 0 {
		c = j
		goto a
	}
	Fn2144(m, P)
	a = m.M
	c = j
	goto a
S:
	av = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	if B == av {
		goto af
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52]))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53]))) = bq + -1
	Fn2197(m, B)
	a = m.M
	e = B
ag:
	if n != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
ai:
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+3836)))
	aD = aC + 4
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	J = e + -8
	*(*int32)(unsafe.Add(a, uint32(aE))) = J
	aF = e + -4
	bs = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE | bs&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = n
	*(*int32)(unsafe.Add(a, uint32(e+8))) = n
	aG = aB + 3824
	bt = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	f = e
	goto o
q:
	f = aA
	goto o
af:
	aw = Fn4220(m, 20187664)
	a = m.M
	if aw == 0 {
		aA = av
		goto q
	}
	e = aw
	goto ag
ah:
	ax = Fn2363(m, n, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ax
	if ax != 0 {
		goto ai
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto r
	}
	Fn2144(m, e)
	a = m.M
r:
	br = Fn4137(m)
	a = m.M
	aA = br
	goto q
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
	goto e
W:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bC
	if C == 1 {
		bD = Fn4649(m, g+8, g+4)
		a = m.M
		q = bD
		goto g
	}
	bE = Fn4650(m, g+8, g+4, 0, C)
	a = m.M
	q = bE
	goto g
ab:
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = Fn1132(m, bN)
	a = m.M
	R = bO
	goto ad
ac:
	if D == 0 {
		goto aj
	}
	if i == 1 {
		bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
		r = bJ*24 + 20268852
		goto d
	}
aj:
	if i == 0 {
		r = 20268832
		goto d
	}
	if !(uint32(i) < 2147483631) {
		bK = 0
		bL = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4116(m, bL, 16928966)
		a = m.M
		r = bK
		goto d
	}
	o = Fn2372(m, i+17)
	a = m.M
	if o == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20154224
	aV = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < aV {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = aV + 1
al:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(o+8))) = i
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(o+i+16))) = uint8(bM)
	w = o
am:
	if D == 0 {
		Q = w
		goto h
	}
	if i == 0 {
		Q = w
		goto h
	}
	base.MemoryCopy(m, w+16, D, i)
	r = w
	goto d
h:
	r = Q
	goto d
ak:
	aW = Fn4137(m)
	a = m.M
	if aW != 0 {
		w = aW
		goto am
	}
	Q = 0
	goto h
ae:
	bP = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bQ = *(*int32)(unsafe.Add(a, uint32(F+8)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = R
	bR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	aZ = 16985052
	a0 = 16
	a1 = b + a0
	T = 0
	bS = m.G0
	h = bS - a0
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	E = Fn4648(m, aZ, T)
	a = m.M
	if E < T {
		s = T
		goto i
	}
	if E != 0 {
		goto an
	}
	s = 20198636
i:
	m.G0 = h + 16
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		c = s
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a3
	if a3 != 0 {
		c = s
		goto a
	}
	Fn2144(m, U)
	a = m.M
	c = s
	goto a
an:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bT
	if E == 1 {
		bU = Fn4649(m, h+8, h+4)
		a = m.M
		s = bU
		goto i
	}
	bV = Fn4650(m, h+8, h+4, 0, E)
	a = m.M
	s = bV
	goto i
}
func Fn5698(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, aK, L, e, N, aL, s, O, P, i, Q, aM, aN, R, aO, S int32
	var aP, T, aQ, aR, aS, U, l, aT, V, W, b, x, X, y, Y, z int32
	var Z, A, aa, ab, ac, n, aU, ad, ae, c, B, af, C, ag, D, ah int32
	var E, ai, aj, ak, F, f, o, al, am, G, p, H, an, ao, j, ap int32
	var aq, ar, as, at, d, aV, aW, au, aX, aY, aZ, a0, a1, I, g, q int32
	var av, aw, J, r, K, ax, ay, k, az, aA, aB, aC, aD, h, t, u int32
	var a2, a3, a4, aE, aF, v, w, a5, a6, a7, aG, aH, aI int32
	_, _, _ = a1, a4, a7
	aJ = 0
	aK = m.G0
	L = 48
	e = aK - L
	m.G0 = e
	N = 20290836
	aL = m.G0
	s = aL - 16
	m.G0 = s
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(O+56)))
	if P == aJ {
		goto s
	}
	i = P
t:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(i+38))))
	if 2 < Q {
		goto u
	}
	if Q == 1 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	R = aN & -2
	aO = *(*int32)(unsafe.Add(a, uint32(R+120)))
	if uint32(R+aO<<1+128) <= uint32(aM) {
		goto j
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if S != 0 {
		i = S
		goto t
	}
s:
	aP = *(*int32)(unsafe.Add(a, uint32(O+8)))
	T = aP + 3844
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	aR = Fn508(m, aQ, N, s+12)
	a = m.M
	if aR != 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn4111(m, aS, N)
	a = m.M
w:
	U = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(l0+L))) = U
	if U == 0 {
		goto a
	}
	l = Fn3052(m, 16905387)
	a = m.M
	if l != 0 {
		goto x
	}
	b = 0
y:
	if b == 0 {
		goto a
	}
	x = Fn2166(m, b, 16927217)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = x
	if x == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if X == 20190240 {
		goto z
	}
	v = X
	w = 16848773
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[56]))
	a7 = Fn4103(m, a6, w, e+32)
	a = m.M
d:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	Fn5633(m, l0)
	a = m.M
	aI = -1
A:
	m.G0 = e + 48
	return aI
j:
	T = i + 16
	goto v
x:
	aT = Fn4396(m, l)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto k
	}
	Fn2144(m, l)
	a = m.M
k:
	b = aT
	goto y
z:
	y = Fn2166(m, b, 16782133)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = y
	if y == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if Y != 20190240 {
		v = Y
		w = 16848660
		goto f
	}
	z = Fn2166(m, b, 16782153)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = z
	if z == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if Z != 20190240 {
		v = Z
		w = 16848717
		goto f
	}
	A = Fn2166(m, b, 16928802)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = A
	if A == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if aa != 20190240 {
		v = aa
		w = 16848825
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	n = Fn3052(m, 16925303)
	a = m.M
	if n != 0 {
		goto B
	}
	c = 0
C:
	if c == 0 {
		goto a
	}
	B = Fn2166(m, c, 16988557)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = B
	if B == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if af == 20190240 {
		goto D
	}
	t = af
	u = 16849070
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[56]))
	a4 = Fn4103(m, a3, u, e+16)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
B:
	aU = Fn4396(m, n)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto m
	}
	Fn2144(m, n)
	a = m.M
m:
	c = aU
	goto C
D:
	C = Fn2166(m, c, 16988460)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = C
	if C == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if ag != 20190240 {
		t = ag
		u = 16848946
		goto g
	}
	D = Fn2166(m, c, 16988549)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = D
	if D == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ah != 20190240 {
		t = ah
		u = 16849005
		goto g
	}
	E = Fn2166(m, c, 16988452)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = E
	if E == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ai != 20190240 {
		t = ai
		u = 16848879
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	F = 0
	f = Fn3052(m, 16847101)
	a = m.M
	if f == F {
		d = F
		goto b
	}
	o = Fn3052(m, 16934178)
	a = m.M
	if o != 0 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		d = F
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	G = 0
	if am == G {
		at = G
		goto o
	}
	d = G
b:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = d
	if d == 0 {
		goto a
	}
	if d != 0 {
		goto F
	}
	au = 0
G:
	if au != 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	a0 = *(*int32)(unsafe.Add(a, _consts[56]))
	a1 = Fn4103(m, a0, 16850925, e)
	a = m.M
	goto a
o:
	Fn2144(m, f)
	a = m.M
	d = at
	goto b
E:
	p = Fn4396(m, f)
	a = m.M
	if p != 0 {
		goto I
	}
	j = 0
h:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto p
	}
	Fn2144(m, o)
	a = m.M
p:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		d = j
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		d = j
		goto b
	}
	at = j
	goto o
I:
	H = Fn2167(m, p, o)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		j = H
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		j = H
		goto h
	}
	Fn2144(m, p)
	a = m.M
	j = H
	goto h
H:
	I = 0
	g = Fn3052(m, 16836472)
	a = m.M
	if g == I {
		h = I
		goto c
	}
	q = Fn3052(m, 16894876)
	a = m.M
	if q != 0 {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		h = I
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	J = 0
	if aw == J {
		aD = J
		goto q
	}
	h = J
c:
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = h
	if h != 0 {
		aI = 0
		goto A
	}
	goto a
F:
	aV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+64)))
	au = base.B2i32(aW != 0)
	goto G
q:
	Fn2144(m, g)
	a = m.M
	h = aD
	goto c
J:
	r = Fn4396(m, g)
	a = m.M
	if r != 0 {
		goto K
	}
	k = 0
i:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto r
	}
	Fn2144(m, q)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		h = k
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		h = k
		goto c
	}
	aD = k
	goto q
K:
	K = Fn2167(m, r, q)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		k = K
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		k = K
		goto i
	}
	Fn2144(m, r)
	a = m.M
	k = K
	goto i
}
func Fn6021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, c, P, av, F, aw, Q, ax, R, ay, S, T, G, az, U, aA int32
	var V, aB, W, aC, k, H, aD, aE, l, I, aF, aG, n, J, aH, X int32
	var Y, Z, r, aa, ab, ac, s, ad, aI, aJ, aK, o, K, aL, aM, p int32
	var L, aN, ae, t, N, aO, aP, u, aQ, af, j, ag, q int32
	var aR, ah, d, aS, ai, b, aT, v, w, aU, aV, aW, aX, e, aj, aY float64
	var x, y, aZ, a0, a1, a2, f, ak, a3, z, A, a4, a5, a6, a7, g float64
	var al, am, an, ao, ap, a8, B, C, a9, ba, bb, bc, h, bd, D, E float64
	var be, bf, bg, bh, i, aq, ar float64
	var O, as, at, bi, bj, bk, bl, bm, bn int64
	au = m.G0
	c = au - 32
	m.G0 = c
	if l2 == 2 {
		goto j
	}
	P = 2
	av = Fn4245(m, 16798748, l2, P, P)
	a = m.M
	if av != 0 {
		goto j
	}
	q = 0
f:
	m.G0 = c + 32
	return q
j:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if aw != 20182860 {
		goto p
	}
	aR = *(*float64)(unsafe.Add(a, uint32(F+8)))
	d = aR
k:
	T = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	az = *(*int32)(unsafe.Add(a, uint32(G+T)))
	if az != 20182860 {
		goto q
	}
	aS = *(*float64)(unsafe.Add(a, uint32(G+8)))
	b = aS
l:
	O = base.I64_reinterpret_f64(b)
	as = base.I64_reinterpret_f64(d)
	if 18437736874454810623 < uint64(as<<1) {
		goto r
	}
	if uint64(O<<1) <= 18437736874454810623 {
		goto s
	}
r:
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto m
	}
	at = O & 9223372036854775807
	if base.B2i32(4503599627370494 < uint64(at+-1))&base.B2i32(9214364837600034815 < uint64(at+-4503599627370496)) != 0 {
		goto m
	}
	aC = m.G0
	k = aC - 16
	m.G0 = k
	H = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(H) {
		goto t
	}
	if uint32(H) < 1044816030 {
		e = float64(1)
		goto a
	}
	aT = Fn12561(m, b, float64(0))
	a = m.M
	e = aT
a:
	m.G0 = k + 16
	if base.F64_gt(d, float64(0)) == 0 {
		goto u
	}
	aj = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_copysign(aj, e)
	aE = m.G0
	l = aE - 16
	m.G0 = l
	I = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(I) {
		goto v
	}
	if uint32(I) < 1045430272 {
		f = b
		goto b
	}
	aY = Fn12564(m, b, float64(0), 0)
	a = m.M
	f = aY
b:
	m.G0 = l + 16
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_copysign(aj, f)
n:
	ap = float64(0)
	if base.F64_gt(d, ap)|base.F64_lt(d, ap) != 1 {
		goto g
	}
	if base.F64_ne(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto g
	}
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = 18
	aJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aJ, 16862517)
	a = m.M
	q = aI
	goto f
p:
	ah = Fn1341(m, F)
	a = m.M
	if base.F64_ne(ah, float64(-1)) != 0 {
		d = ah
		goto k
	}
	Q = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if R == Q {
		S = Q
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = ay
w:
	if S == 0 {
		d = float64(-1)
		goto k
	}
	q = 0
	goto f
q:
	ai = Fn1341(m, G)
	a = m.M
	if base.F64_ne(ai, float64(-1)) != 0 {
		b = ai
		goto l
	}
	U = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if V == U {
		W = U
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = aB
x:
	if W == 0 {
		b = float64(-1)
		goto l
	}
	q = 0
	goto f
g:
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = ae
	bk = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bl
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	N = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	if N == ae {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57]))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58]))) = aP + -1
	j = N
o:
	Fn2197(m, j)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = bn
	ag = j
z:
	q = ag
	goto f
s:
	if base.F64_ne(b, float64(0)) != 0 {
		goto A
	}
	aq = b
	ar = d
B:
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_mul(d, aq)
	goto g
m:
	if 18437736874454810623 < uint64(as<<1) {
		goto C
	}
	al = base.F64_copysign(float64(1), d)
	if base.F64_eq(d, float64(0)) != 0 {
		goto D
	}
	if base.F64_eq(al, float64(1)) != 0 {
		goto E
	}
	X = 1
F:
	r = X
h:
	if 18437736874454810623 < uint64(O<<1) {
		goto G
	}
	an = base.F64_copysign(float64(1), b)
	if base.F64_eq(b, float64(0)) != 0 {
		goto H
	}
	if base.F64_eq(an, float64(1)) != 0 {
		goto I
	}
	aa = 1
J:
	s = aa
i:
	ad = r*112 + 17580848 + s<<4
	bi = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bj
	goto n
t:
	if !(uint32(H) < 2146435072) {
		e = base.F64_sub(b, b)
		goto a
	}
	aD = Fn12563(m, b, k)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(k)+8))
	w = *(*float64)(unsafe.Add(a, uint32(k)))
	switch aD & 3 {
	default:
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	}
	aU = Fn12561(m, w, v)
	a = m.M
	e = aU
	goto a
M:
	aX = Fn12564(m, w, v, 1)
	a = m.M
	e = aX
	goto a
L:
	aW = Fn12561(m, w, v)
	a = m.M
	e = base.F64_neg(aW)
	goto a
K:
	aV = Fn12564(m, w, v, 1)
	a = m.M
	e = base.F64_neg(aV)
	goto a
u:
	ak = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_copysign(ak, base.F64_neg(e))
	aG = m.G0
	n = aG - 16
	m.G0 = n
	J = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(J) {
		goto N
	}
	if uint32(J) < 1045430272 {
		g = b
		goto c
	}
	a3 = Fn12564(m, b, float64(0), 0)
	a = m.M
	g = a3
c:
	m.G0 = n + 16
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_copysign(ak, base.F64_neg(g))
	goto n
v:
	if !(uint32(I) < 2146435072) {
		f = base.F64_sub(b, b)
		goto b
	}
	aF = Fn12563(m, b, l)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(l)+8))
	y = *(*float64)(unsafe.Add(a, uint32(l)))
	switch aF & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	aZ = Fn12564(m, y, x, 1)
	a = m.M
	f = aZ
	goto b
Q:
	a2 = Fn12561(m, y, x)
	a = m.M
	f = base.F64_neg(a2)
	goto b
P:
	a1 = Fn12564(m, y, x, 1)
	a = m.M
	f = base.F64_neg(a1)
	goto b
O:
	a0 = Fn12561(m, y, x)
	a = m.M
	f = a0
	goto b
N:
	if !(uint32(J) < 2146435072) {
		g = base.F64_sub(b, b)
		goto c
	}
	aH = Fn12563(m, b, n)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(n)+8))
	A = *(*float64)(unsafe.Add(a, uint32(n)))
	switch aH & 3 {
	default:
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	}
	a4 = Fn12564(m, A, z, 1)
	a = m.M
	g = a4
	goto c
T:
	a7 = Fn12561(m, A, z)
	a = m.M
	g = base.F64_neg(a7)
	goto c
S:
	a6 = Fn12564(m, A, z, 1)
	a = m.M
	g = base.F64_neg(a6)
	goto c
R:
	a5 = Fn12561(m, A, z)
	a = m.M
	g = a5
	goto c
C:
	if base.F64_eq(d, d) != 0 {
		goto U
	}
	r = 6
	goto h
D:
	if base.F64_eq(al, float64(1)) != 0 {
		goto V
	}
	Y = 2
W:
	r = Y
	goto h
E:
	X = 4
	goto F
V:
	Y = 3
	goto W
U:
	am = float64(1)
	if base.F64_eq(base.F64_copysign(am, d), am) != 0 {
		goto X
	}
	Z = 0
Y:
	r = Z
	goto h
X:
	Z = 5
	goto Y
G:
	if base.F64_eq(b, b) != 0 {
		goto Z
	}
	s = 6
	goto i
H:
	if base.F64_eq(an, float64(1)) != 0 {
		goto aa
	}
	ab = 2
ab:
	s = ab
	goto i
I:
	aa = 4
	goto J
aa:
	ab = 3
	goto ab
Z:
	ao = float64(1)
	if base.F64_eq(base.F64_copysign(ao, b), ao) != 0 {
		goto ac
	}
	ac = 0
ad:
	s = ac
	goto i
ac:
	ac = 5
	goto ad
A:
	aK = m.G0
	o = aK - 16
	m.G0 = o
	K = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(K) {
		goto ae
	}
	if uint32(K) < 1044816030 {
		h = float64(1)
		goto d
	}
	a8 = Fn12561(m, b, float64(0))
	a = m.M
	h = a8
d:
	m.G0 = o + 16
	aM = m.G0
	p = aM - 16
	m.G0 = p
	L = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < uint32(L) {
		goto af
	}
	if uint32(L) < 1045430272 {
		i = b
		goto e
	}
	bd = Fn12564(m, b, float64(0), 0)
	a = m.M
	i = bd
e:
	m.G0 = p + 16
	aq = i
	ar = base.F64_mul(d, h)
	goto B
ae:
	if !(uint32(K) < 2146435072) {
		h = base.F64_sub(b, b)
		goto d
	}
	aL = Fn12563(m, b, o)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(o)+8))
	C = *(*float64)(unsafe.Add(a, uint32(o)))
	switch aL & 3 {
	default:
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	}
	a9 = Fn12561(m, C, B)
	a = m.M
	h = a9
	goto d
ai:
	bc = Fn12564(m, C, B, 1)
	a = m.M
	h = bc
	goto d
ah:
	bb = Fn12561(m, C, B)
	a = m.M
	h = base.F64_neg(bb)
	goto d
ag:
	ba = Fn12564(m, C, B, 1)
	a = m.M
	h = base.F64_neg(ba)
	goto d
af:
	if !(uint32(L) < 2146435072) {
		i = base.F64_sub(b, b)
		goto e
	}
	aN = Fn12563(m, b, p)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(p)+8))
	E = *(*float64)(unsafe.Add(a, uint32(p)))
	switch aN & 3 {
	default:
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	}
	be = Fn12564(m, E, D, 1)
	a = m.M
	i = be
	goto e
al:
	bh = Fn12561(m, E, D)
	a = m.M
	i = base.F64_neg(bh)
	goto e
ak:
	bg = Fn12564(m, E, D, 1)
	a = m.M
	i = base.F64_neg(bg)
	goto e
aj:
	bf = Fn12561(m, E, D)
	a = m.M
	i = bf
	goto e
y:
	u = Fn2372(m, 24)
	a = m.M
	if u == 0 {
		aQ = Fn4137(m)
		a = m.M
		ag = aQ
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20158236
	af = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < af {
		j = u
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = af + 1
	j = u
	goto o
}
func Fn6138(m *base.Module, l0 int32) int32 {
	a := m.M
	var az, y, c, z, bO, aA, aB, Z, o, bP, bQ, bR, bS, aC, bT, d int32
	var f, bU, p, aD, bV, aa, bW, bX, bY, ab, aE, aF, bZ, A, ac, aG int32
	var aH, R, aI, aJ, g, b0, q, aK, b1, ad, b2, b3, b4, ae, aL, aM int32
	var b5, B, af, aN, aO, S, aP, aQ, h, b6, r, aR, b7, ag, b8, b9 int32
	var ca, ah, aS, aT, cb, C, ai, aU, aV, T, aW, aX, i, cc, s, aY int32
	var cd, aj, ce, cf, cg, ak, aZ, a0, ch, D, al, a1, a2, U, a3, a4 int32
	var E, ci, a5, a6, F, cj, a7, a8, G, ck, a9, ba, H, cl, bb, bc int32
	var am, t, cm, cn, co, cp, bd, cq, e, j, cr, u, be, cs, an, ct int32
	var cu, cv, ao, bf, bg, cw, I, ap, bh, bi, V, bj, bk, k, cx, v int32
	var bl, cy, aq, cz, cA, cB, ar, bm, bn, cC, J, as, bo, bp, W, bq int32
	var br, l, cD, w, bs, cE, at, cF, cG, cH, au, bt, bu, cI, K, av int32
	var bv, bw, X, bx, by, n, cJ, x, bz, cK, aw, cL, cM, cN, ax, bA int32
	var bB, cO, L, ay, bC, bD, Y, bE, bF, N, cP, bG, bH, O, cQ, bI int32
	var bJ, P, cR, bK, bL, Q, cS, bM, bN, b int32
	az = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*uint16)(unsafe.Add(a, uint32(y+8))) = uint16(az)
	c = -1
	z = Fn1648(m, 2048)
	a = m.M
	bO = Fn4654(m, l0, 16989834, z)
	a = m.M
	if z == az {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto b
	}
	Fn2144(m, z)
	a = m.M
b:
	if bO < 0 {
		b = c
		goto a
	}
	Z = 0
	o = Fn2642(m, Z, 20452260, Z, l0, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	if o == 0 {
		b = c
		goto a
	}
	bP = Fn2608(m, o)
	a = m.M
	if bP != 0 {
		goto s
	}
	bQ = Fn2678(m, o)
	a = m.M
	if 0 <= bQ {
		goto s
	}
	aC = -1
K:
	if aC < 0 {
		b = c
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	d = *(*int32)(unsafe.Add(a, uint32(bT+132)))
	f = Fn1648(m, 16)
	a = m.M
	if f == 0 {
		b = c
		goto a
	}
	bU = m.G0
	p = bU - 16
	m.G0 = p
	aD = Fn3052(m, 16989662)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aD
	if aD != 0 {
		goto L
	}
	R = -1
c:
	m.G0 = p + 16
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto t
	}
	Fn2144(m, f)
	a = m.M
t:
	if R < 0 {
		b = c
		goto a
	}
	g = Fn1648(m, 16)
	a = m.M
	if g == 0 {
		b = c
		goto a
	}
	b0 = m.G0
	q = b0 - 16
	m.G0 = q
	aK = Fn3052(m, 16989784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aK
	if aK != 0 {
		goto M
	}
	S = -1
d:
	m.G0 = q + 16
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto u
	}
	Fn2144(m, g)
	a = m.M
u:
	if S < 0 {
		b = c
		goto a
	}
	h = Fn1648(m, 64)
	a = m.M
	if h == 0 {
		b = c
		goto a
	}
	b6 = m.G0
	r = b6 - 16
	m.G0 = r
	aR = Fn3052(m, 16989575)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aR
	if aR != 0 {
		goto N
	}
	T = -1
e:
	m.G0 = r + 16
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto v
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto v
	}
	Fn2144(m, h)
	a = m.M
v:
	if T < 0 {
		b = c
		goto a
	}
	i = Fn1648(m, 64)
	a = m.M
	if i == 0 {
		b = c
		goto a
	}
	cc = m.G0
	s = cc - 16
	m.G0 = s
	aY = Fn3052(m, 16989620)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aY
	if aY != 0 {
		goto O
	}
	U = -1
f:
	m.G0 = s + 16
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto w
	}
	Fn2144(m, i)
	a = m.M
w:
	if U < 0 {
		b = c
		goto a
	}
	E = Fn1648(m, 16)
	a = m.M
	ci = Fn4654(m, l0, 16989654, E)
	a = m.M
	if E == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto g
	}
	Fn2144(m, E)
	a = m.M
g:
	if ci < 0 {
		b = c
		goto a
	}
	F = Fn1648(m, 16)
	a = m.M
	cj = Fn4654(m, l0, 16989776, F)
	a = m.M
	if F == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto h
	}
	Fn2144(m, F)
	a = m.M
h:
	if cj < 0 {
		b = c
		goto a
	}
	G = Fn1648(m, 64)
	a = m.M
	ck = Fn4654(m, l0, 16989567, G)
	a = m.M
	if G == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto i
	}
	Fn2144(m, G)
	a = m.M
i:
	if ck < 0 {
		b = c
		goto a
	}
	H = Fn1648(m, 64)
	a = m.M
	cl = Fn4654(m, l0, 16989612, H)
	a = m.M
	if H == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto j
	}
	Fn2144(m, H)
	a = m.M
j:
	if cl < 0 {
		b = c
		goto a
	}
	am = 0
	t = Fn2642(m, am, 20452280, am, l0, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y+4))) = t
	if t == 0 {
		b = c
		goto a
	}
	cm = Fn2608(m, t)
	a = m.M
	if cm != 0 {
		goto x
	}
	cn = Fn2678(m, t)
	a = m.M
	if 0 <= cn {
		goto x
	}
	bd = -1
P:
	if bd < 0 {
		b = c
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(y+4)))
	e = *(*int32)(unsafe.Add(a, uint32(cq+132)))
	j = Fn1648(m, 8)
	a = m.M
	if j == 0 {
		b = c
		goto a
	}
	cr = m.G0
	u = cr - 16
	m.G0 = u
	be = Fn3052(m, 16989662)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = be
	if be != 0 {
		goto Q
	}
	V = -1
k:
	m.G0 = u + 16
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto y
	}
	Fn2144(m, j)
	a = m.M
y:
	if V < 0 {
		b = c
		goto a
	}
	k = Fn1648(m, 8)
	a = m.M
	if k == 0 {
		b = c
		goto a
	}
	cx = m.G0
	v = cx - 16
	m.G0 = v
	bl = Fn3052(m, 16989784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bl
	if bl != 0 {
		goto R
	}
	W = -1
l:
	m.G0 = v + 16
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto z
	}
	Fn2144(m, k)
	a = m.M
z:
	if W < 0 {
		b = c
		goto a
	}
	l = Fn1648(m, 32)
	a = m.M
	if l == 0 {
		b = c
		goto a
	}
	cD = m.G0
	w = cD - 16
	m.G0 = w
	bs = Fn3052(m, 16989575)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bs
	if bs != 0 {
		goto S
	}
	X = -1
m:
	m.G0 = w + 16
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto A
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto A
	}
	Fn2144(m, l)
	a = m.M
A:
	if X < 0 {
		b = c
		goto a
	}
	n = Fn1648(m, 32)
	a = m.M
	if n == 0 {
		b = c
		goto a
	}
	cJ = m.G0
	x = cJ - 16
	m.G0 = x
	bz = Fn3052(m, 16989620)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bz
	if bz != 0 {
		goto T
	}
	Y = -1
n:
	m.G0 = x + 16
	bE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bE {
		goto B
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bF
	if bF != 0 {
		goto B
	}
	Fn2144(m, n)
	a = m.M
B:
	if Y < 0 {
		b = c
		goto a
	}
	N = Fn1648(m, 8)
	a = m.M
	cP = Fn4654(m, l0, 16989636, N)
	a = m.M
	if N == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bH
	if bH != 0 {
		goto o
	}
	Fn2144(m, N)
	a = m.M
o:
	if cP < 0 {
		b = c
		goto a
	}
	O = Fn1648(m, 8)
	a = m.M
	cQ = Fn4654(m, l0, 16989756, O)
	a = m.M
	if O == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bJ
	if bJ != 0 {
		goto p
	}
	Fn2144(m, O)
	a = m.M
p:
	if cQ < 0 {
		b = c
		goto a
	}
	P = Fn1648(m, 32)
	a = m.M
	cR = Fn4654(m, l0, 16989546, P)
	a = m.M
	if P == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	if bL != 0 {
		goto q
	}
	Fn2144(m, P)
	a = m.M
q:
	if cR < 0 {
		b = c
		goto a
	}
	Q = Fn1648(m, 32)
	a = m.M
	cS = Fn4654(m, l0, 16989588, Q)
	a = m.M
	if Q == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		goto r
	}
	Fn2144(m, Q)
	a = m.M
r:
	b = cS >> 31
a:
	return b
s:
	bR = Fn2619(m, o)
	a = m.M
	bS = Fn4654(m, l0, bR, o)
	a = m.M
	aC = bS
	goto K
L:
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, bV, p+12)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if bW&32 != 0 {
		goto U
	}
	if aa == 20193232 {
		goto V
	}
	bX = Fn2627(m, aa, 20193232)
	a = m.M
	if bX == 0 {
		goto W
	}
V:
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, bY, 16792923)
	a = m.M
	A = -1
C:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		R = A
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aH
	if aH != 0 {
		R = A
		goto c
	}
	Fn2144(m, ac)
	a = m.M
	R = A
	goto c
U:
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aF + 1
Y:
	bZ = Fn1792(m, d, ab, f)
	a = m.M
	A = bZ
	goto C
W:
	Fn4147(m, 16960634, 2799)
	a = m.M
	A = -1
	goto C
M:
	b1 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, b1, q+12)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if b2&32 != 0 {
		goto Z
	}
	if ad == 20193232 {
		goto aa
	}
	b3 = Fn2627(m, ad, 20193232)
	a = m.M
	if b3 == 0 {
		goto ab
	}
aa:
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, b4, 16792923)
	a = m.M
	B = -1
D:
	af = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aN {
		S = B
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aO
	if aO != 0 {
		S = B
		goto d
	}
	Fn2144(m, af)
	a = m.M
	S = B
	goto d
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL + 1
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
ad:
	b5 = Fn1792(m, d, ae, g)
	a = m.M
	B = b5
	goto D
ab:
	Fn4147(m, 16960634, 2799)
	a = m.M
	B = -1
	goto D
N:
	b7 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, b7, r+12)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if b8&32 != 0 {
		goto ae
	}
	if ag == 20193232 {
		goto af
	}
	b9 = Fn2627(m, ag, 20193232)
	a = m.M
	if b9 == 0 {
		goto ag
	}
af:
	ca = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ca, 16792923)
	a = m.M
	C = -1
E:
	ai = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aU {
		T = C
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV
	if aV != 0 {
		T = C
		goto e
	}
	Fn2144(m, ai)
	a = m.M
	T = C
	goto e
ae:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aS + 1
ah:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
ai:
	cb = Fn1792(m, d, ah, h)
	a = m.M
	C = cb
	goto E
ag:
	Fn4147(m, 16960634, 2799)
	a = m.M
	C = -1
	goto E
O:
	cd = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, cd, s+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ce&32 != 0 {
		goto aj
	}
	if aj == 20193232 {
		goto ak
	}
	cf = Fn2627(m, aj, 20193232)
	a = m.M
	if cf == 0 {
		goto al
	}
ak:
	cg = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cg, 16792923)
	a = m.M
	D = -1
F:
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a1 {
		U = D
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = a2
	if a2 != 0 {
		U = D
		goto f
	}
	Fn2144(m, al)
	a = m.M
	U = D
	goto f
aj:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aZ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aZ + 1
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a0 + 1
an:
	ch = Fn1792(m, d, ak, i)
	a = m.M
	D = ch
	goto F
al:
	Fn4147(m, 16960634, 2799)
	a = m.M
	D = -1
	goto F
x:
	co = Fn2619(m, t)
	a = m.M
	cp = Fn4654(m, l0, co, t)
	a = m.M
	bd = cp
	goto P
Q:
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, cs, u+12)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ct&32 != 0 {
		goto ao
	}
	if an == 20193232 {
		goto ap
	}
	cu = Fn2627(m, an, 20193232)
	a = m.M
	if cu == 0 {
		goto aq
	}
ap:
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cv, 16792923)
	a = m.M
	I = -1
G:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bh {
		V = I
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi
	if bi != 0 {
		V = I
		goto k
	}
	Fn2144(m, ap)
	a = m.M
	V = I
	goto k
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bf {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bf + 1
ar:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bg + 1
as:
	cw = Fn1792(m, e, ao, j)
	a = m.M
	I = cw
	goto G
aq:
	Fn4147(m, 16960634, 2799)
	a = m.M
	I = -1
	goto G
R:
	cy = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, cy, v+12)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if cz&32 != 0 {
		goto at
	}
	if aq == 20193232 {
		goto au
	}
	cA = Fn2627(m, aq, 20193232)
	a = m.M
	if cA == 0 {
		goto av
	}
au:
	cB = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cB, 16792923)
	a = m.M
	J = -1
H:
	as = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bo {
		W = J
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bp
	if bp != 0 {
		W = J
		goto l
	}
	Fn2144(m, as)
	a = m.M
	W = J
	goto l
at:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bm {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm + 1
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bn + 1
ax:
	cC = Fn1792(m, e, ar, k)
	a = m.M
	J = cC
	goto H
av:
	Fn4147(m, 16960634, 2799)
	a = m.M
	J = -1
	goto H
S:
	cE = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, cE, w+12)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if cF&32 != 0 {
		goto ay
	}
	if at == 20193232 {
		goto az
	}
	cG = Fn2627(m, at, 20193232)
	a = m.M
	if cG == 0 {
		goto aA
	}
az:
	cH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cH, 16792923)
	a = m.M
	K = -1
I:
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bv {
		X = K
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bw
	if bw != 0 {
		X = K
		goto m
	}
	Fn2144(m, av)
	a = m.M
	X = K
	goto m
ay:
	au = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
aB:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bu + 1
aC:
	cI = Fn1792(m, e, au, l)
	a = m.M
	K = cI
	goto I
aA:
	Fn4147(m, 16960634, 2799)
	a = m.M
	K = -1
	goto I
T:
	cK = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn3054(m, cK, x+12)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if cL&32 != 0 {
		goto aD
	}
	if aw == 20193232 {
		goto aE
	}
	cM = Fn2627(m, aw, 20193232)
	a = m.M
	if cM == 0 {
		goto aF
	}
aE:
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, cN, 16792923)
	a = m.M
	L = -1
J:
	ay = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bC {
		Y = L
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bD
	if bD != 0 {
		Y = L
		goto n
	}
	Fn2144(m, ay)
	a = m.M
	Y = L
	goto n
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bA {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bA + 1
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bB + 1
aH:
	cO = Fn1792(m, e, ax, n)
	a = m.M
	L = cO
	goto J
aF:
	Fn4147(m, 16960634, 2799)
	a = m.M
	L = -1
	goto J
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, d, aP, aQ, G, aR, H, aS, I, J, K, L, N, aT, aU, p int32
	var aV, O, e, P, aW, aX, aY, Q, R, aZ, q, S, T, U, A, a0 int32
	var b, r, a1, a2, a3, c, V, a4, a5, B, s, a6, W, t, X, Y int32
	var a7, a8, a9, Z, g, aa, ab, ac, ba, bb, l, ad, ae, af, bc, C int32
	var ag, f, n, ah, ai, h, aj, ak, al, am, bd, an, ao, i, be, ap int32
	var aq, bf, bg, bh, D, u, bi, ar, v, as, at, bj, bk, bl, au, av int32
	var aw, ax, bm, ay, bn, az, bo, bp, aA, E, bq, j, aB, br, bs, k int32
	var bt, w, aC, bu, bv, bw, bx, x, F, aD, aE, o, aF, aG, aH, by int32
	var aI, y, aJ, aK, bz, bA, aL, z, aM, aN int32
	_, _ = bd, bx
	aO = m.G0
	d = aO - 32
	m.G0 = d
	aP = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	if aQ == 0 {
		goto a
	}
	G = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(aR+88)))
	if H == G {
		I = G
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aS
v:
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if J == 0 {
		goto k
	}
	K = l0 + 40
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto k
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aT = Fn6206(m, l0, J, L)
	a = m.M
	if aT < N {
		goto a
	}
k:
	aU = m.G0
	p = aU - 16
	m.G0 = p
	if l1 != 0 {
		goto w
	}
	e = 20198636
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if P == 0 {
		q = e
		goto f
	}
	aW = Fn1799(m, P, e, p+12)
	a = m.M
	if aW != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aY = Fn1807(m, aX, e, e)
	a = m.M
	if aY == 0 {
		q = e
		goto f
	}
y:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto l
	}
	Fn2144(m, e)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aZ
f:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 2865
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	S = 17040599
	T = 16
	U = d + T
	A = 0
	a0 = m.G0
	b = a0 - T
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	r = Fn4648(m, S, A)
	a = m.M
	if r < A {
		c = A
		goto g
	}
	if r != 0 {
		goto z
	}
	c = 20198636
g:
	m.G0 = b + 16
	V = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto A
	}
	if V == 0 {
		goto m
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a5 == a4 {
		goto m
	}
	B = 0
	s = 20453936
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	W = a6 + B
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if Y != 0 {
		goto h
	}
	Fn2144(m, t)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	m.T0[a8].(func(*base.Module, int32, int32))(m, a7, 0)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9 != 0 {
		B = B + 4
		s = s + 32
		goto B
	}
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z+132))) = 2863
a:
	m.G0 = d + 32
	return
w:
	aV = Fn12685(m, l1)
	a = m.M
	O = Fn3123(m, l1, aV, 16798100)
	a = m.M
	if O != 0 {
		e = O
		goto x
	}
	q = 0
	goto f
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	if r == 1 {
		a2 = Fn4649(m, b+8, b+4)
		a = m.M
		c = a2
		goto g
	}
	a3 = Fn4650(m, b+8, b+4, 0, r)
	a = m.M
	c = a3
	goto g
A:
	g = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if g != 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
D:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn860(m, bb, g, c, ba)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	if l != 0 {
		goto b
	}
	af = 619
	bc = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = Fn4110(m, C)
	a = m.M
	f = Fn1776(m)
	a = m.M
	if f == bc {
		goto c
	}
	n = Fn925(m, 16961100, 16879765, af)
	a = m.M
	if n != 0 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	Fn4131(m, ag)
	a = m.M
F:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+520)))
	switch be {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	if l != 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bf == 0 {
		goto p
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[60]))
	if bh == bg {
		goto p
	}
	D = 0
	u = 20453936
L:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ar = bi + D
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	if v == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto i
	}
	Fn2144(m, v)
	a = m.M
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(u+-28)))
	m.T0[bk].(func(*base.Module, int32, int32))(m, bj, 0)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if bl != 0 {
		D = D + 4
		u = u + 32
		goto L
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if au == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(au+132))) = 2863
M:
	goto a
E:
	h = Fn1402(m, C, n, f, 0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto q
	}
	Fn2144(m, f)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	Fn2144(m, n)
	a = m.M
r:
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+20))) = af
	Fn4100(m, C, ag)
	a = m.M
	bd = Fn5136(m, h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 36
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 44
	goto b
K:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto t
	}
	Fn2144(m, l)
	a = m.M
t:
	ax = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if ay == ax {
		az = ax
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bn
N:
	if az == 0 {
		goto a
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = bp + 88
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bo
	*(*int32)(unsafe.Add(a, uint32(d))) = 16879765
	bq = m.G0
	j = bq - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d
	aB = j + 12
	Fn2994(m, aB)
	a = m.M
	br = Fn3065(m, aB, 16911619, d)
	a = m.M
	if -1 < br {
		goto O
	}
	Fn2998(m, j+12)
	a = m.M
	k = 0
P:
	m.G0 = j + 48
	if k == 0 {
		goto Q
	}
	bt = m.G0
	w = bt - 16
	m.G0 = w
	aC = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if bu&64 != 0 {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	bx = Fn4103(m, bw, 17046154, w)
	a = m.M
	o = -1
d:
	m.G0 = w + 16
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto u
	}
	Fn2144(m, k)
	a = m.M
u:
	if -1 < o {
		goto e
	}
Q:
	aH = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = by + 88
	y = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	if y == aH {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = bA + 88
	z = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	if z == bz {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto j
	}
	Fn2144(m, z)
	a = m.M
j:
	goto a
O:
	bs = Fn3011(m, j+12)
	a = m.M
	k = bs
	goto P
R:
	x = Fn1146(m, E, k)
	a = m.M
	if x == 0 {
		o = -1
		goto d
	}
	F = 0
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		o = F
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		o = F
		goto d
	}
	Fn2144(m, x)
	a = m.M
	o = F
	goto d
}
func Fn6223(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aV, f, aW, aX, J, aY, K, aZ, L, N, O, P, Q, a0, a1, q int32
	var a2, R, d, S, a3, a4, a5, T, U, a6, r, a7, s, a8, V, e int32
	var W, a9, ba, bb, X, Y, bc, t, Z, aa, ab, D, bd, b, u, be int32
	var bf, bg, c, ac, bh, bi, E, v, bj, ad, w, ae, af, bk, bl, bm int32
	var ag, h, ah, ai, aj, bn, bo, n, ak, al, am, bp, F, an, g, o int32
	var ao, ap, i, aq, ar, as, at, bq, au, av, j, br, aw, ax, bs, bt int32
	var bu, G, x, bv, ay, y, az, aA, bw, bx, by, aB, aC, aD, aE, bz int32
	var aF, bA, aG, bB, bC, aH, H, bD, k, aI, bE, bF, l, bG, z, aJ int32
	var bH, bI, bJ, bK, A, I, aK, aL, p, aM, aN, aO, bL, aP, B, aQ int32
	var aR, bM, bN, aS, C, aT, aU int32
	_, _ = bq, bK
	aV = m.G0
	f = aV - 32
	m.G0 = f
	aW = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+24)))
	if aX == 0 {
		goto a
	}
	J = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(aY+88)))
	if K == J {
		L = J
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aZ
x:
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if N == 0 {
		goto l
	}
	O = l0 + 40
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto l
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	a0 = Fn6206(m, l0, N, P)
	a = m.M
	if a0 < Q {
		goto a
	}
l:
	a1 = m.G0
	q = a1 - 16
	m.G0 = q
	if l1 != 0 {
		goto y
	}
	d = 20198636
z:
	S = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if S == 0 {
		r = d
		goto f
	}
	a3 = Fn1799(m, S, d, q+12)
	a = m.M
	if a3 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	a5 = Fn1807(m, a4, d, d)
	a = m.M
	if a5 == 0 {
		r = d
		goto f
	}
A:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = a6
f:
	m.G0 = q + 16
	a7 = m.G0
	s = a7 - 16
	m.G0 = s
	if l2 != 0 {
		goto B
	}
	e = 20198636
C:
	W = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if W == 0 {
		t = e
		goto g
	}
	a9 = Fn1799(m, W, e, s+12)
	a = m.M
	if a9 != 0 {
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bb = Fn1807(m, ba, e, e)
	a = m.M
	if bb == 0 {
		t = e
		goto g
	}
D:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bc
g:
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	Z = 17037738
	aa = 16
	ab = f + aa
	D = 0
	bd = m.G0
	b = bd - aa
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	u = Fn4648(m, Z, D)
	a = m.M
	if u < D {
		c = D
		goto h
	}
	if u != 0 {
		goto E
	}
	c = 20198636
h:
	m.G0 = b + 16
	ac = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto F
	}
	if ac == 0 {
		goto o
	}
	bh = 0
	bi = *(*int32)(unsafe.Add(a, _consts[60]))
	if bi == bh {
		goto o
	}
	E = 0
	v = 20453936
G:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ad = bj + E
	w = *(*int32)(unsafe.Add(a, uint32(ad)))
	if w == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	bk = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(v+-28)))
	m.T0[bl].(func(*base.Module, int32, int32))(m, bk, 0)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if bm != 0 {
		E = E + 4
		v = v + 32
		goto G
	}
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ag == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag+132))) = 2863
a:
	m.G0 = f + 32
	return
y:
	a2 = Fn12685(m, l1)
	a = m.M
	R = Fn3123(m, l1, a2, 16798100)
	a = m.M
	if R != 0 {
		d = R
		goto z
	}
	r = 0
	goto f
B:
	a8 = Fn12685(m, l2)
	a = m.M
	V = Fn3123(m, l2, a8, 16798100)
	a = m.M
	if V != 0 {
		e = V
		goto C
	}
	t = 0
	goto g
E:
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	if u == 1 {
		bf = Fn4649(m, b+8, b+4)
		a = m.M
		c = bf
		goto h
	}
	bg = Fn4650(m, b+8, b+4, 0, u)
	a = m.M
	c = bg
	goto h
F:
	h = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	if h != 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aj + 1
I:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn860(m, bo, h, c, bn)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto p
	}
	Fn2144(m, h)
	a = m.M
p:
	if n != 0 {
		goto b
	}
	am = 781
	bp = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	an = Fn4110(m, F)
	a = m.M
	g = Fn1776(m)
	a = m.M
	if g == bp {
		goto c
	}
	o = Fn925(m, 16961100, 16894174, am)
	a = m.M
	if o != 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	Fn4131(m, an)
	a = m.M
K:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+520)))
	switch br {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	if n != 0 {
		goto P
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bs == 0 {
		goto r
	}
	bt = 0
	bu = *(*int32)(unsafe.Add(a, _consts[60]))
	if bu == bt {
		goto r
	}
	G = 0
	x = 20453936
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ay = bv + G
	y = *(*int32)(unsafe.Add(a, uint32(ay)))
	if y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto j
	}
	Fn2144(m, y)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(x+-28)))
	m.T0[bx].(func(*base.Module, int32, int32))(m, bw, 0)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if by != 0 {
		G = G + 4
		x = x + 32
		goto Q
	}
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aB == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aB+132))) = 2863
R:
	goto a
J:
	i = Fn1402(m, F, o, g, 0)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto s
	}
	Fn2144(m, g)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto t
	}
	Fn2144(m, o)
	a = m.M
t:
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+20))) = am
	Fn4100(m, F, an)
	a = m.M
	bq = Fn5136(m, i)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto u
	}
	Fn2144(m, i)
	a = m.M
u:
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(j+520))) = 2
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(j+304))) = 36
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(j+520))) = 2
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(j+304))) = 44
	goto b
P:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto v
	}
	Fn2144(m, n)
	a = m.M
v:
	aE = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if aF == aE {
		aG = aE
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	aG = bA
S:
	if aG == 0 {
		goto a
	}
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = bC + 88
	H = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bB
	*(*int32)(unsafe.Add(a, uint32(f))) = 16894174
	bD = m.G0
	k = bD - 48
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	aI = k + 12
	Fn2994(m, aI)
	a = m.M
	bE = Fn3065(m, aI, 16911619, f)
	a = m.M
	if -1 < bE {
		goto T
	}
	Fn2998(m, k+12)
	a = m.M
	l = 0
U:
	m.G0 = k + 48
	if l == 0 {
		goto V
	}
	bG = m.G0
	z = bG - 16
	m.G0 = z
	aJ = *(*int32)(unsafe.Add(a, uint32(H+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if bH&64 != 0 {
		goto W
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	bK = Fn4103(m, bJ, 17046154, z)
	a = m.M
	p = -1
d:
	m.G0 = z + 16
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto w
	}
	Fn2144(m, l)
	a = m.M
w:
	if -1 < p {
		goto e
	}
V:
	aO = 0
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = bL + 88
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	if B == aO {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto e
	}
	Fn2144(m, B)
	a = m.M
e:
	bM = 0
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = bN + 88
	C = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = H
	if C == bM {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto k
	}
	Fn2144(m, C)
	a = m.M
k:
	goto a
T:
	bF = Fn3011(m, k+12)
	a = m.M
	l = bF
	goto U
W:
	A = Fn1146(m, H, l)
	a = m.M
	if A == 0 {
		p = -1
		goto d
	}
	I = 0
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		p = I
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		p = I
		goto d
	}
	Fn2144(m, A)
	a = m.M
	p = I
	goto d
}
func Fn6233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, e, aJ, aK, D, aL, E, aM, F, G, H, I, J, aN, aO, K int32
	var L, N, O, x, aP, b, o, aQ, aR, aS, c, P, aT, aU, y, p int32
	var aV, Q, q, R, S, aW, aX, aY, T, f, U, V, W, aZ, a0, k int32
	var X, Y, Z, a1, z, aa, d, l, ab, ac, g, ad, ae, af, ag, a2 int32
	var ah, ai, h, a3, aj, ak, a4, a5, a6, A, r, a7, al, s, am, an int32
	var a8, a9, ba, ao, ap, aq, ar, bb, as, bc, at, bd, be, au, B, bf int32
	var i, av, bg, bh, j, bi, t, aw, bj, bk, bl, bm, u, C, ax, ay int32
	var n, az, aA, aB, bn, aC, v, aD, aE, bo, bp, aF, w, aG, aH int32
	_, _ = a2, bm
	aI = m.G0
	e = aI - 32
	m.G0 = e
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+44)))
	if aK == 0 {
		goto a
	}
	D = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if E == D {
		F = D
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aM
t:
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G == 0 {
		goto j
	}
	H = l0 + 40
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto j
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	aN = Fn6206(m, l0, G, I)
	a = m.M
	if aN < J {
		goto a
	}
j:
	if l1 != 0 {
		goto u
	}
	K = 20198636
v:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	L = 17037769
	N = 16
	O = e + N
	x = 0
	aP = m.G0
	b = aP - N
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	o = Fn4648(m, L, x)
	a = m.M
	if o < x {
		c = x
		goto f
	}
	if o != 0 {
		goto w
	}
	c = 20198636
f:
	m.G0 = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto x
	}
	if P == 0 {
		goto k
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[60]))
	if aU == aT {
		goto k
	}
	y = 0
	p = 20453936
y:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	Q = aV + y
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(p+-28)))
	m.T0[aX].(func(*base.Module, int32, int32))(m, aW, 0)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if aY != 0 {
		y = y + 4
		p = p + 32
		goto y
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T+132))) = 2863
a:
	m.G0 = e + 32
	return
u:
	aO = Fn3050(m, l1, l2, 0, 16798100, 0)
	a = m.M
	K = aO
	goto v
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if o == 1 {
		aR = Fn4649(m, b+8, b+4)
		a = m.M
		c = aR
		goto f
	}
	aS = Fn4650(m, b+8, b+4, 0, o)
	a = m.M
	c = aS
	goto f
x:
	f = *(*int32)(unsafe.Add(a, uint32(P+44)))
	if f != 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
A:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn860(m, a0, f, c, aZ)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if k != 0 {
		goto b
	}
	Z = 802
	a1 = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn4110(m, z)
	a = m.M
	d = Fn1776(m)
	a = m.M
	if d == a1 {
		goto c
	}
	l = Fn925(m, 16961100, 16795279, Z)
	a = m.M
	if l != 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	Fn4131(m, aa)
	a = m.M
C:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h+520)))
	switch a3 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	if k != 0 {
		goto H
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if a4 == 0 {
		goto n
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a6 == a5 {
		goto n
	}
	A = 0
	r = 20453936
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	al = a7 + A
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(r+-28)))
	m.T0[a9].(func(*base.Module, int32, int32))(m, a8, 0)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if ba != 0 {
		A = A + 4
		r = r + 32
		goto I
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ao+132))) = 2863
J:
	goto a
B:
	g = Fn1402(m, z, l, d, 0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	Fn2144(m, l)
	a = m.M
p:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = Z
	Fn4100(m, z, aa)
	a = m.M
	a2 = Fn5136(m, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 36
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 44
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto r
	}
	Fn2144(m, k)
	a = m.M
r:
	ar = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if as == ar {
		at = ar
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bc
K:
	if at == 0 {
		goto a
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	au = be + 88
	B = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bd
	*(*int32)(unsafe.Add(a, uint32(e))) = 16795279
	bf = m.G0
	i = bf - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	av = i + 12
	Fn2994(m, av)
	a = m.M
	bg = Fn3065(m, av, 16911619, e)
	a = m.M
	if -1 < bg {
		goto L
	}
	Fn2998(m, i+12)
	a = m.M
	j = 0
M:
	m.G0 = i + 48
	if j == 0 {
		goto N
	}
	bi = m.G0
	t = bi - 16
	m.G0 = t
	aw = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if bj&64 != 0 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = Fn4103(m, bl, 17046154, t)
	a = m.M
	n = -1
d:
	m.G0 = t + 16
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto s
	}
	Fn2144(m, j)
	a = m.M
s:
	if -1 < n {
		goto e
	}
N:
	aB = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bn + 88
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if v == aB {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bp + 88
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	if w == bo {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	goto a
L:
	bh = Fn3011(m, i+12)
	a = m.M
	j = bh
	goto M
O:
	u = Fn1146(m, B, j)
	a = m.M
	if u == 0 {
		n = -1
		goto d
	}
	C = 0
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		n = C
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		n = C
		goto d
	}
	Fn2144(m, u)
	a = m.M
	n = C
	goto d
}
func Fn6235(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, e, aJ, aK, D, aL, E, aM, F, G, H, I, J, aN, aO, K int32
	var L, N, O, x, aP, b, o, aQ, aR, aS, c, P, aT, aU, y, p int32
	var aV, Q, q, R, S, aW, aX, aY, T, f, U, V, W, aZ, a0, k int32
	var X, Y, Z, a1, z, aa, d, l, ab, ac, g, ad, ae, af, ag, a2 int32
	var ah, ai, h, a3, aj, ak, a4, a5, a6, A, r, a7, al, s, am, an int32
	var a8, a9, ba, ao, ap, aq, ar, bb, as, bc, at, bd, be, au, B, bf int32
	var i, av, bg, bh, j, bi, t, aw, bj, bk, bl, bm, u, C, ax, ay int32
	var n, az, aA, aB, bn, aC, v, aD, aE, bo, bp, aF, w, aG, aH int32
	_, _ = a2, bm
	aI = m.G0
	e = aI - 32
	m.G0 = e
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+48)))
	if aK == 0 {
		goto a
	}
	D = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if E == D {
		F = D
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aM
t:
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G == 0 {
		goto j
	}
	H = l0 + 40
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto j
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	aN = Fn6206(m, l0, G, I)
	a = m.M
	if aN < J {
		goto a
	}
j:
	if l1 != 0 {
		goto u
	}
	K = 20198636
v:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	L = 17037769
	N = 16
	O = e + N
	x = 0
	aP = m.G0
	b = aP - N
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	o = Fn4648(m, L, x)
	a = m.M
	if o < x {
		c = x
		goto f
	}
	if o != 0 {
		goto w
	}
	c = 20198636
f:
	m.G0 = b + 16
	P = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto x
	}
	if P == 0 {
		goto k
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[60]))
	if aU == aT {
		goto k
	}
	y = 0
	p = 20453936
y:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	Q = aV + y
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(p+-28)))
	m.T0[aX].(func(*base.Module, int32, int32))(m, aW, 0)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if aY != 0 {
		y = y + 4
		p = p + 32
		goto y
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T+132))) = 2863
a:
	m.G0 = e + 32
	return
u:
	aO = Fn3050(m, l1, l2, 0, 16798100, 0)
	a = m.M
	K = aO
	goto v
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if o == 1 {
		aR = Fn4649(m, b+8, b+4)
		a = m.M
		c = aR
		goto f
	}
	aS = Fn4650(m, b+8, b+4, 0, o)
	a = m.M
	c = aS
	goto f
x:
	f = *(*int32)(unsafe.Add(a, uint32(P+48)))
	if f != 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
A:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn860(m, a0, f, c, aZ)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if k != 0 {
		goto b
	}
	Z = 806
	a1 = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn4110(m, z)
	a = m.M
	d = Fn1776(m)
	a = m.M
	if d == a1 {
		goto c
	}
	l = Fn925(m, 16961100, 16944948, Z)
	a = m.M
	if l != 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	Fn4131(m, aa)
	a = m.M
C:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h+520)))
	switch a3 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	if k != 0 {
		goto H
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if a4 == 0 {
		goto n
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a6 == a5 {
		goto n
	}
	A = 0
	r = 20453936
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	al = a7 + A
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(r+-28)))
	m.T0[a9].(func(*base.Module, int32, int32))(m, a8, 0)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if ba != 0 {
		A = A + 4
		r = r + 32
		goto I
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ao+132))) = 2863
J:
	goto a
B:
	g = Fn1402(m, z, l, d, 0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto o
	}
	Fn2144(m, d)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	Fn2144(m, l)
	a = m.M
p:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = Z
	Fn4100(m, z, aa)
	a = m.M
	a2 = Fn5136(m, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 36
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 44
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto r
	}
	Fn2144(m, k)
	a = m.M
r:
	ar = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if as == ar {
		at = ar
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bc
K:
	if at == 0 {
		goto a
	}
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[0]))
	au = be + 88
	B = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bd
	*(*int32)(unsafe.Add(a, uint32(e))) = 16944948
	bf = m.G0
	i = bf - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	av = i + 12
	Fn2994(m, av)
	a = m.M
	bg = Fn3065(m, av, 16911619, e)
	a = m.M
	if -1 < bg {
		goto L
	}
	Fn2998(m, i+12)
	a = m.M
	j = 0
M:
	m.G0 = i + 48
	if j == 0 {
		goto N
	}
	bi = m.G0
	t = bi - 16
	m.G0 = t
	aw = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if bj&64 != 0 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bk
	bl = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = Fn4103(m, bl, 17046154, t)
	a = m.M
	n = -1
d:
	m.G0 = t + 16
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto s
	}
	Fn2144(m, j)
	a = m.M
s:
	if -1 < n {
		goto e
	}
N:
	aB = 0
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bn + 88
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if v == aB {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bp + 88
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	if w == bo {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	goto a
L:
	bh = Fn3011(m, i+12)
	a = m.M
	j = bh
	goto M
O:
	u = Fn1146(m, B, j)
	a = m.M
	if u == 0 {
		n = -1
		goto d
	}
	C = 0
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		n = C
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		n = C
		goto d
	}
	Fn2144(m, u)
	a = m.M
	n = C
	goto d
}
func Fn6237(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, aM, l, I, aN, aO, J, aP, K, aQ, L, N, O, P, B, aR int32
	var Q, n, aS, b, q, aT, aU, aV, c, R, aW, aX, C, r, aY, S int32
	var s, T, U, aZ, a0, a1, V, f, D, W, X, Y, a2, a3, g, Z int32
	var aa, ab, a4, E, ac, e, o, ad, ae, h, af, ag, ah, ai, a5, aj int32
	var ak, i, a6, al, am, an, a7, a8, a9, F, t, ba, ao, u, ap, aq int32
	var bb, bc, bd, ar, be, v, as, bf, bg, at, au, av, bh, aw, bi, ax int32
	var bj, bk, ay, G, bl, j, az, bm, bn, k, bo, w, aA, bp, bq, br int32
	var bs, x, H, aB, aC, p, aD, aE, aF, bt, aG, y, aH, aI, bu, bv int32
	var aJ, z, aK, aL, d int32
	_, _ = a5, bs
	A = 0
	aM = m.G0
	l = aM - 16
	m.G0 = l
	I = 52
	aN = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+I)))
	if aO == A {
		d = A
		goto a
	}
	J = 0
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(aP+88)))
	if K == J {
		L = J
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aQ
t:
	if L != 0 {
		d = A
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if N == 0 {
		goto j
	}
	O = l0 + 40
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto j
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	aR = Fn6206(m, l0, N, P)
	a = m.M
	if aR < B {
		d = B
		goto a
	}
j:
	Q = 17040221
	n = 0
	aS = m.G0
	b = aS - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	q = Fn4648(m, Q, n)
	a = m.M
	if q < n {
		c = n
		goto f
	}
	if q != 0 {
		goto u
	}
	c = 20198636
f:
	m.G0 = b + 16
	R = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto v
	}
	if R == 0 {
		goto k
	}
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[60]))
	if aX == aW {
		goto k
	}
	C = 0
	r = 20453936
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	S = aY + C
	s = *(*int32)(unsafe.Add(a, uint32(S)))
	if s == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if U != 0 {
		goto g
	}
	Fn2144(m, s)
	a = m.M
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r+-28)))
	m.T0[a0].(func(*base.Module, int32, int32))(m, aZ, 0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a1 != 0 {
		C = C + 4
		r = r + 32
		goto w
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if V == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(V+132))) = 2863
x:
	d = 0
a:
	m.G0 = l + 16
	return d
u:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if q == 1 {
		aU = Fn4649(m, b+8, b+4)
		a = m.M
		c = aU
		goto f
	}
	aV = Fn4650(m, b+8, b+4, 0, q)
	a = m.M
	c = aV
	goto f
v:
	f = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if f != 0 {
		goto y
	}
	D = 0
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		d = D
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		d = D
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = D
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
z:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Fn860(m, a3, f, c, a2)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if g != 0 {
		goto b
	}
	ab = 811
	a4 = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn4110(m, E)
	a = m.M
	e = Fn1776(m)
	a = m.M
	if e == a4 {
		goto c
	}
	o = Fn925(m, 16961100, 16919047, ab)
	a = m.M
	if o != 0 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	Fn4131(m, ac)
	a = m.M
B:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i+520)))
	switch a6 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto m
	}
	Fn2144(m, c)
	a = m.M
m:
	if g != 0 {
		goto G
	}
	an = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if a7 == an {
		goto n
	}
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a9 == a8 {
		goto n
	}
	F = 0
	t = 20453936
H:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ao = ba + F
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	if u == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto h
	}
	Fn2144(m, u)
	a = m.M
h:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bc = *(*int32)(unsafe.Add(a, uint32(t+-28)))
	m.T0[bc].(func(*base.Module, int32, int32))(m, bb, 0)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	if bd != 0 {
		F = F + 4
		t = t + 32
		goto H
	}
n:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ar == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(ar+132))) = 2863
I:
	d = an
	goto a
A:
	h = Fn1402(m, E, o, e, 0)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto p
	}
	Fn2144(m, o)
	a = m.M
p:
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ab
	Fn4100(m, E, ac)
	a = m.M
	a5 = Fn5136(m, h)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto q
	}
	Fn2144(m, h)
	a = m.M
q:
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 36
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 44
	goto b
G:
	be = m.G0
	v = be - 16
	m.G0 = v
	as = Fn1653(m, g, v+12)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bf == 0 {
		goto J
	}
	bg = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bg, 16900847)
	a = m.M
J:
	m.G0 = v + 16
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto r
	}
	Fn2144(m, g)
	a = m.M
r:
	av = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*int32)(unsafe.Add(a, uint32(bh+88)))
	if aw == av {
		ax = av
		goto K
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bi
K:
	if ax == 0 {
		d = as
		goto a
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = bk + 88
	G = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bj
	*(*int32)(unsafe.Add(a, uint32(l))) = 16919047
	bl = m.G0
	j = bl - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	az = j + 12
	Fn2994(m, az)
	a = m.M
	bm = Fn3065(m, az, 16911619, l)
	a = m.M
	if -1 < bm {
		goto L
	}
	Fn2998(m, j+12)
	a = m.M
	k = 0
M:
	m.G0 = j + 48
	if k == 0 {
		goto N
	}
	bo = m.G0
	w = bo - 16
	m.G0 = w
	aA = *(*int32)(unsafe.Add(a, uint32(G+4)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if bp&64 != 0 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	bs = Fn4103(m, br, 17046154, w)
	a = m.M
	p = -1
d:
	m.G0 = w + 16
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto s
	}
	Fn2144(m, k)
	a = m.M
s:
	if -1 < p {
		goto e
	}
N:
	aF = 0
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = bt + 88
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	if y == aF {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = bv + 88
	z = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	if z == bu {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto i
	}
	Fn2144(m, z)
	a = m.M
i:
	d = as
	goto a
L:
	bn = Fn3011(m, j+12)
	a = m.M
	k = bn
	goto M
O:
	x = Fn1146(m, G, k)
	a = m.M
	if x == 0 {
		p = -1
		goto d
	}
	H = 0
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		p = H
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		p = H
		goto d
	}
	Fn2144(m, x)
	a = m.M
	p = H
	goto d
}
func Fn6247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, b, aJ, aK, D, aL, E, aM, F, G, H, I, J, aN, K, L int32
	var N, O, x, aO, c, o, aP, aQ, aR, d, P, aS, aT, p, y, aU int32
	var Q, q, R, S, aV, aW, aX, T, f, U, V, W, aY, aZ, k, X int32
	var Y, Z, a0, z, aa, e, l, ab, ac, g, ad, ae, af, ag, a1, ah int32
	var ai, h, a2, aj, ak, a3, a4, a5, r, A, a6, al, s, am, an, a7 int32
	var a8, a9, ao, ap, aq, ar, ba, as, bb, at, bc, bd, au, B, be, i int32
	var av, bf, bg, j, bh, t, aw, bi, bj, bk, bl, u, C, ax, ay, n int32
	var az, aA, aB, bm, aC, v, aD, aE, bn, bo, aF, w, aG, aH int32
	_, _ = a1, bl
	aI = m.G0
	b = aI - 48
	m.G0 = b
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+72)))
	if aK == 0 {
		goto a
	}
	D = 0
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if E == D {
		F = D
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aM
t:
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if G == 0 {
		goto j
	}
	H = l0 + 40
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto j
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	aN = Fn6206(m, l0, G, I)
	a = m.M
	if aN < J {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	K = 2865
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	L = 17030236
	N = 16
	O = b + N
	x = 0
	aO = m.G0
	c = aO - N
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	o = Fn4648(m, L, x)
	a = m.M
	if o < x {
		d = x
		goto f
	}
	if o != 0 {
		goto u
	}
	d = 20198636
f:
	m.G0 = c + 16
	P = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d != 0 {
		goto v
	}
	if P == 0 {
		goto k
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[60]))
	if aT == aS {
		goto k
	}
	p = 20453936
	y = 0
w:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	Q = aU + y
	q = *(*int32)(unsafe.Add(a, uint32(Q)))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto g
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aW = *(*int32)(unsafe.Add(a, uint32(p+-28)))
	m.T0[aW].(func(*base.Module, int32, int32))(m, aV, 0)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if aX != 0 {
		p = p + 32
		y = y + 4
		goto w
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if T == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T+132))) = 2863
a:
	m.G0 = b + 48
	return
u:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	if o == 1 {
		aQ = Fn4649(m, c+8, c+4)
		a = m.M
		d = aQ
		goto f
	}
	aR = Fn4650(m, c+8, c+4, 0, o)
	a = m.M
	d = aR
	goto f
v:
	f = *(*int32)(unsafe.Add(a, uint32(P+72)))
	if f != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
y:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	k = Fn860(m, aZ, f, d, aY)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if k != 0 {
		goto b
	}
	Z = 658
	a0 = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn4110(m, z)
	a = m.M
	e = Fn1776(m)
	a = m.M
	if e == a0 {
		goto c
	}
	l = Fn925(m, 16961100, 16894134, Z)
	a = m.M
	if l != 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	Fn4131(m, aa)
	a = m.M
A:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+520)))
	switch a2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	if k != 0 {
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if a3 == 0 {
		goto n
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a5 == a4 {
		goto n
	}
	r = 20453936
	A = 0
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	al = a6 + A
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	if s == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(r+-28)))
	m.T0[a8].(func(*base.Module, int32, int32))(m, a7, 0)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a9 != 0 {
		r = r + 32
		A = A + 4
		goto G
	}
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ao == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ao+132))) = 2863
H:
	goto a
z:
	g = Fn1402(m, z, l, e, 0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	Fn2144(m, l)
	a = m.M
p:
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+20))) = Z
	Fn4100(m, z, aa)
	a = m.M
	a1 = Fn5136(m, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto q
	}
	Fn2144(m, g)
	a = m.M
q:
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 36
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(h+520))) = 2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(h+304))) = 44
	goto b
F:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto r
	}
	Fn2144(m, k)
	a = m.M
r:
	ar = 0
	ba = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(ba+88)))
	if as == ar {
		at = ar
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = bb
I:
	if at == 0 {
		goto a
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	au = bd + 88
	B = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bc
	*(*int32)(unsafe.Add(a, uint32(b))) = 16894134
	be = m.G0
	i = be - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	av = i + 12
	Fn2994(m, av)
	a = m.M
	bf = Fn3065(m, av, 16911619, b)
	a = m.M
	if -1 < bf {
		goto J
	}
	Fn2998(m, i+12)
	a = m.M
	j = 0
K:
	m.G0 = i + 48
	if j == 0 {
		goto L
	}
	bh = m.G0
	t = bh - 16
	m.G0 = t
	aw = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if bi&64 != 0 {
		goto M
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	bl = Fn4103(m, bk, 17046154, t)
	a = m.M
	n = -1
d:
	m.G0 = t + 16
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto s
	}
	Fn2144(m, j)
	a = m.M
s:
	if -1 < n {
		goto e
	}
L:
	aB = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = bm + 88
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	if v == aB {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	aF = bo + 88
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	if w == bn {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto i
	}
	Fn2144(m, w)
	a = m.M
i:
	goto a
J:
	bg = Fn3011(m, i+12)
	a = m.M
	j = bg
	goto K
M:
	u = Fn1146(m, B, j)
	a = m.M
	if u == 0 {
		n = -1
		goto d
	}
	C = 0
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		n = C
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		n = C
		goto d
	}
	Fn2144(m, u)
	a = m.M
	n = C
	goto d
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aO, e, aP, aQ, G, aR, H, aS, I, J, K, L, N, aT, aU, p int32
	var aV, O, d, P, aW, aX, aY, Q, R, aZ, q, S, T, U, A, a0 int32
	var b, r, a1, a2, a3, c, V, a4, a5, B, s, a6, W, t, X, Y int32
	var a7, a8, a9, Z, g, aa, ab, ac, ba, bb, l, ad, ae, af, bc, C int32
	var ag, f, n, ah, ai, h, aj, ak, al, am, bd, an, ao, i, be, ap int32
	var aq, bf, bg, bh, D, u, bi, ar, v, as, at, bj, bk, bl, au, av int32
	var aw, ax, bm, ay, bn, az, bo, bp, aA, E, bq, j, aB, br, bs, k int32
	var bt, w, aC, bu, bv, bw, bx, x, F, aD, aE, o, aF, aG, aH, by int32
	var aI, y, aJ, aK, bz, bA, aL, z, aM, aN int32
	_, _ = bd, bx
	aO = m.G0
	e = aO - 32
	m.G0 = e
	aP = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+84)))
	if aQ == 0 {
		goto a
	}
	G = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(aR+88)))
	if H == G {
		I = G
		goto v
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H+4)))
	I = aS
v:
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if J == 0 {
		goto k
	}
	K = l0 + 40
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		goto k
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aT = Fn6206(m, l0, J, L)
	a = m.M
	if aT < N {
		goto a
	}
k:
	aU = m.G0
	p = aU - 16
	m.G0 = p
	if l1 != 0 {
		goto w
	}
	d = 20198636
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if P == 0 {
		q = d
		goto f
	}
	aW = Fn1799(m, P, d, p+12)
	a = m.M
	if aW != 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aY = Fn1807(m, aX, d, d)
	a = m.M
	if aY == 0 {
		q = d
		goto f
	}
y:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	Fn2144(m, d)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = aZ
f:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	S = 16898121
	T = 16
	U = e + T
	A = 0
	a0 = m.G0
	b = a0 - T
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	r = Fn4648(m, S, A)
	a = m.M
	if r < A {
		c = A
		goto g
	}
	if r != 0 {
		goto z
	}
	c = 20198636
g:
	m.G0 = b + 16
	V = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto A
	}
	if V == 0 {
		goto m
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[60]))
	if a5 == a4 {
		goto m
	}
	B = 0
	s = 20453936
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	W = a6 + B
	t = *(*int32)(unsafe.Add(a, uint32(W)))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Y
	if Y != 0 {
		goto h
	}
	Fn2144(m, t)
	a = m.M
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s+-28)))
	m.T0[a8].(func(*base.Module, int32, int32))(m, a7, 0)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a9 != 0 {
		B = B + 4
		s = s + 32
		goto B
	}
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Z == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z+132))) = 2863
a:
	m.G0 = e + 32
	return
w:
	aV = Fn12685(m, l1)
	a = m.M
	O = Fn3123(m, l1, aV, 16798100)
	a = m.M
	if O != 0 {
		d = O
		goto x
	}
	q = 0
	goto f
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	if r == 1 {
		a2 = Fn4649(m, b+8, b+4)
		a = m.M
		c = a2
		goto g
	}
	a3 = Fn4650(m, b+8, b+4, 0, r)
	a = m.M
	c = a3
	goto g
A:
	g = *(*int32)(unsafe.Add(a, uint32(V+84)))
	if g != 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 1
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
D:
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn860(m, bb, g, c, ba)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto n
	}
	Fn2144(m, g)
	a = m.M
n:
	if l != 0 {
		goto b
	}
	af = 763
	bc = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = Fn4110(m, C)
	a = m.M
	f = Fn1776(m)
	a = m.M
	if f == bc {
		goto c
	}
	n = Fn925(m, 16961100, 16781975, af)
	a = m.M
	if n != 0 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	Fn4131(m, ag)
	a = m.M
F:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+520)))
	switch be {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto o
	}
	Fn2144(m, c)
	a = m.M
o:
	if l != 0 {
		goto K
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bf == 0 {
		goto p
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[60]))
	if bh == bg {
		goto p
	}
	D = 0
	u = 20453936
L:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	ar = bi + D
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	if v == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto i
	}
	Fn2144(m, v)
	a = m.M
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(u+-28)))
	m.T0[bk].(func(*base.Module, int32, int32))(m, bj, 0)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if bl != 0 {
		D = D + 4
		u = u + 32
		goto L
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if au == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(au+132))) = 2863
M:
	goto a
E:
	h = Fn1402(m, C, n, f, 0)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto q
	}
	Fn2144(m, f)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto r
	}
	Fn2144(m, n)
	a = m.M
r:
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+20))) = af
	Fn4100(m, C, ag)
	a = m.M
	bd = Fn5136(m, h)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto s
	}
	Fn2144(m, h)
	a = m.M
s:
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 36
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(i+520))) = 2
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(i+304))) = 44
	goto b
K:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto t
	}
	Fn2144(m, l)
	a = m.M
t:
	ax = 0
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, uint32(bm+88)))
	if ay == ax {
		az = ax
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	az = bn
N:
	if az == 0 {
		goto a
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = bp + 88
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bo
	*(*int32)(unsafe.Add(a, uint32(e))) = 16781975
	bq = m.G0
	j = bq - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	aB = j + 12
	Fn2994(m, aB)
	a = m.M
	br = Fn3065(m, aB, 16911619, e)
	a = m.M
	if -1 < br {
		goto O
	}
	Fn2998(m, j+12)
	a = m.M
	k = 0
P:
	m.G0 = j + 48
	if k == 0 {
		goto Q
	}
	bt = m.G0
	w = bt - 16
	m.G0 = w
	aC = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aC+87))))
	if bu&64 != 0 {
		goto R
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[6]))
	bx = Fn4103(m, bw, 17046154, w)
	a = m.M
	o = -1
d:
	m.G0 = w + 16
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto u
	}
	Fn2144(m, k)
	a = m.M
u:
	if -1 < o {
		goto e
	}
Q:
	aH = 0
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = by + 88
	y = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	if y == aH {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto e
	}
	Fn2144(m, y)
	a = m.M
e:
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = bA + 88
	z = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = E
	if z == bz {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto j
	}
	Fn2144(m, z)
	a = m.M
j:
	goto a
O:
	bs = Fn3011(m, j+12)
	a = m.M
	k = bs
	goto P
R:
	x = Fn1146(m, E, k)
	a = m.M
	if x == 0 {
		o = -1
		goto d
	}
	F = 0
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		o = F
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		o = F
		goto d
	}
	Fn2144(m, x)
	a = m.M
	o = F
	goto d
}
func Fn6352(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, z, e, j, A, ae, b, d, af, ag, ah, k, ai, aj, ak, l int32
	var B, al, am, an, n, ao, ap, aq, o, p, C, q, ar, D, as, r int32
	var E, F, G, H, I, s, f, J, t, K, L, N, O, P, u, g int32
	var Q, v, R, S, T, U, V, w, h, W, x, X, Y, Z, aa, ab int32
	var y, i, ac, c int32
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(ad+84)))
	if z&268435456 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if j&32 == 0 {
		goto m
	}
	if j&64 != 0 {
		goto n
	}
	A = 28
o:
	b = l0 + A
p:
	d = int32(uint32(j)>>2) & 7
	if e < 3 {
		goto q
	}
	switch d + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ah
h:
	if k != 123 {
		goto f
	}
	switch d + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = ak
i:
	B = 1
	if l == 125 {
		c = B
		goto a
	}
	switch d + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n = an
j:
	if n != 42 {
		goto f
	}
	switch d + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+8)))
	o = aq
k:
	if o == 125 {
		c = B
		goto a
	}
f:
	switch d + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	v = b
	R = e
	S = 1
B:
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	switch U + -123 {
	case 0:
		h = T
		goto b
	default:
	case 2:
		goto C
	}
	if S == 0 {
		h = T
		goto b
	}
	V = U + -42
	if 50 <= uint32(V) {
		h = 1
		goto b
	}
	w = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(V))%64)))&w != 0 {
		c = w
		goto a
	}
	h = w
b:
	W = R + -1
	if W != 0 {
		v = v + 4
		R = W
		S = h
		goto B
	}
	c = 0
a:
	return c
l:
	p = 1
	if z&134217728 == 0 {
		c = p
		goto a
	}
	C = l0 + 16
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q < 3 {
		goto D
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ar != 123 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	if D == 125 {
		c = p
		goto a
	}
	if D != 42 {
		goto g
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	if as == 125 {
		c = p
		goto a
	}
g:
	r = C
	E = 1
	F = q
E:
	G = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch H + -123 {
	case 0:
		f = G
		goto c
	default:
	case 2:
		goto F
	}
	if E == 0 {
		f = G
		goto c
	}
	I = H + -42
	if 50 <= uint32(I&255) {
		f = 1
		goto c
	}
	s = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(I)&255)%64)))&s != 0 {
		c = s
		goto a
	}
	f = s
c:
	J = F + -1
	if J != 0 {
		r = r + 1
		E = f
		F = J
		goto E
	}
	c = 0
	goto a
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = ae
	goto p
n:
	A = 20
	goto o
q:
	if 1 <= e {
		goto f
	}
	return 0
s:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	k = ag
	goto h
r:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = af
	goto h
u:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	l = aj
	goto i
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	l = ai
	goto i
w:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	n = am
	goto j
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	n = al
	goto j
y:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	o = ap
	goto k
x:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	o = ao
	goto k
D:
	if 1 <= q {
		goto g
	}
	return 0
F:
	f = 1
	goto c
A:
	x = b
	X = e
	Y = 1
G:
	Z = 0
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	switch aa + -123 {
	case 0:
		i = Z
		goto d
	default:
	case 2:
		goto H
	}
	if Y == 0 {
		i = Z
		goto d
	}
	ab = aa + -42
	if 50 <= uint32(ab&65535) {
		i = 1
		goto d
	}
	y = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(ab)&65535)%64)))&y != 0 {
		c = y
		goto a
	}
	i = y
d:
	ac = X + -1
	if ac != 0 {
		x = x + 2
		X = ac
		Y = i
		goto G
	}
	c = 0
	goto a
z:
	t = b
	K = e
	L = d
I:
	N = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch O + -123 {
	case 0:
		g = N
		goto e
	default:
	case 2:
		goto J
	}
	if L == 0 {
		g = N
		goto e
	}
	P = O + -42
	if 50 <= uint32(P&255) {
		g = 1
		goto e
	}
	u = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(562949957615665))>>(uint(base.I64_extend_i32_u(P)&255)%64)))&u != 0 {
		c = u
		goto a
	}
	g = u
e:
	Q = K + -1
	if Q != 0 {
		t = t + 1
		K = Q
		L = g
		goto I
	}
	c = 0
	goto a
J:
	g = 1
	goto e
C:
	h = 1
	goto b
H:
	i = 1
	goto d
}
func Fn6462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, Y, b, Z, aa, q, C, r, D, ab, E, ac, f, F, ad, s int32
	var t, d, h, G, i, j, H, k, I, ae, J, g, af, u, v, e int32
	var l, K, n, o, L, p, N, ag, O, P, Q, ah, R, w, S, x int32
	var T, ai, y, aj, z, U, A, V, ak, W, B, c int32
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch X + 1 {
	case 0:
		goto k
	default:
		c = 65535
	case 2:
		goto l
	case 3:
		goto m
	}
a:
	return c & 65535
f:
	return B & 65535
c:
	P = 36
	Q = *(*int32)(unsafe.Add(a, uint32(l0+P)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q+P)))
	R = int32(uint32(b)>>8) << 3
	w = ah + R
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	if S == 0 {
		goto d
	}
	x = b & 255
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if uint32(x) < uint32(T) {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(w+5))))
	if uint32(ai) < uint32(x) {
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(S+(x-T)<<1))))
	switch y + -65534 {
	case 0:
		c = y
		goto a
	case 1:
		goto d
	default:
		B = y
		goto f
	}
n:
	switch b + -39708 {
	case 0:
		c = 65535
		goto a
	case 1:
		B = 64827
		goto f
	default:
		goto c
	}
b:
	c = 65535
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = af << 16
	v = 0
	e = 23
	l = 46
o:
	K = *(*int32)(unsafe.Add(a, uint32(g+e<<3)))
	if uint32(K) <= uint32(u) {
		goto p
	}
	if base.B2i32(l == e) == 0 {
		n = v
		o = e
		goto i
	}
	p = l
g:
	N = g + p<<3
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if u != ag {
		goto b
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N+4))))
	if O != 65533 {
		c = O
		goto a
	}
	goto b
m:
	ac = 0
	f = *(*int32)(unsafe.Add(a, _consts[61]))
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if uint32(F+-65536) < 4294901761 {
		g = f
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = ad<<16 | F
	t = ac
	d = 23
	h = 46
q:
	G = *(*int32)(unsafe.Add(a, uint32(f+d<<3)))
	if uint32(G) <= uint32(s) {
		goto r
	}
	if base.B2i32(h == d) == 0 {
		i = t
		j = d
		goto j
	}
	k = h
h:
	I = f + k<<3
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if s != ae {
		g = f
		goto e
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I+4))))
	if J != 65533 {
		c = J
		goto a
	}
	g = f
	goto e
l:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < 65536 {
		goto s
	}
	if b&-65536 != 131072 {
		goto b
	}
	if l3 != 2000 {
		goto t
	}
	if b == 134047 {
		c = 65535
		goto a
	}
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	q = aa + int32(uint32(b)>>5)&2040
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C == 0 {
		goto b
	}
	r = b & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	if uint32(r) < uint32(D) {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	if uint32(ab) < uint32(r) {
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C+(r-D)<<1))))
	if E == 65535 {
		goto b
	}
	c = E
	goto a
k:
	Y = *(*int32)(unsafe.Add(a, _consts[61]))
	g = Y
	goto e
s:
	if l3 != 2000 {
		goto c
	}
	if 24182 < b {
		goto u
	}
	if 22098 < b {
		goto v
	}
	if b == 20465 {
		c = 65535
		goto a
	}
	if b == 21085 {
		c = 65535
		goto a
	}
	if b != 21534 {
		goto c
	}
	c = 65535
	goto a
u:
	if 39707 < b {
		goto n
	}
	if b == 24183 {
		c = 65535
		goto a
	}
	if b == 30246 {
		c = 65535
		goto a
	}
	if b == 32363 {
		c = 65535
		goto a
	}
	goto c
v:
	if b == 22099 {
		c = 65535
		goto a
	}
	if b == 23032 {
		c = 65535
		goto a
	}
	if b != 23643 {
		goto c
	}
	c = 65535
	goto a
w:
	k = H
	goto h
j:
	H = (j + i) >> 1
	if i != j {
		t = i
		d = H
		h = j
		goto q
	}
	goto w
r:
	if t == d {
		k = d
		goto h
	}
	if uint32(s) <= uint32(G) {
		k = d
		goto h
	}
	i = d
	j = h
	goto j
x:
	p = L
	goto g
i:
	L = (o + n) >> 1
	if n != o {
		v = n
		e = L
		l = o
		goto o
	}
	goto x
p:
	if v == e {
		p = e
		goto g
	}
	if uint32(u) <= uint32(K) {
		p = e
		goto g
	}
	n = e
	o = l
	goto i
d:
	aj = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	z = aj + R
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if U == 0 {
		c = 65535
		goto a
	}
	A = b & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z+4))))
	if uint32(A) < uint32(V) {
		c = 65535
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(z+5))))
	if uint32(ak) < uint32(A) {
		c = 65535
		goto a
	}
	W = int32(*(*int16)(unsafe.Add(a, uint32(U+(A-V)<<1))))
	if W < 0 {
		c = 65535
		goto a
	}
	B = W
	goto f
}
func Fn6642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aZ, b, f, a0, q, F, G, r, U, l, s, H, V, W, a1, t int32
	var a2, a3, a4, u, X, a5, Y, a6, Z, aa, ab, ac, I, J, ad, a7 int32
	var v, a8, a9, ba, w, ae, bb, af, bc, ag, ah, K, ai, aj, bd, x int32
	var be, bf, bg, y, ak, bh, al, bi, am, an, ao, ap, bj, g, n, z int32
	var h, A, aq, bk, B, bl, L, bm, ar, as, N, at, au, bn, O, bo int32
	var av, bp, bq, br, bs, P, aw, ax, bt, ay, Q, bu, bv, bw, C, o int32
	var bx, by, az, bz, aA, bA, aB, bB, aC, bC, i, bD, aD, aE, aF, aG int32
	var R, aH, bE, S, aI, aJ, bF, bG, T, aK, bH, bI, p, aL, bJ, j int32
	var aM, D, bK, aN, d, aO, aP, bL, k, aQ, E, bM, aR, e, aS, bN int32
	var bO, aT, c int32
	var aU, aV, aW, aX, aY int64
	_, _, _, _ = bs, bG, bI, bO
	aZ = m.G0
	b = aZ - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	F = l1 + 16
	G = a0 + f
h:
	r = 0
	U = Fn4244(m, F, f, l2, r, 20463816, r, 4, r, r, b+48)
	a = m.M
	if U != 0 {
		l = U
		s = G
		goto i
	}
	c = -1
a:
	m.G0 = b + 80
	return c
i:
	H = -1
	V = 0
	if s == V {
		g = H
		n = H
		z = H
		h = V
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if W != 0 {
		goto r
	}
	I = s
	J = -1
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ad != 0 {
		goto t
	}
	K = -1
	ai = I
u:
	aj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aj != 0 {
		goto v
	}
	ap = -1
w:
	bj = *(*int32)(unsafe.Add(a, uint32(l+12)))
	g = K
	n = J
	z = ap
	h = bj
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aq = 20462928
	bk = m.G0
	B = bk - 16
	m.G0 = B
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(A+85))))
	if bl&2 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(A+448)))
	if L == 0 {
		goto x
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L+44)))
	if bm == aq {
		P = L
		goto k
	}
x:
	ar = *(*int32)(unsafe.Add(a, uint32(A+172)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if as < 2 {
		goto j
	}
	N = ar + 20
	at = as + -1
y:
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(au+85))))
	if bn&2 == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(au+448)))
	if O == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O+44)))
	if bo == aq {
		P = O
		goto k
	}
l:
	av = at + -1
	if av != 0 {
		N = N + 4
		at = av
		goto y
	}
j:
	bp = *(*int32)(unsafe.Add(a, uint32(A+12)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[6]))
	bs = Fn4103(m, br, 16923199, B)
	a = m.M
	P = bq
k:
	m.G0 = B + 16
	aw = *(*int32)(unsafe.Add(a, uint32(P+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	ax = b + 32
	bt = m.G0
	ay = 16
	Q = bt - ay
	m.G0 = Q
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	bv = Fn5018(m, bu, 16963657, 16897950, ax)
	a = m.M
	m.G0 = Q + ay
	if 0 <= bv {
		goto z
	}
	c = -1
	goto a
q:
	q = l1 + 16
	if q == 0 {
		F = q
		G = f
		goto h
	}
	if 5 <= uint32(f) {
		F = q
		G = f
		goto h
	}
	l = q
	s = f
	goto i
r:
	a1 = m.G0
	t = a1 - 16
	m.G0 = t
	a2 = Fn1653(m, W, t+12)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if a3 == 0 {
		u = a2
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, a4, 16791302)
	a = m.M
	u = -1
A:
	m.G0 = t + 16
	if u != -1 {
		goto B
	}
	X = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = *(*int32)(unsafe.Add(a, uint32(a5+88)))
	if Y == X {
		Z = X
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = a6
C:
	if Z != 0 {
		c = -1
		goto a
	}
B:
	aa = -1
	ab = 0
	ac = s + aa
	if ac == ab {
		g = -1
		n = u
		z = aa
		h = ab
		goto d
	}
	I = ac
	J = u
	goto s
m:
	g = an
	n = J
	z = ao
	h = 0
	goto d
t:
	a7 = m.G0
	v = a7 - 16
	m.G0 = v
	a8 = Fn1653(m, ad, v+12)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if a9 == 0 {
		w = a8
		goto D
	}
	ba = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, ba, 16791302)
	a = m.M
	w = -1
D:
	m.G0 = v + 16
	if w != -1 {
		goto E
	}
	ae = 0
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*int32)(unsafe.Add(a, uint32(bb+88)))
	if af == ae {
		ag = ae
		goto F
	}
	bc = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = bc
F:
	if ag != 0 {
		c = -1
		goto a
	}
E:
	ah = I + -1
	if ah == 0 {
		an = w
		ao = -1
		goto m
	}
	K = w
	ai = ah
	goto u
v:
	bd = m.G0
	x = bd - 16
	m.G0 = x
	be = Fn1653(m, aj, x+12)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bf == 0 {
		y = be
		goto G
	}
	bg = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bg, 16791302)
	a = m.M
	y = -1
G:
	m.G0 = x + 16
	if y != -1 {
		goto H
	}
	ak = 0
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(bh+88)))
	if al == ak {
		am = ak
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(al+4)))
	am = bi
I:
	if am != 0 {
		c = -1
		goto a
	}
H:
	if 2 <= uint32(ai) {
		ap = y
		goto w
	}
	an = K
	ao = y
	goto m
z:
	if h == 0 {
		goto n
	}
	if h == 20198636 {
		goto n
	}
	bw = m.G0
	C = bw - 16
	m.G0 = C
	o = Fn1653(m, h, C+12)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bx == 0 {
		goto J
	}
	by = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, by, 16900847)
	a = m.M
J:
	m.G0 = C + 16
	if o != -1 {
		goto K
	}
	az = 0
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = *(*int32)(unsafe.Add(a, uint32(bz+88)))
	if aA == az {
		aB = az
		goto L
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = bA
L:
	if aB == 0 {
		goto o
	}
	c = -1
	goto a
p:
	if p != 0 {
		goto M
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = aw
	c = 0
	goto a
N:
	aU = *(*int64)(unsafe.Add(a, uint32(aw+16)))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = aU
	if aU < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, p)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bJ = m.G0
	j = bJ - 32
	m.G0 = j
	switch int32(2) {
	case 0:
		d = 3
		goto b
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	default:
	case 6, 7, 8:
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
f:
	d = -1
b:
	m.G0 = j + 32
	if d == -1 {
		goto p
	}
	aO = d | 4
	if aO == d {
		goto S
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	bL = m.G0
	k = bL - 32
	m.G0 = k
	switch int32(3) {
	case 0:
		e = 4
		goto c
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
	case 6, 7, 8:
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
g:
	e = -1
c:
	m.G0 = k + 32
	if e == -1 {
		goto p
	}
S:
	if p != 0 {
		goto X
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[25])) = 58
	if T != 0 {
		goto Y
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if g != -1 {
		S = g
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	aC = b + 72
	bC = m.G0
	i = bC - 32
	m.G0 = i
	bD = Fn12346(m, o, i)
	a = m.M
	if bD == 0 {
		goto ab
	}
	aE = 8
ac:
	*(*int32)(unsafe.Add(a, _consts[25])) = aE
	aH = -1
ad:
	m.G0 = i + 32
	if aH != 0 {
		goto ae
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	S = bE
aa:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 3250
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aI
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = S & -24577
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = n
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	if S&16384 == aI {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = 0
	goto e
o:
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bB, 16860602)
	a = m.M
	c = -1
	goto a
K:
	if -1 < o {
		goto Z
	}
	goto o
ae:
	aJ = 0
	bF = *(*int32)(unsafe.Add(a, _consts[62]))
	bG = Fn4139(m, bF, aJ, aJ)
	a = m.M
	c = -1
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aD
	aF = *(*int32)(unsafe.Add(a, uint32(aC)))
	aG = 4
	if uint32(aF) < uint32(aG) {
		goto ag
	}
	R = aG
ah:
	if R == 0 {
		goto ai
	}
	base.MemoryCopy(m, b+76, i+28, R)
ai:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 4
	aH = 0
	goto ad
ab:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 254 <= uint32((aD+-7)&255) {
		goto af
	}
	aE = 57
	goto ac
ag:
	R = aF
	goto ah
aj:
	aK = 0
	bH = *(*int32)(unsafe.Add(a, _consts[62]))
	bI = Fn4139(m, bH, aK, aK)
	a = m.M
	c = -1
	goto a
Y:
	Fn4781(m, T)
	a = m.M
	goto aj
R:
	*(*int32)(unsafe.Add(a, _consts[25])) = 58
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 20
	bK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aN = Fn12347(m, aL, bK&4095)
	a = m.M
	if aN != 0 {
		goto ak
	}
	d = 0
	goto b
P:
	aM = Fn12346(m, aL, j+8)
	a = m.M
	if aM == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aM
	goto f
O:
	d = 0
	goto b
al:
	aV = *(*int64)(unsafe.Add(a, uint32(j)+16))
	aW = aV & 64
	D = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	if aV&16386 == 0 {
		goto am
	}
	if aW == 0 {
		goto an
	}
	d = D | 335544320
	goto b
am:
	if aW == 0 {
		goto ao
	}
	d = D | 268435456
	goto b
an:
	d = D | 67108864
	goto b
ao:
	d = D | 134217728
	goto b
ak:
	*(*int32)(unsafe.Add(a, _consts[25])) = aN
	goto f
W:
	*(*int32)(unsafe.Add(a, _consts[25])) = 58
	goto g
V:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b + 4
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = Fn12347(m, aP, bM&4095)
	a = m.M
	if aR != 0 {
		goto ap
	}
	e = 0
	goto c
U:
	aQ = Fn12346(m, aP, k+8)
	a = m.M
	if aQ == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aQ
	goto g
T:
	e = 0
	goto c
aq:
	aX = *(*int64)(unsafe.Add(a, uint32(k)+16))
	aY = aX & 64
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k)+10)))
	if aX&16386 == 0 {
		goto ar
	}
	if aY == 0 {
		goto as
	}
	e = E | 335544320
	goto c
ar:
	if aY == 0 {
		goto at
	}
	e = E | 268435456
	goto c
as:
	e = E | 67108864
	goto c
at:
	e = E | 134217728
	goto c
ap:
	*(*int32)(unsafe.Add(a, _consts[25])) = aR
	goto g
X:
	Fn4781(m, p)
	a = m.M
	goto e
au:
	aS = 0
	bN = *(*int32)(unsafe.Add(a, _consts[62]))
	bO = Fn4139(m, bN, aS, aS)
	a = m.M
	Fn12440(m)
	a = m.M
	aT = Fn12344(m, o)
	a = m.M
	if aT != 0 {
		goto av
	}
aw:
	c = -1
	goto a
M:
	Fn4781(m, p)
	a = m.M
	goto au
av:
	*(*int32)(unsafe.Add(a, _consts[25])) = aT
	goto aw
}
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, d, ax, A, e, O, k, l, n, P, f, Q, B, R, S, C int32
	var T, U, o, V, W, D, E, ay, c, az, aA, aB, p, aC, X, Y int32
	var Z, aa, aD, F, G, ab, aE, q, ac, ad, aF, ae, r, af, ag, H int32
	var aG, ah, aH, ai, g, h, i, j, aj, ak, s, al, aI, aJ, t, am int32
	var an, aK, u, aL, ao, ap, aM, aN, aO, I, aq, aP, v, aQ, J, ar int32
	var aR, w, aS, K, as, aT, x, aU, L, at, aV, y, aW, N, au, aX int32
	var z, av, aY, aZ, b int32
	_, _, _, _, _, _ = aK, aQ, aS, aU, aW, aZ
	aw = m.G0
	d = aw - 32
	m.G0 = d
	if l3 == 0 {
		goto p
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	A = ax + l2
f:
	e = 0
	O = Fn4244(m, l1, l2, e, l3, 20467640, e, 3, e, e, d)
	a = m.M
	if O == e {
		b = e
		goto a
	}
	k = O
	l = A
q:
	n = 100
	P = 1
	if l != 0 {
		goto r
	}
	g = P
	h = 0
	i = n
	j = 1
b:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	aj = 0
	ak = Fn6784(m, d+28)
	a = m.M
	if ak < aj {
		b = aj
		goto a
	}
	s = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	if al != 0 {
		goto s
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4116(m, aJ, 16914421)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if t == aI {
		b = s
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		b = s
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		b = s
		goto a
	}
	Fn2144(m, t)
	a = m.M
	b = s
a:
	m.G0 = d + 32
	return b
p:
	if l1 == 0 {
		A = l2
		goto f
	}
	if 4 <= uint32(l2) {
		A = l2
		goto f
	}
	k = l1
	l = l2
	goto q
r:
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == 0 {
		B = l
		goto g
	}
	Q = l + -1
	if Q != 0 {
		B = Q
		goto g
	}
	g = P
	h = f
	i = n
	j = 1
	goto b
g:
	R = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if R != 0 {
		goto t
	}
	U = B
	o = 1
u:
	V = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if V == 0 {
		E = 1
		goto v
	}
	W = 0
	D = Fn2163(m, V)
	a = m.M
	if D < W {
		b = W
		goto a
	}
	if U == 1 {
		g = D
		h = f
		i = n
		j = o
		goto b
	}
	E = D
v:
	ay = *(*int32)(unsafe.Add(a, uint32(k+12)))
	c = Fn507(m, ay)
	a = m.M
	if c == 0 {
		goto w
	}
	if c != 0 {
		goto x
	}
	Fn4147(m, 16960771, 714)
	a = m.M
h:
	ae = -1
y:
	r = ae
i:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto j
	}
	Fn2144(m, c)
	a = m.M
j:
	if r != -1 {
		g = E
		h = f
		i = r
		j = o
		goto b
	}
w:
	H = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(aG+88)))
	if ah == H {
		ai = H
		goto z
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	ai = aH
z:
	if ai != 0 {
		b = H
		goto a
	}
	g = E
	h = f
	i = -1
	j = o
	goto b
t:
	S = 0
	C = Fn2163(m, R)
	a = m.M
	if C < S {
		b = S
		goto a
	}
	T = B + -1
	if T != 0 {
		U = T
		o = C
		goto u
	}
	g = 1
	h = f
	i = n
	j = C
	goto b
x:
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&1 == 0 {
		aB = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aB, 16951298)
		a = m.M
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(p)) {
		aC = *(*int32)(unsafe.Add(a, uint32(c+12)))
		r = aC * (1 - p&3)
		goto i
	}
	X = 3
	Y = int32(uint32(p) >> (uint(X) % 32))
	Z = p & X
	aa = Y<<2 + c
	aD = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	F = aD
	G = aa + 4
	ab = Y + -1
A:
	if 3 < uint32(F) {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	q = aE | F<<30
	ac = ab + -1
	if 0 < ac {
		F = q
		G = G + -4
		ab = ac
		goto A
	}
	if q < 0 {
		goto B
	}
	r = q * (1 - Z)
	goto i
d:
	aF = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, aF, 16803312)
	a = m.M
	goto h
B:
	if uint32(Z) < 2 {
		goto d
	}
	ad = -2147483648
	if q == ad {
		ae = ad
		goto y
	}
	goto d
s:
	aK = 5588
	u = *(*int32)(unsafe.Add(a, _consts[63]))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, _consts[63])) = aL
	if u == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto e
	}
	Fn2144(m, u)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, _consts[64])) = j
	*(*int32)(unsafe.Add(a, _consts[65])) = ak
	aM = *(*int32)(unsafe.Add(a, uint32(al+8)))
	*(*int32)(unsafe.Add(a, _consts[66])) = i
	*(*int32)(unsafe.Add(a, _consts[67])) = g
	*(*int32)(unsafe.Add(a, _consts[68])) = aM
	aN = *(*int32)(unsafe.Add(a, _consts[69]))
	if aN != 0 {
		b = 20198636
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = 1
	aO = 0
	I = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(I) < 65 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	v = 1914
k:
	*(*int32)(unsafe.Add(a, _consts[71])) = v
	if v == 1914 {
		goto c
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = 1
	J = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(J) < 65 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	w = 1914
l:
	*(*int32)(unsafe.Add(a, _consts[74])) = w
	if w == 1914 {
		goto c
	}
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	K = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(K) < 65 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	x = 1914
m:
	*(*int32)(unsafe.Add(a, _consts[77])) = x
	if x == 1914 {
		goto c
	}
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(L) < 65 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	y = 1914
n:
	*(*int32)(unsafe.Add(a, _consts[80])) = y
	if y == 1914 {
		goto c
	}
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	N = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(N) < 65 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	z = 1914
o:
	*(*int32)(unsafe.Add(a, _consts[83])) = z
	if z == 1914 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
	b = 20198636
	goto a
C:
	switch I + -9 {
	case 0, 10:
		goto H
	default:
	}
	aq = I << 2
	aP = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85]))) = 3383
	v = aP
	goto k
H:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	v = 1914
	goto k
c:
	av = 0
	aY = *(*int32)(unsafe.Add(a, _consts[56]))
	aZ = Fn4139(m, aY, av, av)
	a = m.M
	b = aO
	goto a
D:
	switch J + -9 {
	case 0, 10:
		goto I
	default:
	}
	ar = J << 2
	aR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[85]))) = 3383
	w = aR
	goto l
I:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	w = 1914
	goto l
E:
	switch K + -9 {
	case 0, 10:
		goto J
	default:
	}
	as = K << 2
	aT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[85]))) = 3383
	x = aT
	goto m
J:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	x = 1914
	goto m
F:
	switch L + -9 {
	case 0, 10:
		goto K
	default:
	}
	at = L << 2
	aV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[85]))) = 3383
	y = aV
	goto n
K:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	y = 1914
	goto n
G:
	switch N + -9 {
	case 0, 10:
		goto L
	default:
	}
	au = N << 2
	aX = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[85]))) = 3383
	z = aX
	goto o
L:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	z = 1914
	goto o
}
func Fn6830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, am, b, an, D, ao, ap, aq, j, E, k, w, ar, as, at, au int32
	var F, G, H, av, l, aw, I, ax, J, ay, az, aA, K, L, N, aB int32
	var aC, p, aD, aE, aF, aG, n, aH, O, P, Q, aI, aJ, aK, aL, o int32
	var aM, e, q, x, R, r, y, aN, aO, S, z, aP, aQ, A, aR, aS int32
	var aT, T, aU, B, U, V, aV, aW, W, X, aX, aY, aZ, c, a0, h int32
	var a1, a2, a3, f, a4, a5, a6, g, Y, Z, i, aa, ab, a7, ac, ad int32
	var d, a8, s, ae, af, t, ag, ah, a9, u, ai, aj, v, ak, al int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int64
	_, _ = ao, aB
	C = 0
	am = m.G0
	b = am - 176
	m.G0 = b
	if l3 == C {
		D = C
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	D = an
n:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	ba = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ba
	bb = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bc
	bd = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	aq = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bh = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -2
	if l3 != 0 {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	if l2&-2 == 2 {
		k = l1
		goto o
	}
i:
	j = 0
	E = Fn4244(m, l1, l2, j, l3, 20470288, 2, 3, j, j, b+160)
	a = m.M
	if E == j {
		d = j
		goto a
	}
	k = E
o:
	w = 0
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	as = Fn6812(m, ar, b+96)
	a = m.M
	if as == w {
		d = w
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(k+4)))
	au = Fn6812(m, at, b+32)
	a = m.M
	if au == 0 {
		d = w
		goto a
	}
	F = D + l2
	if F == 2 {
		e = -2
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if G == 0 {
		goto p
	}
	H = 0
	av = Fn2163(m, G)
	a = m.M
	if av < H {
		d = H
		goto a
	}
	if F == 3 {
		e = -2
		goto c
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if l == 20198636 {
		e = -2
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l+4)))
	I = *(*int32)(unsafe.Add(a, uint32(aw+48)))
	if I != 0 {
		goto q
	}
	J = 0
r:
	if J != 0 {
		goto s
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = *(*int32)(unsafe.Add(a, uint32(l+4)))
	K = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	L = Fn12692(m, K, 46)
	a = m.M
	if L != 0 {
		goto t
	}
	N = K
u:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	aB = Fn4103(m, az, 16850624, b+16)
	a = m.M
	d = ay
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2365(m, a8)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	Fn2144(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if t == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto f
	}
	Fn2144(m, t)
	a = m.M
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2365(m, a9)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto g
	}
	Fn2144(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto h
	}
	Fn2144(m, v)
	a = m.M
h:
	m.G0 = b + 176
	return d
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	if e == -2 {
		goto v
	}
	R = e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aN = 0
	aO = m.G0
	S = 16
	z = aO - S
	m.G0 = z
	aP = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = b
	aQ = Fn5018(m, aP, 16895809, 16898117, b)
	a = m.M
	m.G0 = z + S
	if aQ < 0 {
		d = aN
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, A)
	a = m.M
	if e == -2 {
		goto x
	}
	if e == -2 {
		goto y
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aR != 47 {
		goto z
	}
y:
	aS = Fn12430(m, y, r)
	a = m.M
	T = aS
A:
	X = T
B:
	if A != 0 {
		goto C
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aC = m.G0
	p = aC - 16
	m.G0 = p
	aD = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aD != 20150792 {
		goto D
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[102]))
	aG = Fn3418(m, aF, 16860708, 1)
	a = m.M
	if aG != 0 {
		o = aE
		goto d
	}
D:
	n = Fn507(m, l)
	a = m.M
	if n != 0 {
		goto E
	}
	o = 0
d:
	m.G0 = p + 16
	if o == 0 {
		d = 0
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = aM
	goto c
q:
	ax = *(*int32)(unsafe.Add(a, uint32(I+132)))
	J = base.B2i32(ax != 0)
	goto r
t:
	N = L + 1
	goto u
E:
	aH = Fn1653(m, n, p+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto j
	}
	Fn2144(m, n)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if !(Q < 1) {
		aI = 0
		aJ = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4116(m, aJ, 16890969)
		a = m.M
		o = aI
		goto d
	}
	if !(-1 < Q) {
		aK = 0
		aL = *(*int32)(unsafe.Add(a, _consts[13]))
		Fn4116(m, aL, 16891150)
		a = m.M
		o = aK
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = aH
	o = 1
	goto d
v:
	R = -1
	goto w
x:
	aU = m.G0
	B = aU - 16
	m.G0 = B
	U = Fn12405(m, r, B+12, 20539868, 20539872, 1)
	a = m.M
	V = -1
	if U != V {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 44
	W = V
G:
	m.G0 = B + 16
	X = W
	goto B
z:
	aT = Fn12382(m, y, e, r)
	a = m.M
	T = aT
	goto A
F:
	aV = *(*int32)(unsafe.Add(a, _consts[103]))
	aW = Fn12382(m, y, U, aV)
	a = m.M
	W = aW
	goto G
H:
	if X != 0 {
		goto I
	}
	d = 20198636
	goto a
C:
	Fn4781(m, A)
	a = m.M
	goto H
I:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[62]))
	aZ = m.G0
	c = aZ - 64
	m.G0 = c
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	if h == aX {
		goto J
	}
	if h != 27 {
		goto K
	}
	a1 = Fn6923(m)
	a = m.M
	if a1 != 0 {
		goto b
	}
K:
	a2 = Fn5259(m, h)
	a = m.M
	f = a2
L:
	if f == 0 {
		goto b
	}
	if q == 0 {
		goto M
	}
	if x == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	a4 = Fn4647(m, 17037596, c+32)
	a = m.M
	g = a4
k:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if g == 0 {
		goto b
	}
	i = Fn861(m, aY, g, 0)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto m
	}
	Fn2144(m, g)
	a = m.M
m:
	if i == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Fn4107(m, a0, a7, i)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
b:
	m.G0 = c + 64
	d = 0
	goto a
J:
	a3 = Fn3052(m, 16864160)
	a = m.M
	f = a3
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	a6 = Fn4647(m, 17037604, c)
	a = m.M
	g = a6
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	a5 = Fn4647(m, 17037609, c+16)
	a = m.M
	g = a5
	goto k
}
func Fn7096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, be, am, bf, bg, n, bh, bi, bj, bk, bl, u, y, B, H int32
	var Z, q, z, an, o, ao, ap, s, aa, aq, bm, I, bn, bo, bp, J int32
	var ar, bq, as, br, at, au, ab, p, av, bs, K, bt, bu, bv, L, aw int32
	var bw, ax, bx, ay, az, ac, r, aA, by, N, bz, bA, bB, O, aB, bC int32
	var aC, bD, aD, aE, ad, t, aF, bE, P, bF, bG, bH, Q, aG, bI, aH int32
	var bJ, aI, aJ, ae, v, aK, bK, R, bL, bM, bN, S, aL, bO, aM, bP int32
	var aN, aO, af, A, aP, bQ, T, bR, bS, bT, U, aQ, bU, aR, bV, aS int32
	var aT, ag, C, aU, bW, V, bX, bY, bZ, W, aV, b0, aW, b1, aX, aY int32
	var aZ, X, ah, ai, b2, b3, Y, b4, b5, b6, aj, a0, b7, a1, b8, a2 int32
	var d, e, f, g, h, c, i, j, k, a3, b9, a4, ca, ak, D, a5 int32
	var E, F, cb, a6, a7, a8, al, cc, w, x, a9, ba, bb, bc, G, l int32
	bd = m.G0
	b = bd - 80
	m.G0 = b
	if l3 != 0 {
		goto w
	}
	am = 0
x:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if bf != 0 {
		goto y
	}
	n = 20198636
z:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	if l1 == 0 {
		goto e
	}
	if 8 < uint32(l2) {
		goto e
	}
	if l3 == 0 {
		o = l1
		goto A
	}
e:
	z = 0
	an = Fn4244(m, l1, l2, z, l3, 20478492, z, 8, z, z, b+32)
	a = m.M
	if an == z {
		l = z
		goto b
	}
	o = an
A:
	ao = 8
	ap = bj<<(uint(ao)%32) | bk
	s = bi<<(uint(ao)%32) | bh<<16 | bl
	aa = am + l2
	if aa == 0 {
		d = ap
		e = s
		f = Z
		g = H
		h = B
		c = q
		i = n
		j = u
		k = y
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if aq == 0 {
		ab = aa
		p = ap
		goto f
	}
	bm = m.G0
	I = bm - 16
	m.G0 = I
	bn = Fn1653(m, aq, I+12)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if bo == 0 {
		J = bn
		goto B
	}
	bp = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bp, 16791302)
	a = m.M
	J = -1
B:
	m.G0 = I + 16
	if J != -1 {
		goto g
	}
	ar = 0
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	as = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if as == ar {
		at = ar
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(as+4)))
	at = br
C:
	if at == 0 {
		goto g
	}
	l = 0
b:
	m.G0 = b + 80
	return l
w:
	be = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	am = be
	goto x
y:
	bg = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	n = bg
	goto z
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if a3 != 20477916 {
		goto D
	}
	b9 = Fn6954(m, d, f, g, h, k, j, e, i, c, 20477916)
	a = m.M
	l = b9
	goto b
f:
	av = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if av == 0 {
		ac = ab
		r = Z
		goto h
	}
	bs = m.G0
	K = bs - 16
	m.G0 = K
	bt = Fn1653(m, av, K+12)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if bu == 0 {
		L = bt
		goto E
	}
	bv = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bv, 16791302)
	a = m.M
	L = -1
E:
	m.G0 = K + 16
	if L != -1 {
		goto i
	}
	aw = 0
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*int32)(unsafe.Add(a, uint32(bw+88)))
	if ax == aw {
		ay = aw
		goto F
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = bx
F:
	if ay == 0 {
		goto i
	}
	l = 0
	goto b
g:
	au = aa + -1
	if au == 0 {
		d = J
		e = s
		f = Z
		g = H
		h = B
		c = q
		i = n
		j = u
		k = y
		goto a
	}
	ab = au
	p = J
	goto f
h:
	aA = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if aA == 0 {
		ad = ac
		t = H
		goto j
	}
	by = m.G0
	N = by - 16
	m.G0 = N
	bz = Fn1653(m, aA, N+12)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if bA == 0 {
		O = bz
		goto G
	}
	bB = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bB, 16791302)
	a = m.M
	O = -1
G:
	m.G0 = N + 16
	if O != -1 {
		goto k
	}
	aB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*int32)(unsafe.Add(a, uint32(bC+88)))
	if aC == aB {
		aD = aB
		goto H
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	aD = bD
H:
	if aD == 0 {
		goto k
	}
	l = 0
	goto b
i:
	az = ab + -1
	if az == 0 {
		d = p
		e = s
		f = L
		g = H
		h = B
		c = q
		i = n
		j = u
		k = y
		goto a
	}
	ac = az
	r = L
	goto h
j:
	aF = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if aF == 0 {
		ae = ad
		v = B
		goto l
	}
	bE = m.G0
	P = bE - 16
	m.G0 = P
	bF = Fn1653(m, aF, P+12)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bG == 0 {
		Q = bF
		goto I
	}
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bH, 16791302)
	a = m.M
	Q = -1
I:
	m.G0 = P + 16
	if Q != -1 {
		goto m
	}
	aG = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*int32)(unsafe.Add(a, uint32(bI+88)))
	if aH == aG {
		aI = aG
		goto J
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	aI = bJ
J:
	if aI == 0 {
		goto m
	}
	l = 0
	goto b
k:
	aE = ac + -1
	if aE == 0 {
		d = p
		e = s
		f = r
		g = O
		h = B
		c = q
		i = n
		j = u
		k = y
		goto a
	}
	ad = aE
	t = O
	goto j
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if aK == 0 {
		af = ae
		A = y
		goto n
	}
	bK = m.G0
	R = bK - 16
	m.G0 = R
	bL = Fn1653(m, aK, R+12)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if bM == 0 {
		S = bL
		goto K
	}
	bN = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bN, 16791302)
	a = m.M
	S = -1
K:
	m.G0 = R + 16
	if S != -1 {
		goto o
	}
	aL = 0
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = *(*int32)(unsafe.Add(a, uint32(bO+88)))
	if aM == aL {
		aN = aL
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	aN = bP
L:
	if aN == 0 {
		goto o
	}
	l = 0
	goto b
m:
	aJ = ad + -1
	if aJ == 0 {
		d = p
		e = s
		f = r
		g = t
		h = Q
		c = q
		i = n
		j = u
		k = y
		goto a
	}
	ae = aJ
	v = Q
	goto l
n:
	aP = *(*int32)(unsafe.Add(a, uint32(o+20)))
	if aP == 0 {
		ag = af
		C = u
		goto p
	}
	bQ = m.G0
	T = bQ - 16
	m.G0 = T
	bR = Fn1653(m, aP, T+12)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bS == 0 {
		U = bR
		goto M
	}
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bT, 16791302)
	a = m.M
	U = -1
M:
	m.G0 = T + 16
	if U != -1 {
		goto q
	}
	aQ = 0
	bU = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int32)(unsafe.Add(a, uint32(bU+88)))
	if aR == aQ {
		aS = aQ
		goto N
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	aS = bV
N:
	if aS == 0 {
		goto q
	}
	l = 0
	goto b
o:
	aO = ae + -1
	if aO == 0 {
		d = p
		e = s
		f = r
		g = t
		h = v
		c = q
		i = n
		j = u
		k = S
		goto a
	}
	af = aO
	A = S
	goto n
p:
	aU = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if aU == 0 {
		aZ = ag
		X = s
		goto r
	}
	bW = m.G0
	V = bW - 16
	m.G0 = V
	bX = Fn1653(m, aU, V+12)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bY == 0 {
		W = bX
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bZ, 16791302)
	a = m.M
	W = -1
O:
	m.G0 = V + 16
	if W != -1 {
		goto s
	}
	aV = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = *(*int32)(unsafe.Add(a, uint32(b0+88)))
	if aW == aV {
		aX = aV
		goto P
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aW+4)))
	aX = b1
P:
	if aX == 0 {
		goto s
	}
	l = 0
	goto b
q:
	aT = af + -1
	if aT == 0 {
		d = p
		e = s
		f = r
		g = t
		h = v
		c = q
		i = n
		j = U
		k = A
		goto a
	}
	ag = aT
	C = U
	goto p
r:
	ah = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if ah == 0 {
		ai = n
		goto t
	}
	if aZ != 1 {
		ai = ah
		goto t
	}
	d = p
	e = X
	f = r
	g = t
	h = v
	c = q
	i = ah
	j = C
	k = A
	goto a
s:
	aY = ag + -1
	if aY == 0 {
		d = p
		e = W
		f = r
		g = t
		h = v
		c = q
		i = n
		j = C
		k = A
		goto a
	}
	aZ = aY
	X = W
	goto r
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(o+32)))
	b3 = m.G0
	Y = b3 - 16
	m.G0 = Y
	b4 = Fn1653(m, b2, Y+12)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if b5 == 0 {
		aj = b4
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, b6, 16791302)
	a = m.M
	aj = -1
Q:
	m.G0 = Y + 16
	if aj != -1 {
		d = p
		e = X
		f = r
		g = t
		h = v
		c = aj
		i = ai
		j = C
		k = A
		goto a
	}
	a0 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*int32)(unsafe.Add(a, uint32(b7+88)))
	if a1 == a0 {
		a2 = a0
		goto R
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	a2 = b8
R:
	if a2 == 0 {
		d = p
		e = X
		f = r
		g = t
		h = v
		c = -1
		i = ai
		j = C
		k = A
		goto a
	}
	l = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = i
	*(*int32)(unsafe.Add(a, uint32(b+24))) = e
	*(*int32)(unsafe.Add(a, uint32(b+20))) = j
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(b+a4))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ca = m.G0
	ak = ca - a4
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b
	D = Fn4651(m, 16984605, b)
	a = m.M
	if D != 0 {
		goto S
	}
	G = 0
c:
	m.G0 = ak + 16
	l = G
	goto b
S:
	if c != 0 {
		goto T
	}
	al = 0
U:
	cc = Fn861(m, a3, D, al)
	a = m.M
	w = al
	x = cc
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto u
	}
	Fn2144(m, D)
	a = m.M
u:
	if w == 0 {
		G = x
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		G = x
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	if bc != 0 {
		G = x
		goto c
	}
	Fn2144(m, w)
	a = m.M
	G = x
	goto c
T:
	a5 = 0
	E = Fn1776(m)
	a = m.M
	if E == 0 {
		w = 0
		x = a5
		goto d
	}
	F = Fn1648(m, c)
	a = m.M
	if F == 0 {
		w = E
		x = a5
		goto d
	}
	cb = Fn1870(m, E, 16945246, F)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		goto v
	}
	Fn2144(m, F)
	a = m.M
v:
	a8 = 0
	if cb < a8 {
		w = E
		x = a8
		goto d
	}
	al = E
	goto U
}
func Fn7199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, C, ax, D, E, F, ay, G, s, H, az, aA, b, d, aB, I int32
	var i, t, n, J, K, aC, aD, L, N, O, aE, o, P, Q, j, R int32
	var S, f, u, T, U, aF, v, aG, w, V, W, X, Y, Z, aH, x int32
	var aa, aI, ab, aJ, p, aK, ac, y, aL, ad, ae, aM, aN, aO, af, ag int32
	var ah, aP, aQ, aR, k, h, q, ai, aj, ak, al, l, c, z, am, A int32
	var an, r, B, ao, ap, aq, ar, as, at, au, av, aw, e int32
	_, _ = ax, aD
	if l1 == 1 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 0 {
		goto n
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		e = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
	return l0
a:
	return e
n:
	if 0 < l1 {
		goto o
	}
	ax = Fn7187(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < D {
		e = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
	return l0
o:
	E = 1
	if g != E {
		goto p
	}
	F = l0 + 28
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ay + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if uint32(G) < uint32(l1) {
		goto q
	}
	s = l1
r:
	if uint32(s) < 2 {
		ad = E
		goto d
	}
	H = s + -1
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = *(*int32)(unsafe.Add(a, uint32(az+aA<<2+4)))
	d = l0 + 24
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	I = l0 + 36
	i = l0 + 16
	t = aB
	n = 0
s:
	if t != 63 {
		j = t
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		goto t
	}
	K = Fn2362(m, 264)
	a = m.M
	if K != 0 {
		o = K
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	aD = Fn1132(m, aC)
	a = m.M
u:
	O = l0 + 8
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + n
	return 0
p:
	aM = base.I32_div_u_s(int32(2147483647), l1)
	if uint32(g) <= uint32(aM) {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = Fn1132(m, aN)
	a = m.M
	return aO
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ae {
		e = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ae + 1
	return l0
q:
	s = G
	goto r
w:
	aL = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ad = aL + u
	goto d
e:
	R = H - n
	S = 63 - j
	if R < S {
		goto x
	}
	f = S
y:
	u = f + n
	if f == 0 {
		y = j
		goto g
	}
	if f&1 != 0 {
		goto z
	}
	w = j
	V = f
A:
	if f == 1 {
		y = w
		goto g
	}
	W = w
	X = V
B:
	Y = W + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		x = Y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aH
C:
	aa = x + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aI+x<<2+4))) = b
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		p = aa
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	p = aJ
D:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aK+p<<2+4))) = b
	ac = X + -2
	if ac != 0 {
		W = p
		X = ac
		goto B
	}
	y = p
g:
	if u < H {
		t = y
		n = u
		goto s
	}
	goto w
f:
	P = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(Q+260))) = o
	j = P
	goto e
t:
	L = J + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0+40+L<<2)))
	if N != 0 {
		o = N
		goto f
	}
	goto u
x:
	f = R
	goto y
z:
	T = j + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		v = T
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aF
E:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aG+v<<2+4))) = b
	w = v
	V = f + -1
	goto A
v:
	if l0 != 0 {
		goto F
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if ah == af {
		goto G
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if aP != 0 {
		l = af
		goto b
	}
G:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, ag, aR, 16920368)
	a = m.M
	c = aQ
h:
	if c == 0 {
		return 0
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if z < 0 {
		A = l1
		goto i
	}
	if g*l1 <= z {
		A = l1
		goto i
	}
	am = base.I32_div_s(g+z+-1, g)
	if am < 2 {
		goto c
	}
	A = am
i:
	an = A + -1
H:
	r = Fn7193(m, l0, c)
	a = m.M
	if r != 0 {
		goto I
	}
	B = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		e = B
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap == 0 {
		aw = B
		goto j
	}
	e = B
	goto a
b:
	c = l
	goto h
F:
	k = 0
	h = Fn1558(m, k)
	a = m.M
	if h == k {
		l = k
		goto b
	}
	q = Fn1575(m, h, l0)
	a = m.M
	if q != 0 {
		goto J
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		l = k
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		l = k
		goto b
	}
	Fn2144(m, h)
	a = m.M
	c = 0
	goto h
J:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto k
	}
	Fn2144(m, q)
	a = m.M
k:
	l = h
	goto b
j:
	Fn2144(m, c)
	a = m.M
	e = aw
	goto a
c:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = at + 1
K:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		e = l0
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		e = l0
		goto a
	}
	aw = l0
	goto j
I:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto l
	}
	Fn2144(m, r)
	a = m.M
l:
	as = an + -1
	if as != 0 {
		an = as
		goto H
	}
	goto c
	goto c
}
func Fn7219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, bl, d, x, bm, bn, Y, p, Z, aa, ab, ac, bo, ad, ae, bp int32
	var af, ag, bq, ah, br, bs, y, ai, q, aj, ak, al, am, bt, an, ao int32
	var bu, ap, aq, bv, ar, bw, bx, z, by, j, A, B, r, C, as, at int32
	var D, au, av, aw, E, k, b, ax, ay, az, aA, aB, e, bz, bA, bB int32
	var bC, bD, bE, bF, F, aC, aD, aE, aF, aG, aH, aI, s, f, G, aJ int32
	var aK, H, aL, aM, aN, bG, I, J, aO, aP, K, aQ, L, N, aR, aS int32
	var aT, bH, O, aU, aV, bI, P, aW, aX, bJ, Q, aY, aZ, bK, R, S int32
	var a0, a1, a2, a3, a4, T, a5, bL, t, U, V, h, a6, a7, a8, a9 int32
	var c, bM, u, v, bN, bO, l, bP, ba, w, bb, bc, i, bQ, bd, be int32
	var W, X, bf, n, bg, bR, bS, bT, bh, bU, bi, bj, bk, bV, bW, g int32
	_, _ = bP, bQ
	o = 0
	bl = m.G0
	d = bl - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	x = 2147483647
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	if uint32(l2+-1) < 3 {
		goto n
	}
	bm = Fn4245(m, 16785308, l2, 1, 3)
	a = m.M
	if bm == 0 {
		g = o
		goto a
	}
n:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		j = x
		goto d
	}
	Y = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1+Y)))
	Z = d + 12
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*int32)(unsafe.Add(a, uint32(p+Y)))
	if ab != 20189268 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if 15 < uint32(ac) {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bo * (ad - ac&3)
	y = ad
f:
	if y == 0 {
		g = o
		goto a
	}
	if l2 == 2 {
		j = x
		goto d
	}
	ai = 8
	q = *(*int32)(unsafe.Add(a, uint32(l1+ai)))
	aj = d + ai
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if al != 20189268 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if 15 < uint32(am) {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q+12)))
	an = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bt * (an - am&3)
	z = an
h:
	if z == 0 {
		g = o
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = by
d:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = r + C
	if A < as {
		goto o
	}
	at = A
p:
	if C < 0 {
		goto q
	}
	D = C
r:
	au = r + j
	av = 0
	if av < au {
		goto s
	}
	aw = av
t:
	if j < 0 {
		goto u
	}
	E = j
v:
	if E < r {
		goto w
	}
	k = r
x:
	if D < k {
		goto y
	}
	b = k
z:
	if b+-64 < 1 {
		s = B
		f = A
		goto A
	}
	ax = b + -65
	ay = int32(uint32(ax)>>6) + 1
	az = ay & 7
	if uint32(ax) < 448 {
		aD = B
		goto B
	}
	aA = B
	aB = ay & 134217720
C:
	e = 260
	bz = *(*int32)(unsafe.Add(a, uint32(aA+e)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+e)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+e)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+e)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+e)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+e)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+e)))
	F = *(*int32)(unsafe.Add(a, uint32(bF+e)))
	aC = aB + -8
	if aC != 0 {
		aA = F
		aB = aC
		goto C
	}
	if az == 0 {
		aI = F
		goto D
	}
	aD = F
B:
	aE = aD
	aF = 0 - az
E:
	aG = *(*int32)(unsafe.Add(a, uint32(aE+260)))
	aH = aF + 1
	if aH != 0 {
		aE = aG
		aF = aH
		goto E
	}
	aI = aG
D:
	s = aI
	f = (b+-65)&-64 + 64
A:
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b <= f {
		a3 = s
		a4 = G
		T = f
		goto F
	}
	aJ = (b - f) & 3
	if aJ != 0 {
		goto G
	}
	K = s
	aQ = f
	L = G
H:
	if 4294967292 < uint32(f-b) {
		a1 = K
		a2 = L
		goto I
	}
	N = K
	aR = b - aQ
	aS = L
J:
	aT = aS + 1
	if aT != 64 {
		O = N
		aU = aT
		goto K
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N+260)))
	O = bH
	aU = 0
K:
	aV = aU + 1
	if aV != 64 {
		P = O
		aW = aV
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(O+260)))
	P = bI
	aW = 0
L:
	aX = aW + 1
	if aX != 64 {
		Q = P
		aY = aX
		goto M
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(P+260)))
	Q = bJ
	aY = 0
M:
	aZ = aY + 1
	if aZ != 64 {
		R = Q
		S = aZ
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Q+260)))
	R = bK
	S = 0
N:
	a0 = aR + -4
	if a0 != 0 {
		N = R
		aR = a0
		aS = S
		goto J
	}
	a1 = R
	a2 = S
I:
	a3 = a1
	a4 = a2
	T = b
F:
	if T^-1+k < 0 {
		goto c
	}
	a5 = l0 + 28
	bL = *(*int32)(unsafe.Add(a, uint32(a5)))
	t = a3
	U = a4
	V = 0 - T
O:
	h = *(*int32)(unsafe.Add(a, uint32(t+U<<2+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a6 + 1
P:
	a7 = Fn2162(m, h, bn, 2)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if a7 < 1 {
		goto Q
	}
	c = 0 - V
	if 1029 < uint32(c+5) {
		goto R
	}
	n = c<<4 + 20252432
b:
	g = n
a:
	m.G0 = d + 16
	return g
e:
	ae = *(*int32)(unsafe.Add(a, uint32(ab+48)))
	if ae == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ae+132)))
	if bp == 0 {
		goto j
	}
	af = Fn505(m, p, 0)
	a = m.M
	if af != -1 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if ag == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if bq != 0 {
		ah = 0
		goto S
	}
k:
	*(*int32)(unsafe.Add(a, uint32(Z))) = af
	ah = 1
S:
	y = ah
	goto f
j:
	br = 0
	bs = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aa, bs, 16943332)
	a = m.M
	y = br
	goto f
g:
	ao = *(*int32)(unsafe.Add(a, uint32(al+48)))
	if ao == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ao+132)))
	if bu == 0 {
		goto l
	}
	ap = Fn505(m, q, 0)
	a = m.M
	if ap != -1 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ak+88)))
	if aq == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	if bv != 0 {
		ar = 0
		goto T
	}
m:
	*(*int32)(unsafe.Add(a, uint32(aj))) = ap
	ar = 1
T:
	z = ar
	goto h
l:
	bw = 0
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ak, bx, 16943332)
	a = m.M
	z = bw
	goto h
o:
	at = as
	goto p
q:
	D = at
	goto r
s:
	aw = au
	goto t
u:
	E = aw
	goto v
w:
	k = E
	goto x
y:
	b = D
	goto z
G:
	aK = aJ
	H = s
	aL = f
	aM = G
U:
	aN = aM + 1
	if aN != 64 {
		I = H
		J = aN
		goto V
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H+260)))
	I = bG
	J = 0
V:
	aO = aL + 1
	aP = aK + -1
	if aP != 0 {
		aK = aP
		H = I
		aL = aO
		aM = J
		goto U
	}
	K = I
	aQ = aO
	L = J
	goto H
c:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, bW, 16909371)
	a = m.M
	g = bV
	goto a
Q:
	bg = 0
	if a7 < bg {
		g = bg
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if bL == bR {
		goto W
	}
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn4116(m, bT, 16885447)
	a = m.M
	g = bS
	goto a
R:
	if 2147483646 < uint32(c+1073741823) {
		goto X
	}
	bM = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20])))
	if v == bM {
		goto Y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[20]))) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21]))) = bO + -1
	Fn2197(m, v)
	a = m.M
	w = v
Z:
	bb = c >> 31
	*(*int32)(unsafe.Add(a, uint32(w+12))) = c ^ bb - bb
	bc = 8
	*(*int32)(unsafe.Add(a, uint32(w+bc))) = int32(uint32(c)>>30)&2 | bc
	n = w
	goto b
X:
	i = Fn2372(m, 20)
	a = m.M
	if i != 0 {
		goto aa
	}
	bQ = Fn4137(m)
	a = m.M
	n = 0
	goto b
Y:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		bP = Fn4137(m)
		a = m.M
		n = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	ba = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < ba {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = ba + 1
ab:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = 1
	w = l
	goto Z
aa:
	bd = c >> 31
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	be = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < be {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = be + 1
ac:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = int32(uint32(c)>>30)&2 | 16
	W = i + 12
	X = c ^ bd - bd
ad:
	*(*int32)(unsafe.Add(a, uint32(W))) = X & 1073741823
	bf = int32(uint32(X) >> 30)
	if bf != 0 {
		W = W + 4
		X = bf
		goto ad
	}
	n = i
	goto b
W:
	bh = U + 1
	if bh != 64 {
		bi = t
		bj = bh
		goto ae
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t+260)))
	bi = bU
	bj = 0
ae:
	bk = V + -1
	if 0 < k+bk {
		t = bi
		U = bj
		V = bk
		goto O
	}
	goto c
	goto c
}
func Fn7262(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, c, t, u, v, d, w, x, y, e, z, A, B, f, C int32
	var D, E, g, F, G, H, h, I, J, K, i, L, N, O, j, P int32
	var Q, R, k, S, T, U, l, V, W, X, n, Y, Z, aa, o, ab int32
	var ac, ad, p, ae, af, ag, q, ah, ai, aj, r, ak, al int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = b + 4
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = u
			if u != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	v = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = x
			if x != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	y = b + 12
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = A
			if A != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	B = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(B)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = D
			if D != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	E = b + 20
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = G
			if G != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	H = b + 24
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = J
			if J != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	K = b + 28
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		L = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = N
			if N != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	O = b + 32
	j = *(*int32)(unsafe.Add(a, uint32(O)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = Q
			if Q != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	R = b + 36
	k = *(*int32)(unsafe.Add(a, uint32(R)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(R))) = 0
		S = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < S {
		} else {
			T = S + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = T
			if T != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	U = b + 40
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(U))) = 0
		V = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = W
			if W != 0 {
			} else {
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	X = b + 44
	n = *(*int32)(unsafe.Add(a, uint32(X)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(X))) = 0
		Y = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = Z
			if Z != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	aa = b + 48
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aa))) = 0
		ab = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ac
			if ac != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	ad = b + 52
	p = *(*int32)(unsafe.Add(a, uint32(ad)))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ad))) = 0
		ae = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ae {
		} else {
			af = ae + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = af
			if af != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
	}
	ag = b + 56
	q = *(*int32)(unsafe.Add(a, uint32(ag)))
	if q == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(ag))) = 0
		ah = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(q))) = ai
			if ai != 0 {
			} else {
				Fn2144(m, q)
				a = m.M
			}
		}
	}
	aj = b + 60
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(aj))) = 0
		ak = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = al
			if al != 0 {
			} else {
				Fn2144(m, r)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, u, j, ap, o, v, w, n, L, x, N, aq, ar, f, k, b int32
	var as, at, au, av, aw, ax, p, ay, O, P, Q, R, az, y, z, S int32
	var aA, q, T, U, aB, V, r, W, aC, X, aD, Y, c, aE, Z, aF int32
	var h, i, aa, d, e, ab, ac, A, B, C, D, ad, ae, af, ag, l int32
	var E, s, F, G, H, I, ah, ai, aj, ak, aG, g, t, aH, aI, al int32
	var J, am, an, K int32
	_ = aI
	ao = m.G0
	u = ao - 16
	m.G0 = u
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	v = l1 + 16
	w = ap + j
e:
	n = 0
	L = Fn4244(m, v, j, l2, n, 20492336, 1, 2, n, n, u+8)
	a = m.M
	if L == n {
		K = n
		goto f
	}
	x = L
	N = w
p:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if N == 1 {
		f = 20198636
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x+4)))
	f = ar
q:
	k = Fn570(m, aq)
	a = m.M
	if k == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if f == 20198636 {
		c = b
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&1 != 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, au, 16873072)
	a = m.M
a:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto b
	}
	Fn2144(m, k)
	a = m.M
b:
	K = 0
f:
	m.G0 = u + 16
	return K
o:
	o = l1 + 16
	if o == 0 {
		v = o
		w = j
		goto e
	}
	if 2 <= uint32(j+-1) {
		v = o
		w = j
		goto e
	}
	x = o
	N = j
	goto p
s:
	Z = 0
	if 536870911 < uint32(b) {
		h = Z
		goto t
	}
	aF = Fn2362(m, b<<2)
	a = m.M
	h = aF
t:
	if 536870911 < uint32(c) {
		t = Z
		goto c
	}
	i = Fn2362(m, c<<2)
	a = m.M
	if h == 0 {
		t = i
		goto c
	}
	if i == 0 {
		t = i
		goto c
	}
	if b < 1 {
		goto h
	}
	aa = b & 7
	if uint32(b) < 8 {
		B = 0
		goto u
	}
	d = 0
	e = h
v:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d + 7
	*(*int32)(unsafe.Add(a, uint32(e+24))) = d + 6
	*(*int32)(unsafe.Add(a, uint32(e+20))) = d + 5
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d + ab
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d + 3
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(e+ac))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(e+ab))) = d + 1
	A = d + ac
	if A != b&2147483640 {
		d = A
		e = e + 32
		goto v
	}
	if aa == 0 {
		goto h
	}
	B = A
u:
	C = B
	D = h + B<<2
	ad = aa
w:
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	ae = ad + -1
	if ae != 0 {
		C = C + 1
		D = D + 4
		ad = ae
		goto w
	}
h:
	if c == 0 {
		goto i
	}
	af = c & 3
	if uint32(c) < 4 {
		G = 0
		goto x
	}
	ag = 0
	l = i
	E = ag
y:
	s = b + E
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l+12))) = s + -3
	*(*int32)(unsafe.Add(a, uint32(l+8))) = s + -2
	*(*int32)(unsafe.Add(a, uint32(l+4))) = s + -1
	F = E + -4
	if ag-c&536870908 != F {
		l = l + 16
		E = F
		goto y
	}
	if af == 0 {
		goto i
	}
	G = 0 - F
x:
	H = b - G
	I = i + G<<2
	ah = af
z:
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	ai = -1
	aj = ah + ai
	if aj != 0 {
		H = H + ai
		I = I + 4
		ah = aj
		goto z
	}
i:
	ak = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	g = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, l0, ak)
	a = m.M
	if g == ak {
		al = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g+28))) = base.B2i32(b < c)
	*(*int32)(unsafe.Add(a, uint32(g+24))) = c
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+16))) = i
	*(*int32)(unsafe.Add(a, uint32(g+12))) = h
	*(*int32)(unsafe.Add(a, uint32(g+8))) = k
	K = g
	goto f
k:
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aE, 16908447)
	a = m.M
	goto a
g:
	if -1 < c {
		goto s
	}
	goto k
r:
	if f != 0 {
		goto A
	}
	Fn4147(m, 16960771, 714)
	a = m.M
l:
	V = -1
B:
	r = V
m:
	if r != -1 {
		c = r
		goto g
	}
	W = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if X == W {
		Y = W
		goto C
	}
	aD = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aD
C:
	if Y == 0 {
		goto k
	}
	goto a
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+87))))
	if aw&1 == 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, ax, 16951298)
		a = m.M
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if !(15 < uint32(p)) {
		ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
		r = ay * (1 - p&3)
		goto m
	}
	O = 3
	P = int32(uint32(p) >> (uint(O) % 32))
	Q = p & O
	R = P<<2 + f
	az = *(*int32)(unsafe.Add(a, uint32(R+8)))
	y = az
	z = R + 4
	S = P + -1
D:
	if 3 < uint32(y) {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	q = aA | y<<30
	T = S + -1
	if 0 < T {
		y = q
		z = z + -4
		S = T
		goto D
	}
	if q < 0 {
		goto E
	}
	r = q * (1 - Q)
	goto m
d:
	aB = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, aB, 16803312)
	a = m.M
	goto l
E:
	if uint32(Q) < 2 {
		goto d
	}
	U = -2147483648
	if q == U {
		V = U
		goto B
	}
	goto d
n:
	if J == 0 {
		goto a
	}
	Fn2365(m, J)
	a = m.M
	goto a
j:
	Fn2365(m, h)
	a = m.M
	J = al
	goto n
c:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = Fn1132(m, aH)
	a = m.M
	if h == 0 {
		J = t
		goto n
	}
	al = t
	goto j
}
func Fn8052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, af, l, aZ, t, ag, a0, a1, a2, a3, a4, a5, ah, D, a6, r int32
	var ai, E, a7, d, a8, aj, a9, ba, o, bb, F, s, G, ak, H, al int32
	var bc, bd, e, I, be, bf, J, am, u, v, bg, bh, an, n, ao, ap int32
	var aq, ar, K, as, bi, at, bj, b, bk, h, au, av, bl, p, bm, aw int32
	var ax, bn, bo, bp, w, bq, g, q, ay, x, br, L, N, bs, az, aA int32
	var aB, y, aC, O, k, aD, P, Q, R, z, A, aE, S, B, T, bt int32
	var aF, aG, U, f, bu, bv, aH, bw, aI, V, bx, by, W, C, aJ, X int32
	var aK, aL, aM, Y, aN, Z, aa, ab, ac, bz, c, bA, bB, aO, bC, aP int32
	var ad, bD, bE, ae, aQ, aR, aS, aT, aU, aV, i, aW, aX, bF, bG, j int32
	_, _, _, _, _, _ = bd, bf, bk, bl, bm, bG
	aY = m.G0
	af = 16
	l = aY - af
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 12
	aZ = m.G0
	t = aZ - af
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	ag = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(l1+ag)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&ag != 0 {
		goto u
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, a3, 16924329)
	a = m.M
	ah = a2
v:
	m.G0 = t + 16
	if ah != 0 {
		goto w
	}
	j = 0
a:
	m.G0 = l + 16
	return j
w:
	D = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	r = Fn3074(m, a6, D)
	a = m.M
	if r == D {
		j = D
		goto a
	}
	ai = 19088396
	E = 0
	a7 = m.G0
	d = a7 - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	a8 = Fn5019(m, 16889973, 16897676, d+16)
	a = m.M
	if a8 < E {
		e = E
		goto c
	}
	aj = 10
	a9 = Fn12607(m, d+34, ai, aj)
	a = m.M
	if uint32(a9) < uint32(aj) {
		goto x
	}
	ba = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	e = ba
c:
	m.G0 = d + 48
	if e != 0 {
		goto y
	}
	I = 0
	be = *(*int32)(unsafe.Add(a, _consts[62]))
	bf = Fn4139(m, be, I, I)
	a = m.M
	Fn2365(m, r)
	a = m.M
	j = I
	goto a
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	a5 = Fn4230(m, l1, l1+16, a4, 16971054, t+12, 0)
	a = m.M
	ah = a5
	goto v
y:
	Fn2365(m, r)
	a = m.M
	J = 0
	am = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	if v == am {
		goto z
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52]))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53]))) = bh + -1
	Fn2197(m, v)
	a = m.M
	n = v
A:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = 0
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+3836)))
	aq = ap + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	K = n + -8
	*(*int32)(unsafe.Add(a, uint32(ar))) = K
	as = n + -4
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar | bi&3
	*(*int32)(unsafe.Add(a, uint32(n+16))) = J
	*(*int32)(unsafe.Add(a, uint32(n+8))) = J
	at = ao + 3824
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bj + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = ap
	*(*int32)(unsafe.Add(a, uint32(aq))) = K
	b = n
B:
	if b != 0 {
		goto C
	}
	bk = Fn12617(m, e)
	a = m.M
	j = J
	goto a
x:
	o = 0
	bb = Fn5226(m, r, d+44, o, o, 1, o, 2)
	a = m.M
	if bb != 0 {
		e = o
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if F == 0 {
		e = o
		goto c
	}
	s = Fn12628(m, F, d+34)
	a = m.M
	Fn2361(m, F)
	a = m.M
	if s == 0 {
		e = o
		goto c
	}
	G = 0
	ak = Fn12625(m, s)
	a = m.M
	H = Fn12311(m, ak, 1, G)
	a = m.M
	if H < G {
		goto g
	}
	al = H | 1
	if al != H {
		goto D
	}
	e = s
	goto c
g:
	bd = Fn12617(m, s)
	a = m.M
	e = G
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	bc = Fn12311(m, ak, 2, d)
	a = m.M
	if bc <= -1 {
		goto g
	}
	e = s
	goto c
C:
	h = Fn2362(m, 32768)
	a = m.M
	if h != 0 {
		goto E
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	bl = Fn12617(m, e)
	a = m.M
	j = 0
	goto a
F:
	b = am
	goto B
z:
	an = Fn4220(m, 20187664)
	a = m.M
	if an == 0 {
		goto F
	}
	n = an
	goto A
E:
	p = Fn12639(m, h, 1, 32768, e)
	a = m.M
	bm = Fn12617(m, e)
	a = m.M
	if p == 0 {
		Fn2365(m, h)
		a = m.M
		j = b
		goto a
	}
	if uint32(p) < 32768 {
		goto G
	}
	Fn2365(m, h)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto i
	}
	Fn2144(m, b)
	a = m.M
i:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, bo, 16880633)
	a = m.M
	j = bn
	goto a
G:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(h+p))) = uint8(bp)
	w = l + 8
	bq = m.G0
	g = bq - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if 536870910 < p {
		goto j
	}
	q = Fn2358(m, p<<2+4)
	a = m.M
	if q == 0 {
		goto j
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ay
	x = h + p
	if uint32(x) <= uint32(h) {
		y = ay
		goto k
	}
H:
	br = Fn3125(m, g+12, x, q, g+8)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if br != 0 {
		goto I
	}
	if N == x {
		y = L
		goto k
	}
I:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int32)(unsafe.Add(a, uint32(q+L<<2))) = bs | 56320
	az = 1
	aA = L + az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aA
	aB = N + az
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aB
	if uint32(aB) < uint32(x) {
		goto H
	}
	y = aA
k:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(q+y<<2))) = aC
	if w == aC {
		k = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	k = q
d:
	m.G0 = g + 16
	Fn2365(m, h)
	a = m.M
	if k == 0 {
		goto J
	}
	aD = k + -4
K:
	P = aD + 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto L
	}
	if Q != 10 {
		aD = P
		goto K
	}
L:
	if Q != 0 {
		goto M
	}
	R = 0
N:
	if R == 0 {
		ac = k
		goto l
	}
	z = k
	A = R
O:
	aE = A - z
	S = aE >> 2
	if S < 0 {
		aG = S
		goto P
	}
	B = S
	T = z + aE
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	switch bt + -10 {
	case 0, 3:
		goto R
	default:
		aG = B
	}
P:
	U = aG
S:
	f = Fn3047(m, z, U|U>>31+1)
	a = m.M
	if f == 0 {
		goto e
	}
	if f == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+84)))
	if bv&33554432 == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
T:
	bw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aI = b + 8
	V = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bw <= V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = V + 1
	bx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bx+V<<2))) = f
	W = 0
n:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < W {
		goto V
	}
	if 1073741823 < C {
		goto e
	}
	aJ = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	X = 0
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		i = X
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	if aL != 0 {
		i = X
		goto b
	}
	Fn2144(m, b)
	a = m.M
	i = X
b:
	Fn2361(m, k)
	a = m.M
	j = i
	goto a
j:
	O = 0
	if w == O {
		k = O
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = -1
	k = O
	goto d
J:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	if aX != 0 {
		goto o
	}
	Fn2144(m, b)
	a = m.M
o:
	bF = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = Fn1132(m, bF)
	a = m.M
	j = 0
	goto a
l:
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bz != 0 {
		goto W
	}
	i = b
	goto b
M:
	R = P
	goto N
X:
	if Y != 0 {
		ac = Y
		goto l
	}
	i = b
	goto b
R:
	aF = -1
	if 0 < B {
		B = B + aF
		T = T + -4
		goto Q
	}
	U = aF
	goto S
V:
	if 1073741823 < C {
		goto p
	}
	aM = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto p
	}
	Fn2144(m, f)
	a = m.M
p:
	Y = A + 4
	aN = A + 0
Y:
	Z = aN + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		goto Z
	}
	if aa != 10 {
		aN = Z
		goto Y
	}
Z:
	if aa != 0 {
		goto aa
	}
	ab = 0
ab:
	if ab != 0 {
		z = Y
		A = ab
		goto O
	}
	goto X
m:
	Fn4147(m, 16960581, 569)
	a = m.M
	W = -1
	goto n
U:
	by = Fn1566(m, b, f)
	a = m.M
	W = by
	goto n
aa:
	ab = Z
	goto ab
W:
	c = Fn3047(m, ac, -1)
	a = m.M
	if c == 0 {
		goto q
	}
	if c == 0 {
		goto r
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+84)))
	if bB&33554432 == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
ac:
	bC = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aP = b + 8
	ad = *(*int32)(unsafe.Add(a, uint32(aP)))
	if bC <= ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ad + 1
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(bD+ad<<2))) = c
	ae = 0
s:
	if ae < 0 {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ <= 1073741823 {
		goto ae
	}
	i = b
	goto b
q:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aS {
		goto t
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	if aT != 0 {
		goto t
	}
	Fn2144(m, b)
	a = m.M
t:
	if c == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	i = 0
	goto b
r:
	Fn4147(m, 16960581, 569)
	a = m.M
	ae = -1
	goto s
ad:
	bE = Fn1566(m, b, c)
	a = m.M
	ae = bE
	goto s
ae:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		i = b
		goto b
	}
	Fn2144(m, c)
	a = m.M
	i = b
	goto b
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, j, t, u, s, v, w, x, B, C, y, z int32
	var r, k, c, d, e, f, g, h, i, l, n, o, p, q int64
	_ = C
	A = m.G0
	b = A - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(b))) = -3766243637369397544
	j = l2 & 127
	t = int32(uint32(l2) >> 7)
	if t == 0 {
	} else {
		u = t
		s = l1
		for {
			Fn8143(m, s, b)
			a = m.M
			v = u + -1
			if v != 0 {
				u = v
				s = s + 128
				continue
			}
			break
			break
		}
	}
	r = base.I64_extend_i32_u(l2)
	w = 0
	base.MemoryFill(m, b+64, w, int32(256))
	if j == w {
	} else {
		base.MemoryCopy(m, b+64, l1+l2-j, j)
	}
	x = b + 64
	B = 128
	*(*uint8)(unsafe.Add(a, uint32(x+j))) = uint8(B)
	C = base.B2i32(111 < uint32(j))
	if 111 < uint32(j) {
		y = 240
	} else {
		y = 112
	}
	*(*int64)(unsafe.Add(a, uint32(x+y))) = 0
	if 111 < uint32(j) {
		z = 248
	} else {
		z = 120
	}
	*(*int64)(unsafe.Add(a, uint32(b+64+z))) = int64(uint64(r)>>5)&117440512 | (r<<59 | r<<43&71776119061217280 | (r<<27&280375465082880 | r<<11&1095216660480))
	Fn8143(m, b+64, b)
	a = m.M
	if uint32(j) < 112 {
	} else {
		Fn8143(m, b+192, b)
		a = m.M
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k<<(uint(c)%64) | k&d<<(uint(e)%64) | (k&f<<(uint(g)%64) | k&h<<(uint(i)%64)) | (int64(uint64(k)>>(uint(i)%64))&h | int64(uint64(k)>>(uint(g)%64))&f | (int64(uint64(k)>>(uint(e)%64))&d | int64(uint64(k)>>(uint(c)%64))))
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l<<(uint(c)%64) | l&d<<(uint(e)%64) | (l&f<<(uint(g)%64) | l&h<<(uint(i)%64)) | (int64(uint64(l)>>(uint(i)%64))&h | int64(uint64(l)>>(uint(g)%64))&f | (int64(uint64(l)>>(uint(e)%64))&d | int64(uint64(l)>>(uint(c)%64))))
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n<<(uint(c)%64) | n&d<<(uint(e)%64) | (n&f<<(uint(g)%64) | n&h<<(uint(i)%64)) | (int64(uint64(n)>>(uint(i)%64))&h | int64(uint64(n)>>(uint(g)%64))&f | (int64(uint64(n)>>(uint(e)%64))&d | int64(uint64(n)>>(uint(c)%64))))
	o = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o<<(uint(c)%64) | o&d<<(uint(e)%64) | (o&f<<(uint(g)%64) | o&h<<(uint(i)%64)) | (int64(uint64(o)>>(uint(i)%64))&h | int64(uint64(o)>>(uint(g)%64))&f | (int64(uint64(o)>>(uint(e)%64))&d | int64(uint64(o)>>(uint(c)%64))))
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p<<(uint(c)%64) | p&d<<(uint(e)%64) | (p&f<<(uint(g)%64) | p&h<<(uint(i)%64)) | (int64(uint64(p)>>(uint(i)%64))&h | int64(uint64(p)>>(uint(g)%64))&f | (int64(uint64(p)>>(uint(e)%64))&d | int64(uint64(p)>>(uint(c)%64))))
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q<<(uint(c)%64) | q&d<<(uint(e)%64) | (q&f<<(uint(g)%64) | q&h<<(uint(i)%64)) | (int64(uint64(q)>>(uint(i)%64))&h | int64(uint64(q)>>(uint(g)%64))&f | (int64(uint64(q)>>(uint(e)%64))&d | int64(uint64(q)>>(uint(c)%64))))
	m.G0 = b + 320
	return
}
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, b1, d1, d2, d3, d4 int64
	var d5, b2, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, b3, b4, b5, b6, s, t int64
	var b7, b8, b9, u, ca, cb, cc, v, w, x, cd, ep, eq, er, es, aP int64
	var aQ, aR, c, aS, aT, aU, aV, aW, ce, aX, cf, aY, cg, ch, ci, aZ int64
	var a0, a1, a2, a3, cj, ck, cl, cm, cn, a4, a5, a6, a7, a8, co, cp int64
	var cq, cr, cs, a9, ba, bb, bc, bd, ct, cu, cv, cw, cx, et, cy, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, cz, cA, cB, cC, cD, cE, cF, cG int64
	var cH, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int64
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, fF, fG, fH, cI, fI, fJ, fK, fL, fM, cJ, fN, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, be, bf int64
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	var bw, bx, by, cK, cL, cM, cN, y, z, cO, cP, cQ, A, cR, cS, cT int64
	var B, C, D, cU, f6, f7, f8, f9, bz, bA, bB, d, bC, bD, bE, bF int64
	var bG, cV, bH, cW, bI, cX, cY, cZ, bJ, bK, bL, bM, bN, c0, c1, c2 int64
	var c3, c4, bO, bP, bQ, bR, bS, c5, c6, c7, c8, c9, bT, bU, bV, bW int64
	var bX, da, db, dc, dd, de, ga, df, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, b, dg, dh, bY, di, dj, dk, f, h, i, j, k, E, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, bZ, l, gk, dl, dm, gl, dn, do, dp, dq, dr, ds, aa, dt, gm int32
	var du, dv, g, n, o, p, q, F, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, b0, r, gn, dw, dx int32
	var gp, dy, dz, dA int32
	e = 0
	gj = m.G0
	b = gj - 720
	m.G0 = b
	base.MemoryFill(m, b+512, int32(0), int32(200))
	dg = 72
	dh = base.I32_div_u_s(l2, dg)
	if uint32(l2) < uint32(dg) {
		cz = e
		cA = e
		cB = e
		cC = e
		cD = e
		cE = e
		cF = e
		cG = e
		cH = e
	} else {
		bY = l1
		di = dh
		for {
			dj = 0
			base.MemoryFill(m, b+328, dj, int32(184))
			dk = b + 256
			base.MemoryCopy(m, dk, bY, int32(72))
			f = b + 512
			dB = *(*int64)(unsafe.Add(a, uint32(b+304)))
			dC = *(*int64)(unsafe.Add(a, uint32(b+312)))
			dD = *(*int64)(unsafe.Add(a, uint32(b+320)))
			dE = *(*int64)(unsafe.Add(a, uint32(b+328)))
			dF = *(*int64)(unsafe.Add(a, uint32(b+336)))
			dG = *(*int64)(unsafe.Add(a, uint32(b+344)))
			dH = *(*int64)(unsafe.Add(a, uint32(b+352)))
			dI = *(*int64)(unsafe.Add(a, uint32(b+360)))
			dJ = *(*int64)(unsafe.Add(a, uint32(b+368)))
			dK = *(*int64)(unsafe.Add(a, uint32(b+376)))
			dL = *(*int64)(unsafe.Add(a, uint32(b+384)))
			dM = *(*int64)(unsafe.Add(a, uint32(b+392)))
			dN = *(*int64)(unsafe.Add(a, uint32(b+400)))
			dO = *(*int64)(unsafe.Add(a, uint32(b+408)))
			dP = *(*int64)(unsafe.Add(a, uint32(b+416)))
			dQ = *(*int64)(unsafe.Add(a, uint32(b+424)))
			dR = *(*int64)(unsafe.Add(a, uint32(b+432)))
			dS = *(*int64)(unsafe.Add(a, uint32(b+440)))
			dT = *(*int64)(unsafe.Add(a, uint32(b+448)))
			dU = *(*int64)(unsafe.Add(a, uint32(b+296)))
			dV = *(*int64)(unsafe.Add(a, uint32(b+288)))
			dW = *(*int64)(unsafe.Add(a, uint32(b+280)))
			dX = *(*int64)(unsafe.Add(a, uint32(b+272)))
			dY = *(*int64)(unsafe.Add(a, uint32(b+264)))
			dZ = *(*int64)(unsafe.Add(a, uint32(dk)))
			d0 = *(*int64)(unsafe.Add(a, uint32(f)))
			b1 = dZ ^ d0
			*(*int64)(unsafe.Add(a, uint32(f))) = b1
			h = b + 520
			d1 = *(*int64)(unsafe.Add(a, uint32(h)))
			*(*int64)(unsafe.Add(a, uint32(h))) = dY ^ d1
			i = b + 528
			d2 = *(*int64)(unsafe.Add(a, uint32(i)))
			*(*int64)(unsafe.Add(a, uint32(i))) = dX ^ d2
			j = b + 536
			d3 = *(*int64)(unsafe.Add(a, uint32(j)))
			*(*int64)(unsafe.Add(a, uint32(j))) = dW ^ d3
			k = b + 544
			d4 = *(*int64)(unsafe.Add(a, uint32(k)))
			*(*int64)(unsafe.Add(a, uint32(k))) = dV ^ d4
			E = b + 552
			d5 = *(*int64)(unsafe.Add(a, uint32(E)))
			b2 = dU ^ d5
			*(*int64)(unsafe.Add(a, uint32(E))) = b2
			G = b + 704
			d6 = *(*int64)(unsafe.Add(a, uint32(G)))
			H = b + 696
			d7 = *(*int64)(unsafe.Add(a, uint32(H)))
			I = b + 688
			d8 = *(*int64)(unsafe.Add(a, uint32(I)))
			J = b + 680
			d9 = *(*int64)(unsafe.Add(a, uint32(J)))
			K = b + 672
			ea = *(*int64)(unsafe.Add(a, uint32(K)))
			L = b + 664
			eb = *(*int64)(unsafe.Add(a, uint32(L)))
			N = b + 656
			ec = *(*int64)(unsafe.Add(a, uint32(N)))
			O = b + 648
			ed = *(*int64)(unsafe.Add(a, uint32(O)))
			P = b + 640
			ee = *(*int64)(unsafe.Add(a, uint32(P)))
			Q = b + 632
			ef = *(*int64)(unsafe.Add(a, uint32(Q)))
			R = b + 624
			eg = *(*int64)(unsafe.Add(a, uint32(R)))
			S = b + 616
			eh = *(*int64)(unsafe.Add(a, uint32(S)))
			T = b + 608
			ei = *(*int64)(unsafe.Add(a, uint32(T)))
			U = b + 600
			ej = *(*int64)(unsafe.Add(a, uint32(U)))
			V = b + 592
			ek = *(*int64)(unsafe.Add(a, uint32(V)))
			W = b + 584
			el = *(*int64)(unsafe.Add(a, uint32(W)))
			X = b + 576
			em = *(*int64)(unsafe.Add(a, uint32(X)))
			Y = b + 568
			en = *(*int64)(unsafe.Add(a, uint32(Y)))
			Z = b + 560
			eo = *(*int64)(unsafe.Add(a, uint32(Z)))
			au = dC ^ en
			av = dD ^ em
			aw = dE ^ el
			ax = dF ^ ek
			ay = dG ^ ej
			az = dH ^ ei
			aA = dI ^ eh
			aB = dJ ^ eg
			aC = dK ^ ef
			aD = dL ^ ee
			aE = dM ^ ed
			aF = dN ^ ec
			aG = dO ^ eb
			aH = dP ^ ea
			aI = dQ ^ d9
			aJ = dR ^ d8
			aK = dS ^ d7
			aL = dT ^ d6
			aM = b2
			aN = dB ^ eo
			aO = b1
			bZ = dj
			for {
				b3 = *(*int64)(unsafe.Add(a, uint32(k)))
				b4 = aw ^ b3 ^ aB ^ aG ^ aL
				b5 = *(*int64)(unsafe.Add(a, uint32(h)))
				b6 = aN ^ b5 ^ ay ^ aD ^ aI
				s = 1
				t = b4 ^ base.I64_rotl(b6, s)
				*(*int64)(unsafe.Add(a, uint32(K))) = t ^ aH
				*(*int64)(unsafe.Add(a, uint32(Q))) = t ^ aC
				*(*int64)(unsafe.Add(a, uint32(V))) = t ^ ax
				*(*int64)(unsafe.Add(a, uint32(E))) = t ^ aM
				*(*int64)(unsafe.Add(a, uint32(f))) = t ^ aO
				b7 = *(*int64)(unsafe.Add(a, uint32(i)))
				b8 = au ^ b7 ^ az ^ aE ^ aJ
				b9 = aM ^ aO ^ ax ^ aC ^ aH
				u = base.I64_rotl(b8, s) ^ b9
				*(*int64)(unsafe.Add(a, uint32(J))) = u ^ aI
				*(*int64)(unsafe.Add(a, uint32(P))) = u ^ aD
				*(*int64)(unsafe.Add(a, uint32(U))) = u ^ ay
				*(*int64)(unsafe.Add(a, uint32(Z))) = u ^ aN
				ca = u ^ b5
				*(*int64)(unsafe.Add(a, uint32(h))) = ca
				cb = *(*int64)(unsafe.Add(a, uint32(j)))
				cc = av ^ cb ^ aA ^ aF ^ aK
				v = base.I64_rotl(cc, s) ^ b6
				*(*int64)(unsafe.Add(a, uint32(I))) = v ^ aJ
				*(*int64)(unsafe.Add(a, uint32(O))) = v ^ aE
				*(*int64)(unsafe.Add(a, uint32(T))) = v ^ az
				*(*int64)(unsafe.Add(a, uint32(Y))) = v ^ au
				*(*int64)(unsafe.Add(a, uint32(i))) = v ^ b7
				w = base.I64_rotl(b4, s) ^ b8
				*(*int64)(unsafe.Add(a, uint32(H))) = w ^ aK
				*(*int64)(unsafe.Add(a, uint32(N))) = w ^ aF
				*(*int64)(unsafe.Add(a, uint32(S))) = w ^ aA
				*(*int64)(unsafe.Add(a, uint32(X))) = w ^ av
				*(*int64)(unsafe.Add(a, uint32(j))) = w ^ cb
				x = cc ^ base.I64_rotl(b9, s)
				*(*int64)(unsafe.Add(a, uint32(k))) = b3 ^ x
				*(*int64)(unsafe.Add(a, uint32(W))) = x ^ aw
				*(*int64)(unsafe.Add(a, uint32(R))) = x ^ aB
				*(*int64)(unsafe.Add(a, uint32(L))) = x ^ aG
				*(*int64)(unsafe.Add(a, uint32(G))) = aL ^ x
				l = -96
				cd = ca
				for {
					gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
					dl = 3
					dm = f + gk<<(uint(dl)%32)
					ep = *(*int64)(unsafe.Add(a, uint32(dm)))
					eq = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[106]))))
					*(*int64)(unsafe.Add(a, uint32(dm))) = base.I64_rotl(cd, eq)
					gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
					dn = f + gl<<(uint(dl)%32)
					er = *(*int64)(unsafe.Add(a, uint32(dn)))
					es = int64(*(*uint32)(unsafe.Add(a, uint32(l)+uint32(_consts[108]))))
					*(*int64)(unsafe.Add(a, uint32(dn))) = base.I64_rotl(ep, es)
					do = l + 8
					if do != 0 {
						l = do
						cd = er
						continue
					}
					break
					break
				}
				aP = *(*int64)(unsafe.Add(a, uint32(k)))
				aQ = *(*int64)(unsafe.Add(a, uint32(h)))
				aR = *(*int64)(unsafe.Add(a, uint32(f)))
				c = -1
				*(*int64)(unsafe.Add(a, uint32(k))) = aP ^ aQ&(aR^c)
				aS = *(*int64)(unsafe.Add(a, uint32(j)))
				*(*int64)(unsafe.Add(a, uint32(j))) = aR&(aP^c) ^ aS
				aT = *(*int64)(unsafe.Add(a, uint32(i)))
				*(*int64)(unsafe.Add(a, uint32(i))) = aP&(aS^c) ^ aT
				*(*int64)(unsafe.Add(a, uint32(h))) = aQ ^ aS&(aT^c)
				aU = *(*int64)(unsafe.Add(a, uint32(Y)))
				aV = *(*int64)(unsafe.Add(a, uint32(Z)))
				aW = *(*int64)(unsafe.Add(a, uint32(E)))
				ce = aU&(aV^c) ^ aW
				*(*int64)(unsafe.Add(a, uint32(E))) = ce
				aX = *(*int64)(unsafe.Add(a, uint32(X)))
				cf = aV ^ aX&(aU^c)
				*(*int64)(unsafe.Add(a, uint32(Z))) = cf
				aY = *(*int64)(unsafe.Add(a, uint32(W)))
				cg = aU ^ aY&(aX^c)
				*(*int64)(unsafe.Add(a, uint32(Y))) = cg
				ch = aX ^ aW&(aY^c)
				*(*int64)(unsafe.Add(a, uint32(X))) = ch
				ci = aY ^ aV&(aW^c)
				*(*int64)(unsafe.Add(a, uint32(W))) = ci
				aZ = *(*int64)(unsafe.Add(a, uint32(T)))
				a0 = *(*int64)(unsafe.Add(a, uint32(S)))
				a1 = *(*int64)(unsafe.Add(a, uint32(R)))
				a2 = *(*int64)(unsafe.Add(a, uint32(U)))
				a3 = *(*int64)(unsafe.Add(a, uint32(V)))
				cj = a1 ^ a2&(a3^c)
				*(*int64)(unsafe.Add(a, uint32(R))) = cj
				ck = a0 ^ a3&(a1^c)
				*(*int64)(unsafe.Add(a, uint32(S))) = ck
				cl = aZ ^ a1&(a0^c)
				*(*int64)(unsafe.Add(a, uint32(T))) = cl
				cm = a2 ^ a0&(aZ^c)
				*(*int64)(unsafe.Add(a, uint32(U))) = cm
				cn = a3 ^ aZ&(a2^c)
				*(*int64)(unsafe.Add(a, uint32(V))) = cn
				a4 = *(*int64)(unsafe.Add(a, uint32(O)))
				a5 = *(*int64)(unsafe.Add(a, uint32(N)))
				a6 = *(*int64)(unsafe.Add(a, uint32(L)))
				a7 = *(*int64)(unsafe.Add(a, uint32(P)))
				a8 = *(*int64)(unsafe.Add(a, uint32(Q)))
				co = a6 ^ a7&(a8^c)
				*(*int64)(unsafe.Add(a, uint32(L))) = co
				cp = a5 ^ a8&(a6^c)
				*(*int64)(unsafe.Add(a, uint32(N))) = cp
				cq = a4 ^ a6&(a5^c)
				*(*int64)(unsafe.Add(a, uint32(O))) = cq
				cr = a7 ^ a5&(a4^c)
				*(*int64)(unsafe.Add(a, uint32(P))) = cr
				cs = a8 ^ a4&(a7^c)
				*(*int64)(unsafe.Add(a, uint32(Q))) = cs
				a9 = *(*int64)(unsafe.Add(a, uint32(I)))
				ba = *(*int64)(unsafe.Add(a, uint32(H)))
				bb = *(*int64)(unsafe.Add(a, uint32(G)))
				bc = *(*int64)(unsafe.Add(a, uint32(J)))
				bd = *(*int64)(unsafe.Add(a, uint32(K)))
				ct = bb ^ bc&(bd^c)
				*(*int64)(unsafe.Add(a, uint32(G))) = ct
				cu = ba ^ bd&(bb^c)
				*(*int64)(unsafe.Add(a, uint32(H))) = cu
				cv = a9 ^ bb&(ba^c)
				*(*int64)(unsafe.Add(a, uint32(I))) = cv
				cw = bc ^ ba&(a9^c)
				*(*int64)(unsafe.Add(a, uint32(J))) = cw
				cx = bd ^ a9&(bc^c)
				*(*int64)(unsafe.Add(a, uint32(K))) = cx
				et = *(*int64)(unsafe.Add(a, uint32(bZ<<3)+uint32(_consts[105])))
				cy = aR ^ (aT&(aQ^c) ^ et)
				*(*int64)(unsafe.Add(a, uint32(f))) = cy
				dp = bZ + 1
				if dp != 24 {
					au = cg
					av = ch
					aw = ci
					ax = cn
					ay = cm
					az = cl
					aA = ck
					aB = cj
					aC = cs
					aD = cr
					aE = cq
					aF = cp
					aG = co
					aH = cx
					aI = cw
					aJ = cv
					aK = cu
					aL = ct
					aM = ce
					aN = cf
					aO = cy
					bZ = dp
					continue
				}
				break
				break
			}
			dq = di + -1
			if dq != 0 {
				bY = bY + 72
				di = dq
				continue
			}
			break
			break
		}
		eu = *(*int64)(unsafe.Add(a, uint32(b)+576))
		ev = *(*int64)(unsafe.Add(a, uint32(b)+568))
		ew = *(*int64)(unsafe.Add(a, uint32(b)+560))
		ex = *(*int64)(unsafe.Add(a, uint32(b)+552))
		ey = *(*int64)(unsafe.Add(a, uint32(b)+544))
		ez = *(*int64)(unsafe.Add(a, uint32(b)+536))
		eA = *(*int64)(unsafe.Add(a, uint32(b)+528))
		eB = *(*int64)(unsafe.Add(a, uint32(b)+520))
		eC = *(*int64)(unsafe.Add(a, uint32(b)+512))
		cz = eu
		cA = ev
		cB = ew
		cC = ex
		cD = ey
		cE = ez
		cF = eA
		cG = eB
		cH = eC
	}
	dr = 256
	ds = 0
	base.MemoryFill(m, b+dr, ds, dr)
	aa = l2 - dh*72
	if aa == ds {
	} else {
		base.MemoryCopy(m, b+256, l1+l2-aa, aa)
	}
	dt = 256
	gm = 6
	*(*uint8)(unsafe.Add(a, uint32(b+dt+aa))) = uint8(gm)
	eD = *(*int64)(unsafe.Add(a, uint32(b)+448))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+440))
	eF = *(*int64)(unsafe.Add(a, uint32(b)+432))
	eG = *(*int64)(unsafe.Add(a, uint32(b)+424))
	eH = *(*int64)(unsafe.Add(a, uint32(b)+416))
	eI = *(*int64)(unsafe.Add(a, uint32(b)+408))
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+392))
	eL = *(*int64)(unsafe.Add(a, uint32(b)+384))
	eM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	eN = *(*int64)(unsafe.Add(a, uint32(b)+368))
	eO = *(*int64)(unsafe.Add(a, uint32(b)+360))
	eP = *(*int64)(unsafe.Add(a, uint32(b)+352))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	eR = *(*int64)(unsafe.Add(a, uint32(b)+336))
	eS = *(*int64)(unsafe.Add(a, uint32(b)+328))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+256))
	eU = *(*int64)(unsafe.Add(a, uint32(b)+264))
	eV = *(*int64)(unsafe.Add(a, uint32(b)+272))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+280))
	eX = *(*int64)(unsafe.Add(a, uint32(b)+288))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+296))
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e1 ^ cz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e0 ^ cA
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eZ ^ cB
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eY ^ cC
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eX ^ cD
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eW ^ cE
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eV ^ cF
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eU ^ cG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eT ^ cH
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eS ^ e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eR ^ e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eQ ^ e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = eP ^ e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eO ^ e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eN ^ e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eM ^ e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = eL ^ e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = eK ^ fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = eJ ^ fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = eI ^ fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eH ^ fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = eG ^ fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eF ^ ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eE ^ fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eD ^ fh
	du = 0
	base.MemoryFill(m, b, du, dt)
	dv = 128
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(dv)
	g = b + 512
	fi = *(*int64)(unsafe.Add(a, uint32(b+48)))
	fj = *(*int64)(unsafe.Add(a, uint32(b+56)))
	fk = *(*int64)(unsafe.Add(a, uint32(b+64)))
	fl = *(*int64)(unsafe.Add(a, uint32(b+72)))
	fm = *(*int64)(unsafe.Add(a, uint32(b+80)))
	fn = *(*int64)(unsafe.Add(a, uint32(b+88)))
	fo = *(*int64)(unsafe.Add(a, uint32(b+96)))
	fp = *(*int64)(unsafe.Add(a, uint32(b+104)))
	fq = *(*int64)(unsafe.Add(a, uint32(b+112)))
	fr = *(*int64)(unsafe.Add(a, uint32(b+120)))
	fs = *(*int64)(unsafe.Add(a, uint32(b+dv)))
	ft = *(*int64)(unsafe.Add(a, uint32(b+136)))
	fu = *(*int64)(unsafe.Add(a, uint32(b+144)))
	fv = *(*int64)(unsafe.Add(a, uint32(b+152)))
	fw = *(*int64)(unsafe.Add(a, uint32(b+160)))
	fx = *(*int64)(unsafe.Add(a, uint32(b+168)))
	fy = *(*int64)(unsafe.Add(a, uint32(b+176)))
	fz = *(*int64)(unsafe.Add(a, uint32(b+184)))
	fA = *(*int64)(unsafe.Add(a, uint32(b+192)))
	fB = *(*int64)(unsafe.Add(a, uint32(b+40)))
	fC = *(*int64)(unsafe.Add(a, uint32(b+32)))
	fD = *(*int64)(unsafe.Add(a, uint32(b+24)))
	fE = *(*int64)(unsafe.Add(a, uint32(b+16)))
	fF = *(*int64)(unsafe.Add(a, uint32(b+8)))
	fG = *(*int64)(unsafe.Add(a, uint32(b)))
	fH = *(*int64)(unsafe.Add(a, uint32(g)))
	cI = fG ^ fH
	*(*int64)(unsafe.Add(a, uint32(g))) = cI
	n = b + 520
	fI = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = fF ^ fI
	o = b + 528
	fJ = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(o))) = fE ^ fJ
	p = b + 536
	fK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = fD ^ fK
	q = b + 544
	fL = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(q))) = fC ^ fL
	F = b + 552
	fM = *(*int64)(unsafe.Add(a, uint32(F)))
	cJ = fB ^ fM
	*(*int64)(unsafe.Add(a, uint32(F))) = cJ
	ab = b + 704
	fN = *(*int64)(unsafe.Add(a, uint32(ab)))
	ac = b + 696
	fO = *(*int64)(unsafe.Add(a, uint32(ac)))
	ad = b + 688
	fP = *(*int64)(unsafe.Add(a, uint32(ad)))
	ae = b + 680
	fQ = *(*int64)(unsafe.Add(a, uint32(ae)))
	af = b + 672
	fR = *(*int64)(unsafe.Add(a, uint32(af)))
	ag = b + 664
	fS = *(*int64)(unsafe.Add(a, uint32(ag)))
	ah = b + 656
	fT = *(*int64)(unsafe.Add(a, uint32(ah)))
	ai = b + 648
	fU = *(*int64)(unsafe.Add(a, uint32(ai)))
	aj = b + 640
	fV = *(*int64)(unsafe.Add(a, uint32(aj)))
	ak = b + 632
	fW = *(*int64)(unsafe.Add(a, uint32(ak)))
	al = b + 624
	fX = *(*int64)(unsafe.Add(a, uint32(al)))
	am = b + 616
	fY = *(*int64)(unsafe.Add(a, uint32(am)))
	an = b + 608
	fZ = *(*int64)(unsafe.Add(a, uint32(an)))
	ao = b + 600
	f0 = *(*int64)(unsafe.Add(a, uint32(ao)))
	ap = b + 592
	f1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	aq = b + 584
	f2 = *(*int64)(unsafe.Add(a, uint32(aq)))
	ar = b + 576
	f3 = *(*int64)(unsafe.Add(a, uint32(ar)))
	as = b + 568
	f4 = *(*int64)(unsafe.Add(a, uint32(as)))
	at = b + 560
	f5 = *(*int64)(unsafe.Add(a, uint32(at)))
	be = fj ^ f4
	bf = fk ^ f3
	bg = fl ^ f2
	bh = fm ^ f1
	bi = fn ^ f0
	bj = fo ^ fZ
	bk = fp ^ fY
	bl = fq ^ fX
	bm = fr ^ fW
	bn = fs ^ fV
	bo = ft ^ fU
	bp = fu ^ fT
	bq = fv ^ fS
	br = fw ^ fR
	bs = fx ^ fQ
	bt = fy ^ fP
	bu = fz ^ fO
	bv = fA ^ fN
	bw = cJ
	bx = fi ^ f5
	by = cI
	b0 = du
	for {
		cK = *(*int64)(unsafe.Add(a, uint32(q)))
		cL = bg ^ cK ^ bl ^ bq ^ bv
		cM = *(*int64)(unsafe.Add(a, uint32(n)))
		cN = bx ^ cM ^ bi ^ bn ^ bs
		y = 1
		z = cL ^ base.I64_rotl(cN, y)
		*(*int64)(unsafe.Add(a, uint32(af))) = z ^ br
		*(*int64)(unsafe.Add(a, uint32(ak))) = z ^ bm
		*(*int64)(unsafe.Add(a, uint32(ap))) = z ^ bh
		*(*int64)(unsafe.Add(a, uint32(F))) = z ^ bw
		*(*int64)(unsafe.Add(a, uint32(g))) = z ^ by
		cO = *(*int64)(unsafe.Add(a, uint32(o)))
		cP = be ^ cO ^ bj ^ bo ^ bt
		cQ = bw ^ by ^ bh ^ bm ^ br
		A = base.I64_rotl(cP, y) ^ cQ
		*(*int64)(unsafe.Add(a, uint32(ae))) = A ^ bs
		*(*int64)(unsafe.Add(a, uint32(aj))) = A ^ bn
		*(*int64)(unsafe.Add(a, uint32(ao))) = A ^ bi
		*(*int64)(unsafe.Add(a, uint32(at))) = A ^ bx
		cR = A ^ cM
		*(*int64)(unsafe.Add(a, uint32(n))) = cR
		cS = *(*int64)(unsafe.Add(a, uint32(p)))
		cT = bf ^ cS ^ bk ^ bp ^ bu
		B = base.I64_rotl(cT, y) ^ cN
		*(*int64)(unsafe.Add(a, uint32(ad))) = B ^ bt
		*(*int64)(unsafe.Add(a, uint32(ai))) = B ^ bo
		*(*int64)(unsafe.Add(a, uint32(an))) = B ^ bj
		*(*int64)(unsafe.Add(a, uint32(as))) = B ^ be
		*(*int64)(unsafe.Add(a, uint32(o))) = B ^ cO
		C = base.I64_rotl(cL, y) ^ cP
		*(*int64)(unsafe.Add(a, uint32(ac))) = C ^ bu
		*(*int64)(unsafe.Add(a, uint32(ah))) = C ^ bp
		*(*int64)(unsafe.Add(a, uint32(am))) = C ^ bk
		*(*int64)(unsafe.Add(a, uint32(ar))) = C ^ bf
		*(*int64)(unsafe.Add(a, uint32(p))) = C ^ cS
		D = cT ^ base.I64_rotl(cQ, y)
		*(*int64)(unsafe.Add(a, uint32(q))) = cK ^ D
		*(*int64)(unsafe.Add(a, uint32(aq))) = D ^ bg
		*(*int64)(unsafe.Add(a, uint32(al))) = D ^ bl
		*(*int64)(unsafe.Add(a, uint32(ag))) = D ^ bq
		*(*int64)(unsafe.Add(a, uint32(ab))) = bv ^ D
		r = -96
		cU = cR
		for {
			gn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
			dw = 3
			dx = g + gn<<(uint(dw)%32)
			f6 = *(*int64)(unsafe.Add(a, uint32(dx)))
			f7 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[106]))))
			*(*int64)(unsafe.Add(a, uint32(dx))) = base.I64_rotl(cU, f7)
			gp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
			dy = g + gp<<(uint(dw)%32)
			f8 = *(*int64)(unsafe.Add(a, uint32(dy)))
			f9 = int64(*(*uint32)(unsafe.Add(a, uint32(r)+uint32(_consts[108]))))
			*(*int64)(unsafe.Add(a, uint32(dy))) = base.I64_rotl(f6, f9)
			dz = r + 8
			if dz != 0 {
				r = dz
				cU = f8
				continue
			}
			break
			break
		}
		bz = *(*int64)(unsafe.Add(a, uint32(q)))
		bA = *(*int64)(unsafe.Add(a, uint32(n)))
		bB = *(*int64)(unsafe.Add(a, uint32(g)))
		d = -1
		*(*int64)(unsafe.Add(a, uint32(q))) = bz ^ bA&(bB^d)
		bC = *(*int64)(unsafe.Add(a, uint32(p)))
		*(*int64)(unsafe.Add(a, uint32(p))) = bB&(bz^d) ^ bC
		bD = *(*int64)(unsafe.Add(a, uint32(o)))
		*(*int64)(unsafe.Add(a, uint32(o))) = bz&(bC^d) ^ bD
		*(*int64)(unsafe.Add(a, uint32(n))) = bA ^ bC&(bD^d)
		bE = *(*int64)(unsafe.Add(a, uint32(as)))
		bF = *(*int64)(unsafe.Add(a, uint32(at)))
		bG = *(*int64)(unsafe.Add(a, uint32(F)))
		cV = bE&(bF^d) ^ bG
		*(*int64)(unsafe.Add(a, uint32(F))) = cV
		bH = *(*int64)(unsafe.Add(a, uint32(ar)))
		cW = bF ^ bH&(bE^d)
		*(*int64)(unsafe.Add(a, uint32(at))) = cW
		bI = *(*int64)(unsafe.Add(a, uint32(aq)))
		cX = bE ^ bI&(bH^d)
		*(*int64)(unsafe.Add(a, uint32(as))) = cX
		cY = bH ^ bG&(bI^d)
		*(*int64)(unsafe.Add(a, uint32(ar))) = cY
		cZ = bI ^ bF&(bG^d)
		*(*int64)(unsafe.Add(a, uint32(aq))) = cZ
		bJ = *(*int64)(unsafe.Add(a, uint32(an)))
		bK = *(*int64)(unsafe.Add(a, uint32(am)))
		bL = *(*int64)(unsafe.Add(a, uint32(al)))
		bM = *(*int64)(unsafe.Add(a, uint32(ao)))
		bN = *(*int64)(unsafe.Add(a, uint32(ap)))
		c0 = bL ^ bM&(bN^d)
		*(*int64)(unsafe.Add(a, uint32(al))) = c0
		c1 = bK ^ bN&(bL^d)
		*(*int64)(unsafe.Add(a, uint32(am))) = c1
		c2 = bJ ^ bL&(bK^d)
		*(*int64)(unsafe.Add(a, uint32(an))) = c2
		c3 = bM ^ bK&(bJ^d)
		*(*int64)(unsafe.Add(a, uint32(ao))) = c3
		c4 = bN ^ bJ&(bM^d)
		*(*int64)(unsafe.Add(a, uint32(ap))) = c4
		bO = *(*int64)(unsafe.Add(a, uint32(ai)))
		bP = *(*int64)(unsafe.Add(a, uint32(ah)))
		bQ = *(*int64)(unsafe.Add(a, uint32(ag)))
		bR = *(*int64)(unsafe.Add(a, uint32(aj)))
		bS = *(*int64)(unsafe.Add(a, uint32(ak)))
		c5 = bQ ^ bR&(bS^d)
		*(*int64)(unsafe.Add(a, uint32(ag))) = c5
		c6 = bP ^ bS&(bQ^d)
		*(*int64)(unsafe.Add(a, uint32(ah))) = c6
		c7 = bO ^ bQ&(bP^d)
		*(*int64)(unsafe.Add(a, uint32(ai))) = c7
		c8 = bR ^ bP&(bO^d)
		*(*int64)(unsafe.Add(a, uint32(aj))) = c8
		c9 = bS ^ bO&(bR^d)
		*(*int64)(unsafe.Add(a, uint32(ak))) = c9
		bT = *(*int64)(unsafe.Add(a, uint32(ad)))
		bU = *(*int64)(unsafe.Add(a, uint32(ac)))
		bV = *(*int64)(unsafe.Add(a, uint32(ab)))
		bW = *(*int64)(unsafe.Add(a, uint32(ae)))
		bX = *(*int64)(unsafe.Add(a, uint32(af)))
		da = bV ^ bW&(bX^d)
		*(*int64)(unsafe.Add(a, uint32(ab))) = da
		db = bU ^ bX&(bV^d)
		*(*int64)(unsafe.Add(a, uint32(ac))) = db
		dc = bT ^ bV&(bU^d)
		*(*int64)(unsafe.Add(a, uint32(ad))) = dc
		dd = bW ^ bU&(bT^d)
		*(*int64)(unsafe.Add(a, uint32(ae))) = dd
		de = bX ^ bT&(bW^d)
		*(*int64)(unsafe.Add(a, uint32(af))) = de
		ga = *(*int64)(unsafe.Add(a, uint32(b0<<3)+uint32(_consts[105])))
		df = bB ^ (bD&(bA^d) ^ ga)
		*(*int64)(unsafe.Add(a, uint32(g))) = df
		dA = b0 + 1
		if dA != 24 {
			be = cX
			bf = cY
			bg = cZ
			bh = c4
			bi = c3
			bj = c2
			bk = c1
			bl = c0
			bm = c9
			bn = c8
			bo = c7
			bp = c6
			bq = c5
			br = de
			bs = dd
			bt = dc
			bu = db
			bv = da
			bw = cV
			bx = cW
			by = df
			b0 = dA
			continue
		}
		break
		break
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gi
	m.G0 = b + 720
	return
}
func Fn8848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, ad, b, c, ae, h, af, j, z, ag, A, ah, B, C, ai, D int32
	var o, aj, ak, al, p, u, am, an, ao, i, E, ap, k, F, aq, G int32
	var ar, H, I, as, J, q, at, au, av, r, v, aw, ax, s, l, ay int32
	var az, aA, aB, aC, K, aD, g, L, N, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, O, P, w, Q, R, S, T, U, V, W, X, Y, aO int32
	var aP, aQ, n, aR, d, aS, e, x, y, Z, aa, aT, aU, aV, aW, aX int32
	var t int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh, ab, bi, bj, bk, bl, ac, bm, bn int64
	_, _ = ah, ar
	f = 0
	ad = m.G0
	b = ad - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = b + 88
	af = m.G0
	j = af - 48
	m.G0 = j
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	if z == f {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	u = f
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	m.G0 = j + 48
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 1 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if ae == ao {
		goto l
	}
	i = b + 88
	E = 0
	ap = m.G0
	k = ap - 48
	m.G0 = k
	F = *(*int32)(unsafe.Add(a, _consts[109]))
	if F == E {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	v = E
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	m.G0 = k + 48
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 1 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	s = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = l + 1
	if l == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, s)
	a = m.M
a:
	Fn8852(m, b, l1)
	a = m.M
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if ay == 0 {
		goto o
	}
	n = b
p:
	ba = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bd
	t = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 160
	return
j:
	ag = *(*int32)(unsafe.Add(a, _consts[109]))
	if ag != 0 {
		goto f
	}
	A = Fn882(m, 16987679, 1)
	a = m.M
	if A == 0 {
		goto f
	}
	ah = 0
	B = *(*int32)(unsafe.Add(a, _consts[109]))
	if B != 0 {
		goto q
	}
	C = A
r:
	*(*int32)(unsafe.Add(a, _consts[109])) = C
f:
	ai = 0
	D = *(*int32)(unsafe.Add(a, _consts[109]))
	if D == ai {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	u = 0
	goto d
q:
	C = B
	goto r
s:
	o = Fn4125(m)
	a = m.M
	if o == 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ak = *(*int32)(unsafe.Add(a, _consts[110]))
	if ak == 2 {
		goto u
	}
	Fn8564(m, j+47)
	a = m.M
u:
	al = *(*int32)(unsafe.Add(a, _consts[111]))
	if aj == al {
		goto v
	}
	Fn8565(m, j+8, o)
	a = m.M
w:
	p = j + 8
	aY = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = a1
	u = 1
	goto d
v:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8566(m, j+8)
	a = m.M
	goto w
c:
	Z = 8
	aa = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA<<(uint(Z)%32) | aB | az<<(uint(aa)%32) | aC<<24
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aT)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+17)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aV<<(uint(Z)%32) | aW<<(uint(aa)%32) | aX
	t = K
	goto b
g:
	x = l1
	y = 0
	goto c
x:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP
	t = 0
	goto b
y:
	Fn8544(m, 19764928)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bl
	aS = m.G0
	e = aS - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(e))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 128
	ac = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ac)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ac)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	be = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	aR = m.G0
	d = aR - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 128
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ab)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ab)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+2))
	Fn9189(m, b+40, l1, l1)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aQ == 0 {
		goto x
	}
	n = b + 40
	goto p
l:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	K = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aD == K {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g == 20198636 {
		goto g
	}
	if g == 0 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	Fn9190(m, b+88, b+84, l1)
	a = m.M
	N = 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE != N {
		goto A
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a7
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+107)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	w = l1
	Q = N
	R = aG
	S = aH
	T = aI
	U = aJ
	V = aK
	W = aL
B:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto h
	}
	Fn2144(m, g)
	a = m.M
h:
	switch Q {
	case 0:
		goto C
	default:
	case 2:
		x = w
		y = 0
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aO
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = a9
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	t = 1
	goto b
m:
	aq = *(*int32)(unsafe.Add(a, _consts[109]))
	if aq != 0 {
		goto i
	}
	G = Fn882(m, 16987679, 1)
	a = m.M
	if G == 0 {
		goto i
	}
	ar = 0
	H = *(*int32)(unsafe.Add(a, _consts[109]))
	if H != 0 {
		goto D
	}
	I = G
E:
	*(*int32)(unsafe.Add(a, _consts[109])) = I
i:
	as = 0
	J = *(*int32)(unsafe.Add(a, _consts[109]))
	if J == as {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	v = 0
	goto e
D:
	I = H
	goto E
F:
	q = Fn4125(m)
	a = m.M
	if q == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, _consts[110]))
	if au == 2 {
		goto H
	}
	Fn8564(m, k+47)
	a = m.M
H:
	av = *(*int32)(unsafe.Add(a, _consts[111]))
	if at == av {
		goto I
	}
	Fn8565(m, k+8, q)
	a = m.M
J:
	r = k + 8
	a2 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = a5
	v = 1
	goto e
I:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	Fn8566(m, k+8)
	a = m.M
	goto J
A:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aM == 1 {
		goto K
	}
	O = l1
	P = 2
L:
	w = O
	Q = P
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	goto B
K:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	O = aN
	P = 0
	goto L
C:
	x = w
	y = 1
	goto c
}
func Fn8861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, af, b, D, E, F, e, ag, t, u, ah, g, ai, G, l, i int32
	var H, j, aj, I, v, c, J, ak, al, am, an, ao, ap, aq, ar, d int32
	var as, k, h, w, K, x, y, f, at, au, av, z, L, A, N, O int32
	var P, aw, ax, Q, R, S, T, ay, U, V, n, W, o, X, p, Y int32
	var q, Z, r, aa, az, aA, aB, aC, aD, s, ab, ac int32
	var ad, ae, B, aE, aF, aG, aH, aI, aJ, aK, aL int64
	C = 0
	ad = 0
	af = m.G0
	b = af - 176
	m.G0 = b
	D = -2147483648
	E = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if E < C {
		goto k
	}
	F = 2
l:
	switch F {
	default:
		u = D
		B = ad
	case 1:
		goto m
	case 2:
		goto n
	}
b:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+156)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if g != 0 {
		goto o
	}
	v = 4
c:
	c = l1 + 8
	J = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+196)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+195)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+194)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+193)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+192)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+199)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != J {
		goto p
	}
	d = b + 8
	as = m.G0
	k = as - 16
	m.G0 = k
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		goto q
	}
	w = 0
	Q = w
	R = 19767288
	S = w
	T = w
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	aI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aL
	m.G0 = k + 16
	U = J
	V = C
s:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if W < 1073741824 {
		goto t
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= X {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= Y {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	if q == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= Z {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Z + 1
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if r == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= aa {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
h:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+216)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+136)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+197)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+198)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+200)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	if s == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= ab {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = u
	*(*uint8)(unsafe.Add(a, uint32(l0)+207)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(l0)+156)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+204)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(l0)+203)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(l0)+202)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(l0)+201)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(l0)+200)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l0))) = U
	ac = 8
	base.MemoryCopy(m, l0+ac, b+ac, int32(128))
	*(*uint8)(unsafe.Add(a, uint32(l0)+208)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(l0)+205)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = n
	*(*uint8)(unsafe.Add(a, uint32(l0)+209)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(l0)+206)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = q
	m.G0 = b + 176
	return
t:
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	goto d
u:
	Fn8571(m, 4, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8571(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if e != 0 {
		goto w
	}
	ae = 1
x:
	u = e
	B = base.I64_extend_i32_u(e)<<32 | ae
	goto b
m:
	u = -2147483647
	B = ad
	goto b
k:
	F = E ^ D
	goto l
w:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	t = Fn12723(m, e)
	a = m.M
	if t == 0 {
		goto v
	}
	if e == 0 {
		goto y
	}
	base.MemoryCopy(m, t, ag, e)
y:
	ae = base.I64_extend_i32_u(t)
	goto x
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	G = g * 36
	l = Fn12723(m, G)
	a = m.M
	if l == 0 {
		goto u
	}
	i = 0
	H = g
z:
	if g*36 == i {
		v = l
		goto c
	}
	Fn8902(m, b+140, ai+i)
	a = m.M
	j = l + i
	aj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aj
	aE = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(j))) = aH
	I = H + -1
	if I != 0 {
		i = i + 36
		H = I
		goto z
	}
	v = l
	goto c
p:
	base.MemoryCopy(m, b+8, c, int32(128))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = 0
	V = ay
	goto s
j:
	Fn8571(m, 8, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19643026, 57, 19643056)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	K = h + 1
	if 536870911 < uint32(K) {
		goto a
	}
	x = K << 3
	y = h + 9
	f = x + y
	if uint32(f) < uint32(x) {
		goto a
	}
	if 2147483640 < uint32(f) {
		goto a
	}
	if f != 0 {
		goto A
	}
	L = 8
B:
	A = L + x
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto C
	}
	base.MemoryCopy(m, A, N, y)
C:
	O = h<<3 + 8
	if O == 0 {
		goto D
	}
	P = (h ^ -1) << 3
	base.MemoryCopy(m, A+P, N+P, O)
D:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = h
	R = A
	S = ax
	T = aw
	goto r
A:
	if 7 < uint32(f) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	at = Fn12730(m, k+12, 8, f)
	a = m.M
	if at != 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = au
F:
	if z == 0 {
		goto j
	}
	L = z
	goto B
E:
	av = Fn12722(m, f)
	a = m.M
	z = av
	goto F
}
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var I, J, b, K, L, l, N, O, d, n, o, P, Q, R, S, p int32
	var q, T, g, U, V, W, r, X, Y, e, s, t, Z, aa, ab, ac int32
	var u, ad, f, ae, h, af, v, w, i, x, y, z, A, B, C, j int32
	var D, ag, c, ah, E, F, G, H int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, aD, k, aE, aF, aG int64
	_, _ = I, U
	I = 0
	J = m.G0
	b = J - 128
	m.G0 = b
	ai = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ai
	K = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 127
	if K == 2 {
		p = 20511204
		goto i
	}
	L = 20511200
	l = b + 112
	N = 0
	O = m.G0
	d = O - 32
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = N
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	aj = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aj
	Q = *(*int32)(unsafe.Add(a, _consts[113]))
	if Q != 2 {
		goto j
	}
	Fn4273(m, o)
	a = m.M
	R = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = n
	S = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if S == R {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = d + 32
	p = 20511204
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9425(m, b+40, q, p)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != 1 {
		goto k
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 128
	return
j:
	Fn8670(m, L, d+8)
	a = m.M
	goto d
l:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	U = 0
	ao = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = ao
	V = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 127
	if V == 2 {
		u = 20511220
		goto m
	}
	W = 20511216
	r = b + 112
	X = 0
	Y = m.G0
	e = Y - 32
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = X
	t = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	Z = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Z
	ap = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ap
	aa = *(*int32)(unsafe.Add(a, _consts[117]))
	if aa != 2 {
		goto n
	}
	Fn4273(m, t)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = s
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if ac == ab {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 32
	u = 20511220
m:
	Fn9425(m, b+40, q, u)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ad != 1 {
		goto o
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B == 0 {
		goto f
	}
	goto a
n:
	Fn8670(m, W, e+8)
	a = m.M
	goto e
f:
	Fn2144(m, g)
	a = m.M
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = 8
	Fn9431(m, b+16, h+j)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aC
	Fn9431(m, b+j, C+j)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aD
	k = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k | base.I64_extend_i32_u(b+88)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k | base.I64_extend_i32_u(b+80)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k | base.I64_extend_i32_u(int32(19607868))
	D = 112
	Fn8591(m, b+D, 16968159, b+40)
	a = m.M
	aE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = aE
	ag = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	c = Fn12723(m, D)
	a = m.M
	if c == 0 {
		goto l
	}
	ah = 37
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	aF = *(*int64)(unsafe.Add(a, uint32(b)+97))
	*(*int64)(unsafe.Add(a, uint32(c)+9)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto g
	}
	Fn2144(m, f)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	goto f
o:
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	Fn9226(m, b+40, b+28, l2, l3)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ae != 1 {
		goto q
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	Fn9226(m, b+40, b+32, l2, l3)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af != 1 {
		goto p
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aB
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w + -1
	if w != v {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+36)))
	Fn8868(m, i+8)
	a = m.M
	if i == -1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x + -1
	if x != 1 {
		goto h
	}
	Fn12725(m, i)
	a = m.M
h:
	goto c
	goto c
}
func Fn9698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aN, b, G, S, f, H, aO, h, I, aP, aQ, aR, T, U, i, aS int32
	var V, W, aT, X, aU, Y, Z, aV, aa, ab, ac, aW, q, ad, ae, af int32
	var u, v, r, aX, ag, aY, aZ, ah, j, a0, a1, a2, a3, k, ai, aj int32
	var a4, a5, a6, a7, w, ak, a8, al, d, a9, l, x, am, an, ao, n int32
	var ap, J, ba, s, y, z, bb, aq, ar, as, g, K, A, L, B, e int32
	var bc, c, bd, be, C, bf, at, au, N, bg, bh, av, aw, ax, ay, o int32
	var az, O, bi, t, D, E, bj, aA, aB, aC, p, P, bk, F, bl, aD int32
	var bm, bn, bo, aE, aF, aG, aH, aI, aJ, aK int32
	var bp, bq, br, bs, aL, bt, bu, bv, bw, bx, Q, by, bz, bA, bB, bC int64
	var bD, aM, bE, R, bF int64
	_ = aV
	aN = m.G0
	b = aN - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19591416
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19591771
	if l1 == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = 0
	f = Fn3050(m, 19591416, 13, 1, S, S)
	a = m.M
	if f == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 64
	aO = m.G0
	h = aO - 16
	m.G0 = h
	I = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if I == 20193232 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if aP&536870912 != 0 {
		goto c
	}
	aQ = Fn2627(m, I, 20193232)
	a = m.M
	if aQ != 0 {
		goto c
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	r = -1
f:
	m.G0 = h + 16
	if r < 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r != 0 {
		goto o
	}
	ag = 0
p:
	g = ag
g:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		L = K
		goto h
	}
	A = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		L = A
		goto h
	}
	Fn2144(m, f)
	a = m.M
	L = A
h:
	if 0 <= r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	B = b + 32
	bu = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
a:
	m.G0 = b + 128
	return
r:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aL = base.I64_extend_i32_u(int32(4606)) << 32
	an = 8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL | base.I64_extend_i32_u(b+an)
	ao = 16
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL | base.I64_extend_i32_u(b+ao)
	n = l0 + an
	ap = 16787275
	J = b + 64
	ba = m.G0
	s = ba - ao
	m.G0 = s
	if J&1 == 0 {
		goto t
	}
	y = Fn12722(m, 8)
	a = m.M
	if y == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = int32(uint32(J) >> 1)
	aq = 19578072
	ar = y
v:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(as)
	m.G0 = s + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
n:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = aZ + 88
	j = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	if j == 0 {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a1 == 2 {
		goto x
	}
	a2 = 0
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	ai = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = a2
	aj = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b + 127
	a4 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a4 != 2 {
		goto y
	}
	Fn4273(m, aj)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = ai
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if a6 == a5 {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = k + 16
x:
	a7 = *(*int32)(unsafe.Add(a, _consts[111]))
	if a0 == a7 {
		goto s
	}
	w = b + 32
	ak = 0
	a8 = m.G0
	al = 48
	d = a8 - al
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ak)
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a9)
	Fn11411(m, d+36, d+47)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(w))) = bs
	m.G0 = d + al
	g = j
	goto g
c:
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 20225472 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if T != -1 {
		ac = T
		goto j
	}
z:
	U = Fn2165(m, f)
	a = m.M
	if U != -1 {
		ac = U
		goto j
	}
	i = Fn4125(m)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	if aS == V {
		goto A
	}
	Fn4105(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	r = -1
	goto f
j:
	aW = Fn1781(m, G, f, ac, h+12)
	a = m.M
	if aW != -3 {
		goto B
	}
	u = 0
	v = -1
e:
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	r = v
	goto f
A:
	W = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if W != 20193232 {
		goto C
	}
	Y = 17036955
	Z = V
D:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	aV = Fn4103(m, Z, Y, h)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
C:
	aT = Fn2627(m, W, 20193232)
	a = m.M
	if aT != 0 {
		goto E
	}
	X = 17036996
F:
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = X
	Z = aU
	goto D
E:
	X = 17036955
	goto F
B:
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if q == 0 {
		ad = 0
		u = ad
		v = ad
		goto e
	}
	ae = 1
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		u = q
		v = ae
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = af + 1
	u = q
	v = ae
	goto e
o:
	ag = aX
	goto p
w:
	l = b + 32
	x = Fn12722(m, 8)
	a = m.M
	if x != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11406(m, k+4)
	a = m.M
	goto i
H:
	g = j
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(x))) = 19765396
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+28)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(am)
	goto H
I:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8591(m, s+4, ap, J)
	a = m.M
	z = Fn12722(m, 12)
	a = m.M
	if z == 0 {
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bb
	bt = *(*int64)(unsafe.Add(a, uint32(s)+4))
	*(*int64)(unsafe.Add(a, uint32(z))) = bt
	aq = 19577000
	ar = z
	goto v
q:
	if g == 0 {
		goto J
	}
	if g != 20198636 {
		goto K
	}
	av = 0
	aw = L
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av
	aI = 0
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto a
N:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 19581952
	R = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R | base.I64_extend_i32_u(b+104)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R | base.I64_extend_i32_u(b+16)
	Fn8591(m, b+112, 16779125, b+64)
	a = m.M
	F = Fn12723(m, 12)
	a = m.M
	if F == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bl
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(F))) = bF
	if bk == 0 {
		goto b
	}
	if P == 0 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD == 0 {
		goto P
	}
	m.T0[aD].(func(*base.Module, int32))(m, P)
	a = m.M
P:
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bm != 0 {
		Fn12726(m, P)
		a = m.M
	}
b:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aH
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aG)
	aI = aH
	goto M
J:
	aM = base.I64_extend_i32_u(int32(4606)) << 32
	ax = 8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM | base.I64_extend_i32_u(b+ax)
	ay = 16
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM | base.I64_extend_i32_u(b+ay)
	o = l0 + ax
	az = 16787275
	O = b + 64
	bi = m.G0
	t = bi - ay
	m.G0 = t
	if O&1 == 0 {
		goto Q
	}
	D = Fn12722(m, 8)
	a = m.M
	if D == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = az
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = int32(uint32(O) >> 1)
	aA = 19578072
	aB = D
S:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aC)
	m.G0 = t + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
K:
	e = b + 64
	bc = m.G0
	c = bc - 80
	m.G0 = c
	Fn9706(m, c+8, g)
	a = m.M
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	by = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if by != 1 {
		goto T
	}
	bz = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bB
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Q
	N = 1
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	m.G0 = c + 80
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bg != 0 {
		goto N
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	av = 1
	aw = bh
	goto L
U:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn8600(m, 20089860, 55, c+79, 19765504, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if !(4294967295 < uint64(Q)) {
		*(*uint32)(unsafe.Add(a, uint32(e)+4)) = uint32(Q)
		N = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 64
	bd = Fn8815(m, c+8, 19642000, 38)
	a = m.M
	if bd != 0 {
		goto V
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = be
	bC = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bC
	C = Fn12722(m, 12)
	a = m.M
	if C == 0 {
		goto U
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bf
	bD = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(C))) = bD
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 19765956
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	au = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(at)
	N = au
	goto k
W:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn8591(m, t+4, az, O)
	a = m.M
	E = Fn12722(m, 12)
	a = m.M
	if E == 0 {
		goto W
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bj
	bE = *(*int64)(unsafe.Add(a, uint32(t)+4))
	*(*int64)(unsafe.Add(a, uint32(E))) = bE
	aA = 19577000
	aB = E
	goto S
O:
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[114]))
	if !(bn < bo) {
		Fn8601(m, p)
		a = m.M
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
}
func Fn9851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, f, j, x, k, y, n, z, l, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, g, o, O, P, Q, R, S, T, d int32
	var U, V, W, p, c, X, h, Y, q, r, s, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, t, al, am, an, ao, ap, u, aq, ar int32
	var as, at, i, au, av, v, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, e int32
	var aJ, aK, aL int64
	w = m.G0
	b = w - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19612528, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = 1
	if y != 0 {
		d = n
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if z&128 != 0 {
		goto e
	}
	l = 1
	A = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630303, 3)
	a = m.M
	if A != 0 {
		d = l
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, 19595868, 6)
	a = m.M
	if E != 0 {
		d = l
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19776222, 2)
	a = m.M
	if I != 0 {
		d = l
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if J != 0 {
		goto f
	}
	K = Fn8815(m, l1, 19642217, 5)
	a = m.M
	d = K
a:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	V = Fn8678(m, b+8, 19611613, 11, f, 4843)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if W != 0 {
		e = n
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(V)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if X&128 != 0 {
		goto g
	}
	h = 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p & h
	if q != 0 {
		goto h
	}
	r = 19630303
i:
	if q != 0 {
		goto j
	}
	s = 3
k:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, r, s)
	a = m.M
	if ab != 0 {
		e = h
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19600308, 17)
	a = m.M
	if af != 0 {
		e = h
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, 19776222, 2)
	a = m.M
	if aj != 0 {
		e = h
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	al = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[118])))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[119]))))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, ak, al, am)
	a = m.M
	if ap == 0 {
		goto c
	}
	e = h
b:
	m.G0 = b + 48
	return e
e:
	N = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630306, 3)
	a = m.M
	if N != 0 {
		d = 1
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	o = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	O = Fn9216(m, o, 19595868, 6)
	a = m.M
	if O != 0 {
		d = g
		goto a
	}
	P = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if P != 0 {
		d = g
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if Q != 1 {
		goto l
	}
	R = Fn8815(m, b+32, 19642222, 4)
	a = m.M
	if R == 0 {
		goto d
	}
	d = g
	goto a
f:
	L = Fn8815(m, l1, 19642222, 4)
	a = m.M
	d = L
	goto a
d:
	T = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	d = T
	goto a
l:
	S = Fn8815(m, b+32, 19642217, 5)
	a = m.M
	if S != 0 {
		d = g
		goto a
	}
	goto d
c:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aA&128 != 0 {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 19630533, 2)
	a = m.M
	e = aE
	goto b
g:
	u = 1
	if p&u != 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 19630306, 3)
	a = m.M
	if at != 0 {
		e = u
		goto b
	}
n:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	aL = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	au = Fn9216(m, b+32, 19600308, 17)
	a = m.M
	if au != 0 {
		e = i
		goto b
	}
	av = Fn9216(m, b+32, 19776222, 2)
	a = m.M
	if av != 0 {
		e = i
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+37)))
	aw = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[120])))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[121]))))
	ay = Fn9216(m, b+32, aw, ax)
	a = m.M
	if ay != 0 {
		e = i
		goto b
	}
	az = Fn9216(m, b+32, 19630309, 2)
	a = m.M
	if az != 0 {
		e = 1
		goto b
	}
	goto c
h:
	r = 19774836
	goto i
j:
	s = 2
	goto k
m:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 19774971, 1)
	a = m.M
	e = aI
	goto b
}
func Fn9852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, f, j, B, k, C, n, D, l, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, g, o, S, T, U, V, W, X, d int32
	var Y, Z, aa, p, c, ab, h, ac, q, r, s, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, t, u, v, ap, aq, ar, w, as, at int32
	var au, av, i, aw, ax, x, y, z, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, e int32
	var aJ, aK, aL int64
	A = m.G0
	b = A - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19612554, 13)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = 1
	if C != 0 {
		d = n
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto e
	}
	l = 1
	E = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630303, 3)
	a = m.M
	if E != 0 {
		d = l
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19595868, 6)
	a = m.M
	if I != 0 {
		d = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19776222, 2)
	a = m.M
	if N != 0 {
		d = l
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if O != 0 {
		goto f
	}
	P = Fn8815(m, l1, 19642217, 5)
	a = m.M
	d = P
a:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	Z = Fn8678(m, b+8, 19611613, 11, f, 4844)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aa != 0 {
		e = n
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ab&128 != 0 {
		goto g
	}
	h = 1
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p & h
	if q != 0 {
		goto h
	}
	r = 19630303
i:
	if q != 0 {
		goto j
	}
	s = 3
k:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, r, s)
	a = m.M
	if af != 0 {
		e = h
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, 19600713, 22)
	a = m.M
	if aj != 0 {
		e = h
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, 19776222, 2)
	a = m.M
	if an != 0 {
		e = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+73)))
	if t != 0 {
		goto l
	}
	u = 19618542
m:
	if t != 0 {
		goto n
	}
	v = 8
o:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, u, v)
	a = m.M
	if ar == 0 {
		goto c
	}
	e = h
b:
	m.G0 = b + 48
	return e
e:
	R = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630306, 3)
	a = m.M
	if R != 0 {
		d = 1
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	o = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	S = Fn9216(m, o, 19595868, 6)
	a = m.M
	if S != 0 {
		d = g
		goto a
	}
	T = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if U != 1 {
		goto p
	}
	V = Fn8815(m, b+32, 19642222, 4)
	a = m.M
	if V == 0 {
		goto d
	}
	d = g
	goto a
f:
	Q = Fn8815(m, l1, 19642222, 4)
	a = m.M
	d = Q
	goto a
d:
	X = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	d = X
	goto a
p:
	W = Fn8815(m, b+32, 19642217, 5)
	a = m.M
	if W != 0 {
		d = g
		goto a
	}
	goto d
c:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aA&128 != 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 19630533, 2)
	a = m.M
	e = aE
	goto b
g:
	w = 1
	if p&w != 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, 19630306, 3)
	a = m.M
	if av != 0 {
		e = w
		goto b
	}
r:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	aL = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	aw = Fn9216(m, b+32, 19600713, 22)
	a = m.M
	if aw != 0 {
		e = i
		goto b
	}
	ax = Fn9216(m, b+32, 19776222, 2)
	a = m.M
	if ax != 0 {
		e = i
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+73)))
	if x != 0 {
		goto s
	}
	y = 19618542
t:
	if x != 0 {
		goto u
	}
	z = 8
v:
	ay = Fn9216(m, b+32, y, z)
	a = m.M
	if ay != 0 {
		e = i
		goto b
	}
	az = Fn9216(m, b+32, 19630309, 2)
	a = m.M
	if az != 0 {
		e = 1
		goto b
	}
	goto c
h:
	r = 19774836
	goto i
j:
	s = 2
	goto k
l:
	u = 20107052
	goto m
n:
	v = 5
	goto o
s:
	y = 20107052
	goto t
u:
	z = 5
	goto v
q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 19774971, 1)
	a = m.M
	e = aI
	goto b
}
func Fn9855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, f, j, B, k, C, n, D, l, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, g, o, S, T, U, V, W, X, d int32
	var Y, Z, aa, p, c, ab, h, ac, q, r, s, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, t, u, v, ap, aq, ar, w, as, at int32
	var au, av, i, aw, ax, x, y, z, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, e int32
	var aJ, aK, aL int64
	A = m.G0
	b = A - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19611595, 18)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = 1
	if C != 0 {
		d = n
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if D&128 != 0 {
		goto e
	}
	l = 1
	E = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630303, 3)
	a = m.M
	if E != 0 {
		d = l
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, 19595868, 6)
	a = m.M
	if I != 0 {
		d = l
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, 19776222, 2)
	a = m.M
	if N != 0 {
		d = l
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if O != 0 {
		goto f
	}
	P = Fn8815(m, l1, 19642217, 5)
	a = m.M
	d = P
a:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	Z = Fn8678(m, b+8, 19611613, 11, f, 4848)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if aa != 0 {
		e = n
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if ab&128 != 0 {
		goto g
	}
	h = 1
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p & h
	if q != 0 {
		goto h
	}
	r = 19630303
i:
	if q != 0 {
		goto j
	}
	s = 3
k:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, r, s)
	a = m.M
	if af != 0 {
		e = h
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ag, 19600713, 22)
	a = m.M
	if aj != 0 {
		e = h
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, ak, 19776222, 2)
	a = m.M
	if an != 0 {
		e = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+81)))
	if t != 0 {
		goto l
	}
	u = 19618542
m:
	if t != 0 {
		goto n
	}
	v = 8
o:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, ao, u, v)
	a = m.M
	if ar == 0 {
		goto c
	}
	e = h
b:
	m.G0 = b + 48
	return e
e:
	R = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 19630306, 3)
	a = m.M
	if R != 0 {
		d = 1
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	o = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	S = Fn9216(m, o, 19595868, 6)
	a = m.M
	if S != 0 {
		d = g
		goto a
	}
	T = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	if U != 1 {
		goto p
	}
	V = Fn8815(m, b+32, 19642222, 4)
	a = m.M
	if V == 0 {
		goto d
	}
	d = g
	goto a
f:
	Q = Fn8815(m, l1, 19642222, 4)
	a = m.M
	d = Q
	goto a
d:
	X = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	d = X
	goto a
p:
	W = Fn8815(m, b+32, 19642217, 5)
	a = m.M
	if W != 0 {
		d = g
		goto a
	}
	goto d
c:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aA&128 != 0 {
		goto q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 19630533, 2)
	a = m.M
	e = aE
	goto b
g:
	w = 1
	if p&w != 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, as, 19630306, 3)
	a = m.M
	if av != 0 {
		e = w
		goto b
	}
r:
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(i)
	aL = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 16
	aw = Fn9216(m, b+32, 19600713, 22)
	a = m.M
	if aw != 0 {
		e = i
		goto b
	}
	ax = Fn9216(m, b+32, 19776222, 2)
	a = m.M
	if ax != 0 {
		e = i
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+81)))
	if x != 0 {
		goto s
	}
	y = 19618542
t:
	if x != 0 {
		goto u
	}
	z = 8
v:
	ay = Fn9216(m, b+32, y, z)
	a = m.M
	if ay != 0 {
		e = i
		goto b
	}
	az = Fn9216(m, b+32, 19630309, 2)
	a = m.M
	if az != 0 {
		e = 1
		goto b
	}
	goto c
h:
	r = 19774836
	goto i
j:
	s = 2
	goto k
l:
	u = 20107052
	goto m
n:
	v = 5
	goto o
s:
	y = 20107052
	goto t
u:
	z = 5
	goto v
q:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, 19774971, 1)
	a = m.M
	e = aI
	goto b
}
func Fn10109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var at, be, b, au, av, aw, J, bf, bg, ax, bh, K, q, bi, bj, bk int32
	var bl, bm, bn, ay, az, aA, c, aB, L, aC, r, aD, bo, d, N, aE int32
	var aF, bp, aG, aH, O, P, bq, br, bs, bt, bu, bv, bw, Q, R, S int32
	var s, t, u, bx, e, T, aI, aJ, by, aK, aL, U, V, bz, bA, bB int32
	var bC, bD, aM, bE, l, n, bF, aN, aO, bG, W, v, bH, bI, bJ, f int32
	var w, aP, bK, g, X, aQ, aR, bL, aS, aT, Y, Z, bM, bN, bO, bP int32
	var bQ, bR, x, aa, bS, ab, y, ac, aU, ad, z, ae, A, B, bT, h int32
	var af, aV, aW, bU, aX, aY, ag, ah, bV, bW, bX, bY, aZ, bZ, o, b0 int32
	var a0, a1, b1, ai, C, b2, b3, b4, b5, i, aj, D, a2, b6, j, ak int32
	var a3, a4, b7, a5, a6, al, am, b8, b9, ca, cb, cc, cd, ce, a7, E int32
	var an, ao, F, ap, a8, p, G, H, I, cf, k, aq, a9, ba, cg, bb int32
	var bc, ar, as, ch, ci, cj, ck, cl, cm, bd, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw int64
	at = 0
	be = m.G0
	b = be - 64
	m.G0 = b
	au = l2 << 2
	if l2 == at {
		aA = at
		goto d
	}
	av = 0
	aw = au
	J = l1
m:
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	bg = Fn3114(m, bf, b+4)
	a = m.M
	if bg != 0 {
		goto n
	}
	ax = b + 24
	bh = m.G0
	K = bh - 16
	m.G0 = K
	q = Fn4125(m)
	a = m.M
	if q == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bj = *(*int32)(unsafe.Add(a, _consts[110]))
	if bj == 2 {
		goto p
	}
	Fn8564(m, K+15)
	a = m.M
p:
	bk = *(*int32)(unsafe.Add(a, _consts[111]))
	if bi == bk {
		goto q
	}
	Fn8565(m, ax, q)
	a = m.M
r:
	m.G0 = K + 16
	cq = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cs
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
a:
	m.G0 = b + 64
	return
d:
	c = l2 - base.B2i32(l2 != 0) + l4 + aA + 2
	if c <= -1 {
		goto s
	}
	if c != 0 {
		goto t
	}
	L = 1
u:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if uint32(l4) <= uint32(c) {
		Q = aC
		R = L
		S = c
		goto e
	}
	r = b + 4
	aD = 1
	bo = m.G0
	d = bo - 16
	m.G0 = d
	N = l4 + 0
	if uint32(l4) <= uint32(N) {
		goto v
	}
	aE = 0
	Fn8633(m, aE, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aA = ay
	goto d
n:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = bn + av
	az = aw + -4
	if az != 0 {
		av = ay
		aw = az
		J = J + 4
		goto m
	}
	goto w
q:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8566(m, ax)
	a = m.M
	goto r
f:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cw
	cn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = co
	if bd == 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12726(m, cp)
	a = m.M
	goto a
b:
	if G != p {
		goto g
	}
	H = b + 4
	I = 1
	cf = m.G0
	k = cf - 16
	m.G0 = k
	aq = I + G
	if uint32(I) <= uint32(aq) {
		goto x
	}
	a9 = 0
	Fn8633(m, a9, a9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aB = Fn12723(m, c)
	a = m.M
	if aB == 0 {
		goto y
	}
	L = aB
	goto u
e:
	if l4 == 0 {
		goto z
	}
	base.MemoryCopy(m, R+Q, l3, l4)
z:
	s = Q + l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if S != s {
		aM = R
		goto h
	}
	t = b + 4
	u = 1
	bx = m.G0
	e = bx - 16
	m.G0 = e
	T = u + S
	if uint32(u) <= uint32(T) {
		goto A
	}
	aI = 0
	Fn8633(m, aI, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = bw
	R = bv
	S = bu
	goto e
v:
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aG = 8
	aH = aF << 1
	if uint32(N) < uint32(aH) {
		goto C
	}
	O = N
D:
	if uint32(O) < uint32(aG) {
		goto E
	}
	P = O
F:
	Fn8635(m, d+4, aF, bp, P, aD, aD)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bq != 1 {
		goto G
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, br, bs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	O = aH
	goto D
E:
	P = aG
	goto F
G:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bt
	m.G0 = d + 16
	goto B
h:
	bE = 91
	*(*uint8)(unsafe.Add(a, uint32(aM+s))) = uint8(bE)
	l = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l2 == 0 {
		p = l
		G = n
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	aN = Fn3114(m, bF, b+60)
	a = m.M
	if aN != 0 {
		goto H
	}
	aO = b + 24
	bG = m.G0
	W = bG - 16
	m.G0 = W
	v = Fn4125(m)
	a = m.M
	if v == 0 {
		goto I
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bI = *(*int32)(unsafe.Add(a, _consts[110]))
	if bI == 2 {
		goto J
	}
	Fn8564(m, W+15)
	a = m.M
J:
	bJ = *(*int32)(unsafe.Add(a, _consts[111]))
	if bH == bJ {
		goto K
	}
	Fn8565(m, aO, v)
	a = m.M
L:
	m.G0 = W + 16
	bd = n
	goto f
M:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = bD
	goto h
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = 8
	aL = aJ << 1
	if uint32(T) < uint32(aL) {
		goto N
	}
	U = T
O:
	if uint32(U) < uint32(aK) {
		goto P
	}
	V = U
Q:
	Fn8635(m, e+4, aJ, by, V, u, u)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bz != 1 {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, bA, bB)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	U = aL
	goto O
P:
	V = aK
	goto Q
R:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bC
	m.G0 = e + 16
	goto M
H:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if uint32(n-l) < uint32(f) {
		goto S
	}
	if f != 0 {
		x = l
		aa = n
		goto i
	}
	ab = l
	y = n
j:
	ac = ab + f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if l2 == 1 {
		p = ac
		G = y
		goto b
	}
	aU = au + -4
	ad = l1 + 4
	z = ac
	ae = y
T:
	if ae != z {
		goto k
	}
	A = b + 4
	B = 1
	bT = m.G0
	h = bT - 16
	m.G0 = h
	af = B + ae
	if uint32(B) <= uint32(af) {
		goto U
	}
	aV = 0
	Fn8633(m, aV, aV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn8570(m, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8566(m, aO)
	a = m.M
	goto L
i:
	if f == 0 {
		ab = x
		y = aa
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, bS+x, aN, f)
	ab = x
	y = aa
	goto j
S:
	w = b + 4
	aP = 1
	bK = m.G0
	g = bK - 16
	m.G0 = g
	X = f + l
	if uint32(f) <= uint32(X) {
		goto V
	}
	aQ = 0
	Fn8633(m, aQ, aQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = bR
	aa = bQ
	goto i
V:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aS = 8
	aT = aR << 1
	if uint32(X) < uint32(aT) {
		goto X
	}
	Y = X
Y:
	if uint32(Y) < uint32(aS) {
		goto Z
	}
	Z = Y
aa:
	Fn8635(m, g+4, aR, bL, Z, aP, aP)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bM != 1 {
		goto ab
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bN, bO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Y = aT
	goto Y
Z:
	Z = aS
	goto aa
ab:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bP
	m.G0 = g + 16
	goto W
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = 44
	*(*uint8)(unsafe.Add(a, uint32(aZ+z))) = uint8(bZ)
	o = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	a0 = Fn3114(m, b0, b+60)
	a = m.M
	if a0 != 0 {
		goto ac
	}
	a1 = b + 24
	b1 = m.G0
	ai = b1 - 16
	m.G0 = ai
	C = Fn4125(m)
	a = m.M
	if C == 0 {
		goto ad
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b3 = *(*int32)(unsafe.Add(a, _consts[110]))
	if b3 == 2 {
		goto ae
	}
	Fn8564(m, ai+15)
	a = m.M
ae:
	b4 = *(*int32)(unsafe.Add(a, _consts[111]))
	if b2 == b4 {
		goto af
	}
	Fn8565(m, a1, C)
	a = m.M
ag:
	m.G0 = ai + 16
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = b5
	goto f
U:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	bU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aX = 8
	aY = aW << 1
	if uint32(af) < uint32(aY) {
		goto ah
	}
	ag = af
ai:
	if uint32(ag) < uint32(aX) {
		goto aj
	}
	ah = ag
ak:
	Fn8635(m, h+4, aW, bU, ah, B, B)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bV != 1 {
		goto al
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bW, bX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	ag = aY
	goto ai
aj:
	ah = aX
	goto ak
al:
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bY
	m.G0 = h + 16
	goto k
ac:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(i) <= uint32(aj-o) {
		goto am
	}
	D = b + 4
	a2 = 1
	b6 = m.G0
	j = b6 - 16
	m.G0 = j
	ak = i + o
	if uint32(i) <= uint32(ak) {
		goto an
	}
	a3 = 0
	Fn8633(m, a3, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn8570(m, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Fn8566(m, a1)
	a = m.M
	goto ag
c:
	ap = ao + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	a8 = aU + -4
	if a8 != 0 {
		aU = a8
		ad = ad + 4
		z = ap
		ae = F
		goto T
	}
	p = ap
	G = F
	goto b
l:
	if i == 0 {
		ao = E
		F = an
		goto c
	}
	base.MemoryCopy(m, a7+E, a0, i)
	ao = E
	F = an
	goto c
am:
	if i == 0 {
		ao = o
		F = aj
		goto c
	}
	a7 = aZ
	E = o
	an = aj
	goto l
ao:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = cc
	E = ce
	an = cd
	goto l
an:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a5 = 8
	a6 = a4 << 1
	if uint32(ak) < uint32(a6) {
		goto ap
	}
	al = ak
aq:
	if uint32(al) < uint32(a5) {
		goto ar
	}
	am = al
as:
	Fn8635(m, j+4, a4, b7, am, a2, a2)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if b8 != 1 {
		goto at
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, b9, ca)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	al = a6
	goto aq
ar:
	am = a5
	goto as
at:
	cb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = cb
	m.G0 = j + 16
	goto ao
g:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cm = 93
	*(*uint8)(unsafe.Add(a, uint32(cl+p))) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p + 1
	goto a
x:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	cg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bb = 8
	bc = ba << 1
	if uint32(aq) < uint32(bc) {
		goto au
	}
	ar = aq
av:
	if uint32(ar) < uint32(bb) {
		goto aw
	}
	as = ar
ax:
	Fn8635(m, k+4, ba, cg, as, I, I)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ch != 1 {
		goto ay
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, ci, cj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ar = bc
	goto av
aw:
	as = bb
	goto ax
ay:
	ck = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = as
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ck
	m.G0 = k + 16
	goto g
}
func Fn10339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var af, b, j, k, K, x, l, ag, c, y, L, ah, N, z, ai, aj int32
	var ak, al, am, n, f, O, an, o, A, B, p, C, ao, ap, aq, D int32
	var P, ar, as, at, q, i, r, s, Q, E, au, d, F, R, av, S int32
	var G, aw, ax, ay, az, aA, t, g, T, U, aB, u, V, W, X, Y int32
	var H, v, aC, e, I, Z, aD, aa, J, aE, aF, aG, aH, aI, w, ab int32
	var h, ac, ad int32
	var aJ, ae int64
	af = m.G0
	b = af - 80
	m.G0 = b
	if l3 != 0 {
		goto k
	}
	base.MemoryCopy(m, b+8, l2, int32(72))
	if l5 != 0 {
		goto l
	}
	k = 1
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == -1 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x != K {
		goto b
	}
	l = b + 64
	ag = m.G0
	c = ag - 16
	m.G0 = c
	y = 4
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	N = L << 1
	if uint32(y) < uint32(N) {
		goto n
	}
	z = y
o:
	Fn8635(m, c+y, L, ah, z, 8, 16)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai != 1 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, aj, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 80
	return
q:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8571(m, 1, l5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = b + 64
	A = O << 4
	B = 0
w:
	base.MemoryCopy(m, b+8, l2, int32(72))
	p = an + A
	C = p + -12
	ao = *(*int32)(unsafe.Add(a, uint32(p+-16)))
	switch ao {
	default:
	case 1:
		goto x
	case 2:
		goto y
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[114]))
	if aq <= ap {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
z:
	ar = *(*int32)(unsafe.Add(a, uint32(p+-8)))
	as = *(*int32)(unsafe.Add(a, uint32(p+-4)))
	q = ar
	i = D
	r = as
	s = 1
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == -1 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E != Q {
		goto f
	}
	au = m.G0
	d = au - 16
	m.G0 = d
	F = 4
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = R << 1
	if uint32(F) < uint32(S) {
		goto B
	}
	G = F
C:
	Fn8635(m, d+F, R, av, G, 8, 16)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw != 1 {
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ax, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = Fn12723(m, l5)
	a = m.M
	if j == 0 {
		goto v
	}
	if l5 == 0 {
		k = j
		goto a
	}
	base.MemoryCopy(m, j, l4, l5)
	k = j
	goto a
g:
	base.MemoryCopy(m, l0, b+8, int32(72))
	goto c
m:
	f = Fn12723(m, 48)
	a = m.M
	if f == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	goto g
b:
	am = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = am + x<<4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x + 1
	goto g
n:
	z = N
	goto o
p:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	m.G0 = c + 16
	goto b
d:
	base.MemoryCopy(m, b+8, l2, int32(72))
	aB = *(*int32)(unsafe.Add(a, _consts[114]))
	if aB <= 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
E:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Y == -1 {
		goto F
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H != Y {
		goto h
	}
	v = b + 64
	aC = m.G0
	e = aC - 16
	m.G0 = e
	I = 4
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	aD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aa = Z << 1
	if uint32(I) < uint32(aa) {
		goto G
	}
	J = I
H:
	Fn8635(m, e+I, Z, aD, J, 8, 16)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aE != 1 {
		goto I
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aF, aG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto d
y:
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(C))))
	ae = 0 - aJ
	q = base.I32_wrap_i64(ae)
	i = B
	r = base.I32_wrap_i64(int64(uint64(ae) >> 32))
	s = 2
	goto e
x:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	q = at
	i = B
	r = 0
	s = 2
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	base.MemoryCopy(m, l2, b+8, int32(72))
	U = A + -16
	if U != 0 {
		A = U
		B = i
		goto w
	}
	goto J
A:
	g = Fn12723(m, 48)
	a = m.M
	if g == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	T = 1
	goto i
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = aA + E<<4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	T = E + 1
	goto i
B:
	G = S
	goto C
D:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = G
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = az
	m.G0 = d + 16
	goto f
j:
	ad = 72
	base.MemoryCopy(m, l2, b+8, ad)
	base.MemoryCopy(m, l0, l2, ad)
	goto c
F:
	h = Fn12723(m, 48)
	a = m.M
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	goto j
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	w = aI + H<<4
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H + ab
	goto j
G:
	J = aa
	goto H
I:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aH
	m.G0 = e + 16
	goto h
}
func Fn10430(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, C, aq, g, ar, D, as, at, f, E, F, au, G, av, H int32
	var aw, I, ax, J, ay, az, K, aA, h, aB, aC, L, q, aD, aE, aF int32
	var aG, j, N, O, aH, aI, aJ, aK, r, P, aL, Q, c, aM, k, s int32
	var R, t, aN, aO, aP, S, aQ, aR, i, T, U, aS, aT, aU, aV, V int32
	var aW, p, aX, aY, W, u, aZ, a0, a1, a2, l, X, Y, a3, a4, a5 int32
	var a6, v, Z, a7, aa, d, a8, n, w, ab, x, ac, ad, a9, y, ae int32
	var ba, bb, bc, bd, af, z, be, bf, bg, bh, o, ag, ah, bi, bj, bk int32
	var bl, A, ai, bm, aj, e, bn, B, ak, al, am, an, ao int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int64
	var bU, bV, bW, bX int64
	_ = aN
	ap = m.G0
	b = ap - 160
	m.G0 = b
	if l1 != 1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
a:
	m.G0 = b + 160
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19590888
	C = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19590884
	aq = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 159
	if aq != 2 {
		goto j
	}
	K = 20539228
k:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	h = Fn849(m, aA)
	a = m.M
	if h != 0 {
		goto l
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	L = aC + 88
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	if q == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aE = *(*int32)(unsafe.Add(a, _consts[110]))
	if aE == 2 {
		goto n
	}
	aF = 0
	aG = m.G0
	j = aG - 16
	m.G0 = j
	N = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aF
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = b + 159
	aH = *(*int32)(unsafe.Add(a, _consts[110]))
	if aH != 2 {
		goto o
	}
	Fn4273(m, O)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = N
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if aJ == aI {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = j + 16
n:
	aK = *(*int32)(unsafe.Add(a, _consts[111]))
	if aD == aK {
		goto p
	}
	r = b + 40
	P = 0
	aL = m.G0
	Q = 48
	c = aL - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aM)
	Fn11411(m, c+36, c+47)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = bx
	m.G0 = c + Q
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	t = b + 40
	bC = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bF
	goto a
r:
	Fn8570(m, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = 0
	bG = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bG
	aO = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 159
	if aO == 2 {
		V = 20505732
		goto t
	}
	aP = 20505728
	S = b + 112
	aQ = 0
	aR = m.G0
	i = aR - 32
	m.G0 = i
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aQ
	U = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = T
	aS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aS
	bH = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bH
	aT = *(*int32)(unsafe.Add(a, _consts[125]))
	if aT != 2 {
		goto u
	}
	Fn4273(m, U)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = T
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if aV == aU {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = i + 32
	V = 20505732
t:
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	p = Fn2167(m, h, aW)
	a = m.M
	if p != 0 {
		goto v
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aY + 88
	u = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aX
	if u == 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a0 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a0 == 2 {
		goto x
	}
	a1 = 0
	a2 = m.G0
	l = a2 - 16
	m.G0 = l
	X = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = a1
	Y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = b + 159
	a3 = *(*int32)(unsafe.Add(a, _consts[110]))
	if a3 != 2 {
		goto y
	}
	Fn4273(m, Y)
	a = m.M
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = X
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if a5 == a4 {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = l + 16
x:
	a6 = *(*int32)(unsafe.Add(a, _consts[111]))
	if aZ == a6 {
		goto s
	}
	v = b + 80
	Z = 0
	a7 = m.G0
	aa = 48
	d = a7 - aa
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(Z)
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(a8)
	Fn11411(m, d+36, d+47)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = bL
	m.G0 = d + aa
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	x = b + 80
	bM = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bP
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
m:
	k = b + 40
	s = Fn12722(m, 8)
	a = m.M
	if s != 0 {
		goto A
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	by = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
j:
	g = b + 112
	ar = 20539224
	D = b + 20
	as = 0
	at = m.G0
	f = at - 64
	m.G0 = f
	E = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = as
	F = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	bo = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bo
	au = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au
	G = 20539228
	av = *(*int32)(unsafe.Add(a, _consts[122]))
	if av != 2 {
		goto C
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	Fn4273(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[114])) = E
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if aw == H {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = f + 64
	ay = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ay != 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	K = az
	goto k
C:
	Fn8982(m, f+24, ar, f)
	a = m.M
	bp = *(*int64)(unsafe.Add(a, uint32(f)+24))
	if bp == 1 {
		bq = *(*int64)(unsafe.Add(a, uint32(f)+56))
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = bq
		br = *(*int64)(unsafe.Add(a, uint32(f)+48))
		*(*int64)(unsafe.Add(a, uint32(g)+24)) = br
		bs = *(*int64)(unsafe.Add(a, uint32(f)+40))
		*(*int64)(unsafe.Add(a, uint32(g)+16)) = bs
		bt = *(*int64)(unsafe.Add(a, uint32(f)+32))
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = bt
		*(*int32)(unsafe.Add(a, uint32(g))) = 1
		goto b
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	ax = *(*int32)(unsafe.Add(a, _consts[123]))
	if ax != 0 {
		goto D
	}
	J = I
E:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	goto b
D:
	J = G
	goto E
o:
	Fn11406(m, j+4)
	a = m.M
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(s))) = 19765396
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(R)
	goto q
u:
	Fn8670(m, aP, i+8)
	a = m.M
	goto d
v:
	a9 = m.G0
	y = a9 - 16
	m.G0 = y
	ae = Fn1653(m, p, y+12)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ba == 0 {
		goto F
	}
	bb = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bb, 16900847)
	a = m.M
F:
	m.G0 = y + 16
	if ae != -1 {
		goto f
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	af = bd + 88
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bc
	if z == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bf = *(*int32)(unsafe.Add(a, _consts[110]))
	if bf == 2 {
		goto G
	}
	bg = 0
	bh = m.G0
	o = bh - 16
	m.G0 = o
	ag = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = bg
	ah = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b + 159
	bi = *(*int32)(unsafe.Add(a, _consts[110]))
	if bi != 2 {
		goto H
	}
	Fn4273(m, ah)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = ag
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if bk == bj {
		goto g
	}
	Fn8563(m)
	a = m.M
g:
	m.G0 = o + 16
G:
	bl = *(*int32)(unsafe.Add(a, _consts[111]))
	if be == bl {
		goto r
	}
	A = b + 120
	ai = 0
	bm = m.G0
	aj = 48
	e = bm - aj
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ai)
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bn)
	Fn11411(m, e+36, e+47)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(A))) = bT
	m.G0 = e + aj
	B = b + 120
	bU = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bX
	ak = 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto h
	}
	Fn2144(m, p)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
w:
	n = b + 80
	w = Fn12722(m, 8)
	a = m.M
	if w != 0 {
		goto J
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11406(m, l+4)
	a = m.M
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(w))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ab)
	goto z
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	ak = 0
	goto I
H:
	Fn11406(m, o+4)
	a = m.M
	goto g
}
func Fn10820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aB, b, aC, h, aD, I, aE, d, J, B, aF, aG, aH, K, L, aI int32
	var n, aJ, aK, N, o, aL, aM, aN, aO, i, O, P, aP, aQ, aR, aS int32
	var p, Q, aT, R, c, aU, j, q, S, T, U, V, r, aV, aW, W int32
	var X, Y, Z, k, aa, ab, C, s, t, ac, aX, aY, u, ad, ae, af int32
	var ag, D, aZ, e, E, ah, a0, ai, F, a1, a2, a3, a4, a5, v, aj int32
	var l, ak, al, w, am, an, ao, x, ap, G, a6, aq, f, ar, a7, a8 int32
	var y, a9, ba, as, at, au, z, av, H, bb, g, aw, ax, bc, bd, A int32
	var be, bf, ay, az, aA, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int64
	var bz int64
	aB = m.G0
	b = aB - 224
	m.G0 = b
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch aC + 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l4)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l4)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bz
a:
	m.G0 = b + 224
	return
d:
	x = b + 12
	ap = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 34359738368
	G = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int64)(unsafe.Add(a, uint32(x))) = 34359738376
	a6 = base.I32_div_u_s(ap-G, int32(72))
	if ap == G {
		goto m
	}
	aq = a6
	f = G
n:
	Fn9357(m, f+16)
	a = m.M
	ar = f + 56
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if a7 == -1 {
		goto o
	}
	Fn9358(m, ar)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a8 != -1 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[114]))
	if a9 < ba {
		goto q
	}
	Fn8601(m, y)
	a = m.M
b:
	au = aq + -1
	if au != 0 {
		aq = au
		f = f + 72
		goto n
	}
m:
	z = b + 12
	av = *(*int32)(unsafe.Add(a, uint32(z)+12))
	H = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bb = base.I32_div_u_s(av-H, int32(72))
	if av == H {
		goto r
	}
	g = H
	aw = bb
s:
	Fn9357(m, g+16)
	a = m.M
	ax = g + 56
	bc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bc == -1 {
		goto t
	}
	Fn9358(m, ax)
	a = m.M
t:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if bd != -1 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+4)))
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[114]))
	if be < bf {
		goto v
	}
	Fn8601(m, A)
	a = m.M
c:
	aA = aw + -1
	if aA != 0 {
		g = g + 72
		aw = aA
		goto s
	}
r:
	bg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bg == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn12725(m, bh)
	a = m.M
w:
	bi = base.I32_div_u_s(ao-k, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	ao = C
	goto d
y:
	Fn8571(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn8594(m, 19765812, 145, 19619776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn8570(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	ab = Z * 72
	C = k + ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if Z == 0 {
		ao = k
		goto d
	}
	s = b + 200
	t = k
	ac = ab
B:
	base.MemoryCopy(m, b+144, t, int32(72))
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[114]))
	if aY <= aX {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
C:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ag == -1 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if D != ag {
		goto e
	}
	aZ = m.G0
	e = aZ - 16
	m.G0 = e
	E = 4
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ai = ah << 1
	if uint32(E) < uint32(ai) {
		goto E
	}
	F = E
F:
	Fn8635(m, e+E, ah, a0, F, 8, 16)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a1 != 1 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, a2, a3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
H:
	B = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if aF&32 != 0 {
		goto I
	}
	if B == 20193232 {
		goto J
	}
	aG = Fn2627(m, B, 20193232)
	a = m.M
	if aG == 0 {
		goto K
	}
J:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aH, 16792923)
	a = m.M
	n = -1
f:
	if -1 < n {
		goto g
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aK + 88
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	if o == 0 {
		goto L
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aM = *(*int32)(unsafe.Add(a, _consts[110]))
	if aM == 2 {
		goto M
	}
	aN = 0
	aO = m.G0
	i = aO - 16
	m.G0 = i
	O = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aN
	P = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b + 223
	aP = *(*int32)(unsafe.Add(a, _consts[110]))
	if aP != 2 {
		goto N
	}
	Fn4273(m, P)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = O
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	if aR == aQ {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 16
M:
	aS = *(*int32)(unsafe.Add(a, _consts[111]))
	if aL == aS {
		goto A
	}
	p = b + 40
	Q = 0
	aT = m.G0
	R = 48
	c = aT - R
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Q)
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aU)
	Fn11411(m, c+36, c+47)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = bm
	m.G0 = c + R
g:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	V = -1
	if V < n {
		goto O
	}
	r = b + 40
	bn = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bu
	aV = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aV
	W = 1
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
I:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
Q:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
R:
	aI = Fn1792(m, I, d, h)
	a = m.M
	n = aI
	goto f
K:
	Fn4147(m, 16960634, 2799)
	a = m.M
	n = -1
	goto f
L:
	j = b + 40
	q = Fn12722(m, 8)
	a = m.M
	if q != 0 {
		goto S
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn11406(m, i+4)
	a = m.M
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(q))) = 19765396
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(S)
	goto g
O:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aW
	W = V
	goto P
j:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = al
	w = 72
	am = b + w
	base.MemoryCopy(m, am, b+144, w)
	base.MemoryCopy(m, t, am, w)
	an = ac + -72
	if an == 0 {
		goto x
	}
	t = t + w
	ac = an
	goto B
D:
	l = Fn12723(m, 48)
	a = m.M
	if l == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 3
	al = ak
	goto j
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	v = a5 + D<<4
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	al = D + aj
	goto j
E:
	F = ai
	goto F
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a4
	m.G0 = e + 16
	goto e
p:
	Fn9645(m, f)
	a = m.M
	goto b
q:
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		goto b
	}
	Fn2144(m, y)
	a = m.M
	goto b
u:
	Fn9645(m, g)
	a = m.M
	goto c
v:
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	if az != 0 {
		goto c
	}
	Fn2144(m, A)
	a = m.M
	goto c
}
func Fn11228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, d, U, V, W, a8, a9, ba, bb, bc, X, Y, p, bd, q, be int32
	var Z, bf, A, aa, ab, ac, ad, bg, bh, B, bi, ae, af, bj, C, bk int32
	var bl, bm, ag, e, bn, bo, bp, bq, ah, ai, br, bs, c, aj, b, ak int32
	var y, D, E, F, al, am, n, h, bt, an, bu, bv, bw, ao, ap, r int32
	var bx, s, by, aq, bz, G, ar, as, at, au, bA, bB, H, bC, av, aw int32
	var bD, I, bE, bF, ax, o, ay, bG, bH, bI, bJ, bK, t, bL, bM, az int32
	var bN, z, k, aA, aB, aC, bO, bP, bQ, bR, bS, aD, aE, u, bT, v int32
	var bU, aF, bV, J, aG, aH, aI, aJ, bW, bX, K, bY, aK, aL, bZ, L int32
	var b0, b1, b2, aM, f, b3, b4, aN, aO, N, O, l, aP, aQ, aR, b5 int32
	var b6, b7, b8, b9, aS, aT, w, ca, x, cb, aU, cc, P, aV, aW, aX int32
	var aY, cd, ce, Q, cf, aZ, a0, cg, R, ch, ci, cj, a1, g, ck, cl int32
	var a2, a3, a4, a5, S, a6, T, cm, a7, i int32
	if l2 == 0 {
		goto i
	}
	if l3 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if U != 0 {
		goto n
	}
	V = 65535
o:
	if uint32(V) < uint32(j) {
		goto p
	}
	W = int32(uint32(j) >> 6)
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(W) < uint32(a8) {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = a9 + -1
b:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(bn) <= uint32(e) {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo+e))))
	ah = bp
s:
	ai = 1
	if ai<<(uint(ah&255)%32)&448 != 0 {
		i = ai
		goto a
	}
i:
	if l4 == 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if bs != 0 {
		goto t
	}
	c = br
u:
	aj = -4
	b = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	ak = 0
	y = ak
	D = ak
	E = l1 + 4
	F = l2<<2 + aj
v:
	al = l1 + y<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am&2097150 != 8204 {
		goto g
	}
	n = 1
	if y == 0 {
		i = n
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(al+-4)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bt != 0 {
		goto w
	}
	an = 65535
x:
	if uint32(h) <= uint32(an) {
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bu) <= uint32(h) {
		goto z
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if bv != 0 {
		goto A
	}
	ao = 1020
B:
	ap = int32(uint32(h)>>14) + ao
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ap) < uint32(r) {
		goto C
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = bx + -1
e:
	t = o
h:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) < uint32(bM) {
		goto D
	}
	az = c
E:
	bN = *(*int32)(unsafe.Add(a, uint32(az)))
	if bN == 55305 {
		goto g
	}
	if am == 8205 {
		i = n
		goto a
	}
	z = D
F:
	if z == 0 {
		i = n
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1+aj+z)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aA != 0 {
		goto G
	}
	aB = 65535
H:
	if uint32(aB) < uint32(k) {
		goto I
	}
	aC = int32(uint32(k) >> 6)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aC) < uint32(bO) {
		goto J
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bP + -1
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(f) < uint32(b4) {
		goto K
	}
	aN = b + 44
L:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if int32(1)<<(uint(aO)%32)&12 != 0 {
		goto M
	}
	if aO&255 != 5 {
		i = n
		goto a
	}
	z = z + -4
	goto F
a:
	return i
p:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(bc) <= uint32(j) {
		goto N
	}
	if U != 0 {
		goto O
	}
	X = 1020
P:
	Y = X + int32(uint32(j)>>14)
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(Y) < uint32(p) {
		goto Q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bd + -1
	goto b
n:
	V = 4095
	goto o
q:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ba+W<<1))))
	e = j&63 + bb
	goto b
j:
	e = ag + j&15
	goto b
N:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bm + -2
	goto b
Q:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(q+Y<<1))))
	Z = int32(uint32(j)>>9)&31 + be
	if uint32(Z) < uint32(p) {
		goto R
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bf + -1
	goto b
O:
	X = 64
	goto P
R:
	A = int32(uint32(j) >> 4)
	aa = A & 31
	ab = int32(*(*int16)(unsafe.Add(a, uint32(q+Z<<1))))
	ac = ab & 65535
	if ab < 0 {
		goto S
	}
	ad = aa + ac
	if uint32(ad) < uint32(p) {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bg + -1
	goto b
S:
	B = ac&32767 + (int32(uint32(aa)>>3) | A&24)
	if uint32(B) < uint32(p) {
		goto U
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = bi + -1
	goto b
T:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(q+ad<<1))))
	ag = bh
	goto j
U:
	ae = A & 7
	af = ae + B + 1
	if !(uint32(af) < uint32(p)) {
		bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
		e = bj + -1
		goto b
	}
	C = 1
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(q+B<<(uint(C)%32)))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(q+af<<(uint(C)%32)))))
	ag = bk<<(uint(ae<<(uint(C)%32)+2)%32)&196608 | bl
	goto j
r:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	ah = bq
	goto s
f:
	S = 0
	if l2 == S {
		i = S
		goto a
	}
	a6 = l2 << 2
	T = l1
V:
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 128 <= uint32(cm) {
		goto W
	}
	a7 = a6 + -4
	if a7 == 0 {
		i = S
		goto a
	}
	a6 = a7
	T = T + 4
	goto V
t:
	c = l0 + 208
	goto u
g:
	a4 = 4
	a5 = y + 1
	if a5 != l2 {
		y = a5
		D = D + a4
		E = E + a4
		F = F + -4
		goto v
	}
	goto f
z:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = bK + -2
	goto h
y:
	ay = int32(uint32(h) >> 6)
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ay) < uint32(bG) {
		goto X
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = bH + -1
	goto h
w:
	an = 4095
	goto x
k:
	o = ax + h&15
	goto e
Y:
	I = 1
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(s+H<<(uint(I)%32)))))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(s+aw<<(uint(I)%32)))))
	ax = bE<<(uint(av<<(uint(I)%32)+2)%32)&196608 | bF
	goto k
Z:
	Fn8672(m, 19757968, 93, 19758064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(bw) <= uint32(h) {
		goto Z
	}
	ao = 64
	goto B
C:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(s+ap<<1))))
	aq = int32(uint32(h)>>9)&31 + by
	if !(uint32(aq) < uint32(r)) {
		bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
		o = bz + -1
		goto e
	}
	G = int32(uint32(h) >> 4)
	ar = G & 31
	as = int32(*(*int16)(unsafe.Add(a, uint32(s+aq<<1))))
	at = as & 65535
	if as < 0 {
		goto aa
	}
	au = ar + at
	if uint32(au) < uint32(r) {
		goto ab
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = bA + -1
	goto e
aa:
	H = int32(uint32(ar)>>3) | G&24 + at&32767
	if uint32(H) < uint32(r) {
		goto ac
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = bC + -1
	goto e
ab:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(s+au<<1))))
	ax = bB
	goto k
ac:
	av = G & 7
	aw = av + H + 1
	if uint32(aw) < uint32(r) {
		goto Y
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = bD + -1
	goto e
X:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI+ay<<1))))
	t = h&63 + bJ
	goto h
D:
	az = bL + t<<2
	goto E
M:
	N = F
	O = E
ad:
	if N == 0 {
		i = n
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if aP != 0 {
		goto ae
	}
	aQ = 65535
af:
	if uint32(aQ) < uint32(l) {
		goto ag
	}
	aR = int32(uint32(l) >> 6)
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aR) < uint32(b5) {
		goto ah
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = b6 + -1
d:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(g) < uint32(cl) {
		goto ai
	}
	a2 = b + 44
aj:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if int32(1)<<(uint(a3)%32)&20 != 0 {
		goto g
	}
	if a3&255 != 5 {
		i = n
		goto a
	}
	N = N + -4
	O = O + 4
	goto ad
I:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(bS) <= uint32(k) {
		goto ak
	}
	if aA != 0 {
		goto al
	}
	aD = 1020
am:
	aE = aD + int32(uint32(k)>>14)
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aE) < uint32(u) {
		goto an
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bT + -1
	goto c
G:
	aB = 4095
	goto H
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+aC<<1))))
	f = k&63 + bR
	goto c
l:
	f = aM + k&15
	goto c
ak:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = b2 + -2
	goto c
an:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(v+aE<<1))))
	aF = int32(uint32(k)>>9)&31 + bU
	if uint32(aF) < uint32(u) {
		goto ao
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bV + -1
	goto c
al:
	aD = 64
	goto am
ao:
	J = int32(uint32(k) >> 4)
	aG = J & 31
	aH = int32(*(*int16)(unsafe.Add(a, uint32(v+aF<<1))))
	aI = aH & 65535
	if aH < 0 {
		goto ap
	}
	aJ = aG + aI
	if uint32(aJ) < uint32(u) {
		goto aq
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bW + -1
	goto c
ap:
	K = aI&32767 + (int32(uint32(aG)>>3) | J&24)
	if uint32(K) < uint32(u) {
		goto ar
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bY + -1
	goto c
aq:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(v+aJ<<1))))
	aM = bX
	goto l
ar:
	aK = J & 7
	aL = aK + K + 1
	if !(uint32(aL) < uint32(u)) {
		bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
		f = bZ + -1
		goto c
	}
	L = 1
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(v+K<<(uint(L)%32)))))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(v+aL<<(uint(L)%32)))))
	aM = b0<<(uint(aK<<(uint(L)%32)+2)%32)&196608 | b1
	goto l
K:
	aN = b3 + f
	goto L
ag:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(b9) <= uint32(l) {
		goto as
	}
	if aP != 0 {
		goto at
	}
	aS = 1020
au:
	aT = aS + int32(uint32(l)>>14)
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(aT) < uint32(w) {
		goto av
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = ca + -1
	goto d
ae:
	aQ = 4095
	goto af
ah:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b7+aR<<1))))
	g = l&63 + b8
	goto d
m:
	g = a1 + l&15
	goto d
as:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = cj + -2
	goto d
av:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(x+aT<<1))))
	aU = int32(uint32(l)>>9)&31 + cb
	if uint32(aU) < uint32(w) {
		goto aw
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = cc + -1
	goto d
at:
	aS = 64
	goto au
aw:
	P = int32(uint32(l) >> 4)
	aV = P & 31
	aW = int32(*(*int16)(unsafe.Add(a, uint32(x+aU<<1))))
	aX = aW & 65535
	if aW < 0 {
		goto ax
	}
	aY = aV + aX
	if uint32(aY) < uint32(w) {
		goto ay
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = cd + -1
	goto d
ax:
	Q = aX&32767 + (int32(uint32(aV)>>3) | P&24)
	if uint32(Q) < uint32(w) {
		goto az
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = cf + -1
	goto d
ay:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(x+aY<<1))))
	a1 = ce
	goto m
az:
	aZ = P & 7
	a0 = aZ + Q + 1
	if !(uint32(a0) < uint32(w)) {
		cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
		g = cg + -1
		goto d
	}
	R = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(x+Q<<(uint(R)%32)))))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(x+a0<<(uint(R)%32)))))
	a1 = ch<<(uint(aZ<<(uint(R)%32)+2)%32)&196608 | ci
	goto m
ai:
	a2 = ck + g
	goto aj
W:
	return base.B2i32(1000 < uint32(l2))
}
func Fn11315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bk, b, al, c, aK, aL, am, aM, aN, aO, bl, bm, ae, l, aP, af int32
	var aQ, aR, aA, aS, bn, bo, aB, aC, aD, aT, aU, aV, aW, aX, aE, an int32
	var aY, aZ, bp, a0, ao, a1, a2, bq, a3, br, aF, ap, aG, a4, a5, a6 int32
	var bs, a7, bt, bu, aH, a8, a9, bv, bw, bx, by, aq, ar, ag, ah, u int64
	var v, w, x, y, z, A, ai, aj, n, bz, bA, bB, e, B, C, D int64
	var E, F, G, H, bC, bD, f, o, bE, ba, bF, g, I, J, K, L int64
	var N, O, P, bb, bG, h, p, bc, bd, bH, i, Q, R, S, T, U int64
	var V, W, bI, j, q, be, t, ak, as, at, au, av, aw, ax, ay, r int64
	var k, X, Y, Z, aa, ab, ac, ad, d, s, bf, bg, aI, bh, bi, az int64
	var bj, aJ, bJ int64
	_ = bm
	bk = m.G0
	b = bk - 32
	m.G0 = b
	if l3 != 0 {
		goto g
	}
	c = 1
b:
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	bt = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	aH = (a7 + base.I64_extend_i32_u(l3)) * 6364136223846793005
	if 8 < uint32(l3) {
		goto h
	}
	if 1 < uint32(l3) {
		goto i
	}
	a8 = 0
	if l3 != 1 {
		aq = a8
		ar = a8
		goto a
	}
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	aq = a9
	ar = a9
a:
	ag = *(*int64)(unsafe.Add(a, uint32(b)))
	ah = ag ^ aq
	u = 56
	v = 65280
	w = 40
	x = 16711680
	y = 24
	z = 4278190080
	A = 8
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aj = ai ^ ar
	n = (ah<<(uint(u)%64) | ah&v<<(uint(w)%64) | (ah&x<<(uint(y)%64) | ah&z<<(uint(A)%64)) | (int64(uint64(ag)>>(uint(A)%64))&z | int64(uint64(ag)>>(uint(y)%64))&x | (int64(uint64(ag)>>(uint(w)%64))&v | int64(uint64(ag)>>(uint(u)%64))))) * (aj ^ -1)
	bz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(n<<(uint(u)%64)|n&v<<(uint(w)%64)|(n&x<<(uint(y)%64)|n&z<<(uint(A)%64))|(int64(uint64(n)>>(uint(A)%64))&z|int64(uint64(n)>>(uint(y)%64))&x|(int64(uint64(n)>>(uint(w)%64))&v|int64(uint64(n)>>(uint(u)%64))))^(bz+aH)^(aj<<(uint(u)%64)|aj&v<<(uint(w)%64)|(aj&x<<(uint(y)%64)|aj&z<<(uint(A)%64))|(int64(uint64(ai)>>(uint(A)%64))&z|int64(uint64(ai)>>(uint(y)%64))&x|(int64(uint64(ai)>>(uint(w)%64))&v|int64(uint64(ai)>>(uint(u)%64)))))*ah, int64(23))
c:
	ak = t ^ 255
	as = 56
	at = 65280
	au = 40
	av = 16711680
	aw = 24
	ax = 4278190080
	ay = 8
	r = (ak<<(uint(as)%64) | ak&at<<(uint(au)%64) | (ak&av<<(uint(aw)%64) | ak&ax<<(uint(ay)%64)) | (int64(uint64(t)>>(uint(ay)%64))&ax | int64(uint64(t)>>(uint(aw)%64))&av | (int64(uint64(t)>>(uint(au)%64))&at | int64(uint64(t)>>(uint(as)%64))))) * -6364136223846793006
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r<<(uint(as)%64) | r&at<<(uint(au)%64) | (r&av<<(uint(aw)%64) | r&ax<<(uint(ay)%64)) | (int64(uint64(r)>>(uint(ay)%64))&ax | int64(uint64(r)>>(uint(aw)%64))&av | (int64(uint64(r)>>(uint(au)%64))&at | int64(uint64(r)>>(uint(as)%64)))) ^ ak*3278503208170049880
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	d = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = (d<<(uint(X)%64) | d&Y<<(uint(Z)%64) | (d&aa<<(uint(ab)%64) | d&ac<<(uint(ad)%64)) | (int64(uint64(d)>>(uint(ad)%64))&ac | int64(uint64(d)>>(uint(ab)%64))&aa | (int64(uint64(d)>>(uint(Z)%64))&Y | int64(uint64(d)>>(uint(X)%64))))) * (k ^ -1)
	bf = base.I64_rotl((k<<(uint(X)%64)|k&Y<<(uint(Z)%64)|(k&aa<<(uint(ab)%64)|k&ac<<(uint(ad)%64))|(int64(uint64(k)>>(uint(ad)%64))&ac|int64(uint64(k)>>(uint(ab)%64))&aa|(int64(uint64(k)>>(uint(Z)%64))&Y|int64(uint64(k)>>(uint(X)%64)))))*d^(s<<(uint(X)%64)|s&Y<<(uint(Z)%64)|(s&aa<<(uint(ab)%64)|s&ac<<(uint(ad)%64))|(int64(uint64(s)>>(uint(ad)%64))&ac|int64(uint64(s)>>(uint(ab)%64))&aa|(int64(uint64(s)>>(uint(Z)%64))&Y|int64(uint64(s)>>(uint(X)%64))))), d)
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bl != 0 {
		goto j
	}
	bm = Fn9522(m, l1, l1+16)
	a = m.M
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bg = int64(uint64(bf) >> 25)
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = 0
	af = ae & base.I32_wrap_i64(bf)
	aQ = aP
	aR = aP
	aA = 0
k:
	aI = *(*int64)(unsafe.Add(a, uint32(l+af)))
	bh = aI ^ bg&127*72340172838076673
	bi = (bh ^ -1) & (bh + -72340172838076673) & -9187201950435737472
	if bi == 0 {
		goto l
	}
	az = bi
m:
	aS = l + (0-(int32(uint32(base.I32_wrap_i64(base.I64_ctz(az)))>>3)+af)&ae)*12
	bn = *(*int32)(unsafe.Add(a, uint32(aS+-4)))
	if l3 != bn {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aS+-8)))
	aB = 0
	if l3 == aB {
		aE = aB
		goto d
	}
	aC = c
	aD = bo
	aT = l3
o:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aU != aV {
		goto p
	}
	aW = 1
	aX = aT + -1
	if aX != 0 {
		aC = aC + aW
		aD = aD + aW
		aT = aX
		goto o
	}
	aE = aB
d:
	if aE == 0 {
		goto q
	}
n:
	bj = (az + -1) & az
	if bj != 0 {
		az = bj
		goto m
	}
l:
	aJ = aI & -9187201950435737472
	if aQ == 1 {
		an = aA
		goto r
	}
	if aJ == 0 {
		goto s
	}
	an = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(aJ)))>>3) + af) & ae
r:
	if aJ&(aI<<1) != 0 {
		goto t
	}
	a4 = 1
	a5 = an
u:
	a6 = aR + 8
	af = (a6 + af) & ae
	aQ = a4
	aR = a6
	aA = a5
	goto k
v:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	al = Fn12723(m, l3)
	a = m.M
	if al == 0 {
		goto v
	}
	if l3 == 0 {
		c = al
		goto b
	}
	base.MemoryCopy(m, al, l2, l3)
	c = al
	goto b
h:
	if 16 < uint32(l3) {
		goto w
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)))
	bB = *(*int64)(unsafe.Add(a, uint32(c)))
	e = bA ^ bB
	B = 56
	C = 65280
	D = 40
	E = 16711680
	F = 24
	G = 4278190080
	H = 8
	bC = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bD = *(*int64)(unsafe.Add(a, uint32(c+l3+-8)))
	f = bC ^ bD
	o = (e<<(uint(B)%64) | e&C<<(uint(D)%64) | (e&E<<(uint(F)%64) | e&G<<(uint(H)%64)) | (int64(uint64(e)>>(uint(H)%64))&G | int64(uint64(e)>>(uint(F)%64))&E | (int64(uint64(e)>>(uint(D)%64))&C | int64(uint64(e)>>(uint(B)%64))))) * (f ^ -1)
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	t = base.I64_rotl(o<<(uint(B)%64)|o&C<<(uint(D)%64)|(o&E<<(uint(F)%64)|o&G<<(uint(H)%64))|(int64(uint64(o)>>(uint(H)%64))&G|int64(uint64(o)>>(uint(F)%64))&E|(int64(uint64(o)>>(uint(D)%64))&C|int64(uint64(o)>>(uint(B)%64))))^(bE+aH)^(f<<(uint(B)%64)|f&C<<(uint(D)%64)|(f&E<<(uint(F)%64)|f&G<<(uint(H)%64))|(int64(uint64(f)>>(uint(H)%64))&G|int64(uint64(f)>>(uint(F)%64))&E|(int64(uint64(f)>>(uint(D)%64))&C|int64(uint64(f)>>(uint(B)%64)))))*e, int64(23))
	goto c
i:
	aK = c + l3
	if !(3 < uint32(l3)) {
		bv = int64(*(*uint8)(unsafe.Add(a, uint32(aK+-1))))
		bw = int64(*(*uint16)(unsafe.Add(a, uint32(c))))
		aq = bw
		ar = bv
		goto a
	}
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(aK+-4))))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	aq = by
	ar = bx
	goto a
w:
	ba = *(*int64)(unsafe.Add(a, uint32(b)))
	aL = c + l3 + -16
	bF = *(*int64)(unsafe.Add(a, uint32(aL)))
	g = ba ^ bF
	I = 56
	J = 65280
	K = 40
	L = 16711680
	N = 24
	O = 4278190080
	P = 8
	bb = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bG = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	h = bb ^ bG
	p = (g<<(uint(I)%64) | g&J<<(uint(K)%64) | (g&L<<(uint(N)%64) | g&O<<(uint(P)%64)) | (int64(uint64(g)>>(uint(P)%64))&O | int64(uint64(g)>>(uint(N)%64))&L | (int64(uint64(g)>>(uint(K)%64))&J | int64(uint64(g)>>(uint(I)%64))))) * (h ^ -1)
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	am = c
	aM = l3
	bd = base.I64_rotl(p<<(uint(I)%64)|p&J<<(uint(K)%64)|(p&L<<(uint(N)%64)|p&O<<(uint(P)%64))|(int64(uint64(p)>>(uint(P)%64))&O|int64(uint64(p)>>(uint(N)%64))&L|(int64(uint64(p)>>(uint(K)%64))&J|int64(uint64(p)>>(uint(I)%64))))^(bc+aH)^(h<<(uint(I)%64)|h&J<<(uint(K)%64)|(h&L<<(uint(N)%64)|h&O<<(uint(P)%64))|(int64(uint64(h)>>(uint(P)%64))&O|int64(uint64(h)>>(uint(N)%64))&L|(int64(uint64(h)>>(uint(K)%64))&J|int64(uint64(h)>>(uint(I)%64)))))*g, int64(23))
x:
	bH = *(*int64)(unsafe.Add(a, uint32(am)))
	i = ba ^ bH
	Q = 56
	R = 65280
	S = 40
	T = 16711680
	U = 24
	V = 4278190080
	W = 8
	bI = *(*int64)(unsafe.Add(a, uint32(am)+8))
	j = bb ^ bI
	q = (i<<(uint(Q)%64) | i&R<<(uint(S)%64) | (i&T<<(uint(U)%64) | i&V<<(uint(W)%64)) | (int64(uint64(i)>>(uint(W)%64))&V | int64(uint64(i)>>(uint(U)%64))&T | (int64(uint64(i)>>(uint(S)%64))&R | int64(uint64(i)>>(uint(Q)%64))))) * (j ^ -1)
	be = base.I64_rotl(q<<(uint(Q)%64)|q&R<<(uint(S)%64)|(q&T<<(uint(U)%64)|q&V<<(uint(W)%64))|(int64(uint64(q)>>(uint(W)%64))&V|int64(uint64(q)>>(uint(U)%64))&T|(int64(uint64(q)>>(uint(S)%64))&R|int64(uint64(q)>>(uint(Q)%64))))^(bd+bc)^(j<<(uint(Q)%64)|j&R<<(uint(S)%64)|(j&T<<(uint(U)%64)|j&V<<(uint(W)%64))|(int64(uint64(j)>>(uint(W)%64))&V|int64(uint64(j)>>(uint(U)%64))&T|(int64(uint64(j)>>(uint(S)%64))&R|int64(uint64(j)>>(uint(Q)%64)))))*i, int64(23))
	aN = 16
	aO = aM + -16
	if uint32(aN) < uint32(aO) {
		am = am + aN
		aM = aO
		bd = be
		goto x
	}
	t = be
	goto c
y:
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a4 = 0
	a5 = aA
	goto u
e:
	m.G0 = b + 32
	return
q:
	if l3 == 0 {
		aG = 1
		goto f
	}
	Fn12726(m, c)
	a = m.M
	ap = Fn12723(m, l3)
	a = m.M
	if ap == 0 {
		goto y
	}
	if l3 == 0 {
		aG = ap
		goto f
	}
	base.MemoryCopy(m, ap, l2, l3)
	aG = ap
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto e
p:
	aE = aU - aV
	goto d
t:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(l+an))))
	if aY < 0 {
		a0 = aY
		ao = an
		goto z
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(l)))
	aZ = int32(uint32(base.I32_wrap_i64(base.I64_ctz(bJ&-9187201950435737472))) >> 3)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l+aZ))))
	a0 = bp
	ao = aZ
z:
	a1 = base.I32_wrap_i64(bg) & 127
	*(*uint8)(unsafe.Add(a, uint32(l+ao))) = uint8(a1)
	a2 = -8
	*(*uint8)(unsafe.Add(a, uint32(l+(ao+a2)&ae+8))) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bq - a0&a3
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = br + a3
	aF = l + (0-ao)*12
	*(*int32)(unsafe.Add(a, uint32(aF+-12))) = l3
	*(*int32)(unsafe.Add(a, uint32(aF+a2))) = c
	*(*int32)(unsafe.Add(a, uint32(aF+-4))) = l3
	goto e
}
func Fn11592(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a9, v, b, w, ba, al, i, c, j, K, L, bb, N, O, am, p int32
	var q, P, an, ao, e, x, G, H, y, z, A, r, ap, s, aq, d int32
	var ar, bc, as, bd, be, k, Q, at, bf, au, R, av, bg, bh, bi, bj int32
	var bk, S, T, aw, ax, bl, B, U, V, C, D, ay, bm, bn, l, W int32
	var az, bo, aA, X, aB, bp, bq, br, bs, bt, aC, Y, aD, aE, bu, f int32
	var aF, aG, aH, aI, Z, E, aa, ab, bv, bw, n, ac, aJ, bx, aK, ad int32
	var aL, by, bz, bA, bB, aM, aN, bC, aO, aP, aQ, g, t, I, bD, aR int32
	var J, F, ae, af, aS, aT, bE, bF, bG, bH, o, ag, aU, bI, aV, ah int32
	var aW, bJ, bK, bL, bM, bN, aX, aY, ai, aj, aZ, a0, u, a1, a2, a3 int32
	var bO, bP, a4, bQ, h, ak, a5, a6, bR, bS int32
	var a7, a8 int64
	_, _ = bc, bD
	a9 = m.G0
	v = a9 - 16
	m.G0 = v
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = 0
	i = al
	c = b
	j = al
l:
	if uint32(c) <= uint32(i) {
		goto m
	}
	K = 1
	L = ba + j<<(uint(K)%32)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L+K))))
	N = bb & 255
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = O + i<<(uint(K)%32)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if uint32(p) <= uint32(N) {
		goto n
	}
	g = i
	t = c
	I = j + 1
d:
	bD = base.B2i32(uint32(b) <= uint32(g))
	if uint32(b) <= uint32(g) {
		goto o
	}
	if uint32(I) < uint32(w) {
		i = g
		c = t
		j = I
		goto l
	}
o:
	if uint32(b) <= uint32(g) {
		u = t
		goto e
	}
	aR = 1
	J = g
	F = t
	ae = t << (uint(aR) % 32)
	af = g << (uint(aR) % 32)
p:
	if uint32(F) <= uint32(J) {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = aS + af
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aT+1))))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F != bG {
		aX = aS
		goto f
	}
	bH = m.G0
	o = bH - 16
	m.G0 = o
	ag = 4
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = aU << 1
	if uint32(ag) < uint32(aV) {
		goto r
	}
	ah = ag
s:
	aW = 1
	Fn12063(m, o+ag, aU, bI, ah, aW, 2)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bJ != aW {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Fn8633(m, bK, bL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	ak = v + 4
	a5 = 19778612
	a6 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bR != 1 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	Fn8618(m, a6, bS, u, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bQ = m.G0
	h = bQ - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	a8 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = a8 | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = a8 | base.I64_extend_i32_u(h+12)
	Fn8594(m, 16778292, h+16, 19778940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = v + 16
	return
g:
	g = i + 1
	t = aP
	I = aQ
	goto d
b:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != bv {
		goto h
	}
	bw = m.G0
	n = bw - 16
	m.G0 = n
	ac = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = aJ << 1
	if uint32(ac) < uint32(aK) {
		goto w
	}
	ad = ac
x:
	aL = 1
	Fn12063(m, n+ac, aJ, bx, ad, aL, 2)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if by != aL {
		goto y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn8633(m, bz, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Z = aG
	E = aF
	aa = aH
	ab = aI
	goto b
z:
	Fn8594(m, 19778972, 147, 19779048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bu = m.G0
	f = bu - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	a7 = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a7 | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a7 | base.I64_extend_i32_u(f+12)
	Fn8594(m, 16778292, f+16, 19778956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(am+1))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(q) < uint32(P) {
		goto A
	}
	if uint32(P) < uint32(p) {
		goto B
	}
	an = P
C:
	if uint32(q) < uint32(N) {
		goto D
	}
	ao = N
E:
	if uint32(ao) < uint32(an) {
		goto z
	}
	if uint32(w) <= uint32(j) {
		aF = c
		aG = j
		aH = p
		aI = q
		goto i
	}
	e = c
	x = j
	G = L
	H = O
	y = p
	z = q
F:
	A = y & 255
	r = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if uint32(r) < uint32(A) {
		goto G
	}
	ap = r
H:
	s = z & 255
	aq = G + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if uint32(s) < uint32(d) {
		goto I
	}
	ar = d
J:
	if uint32(ar) < uint32(ap) {
		aF = e
		aG = x
		aH = y
		aI = z
		goto i
	}
	bc = base.B2i32(uint32(A) < uint32(r))
	if uint32(A) < uint32(r) {
		goto K
	}
	if uint32(s) <= uint32(d) {
		aP = e
		aQ = x
		goto g
	}
K:
	if uint32(A) < uint32(r) {
		goto L
	}
	if uint32(d) < uint32(s) {
		goto M
	}
	Fn8594(m, 20090336, 81, 20090376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != bm {
		aC = O
		goto j
	}
	bn = m.G0
	l = bn - 16
	m.G0 = l
	W = 4
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = az << 1
	if uint32(W) < uint32(aA) {
		goto N
	}
	X = W
O:
	aB = 1
	Fn12063(m, l+W, az, bo, X, aB, 2)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bp != aB {
		goto P
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, bq, br)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	an = p
	goto C
D:
	ao = q
	goto E
Q:
	Z = w
	E = B
	aa = D
	ab = C
	goto b
G:
	ap = A
	goto H
I:
	ar = s
	goto J
c:
	if uint32(U&255) <= uint32(s) {
		goto R
	}
	Z = x
	E = B
	aa = D
	ab = C
	goto b
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != bd {
		S = H
		goto k
	}
	be = m.G0
	k = be - 16
	m.G0 = k
	Q = 4
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = at << 1
	if uint32(Q) < uint32(au) {
		goto T
	}
	R = Q
U:
	av = 1
	Fn12063(m, k+Q, at, bf, R, av, 2)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bg != av {
		goto V
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, bh, bi)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	B = e
	U = d
	V = H
	C = z
	D = d + 1
	goto c
L:
	as = r + -1
	if uint32(d) < uint32(s) {
		goto S
	}
	B = e
	U = d
	V = H
	C = as
	D = y
	goto c
k:
	T = 1
	aw = S + e<<(uint(T)%32)
	*(*uint8)(unsafe.Add(a, uint32(aw)+1)) = uint8(as)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(y)
	ax = e + T
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	B = ax
	U = bl
	V = S
	C = z
	D = d + T
	goto c
W:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = bk
	goto k
T:
	R = au
	goto U
V:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj
	m.G0 = k + 16
	goto W
R:
	ay = x + 1
	if w != ay {
		e = B
		x = ay
		G = G + 2
		H = V
		y = D
		z = C
		goto F
	}
	goto Q
j:
	Y = 1
	aD = c + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aD
	aE = aC + c<<(uint(Y)%32)
	*(*uint8)(unsafe.Add(a, uint32(aE)+1)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(p)
	g = i + Y
	t = aD
	I = j
	goto d
X:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = bt
	goto j
N:
	X = aA
	goto O
P:
	bs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs
	m.G0 = l + 16
	goto X
h:
	aM = 1
	aN = E + aM
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = bC + E<<(uint(aM)%32)
	*(*uint8)(unsafe.Add(a, uint32(aO)+1)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(aa)
	aP = aN
	aQ = Z
	goto g
w:
	ad = aK
	goto x
y:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bB
	m.G0 = n + 16
	goto h
e:
	if uint32(u) < uint32(b) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if u == b {
		goto Y
	}
	a1 = u - b
	a2 = a1 << 1
	if a2 == 0 {
		goto Z
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a3, a3+b<<1, a2)
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
Y:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bP != 0 {
		goto aa
	}
	a4 = 0
ab:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(a4)
	goto a
ac:
	u = aj
	goto e
f:
	aY = aX + ae
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(bE)
	ai = 1
	aj = F + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*uint8)(unsafe.Add(a, uint32(aY+ai))) = uint8(bF)
	aZ = 2
	a0 = J + ai
	if b != a0 {
		J = a0
		F = aj
		ae = ae + aZ
		af = af + aZ
		goto p
	}
	goto ac
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = bN
	goto f
r:
	ah = aV
	goto s
t:
	bM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM
	m.G0 = o + 16
	goto ad
aa:
	a4 = bO
	goto ab
v:
	Fn8618(m, 0, a6, u, a5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, b, I, J, K, q, r, L, N, s, t, k, u, v, O, j int32
	var P, Q, d, R, S, T, w, x, U, y, V, z, l, g, c, n int32
	var A, W, X, o, Y, B, C, D, i, Z, E, F, aa, ab, p, ac int32
	var e, ad, ae, f, af, h int32
	var ag, ah, ai, aj, G int64
	H = m.G0
	b = H - 64
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if J == 1 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ag^2|ah == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if K == 2 {
		goto h
	}
	q = l1 + 216
	r = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+354)))
	if L != 1 {
		s = 0
		goto i
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+355)))
	s = N
i:
	Fn11534(m, b+8, l0, q, l2)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 2 {
		j = t
		goto j
	}
	if k&s&1 == 0 {
		w = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11533(m, b+48, l2, t, u, u, l0, q)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v != 2 {
		w = v
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = O
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(P) < 2 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+36)
	Q = m.G0
	d = Q - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16779917
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return h
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	G = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(int32(4630))<<(uint(G)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4956))<<(uint(G)%64) | base.I64_extend_i32_u(b+36)
	ae = m.G0
	f = ae - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 16778523
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766456
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if uint32(g) < uint32(p) {
		goto b
	}
	if uint32(p+1) < uint32(c) {
		goto b
	}
	ac = m.G0
	e = ac - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 145
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19771924
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19772028
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = 0
	goto a
n:
	Fn8672(m, 19631636, 43, 19772044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19779544, 81, 19771996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = 8
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1712))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+1716))
	V = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = U + (V+-1)&-8 + x
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	A = *(*int32)(unsafe.Add(a, uint32(y)+20))
	m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+x, z, l, g, c, n)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W != 1 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if X&1 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if uint32(g) < uint32(o) {
		goto b
	}
	if uint32(o+1) < uint32(c) {
		goto b
	}
	Fn8594(m, 19779544, 81, 19772060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = base.B2i32(w == 1)
	goto a
k:
	Fn12726(m, j)
	a = m.M
	T = Fn11710(m, l0, l1, l2)
	a = m.M
	h = T
	goto a
g:
	S = Fn11710(m, l0, l1, l2)
	a = m.M
	h = S
	goto a
p:
	ab = Fn11710(m, l0, l1, l2)
	a = m.M
	h = ab
	goto a
q:
	Fn8672(m, 19631636, 43, 19772012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 0
	goto a
o:
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ai^2|aj == 0 {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	B = 0
	C = c
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	if uint32(g) < uint32(i) {
		goto b
	}
	if uint32(i+1) < uint32(c) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if Z == 2 {
		goto n
	}
	Fn11702(m, b+48, l0+656, l1+408, b+8, B)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if E == 0 {
		goto s
	}
	if E == 2 {
		goto p
	}
	h = 1
	goto a
s:
	if uint32(n) <= uint32(C) {
		goto m
	}
	if D == -1 {
		goto q
	}
	F = D + 1
	m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, b+8, z, l, g, F, n)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa != 0 {
		B = i
		C = F
		goto r
	}
	goto c
	goto c
}
func Fn11890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, l, n, H, I, o, h, i, j, p, J, f int32
	var K, L, c, N, O, P, Q, R, q, r, s, S, t, T, u, U int32
	var V, v, w, x, W, X, y, k, z, A, B, Y, g, Z, aa, ab int32
	var C, ac, d, ad, ae, e, af int32
	var ag, ah, ai, aj, ak, al, am, an int64
	D = m.G0
	b = D - 64
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if E == 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if F == 1 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ag^2|ah == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if G == 2 {
		goto h
	}
	l = l2 + 216
	n = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+354)))
	if H != 1 {
		o = 0
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n)+355)))
	o = I
i:
	Fn11534(m, b+8, l1, l, l3)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 2 {
		f = h
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i&o&1 == 0 {
		q = h
		r = i
		s = j
		goto b
	}
	Fn11533(m, b+48, l3, h, j, j, l1, l)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if p != 2 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = J
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(K) < 2 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+36)
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16779917
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return
m:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+60)
	ae = m.G0
	e = ae - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16779917
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8672(m, 19631636, 43, 19772760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 149
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19770656
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19770732
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8594(m, 19779544, 81, 19770748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19779544, 81, 19771996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(S)
	t = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	T = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if U == u {
		goto p
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al^2|am == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if V == 2 {
		goto n
	}
	v = l2 + 408
	w = l1 + 656
	x = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x)+354)))
	if W != 1 {
		y = 0
		goto s
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x)+355)))
	y = X
s:
	Fn11558(m, b+48, w, v, b+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if z == 2 {
		g = k
		goto t
	}
	if z != 1 {
		goto c
	}
	if y&1 == 0 {
		C = k
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11557(m, b+36, b+8, k, A, A, w, v)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B != 2 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = Y
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(Z) {
		goto m
	}
	Fn12726(m, g)
	a = m.M
	Fn11706(m, b+8, l1, l2, l3)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aa == 0 {
		goto q
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(an, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	goto a
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	q = R
	r = p
	s = Q
	goto b
l:
	Fn12726(m, f)
	a = m.M
	Fn11706(m, b+8, l1, l2, l3)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != 1 {
		goto v
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(aj, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
g:
	Fn11706(m, b+8, l1, l2, l3)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 1 {
		goto r
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = base.I64_rotl(ai, int64(32))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
u:
	if B == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	C = ab
	goto d
}
func Fn11963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, i, z, j, A, l, B, k, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, n, o, p, e, S, T, U, V int32
	var W, X, Y, Z, aa, ab, d, q, ac, ad, ae, af, ag, r, s, f int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, c, t, u int32
	var au, v, w, x, g, av, aw, ax, ay, az, aA, aB, aC, aD, h int32
	var aE, aF int64
	y = m.G0
	b = y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 19776871, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if A != 0 {
		t = 1
		goto e
	}
	l = l0 + 4
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if B&128 != 0 {
		goto f
	}
	k = 1
	C = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630303, 3)
	a = m.M
	if C != 0 {
		c = k
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19775963, 3)
	a = m.M
	if G != 0 {
		c = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 19776222, 2)
	a = m.M
	if K != 0 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 19775690, 11)
	a = m.M
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	R = Fn8678(m, b+36, 19775701, 2, b+20, 4991)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	p = n | o
	if n != 1 {
		c = p
		goto a
	}
	if o&1 != 0 {
		c = p
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if S&128 != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, T, 19630533, 2)
	a = m.M
	c = W
a:
	t = c & 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(t)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(u)
	au = Fn8678(m, b+12, 19776874, 10, b+8, 5004)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	x = v | w
	if v != u {
		h = x
		goto b
	}
	if w&1 != 0 {
		h = x
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if av&128 != 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, 19630533, 2)
	a = m.M
	h = az
b:
	m.G0 = b + 64
	return h & 1
f:
	ab = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630306, 3)
	a = m.M
	if ab != 0 {
		c = 1
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19630584
	aF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
	q = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	ac = Fn9216(m, q, 19775963, 3)
	a = m.M
	if ac != 0 {
		c = d
		goto a
	}
	ad = Fn9216(m, b+20, 19776222, 2)
	a = m.M
	if ad != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	ae = Fn9216(m, b+20, 19775690, 11)
	a = m.M
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 36
	ag = Fn8678(m, b+56, 19775701, 2, b+52, 4991)
	a = m.M
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if s != 1 {
		goto d
	}
	if r&1 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if ah&128 != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, ai, 19630533, 2)
	a = m.M
	if al == 0 {
		goto c
	}
	c = d
	goto a
g:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19774971, 1)
	a = m.M
	c = aa
	goto a
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, aq, 19630309, 2)
	a = m.M
	c = at
	goto a
i:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, am, 19774971, 1)
	a = m.M
	if ap != 0 {
		c = d
		goto a
	}
	goto c
d:
	if s != 0 {
		c = d
		goto a
	}
	if r&1 != 0 {
		c = d
		goto a
	}
	goto c
h:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, aA, 19774971, 1)
	a = m.M
	h = aD
	goto b
}
func Fn12009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, i, A, j, B, C, k, D, E, F, G, H, I, J, K int32
	var L, N, l, O, P, Q, R, S, n, o, p, e, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, d, q, ad, ae, r, af, ag, ah, s, t int32
	var f, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, c, u int32
	var v, av, w, x, y, g, aw, ax, ay, az, aA, aB, aC, aD, aE, h int32
	var aF, aG int64
	z = m.G0
	b = z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 72
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 19776871, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	if B != 0 {
		u = 1
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if C&128 != 0 {
		goto f
	}
	k = 1
	D = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630303, 3)
	a = m.M
	if D != 0 {
		c = k
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, 19775963, 3)
	a = m.M
	if H != 0 {
		c = k
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, 19776222, 2)
	a = m.M
	if L != 0 {
		c = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 6
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, N, 19775751, l)
	a = m.M
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	S = Fn8678(m, b+36, 19775757, l, b+20, 4997)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	p = n | o
	if n != 1 {
		c = p
		goto a
	}
	if o&1 != 0 {
		c = p
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(S)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if T&128 != 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, 19630533, 2)
	a = m.M
	c = X
a:
	u = c & 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(u)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(v)
	av = Fn8678(m, b+12, 19776874, 10, b+8, 5004)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	y = w | x
	if w != v {
		h = y
		goto b
	}
	if x&1 != 0 {
		h = y
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if aw&128 != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, 19630533, 2)
	a = m.M
	h = aA
b:
	m.G0 = b + 64
	return h & 1
f:
	ac = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630306, 3)
	a = m.M
	if ac != 0 {
		c = 1
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 19630584
	aG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 35
	q = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	ad = Fn9216(m, q, 19775963, 3)
	a = m.M
	if ad != 0 {
		c = d
		goto a
	}
	ae = Fn9216(m, b+20, 19776222, 2)
	a = m.M
	if ae != 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	r = 6
	af = Fn9216(m, b+20, 19775751, r)
	a = m.M
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 36
	ah = Fn8678(m, b+56, 19775757, r, b+52, 4997)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	if t != 1 {
		goto d
	}
	if s&1 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if ai&128 != 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, aj, 19630533, 2)
	a = m.M
	if am == 0 {
		goto c
	}
	c = d
	goto a
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19774971, 1)
	a = m.M
	c = ab
	goto a
c:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, ar, 19630309, 2)
	a = m.M
	c = au
	goto a
i:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, an, 19774971, 1)
	a = m.M
	if aq != 0 {
		c = d
		goto a
	}
	goto c
d:
	if t != 0 {
		c = d
		goto a
	}
	if s&1 != 0 {
		c = d
		goto a
	}
	goto c
h:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aB, 19774971, 1)
	a = m.M
	h = aE
	goto b
}
func Fn12083(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a5, j, e, b, L, N, al, am, an, a6, ao, ap, O, aq, P, ar int32
	var as, Q, R, q, at, au, av, F, aw, G, ax, r, s, ay, az, t int32
	var u, f, c, k, l, H, S, I, aA, J, aB, v, w, T, U, aC int32
	var aD, aE, x, y, z, d, aF, aG, aH, V, aI, aJ, a7, a8, a9, aK int32
	var ba, g, W, aL, X, aM, bb, aN, Y, Z, bc, bd, be, bf, bg, bh int32
	var aO, aa, aP, ab, aQ, bi, aR, bj, h, ac, aS, ad, aT, bk, aU, ae int32
	var af, bl, bm, bn, bo, bp, bq, n, A, ag, B, br, aV, aW, bs, bt int32
	var i, ah, aX, ai, aY, bu, aZ, aj, ak, bv, bw, bx, by, bz, bA, o int32
	var C, K, a0, a1, D, E, p, a2, a3, a4, bB int32
	_ = br
	a5 = m.G0
	j = a5 - 16
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch b {
	case 0:
		t = l1
		u = l2
		f = b
		c = b
		goto a
	case 1:
		P = 0
		goto j
	default:
	}
	L = 0
	N = b
k:
	al = int32(uint32(N) >> 1)
	am = al + L
	an = e + am<<3
	a6 = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if ao == l1 {
		goto l
	}
	ap = base.B2i32(uint32(l1) < uint32(ao))
m:
	if ap != 0 {
		goto n
	}
	O = am
o:
	aq = N - al
	if 1 < uint32(aq) {
		L = O
		N = aq
		goto k
	}
	P = O
j:
	ar = e + P<<3
	as = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)))
	if Q == l1 {
		goto p
	}
	R = base.B2i32(uint32(l1) < uint32(Q)) - base.B2i32(uint32(Q) < uint32(l1))
q:
	if R&255 == 0 {
		goto c
	}
	q = P + base.B2i32(R == -1)
	if q != 0 {
		goto r
	}
	at = 0
	t = l1
	u = l2
	f = at
	c = at
a:
	if uint32(b) <= uint32(f) {
		aD = t
		aE = u
		x = f
		goto d
	}
	k = t
	l = u
	H = e + f<<3
	S = f
s:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(I) < uint32(k) {
		goto t
	}
	aA = I
u:
	J = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if uint32(l) < uint32(J) {
		goto v
	}
	aB = J
w:
	if uint32(aB+1) < uint32(aA) {
		aD = k
		aE = l
		x = S
		goto d
	}
	if uint32(k) < uint32(I) {
		goto x
	}
	v = I
y:
	if uint32(J) < uint32(l) {
		goto z
	}
	w = J
A:
	if uint32(w) < uint32(v) {
		goto B
	}
	T = w
C:
	if uint32(v) < uint32(w) {
		goto D
	}
	U = w
E:
	aC = S + 1
	if b != aC {
		k = U
		l = T
		H = H + 8
		S = aC
		goto s
	}
	y = U
	z = T
	d = b
F:
	if uint32(c) <= uint32(d) {
		goto G
	}
	aF = 1
	aG = d
	aH = c
H:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aF
	V = j + 4
	aI = 19778612
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a7 != 1 {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	Fn8618(m, aJ, a8, b, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = j + 16
	return
l:
	ap = base.B2i32(uint32(l2) < uint32(a6))
	goto m
n:
	O = L
	goto o
p:
	R = base.B2i32(uint32(l2) < uint32(as)) - base.B2i32(uint32(as) < uint32(l2))
	goto q
r:
	au = q + -1
	av = e + au<<3
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(l1) < uint32(F) {
		goto J
	}
	aw = l1
K:
	G = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if uint32(G) < uint32(l2) {
		goto L
	}
	ax = l2
M:
	if !(uint32(aw) <= uint32(ax+1)) {
		t = l1
		u = l2
		f = q
		c = q
		goto a
	}
	if uint32(F) < uint32(l1) {
		goto N
	}
	r = l1
O:
	if uint32(l2) < uint32(G) {
		goto P
	}
	s = l2
Q:
	if uint32(s) < uint32(r) {
		goto R
	}
	ay = s
S:
	if uint32(r) < uint32(s) {
		goto T
	}
	az = s
U:
	t = az
	u = ay
	f = q
	c = au
	goto a
J:
	aw = F
	goto K
L:
	ax = G
	goto M
N:
	r = F
	goto O
P:
	s = G
	goto Q
R:
	ay = r
	goto S
T:
	az = r
	goto U
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if b != d {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a9 != c {
		aO = e
		aa = c
		goto e
	}
	aK = 1
	ba = m.G0
	g = ba - 16
	m.G0 = g
	W = aK + c
	if uint32(aK) <= uint32(W) {
		goto W
	}
	aL = 0
	Fn8633(m, aL, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if uint32(x) <= uint32(b) {
		y = aD
		z = aE
		d = x
		goto F
	}
	aF = 0
	aG = x
	aH = x
	goto H
t:
	aA = k
	goto u
v:
	aB = l
	goto w
x:
	v = k
	goto y
z:
	w = l
	goto A
B:
	T = v
	goto C
D:
	U = v
	goto E
I:
	Fn8618(m, 0, aJ, b, aI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	goto c
V:
	ab = b - d
	if uint32(d) <= uint32(c) {
		goto X
	}
	aQ = e + c<<3
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aQ))) = y
	D = e
	E = d
	p = c + 1
b:
	if E == p {
		goto g
	}
	a2 = ab << 3
	if a2 == 0 {
		goto g
	}
	a3 = 3
	base.MemoryCopy(m, D+p<<(uint(a3)%32), D+E<<(uint(a3)%32), a2)
g:
	a4 = p + ab
	goto f
e:
	aP = aO + aa<<3
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aP))) = y
	a4 = aa + 1
	goto f
Y:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = bg
	aa = bh
	goto e
W:
	X = 4
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = aM << 1
	if uint32(W) < uint32(aN) {
		goto Z
	}
	Y = W
aa:
	if uint32(Y) < uint32(X) {
		goto ab
	}
	Z = Y
ac:
	Fn12063(m, g+X, aM, bb, Z, 4, 8)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bc != 1 {
		goto ad
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn8633(m, bd, be)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Y = aN
	goto aa
ab:
	Z = X
	goto ac
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bf
	m.G0 = g + 16
	goto Y
X:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi != b {
		n = e
		A = c
		goto h
	}
	aR = 1
	bj = m.G0
	h = bj - 16
	m.G0 = h
	ac = aR + b
	if uint32(aR) <= uint32(ac) {
		goto ae
	}
	aS = 0
	Fn8633(m, aS, aS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ag = d + 1
	B = ab << 3
	br = base.B2i32(B == 0)
	if B == 0 {
		goto af
	}
	aV = 3
	base.MemoryCopy(m, n+ag<<(uint(aV)%32), n+d<<(uint(aV)%32), B)
af:
	if uint32(d) < uint32(A) {
		goto ag
	}
	aW = n + A<<3
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aW))) = y
	D = n
	E = ag
	p = A + 1
	goto b
ah:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = bq
	A = bp
	goto h
ae:
	ad = 4
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = aT << 1
	if uint32(ac) < uint32(aU) {
		goto ai
	}
	ae = ac
aj:
	if uint32(ae) < uint32(ad) {
		goto ak
	}
	af = ae
al:
	Fn12063(m, h+ad, aT, bk, af, 4, 8)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bl != 1 {
		goto am
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn8633(m, bm, bn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ae = aU
	goto aj
ak:
	af = ad
	goto al
am:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo
	m.G0 = h + 16
	goto ah
ag:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bs != b+1 {
		o = n
		C = A
		goto i
	}
	bt = m.G0
	i = bt - 16
	m.G0 = i
	ah = b + 2
	if 1 <= uint32(ah) {
		goto an
	}
	aX = 0
	Fn8633(m, aX, aX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	K = d + 2
	if B == 0 {
		goto ao
	}
	a0 = 3
	base.MemoryCopy(m, o+K<<(uint(a0)%32), o+ag<<(uint(a0)%32), B)
ao:
	if uint32(K) <= uint32(C) {
		D = o
		E = K
		p = C
		goto b
	}
	a1 = o + C<<3
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(a1))) = y
	D = o
	E = K
	p = C + 1
	goto b
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = bA
	C = bz
	goto i
an:
	ai = 4
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aZ = aY << 1
	if uint32(ah) < uint32(aZ) {
		goto aq
	}
	aj = ah
ar:
	if uint32(aj) < uint32(ai) {
		goto as
	}
	ak = aj
at:
	Fn12063(m, i+ai, aY, bu, ak, 4, 8)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bv != 1 {
		goto au
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn8633(m, bw, bx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	aj = aZ
	goto ar
as:
	ak = ai
	goto at
au:
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by
	m.G0 = i + 16
	goto ap
}
func Fn12305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, au, b, c, h, d, av, f, aw, p, q, n, ax, e, i, ay int32
	var z, Q, az, aA, R, S, r, s, aB, j, A, T, U, aC, V, W int32
	var B, C, aD, aE, aF, aG, aH, aI, D, t, E, aJ, X, u, v, aK int32
	var k, F, Y, Z, aL, aa, ab, G, H, aM, aN, aO, aP, aQ, ac, aR int32
	var I, aS, aT, ad, aU, w, aV, aW, ae, af, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ag, ah, ai, aj, ak, o, al, am, a5, a6, a7, an, x, ao int32
	var a8, l, J, ap, aq, a9, ar, as, K, L, ba, bb, bc, bd, be, y int32
	var bf, N, O, bg, bh, bi, bj, bk, bl, g int32
	var at int64
	_ = aw
	P = 0
	au = m.G0
	b = au - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d == P {
		goto a
	}
	if uint32(d) < uint32(c) {
		goto j
	}
	if c == d {
		goto a
	}
k:
	Fn11158(m, h, c, d, c, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = c - d
	aw = base.B2i32(c == d)
	if c == d {
		q = 1
		goto e
	}
	p = Fn12723(m, f)
	a = m.M
	if p == 0 {
		goto l
	}
	if f == 0 {
		q = p
		goto e
	}
	base.MemoryCopy(m, p, h+d, f)
	q = p
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(n) <= uint32(c) {
		goto m
	}
	e = c
n:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto b
	}
	if uint32(i) < uint32(e) {
		goto o
	}
	if e == i {
		goto b
	}
p:
	Fn11158(m, h, e, i, e, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	av = int32(*(*int8)(unsafe.Add(a, uint32(h+d))))
	if av < -64 {
		goto k
	}
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	e = n
	goto n
l:
	Fn8571(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if n == 0 {
		goto c
	}
	if uint32(c) <= uint32(n) {
		goto c
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(h+n))))
	if -65 < ax {
		goto c
	}
	Fn8594(m, 20105404, 97, 20106376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = l0 + 16
	if uint32(e-i) < 3 {
		goto q
	}
	Q = h + i
	az = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	if (az^12090|(aA^47))&65535 == 0 {
		ad = P
		goto f
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if R != e {
		D = h
		t = R
		goto g
	}
	S = 16
	r = l0 + S
	s = 1
	aB = m.G0
	j = aB - S
	m.G0 = j
	A = s + e
	if uint32(s) <= uint32(A) {
		goto r
	}
	T = 0
	Fn8633(m, T, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(h+i))))
	if ay < -64 {
		goto p
	}
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(5031))<<32 | base.I64_extend_i32_u(l1)
	aU = Fn8682(m, z, 20107028, 16780778, b)
	a = m.M
	if aU != 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+1))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+3)) = aW
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch aX {
	default:
	case 1:
		goto t
	case 2:
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+3))
	if a3 < 1 {
		ag = w
		goto v
	}
	Fn12726(m, af)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = a4
v:
	ah = base.B2i32(ae != 0)
	ai = ag
	aj = z
w:
	ak = ah
	o = ai
	al = aj
	am = ad
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+53)) = al
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(ak)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+57)) = uint16(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+59)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = af
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(f) <= uint32(a7-o) {
		goto y
	}
	an = 16
	x = l0 + an
	ao = 1
	a8 = m.G0
	l = a8 - an
	m.G0 = l
	J = f + o
	if uint32(f) <= uint32(J) {
		goto z
	}
	ap = 0
	Fn8633(m, ap, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	E = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	aJ = 47
	*(*uint8)(unsafe.Add(a, uint32(D+e))) = uint8(aJ)
	if t != E {
		ac = D
		goto h
	}
	X = 16
	u = l0 + X
	v = 1
	aK = m.G0
	k = aK - X
	m.G0 = k
	F = v + t
	if uint32(v) <= uint32(F) {
		goto A
	}
	Y = 0
	Fn8633(m, Y, Y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = aI
	t = aH
	goto g
r:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = 8
	W = U << 1
	if uint32(A) < uint32(W) {
		goto C
	}
	B = A
D:
	if uint32(B) < uint32(V) {
		goto E
	}
	C = B
F:
	Fn12274(m, j+4, U, aC, C, s, s)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aD != 1 {
		goto G
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, aE, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	B = W
	goto D
E:
	C = V
	goto F
G:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aG
	m.G0 = j + 16
	goto B
h:
	aR = 47
	*(*uint8)(unsafe.Add(a, uint32(ac+E))) = uint8(aR)
	I = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + I
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aS + I
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aT + I
	ad = t
	goto f
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = aQ
	goto h
A:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aa = 8
	ab = Z << 1
	if uint32(F) < uint32(ab) {
		goto I
	}
	G = F
J:
	if uint32(G) < uint32(aa) {
		goto K
	}
	H = G
L:
	Fn12274(m, k+4, Z, aL, H, v, v)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aM != 1 {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn8633(m, aN, aO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	G = ab
	goto J
K:
	H = aa
	goto L
M:
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aP
	m.G0 = k + 16
	goto H
s:
	bl = m.G0
	g = bl - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 20105892
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 15
	at = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(at)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(at)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20106392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(a1)
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = 3
	o = w
	al = a2
	am = aZ
	goto x
t:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = 2
	ai = w
	aj = aY
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N + f
	O = o - d
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = O + bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh != 1 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + bi
N:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bj != 1 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O + bk
O:
	if c != d {
		Fn12726(m, q)
		a = m.M
	}
	m.G0 = b + 16
	return
i:
	if f == 0 {
		N = y
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, bf+y, q, f)
	N = y
	goto d
y:
	if c == d {
		N = o
		goto d
	}
	y = o
	goto i
P:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = be
	goto i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ar = 8
	as = aq << 1
	if uint32(J) < uint32(as) {
		goto Q
	}
	K = J
R:
	if uint32(K) < uint32(ar) {
		goto S
	}
	L = K
T:
	Fn12274(m, l+4, aq, a9, L, ao, ao)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ba != 1 {
		goto U
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn8633(m, bb, bc)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	K = as
	goto R
S:
	L = ar
	goto T
U:
	bd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bd
	m.G0 = l + 16
	goto P
}
func Fn12439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, h, G, f, o, i, H, u, v, I, c, w, J, j, d, x int32
	var ah, k, K, p, g, q, y, L, N, e, O, P, b, Q, ai, aj int32
	var ak, al, r, R, am, an, ao, ap, aq, ar, as, at, S, T, U, l int32
	var V, W, X, z, au, Y, Z, A, av, aa, B, C, ab, ac, ad, D int32
	var aw, ae, af, s int32
	var t, E, F, n, ax, ay int64
	ag = m.G0
	h = ag - 16
	m.G0 = h
	G = 1
	f = h - (l1<<(uint(G)%32)|G)*48
	m.G0 = f
	if l1 != 0 {
		goto e
	}
	p = 0
f:
	if l2 == 0 {
		q = p
		goto g
	}
	g = f + p*48
	n = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = n
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = n
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	ay = int64(*(*int32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ax*1000000000 + ay
	q = p + 1
g:
	y = f - q<<5
	m.G0 = y
	L = Fn12371(m, f, y, q, h+12)
	a = m.M
	if L != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if N == 0 {
		goto i
	}
	e = y
	O = N
j:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	if 1 < uint32((P+-1)&255) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+8))))
	switch Q {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6, 7:
		goto l
	case 8:
		goto m
	default:
	}
	if Q == 64 {
		goto n
	}
l:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	al = ak | 4096
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(al)
a:
	S = O + -1
	if S != 0 {
		e = e + 32
		O = S
		goto j
	}
i:
	if l1 != 0 {
		goto o
	}
	s = 0
b:
	m.G0 = h + 16
	return s
d:
	s = -1
	goto b
e:
	o = l0
	i = 0
	t = base.I64_extend_i32_u(l0)
	H = l1
p:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if u < 0 {
		k = i
		goto c
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	I = v & 1
	if I == 0 {
		j = i
		goto q
	}
	c = f + i*48
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+9)) = w
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w
	j = i + J
q:
	if v&2 == 0 {
		goto r
	}
	d = f + j*48
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+9)) = x
	ah = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ah)
	*(*int64)(unsafe.Add(a, uint32(d))) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	F = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = x
	k = j + 1
c:
	K = H + -1
	if K != 0 {
		o = o + 8
		i = k
		t = t + 8
		H = K
		goto p
	}
	p = k
	goto f
r:
	if v&65023 == 0 {
		k = j
		goto c
	}
	if I != 0 {
		k = j
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 52
	goto d
h:
	if q != 0 {
		goto s
	}
	af = 58
t:
	*(*int32)(unsafe.Add(a, _consts[25])) = af
	goto d
n:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	at = as | 8192
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(at)
	goto a
k:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if P&255 != 1 {
		goto u
	}
	R = 1
	am = r | R
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if an&R == 0 {
		goto a
	}
	ao = r | 8193
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(ao)
	goto a
m:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aj = ai | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(aj)
	goto a
u:
	ap = r | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+24))))
	if aq&1 == 0 {
		goto a
	}
	ar = r | 8194
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(ar)
	goto a
o:
	T = 0
	if l1 == 1 {
		ab = T
		ac = T
		goto v
	}
	U = 0
	l = l0 + 14
	V = U
	W = U
w:
	X = l + -8
	z = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if z&8192 == 0 {
		Y = z
		goto x
	}
	au = z & 65533
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(au)
	Y = 1
x:
	Z = 0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if A&8192 == Z {
		aa = A
		goto y
	}
	av = A & 65533
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(av)
	aa = 1
y:
	B = V + base.B2i32(Y != Z) + base.B2i32(aa != 0)
	C = W + 2
	if l1&-2 != C {
		l = l + 16
		V = B
		W = C
		goto w
	}
	if l1&1 == 0 {
		s = B
		goto b
	}
	ab = B
	ac = C
v:
	ad = l0 + ac<<3
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if D&8192 == 0 {
		ae = D
		goto z
	}
	aw = D & 65533
	*(*uint16)(unsafe.Add(a, uint32(ad)+6)) = uint16(aw)
	ae = 1
z:
	s = ab + base.B2i32(ae != 0)
	goto b
s:
	af = L
	goto t
}
