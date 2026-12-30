//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p82"
	"math"
	"unsafe"
)

func Fn287(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, e, k, N, O, bA, P, Q, R, S, bB, bC, T, l, bD int32
	var bE, bF, r, bG, U, bH, V, W, X, Y, f, n, Z, aa, bI, ab int32
	var ac, ad, ae, bJ, bK, af, bL, ag, ah, bM, bN, g, bO, o, bP, bQ int32
	var bR, bS, ai, aj, ak, bT, bU, al, s, am, bV, bW, bX, t, bY, bZ int32
	var b0, b1, b2, b3, u, an, b4, b5, b6, v, b7, b8, c, ao, b9, ca int32
	var ap, w, aq, cb, ar, as, cc, cd, ce, x, cf, at, cg, au, av, ch int32
	var aw, ci, ax, cj, ay, az, ck, aA, cl, aB, y, cm, h, p, aC, aD int32
	var cn, aE, aF, aG, aH, co, cp, aI, z, cq, cr, cs, A, ct, aJ, cu int32
	var aK, aL, aM, aN, cv, cw, cx, i, cy, aO, cz, cA, B, cB, aP, cC int32
	var cD, cE, cF, aQ, q, cG, aR, C, aS, cH, cI, cJ, D, cK, cL, cM int32
	var cN, aT, b, aU, cO, aV, aW, cP, cQ, cR, E, cS, aX, cT, aY, aZ int32
	var a0, cU, cV, a1, cW, a2, cX, F, a3, a4, a5, a6, cY, a7, cZ, a8 int32
	var c0, a9, c1, ba, c2, c3, c4, G, c5, bb, c6, bc, bd, be, c7, c8 int32
	var c9, H, da, bf, db, bg, d, dc, bh, bi, dd, de, df, I, dg, bj int32
	var dh, bk, bl, bm, di, dj, bn, bo, dk, bp, dl, J, bq, br, bs, bt int32
	var dm, bu, dn, bv, do, bw, bx, dp, j, dq, by, bz int32
	_, _ = cY, dm
	K = l0 + 88
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	if L == 4000 {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e != 0 {
		goto w
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bC != 0 {
		j = 0
		goto d
	}
	T = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != bD {
		r = l
		goto x
	}
	bE = Fn64(m, l0)
	a = m.M
	if bE < 0 {
		goto y
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = bF
x:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	U = *(*int32)(unsafe.Add(a, uint32(bG+r<<2)))
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if bH != 7 {
		V = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r + 1
	V = U
z:
	W = V
A:
	if W == 0 {
		goto e
	}
	X = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
	if Y == 4000 {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto B
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bB, 16915269)
	a = m.M
	goto l
w:
	k = m.G0
	N = *(*int32)(unsafe.Add(a, uint32(e+788)))
	O = 8192
	if uint32(N+O) < uint32(k) {
		S = 0
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if bA != 0 {
		Q = 1
		R = N
		goto D
	}
	Fn3722(m, e)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e+788)))
	Q = base.B2i32(uint32(k) <= uint32(P+O))
	R = P
D:
	S = Q & base.B2i32(uint32(R+-16384) <= uint32(k))
C:
	m.G0 = k
	if S == 0 {
		goto l
	}
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = bz + -1
	return by
d:
	dq = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	by = j
	bz = dq
	goto n
o:
	j = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(T))) = l
	aA = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cl == aA {
		j = aA
		goto d
	}
	aB = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(aB)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cm != 0 {
		by = 0
		bz = y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = y + 1
	if y == 4000 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto E
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	W = 0
	goto A
q:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK != 0 {
		goto f
	}
	af = l0 + 8
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = l0 + 88
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah + 1
	if ah == 4000 {
		goto F
	}
	bM = Fn4805(m)
	a = m.M
	bN = Fn3721(m, bM, 1)
	a = m.M
	if bN == 0 {
		goto G
	}
F:
	Fn95(m, l0)
	a = m.M
G:
	g = 0
	bO = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bO != 0 {
		c = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != bP {
		goto r
	}
	bQ = Fn64(m, l0)
	a = m.M
	if -1 < bQ {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	c = 0
a:
	ao = l0 + 88
	b9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = b9 + -1
	if c != 0 {
		w = c
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL
	ca = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ca != 0 {
		goto f
	}
	ap = Fn171(m, l0)
	a = m.M
	if ap == 0 {
		goto f
	}
	w = ap
I:
	aq = l0 + 88
	cb = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cb + -1
	ar = 8
	as = *(*int32)(unsafe.Add(a, uint32(l0+ar)))
	cc = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if as != cc {
		x = as
		goto J
	}
	cd = Fn64(m, l0)
	a = m.M
	if cd < 0 {
		goto K
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	x = ce
J:
	cf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	at = *(*int32)(unsafe.Add(a, uint32(cf+x<<2)))
	cg = *(*int32)(unsafe.Add(a, uint32(at)))
	if cg != ar {
		au = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x + 1
	au = at
L:
	av = au
M:
	if av == 0 {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ch == 0 {
		j = w
		goto d
	}
	aw = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*int32)(unsafe.Add(a, uint32(ci+88)))
	if ax == aw {
		ay = aw
		goto N
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	ay = cj
N:
	if ay == 0 {
		j = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto o
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, bJ, 16915269)
	a = m.M
	goto q
B:
	n = m.G0
	Z = *(*int32)(unsafe.Add(a, uint32(f+788)))
	aa = 8192
	if uint32(Z+aa) < uint32(n) {
		ae = 0
		goto O
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if bI != 0 {
		ac = 1
		ad = Z
		goto P
	}
	Fn3722(m, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f+788)))
	ac = base.B2i32(uint32(n) <= uint32(ab+aa))
	ad = ab
P:
	ae = ac & base.B2i32(uint32(ad+-16384) <= uint32(n))
O:
	m.G0 = n
	if ae == 0 {
		goto q
	}
	goto m
f:
	az = l0 + 88
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ck + -1
	goto e
r:
	bS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(bS+o<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	ak = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	bT = Fn70(m, l0, 588)
	a = m.M
	if bT == 0 {
		goto h
	}
	bU = Fn70(m, l0, 650)
	a = m.M
	if bU == 0 {
		goto h
	}
	al = Fn165(m, l0)
	a = m.M
	if al == 0 {
		goto h
	}
	s = Fn76(m, l0)
	a = m.M
	if s == 0 {
		c = g
		goto a
	}
	am = 20
	bV = *(*int32)(unsafe.Add(a, uint32(s+am)))
	bW = *(*int32)(unsafe.Add(a, uint32(s+24)))
	bX = *(*int32)(unsafe.Add(a, uint32(l0+am)))
	t = Fn3499(m, al, ak, aj, bV, bW, bX)
	a = m.M
	if t == 0 {
		goto Q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bY == 0 {
		c = t
		goto a
	}
Q:
	bZ = Fn4117(m)
	a = m.M
	if bZ == 0 {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
H:
	bR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bR != 0 {
		c = g
		goto a
	}
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b0 != 0 {
		c = g
		goto a
	}
	b1 = Fn70(m, l0, 588)
	a = m.M
	if b1 == 0 {
		goto s
	}
	b2 = Fn192(m, l0)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b3 != 0 {
		goto s
	}
	u = Fn76(m, l0)
	a = m.M
	if u == 0 {
		c = g
		goto a
	}
	an = 20
	b4 = *(*int32)(unsafe.Add(a, uint32(u+an)))
	b5 = *(*int32)(unsafe.Add(a, uint32(u+24)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+an)))
	v = Fn3498(m, b2, ak, aj, b4, b5, b6)
	a = m.M
	if v == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b7 == 0 {
		c = v
		goto a
	}
R:
	b8 = Fn4117(m)
	a = m.M
	if b8 == 0 {
		c = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	av = 0
	goto M
t:
	cp = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cp != 0 {
		goto b
	}
	aI = l0 + 8
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != cq {
		A = z
		goto S
	}
	cr = Fn64(m, l0)
	a = m.M
	if cr < 0 {
		goto T
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = cs
S:
	ct = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ct+A<<2)))
	cu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if cu != 7 {
		aK = 0
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + 1
	aK = aJ
U:
	aL = aK
V:
	if aL == 0 {
		goto i
	}
	aM = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN + 1
	if aN == 4000 {
		goto W
	}
	cv = Fn4805(m)
	a = m.M
	cw = Fn3721(m, cv, 1)
	a = m.M
	if cw == 0 {
		goto X
	}
W:
	Fn95(m, l0)
	a = m.M
X:
	cx = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cx != 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != cy {
		B = 0
		goto Y
	}
	aO = 0
	cz = Fn64(m, l0)
	a = m.M
	if cz < aO {
		goto Z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	B = cA
Y:
	cB = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(cB+i<<2)))
	cC = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	cD = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cE == 0 {
		aQ = B
		goto aa
	}
	if B != 0 {
		goto j
	}
	Fn257(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	aQ = cF
aa:
	q = 0
	if aQ != 0 {
		b = q
		goto c
	}
	cG = Fn70(m, l0, 16)
	a = m.M
	if cG == 0 {
		goto u
	}
	aR = Fn165(m, l0)
	a = m.M
	if aR == 0 {
		goto u
	}
	C = Fn76(m, l0)
	a = m.M
	if C == 0 {
		b = q
		goto c
	}
	aS = 20
	cH = *(*int32)(unsafe.Add(a, uint32(C+aS)))
	cI = *(*int32)(unsafe.Add(a, uint32(C+24)))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	D = Fn3509(m, aR, 1, cD, cC, cH, cI, cJ)
	a = m.M
	if D == 0 {
		goto ab
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cK == 0 {
		b = D
		goto c
	}
ab:
	cL = Fn4117(m)
	a = m.M
	if cL == 0 {
		b = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
j:
	b = 0
c:
	aU = l0 + 88
	cO = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cO + -1
	if b == 0 {
		goto i
	}
	aV = 8
	aW = *(*int32)(unsafe.Add(a, uint32(l0+aV)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aW != cP {
		E = aW
		goto ac
	}
	cQ = Fn64(m, l0)
	a = m.M
	if cQ < 0 {
		goto ad
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = cR
ac:
	cS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(cS+E<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if cT != aV {
		aY = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E + 1
	aY = aX
ae:
	aZ = aY
af:
	if aZ == 0 {
		goto i
	}
	a0 = 0
	cU = *(*int32)(unsafe.Add(a, _consts[2]))
	cV = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	cW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	cX = m.G0
	F = cX - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a0
	a3 = -5
	if a1 == a3 {
		goto ag
	}
	a4 = a1 + 1
ah:
	a5 = -5
	if a2 == a5 {
		goto ai
	}
	a6 = a2 + 1
aj:
	cY = Fn89(m, l0, cU, cV, a4, cW, a6, 16916442, a0)
	a = m.M
	m.G0 = F + 16
	a7 = 0
	cZ = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*int32)(unsafe.Add(a, uint32(cZ+88)))
	if a8 == a7 {
		a9 = a7
		goto ak
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	a9 = c0
ak:
	if a9 != 0 {
		goto v
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	bx = l0 + 88
	dp = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = dp + -1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	co = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, co, 16915269)
	a = m.M
	goto t
E:
	p = m.G0
	aC = *(*int32)(unsafe.Add(a, uint32(h+788)))
	aD = 8192
	if uint32(aC+aD) < uint32(p) {
		aH = 0
		goto al
	}
	cn = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if cn != 0 {
		aF = 1
		aG = aC
		goto am
	}
	Fn3722(m, h)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h+788)))
	aF = base.B2i32(uint32(p) <= uint32(aE+aD))
	aG = aE
am:
	aH = aF & base.B2i32(uint32(aG+-16384) <= uint32(p))
al:
	m.G0 = p
	if aH == 0 {
		goto t
	}
	goto p
v:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(aI))) = z
	c1 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if c1 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ba != c2 {
		G = ba
		goto an
	}
	c3 = Fn64(m, l0)
	a = m.M
	if c3 < 0 {
		goto ao
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = c4
an:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(c5+G<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if c6 != 7 {
		bc = 0
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = G + 1
	bc = bb
ap:
	bd = bc
aq:
	if bd == 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if be != c7 {
		H = be
		goto ar
	}
	c8 = Fn64(m, l0)
	a = m.M
	if c8 < 0 {
		goto as
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = c9
ar:
	da = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(da+H<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(bf)))
	if db != 35 {
		bg = 0
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = H + 1
	bg = bf
at:
	d = bg
au:
	if d == 0 {
		goto b
	}
	dc = Fn165(m, l0)
	a = m.M
	if dc == 0 {
		goto b
	}
	bh = 8
	bi = *(*int32)(unsafe.Add(a, uint32(l0+bh)))
	dd = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if bi != dd {
		I = bi
		goto av
	}
	de = Fn64(m, l0)
	a = m.M
	if de < 0 {
		goto aw
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = df
av:
	dg = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(dg+I<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bj)))
	if dh != bh {
		bk = 0
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = I + 1
	bk = bj
ax:
	bl = bk
ay:
	if bl == 0 {
		goto b
	}
	bm = 0
	di = *(*int32)(unsafe.Add(a, _consts[2]))
	dj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bn = 16
	bo = *(*int32)(unsafe.Add(a, uint32(d+bn)))
	dk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bp = *(*int32)(unsafe.Add(a, uint32(d+24)))
	dl = m.G0
	J = dl - bn
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bm
	bq = -5
	if bo == bq {
		goto az
	}
	br = bo + 1
aA:
	bs = -5
	if bp == bs {
		goto aB
	}
	bt = bp + 1
aC:
	dm = Fn89(m, l0, di, dj, br, dk, bt, 16916511, bm)
	a = m.M
	m.G0 = J + 16
	bu = 0
	dn = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = *(*int32)(unsafe.Add(a, uint32(dn+88)))
	if bv == bu {
		bw = bu
		goto aD
	}
	do = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	bw = do
aD:
	if bw == 0 {
		goto b
	}
	goto v
T:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aL = 0
	goto V
Z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = aO
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	cM = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if cM == 0 {
		b = q
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if cN != 0 {
		b = q
		goto c
	}
	aT = Fn258(m, l0)
	a = m.M
	if aT != 0 {
		b = aT
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	goto j
ad:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aZ = 0
	goto af
ag:
	a4 = a3
	goto ah
ai:
	a6 = a5
	goto aj
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bd = 0
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	bl = 0
	goto ay
az:
	br = bq
	goto aA
aB:
	bt = bs
	goto aC
}
func Fn363(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, e, y, z, f, k, A, B, aB, C, D, E, F, aC, aD, l int32
	var aE, G, aF, aG, o, aH, H, aI, aJ, aK, I, p, g, n, J, K int32
	var aL, L, N, O, P, aM, Q, R, aN, aO, S, aP, aQ, aR, q, aS int32
	var T, aT, U, V, W, aU, d, X, aV, Y, aW, aX, aY, aZ, r, Z int32
	var aa, ab, ac, a0, ad, a1, ae, a2, af, ag, ah, a3, ai, a4, a5, s int32
	var aj, t, ak, al, am, a6, a7, a8, an, a9, ba, u, bb, bc, h, ao int32
	var bd, be, ap, v, bf, w, aq, x, ar, as, i, at, bg, bh, bi, au int32
	var bj, bk, bl, b, j, bm, av, bn, aw, bo, ax, c, bp, ay, az int32
	_ = a0
	aA = m.G0
	e = aA - 16
	m.G0 = e
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if f != 0 {
		goto o
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aD != 0 {
		c = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != aE {
		o = 0
		goto p
	}
	G = 0
	aF = Fn64(m, l0)
	a = m.M
	if aF < G {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	o = aG
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(aH+l<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(H+16)))
	aJ = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aK == 0 {
		aj = o
		goto f
	}
	I = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	if o != 0 {
		ay = 0
		az = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = p + 1
	if p == 4000 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g != 0 {
		goto r
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aC, 16915269)
	a = m.M
	goto e
o:
	k = m.G0
	A = *(*int32)(unsafe.Add(a, uint32(f+788)))
	B = 8192
	if uint32(A+B) < uint32(k) {
		F = 0
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if aB != 0 {
		D = 1
		E = A
		goto t
	}
	Fn3722(m, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f+788)))
	D = base.B2i32(uint32(k) <= uint32(C+B))
	E = C
t:
	F = D & base.B2i32(uint32(E+-16384) <= uint32(k))
s:
	m.G0 = k
	if F == 0 {
		goto e
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = az + -1
	m.G0 = e + 16
	return ay
a:
	bp = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	ay = c
	az = bp
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = G
	goto a
f:
	t = 0
	if aj != 0 {
		c = t
		goto a
	}
	ak = Fn345(m, l0)
	a = m.M
	if ak == 0 {
		goto i
	}
	al = l0 + 88
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am + 1
	if am == 4000 {
		goto u
	}
	a6 = Fn4805(m)
	a = m.M
	a7 = Fn3721(m, a6, 1)
	a = m.M
	if a7 == 0 {
		goto v
	}
u:
	Fn95(m, l0)
	a = m.M
v:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if a8 != 0 {
		h = 0
		goto c
	}
	an = l0 + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	ba = Fn70(m, l0, 698)
	a = m.M
	if ba == 0 {
		goto j
	}
	u = Fn74(m, l0)
	a = m.M
	if u == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bb == 0 {
		h = u
		goto c
	}
	bc = Fn4117(m)
	a = m.M
	if bc == 0 {
		h = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
w:
	h = 0
c:
	ao = l0 + 88
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bd + -1
	be = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if be != 0 {
		goto i
	}
	ap = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v+-1 < ap {
		i = ap
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = v<<2 + bf + -4
	aq = v
x:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(ar+-4) < 3 {
		goto y
	}
	if ar != 0 {
		i = x
		goto k
	}
y:
	as = aq + -1
	if 0 < as {
		w = w + -4
		aq = as
		goto x
	}
	i = x
k:
	if i == 0 {
		c = t
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(i+24)))
	bh = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if h != 0 {
		goto z
	}
	au = 0
A:
	bj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if at != 0 {
		goto B
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bl, 16847170)
	a = m.M
	j = bk
l:
	if j == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bm == 0 {
		c = j
		goto a
	}
C:
	av = 0
	bn = *(*int32)(unsafe.Add(a, _consts[1]))
	aw = *(*int32)(unsafe.Add(a, uint32(bn+88)))
	if aw == av {
		ax = av
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = bo
D:
	if ax == 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q == 0 {
		goto E
	}
	R = l0 + 88
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aN + -1
	s = Q
n:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	aj = s
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aM, 16915269)
	a = m.M
	goto m
r:
	n = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(g+788)))
	K = 8192
	if uint32(J+K) < uint32(n) {
		P = 0
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if aL != 0 {
		N = 1
		O = J
		goto G
	}
	Fn3722(m, g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g+788)))
	N = base.B2i32(uint32(n) <= uint32(L+K))
	O = L
G:
	P = N & base.B2i32(uint32(O+-16384) <= uint32(n))
F:
	m.G0 = n
	if P == 0 {
		goto m
	}
	goto h
E:
	aO = Fn345(m, l0)
	a = m.M
	if aO == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S != aP {
		q = S
		goto H
	}
	aQ = Fn64(m, l0)
	a = m.M
	if aQ < 0 {
		goto I
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = aR
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aS+q<<2)))
	aT = *(*int32)(unsafe.Add(a, uint32(T)))
	if aT != 698 {
		U = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + 1
	U = T
J:
	V = U
K:
	if V == 0 {
		goto b
	}
	W = 0
	aU = Fn66(m, W, 31, l0)
	a = m.M
	if aU == W {
		goto b
	}
	d = Fn165(m, l0)
	a = m.M
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+32)))
	aV = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aX = *(*int32)(unsafe.Add(a, _consts[2]))
	aY = Fn142(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	aZ = m.G0
	r = aZ - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = e
	Z = -5
	if Y == Z {
		goto L
	}
	aa = Y + 1
M:
	ab = -5
	if X == ab {
		goto N
	}
	ac = X + 1
O:
	a0 = Fn89(m, l0, aX, aW, aa, aV, ac, 16797739, e)
	a = m.M
	m.G0 = r + 16
	ad = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if ae == ad {
		af = ad
		goto P
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	af = a2
P:
	if af != 0 {
		ag = 1
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = ag
		ah = l0 + 88
		a3 = *(*int32)(unsafe.Add(a, uint32(ah)))
		*(*int32)(unsafe.Add(a, uint32(ah))) = a3 + -1
		s = ag
		goto n
	}
b:
	ai = l0 + 88
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4 + -1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	s = a5
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	V = 0
	goto K
L:
	aa = Z
	goto M
N:
	ac = ab
	goto O
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	c = t
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(an))) = a9
	goto w
z:
	bi = *(*int32)(unsafe.Add(a, uint32(h+4)))
	au = bi
	goto A
B:
	b = Fn4698(m, bj, 24)
	a = m.M
	if b == 0 {
		j = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bg
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bh
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b+4))) = au
	j = b
	goto l
}
func Fn368(m *base.Module, l0 int32) int32 {
	a := m.M
	var aP, g, E, F, h, o, G, H, aQ, I, J, K, L, aR, aS, p int32
	var aT, N, aU, aV, s, aW, O, aX, aY, aZ, P, t, i, q, Q, R int32
	var a0, S, T, U, V, a1, W, X, a2, Y, a3, a4, a5, u, a6, d int32
	var a7, a8, Z, aa, a9, ba, ab, bb, bc, bd, be, ac, r, ad, bf, bg int32
	var bh, v, bi, ae, bj, af, ag, ah, bk, e, ai, bl, aj, bm, bn, bo int32
	var bp, w, ak, al, am, an, bq, ao, br, ap, bs, aq, ar, as, bt, at int32
	var bu, bv, x, au, y, av, bw, bx, by, z, bz, f, bA, bB, aw, ax int32
	var bC, bD, ay, bE, bF, bG, bH, az, j, aA, aB, bI, bJ, bK, aC, bL int32
	var bM, A, bN, bO, k, aD, bP, bQ, aE, B, bR, C, aF, D, aG, aH int32
	var l, aI, bS, bT, bU, aJ, bV, bW, bX, b, n, bY, aK, bZ, aL, b0 int32
	var aM, c, b1, aN, aO int32
	_ = bq
	aP = m.G0
	g = aP - 16
	m.G0 = g
	E = l0 + 88
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + 1
	if F == 4000 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h != 0 {
		goto s
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aS != 0 {
		c = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != aT {
		s = 0
		goto t
	}
	N = 0
	aU = Fn64(m, l0)
	a = m.M
	if aU < N {
		goto u
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	s = aV
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	O = *(*int32)(unsafe.Add(a, uint32(aW+p<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(O+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aZ == 0 {
		au = s
		goto h
	}
	P = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(P)))
	if s != 0 {
		aN = 0
		aO = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = t + 1
	if t == 4000 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto v
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aR, 16915269)
	a = m.M
	goto g
s:
	o = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(h+788)))
	H = 8192
	if uint32(G+H) < uint32(o) {
		L = 0
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+792)))
	if aQ != 0 {
		J = 1
		K = G
		goto x
	}
	Fn3722(m, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h+788)))
	J = base.B2i32(uint32(o) <= uint32(I+H))
	K = I
x:
	L = J & base.B2i32(uint32(K+-16384) <= uint32(o))
w:
	m.G0 = o
	if L == 0 {
		goto g
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = aO + -1
	m.G0 = g + 16
	return aN
a:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	aN = c
	aO = b1
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = N
	goto a
h:
	y = 0
	if au != 0 {
		c = y
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if av != bw {
		z = av
		goto y
	}
	bx = Fn64(m, l0)
	a = m.M
	if bx < 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = by
y:
	bz = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(bz+z<<2)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if bA != 1 {
		az = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z + 1
	bB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aw = Fn759(m, bB)
	a = m.M
	if aw != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
c:
	if j == 0 {
		goto l
	}
	aA = l0 + 88
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + 1
	if aB == 4000 {
		goto B
	}
	bI = Fn4805(m)
	a = m.M
	bJ = Fn3721(m, bI, 1)
	a = m.M
	if bJ == 0 {
		goto C
	}
B:
	Fn95(m, l0)
	a = m.M
C:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bK != 0 {
		k = 0
		goto d
	}
	aC = l0 + 8
	bL = *(*int32)(unsafe.Add(a, uint32(aC)))
	bM = Fn70(m, l0, 698)
	a = m.M
	if bM == 0 {
		goto m
	}
	A = Fn74(m, l0)
	a = m.M
	if A == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bN == 0 {
		k = A
		goto d
	}
	bO = Fn4117(m)
	a = m.M
	if bO == 0 {
		k = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
D:
	k = 0
d:
	aD = l0 + 88
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bP + -1
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bQ != 0 {
		goto l
	}
	aE = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B+-1 < aE {
		l = aE
		goto n
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = B<<2 + bR + -4
	aF = B
E:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aG+-4) < 3 {
		goto F
	}
	if aG != 0 {
		l = D
		goto n
	}
F:
	aH = aF + -1
	if 0 < aH {
		C = C + -4
		aF = aH
		goto E
	}
	l = D
n:
	if l == 0 {
		c = y
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(l+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if k != 0 {
		goto G
	}
	aJ = 0
H:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aI != 0 {
		goto I
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bX, 16847170)
	a = m.M
	n = bW
o:
	if n == 0 {
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if bY == 0 {
		c = n
		goto a
	}
J:
	aK = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = *(*int32)(unsafe.Add(a, uint32(bZ+88)))
	if aL == aK {
		aM = aK
		goto K
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	aM = b0
K:
	if aM == 0 {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W == 0 {
		goto L
	}
	X = l0 + 88
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + -1
	x = W
q:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	au = x
	goto h
j:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, a1, 16915269)
	a = m.M
	goto p
v:
	q = m.G0
	Q = *(*int32)(unsafe.Add(a, uint32(i+788)))
	R = 8192
	if uint32(Q+R) < uint32(q) {
		V = 0
		goto M
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+792)))
	if a0 != 0 {
		T = 1
		U = Q
		goto N
	}
	Fn3722(m, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i+788)))
	T = base.B2i32(uint32(q) <= uint32(S+R))
	U = S
N:
	V = T & base.B2i32(uint32(U+-16384) <= uint32(q))
M:
	m.G0 = q
	if V == 0 {
		goto p
	}
	goto j
L:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if Y != a3 {
		u = Y
		goto O
	}
	a4 = Fn64(m, l0)
	a = m.M
	if a4 < 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = a5
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(a6+u<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a7 != 1 {
		ac = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Z = Fn759(m, a8)
	a = m.M
	if Z != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
e:
	if r == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	bf = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ad != bf {
		v = ad
		goto R
	}
	bg = Fn64(m, l0)
	a = m.M
	if bg < 0 {
		goto S
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = bh
R:
	bi = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(bi+v<<2)))
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bj != 698 {
		af = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + 1
	af = ae
T:
	ag = af
U:
	if ag == 0 {
		goto b
	}
	ah = 0
	bk = Fn66(m, ah, 31, l0)
	a = m.M
	if bk == ah {
		goto b
	}
	e = Fn165(m, l0)
	a = m.M
	if e == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bl = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aj = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bm = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bn = *(*int32)(unsafe.Add(a, _consts[2]))
	bo = Fn142(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = m.G0
	w = bp - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	ak = -5
	if aj == ak {
		goto V
	}
	al = aj + 1
W:
	am = -5
	if ai == am {
		goto X
	}
	an = ai + 1
Y:
	bq = Fn89(m, l0, bn, bm, al, bl, an, 16797739, g)
	a = m.M
	m.G0 = w + 16
	ao = 0
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*int32)(unsafe.Add(a, uint32(br+88)))
	if ap == ao {
		aq = ao
		goto Z
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	aq = bs
Z:
	if aq != 0 {
		ar = 1
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = ar
		as = l0 + 88
		bt = *(*int32)(unsafe.Add(a, uint32(as)))
		*(*int32)(unsafe.Add(a, uint32(as))) = bt + -1
		x = ar
		goto q
	}
b:
	at = l0 + 88
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + -1
	bv = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	x = bv
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	r = 0
	goto e
r:
	r = ac
	goto e
Q:
	aa = Fn75(m, l0, Z)
	a = m.M
	if aa == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		r = 0
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ba = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ab = 20
	bb = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	bc = *(*int32)(unsafe.Add(a, uint32(d+24)))
	bd = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	be = Fn3510(m, aa, 1, a9, ba, bb, bc, bd)
	a = m.M
	ac = be
	goto r
S:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ag = 0
	goto U
V:
	al = ak
	goto W
X:
	an = am
	goto Y
l:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = p
	c = y
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto c
k:
	j = az
	goto c
A:
	ax = Fn75(m, l0, aw)
	a = m.M
	if ax == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		j = 0
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bD = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ay = 20
	bE = *(*int32)(unsafe.Add(a, uint32(f+ay)))
	bF = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0+ay)))
	bH = Fn3510(m, ax, 1, bC, bD, bE, bF, bG)
	a = m.M
	az = bH
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bL
	goto D
G:
	bU = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aJ = bU
	goto H
I:
	b = Fn4698(m, bV, 24)
	a = m.M
	if b == 0 {
		n = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	*(*int32)(unsafe.Add(a, uint32(b+20))) = bS
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bT
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aX
	*(*int32)(unsafe.Add(a, uint32(b+8))) = aY
	*(*int32)(unsafe.Add(a, uint32(b+4))) = aJ
	n = b
	goto o
}
func Fn941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aK, b, ab, ac, d, j, k, l, n, o, p, q, r, e, f int32
	var g, h, i, H, U, V, ad, R, J, I, W, ae, af, K, L, N int32
	var O, P, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, ar, as, at, X int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, Y, aL, Z, aa, aM int32
	var aN, aO, aP, aF, aQ, aG, aR, aS, S, aT, aU, Q, aH, aI, T int32
	var aJ int64
	c = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if ac < 1 {
		as = c
		at = c
		X = c
		au = c
		av = c
		aw = c
		ax = c
		ay = c
		az = c
		aA = c
		aB = c
		aC = c
		aD = c
		aE = c
		Y = c
		goto f
	}
	d = 0
	j = d
	k = d
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
	e = d
	f = d
	g = d
	h = d
	i = d
	H = d
	U = d
	V = ab + 16
	ad = ac
g:
	R = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if -1 < R {
		goto h
	}
	s = j
	t = k
	u = l + 1
	v = n
	w = o
	x = p
	y = q
	z = r
	A = e
	B = f
	C = g
	D = h
	E = i
	F = H
	G = U
a:
	ar = ad + -1
	if ar != 0 {
		j = s
		k = t
		l = u
		n = v
		o = w
		p = x
		q = y
		r = z
		e = A
		f = B
		g = C
		h = D
		i = E
		H = F
		U = G
		V = V + 1
		ad = ar
		goto g
	}
	as = s
	at = t
	X = u
	au = v
	av = w
	aw = x
	ax = y
	ay = z
	az = A
	aA = B
	aB = C
	aC = D
	aD = E
	aE = F
	Y = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	aL = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + (Y + X)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	aM = Fn940(m, l0, l1, b+4, l2, aa, l3, l4)
	a = m.M
	if aM < aa {
		T = -1
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1+124)))
	if aN == 0 {
		goto i
	}
	S = 16948492
c:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = Fn3052(m, S)
	a = m.M
	if Q == aT {
		goto d
	}
	Fn4107(m, l0, aU, Q)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	if aI != 0 {
		goto d
	}
	Fn2144(m, Q)
	a = m.M
d:
	T = -1
b:
	m.G0 = b + 96
	return T
h:
	J = U + 1
	I = R & 255
	if I&14 == 0 {
		goto j
	}
	W = I & 2
	if I&8 == 0 {
		goto k
	}
	if W != 0 {
		goto l
	}
	ae = f
m:
	if W != 0 {
		goto n
	}
	af = 1
o:
	K = af
	L = ae
	N = g
	O = h
	P = i
e:
	ag = H + 1
	if uint32(R) < 64 {
		s = j
		t = k
		u = l
		v = n
		w = o
		x = p
		y = q
		z = r
		A = K
		B = L
		C = N
		D = O
		E = P
		F = ag
		G = J
		goto a
	}
	ah = 1
	s = j
	t = k
	u = l
	v = n
	w = o
	x = p + ah
	y = q + ah
	z = r
	A = K
	B = L
	C = N
	D = O
	E = P
	F = ag
	G = J
	goto a
j:
	if uint32(R) < 64 {
		goto p
	}
	ai = 1
	aj = o + ai
	ak = q + ai
	if I&16 == 0 {
		s = j
		t = k
		u = l
		v = n
		w = aj
		x = p
		y = ak
		z = r
		A = e
		B = f
		C = g
		D = h
		E = i
		F = H
		G = J
		goto a
	}
	am = j
	an = k + 1
	ao = aj
	ap = ak
	aq = r
q:
	s = am
	t = an
	u = l
	v = n + 1
	w = ao
	x = p
	y = ap
	z = aq
	A = e
	B = f
	C = g
	D = h
	E = i
	F = H
	G = J
	goto a
k:
	if W == 0 {
		goto r
	}
	if I&4 == 0 {
		goto s
	}
	K = e
	L = f
	N = g
	O = h + 1
	P = i
	goto e
l:
	ae = 1
	goto m
n:
	af = e
	goto o
r:
	K = e
	L = f
	N = g + 1
	O = h
	P = i
	goto e
s:
	K = e
	L = f
	N = g
	O = h
	P = i + 1
	goto e
p:
	al = r + 1
	if I&16 == 0 {
		s = j
		t = k
		u = l
		v = n
		w = o
		x = p
		y = q
		z = al
		A = e
		B = f
		C = g
		D = h
		E = i
		F = H
		G = J
		goto a
	}
	am = j + 1
	an = k
	ao = o
	ap = q
	aq = al
	goto q
i:
	if l4 == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO + 1
t:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if !(aP <= 0) {
		S = 16948281
		goto c
	}
	aF = 16948011
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < aQ {
		S = aF
		goto c
	}
	aG = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aR < 1 {
		T = aG
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aS < 1 {
		T = aG
		goto b
	}
	S = aF
	goto c
}
func Fn987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, bo, b, u, ai, v, w, aj, ak, al, x, am, bp, an, y, z int32
	var A, ao, B, C, ap, aq, ar, D, as, bq, at, E, F, au, n, av int32
	var aw, G, ax, H, I, ay, az, aA, J, aB, br, aC, K, L, aD, aE int32
	var aF, bs, bt, N, bu, aG, aH, O, P, aI, bv, Q, aJ, R, S, aK int32
	var aL, aM, T, aN, bw, aO, U, V, W, aP, X, Y, aQ, aR, aS, Z int32
	var aT, bx, aU, aa, ab, aV, aW, aX, by, bz, ac, bA, aY, aZ, ad, ae int32
	var a0, bB, bC, bD, bE, o, af, bF, bG, p, bH, bI, a1, i, bJ, j int32
	var bK, bL, bM, bN, bO, bP, bQ, bR int64
	var k, g, a2, l, h, a3, ag, a4, a5, ah, a6, a7, a8, a9, c, f float64
	var d, e, ba, bb, bc, bd, be, bf, bg, bh, q, r, s, t, bi, bj float64
	var bk, bS, bT, bl, bm, bU, bV, bW, bX float64
	bn = 0
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	*(*int32)(unsafe.Add(a, _consts[4])) = bn
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u == 20158236 {
		goto u
	}
	ai = 20158236
	v = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if v != 0 {
		goto v
	}
	w = u
w:
	if w != ai {
		goto x
	}
	z = 1
k:
	if z == 0 {
		goto y
	}
u:
	bK = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A == 20158236 {
		goto z
	}
	ao = 20158236
	B = *(*int32)(unsafe.Add(a, uint32(A+172)))
	if B != 0 {
		goto A
	}
	C = A
B:
	if C != ao {
		goto C
	}
	F = 1
l:
	if F == 0 {
		goto D
	}
z:
	au = 16
	bM = *(*int64)(unsafe.Add(a, uint32(l0+au)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bP
	n = b + 48
	av = b + au
	k = *(*float64)(unsafe.Add(a, uint32(av)+8))
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	a2 = base.F64_mul(k, g)
	l = *(*float64)(unsafe.Add(a, uint32(av)))
	h = *(*float64)(unsafe.Add(a, uint32(b)+8))
	a3 = base.F64_mul(l, h)
	ag = base.F64_add(a2, a3)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = ag
	a4 = base.F64_mul(l, g)
	a5 = base.F64_mul(k, h)
	ah = base.F64_sub(a4, a5)
	*(*float64)(unsafe.Add(a, uint32(n))) = ah
	if base.F64_eq(ah, ah) != 0 {
		goto a
	}
	if base.F64_eq(ag, ag) != 0 {
		goto a
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		a6 = float64(1)
		goto E
	}
	if base.F64_ne(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aw = 1
		c = k
		f = g
		d = l
		e = h
		goto F
	}
	a6 = float64(0)
E:
	if base.F64_ne(h, h) != 0 {
		goto G
	}
	a7 = h
H:
	if base.F64_ne(g, g) != 0 {
		goto I
	}
	a8 = g
J:
	if base.F64_eq(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto K
	}
	a9 = float64(0)
L:
	aw = 0
	c = base.F64_copysign(a9, k)
	f = a8
	d = base.F64_copysign(a6, l)
	e = a7
F:
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		ba = float64(1)
		goto M
	}
	if base.F64_ne(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto N
	}
	ba = float64(0)
M:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	bb = c
P:
	if base.F64_ne(d, d) != 0 {
		goto Q
	}
	bc = d
R:
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto S
	}
	bd = float64(0)
T:
	q = bb
	r = base.F64_copysign(ba, f)
	s = bc
	t = base.F64_copysign(bd, e)
m:
	bi = math.Float64frombits(uint64(0x7ff0000000000000))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = base.F64_mul(base.F64_add(base.F64_mul(s, t), base.F64_mul(r, q)), bi)
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_mul(base.F64_sub(base.F64_mul(s, r), base.F64_mul(q, t)), bi)
a:
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	if bC != 18 {
		goto U
	}
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, bD, 16875756)
	a = m.M
	j = bB
b:
	m.G0 = b + 80
	return j
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = bJ
	goto b
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q == 20158236 {
		goto n
	}
	aJ = 20158236
	R = *(*int32)(unsafe.Add(a, uint32(Q+172)))
	if R != 0 {
		goto W
	}
	S = Q
X:
	if S != aJ {
		goto Y
	}
	V = 1
o:
	if V != 0 {
		goto n
	}
	j = 20199428
	goto b
c:
	z = y
	goto k
v:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if al < 1 {
		y = ak
		goto c
	}
	x = v + 16
	am = al
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if bp == ai {
		goto aa
	}
	an = am + -1
	if an == 0 {
		y = ak
		goto c
	}
	x = x + 4
	am = an
	goto Z
ab:
	y = 0
	goto c
x:
	aj = *(*int32)(unsafe.Add(a, uint32(w+128)))
	if aj != 0 {
		w = aj
		goto w
	}
	goto ab
aa:
	z = 1
	goto k
D:
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G == 20182860 {
		goto ac
	}
	ax = 20182860
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if H != 0 {
		goto ad
	}
	I = G
ae:
	if I != ax {
		goto af
	}
	L = 1
p:
	if L == 0 {
		goto ag
	}
ac:
	aI = l0 + 8
ah:
	bk = *(*float64)(unsafe.Add(a, uint32(aI)))
	bS = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_mul(bk, bS)
	bT = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_mul(bk, bT)
	goto a
d:
	F = E
	goto l
A:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if ar < 1 {
		E = aq
		goto d
	}
	D = B + 16
	as = ar
ai:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if bq == ao {
		goto aj
	}
	at = as + -1
	if at == 0 {
		E = aq
		goto d
	}
	D = D + 4
	as = at
	goto ai
ak:
	E = 0
	goto d
C:
	ap = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ap != 0 {
		C = ap
		goto B
	}
	goto ak
aj:
	F = 1
	goto l
G:
	a7 = base.F64_copysign(float64(0), h)
	goto H
I:
	a8 = base.F64_copysign(float64(0), g)
	goto J
K:
	a9 = float64(1)
	goto L
N:
	if aw == 0 {
		q = c
		r = f
		s = d
		t = e
		goto m
	}
	if base.F64_eq(base.F64_abs(a2), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	if base.F64_eq(base.F64_abs(a3), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	if base.F64_eq(base.F64_abs(a4), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	if base.F64_ne(base.F64_abs(a5), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto a
	}
e:
	if base.F64_ne(e, e) != 0 {
		goto al
	}
	be = e
am:
	if base.F64_ne(f, f) != 0 {
		goto an
	}
	bf = f
ao:
	if base.F64_ne(c, c) != 0 {
		goto ap
	}
	bg = c
aq:
	if base.F64_ne(d, d) != 0 {
		goto ar
	}
	bh = d
as:
	q = bg
	r = bf
	s = bh
	t = be
	goto m
O:
	bb = base.F64_copysign(float64(0), c)
	goto P
Q:
	bc = base.F64_copysign(float64(0), d)
	goto R
S:
	bd = float64(1)
	goto T
al:
	be = base.F64_copysign(float64(0), e)
	goto am
an:
	bf = base.F64_copysign(float64(0), f)
	goto ao
ap:
	bg = base.F64_copysign(float64(0), c)
	goto aq
ar:
	bh = base.F64_copysign(float64(0), d)
	goto as
at:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = bv
	goto b
ag:
	aD = b + 48
	aE = b + 76
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	bs = *(*int32)(unsafe.Add(a, uint32(aF+4)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+87))))
	if bt&1 == 0 {
		goto au
	}
	bj = Fn1696(m, aF)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aD))) = bj
	N = 0
	if base.F64_ne(bj, float64(-1)) != 0 {
		P = N
		goto q
	}
	bu = Fn4117(m)
	a = m.M
	if bu != 0 {
		O = N
		goto f
	}
	P = N
q:
	if P < 0 {
		goto at
	}
	aI = aD
	goto ah
g:
	L = K
	goto p
ad:
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aA < 1 {
		K = az
		goto g
	}
	J = H + 16
	aB = aA
av:
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if br == ax {
		goto aw
	}
	aC = aB + -1
	if aC == 0 {
		K = az
		goto g
	}
	J = J + 4
	aB = aC
	goto av
ax:
	K = 0
	goto g
af:
	ay = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if ay != 0 {
		I = ay
		goto ae
	}
	goto ax
aw:
	L = 1
	goto p
f:
	*(*int32)(unsafe.Add(a, uint32(aE))) = O
	P = -1
	goto q
au:
	aG = 20199428
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < aH {
		O = aG
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = aH + 1
	O = aG
	goto f
n:
	bQ = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	W = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if W == 20182860 {
		goto ay
	}
	aP = 20182860
	X = *(*int32)(unsafe.Add(a, uint32(W+172)))
	if X != 0 {
		goto az
	}
	Y = W
aA:
	if Y != aP {
		goto aB
	}
	ab = 1
r:
	if ab == 0 {
		goto aC
	}
ay:
	a0 = l1 + 8
aD:
	bm = *(*float64)(unsafe.Add(a, uint32(a0)))
	bU = *(*float64)(unsafe.Add(a, uint32(b)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_mul(bm, bU)
	bV = *(*float64)(unsafe.Add(a, uint32(b)+48))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_mul(bm, bV)
	goto a
h:
	V = U
	goto o
W:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if aM < 1 {
		U = aL
		goto h
	}
	T = R + 16
	aN = aM
aE:
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if bw == aJ {
		goto aF
	}
	aO = aN + -1
	if aO == 0 {
		U = aL
		goto h
	}
	T = T + 4
	aN = aO
	goto aE
aG:
	U = 0
	goto h
Y:
	aK = *(*int32)(unsafe.Add(a, uint32(S+128)))
	if aK != 0 {
		S = aK
		goto X
	}
	goto aG
aF:
	V = 1
	goto o
aC:
	aV = b + 32
	aW = b + 72
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	by = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+87))))
	if bz&1 == 0 {
		goto aH
	}
	bl = Fn1696(m, aX)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(aV))) = bl
	ac = 0
	if base.F64_ne(bl, float64(-1)) != 0 {
		ae = ac
		goto s
	}
	bA = Fn4117(m)
	a = m.M
	if bA != 0 {
		ad = ac
		goto i
	}
	ae = ac
s:
	if ae < 0 {
		goto V
	}
	a0 = aV
	goto aD
j:
	ab = aa
	goto r
az:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if aS < 1 {
		aa = aR
		goto j
	}
	Z = X + 16
	aT = aS
aI:
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bx == aP {
		goto aJ
	}
	aU = aT + -1
	if aU == 0 {
		aa = aR
		goto j
	}
	Z = Z + 4
	aT = aU
	goto aI
aK:
	aa = 0
	goto j
aB:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y+128)))
	if aQ != 0 {
		Y = aQ
		goto aA
	}
	goto aK
aJ:
	ab = 1
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(aW))) = ad
	ae = -1
	goto s
aH:
	aY = 20199428
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if 1073741823 < aZ {
		ad = aY
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = aZ + 1
	ad = aY
	goto i
U:
	bW = *(*float64)(unsafe.Add(a, uint32(b)+56))
	bX = *(*float64)(unsafe.Add(a, uint32(b)+48))
	bE = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if af == bE {
		goto aL
	}
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8]))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = bG + -1
	i = af
t:
	Fn2197(m, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i+16))) = bW
	*(*float64)(unsafe.Add(a, uint32(i+8))) = bX
	j = i
	goto b
aL:
	p = Fn2372(m, 24)
	a = m.M
	if p == 0 {
		bH = *(*int32)(unsafe.Add(a, _consts[1]))
		bI = Fn1132(m, bH)
		a = m.M
		j = bI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20158236
	a1 = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < a1 {
		i = p
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = a1 + 1
	i = p
	goto t
}
func Fn1985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, E, aB, aC, aD, k, F, aE, aF, G, w, aG, o, l, aH, d int32
	var q, aI, x, H, aJ, aK, aL, I, J, y, K, aM, aN, h, c, r int32
	var L, aO, s, b, N, O, t, aP, i, z, aQ, aR, aS, P, Q, u int32
	var n, aT, R, S, aU, T, aV, U, V, aW, W, X, Y, aX, aY, j int32
	var Z, aZ, aa, a0, ab, a1, a2, a3, ac, ad, ae, af, A, a4, a5, ag int32
	var ah, a6, a7, ai, aj, ak, g, al, am, a8, a9, ba, B, an, bb, bc int32
	var v, C, ao, ap, bd, aq, D, e, ar, p, as, at, be, au, av, aw int32
	var ax, bf, ay, bg, az, aA int32
	_, _, _, _, _, _, _, _, _ = aJ, aK, aM, aN, aW, aX, a1, a8, ba
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f != 20193912 {
		goto r
	}
	E = 0
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, 20193912, E, E)
	a = m.M
	c = aC
h:
	if c == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aO != 20193912 {
		goto s
	}
	if r != 0 {
		goto t
	}
	return c
r:
	aD = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(F+85))))
	if aE&8 == aD {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(F+28)))
	G = *(*int32)(unsafe.Add(a, uint32(f+aF)))
	if G != 0 {
		goto v
	}
u:
	w = 0
	aG = Fn850(m, k, f, w, w, w)
	a = m.M
	c = aG
	goto h
v:
	o = 0
	l = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, o, o, o)
	a = m.M
	aH = m.G0
	d = aH - 64
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l != 0 {
		goto w
	}
	if q == 0 {
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aI != 0 {
		h = 0
		goto b
	}
x:
	x = 0
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	if f == x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	aJ = Fn4108(m, k, H, 16878702, d+16)
	a = m.M
	h = x
b:
	m.G0 = d + 64
	c = h
	goto h
w:
	if q == 0 {
		h = l
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aL == 0 {
		h = l
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto i
	}
	Fn2144(m, l)
	a = m.M
i:
	y = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	if f == y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f
	aM = Fn4133(m, k, K, 16797469, d+48)
	a = m.M
	h = y
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	aK = Fn4108(m, k, H, 16878656, d)
	a = m.M
	h = x
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	aN = Fn4133(m, k, K, 16797426, d+32)
	a = m.M
	h = y
	goto b
d:
	return 0
a:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
	goto d
j:
	bg = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, bg, 16885410)
	a = m.M
	goto a
s:
	if r != 0 {
		goto A
	}
	return c
t:
	s = r
B:
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
C:
	O = 4
	t = *(*int32)(unsafe.Add(a, uint32(s+O)))
	aP = m.G0
	i = aP - 16
	m.G0 = i
	z = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	if z == 20193232 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if aQ&536870912 != 0 {
		goto f
	}
	aR = Fn2627(m, z, 20193232)
	a = m.M
	if aR != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	j = 0
c:
	m.G0 = i + 16
	if j != 0 {
		goto D
	}
	Z = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ+88)))
	if aa == Z {
		ab = Z
		goto E
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = a0
E:
	if ab == 0 {
		a1 = 0
		a2 = *(*int32)(unsafe.Add(a, _consts[14]))
		a3 = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4107(m, a3, a2, b)
		a = m.M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
F:
	return c
D:
	ae = Fn1808(m, c, b, j, t)
	a = m.M
	if ae != 0 {
		v = ae
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 1
G:
	A = Fn1960(m, c, b, t)
	a = m.M
	if -1 < A {
		goto H
	}
	a4 = Fn4117(m)
	a = m.M
	if a4 != 0 {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn4111(m, a5, b)
	a = m.M
I:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	a9 = Fn4125(m)
	a = m.M
	ba = Fn1814(m, c, b, t)
	a = m.M
	Fn4131(m, a9)
	a = m.M
	C = -1
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	if ap != 0 {
		goto l
	}
	Fn2144(m, b)
	a = m.M
l:
	if C != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bd != L {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if aq != 0 {
		s = aq
		goto B
	}
	goto F
f:
	aS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aS != 20225472 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if P != -1 {
		Y = P
		goto m
	}
J:
	Q = Fn2165(m, b)
	a = m.M
	if Q != -1 {
		Y = Q
		goto m
	}
	u = 0
	n = Fn4125(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(n+4)))
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	if aT == R {
		goto K
	}
	Fn4105(m, n)
	a = m.M
	j = u
	goto c
m:
	aX = Fn1781(m, l0, b, Y, i+12)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = aY
	goto c
K:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if S != 20193232 {
		goto L
	}
	U = 17036955
	V = R
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	aW = Fn4103(m, V, U, i)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		j = u
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		j = u
		goto c
	}
	Fn2144(m, n)
	a = m.M
	j = u
	goto c
L:
	aU = Fn2627(m, S, 20193232)
	a = m.M
	if aU != 0 {
		goto N
	}
	T = 17036996
O:
	aV = *(*int32)(unsafe.Add(a, _consts[15]))
	U = T
	V = aV
	goto M
N:
	T = 17036955
	goto O
e:
	C = v
	goto k
P:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g+4))) = t
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = B
	if B != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c+32))) = g
R:
	*(*int32)(unsafe.Add(a, uint32(c+36))) = g
	an = c + 52
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(c+40)))
	*(*int32)(unsafe.Add(a, uint32(bc+A<<2))) = g
	v = 0
	goto e
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+A<<2)))
	if a7 == 0 {
		goto S
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		v = ai
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		v = ai
		goto e
	}
	Fn2144(m, b)
	a = m.M
	C = 0
	goto k
S:
	g = Fn2362(m, 16)
	a = m.M
	if g != 0 {
		goto P
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto n
	}
	Fn2144(m, b)
	a = m.M
n:
	a8 = Fn4137(m)
	a = m.M
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = g
	goto R
A:
	D = r
T:
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
U:
	p = Fn504(m, l0, e)
	a = m.M
	if p != 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
o:
	return c
V:
	be = Fn510(m, c, e, p)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto p
	}
	Fn2144(m, p)
	a = m.M
p:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if bf != L {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ay != 0 {
		D = ay
		goto T
	}
	goto o
	goto o
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aW, i, A, B, S, aX, c, T, C, aY, aZ, a0, j, a1, U, V int32
	var W, X, a2, D, Y, Z, aa, k, a3, a4, f, E, ab, F, a5, ac int32
	var a6, a7, w, ad, g, d, a8, x, ae, af, l, ag, ah, ai, n, a9 int32
	var ba, bb, o, bc, aj, ak, al, am, bd, G, an, ao, ap, H, I, aq int32
	var y, be, p, q, ar, bf, b, e, bg, bh, as, bi, at, bj, au, av int32
	var aw, ax, bk, ay, bl, bm, r, J, az, aA, aB, aC, aD, s, K, L int32
	var bn, bo, bp, aE, bq, br, aF, bs, N, z, aG, bt, aH, bu, aI, bv int32
	var bw, O, bx, t, aJ, by, bz, u, bA, bB, aK, aL, aM, aN, bC, P int32
	var Q, aO, bD, aP, bE, aQ, bF, bG, v, bH, aR, aS, aT, aU, bI, R int32
	var h, aV int32
	_ = bx
	aW = m.G0
	i = aW - 16
	m.G0 = i
	if l1 != 0 {
		goto o
	}
	A = 0
	if l4 == A {
		f = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	f = A
d:
	if 512 < uint32(l2) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+(l2+3)&-4+196)))
	ab = E + 16
	F = *(*int32)(unsafe.Add(a, uint32(ab)))
	if F == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a5
	ac = E + 24
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	a7 = a6 + 1
	*(*uint16)(unsafe.Add(a, uint32(ac))) = uint16(a7)
	g = F
p:
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l5 == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a8
	if uint32(l2) < uint32(f) {
		goto r
	}
	x = f
s:
	ae = x + -4
	if uint32(x) < uint32(ae) {
		goto t
	}
	af = ae
u:
	ai = af
	n = x
v:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	if a9&2 != 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d+32)))
	H = ba
x:
	if l3 == 0 {
		y = n
		goto e
	}
	I = ai & -4
	if uint32(H) <= uint32(I) {
		y = n
		goto e
	}
	aq = H - I
	if aq == 0 {
		p = n
		goto f
	}
	base.MemoryFill(m, g+I, int32(0), aq)
	p = n
f:
	if l1 == 0 {
		goto a
	}
	if p == 0 {
		goto y
	}
	base.MemoryCopy(m, g, l1, p)
y:
	q = (l1 + -4) & -4194304
	if q == 0 {
		goto a
	}
	ar = q + int32(uint32(l1-q)>>15)*60
	bf = *(*int32)(unsafe.Add(a, uint32(ar+128)))
	b = ar - bf
	e = b + 124
	bg = *(*int32)(unsafe.Add(a, uint32(q+120)))
	if bg != 20203648 {
		goto z
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if bh != 0 {
		goto A
	}
	as = b + 144
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bi
	*(*int32)(unsafe.Add(a, uint32(as))) = l1
	at = b + 148
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	au = bj + -1
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(au)
	if au&65535 != 0 {
		goto a
	}
	av = b + 138
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ax = aw & 253
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(ax)
	bk = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if aw&1 != 0 {
		s = 74
		goto c
	}
	ay = 73
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if bl&4 != 0 {
		s = ay
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+156)))
	r = bm + 3
	J = int32(uint32(r) >> 2)
	if 19 < uint32(r) {
		goto B
	}
	az = 1
	if 7 < uint32(r) {
		goto C
	}
	aA = az
D:
	s = aA
c:
	K = bk + s*12
	L = K + 712
	bn = *(*int32)(unsafe.Add(a, uint32(K+720)))
	if 32768 < uint32(bn) {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K+716)))
	if bo != e {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if bp != e {
		goto g
	}
	aE = b + 139
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	br = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(br) < 4097 {
		goto E
	}
	aF = 8
F:
	bs = bq&1 | aF
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bs)
	aV = 168
	N = *(*int32)(unsafe.Add(a, uint32(b+aV)))
	z = base.I32_div_s(L-N+-712, int32(12))
	aG = N + aV
	bt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(bt) <= uint32(z) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = z
G:
	aH = N + 172
	bu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(z) <= uint32(bu) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = z
a:
	h = g
b:
	m.G0 = i + 16
	return h
o:
	B = (l1 + -1) & -4194304
	if B == 0 {
		goto H
	}
	S = B + int32(uint32(l1-B)>>15)*60
	aX = *(*int32)(unsafe.Add(a, uint32(S+128)))
	c = S - aX
	T = c + 124
	if T != 0 {
		goto I
	}
H:
	if l4 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
J:
	C = 0
	if l5 == C {
		h = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	h = C
	goto b
I:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+138))))
	if aY&2 != 0 {
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+156)))
	k = aZ
L:
	if l4 == 0 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a3
M:
	if uint32(k) <= uint32(l2+-1) {
		f = k
		goto d
	}
	if uint32(l2) < uint32(int32(uint32(k)>>1)) {
		f = k
		goto d
	}
	if l5 != 0 {
		goto N
	}
	h = l1
	goto b
K:
	a0 = m.G0
	j = a0 - 16
	m.G0 = j
	a1 = *(*int32)(unsafe.Add(a, uint32(c+160)))
	U = l1 - a1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+150))))
	if V == 0 {
		goto O
	}
	W = -1
	D = U & int32(int64(W<<(uint(V)%32))^int64(W))
j:
	Y = *(*int32)(unsafe.Add(a, uint32(c+156)))
	m.G0 = j + 16
	Z = Y - D
	if uint32(Y) < uint32(Z) {
		goto P
	}
	aa = Z
Q:
	k = aa
	goto L
O:
	X = *(*int32)(unsafe.Add(a, uint32(c+156)))
	if X != 0 {
		a2 = base.I32_rem_u_s(U, X)
		D = a2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	Fn2215(m, 21, 17058397, j)
	a = m.M
	D = 0
	goto j
P:
	aa = 0
	goto Q
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a4
	h = l1
	goto b
h:
	w = 0
	ad = Fn2226(m, l0, l2, w, w, i+12)
	a = m.M
	if ad == w {
		h = w
		goto b
	}
	g = ad
	goto p
e:
	if l2 != 0 {
		p = y
		goto f
	}
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(be)
	p = y
	goto f
q:
	if uint32(l2) < uint32(f) {
		goto R
	}
	l = f
S:
	if d == 0 {
		y = l
		goto e
	}
	ag = l + -4
	if uint32(l) < uint32(ag) {
		goto T
	}
	ah = ag
U:
	ai = ah
	n = l
	goto v
r:
	x = l2
	goto s
t:
	af = 0
	goto u
R:
	l = l2
	goto S
T:
	ah = 0
	goto U
w:
	bb = m.G0
	o = bb - 16
	m.G0 = o
	bc = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aj = g - bc
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d+26))))
	if ak == 0 {
		goto V
	}
	al = -1
	G = aj & int32(int64(al<<(uint(ak)%32))^int64(al))
k:
	an = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.G0 = o + 16
	ao = an - G
	if uint32(an) < uint32(ao) {
		goto W
	}
	ap = ao
X:
	H = ap
	goto x
V:
	am = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if am != 0 {
		bd = base.I32_rem_u_s(aj, am)
		G = bd
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	Fn2215(m, 21, 17058397, o)
	a = m.M
	G = 0
	goto k
W:
	ap = 0
	goto X
z:
	bG = m.G0
	v = bG - 16
	m.G0 = v
	bH = *(*int32)(unsafe.Add(a, uint32(b+160)))
	aR = l1 - bH
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if aS == 0 {
		goto Y
	}
	aT = -1
	R = aR & int32(int64(aT<<(uint(aS)%32))^int64(aT))
l:
	Fn2222(m, e, q, l1-R, l1)
	a = m.M
	m.G0 = v + 16
	goto a
A:
	bz = m.G0
	u = bz - 16
	m.G0 = u
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if bA&2 == 0 {
		Q = l1
		goto Z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b+160)))
	aK = l1 - bB
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if aL == 0 {
		goto aa
	}
	aM = -1
	P = aK & int32(int64(aM<<(uint(aL)%32))^int64(aM))
m:
	Q = l1 - P
Z:
	aO = b + 144
	bD = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	*(*int32)(unsafe.Add(a, uint32(aO))) = Q
	aP = b + 148
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	aQ = bE + -1
	*(*uint16)(unsafe.Add(a, uint32(aP))) = uint16(aQ)
	if aQ&65535 != 0 {
		goto ab
	}
	Fn2220(m, e)
	a = m.M
n:
	m.G0 = u + 16
	goto a
B:
	if 32771 < uint32(r) {
		s = ay
		goto c
	}
	if uint32(r) < 68 {
		goto ac
	}
	aB = J
ad:
	aC = aB + -1
	aD = base.I32_clz(aC)
	s = int32(uint32(aC)>>(uint(29-aD)%32))&3 - aD<<2 + 121
	goto c
C:
	aA = (J + az) & 14
	goto D
ac:
	aB = (J + 3) & 60
	goto ad
i:
	goto a
g:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(ax)
	aI = b + 168
	bv = *(*int32)(unsafe.Add(a, uint32(aI)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Fn2273(m, L, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	O = bw + 20
	bx = Fn2274(m, e, O)
	a = m.M
	t = (b + 123) & -4194304
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+88))
	if aJ != 0 {
		goto ae
	}
	Fn2275(m, t, O)
	a = m.M
	goto a
E:
	aF = 32
	goto F
ae:
	by = *(*int32)(unsafe.Add(a, uint32(t+80)))
	if aJ == by {
		Fn2276(m, t, O)
		a = m.M
		goto a
	}
	Fn2277(m, t, 0)
	a = m.M
	goto i
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if aN != 0 {
		bC = base.I32_rem_u_s(aK, aN)
		P = bC
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	Fn2215(m, 21, 17058397, u)
	a = m.M
	P = 0
	goto m
ab:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if bF&1 == 0 {
		goto n
	}
	Fn2221(m, e)
	a = m.M
	goto n
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if aU != 0 {
		bI = base.I32_rem_u_s(aR, aU)
		R = bI
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v))) = l1
	Fn2215(m, 21, 17058397, v)
	a = m.M
	R = 0
	goto l
}
func Fn2244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ah, ai, g, aj, ak, j, al, am, an, C, r, ao, ap, D, k, E int32
	var F, s, G, H, I, J, t, K, L, l, u, aq, ar, v, as, N int32
	var w, O, n, at, P, x, Q, h, au, R, av, aw, ax, ay, az, aA int32
	var aB, S, o, T, y, aC, b, c, U, z, aD, V, aE, aF, W, p int32
	var X, i, Y, e, aG, aH, aI, aJ, aK, f, aL, Z, aM, q, aa, A int32
	var aN, ab, B, ac, ad, aO, d int32
	var ae, af, aP, aQ, aR, aS, ag int64
	_ = an
	ah = 0
	ae = 0
	ai = m.G0
	g = ai - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l6)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(l6))) = ae
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	if aj == 1 {
		goto i
	}
	ak = m.G0
	j = ak - 16
	m.G0 = j
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	if al != 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	if am != 0 {
		goto k
	}
	Fn2216(m, 20205664)
	a = m.M
k:
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(C+-1) < 2147483646 {
		goto l
	}
	r = 1
m:
	*(*int32)(unsafe.Add(a, _consts[16])) = r
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	Fn2252(m, 17053999, j)
	a = m.M
j:
	m.G0 = j + 16
i:
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	if ao != 0 {
		goto n
	}
	Fn2216(m, 20205884)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, _consts[20]))
	if ap != 0 {
		goto a
	}
	if uint32(l0) < 2097152 {
		goto a
	}
	if 4194304 < uint32(l1) {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	if k == D {
		l = D
		goto c
	}
	if l5 != 0 {
		goto o
	}
	E = 0
p:
	F = 1
	s = E + F
	G = Fn2249(m, s, F, l0, l3, l4, 0, l6)
	a = m.M
	if G != 0 {
		l = G
		goto c
	}
	if k != s {
		E = s
		goto p
	}
	J = 0
q:
	t = J + 1
	K = 0
	L = Fn2249(m, t, K, l0, l3, l4, K, l6)
	a = m.M
	if L != 0 {
		l = L
		goto c
	}
	if k == t {
		goto e
	}
	J = t
	goto q
l:
	r = C
	goto m
b:
	m.G0 = g + 16
	return d
a:
	aL = *(*int32)(unsafe.Add(a, _consts[22]))
	if aL != 0 {
		goto r
	}
	Fn2216(m, 20205684)
	a = m.M
r:
	Z = 0
	aM = *(*int32)(unsafe.Add(a, _consts[23]))
	if aM|l5 == Z {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 48
	d = Z
	goto b
g:
	if u != 0 {
		d = u
		goto b
	}
	if l5 != 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if (ar^-1)&1 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[21]))
	if 128 < uint32(v) {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[25]))
	if as != 0 {
		goto t
	}
	Fn2216(m, 20205804)
	a = m.M
t:
	N = 0
	w = *(*int32)(unsafe.Add(a, _consts[26]))
	if N < w {
		goto u
	}
	O = N
v:
	if 4194303 < w {
		goto w
	}
	n = O << 10
x:
	if n == 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if at != 0 {
		goto y
	}
	P = n
z:
	x = (P + 4194303) & -4194304
	if uint32(v) < 8 {
		h = x
		goto A
	}
	af = base.I64_extend_i32_u(int32(1)<<(uint(int32(uint32(v)>>3))%32)) * base.I64_extend_i32_u(x)
	if base.I32_wrap_i64(int64(uint64(af)>>32)) != 0 {
		goto B
	}
	Q = base.I32_wrap_i64(af)
C:
	h = Q
A:
	if uint32(h) < uint32(l0) {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[28]))
	if au != 0 {
		goto D
	}
	Fn2216(m, 20205424)
	a = m.M
D:
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	if R != 2 {
		goto E
	}
	av = 0
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if aw == av {
		o = 1
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, _consts[31]))
	if ax != 0 {
		goto F
	}
	Fn2216(m, 20205464)
	a = m.M
F:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[32]))
	o = base.B2i32(az != ay)
h:
	T = 0
	y = g + 12
	aC = m.G0
	b = aC - 112
	m.G0 = b
	if y == T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
G:
	if uint32(h) < 2147483647 {
		goto H
	}
	c = h
I:
	if -1 < c {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn2215(m, 61, 17057860, b)
	a = m.M
	p = 48
f:
	m.G0 = b + 112
	if p != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = 0
	if X < 1 {
		goto K
	}
	Y = X + -1
L:
	e = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[33])))
	if e == 0 {
		f = i
		goto d
	}
	if l4 != 0 {
		goto M
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e+65))))
	if aG != 0 {
		f = i
		goto d
	}
M:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH == i {
		goto N
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e+64))))
	if 1&(aI^1) == 0 {
		f = i
		goto d
	}
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if aJ < 1 {
		goto O
	}
	f = i
d:
	if f != 0 {
		d = f
		goto b
	}
	goto a
e:
	u = 0
	goto g
c:
	u = l
	goto g
o:
	if l5 < 1 {
		goto P
	}
	H = l5 + -1
Q:
	if uint32(k) <= uint32(H) {
		goto e
	}
	I = Fn2249(m, l5, 1, l0, l3, l4, l5, l6)
	a = m.M
	if I != 0 {
		l = I
		goto c
	}
	goto e
P:
	H = 132
	goto Q
u:
	O = w
	goto v
w:
	n = 2147483647
	goto x
y:
	P = int32(uint32(n) >> 2)
	goto z
B:
	Q = x
	goto C
E:
	aA = *(*int32)(unsafe.Add(a, _consts[28]))
	if aA != 0 {
		S = R
		goto R
	}
	Fn2216(m, 20205424)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	S = aB
R:
	o = base.B2i32(S == 1)
	goto h
J:
	U = 48
	z = Fn2250(m, c, 4194304, o, l4, b+92)
	a = m.M
	if z == 0 {
		p = U
		goto f
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	aE = Fn2262(m, z, c, V, -1, T, b+72, y)
	a = m.M
	if aE != 0 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aR = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aS
	Fn2243(m, z, c, o, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = int32(uint32(c+1023) >> 10)
	Fn2252(m, 17053432, b+32)
	a = m.M
	p = U
	goto f
H:
	c = (h + 4194303) & -4194304
	goto I
S:
	if V != 0 {
		goto T
	}
	W = 17063712
U:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32(c+1023) >> 10)
	Fn2252(m, 17054262, b+16)
	a = m.M
	p = 0
	goto f
T:
	W = 17026794
	goto U
K:
	Y = 132
	goto L
O:
	aK = Fn2251(m, e, int32(uint32(l0+4194303)>>22), l3, l6)
	a = m.M
	f = aK
	goto d
s:
	if l2 == 0 {
		goto V
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l6)+16)) = q
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(l6))) = ag
	if 4194304 < uint32(l2) {
		d = q
		goto b
	}
	if uint32(l0) < uint32(l2) {
		d = q
		goto b
	}
	aa = l1 + -1
	A = aa + l2
	if l1&aa != 0 {
		goto W
	}
	ab = A & (0 - l1)
X:
	B = ab - l2
	if uint32(B^-1) <= uint32(l0) {
		d = q
		goto b
	}
	ac = Fn2250(m, B+l0, l1, l3, l4, l6)
	a = m.M
	if ac != 0 {
		goto Y
	}
	ad = 0
Z:
	d = ad
	goto b
V:
	aO = Fn2250(m, l0, l1, l3, l4, l6)
	a = m.M
	d = aO
	goto b
W:
	aN = base.I32_rem_u_s(A, l1)
	ab = A - aN
	goto X
Y:
	ad = ac + B
	goto Z
}
func Fn2284(m *base.Module, l0 int32) {
	a := m.M
	var ay, v, b, az, e, aA, w, x, y, aB, aC, aD, aE, z, d, aF int32
	var aG, aH, A, B, g, h, i, f, j, C, D, E, F, c, G, H int32
	var I, J, k, K, L, N, O, l, P, Q, R, S, T, n, U, V int32
	var W, X, Y, o, Z, aa, ab, ac, ad, p, ae, af, ag, ah, ai, q int32
	var aj, ak, al, am, an, r, ao, ap, aq, ar, as, s, t, at, u int32
	var au, av, aw, aI, aJ, aK, aL, aM, ax int64
	_, _ = aD, aF
	ay = m.G0
	v = 16
	b = ay - v
	m.G0 = b
	az = m.G0
	e = az - v
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, _consts[34]))
	w = Fn12342(m, aA, 1, e+8)
	a = m.M
	if w == 0 {
		x = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
		au = *(*int64)(unsafe.Add(a, uint32(e)+8))
		av = 1000000000
		aw = base.I64_div_u_s(au, av)
		*(*int64)(unsafe.Add(a, uint32(b))) = aw
		aI = au - aw*av
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(aI)
		y = x
	} else {
		*(*int32)(unsafe.Add(a, _consts[4])) = w
		y = -1
	}
	m.G0 = e + 16
	if y != 0 {
		aD = 0
		aE = m.G0
		z = 16
		d = aE - z
		m.G0 = d
		aF = Fn12324(m, 20130272, d)
		a = m.M
		aK = *(*int64)(unsafe.Add(a, _consts[35]))
		aL = *(*int64)(unsafe.Add(a, uint32(d)))
		aG = *(*int32)(unsafe.Add(a, _consts[36]))
		aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
		m.G0 = d + z
		aM = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(aL-aK), float64(1e+09)), base.F64_convert_i32_s(aG)), base.F64_convert_i32_s(aH))), int64(1000000))
		ax = aM
	} else {
		aJ = *(*int64)(unsafe.Add(a, uint32(b)))
		aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
		aC = base.I32_div_s(aB, int32(1000000))
		ax = aJ*1000 + base.I64_extend_i32_u(aC)
	}
	A = base.I32_wrap_i64(ax)
	B = 990
	g = A ^ B
	h = base.B2i32(A == B)
	i = g
	f = 1
	for {
		if h&1 != 0 {
			j = 17
		} else {
			j = i
		}
		C = 16
		D = (int32(uint32(j)>>(uint(C)%32)) ^ j) * 2146121005
		E = (int32(uint32(D)>>15) ^ D) * -2073254261
		F = 1
		c = int32(uint32(E)>>(uint(C)%32)) ^ E + F
		G = base.B2i32(c == 0)
		H = f + F
		if uint32(f) <= uint32((int32(uint32(g)>>17)^g)&15) {
			h = G
			i = c
			f = H
			continue
		}
		if c == 0 {
			h = G
			i = c
			f = H
			continue
		}
		break
		break
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+132))) = uint8(I)
	J = 0
	base.MemoryFill(m, l0+64, J, int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = J
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = l0
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 7719281312240119090
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3684054920433006693
	k = 16
	K = (int32(uint32(c)>>(uint(k)%32)) ^ c) * 2146121005
	L = (int32(uint32(K)>>15) ^ K) * -2073254261
	N = int32(uint32(L)>>(uint(k)%32)) ^ L
	*(*int32)(unsafe.Add(a, uint32(l0+k))) = N
	O = N + I
	if O != 0 {
		l = O
	} else {
		l = 17
	}
	P = 16
	Q = (int32(uint32(l)>>(uint(P)%32)) ^ l) * 2146121005
	R = (int32(uint32(Q)>>15) ^ Q) * -2073254261
	S = int32(uint32(R)>>(uint(P)%32)) ^ R
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = S
	T = S + 1
	if T != 0 {
		n = T
	} else {
		n = 17
	}
	U = 16
	V = (int32(uint32(n)>>(uint(U)%32)) ^ n) * 2146121005
	W = (int32(uint32(V)>>15) ^ V) * -2073254261
	X = int32(uint32(W)>>(uint(U)%32)) ^ W
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = X
	Y = X + 1
	if Y != 0 {
		o = Y
	} else {
		o = 17
	}
	Z = 16
	aa = (int32(uint32(o)>>(uint(Z)%32)) ^ o) * 2146121005
	ab = (int32(uint32(aa)>>15) ^ aa) * -2073254261
	ac = int32(uint32(ab)>>(uint(Z)%32)) ^ ab
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = ac
	ad = ac + 1
	if ad != 0 {
		p = ad
	} else {
		p = 17
	}
	ae = 16
	af = (int32(uint32(p)>>(uint(ae)%32)) ^ p) * 2146121005
	ag = (int32(uint32(af)>>15) ^ af) * -2073254261
	ah = int32(uint32(ag)>>(uint(ae)%32)) ^ ag
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = ah
	ai = ah + 1
	if ai != 0 {
		q = ai
	} else {
		q = 17
	}
	aj = 16
	ak = (int32(uint32(q)>>(uint(aj)%32)) ^ q) * 2146121005
	al = (int32(uint32(ak)>>15) ^ ak) * -2073254261
	am = int32(uint32(al)>>(uint(aj)%32)) ^ al
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = am
	an = am + 1
	if an != 0 {
		r = an
	} else {
		r = 17
	}
	ao = 16
	ap = (int32(uint32(r)>>(uint(ao)%32)) ^ r) * 2146121005
	aq = (int32(uint32(ap)>>15) ^ ap) * -2073254261
	ar = int32(uint32(aq)>>(uint(ao)%32)) ^ aq
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = ar
	as = ar + 1
	if as != 0 {
		s = as
	} else {
		s = 17
	}
	t = 16
	at = (int32(uint32(s)>>(uint(t)%32)) ^ s) * 2146121005
	u = (int32(uint32(at)>>15) ^ at) * -2073254261
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = int32(uint32(u)>>(uint(t)%32)) ^ u&65535 | u&-65536
	m.G0 = b + t
	return
}
func Fn2436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, au, D, e, E, F, j, h, k, G, H, I, l, n, o, d int32
	var J, c, p, av, b, aw, ax, K, ay, L, N, q, O, P, r, Q int32
	var R, az, S, T, aA, U, V, s, t, u, W, X, Y, Z, aa, v int32
	var ab, ac, ad, ae, f, aB, aC, af, w, i, x, y, ag, ah, ai, aD int32
	var aj, aE, ak, aF, al, am, an, aG, z, ao, aH, A, ap, aq, B, ar int32
	var as, at, g int32
	C = l0 + 20
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	D = l0 + 16
	e = au
c:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = e
	j = E
	h = E & l2
	k = e
	G = l2
	H = 0
h:
	if uint32(j) < uint32(h+9) {
		goto i
	}
	I = 10
j:
	l = F
	n = j
	o = k
	d = H
	J = I
	c = k + h<<3
k:
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av == 0 {
		goto m
	}
l:
	if p != l2 {
		goto n
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == l1 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aw != 20225472 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ax != 20225472 {
		goto b
	}
	K = 8
	ay = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = *(*int32)(unsafe.Add(a, uint32(b+K)))
	if ay != L {
		goto b
	}
	N = 16
	q = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	O = 2
	P = 7
	r = *(*int32)(unsafe.Add(a, uint32(b+N)))
	Q = int32(uint32(r)>>(uint(O)%32)) & P
	if int32(uint32(q)>>(uint(O)%32))&P != Q {
		goto b
	}
	if r&32 == 0 {
		goto o
	}
	if r&64 != 0 {
		goto p
	}
	R = 28
q:
	S = b + R
r:
	if q&32 == 0 {
		goto s
	}
	if q&64 != 0 {
		goto t
	}
	T = 28
u:
	U = l1 + T
v:
	V = Q * L
	s = 0
	if V == s {
		v = s
		goto e
	}
	t = S
	u = U
	W = V
w:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if X != Y {
		goto x
	}
	Z = 1
	aa = W + -1
	if aa != 0 {
		t = t + Z
		u = u + Z
		W = aa
		goto w
	}
	v = s
e:
	if v == 0 {
		goto d
	}
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
y:
	ac = Fn2162(m, b, l1, 2)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if 0 < ac {
		goto d
	}
	if ac < 0 {
		goto z
	}
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	if o != f {
		e = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB != b {
		e = f
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	w = f
	i = aC
	x = f
	y = d
A:
	ag = J + -1
	if ag != 0 {
		l = w
		n = i
		o = x
		d = y
		J = ag
		c = c + 8
		goto k
	}
	ah = 5
	ai = int32(uint32(G) >> (uint(ah) % 32))
	F = w
	j = i
	h = i & (ai + h*ah + 1)
	k = x
	G = ai
	H = y
	goto h
a:
	return g
g:
	Fn2144(m, l1)
	a = m.M
	g = at
	goto a
z:
	B = -1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ar {
		g = B
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	if as != 0 {
		g = B
		goto a
	}
	at = B
	goto g
d:
	A = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ap {
		g = A
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = aq
	if aq == 0 {
		at = A
		goto g
	}
	g = A
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l2
	ak = l0 + 8
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = 1
	am = aF + al
	*(*int32)(unsafe.Add(a, uint32(ak))) = am
	an = l0 + 12
	aG = *(*int32)(unsafe.Add(a, uint32(an)))
	z = aG + al
	*(*int32)(unsafe.Add(a, uint32(an))) = z
	if uint32(n*3) <= uint32(am*5) {
		goto C
	}
	return 0
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d+4))) = l2
	aj = l0 + 12
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aE + 1
	return 0
m:
	if d == 0 {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aD != -1 {
		e = l
		goto c
	}
	goto D
i:
	I = 1
	goto j
n:
	if p == -1 {
		goto E
	}
	af = d
F:
	w = l
	i = n
	x = o
	y = af
	goto A
o:
	az = *(*int32)(unsafe.Add(a, uint32(b+28)))
	S = az
	goto r
p:
	R = 20
	goto q
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	U = aA
	goto v
t:
	T = 20
	goto u
x:
	v = X - Y
	goto e
E:
	af = c
	goto F
C:
	if 50000 < z {
		goto G
	}
	ao = 2
H:
	aH = Fn2437(m, l0, z<<(uint(ao)%32))
	a = m.M
	return aH
G:
	ao = 1
	goto H
}
func Fn2547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, i, f, bI, z, A, bJ, bK, r, bL, aB, B, aC, aD, j, bM int32
	var aE, aF, V, W, aG, c, bN, k, aH, bO, X, bP, bQ, bR, Y, aI int32
	var aJ, bS, s, Z, aK, aL, C, D, aa, aM, aN, bT, E, F, bU, bV int32
	var t, bW, aO, G, aP, aQ, l, bX, aR, aS, ab, ac, aT, d, bY, n int32
	var aU, bZ, ad, b0, b1, b2, ae, aV, aW, b3, u, af, aX, aY, H, I int32
	var ag, aZ, a0, b4, J, K, b5, b6, v, b7, a1, L, a2, a3, o, b8 int32
	var a4, a5, ah, ai, a6, e, b9, p, a7, ca, aj, cb, cc, cd, ak, a8 int32
	var a9, ce, w, al, ba, bb, N, O, am, bc, bd, be, g, cf, cg, P int32
	var Q, ch, ci, bf, bg, an, x, bh, bi, bj, bk, bl, ao, bm, cj, bn int32
	var ck, h, bo, ap, R, bp, aq, bq, cl, ar, br, cm, cn, bs, co, as int32
	var cp, at, au, bt, bu, bv, cq, av, cr, q, bw, cs, aw, ct, cu, cv int32
	var ax, bx, by, cw, y, ay, bz, bA, S, T, bB, bC, az, U, bD, aA int32
	var bE, bF, bG, b int32
	_, _, _, _, _, _ = bL, bM, bW, bX, b7, b8
	bH = m.G0
	i = bH - 16
	m.G0 = i
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 1029 < uint32(f+5) {
		goto u
	}
	c = f<<4 + 20252432
b:
	if c != 0 {
		goto v
	}
	b = -1
a:
	m.G0 = i + 16
	return b
v:
	bN = m.G0
	k = bN - 16
	m.G0 = k
	aH = Fn3052(m, 17124832)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	if aH != 0 {
		goto w
	}
	C = -1
e:
	m.G0 = k + 16
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < C {
		goto x
	}
	if 1073741823 < D {
		b = -1
		goto a
	}
	aa = -1
	aM = D + aa
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		b = aa
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = aa
	goto a
u:
	if 2147483646 < uint32(f+1073741823) {
		goto y
	}
	bI = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	if A == bI {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37]))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38]))) = bK + -1
	Fn2197(m, A)
	a = m.M
	B = A
A:
	aC = f >> 31
	*(*int32)(unsafe.Add(a, uint32(B+12))) = f ^ aC - aC
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(B+aD))) = int32(uint32(f)>>30)&2 | aD
	c = B
	goto b
y:
	j = Fn2372(m, 20)
	a = m.M
	if j != 0 {
		goto B
	}
	bM = Fn4137(m)
	a = m.M
	c = 0
	goto b
z:
	r = Fn2372(m, 16)
	a = m.M
	if r == 0 {
		bL = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20189268
	aB = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < aB {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = aB + 1
C:
	Fn2197(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r+8))) = 1
	B = r
	goto A
B:
	aE = f >> 31
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20189268
	aF = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < aF {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = aF + 1
D:
	Fn2197(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = int32(uint32(f)>>30)&2 | 16
	V = j + 12
	W = f ^ aE - aE
E:
	*(*int32)(unsafe.Add(a, uint32(V))) = W & 1073741823
	aG = int32(uint32(W) >> 30)
	if aG != 0 {
		V = V + 4
		W = aG
		goto E
	}
	c = j
	goto b
w:
	bO = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bO, k+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if bP&32 != 0 {
		goto F
	}
	if X == 20193232 {
		goto G
	}
	bQ = Fn2627(m, X, 20193232)
	a = m.M
	if bQ == 0 {
		goto H
	}
G:
	bR = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bR, 16792923)
	a = m.M
	s = -1
j:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aK {
		C = s
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aL
	if aL != 0 {
		C = s
		goto e
	}
	Fn2144(m, Z)
	a = m.M
	C = s
	goto e
F:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aI {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aI + 1
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
J:
	bS = Fn1792(m, l1, Y, c)
	a = m.M
	s = bS
	goto j
H:
	Fn4147(m, 16960634, 2799)
	a = m.M
	s = -1
	goto j
x:
	if 1073741823 < D {
		goto k
	}
	aN = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto k
	}
	Fn2144(m, c)
	a = m.M
k:
	if 1029 < uint32(l2+5) {
		goto K
	}
	d = l2<<4 + 20252432
c:
	if d == 0 {
		b = -1
		goto a
	}
	bY = m.G0
	n = bY - 16
	m.G0 = n
	aU = Fn3052(m, 17124850)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aU
	if aU != 0 {
		goto L
	}
	H = -1
f:
	m.G0 = n + 16
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < H {
		goto M
	}
	if 1073741823 < I {
		b = -1
		goto a
	}
	ag = -1
	aZ = I + ag
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		b = ag
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = ag
	goto a
K:
	if 2147483646 < uint32(l2+1073741823) {
		goto N
	}
	bT = 0
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	if F == bT {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37]))) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38]))) = bV + -1
	Fn2197(m, F)
	a = m.M
	G = F
P:
	aP = l2 >> 31
	*(*int32)(unsafe.Add(a, uint32(G+12))) = l2 ^ aP - aP
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(G+aQ))) = int32(uint32(l2)>>30)&2 | aQ
	d = G
	goto c
N:
	l = Fn2372(m, 20)
	a = m.M
	if l != 0 {
		goto Q
	}
	bX = Fn4137(m)
	a = m.M
	d = 0
	goto c
O:
	t = Fn2372(m, 16)
	a = m.M
	if t == 0 {
		bW = Fn4137(m)
		a = m.M
		d = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20189268
	aO = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < aO {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = aO + 1
R:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+8))) = 1
	G = t
	goto P
Q:
	aR = l2 >> 31
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20189268
	aS = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < aS {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = aS + 1
S:
	Fn2197(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l+8))) = int32(uint32(l2)>>30)&2 | 16
	ab = l + 12
	ac = l2 ^ aR - aR
T:
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac & 1073741823
	aT = int32(uint32(ac) >> 30)
	if aT != 0 {
		ab = ab + 4
		ac = aT
		goto T
	}
	d = l
	goto c
L:
	bZ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bZ, n+12)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if b0&32 != 0 {
		goto U
	}
	if ad == 20193232 {
		goto V
	}
	b1 = Fn2627(m, ad, 20193232)
	a = m.M
	if b1 == 0 {
		goto W
	}
V:
	b2 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, b2, 16792923)
	a = m.M
	u = -1
l:
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aX {
		H = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aY
	if aY != 0 {
		H = u
		goto f
	}
	Fn2144(m, af)
	a = m.M
	H = u
	goto f
U:
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aV {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aV + 1
X:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aW + 1
Y:
	b3 = Fn1792(m, l1, ae, d)
	a = m.M
	u = b3
	goto l
W:
	Fn4147(m, 16960634, 2799)
	a = m.M
	u = -1
	goto l
M:
	if 1073741823 < I {
		goto m
	}
	a0 = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		goto m
	}
	Fn2144(m, d)
	a = m.M
m:
	if 1029 < uint32(l3+5) {
		goto Z
	}
	e = l3<<4 + 20252432
d:
	if e == 0 {
		b = -1
		goto a
	}
	b9 = m.G0
	p = b9 - 16
	m.G0 = p
	a7 = Fn3052(m, 17124864)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a7
	if a7 != 0 {
		goto aa
	}
	N = -1
g:
	m.G0 = p + 16
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < N {
		goto ab
	}
	if 1073741823 < O {
		b = -1
		goto a
	}
	am = -1
	bc = O + am
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		b = am
		goto a
	}
	Fn2144(m, e)
	a = m.M
	b = am
	goto a
Z:
	if 2147483646 < uint32(l3+1073741823) {
		goto ac
	}
	b4 = 0
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	if K == b4 {
		goto ad
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38]))) = b6 + -1
	Fn2197(m, K)
	a = m.M
	L = K
ae:
	a2 = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(L+12))) = l3 ^ a2 - a2
	a3 = 8
	*(*int32)(unsafe.Add(a, uint32(L+a3))) = int32(uint32(l3)>>30)&2 | a3
	e = L
	goto d
ac:
	o = Fn2372(m, 20)
	a = m.M
	if o != 0 {
		goto af
	}
	b8 = Fn4137(m)
	a = m.M
	e = 0
	goto d
ad:
	v = Fn2372(m, 16)
	a = m.M
	if v == 0 {
		b7 = Fn4137(m)
		a = m.M
		e = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20189268
	a1 = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = a1 + 1
ag:
	Fn2197(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v+8))) = 1
	L = v
	goto ae
af:
	a4 = l3 >> 31
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	a5 = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < a5 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = a5 + 1
ah:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = int32(uint32(l3)>>30)&2 | 16
	ah = o + 12
	ai = l3 ^ a4 - a4
ai:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai & 1073741823
	a6 = int32(uint32(ai) >> 30)
	if a6 != 0 {
		ah = ah + 4
		ai = a6
		goto ai
	}
	e = o
	goto d
aa:
	ca = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, ca, p+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if cb&32 != 0 {
		goto aj
	}
	if aj == 20193232 {
		goto ak
	}
	cc = Fn2627(m, aj, 20193232)
	a = m.M
	if cc == 0 {
		goto al
	}
ak:
	cd = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, cd, 16792923)
	a = m.M
	w = -1
n:
	al = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		N = w
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bb
	if bb != 0 {
		N = w
		goto g
	}
	Fn2144(m, al)
	a = m.M
	N = w
	goto g
aj:
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a8 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a8 + 1
am:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
an:
	ce = Fn1792(m, l1, ak, e)
	a = m.M
	w = ce
	goto n
al:
	Fn4147(m, 16960634, 2799)
	a = m.M
	w = -1
	goto n
ab:
	if 1073741823 < O {
		goto o
	}
	bd = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto o
	}
	Fn2144(m, e)
	a = m.M
o:
	be = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(be)))
	if g != 0 {
		goto ao
	}
	h = 20309452
h:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	if h == 0 {
		b = -1
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1 <= bo {
		goto ap
	}
	bu = 0
aq:
	bv = -1
	cq = Fn2591(m, i+12, bu)
	a = m.M
	if cq == bv {
		b = bv
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cr = m.G0
	q = cr - 16
	m.G0 = q
	bw = Fn3052(m, 17124881)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bw
	if bw != 0 {
		goto ar
	}
	S = -1
i:
	m.G0 = q + 16
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if S < 0 {
		U = T
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bB {
		b = 0
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bC
	az = 0
	if bC == az {
		bF = az
		bG = T
		goto q
	}
	b = az
	goto a
ao:
	if !(-1 < g) {
		Fn4147(m, 16960884, 40)
		a = m.M
		h = 0
		goto h
	}
	if 20 < uint32(g) {
		goto as
	}
	cf = 0
	cg = *(*int32)(unsafe.Add(a, _consts[7]))
	P = cg + g<<3
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	if Q == cf {
		goto r
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37]))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[38]))) = ci + -1
	Fn2197(m, Q)
	a = m.M
	an = Q
at:
	*(*int32)(unsafe.Add(a, uint32(an+12))) = -1
	x = an
au:
	bh = g << 2
	if bh == 0 {
		goto av
	}
	base.MemoryFill(m, x+16, int32(0), bh)
av:
	bi = *(*int32)(unsafe.Add(a, _consts[7]))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+3836)))
	bk = bj + 4
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ao = x + -8
	*(*int32)(unsafe.Add(a, uint32(bl))) = ao
	bm = x + -4
	cj = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bl | cj&3
	bn = bi + 3824
	ck = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ck + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = bj
	*(*int32)(unsafe.Add(a, uint32(bk))) = ao
	h = x
	goto h
s:
	h = 0
	goto h
aw:
	bg = Fn4137(m)
	a = m.M
	if bg != 0 {
		x = bg
		goto au
	}
	goto s
r:
	bf = Fn4222(m, 20216096, g)
	a = m.M
	if bf != 0 {
		an = bf
		goto at
	}
	goto s
as:
	if 536870907 < uint32(g) {
		goto aw
	}
	goto r
q:
	Fn2144(m, bG)
	a = m.M
	b = bF
	goto a
p:
	bD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bD {
		b = -1
		goto a
	}
	aA = -1
	bE = bD + aA
	*(*int32)(unsafe.Add(a, uint32(U))) = bE
	if bE != 0 {
		b = aA
		goto a
	}
	bF = aA
	bG = U
	goto q
ap:
	ap = 0
	R = ap
	bp = ap
	aq = ap
	bq = bo
ax:
	cl = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(cl+aq)))
	if ar == 16945670 {
		at = R
		au = bq
		goto ay
	}
	br = Fn12685(m, ar)
	a = m.M
	if -1 < br {
		goto az
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, cn, 16900328)
	a = m.M
	as = cm
aA:
	if as == 0 {
		U = h
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h+16+R<<2))) = as
	cp = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	at = R + 1
	au = cp
ay:
	bt = bp + 1
	if bt < au {
		R = at
		bp = bt
		aq = aq + 8
		bq = au
		goto ax
	}
	bu = at
	goto aq
az:
	bs = 0
	co = Fn3050(m, ar, br, 1, bs, bs)
	a = m.M
	as = co
	goto aA
ar:
	cs = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, cs, q+12)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aw+87))))
	if ct&32 != 0 {
		goto aB
	}
	if aw == 20193232 {
		goto aC
	}
	cu = Fn2627(m, aw, 20193232)
	a = m.M
	if cu == 0 {
		goto aD
	}
aC:
	cv = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, cv, 16792923)
	a = m.M
	y = -1
t:
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bz {
		S = y
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bA
	if bA != 0 {
		S = y
		goto i
	}
	Fn2144(m, ay)
	a = m.M
	S = y
	goto i
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bx {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bx + 1
aE:
	by = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < by {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = by + 1
aF:
	cw = Fn1792(m, l1, ax, av)
	a = m.M
	y = cw
	goto t
aD:
	Fn4147(m, 16960634, 2799)
	a = m.M
	y = -1
	goto t
}
func Fn2580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, g, k, y, z, ae, af, ag, ah, ai, A, aj, B, b, ak, al int32
	var C, d, am, an, ao, ap, aq, h, i, ar, as, at, l, au, av, D int32
	var E, e, F, G, n, aw, H, o, f, I, J, p, q, r, K, L int32
	var s, N, ax, j, O, P, Q, R, t, u, S, T, v, U, ay, w int32
	var V, W, X, Y, Z, aa, x, ab, az, ac, aA, c int32
	_, _, _ = ai, ak, ao
	ad = m.G0
	g = ad - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if y != 0 {
		goto b
	}
	if k != 20216096 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
h:
	c = l1
a:
	m.G0 = g + 16
	return c
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if ae&4 == 0 {
		af = *(*int32)(unsafe.Add(a, uint32(k+12)))
		*(*int32)(unsafe.Add(a, uint32(g))) = af
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[15]))
		ai = Fn4103(m, ah, 16924055, g)
		a = m.M
		c = ag
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if A != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aj != 20216096 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B <= 1073741823 {
		goto i
	}
	c = l0
	goto a
c:
	b = A + y
	if b != 0 {
		goto j
	}
	c = 20309452
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + 1
	c = l0
	goto a
j:
	if -1 < b {
		goto k
	}
	ak = 0
	al = m.G0
	C = 16
	d = al - C
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960884
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	ao = Fn4108(m, am, an, 16879944, d)
	a = m.M
	m.G0 = d + C
d:
	c = 0
	goto a
e:
	I = f + 16
	J = l0 + 8
	p = *(*int32)(unsafe.Add(a, uint32(J)))
	if p < 1 {
		Q = p
		goto l
	}
	q = I
	r = l0 + 16
	K = p
	L = 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		j = K
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 1
	ax = *(*int32)(unsafe.Add(a, uint32(J)))
	j = ax
n:
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	O = 4
	P = L + 1
	if P < j {
		q = q + O
		r = r + O
		K = j
		L = P
		goto m
	}
	Q = j
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if R < 1 {
		goto o
	}
	t = I + Q<<2
	u = l1 + 16
	S = 0
	T = R
p:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		w = T
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = ay
q:
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	V = 4
	W = S + 1
	if W < w {
		t = t + V
		u = u + V
		S = W
		T = w
		goto p
	}
o:
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	x = f + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = x
	ab = f + -4
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | az&3
	ac = X + 3824
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = x
	c = f
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	f = o
	goto e
k:
	if 20 < uint32(b) {
		goto r
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	h = aq + b<<3
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	if i == ap {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37]))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38]))) = as + -1
	Fn2197(m, i)
	a = m.M
	o = i
	goto f
s:
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	H = Fn1132(m, aw)
	a = m.M
	if H != 0 {
		f = H
		goto e
	}
	goto d
g:
	at = 20216096
	if -1 < b {
		goto t
	}
	Fn4147(m, 16961392, 2056)
	a = m.M
	n = 0
u:
	if n != 0 {
		o = n
		goto f
	}
	goto d
r:
	if 536870907 < uint32(b) {
		goto s
	}
	goto g
t:
	l = 0
	au = *(*int32)(unsafe.Add(a, _consts[41]))
	av = *(*int32)(unsafe.Add(a, _consts[42]))
	D = 3
	E = *(*int32)(unsafe.Add(a, _consts[43]))
	e = Fn4221(m, (au+av*b+D)&-4, (int32(uint32(E)>>14)&1+base.B2i32(E&24 != l))<<(uint(D)%32))
	a = m.M
	if e == l {
		G = l
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = at
	F = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = F + 1
w:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	G = e
v:
	n = G
	goto u
}
func Fn2765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, c, R, k, B, aZ, S, b, a0, q, a1, r, a2, T, s, a3 int32
	var C, e, U, V, W, X, D, Y, Z, aa, E, ab, ac, a4, l, t int32
	var ad, F, f, G, n, ae, af, ag, ah, u, v, ai, aj, a5, ak, al int32
	var am, a6, g, an, ao, ap, aq, H, h, I, o, ar, as, at, au, w int32
	var x, av, aw, a7, ax, a8, ay, a9, ba, bb, az, J, aA, aB, bc, aC int32
	var aD, K, L, N, bd, d, O, be, bf, bg, aE, aF, i, bh, aG, aH int32
	var bi, aI, bj, aJ, aK, bk, aL, aM, aN, bl, p, aO, aP, aQ, y, z int32
	var P, aR, j, bm, aS, bn, aT, aU, bo, A, bp, aV, bq, br, aW, bs int32
	var aX, Q int32
	_ = bk
	aY = m.G0
	c = aY - 16
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if R&512 != 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if k == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aZ = Fn12685(m, B)
	a = m.M
	S = Fn12676(m, B, 46, aZ+1)
	a = m.M
	if S != 0 {
		goto o
	}
	b = B
p:
	if b&3 == 0 {
		e = b
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a0 != 0 {
		goto q
	}
	t = b - b
r:
	if t != 0 {
		goto s
	}
	ak = 0
t:
	if ak != 0 {
		goto d
	}
	al = 40
	am = k + t
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a6 != al {
		goto d
	}
	g = am
	an = al
u:
	ao = an & 255
	switch ao {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto e
	case 10:
		goto v
	default:
	}
	if ao != 41 {
		goto e
	}
	ap = 17063343
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aq != 0 {
		goto w
	}
	av = ap
	aw = 0
x:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw-a7 != 0 {
		goto e
	}
	ax = g + 6
	if ax != 0 {
		A = ax
		goto y
	}
d:
	A = k
y:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bp != 0 {
		goto z
	}
	Q = 20198636
l:
	m.G0 = c + 16
	return Q
k:
	if R&2 == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	bb = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	az = bb + -1
	J = ba + az*28
	aA = J + 91548
	if 10 < uint32(az) {
		goto B
	}
	aB = J + 97240
C:
	bc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	if bc == l0 {
		goto D
	}
	aC = aB
E:
	aD = aC + 16
F:
	K = *(*int32)(unsafe.Add(a, uint32(aD)))
	L = 20278032
	N = c + 12
	bd = m.G0
	d = bd - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if O == 20193232 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if be&536870912 != 0 {
		goto f
	}
	bf = Fn2627(m, O, 20193232)
	a = m.M
	if bf != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	P = -1
m:
	m.G0 = d + 16
	if P != 0 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = aR + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 20198636
b:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = bo
	goto l
o:
	b = S + 1
	goto p
c:
	t = l - b
	goto r
a:
	U = e + -5
	V = e + -4
I:
	W = 4
	X = U + W
	D = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = D
		goto I
	}
	aa = X
	E = D
J:
	ab = 1
	ac = aa + ab
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a4 != 0 {
		aa = ac
		E = E + ab
		goto J
	}
	l = ac
	goto c
q:
	q = b + 1
	if q&3 == 0 {
		e = q
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a1 == 0 {
		l = q
		goto c
	}
	r = b + 2
	if r&3 == 0 {
		e = r
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a2 == 0 {
		l = r
		goto c
	}
	T = 3
	s = b + T
	if s&T == 0 {
		e = s
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a3 == 0 {
		l = s
		goto c
	}
	C = b + 4
	if C&3 != 0 {
		l = C
		goto c
	}
	e = C
	goto a
s:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ad != 0 {
		goto K
	}
	ai = b
	aj = 0
L:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	ak = aj - a5
	goto t
K:
	F = k + 1
	f = b
	G = t + -1
	n = ad
M:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if n&255 != ae {
		u = f
		v = n
		goto g
	}
	if ae == 0 {
		u = f
		v = n
		goto g
	}
	if G == 0 {
		u = f
		v = n
		goto g
	}
	af = 1
	ag = f + af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah != 0 {
		F = F + af
		f = ag
		G = G + -1
		n = ah
		goto M
	}
	u = ag
	v = 0
g:
	ai = u
	aj = v & 255
	goto L
e:
	ay = g + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	g = ay
	an = a9
	goto u
v:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if a8 == 10 {
		goto d
	}
	goto e
w:
	H = g + 1
	h = ap
	I = 5
	o = aq
N:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o&255 != ar {
		w = h
		x = o
		goto h
	}
	if ar == 0 {
		w = h
		x = o
		goto h
	}
	if I == 0 {
		w = h
		x = o
		goto h
	}
	as = 1
	at = h + as
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if au != 0 {
		H = H + as
		h = at
		I = I + -1
		o = au
		goto N
	}
	w = at
	x = 0
h:
	av = w
	aw = x & 255
	goto x
A:
	aD = l0 + 132
	goto F
B:
	aB = aA
	goto C
D:
	aC = aA
	goto E
G:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aS = *(*int32)(unsafe.Add(a, uint32(bm+136)))
	if aS == 0 {
		goto b
	}
	bn = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, j, 0, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bn
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
	goto b
f:
	bg = *(*int32)(unsafe.Add(a, _consts[47]))
	if bg != 20225472 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, _consts[48]))
	if aE != -1 {
		aN = aE
		goto n
	}
O:
	aF = Fn2165(m, L)
	a = m.M
	if aF != -1 {
		aN = aF
		goto n
	}
	i = Fn4125(m)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aG = *(*int32)(unsafe.Add(a, _consts[15]))
	if bh == aG {
		goto P
	}
	Fn4105(m, i)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	P = -1
	goto m
n:
	bl = Fn1781(m, K, L, aN, d+12)
	a = m.M
	if bl != -3 {
		goto Q
	}
	y = 0
	z = -1
j:
	*(*int32)(unsafe.Add(a, uint32(N))) = y
	P = z
	goto m
P:
	aH = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if aH != 20193232 {
		goto R
	}
	aJ = 17036955
	aK = aG
S:
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	bk = Fn4103(m, aK, aJ, d)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
	goto i
R:
	bi = Fn2627(m, aH, 20193232)
	a = m.M
	if bi != 0 {
		goto T
	}
	aI = 17036996
U:
	bj = *(*int32)(unsafe.Add(a, _consts[15]))
	aJ = aI
	aK = bj
	goto S
T:
	aI = 17036955
	goto U
Q:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 0 {
		aO = 0
		y = aO
		z = aO
		goto j
	}
	aP = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		y = p
		z = aP
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
	y = p
	z = aP
	goto j
z:
	aV = Fn12685(m, A)
	a = m.M
	if -1 < aV {
		goto V
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, br, 16900328)
	a = m.M
	aX = bq
W:
	Q = aX
	goto l
V:
	aW = 0
	bs = Fn3050(m, A, aV, 1, aW, aW)
	a = m.M
	aX = bs
	goto W
}
func Fn3062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, B, ad, b, f, p, C, ae, af, e, l, ag, ah, D, q, E int32
	var g, h, F, ai, r, aj, ak, al, G, H, s, I, J, K, i, j int32
	var am, L, an, N, ao, ap, O, t, P, Q, u, v, w, aq, R, x int32
	var k, y, S, T, z, A, U, ar, V, W, X, Y, Z, c, d, as int32
	var aa, at, ab, au, av, aw, ax, ay, az, ac, n int32
	_, _ = af, ah
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o&32 == 0 {
		goto f
	}
	if o&64 != 0 {
		goto g
	}
	B = 28
h:
	b = l0 + B
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = f + base.B2i32(l3 != 0)
	if l1 != 0 {
		goto j
	}
	if 536870911 < uint32(p) {
		goto k
	}
	C = Fn2362(m, p<<2)
	a = m.M
	if C != 0 {
		e = C
		goto c
	}
k:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = Fn1132(m, ae)
	a = m.M
	return 0
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	b = ad
	goto i
g:
	B = 20
	goto h
b:
	return n
a:
	if l3 == 0 {
		n = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+f<<2))) = 0
	n = e
	goto b
d:
	if uint32(q) <= uint32(k) {
		goto a
	}
	S = q - y
	T = S & 7
	if T != 0 {
		goto l
	}
	Y = x
	Z = k
m:
	if 4294967288 < uint32(y-q) {
		goto a
	}
	c = Y
	d = Z
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	aa = 4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*int32)(unsafe.Add(a, uint32(c+aa))) = at
	ab = 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d+aa))))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = az
	ac = d + ab
	if ac != k+S {
		c = c + 32
		d = ac
		goto n
	}
	goto a
e:
	if uint32(J) <= uint32(u) {
		goto a
	}
	v = Q
	w = u
o:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	R = w + 2
	if uint32(R) < uint32(J) {
		v = v + 4
		w = R
		goto o
	}
	goto a
p:
	P = f << 2
	if P == 0 {
		goto a
	}
	base.MemoryCopy(m, e, b, P)
	goto a
q:
	I = 1
	J = b + f<<(uint(I)%32)
	K = b + f&2147483644<<(uint(I)%32)
	if uint32(b) < uint32(K) {
		goto r
	}
	Q = e
	u = b
	goto e
s:
	q = b + f
	E = b + f&-4
	if uint32(b) < uint32(E) {
		goto t
	}
	x = e
	k = b
	y = b
	goto d
u:
	l = 0
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	ah = Fn4103(m, ag, 16871477, l)
	a = m.M
	if l2 == l {
		n = l
		goto b
	}
	if l3 == 0 {
		n = l
		goto b
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	return D
c:
	switch int32(uint32(o)>>2)&7 + -1 {
	case 0:
		goto s
	case 1:
		goto q
	default:
		goto p
	}
j:
	if l2 < p {
		goto u
	}
	e = l1
	goto c
t:
	g = e
	h = b
	F = b
v:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	r = 4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	*(*int32)(unsafe.Add(a, uint32(g+r))) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	*(*int32)(unsafe.Add(a, uint32(g+12))) = al
	G = F + r
	H = g + 16
	s = h + r
	if uint32(s) < uint32(E) {
		g = H
		h = s
		F = G
		goto v
	}
	x = H
	k = s
	y = G
	goto d
r:
	i = e
	j = b
w:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	L = 4
	an = int32(*(*uint16)(unsafe.Add(a, uint32(j+2))))
	*(*int32)(unsafe.Add(a, uint32(i+L))) = an
	N = 8
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(j+L))))
	*(*int32)(unsafe.Add(a, uint32(i+N))) = ao
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(j+6))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ap
	O = i + 16
	t = j + N
	if uint32(t) < uint32(K) {
		i = O
		j = t
		goto w
	}
	Q = O
	u = t
	goto e
l:
	z = x
	A = k
	U = T
x:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	V = z + 4
	W = A + 1
	X = U + -1
	if X != 0 {
		z = V
		A = W
		U = X
		goto x
	}
	Y = V
	Z = W
	goto m
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ch, eG, b, ci, F, v, cj, ck, W, cl, aQ, X, aR, cm, cn, co int32
	var cp, cq, Y, cr, aS, cs, ct, cu, cv, cw, cx, cy, cz, cA, aT, G int32
	var f, u, cB, aU, eH, eI, cC, Z, aa, eJ, eK, cD, eL, cE, cF, cG int32
	var ab, ac, H, cH, cI, cJ, aV, q, cK, g, I, c, cL, aW, J, cM int32
	var j, w, ad, K, eM, aX, cN, L, cO, aY, cP, aZ, x, eN, cQ, a0 int32
	var a1, cR, ae, af, a2, r, eO, ag, cS, a3, a4, a5, a6, eP, eQ, a7 int32
	var cT, cU, cV, cW, ah, eR, eS, cX, a8, eT, ai, cY, cZ, c0, a9, c1 int32
	var ba, bb, c2, c3, c4, aj, eU, c5, y, c6, c7, bc, bd, ak, be, eV int32
	var eW, c8, c9, da, bf, bg, db, eX, eY, dc, dd, bh, bi, eZ, de, bj int32
	var bk, df, al, e0, dg, am, dh, di, bl, bm, dj, e1, e2, dk, dl, dm int32
	var k, an, ao, dn, do, h, N, d, dp, bn, O, dq, l, z, ap, P int32
	var e3, bo, dr, Q, ds, bp, dt, bq, A, e4, du, br, bs, dv, aq, ar int32
	var bt, s, e5, as, dw, bu, bv, bw, bx, e6, e7, by, dx, dy, dz, dA int32
	var at, e8, e9, dB, bz, fa, au, dC, dD, dE, bA, dF, bB, bC, dG, dH int32
	var dI, av, fb, dJ, B, dK, dL, bD, bE, aw, bF, fc, fd, dM, dN, dO int32
	var bG, bH, dP, fe, ff, dQ, dR, bI, bJ, fg, dS, bK, bL, dT, ax, fh int32
	var dU, ay, dV, dW, bM, bN, dX, fi, fj, dY, dZ, d0, n, az, aA, aB int32
	var bO, d1, d2, bP, aC, i, R, e, d3, bQ, S, d4, o, C, aD, T int32
	var fk, bR, d5, U, d6, bS, d7, bT, D, fl, d8, bU, bV, d9, aE, aF int32
	var bW, t, fm, aG, ea, bX, bY, bZ, b0, fn, fo, b1, eb, ec, ed, ee int32
	var aH, fp, fq, ef, b2, fr, aI, eg, eh, ei, b3, ej, b4, b5, ek, el int32
	var em, aJ, fs, en, E, eo, ep, b6, b7, aK, b8, ft, fu, eq, er, es int32
	var b9, ca, et, fv, fw, eu, ev, cb, cc, fx, ew, cd, ce, ex, aL, fy int32
	var ey, aM, ez, eA, cf, cg, eB, fz, fA, eC, eD, eE, p, aN, aO, eF int32
	var aP, V int32
	_, _, _ = eO, e5, fm
	ch = 0
	eG = m.G0
	b = eG - 96
	m.G0 = b
	ci = -2
	F = l1 - l3
	v = l3 + -1
	cj = 1
	ck = v << (uint(cj) % 32)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l2+ck))))
	cl = W & 65535
	aQ = l3 + ci
	X = l2
	aR = ch
	cm = ch
	cn = v
G:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if co == cl {
		goto H
	}
	cp = cn
I:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(X+2))))
	if cq == cl {
		goto J
	}
	Y = cp
K:
	cr = 1
	aS = int32(int64(cr<<(uint(cq)%32)) | int64(int32(int64(cr<<(uint(co)%32))|int64(cm))))
	cs = aQ + -2
	ct = X + 4
	cu = aR + 2
	if v&ci != cu {
		aQ = cs
		X = ct
		aR = cu
		cm = aS
		cn = Y
		goto G
	}
	if v&cj == 0 {
		cx = aS
		cy = Y
		goto L
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if cv == W&65535 {
		goto M
	}
	cw = Y
N:
	cx = int32(int64(int32(1)<<(uint(cv)%32)) | int64(aS))
	cy = cw
L:
	cz = 0
	if F < cz {
		cI = cz
		goto O
	}
	cA = int32(int64(cx) | int64(int32(1)<<(uint(W)%32)))
	aT = 0
	G = aT
	f = aT
	u = aT
P:
	cB = f << 1
	aU = l0 + ck + cB
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if eH == W&65535 {
		goto Q
	}
	if F <= f {
		ab = G
		ac = f
		H = u
		goto h
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(aU+2))))
	if int32(uint32(cA)>>(uint(eI)%32))&1 != 0 {
		goto R
	}
	cC = l3
S:
	ab = G
	ac = cC + f
	H = u
h:
	cH = ac + 1
	if cH <= F {
		G = ab
		f = cH
		u = H
		goto P
	}
	cI = H
O:
	if l5 != 0 {
		goto T
	}
	cJ = cI
U:
	V = cJ
d:
	m.G0 = b + 96
	return V
H:
	cp = aQ
	goto I
J:
	Y = v + (aR ^ -2)
	goto K
M:
	cw = cs
	goto N
V:
	aV = l1 - f
	q = l0 + f<<1
	if l5 == 0 {
		goto W
	}
	cK = b + 8
	Fn3234(m, l2, l3, cK)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = *(*int32)(unsafe.Add(a, uint32(b+24)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cL = I + c
	if g < cL {
		goto X
	}
	aW = cL
Y:
	J = b + 32
	cM = 1
	j = q + aV<<(uint(cM)%32)
	w = q + g<<(uint(cM)%32) + -2
	ad = *(*int32)(unsafe.Add(a, uint32(b+20)))
	K = *(*int32)(unsafe.Add(a, uint32(cK)))
	eM = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if eM == 0 {
		goto Z
	}
	if uint32(j) <= uint32(w) {
		k = -1
		goto a
	}
	aX = g - ad
	if aX < c {
		goto aa
	}
	cN = aX
ab:
	L = 1
	cO = cN - c + L
	aY = ad << (uint(L) % 32)
	cP = 2
	aZ = -1
	x = w
j:
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(J+eN&63))))
	a0 = cQ << 1
	a1 = x + a0
	if cQ != 0 {
		goto ac
	}
	cR = 5
ad:
	switch cR {
	case 0:
		x = a1
		goto j
	default:
		k = aZ
	case 5:
		goto ae
	}
a:
	ao = k
k:
	if ao == -1 {
		goto af
	}
	dn = ao + f
ag:
	V = dn
	goto d
Q:
	Z = -1
	aa = 0
ah:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0+cB+aa))))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(l2+aa))))
	if eJ == eK {
		goto ai
	}
	if l3+Z == 0 {
		goto l
	}
	cD = G - Z
	if cD <= int32(uint32(l3)>>2) {
		goto aj
	}
	if 2000 < F-f {
		goto V
	}
aj:
	if F <= f {
		goto ak
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(aU+2))))
	if int32(uint32(cA)>>(uint(eL)%32))&1 == 0 {
		cE = l3
		goto al
	}
ak:
	cE = cy
al:
	ab = cD
	ac = cE + f
	H = u
	goto h
R:
	cC = 0
	goto S
l:
	if l5 != 0 {
		V = f
		goto d
	}
	cG = u + 1
	if cG != l4 {
		goto am
	}
	V = l4
	goto d
ai:
	cF = Z + -1
	if l3+cF != 0 {
		Z = cF
		aa = aa + 2
		goto ah
	}
	goto l
am:
	ab = G
	ac = f + v
	H = cG
	goto h
T:
	cJ = -1
	goto U
W:
	do = b + 8
	Fn3234(m, l2, l3, do)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	N = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dp = N + d
	if h < dp {
		goto an
	}
	bn = dp
ao:
	O = b + 32
	dq = 1
	l = q + aV<<(uint(dq)%32)
	z = q + h<<(uint(dq)%32) + -2
	ap = *(*int32)(unsafe.Add(a, uint32(b+20)))
	P = *(*int32)(unsafe.Add(a, uint32(do)))
	e3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e3 == 0 {
		goto ap
	}
	if uint32(l) <= uint32(z) {
		n = -1
		goto b
	}
	bo = h - ap
	if bo < d {
		goto aq
	}
	dr = bo
ar:
	Q = 1
	ds = dr - d + Q
	bp = ap << (uint(Q) % 32)
	dt = 2
	bq = -1
	A = z
m:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(O+e4&63))))
	br = du << 1
	bs = A + br
	if du != 0 {
		goto as
	}
	dv = 5
at:
	switch dv {
	case 0:
		A = bs
		goto m
	default:
		n = bq
	case 5:
		goto au
	}
b:
	aA = n
n:
	if aA != -1 {
		goto av
	}
	aP = 0
i:
	V = aP + u
	goto d
X:
	aW = g
	goto Y
e:
	ao = (an - q) >> 1
	goto k
Z:
	c1 = -1
	if uint32(j) <= uint32(w) {
		k = c1
		goto a
	}
	if ad < I {
		goto aw
	}
	ba = ad
ax:
	bb = 0 - g
	if g <= c {
		goto ay
	}
	c2 = 1
	c3 = c << (uint(c2) % 32)
	c4 = -1
	aj = w
o:
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(J+eU&63))))
	y = aj + c5<<1
	if c5 != 0 {
		goto az
	}
	c6 = 17
aA:
	switch c6 {
	case 0:
		aj = y
		goto o
	default:
		k = c4
		goto a
	case 17:
		goto aB
	}
aa:
	cN = c
	goto ab
ae:
	ae = a1
	af = x + (cP - g<<(uint(L)%32)) + a0
	a2 = x + (cP - c<<(uint(L)%32)) + a0
	r = 0
aC:
	eO = base.B2i32(r < c)
	if r < c {
		goto aD
	}
	ag = r
aE:
	if g <= ag {
		goto p
	}
	cS = ag << 1
	a3 = af
	a4 = K
	a5 = ag
	a6 = a2
aF:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(a4+cS))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(a3+cS))))
	if eP != eQ {
		goto aG
	}
	a7 = 2
	cT = a5 + 1
	if g == cT {
		goto p
	}
	a3 = a3 + a7
	a4 = a4 + a7
	a5 = cT
	a6 = a6 + a7
	goto aF
ac:
	cR = base.B2i32(uint32(j) <= uint32(a1))
	goto ad
q:
	if uint32(a9) < uint32(j) {
		x = a9
		goto j
	}
	k = aZ
	goto a
aH:
	ao = (ae + (0-g)<<(uint(L)%32) + 2 - q) >> 1
	goto k
p:
	if c <= r {
		goto r
	}
	cW = c - r
	ah = r << 1
aI:
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(K+ah))))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(af+ah))))
	if eR != eS {
		goto aJ
	}
	cX = cW + -1
	if cX == 0 {
		goto r
	}
	cW = cX
	ah = ah + 2
	goto aI
aD:
	ag = c
	goto aE
aG:
	if r < c {
		goto aK
	}
	cU = r
aL:
	if a5 < aW {
		goto aM
	}
	cV = a6 + cU<<1
aN:
	a9 = cV
	goto q
aK:
	cU = c
	goto aL
aM:
	cV = ae + I<<1
	goto aN
r:
	goto aH
aJ:
	a8 = ae + aY
	if uint32(j) <= uint32(a8) {
		k = aZ
		goto a
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J+eT&63))))
	if ai < cO {
		goto aO
	}
	cY = ai
aP:
	if ai != 0 {
		goto aQ
	}
	cZ = 0
aR:
	c0 = a8 + cZ<<1
	if ai == 0 {
		ae = c0
		af = af + aY
		a2 = a2 + aY
		r = aX
		goto aC
	}
	a9 = c0
	goto q
aO:
	cY = cO
	goto aP
aQ:
	cZ = cY
	goto aR
aw:
	ba = I
	goto ax
ay:
	if 0 < c {
		goto aS
	}
	bi = w
aT:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(J+eZ&63))))
	bj = bi + de<<1
	if de != 0 {
		goto aU
	}
	bk = 17
aV:
	if bk == 0 {
		bi = bj
		goto aT
	}
	if bk != 17 {
		k = c1
		goto a
	}
	an = bj + bb<<1 + 2
	goto e
aB:
	c7 = 2
	bc = y + bb<<1 + c7
	bd = K + c3
	ak = y + c7
	be = c
aW:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(ak+(c3-g<<(uint(c2)%32))))))
	if eV == eW {
		goto aX
	}
	if be < aW {
		goto aY
	}
	c8 = ak
aZ:
	bh = c8
a0:
	if uint32(bh) < uint32(j) {
		aj = bh
		goto o
	}
	k = c4
	goto a
az:
	c6 = base.B2i32(uint32(j) <= uint32(y))
	goto aA
a1:
	if c < 1 {
		an = bc
		goto e
	}
	bf = bc
	bg = K
	db = c
a2:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if eX != eY {
		goto a3
	}
	dc = 2
	dd = db + -1
	if dd == 0 {
		an = bc
		goto e
	}
	bf = bf + dc
	bg = bg + dc
	db = dd
	goto a2
aX:
	c9 = 2
	da = be + 1
	if g != da {
		bd = bd + c9
		ak = ak + c9
		be = da
		goto aW
	}
	goto a1
aY:
	c8 = y + I<<1
	goto aZ
a3:
	bh = y + ba<<1
	goto a0
aS:
	df = -1
	al = w
s:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(J+e0&63))))
	am = al + dg<<1
	if dg != 0 {
		goto a4
	}
	dh = 17
a5:
	switch dh {
	case 0:
		al = am
		goto s
	default:
		k = df
		goto a
	case 17:
		goto a6
	}
aU:
	bk = base.B2i32(uint32(j) <= uint32(bj))
	goto aV
a7:
	k = df
	goto a
a6:
	di = am + bb<<1 + 2
	bl = di
	bm = K
	dj = c
a8:
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if e1 != e2 {
		goto a9
	}
	dk = 2
	dl = dj + -1
	if dl == 0 {
		an = di
		goto e
	}
	bl = bl + dk
	bm = bm + dk
	dj = dl
	goto a8
a4:
	dh = base.B2i32(uint32(j) <= uint32(am))
	goto a5
a9:
	dm = am + ba<<1
	if uint32(dm) < uint32(j) {
		al = dm
		goto s
	}
	goto a7
af:
	dn = -1
	goto ag
av:
	aB = l4 - u
	if aB == 1 {
		aP = aB
		goto i
	}
	bO = 1
	d1 = aA
	d2 = 0
ba:
	bP = d1 + l3 + d2
	aC = q + bP<<1
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	R = *(*int32)(unsafe.Add(a, uint32(b+24)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	d3 = R + e
	if i < d3 {
		goto bb
	}
	bQ = d3
bc:
	S = b + 32
	d4 = 1
	o = aC + (aV-bP)<<(uint(d4)%32)
	C = aC + i<<(uint(d4)%32) + -2
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	T = *(*int32)(unsafe.Add(a, uint32(b+8)))
	fk = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if fk == 0 {
		goto bd
	}
	if uint32(o) <= uint32(C) {
		p = -1
		goto c
	}
	bR = i - aD
	if bR < e {
		goto be
	}
	d5 = bR
bf:
	U = 1
	d6 = d5 - e + U
	bS = aD << (uint(U) % 32)
	d7 = 2
	bT = -1
	D = C
t:
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(S+fl&63))))
	bU = d8 << 1
	bV = D + bU
	if d8 != 0 {
		goto bg
	}
	d9 = 5
bh:
	switch d9 {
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
	eF = bO + 1
	if aB == eF {
		aP = aB
		goto i
	}
	bO = eF
	d1 = aO
	d2 = bP
	goto ba
an:
	bn = h
	goto ao
f:
	aA = (az - q) >> 1
	goto n
ap:
	dF = -1
	if uint32(l) <= uint32(z) {
		n = dF
		goto b
	}
	if ap < N {
		goto bk
	}
	bB = ap
bl:
	bC = 0 - h
	if h <= d {
		goto bm
	}
	dG = 1
	dH = d << (uint(dG) % 32)
	dI = -1
	av = z
v:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(O+fb&63))))
	B = av + dJ<<1
	if dJ != 0 {
		goto bn
	}
	dK = 17
bo:
	switch dK {
	case 0:
		av = B
		goto v
	default:
		n = dI
		goto b
	case 17:
		goto bp
	}
aq:
	dr = d
	goto ar
au:
	aq = bs
	ar = A + (dt - h<<(uint(Q)%32)) + br
	bt = A + (dt - d<<(uint(Q)%32)) + br
	s = 0
bq:
	e5 = base.B2i32(s < d)
	if s < d {
		goto br
	}
	as = s
bs:
	if h <= as {
		goto w
	}
	dw = as << 1
	bu = ar
	bv = P
	bw = as
	bx = bt
bt:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(bv+dw))))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(bu+dw))))
	if e6 != e7 {
		goto bu
	}
	by = 2
	dx = bw + 1
	if h == dx {
		goto w
	}
	bu = bu + by
	bv = bv + by
	bw = dx
	bx = bx + by
	goto bt
as:
	dv = base.B2i32(uint32(l) <= uint32(bs))
	goto at
x:
	if uint32(bA) < uint32(l) {
		A = bA
		goto m
	}
	n = bq
	goto b
bv:
	aA = (aq + (0-h)<<(uint(Q)%32) + 2 - q) >> 1
	goto n
w:
	if d <= s {
		goto y
	}
	dA = d - s
	at = s << 1
bw:
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(P+at))))
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(ar+at))))
	if e8 != e9 {
		goto bx
	}
	dB = dA + -1
	if dB == 0 {
		goto y
	}
	dA = dB
	at = at + 2
	goto bw
br:
	as = d
	goto bs
bu:
	if s < d {
		goto by
	}
	dy = s
bz:
	if bw < bn {
		goto bA
	}
	dz = bx + dy<<1
bB:
	bA = dz
	goto x
by:
	dy = d
	goto bz
bA:
	dz = aq + N<<1
	goto bB
y:
	goto bv
bx:
	bz = aq + bp
	if uint32(l) <= uint32(bz) {
		n = bq
		goto b
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(O+fa&63))))
	if au < ds {
		goto bC
	}
	dC = au
bD:
	if au != 0 {
		goto bE
	}
	dD = 0
bF:
	dE = bz + dD<<1
	if au == 0 {
		aq = dE
		ar = ar + bp
		bt = bt + bp
		s = bo
		goto bq
	}
	bA = dE
	goto x
bC:
	dC = ds
	goto bD
bE:
	dD = dC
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
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(O+fg&63))))
	bK = bJ + dS<<1
	if dS != 0 {
		goto bI
	}
	bL = 17
bJ:
	if bL == 0 {
		bJ = bK
		goto bH
	}
	if bL != 17 {
		n = dF
		goto b
	}
	az = bK + bC<<1 + 2
	goto f
bp:
	dL = 2
	bD = B + bC<<1 + dL
	bE = P + dH
	aw = B + dL
	bF = d
bK:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(aw+(dH-h<<(uint(dG)%32))))))
	if fc == fd {
		goto bL
	}
	if bF < bn {
		goto bM
	}
	dM = aw
bN:
	bI = dM
bO:
	if uint32(bI) < uint32(l) {
		av = bI
		goto v
	}
	n = dI
	goto b
bn:
	dK = base.B2i32(uint32(l) <= uint32(B))
	goto bo
bP:
	if d < 1 {
		az = bD
		goto f
	}
	bG = bD
	bH = P
	dP = d
bQ:
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	if fe != ff {
		goto bR
	}
	dQ = 2
	dR = dP + -1
	if dR == 0 {
		az = bD
		goto f
	}
	bG = bG + dQ
	bH = bH + dQ
	dP = dR
	goto bQ
bL:
	dN = 2
	dO = bF + 1
	if h != dO {
		bE = bE + dN
		aw = aw + dN
		bF = dO
		goto bK
	}
	goto bP
bM:
	dM = B + N<<1
	goto bN
bR:
	bI = B + bB<<1
	goto bO
bG:
	dT = -1
	ax = z
z:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(O+fh&63))))
	ay = ax + dU<<1
	if dU != 0 {
		goto bS
	}
	dV = 17
bT:
	switch dV {
	case 0:
		ax = ay
		goto z
	default:
		n = dT
		goto b
	case 17:
		goto bU
	}
bI:
	bL = base.B2i32(uint32(l) <= uint32(bK))
	goto bJ
bV:
	n = dT
	goto b
bU:
	dW = ay + bC<<1 + 2
	bM = dW
	bN = P
	dX = d
bW:
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if fi != fj {
		goto bX
	}
	dY = 2
	dZ = dX + -1
	if dZ == 0 {
		az = dW
		goto f
	}
	bM = bM + dY
	bN = bN + dY
	dX = dZ
	goto bW
bS:
	dV = base.B2i32(uint32(l) <= uint32(ay))
	goto bT
bX:
	d0 = ay + bB<<1
	if uint32(d0) < uint32(l) {
		ax = d0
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
	aO = (aN - aC) >> 1
	goto u
bd:
	ej = -1
	if uint32(o) <= uint32(C) {
		p = ej
		goto c
	}
	if aD < R {
		goto bY
	}
	b4 = aD
bZ:
	b5 = 0 - i
	if i <= e {
		goto b0
	}
	ek = 1
	el = e << (uint(ek) % 32)
	em = -1
	aJ = C
A:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(S+fs&63))))
	E = aJ + en<<1
	if en != 0 {
		goto b1
	}
	eo = 17
b2:
	switch eo {
	case 0:
		aJ = E
		goto A
	default:
		p = em
		goto c
	case 17:
		goto b3
	}
be:
	d5 = e
	goto bf
bi:
	aE = bV
	aF = D + (d7 - i<<(uint(U)%32)) + bU
	bW = D + (d7 - e<<(uint(U)%32)) + bU
	t = 0
b4:
	fm = base.B2i32(t < e)
	if t < e {
		goto b5
	}
	aG = t
b6:
	if i <= aG {
		goto B
	}
	ea = aG << 1
	bX = aF
	bY = T
	bZ = aG
	b0 = bW
b7:
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(bY+ea))))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(bX+ea))))
	if fn != fo {
		goto b8
	}
	b1 = 2
	eb = bZ + 1
	if i == eb {
		goto B
	}
	bX = bX + b1
	bY = bY + b1
	bZ = eb
	b0 = b0 + b1
	goto b7
bg:
	d9 = base.B2i32(uint32(o) <= uint32(bV))
	goto bh
C:
	if uint32(b3) < uint32(o) {
		D = b3
		goto t
	}
	p = bT
	goto c
b9:
	aO = (aE + (0-i)<<(uint(U)%32) + 2 - aC) >> 1
	goto u
B:
	if e <= t {
		goto D
	}
	ee = e - t
	aH = t << 1
ca:
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(T+aH))))
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aH))))
	if fp != fq {
		goto cb
	}
	ef = ee + -1
	if ef == 0 {
		goto D
	}
	ee = ef
	aH = aH + 2
	goto ca
b5:
	aG = e
	goto b6
b8:
	if t < e {
		goto cc
	}
	ec = t
cd:
	if bZ < bQ {
		goto ce
	}
	ed = b0 + ec<<1
cf:
	b3 = ed
	goto C
cc:
	ec = e
	goto cd
ce:
	ed = aE + R<<1
	goto cf
D:
	goto b9
cb:
	b2 = aE + bS
	if uint32(o) <= uint32(b2) {
		p = bT
		goto c
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(S+fr&63))))
	if aI < d6 {
		goto cg
	}
	eg = aI
ch:
	if aI != 0 {
		goto ci
	}
	eh = 0
cj:
	ei = b2 + eh<<1
	if aI == 0 {
		aE = ei
		aF = aF + bS
		bW = bW + bS
		t = bR
		goto b4
	}
	b3 = ei
	goto C
cg:
	eg = d6
	goto ch
ci:
	eh = eg
	goto cj
bY:
	b4 = R
	goto bZ
b0:
	if 0 < e {
		goto ck
	}
	cc = C
cl:
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(S+fx&63))))
	cd = cc + ew<<1
	if ew != 0 {
		goto cm
	}
	ce = 17
cn:
	if ce == 0 {
		cc = cd
		goto cl
	}
	if ce != 17 {
		p = ej
		goto c
	}
	aN = cd + b5<<1 + 2
	goto g
b3:
	ep = 2
	b6 = E + b5<<1 + ep
	b7 = T + el
	aK = E + ep
	b8 = e
co:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(aK+(el-i<<(uint(ek)%32))))))
	if ft == fu {
		goto cp
	}
	if b8 < bQ {
		goto cq
	}
	eq = aK
cr:
	cb = eq
cs:
	if uint32(cb) < uint32(o) {
		aJ = cb
		goto A
	}
	p = em
	goto c
b1:
	eo = base.B2i32(uint32(o) <= uint32(E))
	goto b2
ct:
	if e < 1 {
		aN = b6
		goto g
	}
	b9 = b6
	ca = T
	et = e
cu:
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if fv != fw {
		goto cv
	}
	eu = 2
	ev = et + -1
	if ev == 0 {
		aN = b6
		goto g
	}
	b9 = b9 + eu
	ca = ca + eu
	et = ev
	goto cu
cp:
	er = 2
	es = b8 + 1
	if i != es {
		b7 = b7 + er
		aK = aK + er
		b8 = es
		goto co
	}
	goto ct
cq:
	eq = E + R<<1
	goto cr
cv:
	cb = E + b4<<1
	goto cs
ck:
	ex = -1
	aL = C
E:
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(S+fy&63))))
	aM = aL + ey<<1
	if ey != 0 {
		goto cw
	}
	ez = 17
cx:
	switch ez {
	case 0:
		aL = aM
		goto E
	default:
		p = ex
		goto c
	case 17:
		goto cy
	}
cm:
	ce = base.B2i32(uint32(o) <= uint32(cd))
	goto cn
F:
	p = ex
	goto c
cy:
	eA = aM + b5<<1 + 2
	cf = eA
	cg = T
	eB = e
cz:
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	fA = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	if fz != fA {
		goto cA
	}
	eC = 2
	eD = eB + -1
	if eD == 0 {
		aN = eA
		goto g
	}
	cf = cf + eC
	cg = cg + eC
	eB = eD
	goto cz
cw:
	ez = base.B2i32(uint32(o) <= uint32(aM))
	goto cx
cA:
	eE = aM + b4<<1
	if uint32(eE) < uint32(o) {
		aL = eE
		goto E
	}
	goto F
	goto F
}
func Fn3561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, aP, b, q, U, aQ, aR, r, aS, aT, V, aU, l, aV, aW, W int32
	var F, G, X, Y, Z, aa, s, t, aX, aY, ab, j, ac, ad, ae, af int32
	var H, ag, aZ, ah, a0, c, ai, u, I, a1, i, J, K, a2, k, L int32
	var a3, a4, a5, aj, ak, n, a6, al, am, a7, an, a8, ao, ap, a9, aq int32
	var ar, as, ba, p, at, au, av, v, w, N, aw, ax, bb, ay, bc, bd int32
	var az, be, aA, O, bf, bg, P, Q, aB, aC, aD, bh, bi, bj, bk, bl int32
	var R, bm, bn, aE, aF, S, bo, f, x, bp, bq, br, y, bs, bt, aG int32
	var aH, aI, T, bu, g, z, bv, bw, bx, A, B, aJ, by, h, C, bz int32
	var bA, bB, D, d, e, E, aK, aL, aM, aN, o int32
	_ = a9
	aO = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	U = q + 41388
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))))
	if aQ == 4 {
		goto p
	}
	aR = Fn4604(m, U, 1588, U)
	a = m.M
	if aR < 0 {
		o = aO
		goto b
	}
p:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	aT = Fn2158(m, l0, aS, b+60)
	a = m.M
	if aT < r {
		o = r
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		goto q
	}
	l = 0
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[51])))
	aW = Fn2158(m, V, aV, b+56)
	a = m.M
	if l <= aW {
		goto r
	}
	d = 0
	e = l
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto c
	}
	Fn2144(m, E)
	a = m.M
c:
	if e == 0 {
		o = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		o = d
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		o = d
		goto b
	}
	Fn2144(m, e)
	a = m.M
	o = d
b:
	m.G0 = b + 64
	return o
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	B = 0
	aJ = 17040156
	by = m.G0
	h = by - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ
	C = Fn4648(m, aJ, B)
	a = m.M
	if C < B {
		D = B
		goto d
	}
	if C != 0 {
		goto s
	}
	D = 20198636
d:
	m.G0 = h + 16
	d = D
	e = B
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto t
	}
	F = Fn565(m, W)
	a = m.M
	if F != -1 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if X <= 1073741823 {
		goto v
	}
	d = 0
	e = l
	goto a
t:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	aG = 16985819
	aH = 16
	aI = b + aH
	T = 0
	bu = m.G0
	g = bu - aH
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	z = Fn4648(m, aG, T)
	a = m.M
	if z < T {
		A = T
		goto e
	}
	if z != 0 {
		goto w
	}
	A = 20198636
e:
	m.G0 = g + 16
	d = A
	e = l
	goto a
u:
	Z = 0
	aa = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	if t == aa {
		goto x
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52]))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53]))) = aY + -1
	Fn2197(m, t)
	a = m.M
	j = t
y:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = 0
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	H = j + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = H
	ag = j + -4
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | aZ&3
	*(*int32)(unsafe.Add(a, uint32(j+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(j+8))) = Z
	ah = ac + 3824
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = H
	c = j
z:
	if c != 0 {
		goto A
	}
	ai = 0
	d = ai
	e = ai
	goto a
v:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	if Y != 0 {
		d = 0
		e = l
		goto a
	}
	Fn2144(m, G)
	a = m.M
	d = 0
	e = l
	goto a
A:
	if F < 1 {
		goto j
	}
	u = 0
	I = u
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = Fn506(m, a1, I)
	a = m.M
	if i == 0 {
		d = u
		e = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = b + 52
	a2 = m.G0
	k = a2 - 16
	m.G0 = k
	L = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if L == 20193232 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if a3&536870912 != 0 {
		goto f
	}
	a4 = Fn2627(m, L, 20193232)
	a = m.M
	if a4 != 0 {
		goto f
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	N = -1
k:
	m.G0 = k + 16
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto l
	}
	Fn2144(m, i)
	a = m.M
l:
	if N < 0 {
		d = u
		e = c
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bb == 0 {
		goto j
	}
	ay = 20198636
	bc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+84)))
	if bd&33554432 == 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < az {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = az + 1
D:
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aA = c + 8
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if be <= O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = O + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(bf+O<<2))) = ay
	P = 0
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	if aC != 0 {
		goto n
	}
	Fn2144(m, Q)
	a = m.M
n:
	if P < 0 {
		d = u
		e = c
		goto a
	}
	aD = I + 1
	if F != aD {
		I = aD
		goto B
	}
j:
	if c == 0 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+87))))
	if bi&2 != 0 {
		goto G
	}
F:
	Fn4147(m, 16960581, 3284)
	a = m.M
	R = 0
H:
	if R != 0 {
		goto I
	}
	d = 0
	e = c
	goto a
J:
	c = aa
	goto z
x:
	ab = Fn4220(m, 20187664)
	a = m.M
	if ab == 0 {
		goto J
	}
	j = ab
	goto y
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 20225472 {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aj != -1 {
		as = aj
		goto o
	}
K:
	ak = Fn2165(m, i)
	a = m.M
	if ak != -1 {
		as = ak
		goto o
	}
	n = Fn4125(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	if a6 == al {
		goto L
	}
	Fn4105(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	N = -1
	goto k
o:
	ba = Fn1781(m, J, i, as, k+12)
	a = m.M
	if ba != -3 {
		goto M
	}
	v = 0
	w = -1
h:
	*(*int32)(unsafe.Add(a, uint32(K))) = v
	N = w
	goto k
L:
	am = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if am != 20193232 {
		goto N
	}
	ao = 17036955
	ap = al
O:
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	a9 = Fn4103(m, ap, ao, k)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
	goto g
N:
	a7 = Fn2627(m, am, 20193232)
	a = m.M
	if a7 != 0 {
		goto P
	}
	an = 17036996
Q:
	a8 = *(*int32)(unsafe.Add(a, _consts[15]))
	ao = an
	ap = a8
	goto O
P:
	an = 17036955
	goto Q
M:
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if p == 0 {
		at = 0
		v = at
		w = at
		goto h
	}
	au = 1
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		v = p
		w = au
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	v = p
	w = au
	goto h
C:
	Fn4147(m, 16960581, 569)
	a = m.M
	P = -1
	goto m
E:
	bg = Fn1566(m, c, ay)
	a = m.M
	P = bg
	goto m
I:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	aE = 16985566
	aF = b + 32
	S = 0
	bo = m.G0
	f = bo - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	x = Fn4648(m, aE, S)
	a = m.M
	if x < S {
		y = S
		goto i
	}
	if x != 0 {
		goto R
	}
	y = 20198636
i:
	m.G0 = f + 16
	d = y
	e = c
	goto a
G:
	bj = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bl = Fn2575(m, bj, bk)
	a = m.M
	R = bl
	goto H
R:
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bp
	if x == 1 {
		bq = Fn4649(m, f+8, f+4)
		a = m.M
		y = bq
		goto i
	}
	br = Fn4650(m, f+8, f+4, 0, x)
	a = m.M
	y = br
	goto i
w:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bv
	if z == 1 {
		bw = Fn4649(m, g+8, g+4)
		a = m.M
		A = bw
		goto e
	}
	bx = Fn4650(m, g+8, g+4, 0, z)
	a = m.M
	A = bx
	goto e
s:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bz
	if C == 1 {
		bA = Fn4649(m, h+8, h+4)
		a = m.M
		D = bA
		goto d
	}
	bB = Fn4650(m, h+8, h+4, 0, C)
	a = m.M
	D = bB
	goto d
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var aa, f, x, y, ab, ac, z, g, A, B, C, i, D, j, k, ad int32
	var l, r, ae, E, af, F, ag, s, G, n, H, ah, I, o, J, t int32
	var u, ai, K, b, L, aj, v, N, ak, c, h, al, O, P, am, Q int32
	var d, an, w, R, S, T, ao, ap, aq, ar, e, as, U, V, p, q int32
	var W, at, X, Y, au, Z int32
	_, _ = ac, ap
	aa = m.G0
	f = aa - 48
	m.G0 = f
	if l2 < 11 {
		goto g
	}
	x = Fn2362(m, l2<<2+4)
	a = m.M
	if x == 0 {
		goto h
	}
	y = x + 4
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	g = y
i:
	A = 3
	B = l2 & A
	if uint32(l2+-1) < uint32(A) {
		G = 0
		goto j
	}
	C = 0
	i = C
	D = C
k:
	j = g + i
	k = l1 + i
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	l = -2
	*(*int32)(unsafe.Add(a, uint32(j))) = ad & l
	r = 4
	ae = *(*int32)(unsafe.Add(a, uint32(k+r)))
	*(*int32)(unsafe.Add(a, uint32(j+r))) = ae & l
	E = 8
	af = *(*int32)(unsafe.Add(a, uint32(k+E)))
	*(*int32)(unsafe.Add(a, uint32(j+E))) = af & l
	F = 12
	ag = *(*int32)(unsafe.Add(a, uint32(k+F)))
	*(*int32)(unsafe.Add(a, uint32(j+F))) = ag & l
	s = D + r
	if l2&-4 != s {
		i = i + 16
		D = s
		goto k
	}
	if B == 0 {
		o = g
		goto c
	}
	G = s
j:
	n = G << 2
	H = B
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	*(*int32)(unsafe.Add(a, uint32(g+n))) = ah & -2
	I = H + -1
	if I != 0 {
		n = n + 4
		H = I
		goto l
	}
	o = g
c:
	J = -2
	t = l0 & J
	u = l3 & J
	if u == 0 {
		K = l2
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u+8)))
	K = l2 - ai
m:
	b = Fn859(m, t, o, K|-2147483648, u)
	a = m.M
	L = o + -4
	if L == f {
		goto n
	}
	Fn2365(m, L)
	a = m.M
n:
	if l4 != 0 {
		goto o
	}
	e = b
a:
	if l3&1 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = as + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = U
	if U != 0 {
		goto d
	}
	Fn2144(m, l3)
	a = m.M
d:
	if l2+-1 < 0 {
		goto p
	}
	V = l2
	p = l2<<2 + l1 + -4
q:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	W = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if q&W != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	X = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto e
	}
	Fn2144(m, q)
	a = m.M
e:
	Y = V + -1
	if 0 < Y {
		V = Y
		p = p + -4
		goto q
	}
p:
	if l0&1 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = au + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	if Z != 0 {
		goto f
	}
	Fn2144(m, l0)
	a = m.M
f:
	m.G0 = f + 48
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	z = f | 4
	if l2 < 1 {
		o = z
		goto c
	}
	g = z
	goto i
h:
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = Fn1132(m, ab)
	a = m.M
	e = 0
	goto a
o:
	if l2 != 0 {
		goto r
	}
	v = 20236960
s:
	if b != 0 {
		goto t
	}
	N = 0
	ak = m.G0
	c = ak - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	h = Fn4110(m, l7)
	a = m.M
	al = Fn4500(m, l6, l7, 17, l5, l6, 4, c)
	a = m.M
	if al == N {
		goto u
	}
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
b:
	m.G0 = c + 32
	e = 0
	goto a
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = aj & -2
	goto s
t:
	am = m.G0
	Q = 32
	d = am - Q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	an = Fn4500(m, l6, l7, 16, l5, l6, 4, d)
	a = m.M
	m.G0 = d + Q
	if an <= -1 {
		goto v
	}
	e = b
	goto a
u:
	Fn4100(m, l7, h)
	a = m.M
	goto b
v:
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		e = w
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		e = w
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[54]))
	if T == 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, _consts[55]))
	ap = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, ao)
	a = m.M
w:
	aq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+24)))
	m.T0[ar].(func(*base.Module, int32))(m, b)
	a = m.M
	e = w
	goto a
}
func Fn3781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, f, j, aE, H, o, p, I, J, K, q, L, aF, N, r, s int32
	var t, u, aG, e, v, aH, aI, aJ, O, P, g, aK, Q, R, aL, S int32
	var aM, T, U, aN, V, W, X, aO, i, Y, Z, aa, k, l, w, ab int32
	var ac, ad, aP, ae, aQ, aR, n, af, ag, aS, aT, ah, ai, h, aj, aU int32
	var aV, ak, aW, al, aX, am, an, b, ao, aY, aZ, a0, x, a1, a2, a3 int32
	var ap, aq, a4, y, a5, z, ar, A, B, as, at, au, C, av, a6, aw int32
	var D, E, a7, ax, F, ay, az, a8, a9, ba, bb, d, G, aA, aB, aC int32
	var bc, bd, be, bf, c int32
	_, _, _ = aN, a9, bd
	aD = m.G0
	f = aD - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20193232 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if aE&536870912 != 0 {
		goto i
	}
	H = 20193232
	o = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if o != 0 {
		goto s
	}
	p = j
t:
	if p != H {
		goto u
	}
	s = 1
j:
	if s == 0 {
		goto v
	}
i:
	t = 20277264
	u = f + 12
	aG = m.G0
	e = aG - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if v == 20193232 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aH&536870912 != 0 {
		goto b
	}
	aI = Fn2627(m, v, 20193232)
	a = m.M
	if aI != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
k:
	m.G0 = e + 16
	if 0 <= w {
		goto l
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if ag == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if aS != 0 {
		c = -1
		goto a
	}
w:
	aT = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+56)))
	if ai == aT {
		goto x
	}
	h = ai
y:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(h+38))))
	if 2 < aj {
		goto z
	}
	if aj == 1 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = aV & -2
	aW = *(*int32)(unsafe.Add(a, uint32(ak+120)))
	if uint32(ak+aW<<1+128) <= uint32(aU) {
		goto n
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if al != 0 {
		h = al
		goto y
	}
x:
	aX = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	am = aX + 3844
A:
	an = -1
	b = *(*int32)(unsafe.Add(a, uint32(am)))
	if b == 0 {
		c = an
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ao {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 1
B:
	aY = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY+87))))
	if aZ&32 == 0 {
		goto C
	}
	a0 = 20277264
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if a1&32 != 0 {
		goto D
	}
	if x == 20193232 {
		goto E
	}
	a2 = Fn2627(m, x, 20193232)
	a = m.M
	if a2 == 0 {
		goto F
	}
E:
	a3 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, a3, 16792923)
	a = m.M
	y = -1
o:
	if y < 0 {
		goto c
	}
	d = b
p:
	if l2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	c = 0
a:
	m.G0 = f + 16
	return c
l:
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if af != 0 {
		d = af
		goto p
	}
	goto m
v:
	ab = 20277264
	ac = f + 12
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ad == 20190240 {
		goto H
	}
	if ad != 20193232 {
		goto I
	}
H:
	aP = Fn1799(m, l1, ab, ac)
	a = m.M
	n = aP
d:
	if n <= -1 {
		goto m
	}
	goto l
e:
	s = r
	goto j
s:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if K < 1 {
		r = J
		goto e
	}
	q = o + 16
	L = K
J:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if aF == H {
		goto K
	}
	N = L + -1
	if N == 0 {
		r = J
		goto e
	}
	q = q + 4
	L = N
	goto J
L:
	r = 0
	goto e
u:
	I = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if I != 0 {
		p = I
		goto t
	}
	goto L
K:
	s = 1
	goto j
b:
	aJ = *(*int32)(unsafe.Add(a, _consts[56]))
	if aJ != 20225472 {
		goto M
	}
	O = *(*int32)(unsafe.Add(a, _consts[57]))
	if O != -1 {
		X = O
		goto q
	}
M:
	P = Fn2165(m, t)
	a = m.M
	if P != -1 {
		X = P
		goto q
	}
	g = Fn4125(m)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	if aK == Q {
		goto N
	}
	Fn4105(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	w = -1
	goto k
q:
	aO = Fn1781(m, l1, t, X, e+12)
	a = m.M
	if aO != -3 {
		goto O
	}
	k = 0
	l = -1
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	w = l
	goto k
N:
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if R != 20193232 {
		goto P
	}
	T = 17036955
	U = Q
Q:
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	aN = Fn4103(m, U, T, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
	goto f
P:
	aL = Fn2627(m, R, 20193232)
	a = m.M
	if aL != 0 {
		goto R
	}
	S = 17036996
S:
	aM = *(*int32)(unsafe.Add(a, _consts[15]))
	T = S
	U = aM
	goto Q
R:
	S = 17036955
	goto S
O:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		Y = 0
		k = Y
		l = Y
		goto g
	}
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		k = i
		l = Z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	k = i
	l = Z
	goto g
I:
	ae = Fn504(m, l1, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	if ae != 0 {
		n = 1
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[14]))
	aR = Fn4122(m, aQ)
	a = m.M
	if aR == 0 {
		n = -1
		goto d
	}
	Fn4127(m)
	a = m.M
	n = 0
	goto d
n:
	am = h + 16
	goto A
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ax {
		c = an
		goto a
	}
	F = -1
	ay = ax + F
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	if ay != 0 {
		c = F
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[54]))
	if az == 0 {
		goto T
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[55]))
	a9 = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, a8)
	a = m.M
T:
	ba = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+24)))
	m.T0[bb].(func(*base.Module, int32))(m, b)
	a = m.M
	c = F
	goto a
C:
	a5 = Fn510(m, l1, 20277264, b)
	a = m.M
	if -1 < a5 {
		d = b
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 20193232 {
		goto U
	}
	ar = 20193232
	A = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if A != 0 {
		goto V
	}
	B = z
W:
	if B != ar {
		goto X
	}
	E = 1
r:
	if E == 0 {
		goto c
	}
U:
	a7 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, a7, 16837506)
	a = m.M
	goto c
D:
	ap = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 1
Z:
	a4 = Fn1792(m, l1, a0, b)
	a = m.M
	y = a4
	goto o
F:
	Fn4147(m, 16960634, 2799)
	a = m.M
	y = -1
	goto o
h:
	E = D
	goto r
V:
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if au < 1 {
		D = at
		goto h
	}
	C = A + 16
	av = au
aa:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a6 == ar {
		goto ab
	}
	aw = av + -1
	if aw == 0 {
		D = at
		goto h
	}
	C = C + 4
	av = aw
	goto aa
ac:
	D = 0
	goto h
X:
	as = *(*int32)(unsafe.Add(a, uint32(B+128)))
	if as != 0 {
		B = as
		goto W
	}
	goto ac
ab:
	E = 1
	goto r
G:
	G = 0
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		c = G
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		c = G
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[54]))
	if aC == 0 {
		goto ad
	}
	bc = *(*int32)(unsafe.Add(a, _consts[55]))
	bd = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, d, 1, bc)
	a = m.M
ad:
	be = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+24)))
	m.T0[bf].(func(*base.Module, int32))(m, d)
	a = m.M
	c = G
	goto a
}
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, N, aw, O, ax, ay, P, az, bC, q, bD, c, t, bE, bF int32
	var aA, bG, bH, aB, aC, aD, Q, bI, r, bJ, bK, bL, bM, bN, bO, bP int32
	var aE, bQ, bR, bS, bT, aF, R, aG, e, bU, S, u, aH, bV, aI, f int32
	var aJ, T, bW, bX, aK, bY, aL, aM, v, U, aN, bZ, b0, V, b1, w int32
	var aO, b2, aP, g, aQ, W, b3, b4, aR, b5, aS, aT, x, X, p, b6 int32
	var s, b7, b8, b9, aU, aV, Y, ca, Z, y, aW, cb, aX, h, aY, aa int32
	var cc, cd, aZ, ce, a0, a1, z, ab, cf, ac, A, a2, cg, a3, i, a4 int32
	var ad, ch, ci, a5, cj, a6, a7, B, ae, ck, af, C, a8, a9, cl, ba int32
	var j, bb, ag, cm, cn, bc, co, bd, be, D, ah, cp, ai, E, bf, cq int32
	var bg, k, bh, aj, cr, cs, bi, ct, bj, bk, F, ak, cu, al, G, am int32
	var bl, cv, l, bm, an, cw, cx, bn, cy, bo, bp, H, ao, cz, ap, I int32
	var aq, bq, cA, n, br, ar, cB, cC, bs, cD, bt, bu, J, as, cE, at int32
	var K, bv, cF, bw, o, bx, au, cG, cH, by, cI, bz, bA, L, av, d int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int64
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	_, _ = bO, bT
	bB = m.G0
	b = bB - 144
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	if N == 0 {
		p = l3
		goto n
	}
	aw = l2 + 48
	O = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = O - N
	if O <= ax {
		goto o
	}
	ay = 2
	P = O<<(uint(ay)%32) - N<<(uint(ay)%32) + 16
	az = ax
p:
	bC = *(*int32)(unsafe.Add(a, uint32(l2+72)))
	q = *(*int32)(unsafe.Add(a, uint32(bC+P)))
	bD = m.G0
	c = bD - 64
	m.G0 = c
	t = Fn3928(m, l0, q)
	a = m.M
	switch t + 1 {
	case 0:
		e = t
		goto b
	default:
	case 6:
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+744)))
	aB = Fn1801(m, bH, q)
	a = m.M
	if aB == 0 {
		goto c
	}
	aC = aB
r:
	aD = Fn1654(m, aC)
	a = m.M
	if aD != -1 {
		e = aD
		goto b
	}
c:
	Q = -1
	bI = Fn4117(m)
	a = m.M
	if bI != 0 {
		e = Q
		goto b
	}
	r = Fn939(m, l2)
	a = m.M
	if r != 0 {
		goto s
	}
	Fn4127(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	bK = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+720)))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bM
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	bN = *(*int32)(unsafe.Add(a, _consts[12]))
	bO = Fn4103(m, bN, 16983763, c)
	a = m.M
	e = Q
b:
	m.G0 = c + 64
	if e == -1 {
		d = -1
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	S = *(*int32)(unsafe.Add(a, uint32(bU+28)))
	cJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cK
	u = -1
	aH = b + 128
	bV = m.G0
	aI = 16
	f = bV - aI
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 429496729644
	aJ = S + 8
	cL = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cL
	T = S + aI
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	bX = Fn3828(m, f, bW+1)
	a = m.M
	if bX == u {
		U = u
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	bY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(S+12))) = bY
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aM
	if aM == 0 {
		U = u
		goto d
	}
	v = aK + aL*44
	*(*int32)(unsafe.Add(a, uint32(v))) = 261
	*(*int32)(unsafe.Add(a, uint32(v+4))) = e
	cM = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(v+8))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(v+16))) = cN
	U = 0
d:
	m.G0 = f + 16
	if U == -1 {
		d = u
		goto a
	}
	aN = az + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if aN < bZ {
		P = P + 4
		az = aN
		goto p
	}
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	V = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l2+64)))
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cP
	w = -1
	aO = b + 112
	b2 = m.G0
	aP = 16
	g = b2 - aP
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 429496729644
	aQ = V + 8
	cQ = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(g))) = cQ
	W = V + aP
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	b4 = Fn3828(m, g, b3+1)
	a = m.M
	if b4 == w {
		X = w
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(V+12))) = b5
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aT
	if aT == 0 {
		X = w
		goto e
	}
	x = aR + aS*44
	*(*int32)(unsafe.Add(a, uint32(x))) = 49
	*(*int32)(unsafe.Add(a, uint32(x+4))) = b1
	cR = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(x+8))) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	*(*int64)(unsafe.Add(a, uint32(x+16))) = cS
	X = 0
e:
	m.G0 = g + 16
	if X == -1 {
		d = w
		goto a
	}
	p = l3 | 8
n:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	s = Fn3916(m, b6, l2, 1)
	a = m.M
	if s != 0 {
		goto t
	}
	Y = -1
u:
	if 0 <= Y {
		goto v
	}
	d = -1
a:
	m.G0 = b + 144
	return d
q:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+740)))
	aA = Fn1801(m, bF, q)
	a = m.M
	if aA != 0 {
		aC = aA
		goto r
	}
	goto c
s:
	bP = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	aE = 48
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+aE)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+720)))
	*(*int32)(unsafe.Add(a, uint32(c+aE))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bP
	bS = *(*int32)(unsafe.Add(a, _consts[12]))
	bT = Fn4103(m, bS, 16983763, c+32)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		e = Q
		goto b
	}
	R = -1
	aG = aF + R
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		e = R
		goto b
	}
	Fn2144(m, r)
	a = m.M
	e = R
	goto b
v:
	ca = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	Z = *(*int32)(unsafe.Add(a, uint32(ca+28)))
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	y = -1
	aW = b + 96
	cb = m.G0
	aX = 16
	h = cb - aX
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 429496729644
	aY = Z + 8
	cV = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cV
	aa = Z + aX
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	cd = Fn3828(m, h, cc+1)
	a = m.M
	if cd == y {
		ab = y
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = ce
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1
	if a1 == 0 {
		ab = y
		goto f
	}
	z = aZ + a0*44
	*(*int32)(unsafe.Add(a, uint32(z))) = 81
	*(*int32)(unsafe.Add(a, uint32(z+4))) = Y
	cW = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(z+8))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(aW)+8))
	*(*int64)(unsafe.Add(a, uint32(z+16))) = cX
	ab = 0
f:
	m.G0 = h + 16
	if ab == -1 {
		d = y
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ac = *(*int32)(unsafe.Add(a, uint32(cf+28)))
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cZ
	A = -1
	a2 = b + 80
	cg = m.G0
	a3 = 16
	i = cg - a3
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 429496729644
	a4 = ac + 8
	c0 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(i))) = c0
	ad = ac + a3
	ch = *(*int32)(unsafe.Add(a, uint32(ad)))
	ci = Fn3828(m, i, ch+1)
	a = m.M
	if ci == A {
		ae = A
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = cj
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a7 = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7
	if a7 == 0 {
		ae = A
		goto g
	}
	B = a5 + a6*44
	*(*int32)(unsafe.Add(a, uint32(B))) = 21
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
	c1 = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(B+8))) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(B+16))) = c2
	ae = 0
g:
	m.G0 = i + 16
	if ae == -1 {
		d = A
		goto a
	}
	if p&8 == 0 {
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	af = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	C = -1
	a8 = 8
	a9 = b + 64
	cl = m.G0
	ba = 16
	j = cl - ba
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 429496729644
	bb = af + a8
	c5 = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(j))) = c5
	ag = af + ba
	cm = *(*int32)(unsafe.Add(a, uint32(ag)))
	cn = Fn3828(m, j, cm+1)
	a = m.M
	if cn == C {
		ah = C
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(af+12))) = co
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = be
	if be == 0 {
		ah = C
		goto h
	}
	D = bc + bd*44
	*(*int32)(unsafe.Add(a, uint32(D))) = 107
	*(*int32)(unsafe.Add(a, uint32(D+4))) = a8
	c6 = *(*int64)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(D+8))) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	*(*int64)(unsafe.Add(a, uint32(D+16))) = c7
	ah = 0
h:
	m.G0 = j + 16
	if ah == -1 {
		d = C
		goto a
	}
w:
	if p&4 == 0 {
		goto x
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ai = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	c8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c9
	E = -1
	bf = b + 48
	cq = m.G0
	bg = 16
	k = cq - bg
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729644
	bh = ai + 8
	da = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(k))) = da
	aj = ai + bg
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	cs = Fn3828(m, k, cr+1)
	a = m.M
	if cs == E {
		ak = E
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(ai+12))) = ct
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk
	if bk == 0 {
		ak = E
		goto i
	}
	F = bi + bj*44
	*(*int32)(unsafe.Add(a, uint32(F))) = 107
	*(*int32)(unsafe.Add(a, uint32(F+4))) = 4
	db = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(F+8))) = db
	dc = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	*(*int64)(unsafe.Add(a, uint32(F+16))) = dc
	ak = 0
i:
	m.G0 = k + 16
	if ak == -1 {
		d = E
		goto a
	}
x:
	if p&16 == 0 {
		goto y
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	al = *(*int32)(unsafe.Add(a, uint32(cu+28)))
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = de
	G = -1
	am = 16
	bl = b + 32
	cv = m.G0
	l = cv - am
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 429496729644
	bm = al + 8
	df = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(l))) = df
	an = al + am
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	cx = Fn3828(m, l, cw+1)
	a = m.M
	if cx == G {
		ao = G
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	cy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(al+12))) = cy
	bo = *(*int32)(unsafe.Add(a, uint32(an)))
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = bp
	if bp == 0 {
		ao = G
		goto j
	}
	H = bn + bo*44
	*(*int32)(unsafe.Add(a, uint32(H))) = 107
	*(*int32)(unsafe.Add(a, uint32(H+4))) = am
	dg = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(H+8))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(H+16))) = dh
	ao = 0
j:
	m.G0 = l + 16
	if ao == -1 {
		d = G
		goto a
	}
y:
	if p&2 == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ap = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	di = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj
	I = -1
	aq = 16
	bq = b + aq
	cA = m.G0
	n = cA - aq
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 429496729644
	br = ap + 8
	dk = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(n))) = dk
	ar = ap + aq
	cB = *(*int32)(unsafe.Add(a, uint32(ar)))
	cC = Fn3828(m, n, cB+1)
	a = m.M
	if cC == I {
		as = I
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	cD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(ap+12))) = cD
	bt = *(*int32)(unsafe.Add(a, uint32(ar)))
	bu = bt + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bu
	if bu == 0 {
		as = I
		goto k
	}
	J = bs + bt*44
	*(*int32)(unsafe.Add(a, uint32(J))) = 107
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 2
	dl = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(J+8))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(J+16))) = dm
	as = 0
k:
	m.G0 = n + 16
	if as == -1 {
		d = I
		goto a
	}
z:
	if p&1 == 0 {
		goto A
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	at = *(*int32)(unsafe.Add(a, uint32(cE+28)))
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = do
	K = -1
	bv = 1
	cF = m.G0
	bw = 16
	o = cF - bw
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 429496729644
	bx = at + 8
	dp = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(o))) = dp
	au = at + bw
	cG = *(*int32)(unsafe.Add(a, uint32(au)))
	cH = Fn3828(m, o, cG+bv)
	a = m.M
	if cH == K {
		av = K
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	cI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(at+12))) = cI
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = bA
	if bA == 0 {
		av = K
		goto l
	}
	L = by + bz*44
	*(*int32)(unsafe.Add(a, uint32(L))) = 107
	*(*int32)(unsafe.Add(a, uint32(L+4))) = bv
	dq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(L+8))) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(L+16))) = dr
	av = 0
l:
	m.G0 = o + 16
	if av == -1 {
		d = K
		goto a
	}
A:
	d = 0
	goto a
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+728)))
	b9 = Fn3914(m, b8, s)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto m
	}
	Fn2144(m, s)
	a = m.M
m:
	Y = b9
	goto u
}
func Fn4479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, e, g, h, C, i, j, k, l, n, o, p, q, D, r, E int32
	var s, F, t, G, u, H, I, J, v, K, L, N, f, O, P, b int32
	var w, x, c, Q, R, d, S, T, U, y, z, A int32
	var V, W int64
	B = m.G0
	e = B - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = g
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h == -1 {
		goto e
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = base.B2i32(h == C)
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1+124)))
	if i == -1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = i
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1+132)))
	if j == -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	if k == -1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = k
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1+140)))
	if l == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = l
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1+144)))
	if n == -1 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = n
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1+152)))
	if o == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[66])) = o
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1+156)))
	if p == -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = p
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1+212)))
	if q == -1 {
		goto m
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[68])) = base.B2i32(q == D)
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	if r == -1 {
		goto n
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = base.B2i32(r == E)
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1+120)))
	if s == -1 {
		goto o
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = base.B2i32(s == F)
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1+148)))
	if t == -1 {
		goto p
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[71])) = base.B2i32(t == G)
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1+160)))
	if u == -1 {
		goto q
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = base.B2i32(u == H)
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if I != 0 {
		goto r
	}
	v = 1
s:
	K = 0
	*(*int32)(unsafe.Add(a, _consts[73])) = v
	L = *(*int32)(unsafe.Add(a, uint32(l1+164)))
	if L == K {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	if N != 0 {
		goto t
	}
	f = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O | 64
	b = 2
	w = 20149164
	x = 20149172
u:
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = -1
	if b != 2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
b:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = R | 64
w:
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = -1
	if b != 2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
c:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = T | 64
a:
	V = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[75]))) = V
	U = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[76]))) = U
	W = *(*int64)(unsafe.Add(a, uint32(l1+88)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = W
	y = Fn4462(m, 20244772, e+8, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	z = 31
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(y) >> (uint(z) % 32))
	A = y >> (uint(z) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A & 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A & 16913641
	m.G0 = e + 16
	return
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	v = base.B2i32(J != 0)
	goto s
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1+136)))
	if P == 0 {
		goto a
	}
	b = 1
	w = 20149172
	x = 20149168
	goto u
v:
	if 1 < uint32(b) {
		goto w
	}
	if b != 1 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if Q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 10
	goto b
x:
	if 1 < uint32(b) {
		goto a
	}
	if b != 1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if S == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 10
	goto c
}
func Fn4780(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, i, b, F, j, k, u, G, v, w, H, x, y, l int32
	var f, n, o, p, I, J, z, q, K, d, h, L, A, B, g, e int32
	var N, C, D, O, P int32
	var Q, E, c int64
	_, _, _ = G, L, N
	r = 0
	s = l0 + 3700
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if t != 0 {
		b = t
		goto c
	}
	i = Fn2359(m, 1, 840)
	a = m.M
	if i == 0 {
		D = r
		goto d
	}
	base.MemoryCopy(m, i, int32(17484064), int32(840))
	b = i
c:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	F = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	j = F + 920
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k != 0 {
		goto e
	}
	u = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(u)
	if k == 0 {
		goto g
	}
	G = Fn4595(m, j, -1, 0)
	a = m.M
g:
	v = l0 + 3688
	Q = *(*int64)(unsafe.Add(a, uint32(v)))
	E = Q + 1
	*(*int64)(unsafe.Add(a, uint32(v))) = E
	w = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if w&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b+152))) = E
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = H
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	y = b + 776
	l = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int64)(unsafe.Add(a, uint32(b+160))) = c
	*(*int64)(unsafe.Add(a, uint32(b+168))) = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b+764))) = f
	*(*int64)(unsafe.Add(a, uint32(b+756))) = c
	n = b + 736
	*(*int32)(unsafe.Add(a, uint32(n))) = 20198637
	*(*int32)(unsafe.Add(a, uint32(b+744))) = l
	*(*int64)(unsafe.Add(a, uint32(b+748))) = c
	*(*int32)(unsafe.Add(a, uint32(b+40))) = x
	*(*int32)(unsafe.Add(a, uint32(b+740))) = f
	*(*int32)(unsafe.Add(a, uint32(b+100))) = l
	*(*int32)(unsafe.Add(a, uint32(b+92))) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b+36))) = x
	*(*int32)(unsafe.Add(a, uint32(b+772))) = 196608
	*(*int32)(unsafe.Add(a, uint32(b+768))) = y
	*(*int32)(unsafe.Add(a, uint32(b+56))) = n
	*(*int32)(unsafe.Add(a, uint32(b+60))) = n
	*(*int32)(unsafe.Add(a, uint32(b+808))) = f
	*(*int64)(unsafe.Add(a, uint32(b+800))) = c
	*(*int64)(unsafe.Add(a, uint32(b+792))) = c
	*(*int64)(unsafe.Add(a, uint32(b+184))) = c
	*(*int64)(unsafe.Add(a, uint32(b+192))) = c
	*(*int64)(unsafe.Add(a, uint32(b+784))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+52))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+836))) = f
	*(*int32)(unsafe.Add(a, uint32(b+116))) = f
	o = b + 828
	*(*int32)(unsafe.Add(a, uint32(b+832))) = o
	p = b + 816
	*(*int32)(unsafe.Add(a, uint32(b+820))) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = p
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[77]))))
	if I != 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if J&1 == 0 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 2
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = w | 1
	z = l0 + 3696
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b
k:
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	*(*int32)(unsafe.Add(a, uint32(b+4))) = q
	K = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
	d = K + 920
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	L = base.B2i32(h == 1)
	if h == 1 {
		goto l
	}
	A = h
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	if h == 1 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if B&1 == 0 {
		goto b
	}
	g = B
n:
	if g&2 == 0 {
		goto o
	}
	Fn4674(m, d, 1904, d)
	a = m.M
a:
	D = b
d:
	return D
h:
	O = *(*int32)(unsafe.Add(a, _consts[79]))
	P = Fn12625(m, O)
	a = m.M
	Fn4723(m, P, 1, 16913988, 16947110, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = k
	goto f
l:
	A = 0
	goto m
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto b
o:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = base.B2i32(e == g&255)
	if e == g&255 {
		goto q
	}
	C = e
r:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(C)
	if e == g&255 {
		goto a
	}
	if e&1 != 0 {
		g = e
		goto n
	}
	goto p
q:
	C = 0
	goto r
}
func Fn5028(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aW, d, n, g, o, aa, aX, aY, b, ab, aZ, a0, E, w, ac, ad int32
	var ae, af, F, ag, a1, ah, a2, ai, G, a3, h, aj, a4, H, a5, a6 int32
	var a7, I, ak, al, a8, p, J, am, an, x, a9, q, ba, i, ao, bb int32
	var K, bc, bd, be, L, ap, aq, bf, r, N, ar, as, y, s, bg, bh int32
	var bi, at, z, A, au, bj, bk, bl, bm, O, c, bn, P, bo, bp, bq int32
	var av, aw, br, Q, bs, j, ax, bt, R, bu, bv, bw, S, ay, az, bx int32
	var t, T, aA, aB, B, aC, aD, aE, by, bz, bA, aF, aG, bB, e, bC int32
	var k, aH, bD, U, bE, bF, bG, V, aI, aJ, bH, u, W, aK, aL, C int32
	var aM, aN, f, bI, l, aO, bJ, X, bK, bL, bM, Y, aP, aQ, bN, v int32
	var Z, aR, aS, D, aT, aU int32
	var aV int64
	aW = m.G0
	d = aW - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+3848))) = g
	if g == 0 {
		goto a
	}
	o = Fn2096(m, 20426736, 1013)
	a = m.M
	if o != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16800415
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914914
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = d + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16922854
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16914914
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aa == 20198044 {
		goto i
	}
	aX = Fn2627(m, aa, 20198044)
	a = m.M
	if aX != 0 {
		goto i
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	b = 0
w:
	if b == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 1
x:
	*(*int32)(unsafe.Add(a, uint32(n+3840))) = b
	if b == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+87))))
	if a0&32 != 0 {
		goto z
	}
y:
	Fn4147(m, 16960634, 4552)
	a = m.M
	G = 0
A:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = G
	if G == 0 {
		goto a
	}
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	aj = Fn3052(m, 16844892)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aj
	if aj != 0 {
		goto B
	}
	x = -1
d:
	m.G0 = h + 16
	if x < 0 {
		goto a
	}
	a9 = Fn1776(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+3892))) = a9
	q = Fn2460(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+3888))) = q
	if q == 0 {
		goto a
	}
	ba = m.G0
	i = ba - 16
	m.G0 = i
	ao = Fn3052(m, 16844636)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	if ao != 0 {
		goto C
	}
	y = -1
e:
	m.G0 = i + 16
	if y < 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[79]))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if -1 < bg {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)+56))
	z = bh
j:
	if -1 < z {
		A = z
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8
	A = -1
E:
	au = 0
	bj = *(*int32)(unsafe.Add(a, _consts[81]))
	bk = Fn12625(m, bj)
	a = m.M
	if A == bk {
		goto F
	}
	bl = *(*int32)(unsafe.Add(a, _consts[79]))
	bm = Fn12625(m, bl)
	a = m.M
	if A != bm {
		c = au
		goto k
	}
F:
	O = Fn2147(m, 20182208)
	a = m.M
	if O == 0 {
		c = au
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(O+8))) = A
	c = O
k:
	if c == 0 {
		goto c
	}
	bn = 20299796
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if bo&32 != 0 {
		goto G
	}
	if P == 20193232 {
		goto H
	}
	bp = Fn2627(m, P, 20193232)
	a = m.M
	if bp == 0 {
		goto I
	}
H:
	bq = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bq, 16792923)
	a = m.M
	Q = -1
l:
	if Q < 0 {
		goto m
	}
	bs = m.G0
	j = bs - 16
	m.G0 = j
	ax = Fn3052(m, 16965245)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ax
	if ax != 0 {
		goto J
	}
	B = -1
f:
	m.G0 = j + 16
	if B < 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto n
	}
	Fn2144(m, c)
	a = m.M
n:
	Fn5029(m, d, l1, b)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == 0 {
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	goto b
i:
	aY = *(*int32)(unsafe.Add(a, uint32(o+8)))
	b = aY
	goto w
z:
	E = 0
	w = Fn1844(m, b, E)
	a = m.M
	if w == E {
		ai = E
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	F = w + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	ag = w + -4
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | a1&3
	ah = ac + 3824
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = F
	ai = w
L:
	G = ai
	goto A
B:
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, a4, h+12)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if a5&32 != 0 {
		goto M
	}
	if H == 20193232 {
		goto N
	}
	a6 = Fn2627(m, H, 20193232)
	a = m.M
	if a6 == 0 {
		goto O
	}
N:
	a7 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, a7, 16792923)
	a = m.M
	p = -1
o:
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		x = p
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	if an != 0 {
		x = p
		goto d
	}
	Fn2144(m, J)
	a = m.M
	x = p
	goto d
M:
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
P:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = al + 1
Q:
	a8 = Fn1792(m, b, I, g)
	a = m.M
	p = a8
	goto o
O:
	Fn4147(m, 16960634, 2799)
	a = m.M
	p = -1
	goto o
C:
	bb = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bb, i+12)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if bc&32 != 0 {
		goto R
	}
	if K == 20193232 {
		goto S
	}
	bd = Fn2627(m, K, 20193232)
	a = m.M
	if bd == 0 {
		goto T
	}
S:
	be = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, be, 16792923)
	a = m.M
	r = -1
p:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ar {
		y = r
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	if as != 0 {
		y = r
		goto e
	}
	Fn2144(m, N)
	a = m.M
	y = r
	goto e
R:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
U:
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
V:
	bf = Fn1792(m, b, L, q)
	a = m.M
	r = bf
	goto p
T:
	Fn4147(m, 16960634, 2799)
	a = m.M
	r = -1
	goto p
K:
	bB = Fn4370(m, l1, o, 16803722, g)
	a = m.M
	if bB < 0 {
		goto a
	}
	e = Fn4517(m)
	a = m.M
	if e == 0 {
		goto a
	}
	bC = m.G0
	k = bC - 16
	m.G0 = k
	aH = Fn3052(m, 16902975)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aH
	if aH != 0 {
		goto W
	}
	C = -1
g:
	m.G0 = k + 16
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto q
	}
	Fn2144(m, e)
	a = m.M
q:
	if C < 0 {
		goto a
	}
	f = Fn2096(m, 20426788, 1013)
	a = m.M
	if f == 0 {
		goto a
	}
	bI = m.G0
	l = bI - 16
	m.G0 = l
	aO = Fn3052(m, 16796143)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	if aO != 0 {
		goto X
	}
	D = -1
h:
	m.G0 = l + 16
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto r
	}
	Fn2144(m, f)
	a = m.M
r:
	if D != 0 {
		goto a
	}
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = aV
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16859881
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16859910
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
D:
	bi = Fn12614(m, s)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if bi == 0 {
		z = at
		goto j
	}
	Fn12615(m, s)
	a = m.M
	z = at
	goto j
m:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
G:
	av = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = av + 1
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
Z:
	br = Fn1792(m, b, bn, c)
	a = m.M
	Q = br
	goto l
I:
	Fn4147(m, 16960634, 2799)
	a = m.M
	Q = -1
	goto l
J:
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bt, j+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if bu&32 != 0 {
		goto aa
	}
	if R == 20193232 {
		goto ab
	}
	bv = Fn2627(m, R, 20193232)
	a = m.M
	if bv == 0 {
		goto ac
	}
ab:
	bw = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bw, 16792923)
	a = m.M
	t = -1
s:
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aA {
		B = t
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aB
	if aB != 0 {
		B = t
		goto f
	}
	Fn2144(m, T)
	a = m.M
	B = t
	goto f
aa:
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ad:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ae:
	bx = Fn1792(m, b, S, c)
	a = m.M
	t = bx
	goto s
ac:
	Fn4147(m, 16960634, 2799)
	a = m.M
	t = -1
	goto s
W:
	bD = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bD, k+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if bE&32 != 0 {
		goto af
	}
	if U == 20193232 {
		goto ag
	}
	bF = Fn2627(m, U, 20193232)
	a = m.M
	if bF == 0 {
		goto ah
	}
ag:
	bG = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bG, 16792923)
	a = m.M
	u = -1
t:
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aK {
		C = u
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	if aL != 0 {
		C = u
		goto g
	}
	Fn2144(m, W)
	a = m.M
	C = u
	goto g
af:
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aI + 1
ai:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
aj:
	bH = Fn1792(m, b, V, e)
	a = m.M
	u = bH
	goto t
ah:
	Fn4147(m, 16960634, 2799)
	a = m.M
	u = -1
	goto t
X:
	bJ = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn3054(m, bJ, l+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if bK&32 != 0 {
		goto ak
	}
	if X == 20193232 {
		goto al
	}
	bL = Fn2627(m, X, 20193232)
	a = m.M
	if bL == 0 {
		goto am
	}
al:
	bM = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bM, 16792923)
	a = m.M
	v = -1
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aR {
		D = v
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS
	if aS != 0 {
		D = v
		goto h
	}
	Fn2144(m, Z)
	a = m.M
	D = v
	goto h
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
ao:
	bN = Fn1792(m, b, Y, f)
	a = m.M
	v = bN
	goto u
am:
	Fn4147(m, 16960634, 2799)
	a = m.M
	v = -1
	goto u
}
func Fn5205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, g, ag, ah, e, p, ai, q, C, D, r, aj, f, ak, s int32
	var E, F, G, d, al, c, am, h, H, t, an, I, u, J, K, L int32
	var N, O, P, Q, i, b, j, R, S, T, U, V, v, W, w, k int32
	var x, X, l, Y, y, Z, aa, z, n, ao, A, B, o int32
	var ab, ap, aq, ac, ad int64
	_ = aj
	ae = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ae != 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if af == 1 {
		goto j
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if ag != 0 {
		goto a
	}
	if g != 1 {
		goto a
	}
j:
	ah = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	if p == ah {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = ai
	o = p
l:
	*(*int32)(unsafe.Add(a, uint32(o+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+12))) = 4294967296
	return o
b:
	*(*int64)(unsafe.Add(a, uint32(B+4))) = 4294967296
	o = B
	goto l
c:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	j = b + 20
	R = d << 2
	if uint32(j+R) <= uint32(j) {
		goto d
	}
	S = R + b + 20
	T = b + 24
	if uint32(T) < uint32(S) {
		goto m
	}
	U = T
n:
	V = (U-b+-21)&-4 + 4
	if V == 0 {
		goto d
	}
	base.MemoryFill(m, j, int32(0), V)
d:
	v = s + 20
	W = v + F<<2
	if uint32(W) <= uint32(v) {
		goto o
	}
	w = f + 20
	k = j
	x = v
p:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if X == 0 {
		goto q
	}
	l = 0
	ab = 0
r:
	Y = k + l
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(w+l))))
	ac = ab + ap + aq*base.I64_extend_i32_u(X)
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(ac)
	ad = int64(uint64(ac) >> 32)
	y = l + 4
	if uint32(w+y) < uint32(w+G<<2) {
		l = y
		ab = ad
		goto r
	}
	*(*uint32)(unsafe.Add(a, uint32(k+y))) = uint32(ad)
q:
	Z = 4
	aa = x + Z
	if uint32(aa) < uint32(W) {
		k = k + Z
		x = aa
		goto p
	}
o:
	if d < 1 {
		A = d
		goto e
	}
	z = d<<2 + b + 16
	n = d
s:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if ao != 0 {
		A = n
		goto e
	}
	if 1 < n {
		z = z + -4
		n = n + -1
		goto s
	}
	A = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = A
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(i+4))) = c
	b = i
	goto c
g:
	return 0
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aj = base.B2i32(r < g)
	if r < g {
		goto t
	}
	f = l0
u:
	ak = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if r < g {
		goto v
	}
	s = l1
w:
	E = 16
	F = *(*int32)(unsafe.Add(a, uint32(s+E)))
	G = *(*int32)(unsafe.Add(a, uint32(f+E)))
	d = F + G
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	c = ak + base.B2i32(al < d)
	if 7 < c {
		goto x
	}
	am = 0
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	H = h + c<<2
	t = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83])))
	if t == am {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83]))) = an
	b = t
	goto c
k:
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	C = 3
	if !(288 < uint32((q-e+-6224)>>(uint(C)%32)+C)) {
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))) = q + 24
		B = q
		goto b
	}
	D = Fn2362(m, 24)
	a = m.M
	if D != 0 {
		B = D
		goto b
	}
	goto g
h:
	P = Fn2362(m, N&-8)
	a = m.M
	if P != 0 {
		Q = O
		i = P
		goto f
	}
	goto g
x:
	N = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(24)))
	O = int32(1) << (uint(c) % 32)
	goto h
t:
	f = l1
	goto u
v:
	s = l0
	goto w
y:
	I = int32(1) << (uint(c) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	J = 3
	K = int32(int64(int32(4)<<(uint(c)%32)) + int64(int32(24)))
	L = int32(uint32(K) >> (uint(J) % 32))
	if 288 < uint32((u-h+-6224)>>(uint(J)%32)+L) {
		N = K
		O = I
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84]))) = u + L<<3
	Q = I
	i = u
	goto f
m:
	U = S
	goto n
}
func Fn5207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, ak, A, B, C, D, E, n, o, F, G, H, al, e, p, am int32
	var q, I, J, r, i, f, an, c, b, ao, j, K, s, ap, L, t int32
	var N, O, P, Q, R, S, T, k, d, U, u, v, w, V, aq, x int32
	var W, g, h, X, Y, Z, l, aa, ab, ac, y, ad, ae, ar int32
	var af, as, at, ag, ah, ai, au, aj int64
	_ = an
	z = 16
	ak = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	A = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	B = ak - A
	if B != 0 {
		f = B
		goto c
	}
	C = l0 + 20
	D = A << 2
	E = C + D
	n = D + l1 + 16
d:
	o = E + -4
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if F == G {
		goto e
	}
	if uint32(F) < uint32(G) {
		goto f
	}
	H = 1
g:
	f = H
c:
	an = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	c = l0
i:
	b = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if 7 < b {
		goto j
	}
	ao = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	K = j + b<<2
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	if s == ao {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[83]))) = ap
	d = s
l:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d+16))) = U
	*(*int32)(unsafe.Add(a, uint32(d+12))) = int32(uint32(f) >> 31)
	if f < 0 {
		goto m
	}
	u = l1
n:
	v = 20
	w = u + v
	V = 16
	aq = *(*int32)(unsafe.Add(a, uint32(u+V)))
	x = d + v
	W = *(*int32)(unsafe.Add(a, uint32(c+V)))
	g = U
	af = 0
o:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(c+g+20))))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(w+g))))
	ag = as - (af + at)
	*(*uint32)(unsafe.Add(a, uint32(x+g))) = uint32(ag)
	ah = int64(uint64(ag)>>32) & 1
	h = g + 4
	if uint32(w+h) < uint32(w+aq<<2) {
		g = h
		af = ah
		goto o
	}
	X = c + h
	Y = c + v + W<<2
	if uint32(X+20) < uint32(Y) {
		goto p
	}
	ac = x + h
q:
	y = ac + -4
	ad = W + 1
r:
	ae = ad + -1
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if ar == 0 {
		y = y + -4
		ad = ae
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ae
	return d
s:
	al = 0
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	if p == al {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = am
	i = p
u:
	*(*int32)(unsafe.Add(a, uint32(i+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(i+12))) = 4294967296
	return i
e:
	if uint32(C) < uint32(o) {
		E = o
		n = n + -4
		goto d
	}
	goto s
f:
	H = -1
	goto g
t:
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	I = 3
	if 288 < uint32((q-e+-6224)>>(uint(I)%32)+I) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))) = q + 24
	r = q
w:
	*(*int64)(unsafe.Add(a, uint32(r+4))) = 4294967296
	i = r
	goto u
v:
	J = Fn2362(m, 24)
	a = m.M
	if J != 0 {
		r = J
		goto w
	}
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = T
	*(*int32)(unsafe.Add(a, uint32(k+4))) = b
	d = k
	goto l
b:
	S = Fn2362(m, Q&-8)
	a = m.M
	if S != 0 {
		T = R
		k = S
		goto a
	}
	return 0
j:
	Q = int32(int64(int32(4)<<(uint(b)%32)) + int64(int32(24)))
	R = int32(1) << (uint(b) % 32)
	goto b
h:
	c = l1
	goto i
k:
	L = int32(1) << (uint(b) % 32)
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	N = 3
	O = int32(int64(int32(4)<<(uint(b)%32)) + int64(int32(24)))
	P = int32(uint32(O) >> (uint(N) % 32))
	if 288 < uint32((t-j+-6224)>>(uint(N)%32)+P) {
		Q = O
		R = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84]))) = t + P<<3
	T = L
	k = t
	goto a
m:
	u = l0
	goto n
p:
	Z = x + h
	l = 0
	ai = ah
x:
	aa = X + l
	au = int64(*(*uint32)(unsafe.Add(a, uint32(aa+20))))
	aj = au - ai
	*(*uint32)(unsafe.Add(a, uint32(Z+l))) = uint32(aj)
	ab = l + 4
	if uint32(aa+24) < uint32(Y) {
		l = ab
		ai = int64(uint64(aj)>>32) & 1
		goto x
	}
	ac = Z + ab
	goto q
}
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, F, G, H, h, I, u, v, J, K, f, w, x, L, b, N int32
	var y, n, o, z, c, p, O, P, Q, d, i, R, g, S, T, U int32
	var V, W, X, Y, Z, aa, ab, A, q, l, ac, ad, ae, B, af, ag int32
	var ah, ai, aj, j, r, k, ak, al, am, an, ao, s, ap, aq, C, ar int32
	var as, at, e, D, E, au int32
	_, _ = aa, al
	if l3 != 0 {
		goto e
	}
	f = 20275416
b:
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if w&32 == 0 {
		goto g
	}
	if w&64 != 0 {
		goto h
	}
	x = 28
i:
	b = f + x
j:
	N = 34
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(N)
	y = 1
	if l2 < y {
		E = y
		goto k
	}
	n = l0
	o = l0
	z = l2
	c = 1
	p = l0
l:
	switch l1 + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	d = Q
d:
	if 94 < uint32(d+-32) {
		goto c
	}
	if d == 34 {
		goto c
	}
	if d == 92 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(d)
	e = c + 1
a:
	D = z + -1
	if D != 0 {
		n = n + 4
		o = o + 1
		z = D
		c = e
		p = p + 2
		goto l
	}
	E = e
k:
	au = 34
	*(*uint8)(unsafe.Add(a, uint32(b+E))) = uint8(au)
f:
	return f
e:
	t = 1
	if !(-1 < l3) {
		F = 0
		G = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, G, 16786371)
		a = m.M
		f = F
		goto b
	}
	if !(uint32(l3) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(t))%32)))) {
		H = Fn4137(m)
		a = m.M
		f = H
		goto b
	}
	h = Fn2372(m, 20+t*(l3+1))
	a = m.M
	if h == 0 {
		I = Fn4137(m)
		a = m.M
		f = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20225472
	u = *(*int32)(unsafe.Add(a, _consts[85]))
	if 1073741823 < u {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = u + 1
o:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = l3
	v = h + 16
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J&-256 | 4 | 64 | 32
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h+20+l3))) = uint8(K)
	f = h
	goto b
g:
	L = *(*int32)(unsafe.Add(a, uint32(f+28)))
	b = L
	goto j
h:
	x = 20
	goto i
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	d = P
	goto d
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = O
	goto d
c:
	i = b + c
	R = 92
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(R)
	g = c + 1
	switch d + -8 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 26:
		goto v
	default:
	}
	if d == 92 {
		S = 92
		*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(S)
		e = c + 2
		goto a
	}
s:
	if uint32(d) < 65536 {
		j = d
		r = g
		goto w
	}
	Z = 117
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(Z)
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[86]))
	A = int32(uint32(d) >> 10)
	q = A + 55232
	l = 15
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(q)>>12)&l))))
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, _consts[86]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(q)>>8)&l))))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(ae)
	B = 4
	af = *(*int32)(unsafe.Add(a, _consts[86]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(q)>>(uint(B)%32))&l))))
	*(*uint8)(unsafe.Add(a, uint32(i+B))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, _consts[86]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+A&l))))
	aj = 92
	*(*uint8)(unsafe.Add(a, uint32(i+6))) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(ai)
	j = d&1023 | 56320
	r = c + 7
w:
	k = b + r
	ak = 117
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ak)
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[86]))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(j)>>12)))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, _consts[86]))
	s = 15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(j)>>8)&s))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, _consts[86]))
	C = 4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(j)>>(uint(C)%32))&s))))
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, _consts[86]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+j&s))))
	*(*uint8)(unsafe.Add(a, uint32(k+C))) = uint8(at)
	e = r + 5
	goto a
q:
	Y = 116
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(Y)
	e = c + 2
	goto a
u:
	X = 114
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(X)
	e = c + 2
	goto a
r:
	W = 110
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(W)
	e = c + 2
	goto a
t:
	V = 102
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(V)
	e = c + 2
	goto a
p:
	U = 98
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(U)
	e = c + 2
	goto a
v:
	T = 34
	*(*uint8)(unsafe.Add(a, uint32(b+g))) = uint8(T)
	e = c + 2
	goto a
}
func Fn5600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, t, c, ag, i, u, v, j, B, f, k, w, g, C, x, l int32
	var ah, D, ai, E, aj, F, G, H, I, y, n, o, J, ak, K, L int32
	var h, N, al, am, O, P, Q, an, R, p, S, T, U, V, ao, ap int32
	var d, aq, ar, W, as, at, au, av, aw, e, z, q, ax, X, Y, ay int32
	var Z, aa, ab, b int32
	var ac, az, ad, r, A, s, ae float64
	_ = av
	af = m.G0
	t = af - 16
	m.G0 = t
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	u = l1 + 16
	v = ag + c
e:
	j = 0
	B = Fn4244(m, u, c, l2, j, 20439476, j, 4, j, j, t)
	a = m.M
	if B != 0 {
		f = B
		k = v
		goto f
	}
	b = -1
a:
	m.G0 = t + 16
	return b
f:
	w = 1
	ac = float64(0)
	if k != 0 {
		goto l
	}
	n = 0
	o = w
	s = ac
b:
	L = 1
	h = n
	N = o
	ae = s
m:
	al = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if al == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, am, 16867981)
	a = m.M
	b = -1
	goto a
k:
	i = l1 + 16
	if i == 0 {
		u = i
		v = c
		goto e
	}
	if 5 <= uint32(c) {
		u = i
		v = c
		goto e
	}
	f = i
	k = c
	goto f
g:
	ak = *(*int32)(unsafe.Add(a, uint32(f+12)))
	K = Fn2163(m, ak)
	a = m.M
	if 0 <= K {
		L = K
		h = g
		N = J
		ae = A
		goto m
	}
	b = -1
	goto a
l:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		x = k
		goto o
	}
	C = k + -1
	if C == 0 {
		n = g
		o = w
		s = ac
		goto b
	}
	x = C
o:
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l != 0 {
		goto p
	}
	H = x
	A = float64(0)
q:
	I = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if I != 0 {
		goto r
	}
	J = 1
	goto g
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if ah != 20182860 {
		goto s
	}
	az = *(*float64)(unsafe.Add(a, uint32(l+8)))
	r = az
h:
	G = x + -1
	if G == 0 {
		n = g
		o = w
		s = r
		goto b
	}
	H = G
	A = r
	goto q
s:
	ad = Fn1341(m, l)
	a = m.M
	if base.F64_ne(ad, float64(-1)) != 0 {
		r = ad
		goto h
	}
	D = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(ai+88)))
	if E == D {
		F = D
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = aj
t:
	if F == 0 {
		r = float64(-1)
		goto h
	}
	b = -1
	goto a
r:
	y = Fn2163(m, I)
	a = m.M
	if !(0 <= y) {
		b = -1
		goto a
	}
	if 2 <= uint32(H) {
		J = y
		goto g
	}
	n = g
	o = y
	s = A
	goto b
n:
	*(*float64)(unsafe.Add(a, uint32(l0+32))) = ae
	O = l0 + 20
	if L != 0 {
		goto u
	}
	P = 0
v:
	if N != 0 {
		goto w
	}
	Q = 0
x:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P | Q | an&-7
	R = l0 + 28
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	if h == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
i:
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	if p == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto c
	}
	Fn2144(m, p)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 2
	V = 16902975
	ao = 0
	ap = m.G0
	d = ap - 16
	m.G0 = d
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	W = *(*int32)(unsafe.Add(a, uint32(ar+3840)))
	if W != 0 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn4116(m, as, 16922840)
	a = m.M
	e = ao
z:
	m.G0 = d + 16
	if e != 0 {
		goto A
	}
	b = -1
	goto a
u:
	P = 4
	goto v
w:
	Q = 2
	goto x
A:
	z = l0 + 44
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = Fn2166(m, e, 16988364)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if q == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto d
	}
	Fn2144(m, q)
	a = m.M
d:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	if ay != 0 {
		goto B
	}
	ab = -1
C:
	b = ab
	goto a
y:
	at = Fn1869(m, W, V, d+12)
	a = m.M
	if at != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	av = Fn4103(m, au, 16857043, d)
	a = m.M
D:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aw
	goto z
B:
	ab = 0
	goto C
}
func Fn5979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, as, z, at, J, au, K, av, L, N, A, aw, O, ax, P, ay int32
	var Q, az, aA, aB, aC, j, B, aD, aE, k, aF, R, d, S, aG, l int32
	var C, aH, aI, n, aJ, T, e, U, D, aK, o, E, aL, aM, p, aN int32
	var V, f, W, aO, q, F, aP, aQ, r, aR, X, g, Y, aS, s, G int32
	var aT, aU, t, aV, Z, h, aa, aW, aX, aY, u, H, aZ, a0, v, a1 int32
	var ab, i, ac int32
	var a2, ad, c, a3, ae, b, w, af, ag, ah, x, ai, aj, ak, al, am float64
	var an, ao, ap, aq, y float64
	var ar int64
	if l2 == 2 {
		goto l
	}
	I = 2
	as = Fn4245(m, 16785943, l2, I, I)
	a = m.M
	if as == 0 {
		return 0
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if at != 20182860 {
		goto m
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(z+8)))
	c = a2
b:
	N = 4
	A = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	aw = *(*int32)(unsafe.Add(a, uint32(A+N)))
	if aw != 20182860 {
		goto n
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(A+8)))
	b = a3
c:
	az = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = az
	ar = base.I64_reinterpret_f64(b)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto d
	}
	if 18437736874454810623 < uint64(ar<<1) {
		goto d
	}
	w = Fn12592(m, c, b)
	a = m.M
	if uint64(base.I64_reinterpret_f64(w)<<1) < 18437736874454810624 {
		y = w
		goto a
	}
	if base.F64_eq(c, float64(0)) != 0 {
		goto o
	}
	if base.F64_eq(w, w) != 0 {
		goto p
	}
o:
	aA = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = 18
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, aB, 16862517)
	a = m.M
	return aA
m:
	ad = Fn1341(m, z)
	a = m.M
	if base.F64_ne(ad, float64(-1)) != 0 {
		c = ad
		goto b
	}
	J = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(au+88)))
	if K == J {
		L = J
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = av
q:
	if L == 0 {
		c = float64(-1)
		goto b
	}
	return 0
n:
	ae = Fn1341(m, A)
	a = m.M
	if base.F64_ne(ae, float64(-1)) != 0 {
		b = ae
		goto c
	}
	O = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if P == O {
		Q = O
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ay
r:
	if Q == 0 {
		b = float64(-1)
		goto c
	}
	return 0
a:
	aY = 0
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	H = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	if H == aY {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87]))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89]))) = a0 + -1
	i = H
e:
	Fn2197(m, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i+8))) = y
	ac = i
t:
	return ac
f:
	ao = float64(0)
	if base.F64_lt(b, ao) != 0 {
		goto u
	}
	ap = ao
v:
	if base.F64_lt(x, float64(1)) != 0 {
		goto w
	}
	aq = float64(0)
x:
	y = aq
	goto a
p:
	aW = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = 68
	aX = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, aX, 16862776)
	a = m.M
	return aW
d:
	if base.F64_eq(c, c) != 0 {
		goto y
	}
	if base.F64_eq(b, float64(0)) != 0 {
		goto z
	}
	af = c
A:
	aC = 0
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	if B == aC {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89]))) = aE + -1
	d = B
g:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = af
	S = d
C:
	return S
y:
	if base.F64_eq(b, b) != 0 {
		goto D
	}
	ag = float64(1)
	if base.F64_eq(c, ag) != 0 {
		goto E
	}
	ah = b
F:
	aG = 0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	if C == aG {
		goto G
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87]))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89]))) = aI + -1
	e = C
h:
	Fn2197(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = ah
	U = e
H:
	return U
z:
	af = float64(1)
	goto A
B:
	k = Fn2372(m, 16)
	a = m.M
	if k == 0 {
		aF = Fn4137(m)
		a = m.M
		S = aF
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20182860
	R = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < R {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = R + 1
	d = k
	goto g
D:
	x = base.F64_abs(c)
	if base.F64_ne(x, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto I
	}
	if 18437736874454810623 < uint64(ar<<1) {
		D = 0
		goto J
	}
	ai = base.F64_abs(b)
	aj = base.F64_trunc(base.F64_mul(ai, float64(0.5)))
	D = base.F64_eq(base.F64_sub(ai, base.F64_add(aj, aj)), float64(1))
J:
	if base.F64_gt(b, float64(0)) == 0 {
		goto K
	}
	if D != 0 {
		goto L
	}
	ak = math.Float64frombits(uint64(0x7ff0000000000000))
M:
	aK = 0
	o = *(*int32)(unsafe.Add(a, _consts[7]))
	E = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	if E == aK {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89]))) = aM + -1
	f = E
i:
	Fn2197(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = ak
	W = f
O:
	return W
E:
	ah = ag
	goto F
G:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		aJ = Fn4137(m)
		a = m.M
		U = aJ
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20182860
	T = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < T {
		e = n
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = T + 1
	e = n
	goto h
I:
	an = float64(1)
	if base.F64_eq(x, an) != 0 {
		y = an
		goto a
	}
	if base.F64_gt(x, float64(1)) == 0 {
		goto f
	}
	if base.F64_gt(b, float64(0)) == 0 {
		goto f
	}
	aS = 0
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	G = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	if G == aS {
		goto P
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87]))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89]))) = aU + -1
	h = G
j:
	Fn2197(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = b
	aa = h
Q:
	return aa
K:
	if base.F64_eq(b, float64(0)) != 0 {
		y = float64(1)
		goto a
	}
	al = float64(0)
	if D != 0 {
		goto R
	}
	am = al
S:
	aO = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	F = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	if F == aO {
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89]))) = aQ + -1
	g = F
k:
	Fn2197(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = am
	Y = g
U:
	return Y
L:
	ak = c
	goto M
N:
	p = Fn2372(m, 16)
	a = m.M
	if p == 0 {
		aN = Fn4137(m)
		a = m.M
		W = aN
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 20182860
	V = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < V {
		f = p
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = V + 1
	f = p
	goto i
R:
	am = base.F64_copysign(al, c)
	goto S
T:
	r = Fn2372(m, 16)
	a = m.M
	if r == 0 {
		aR = Fn4137(m)
		a = m.M
		Y = aR
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 20182860
	X = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < X {
		g = r
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = X + 1
	g = r
	goto k
P:
	t = Fn2372(m, 16)
	a = m.M
	if t == 0 {
		aV = Fn4137(m)
		a = m.M
		aa = aV
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20182860
	Z = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < Z {
		h = t
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = Z + 1
	h = t
	goto j
u:
	ap = base.F64_neg(b)
	goto v
w:
	aq = ap
	goto x
s:
	v = Fn2372(m, 16)
	a = m.M
	if v == 0 {
		a1 = Fn4137(m)
		a = m.M
		ac = a1
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v+4))) = 20182860
	ab = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < ab {
		i = v
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = ab + 1
	i = v
	goto e
}
func Fn6063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, e, bs, L, j, ae, A, B, af, q, ag, ah, ai, aj, bt, bu int32
	var k, ak, al, am, bv, an, r, N, bw, ao, ap, C, aq, ar, D, as int32
	var at, au, E, bx, by, bz, bA, bB, av, bC, aw, bD, bE, ax, bF, bG int32
	var bH, bI, O, P, bJ, bK, F, ay, bL, bM, bN, az, g, aA, Q, aB int32
	var aC, bO, bP, aD, aE, d, aF, bQ, aG, aH, R, G, bR, aI, aJ, aK int32
	var aL, aM, bS, aN, bT, S, aO, s, t, b, aP, aQ, bU, bV, h, T int32
	var c, u, i, aR, aS, aT, v, l, aU, bW, U, V, aV, aW, aX, aY int32
	var w, H, aZ, W, a0, a1, a2, a3, x, a4, a5, a6, y, n, a7, bX int32
	var X, Y, a8, a9, ba, bb, z, I, bc, Z, bd, be, bf, bg, f int32
	var o, J, bh, bi, bj, aa, bk, bl, ab, p, K, bm, bn, bo, ac, bp int64
	var bq, ad int64
	_ = bM
	br = m.G0
	e = br - 64
	m.G0 = e
	if l3 == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	L = bs + l2
c:
	j = 0
	ae = Fn4244(m, l1, l2, j, l3, 20449068, j, 1, j, j, e+8)
	a = m.M
	if ae == j {
		f = j
		goto a
	}
	A = ae
	B = L
s:
	if B != 0 {
		goto t
	}
	af = 1
	O = af
	P = af
d:
	if O == 0 {
		goto u
	}
	if P != 0 {
		goto v
	}
u:
	bJ = 0
	bK = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bK, 17009833)
	a = m.M
	f = bJ
a:
	m.G0 = e + 64
	return f
r:
	if l1 == 0 {
		L = l2
		goto c
	}
	if 2 <= uint32(l2) {
		L = l2
		goto c
	}
	A = l1
	B = l2
	goto s
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ay == 20198044 {
		goto f
	}
	bL = Fn2627(m, ay, 20198044)
	a = m.M
	if bL != 0 {
		goto f
	}
	bM = Fn4136(m)
	a = m.M
	az = 0
w:
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = 0
	Q = *(*int32)(unsafe.Add(a, uint32(g+84)))
	aB = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Q&4 == aA {
		aE = aB
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+444)))
	bO = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bP = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aD = bO + bP
	aE = aB + aD<<2 + (aD+3)&-4 + 4
x:
	d = Fn4221(m, aE, (int32(uint32(Q)>>14)&1+base.B2i32(Q&24 != aA))<<3)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = g
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
y:
	Fn2197(m, d)
	a = m.M
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if bQ&4 == 0 {
		goto g
	}
	Fn1893(m, d, g)
	a = m.M
g:
	if d != 0 {
		goto z
	}
	aG = 0
	if F != 0 {
		f = aG
		goto a
	}
	Fn515(m, e+20)
	a = m.M
	f = aG
	goto a
t:
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	if q == 0 {
		ah = B
		goto h
	}
	ag = B + -1
	if ag != 0 {
		ah = ag
		goto h
	}
	k = 0
i:
	if q == 0 {
		goto j
	}
	if k != 0 {
		goto j
	}
	E = q
A:
	bx = *(*int32)(unsafe.Add(a, uint32(E+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&16 == 0 {
		goto B
	}
	bz = 0
	bA = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bA, 16904423)
	a = m.M
	f = bz
	goto a
h:
	ai = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ai == 0 {
		goto C
	}
	aj = 0
	bt = Fn2163(m, ai)
	a = m.M
	if bt < aj {
		f = aj
		goto a
	}
	if ah == 1 {
		k = 0
		goto i
	}
C:
	bu = *(*int32)(unsafe.Add(a, uint32(A+8)))
	k = bu
	goto i
j:
	ak = 0
	al = base.B2i32(k == ak)
	am = base.B2i32(q == ak)
	if q != 0 {
		O = am
		P = al
		goto d
	}
	if k == 0 {
		O = am
		P = al
		goto d
	}
	bv = 0
	an = *(*int32)(unsafe.Add(a, _consts[90]))
	r = Fn3052(m, 16955040)
	a = m.M
	if r != 0 {
		goto D
	}
	au = -1
E:
	if au < 0 {
		f = bv
		goto a
	}
	E = k
	goto A
D:
	N = 0
	bw = *(*int32)(unsafe.Add(a, _consts[91]))
	if an != 0 {
		goto F
	}
	ao = bw
G:
	ap = 0
	C = Fn3416(m, r, ao, 1, ap, ap)
	a = m.M
	if C != 0 {
		goto H
	}
	D = -1
b:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto k
	}
	Fn2144(m, r)
	a = m.M
k:
	au = D
	goto E
H:
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		D = N
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		D = N
		goto b
	}
	Fn2144(m, C)
	a = m.M
	D = N
	goto b
F:
	ao = an
	goto G
B:
	bB = *(*int32)(unsafe.Add(a, uint32(E+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bB+80)))
	if av != 0 {
		goto I
	}
	aw = 0
J:
	if aw == 0 {
		bD = 0
		bE = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, bE, 16951514)
		a = m.M
		f = bD
		goto a
	}
	ax = 0
	bF = Fn516(m, E, e+20, ax)
	a = m.M
	if bF == -1 {
		f = ax
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if bG < 2 {
		F = 0
		goto e
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn4116(m, bI, 16887575)
	a = m.M
	Fn515(m, e+20)
	a = m.M
	f = bH
	goto a
I:
	bC = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = base.B2i32(bC != 0)
	goto J
v:
	F = 1
	goto e
z:
	aH = d + 12
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	*(*uint8)(unsafe.Add(a, uint32(d+8))) = uint8(R)
	G = d + -8
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if bR == R {
		goto K
	}
	Fn2141(m, d, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bN = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	az = bN
	goto w
L:
	S = Fn12727(m, 64, 1)
	a = m.M
	if S == 0 {
		goto l
	}
	aO = 4
	s = Fn12727(m, aO, aO)
	a = m.M
	if s == 0 {
		goto m
	}
	t = Fn12722(m, 16)
	a = m.M
	if t == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int64)(unsafe.Add(a, uint32(s))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(s+8))) = 1167088121787636990
	b = t
N:
	*(*int32)(unsafe.Add(a, uint32(aH))) = b
	if b != 0 {
		goto O
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	if F != 0 {
		goto P
	}
	Fn515(m, e+20)
	a = m.M
P:
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	bV = Fn1132(m, bU)
	a = m.M
	f = bV
	goto a
K:
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+3836)))
	aK = aJ + 4
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	aM = d + -4
	bS = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL | bS&3
	aN = aI + 3824
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bT + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	goto L
l:
	b = 0
	goto N
m:
	Fn12725(m, S)
	a = m.M
	goto l
M:
	Fn12725(m, s)
	a = m.M
	goto m
O:
	if F != 0 {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if h < 2049 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, T)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	J = base.I64_extend_i32_u(i)
	if uint64(2305843009213693951-o) < uint64(J) {
		goto R
	}
	aR = 64
	bh = o & 63
	bi = 0
	aS = base.B2i32(bh == bi)
	aT = base.B2i32(o != bi) & aS
	if aT != 0 {
		goto S
	}
	v = base.I32_wrap_i64(bh)
T:
	l = aR - v
	if uint32(l) < uint32(i) {
		goto U
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto V
	}
	base.MemoryCopy(m, aU+v, u, i)
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(c))) = bW
	ab = o + J
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
R:
	if T != 0 {
		goto W
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn515(m, e+20)
	a = m.M
	f = d
	goto a
Q:
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	K = base.I64_extend_i32_u(h)
	if uint64(2305843009213693951-p) < uint64(K) {
		goto X
	}
	a4 = 64
	bm = p & 63
	bn = 0
	a5 = base.B2i32(bm == bn)
	a6 = base.B2i32(p != bn) & a5
	if a6 != 0 {
		goto Y
	}
	y = base.I32_wrap_i64(bm)
Z:
	n = a4 - y
	if uint32(n) < uint32(h) {
		goto aa
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto ab
	}
	base.MemoryCopy(m, a7+y, x, h)
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	ad = p + K
q:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
X:
	goto p
U:
	if v != 0 {
		goto ac
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS^aT != 0 {
		goto ad
	}
	Fn8114(m, V, U, 1)
	a = m.M
ad:
	bj = J & 63
	if bj == 0 {
		goto ae
	}
	aV = base.I32_wrap_i64(bj)
af:
	aW = i - aV
	Fn8114(m, V, u, int32(uint32(aW)>>6))
	a = m.M
	aX = aW & -64
	aY = i - aX
	if aY == 0 {
		goto ag
	}
	base.MemoryCopy(m, U, u+aX, aY)
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	ab = o + J
	goto o
S:
	v = aR
	goto T
ac:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto ah
	}
	base.MemoryCopy(m, w+v, u, l)
ah:
	aa = o + base.I64_extend_i32_u(l)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	aZ = u + l
	if aa == 0 {
		goto ai
	}
	Fn8114(m, H, w, 1)
	a = m.M
ai:
	W = i - l
	bk = base.I64_extend_i32_u(W)
	bl = bk & 63
	if bl == 0 {
		goto aj
	}
	a0 = base.I32_wrap_i64(bl)
ak:
	a1 = W - a0
	Fn8114(m, H, aZ, int32(uint32(a1)>>6))
	a = m.M
	a2 = a1 & -64
	a3 = W - a2
	if a3 == 0 {
		goto al
	}
	base.MemoryCopy(m, w, aZ+a2, a3)
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ab = aa + bk
	goto o
ae:
	aV = 64
	goto af
aj:
	a0 = 64
	goto ak
W:
	Fn4781(m, T)
	a = m.M
	goto p
aa:
	if y != 0 {
		goto am
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if a5^a6 != 0 {
		goto an
	}
	Fn8114(m, Y, X, 1)
	a = m.M
an:
	bo = K & 63
	if bo == 0 {
		goto ao
	}
	a8 = base.I32_wrap_i64(bo)
ap:
	a9 = h - a8
	Fn8114(m, Y, x, int32(uint32(a9)>>6))
	a = m.M
	ba = a9 & -64
	bb = h - ba
	if bb == 0 {
		goto aq
	}
	base.MemoryCopy(m, X, x+ba, bb)
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	ad = p + K
	goto q
Y:
	y = a4
	goto Z
am:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		goto ar
	}
	base.MemoryCopy(m, z+y, x, n)
ar:
	ac = p + base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	bc = x + n
	if ac == 0 {
		goto as
	}
	Fn8114(m, I, z, 1)
	a = m.M
as:
	Z = h - n
	bp = base.I64_extend_i32_u(Z)
	bq = bp & 63
	if bq == 0 {
		goto at
	}
	bd = base.I32_wrap_i64(bq)
au:
	be = Z - bd
	Fn8114(m, I, bc, int32(uint32(be)>>6))
	a = m.M
	bf = be & -64
	bg = Z - bf
	if bg == 0 {
		goto av
	}
	base.MemoryCopy(m, z, bc+bf, bg)
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ad = ac + bp
	goto q
ao:
	a8 = 64
	goto ap
at:
	bd = 64
	goto au
}
func Fn6077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, e, br, L, j, ae, A, B, af, r, ag, ah, ai, aj, bs, bt int32
	var k, ak, al, am, bu, an, s, N, bv, ao, ap, C, aq, ar, D, as int32
	var at, au, E, bw, bx, by, bz, bA, av, bB, aw, bC, bD, ax, bE, bF int32
	var bG, bH, O, P, F, ay, bI, bJ, bK, az, g, aA, Q, aB, aC, bL int32
	var bM, aD, aE, d, aF, bN, aG, aH, R, G, bO, aI, aJ, aK, aL, aM int32
	var bP, aN, bQ, S, l, t, b, aO, aP, bR, bS, h, T, c, u, i int32
	var aQ, aR, aS, v, n, aT, bT, U, V, aU, aV, aW, aX, w, H, aY int32
	var W, aZ, a0, a1, a2, x, a3, a4, a5, y, o, a6, bU, X, Y, a7 int32
	var a8, a9, ba, z, I, bb, Z, bc, bd, be, bf, bV, bW, f int32
	var p, J, bg, bh, bi, aa, bj, bk, ab, q, K, bl, bm, bn, ac, bo int64
	var bp, ad int64
	_ = bJ
	bq = m.G0
	e = bq - 64
	m.G0 = e
	if l3 == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	L = br + l2
c:
	j = 0
	ae = Fn4244(m, l1, l2, j, l3, 20449532, j, 1, j, j, e+8)
	a = m.M
	if ae == j {
		f = j
		goto a
	}
	A = ae
	B = L
s:
	if B != 0 {
		goto t
	}
	af = 1
	O = af
	P = af
d:
	if O == 0 {
		goto e
	}
	if P == 0 {
		goto e
	}
	F = 1
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ay == 20198044 {
		goto f
	}
	bI = Fn2627(m, ay, 20198044)
	a = m.M
	if bI != 0 {
		goto f
	}
	bJ = Fn4136(m)
	a = m.M
	az = 0
v:
	g = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = 0
	Q = *(*int32)(unsafe.Add(a, uint32(g+84)))
	aB = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Q&4 == aA {
		aE = aB
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+444)))
	bL = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aD = bL + bM
	aE = aB + aD<<2 + (aD+3)&-4 + 4
w:
	d = Fn4221(m, aE, (int32(uint32(Q)>>14)&1+base.B2i32(Q&24 != aA))<<3)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = g
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
x:
	Fn2197(m, d)
	a = m.M
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	if bN&4 == 0 {
		goto g
	}
	Fn1893(m, d, g)
	a = m.M
g:
	if d != 0 {
		goto y
	}
	aG = 0
	if F != 0 {
		f = aG
		goto a
	}
	Fn515(m, e+20)
	a = m.M
	f = aG
a:
	m.G0 = e + 64
	return f
r:
	if l1 == 0 {
		L = l2
		goto c
	}
	if 2 <= uint32(l2) {
		L = l2
		goto c
	}
	A = l1
	B = l2
	goto s
e:
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bW, 17009833)
	a = m.M
	f = bV
	goto a
t:
	r = *(*int32)(unsafe.Add(a, uint32(A)))
	if r == 0 {
		ah = B
		goto h
	}
	ag = B + -1
	if ag != 0 {
		ah = ag
		goto h
	}
	k = 0
i:
	if r == 0 {
		goto j
	}
	if k != 0 {
		goto j
	}
	E = r
z:
	bw = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw+87))))
	if bx&16 == 0 {
		goto A
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, bz, 16904423)
	a = m.M
	f = by
	goto a
h:
	ai = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if ai == 0 {
		goto B
	}
	aj = 0
	bs = Fn2163(m, ai)
	a = m.M
	if bs < aj {
		f = aj
		goto a
	}
	if ah == 1 {
		k = 0
		goto i
	}
B:
	bt = *(*int32)(unsafe.Add(a, uint32(A+8)))
	k = bt
	goto i
j:
	ak = 0
	al = base.B2i32(k == ak)
	am = base.B2i32(r == ak)
	if r != 0 {
		O = am
		P = al
		goto d
	}
	if k == 0 {
		O = am
		P = al
		goto d
	}
	bu = 0
	an = *(*int32)(unsafe.Add(a, _consts[90]))
	s = Fn3052(m, 16955040)
	a = m.M
	if s != 0 {
		goto C
	}
	au = -1
D:
	if au < 0 {
		f = bu
		goto a
	}
	E = k
	goto z
C:
	N = 0
	bv = *(*int32)(unsafe.Add(a, _consts[91]))
	if an != 0 {
		goto E
	}
	ao = bv
F:
	ap = 0
	C = Fn3416(m, s, ao, 1, ap, ap)
	a = m.M
	if C != 0 {
		goto G
	}
	D = -1
b:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto k
	}
	Fn2144(m, s)
	a = m.M
k:
	au = D
	goto D
G:
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		D = N
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		D = N
		goto b
	}
	Fn2144(m, C)
	a = m.M
	D = N
	goto b
E:
	ao = an
	goto F
A:
	bA = *(*int32)(unsafe.Add(a, uint32(E+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bA+80)))
	if av != 0 {
		goto H
	}
	aw = 0
I:
	if aw == 0 {
		bC = 0
		bD = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, bD, 16951514)
		a = m.M
		f = bC
		goto a
	}
	ax = 0
	bE = Fn516(m, E, e+20, ax)
	a = m.M
	if bE == -1 {
		f = ax
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 2 <= bF {
		goto J
	}
	F = 0
	goto u
H:
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = base.B2i32(bB != 0)
	goto I
J:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn4116(m, bH, 16887575)
	a = m.M
	Fn515(m, e+20)
	a = m.M
	f = bG
	goto a
y:
	aH = d + 12
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = R
	*(*uint8)(unsafe.Add(a, uint32(d+8))) = uint8(R)
	G = d + -8
	bO = *(*int32)(unsafe.Add(a, uint32(G)))
	if bO == R {
		goto K
	}
	Fn2141(m, d, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bK = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	az = bK
	goto v
L:
	S = Fn12727(m, 64, 1)
	a = m.M
	if S == 0 {
		goto l
	}
	l = Fn12727(m, 5, 4)
	a = m.M
	if l == 0 {
		goto m
	}
	t = Fn12722(m, 16)
	a = m.M
	if t == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int64)(unsafe.Add(a, uint32(l))) = -1167088121787636991
	*(*int32)(unsafe.Add(a, uint32(l+16))) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(l+8))) = 1167088121787636990
	b = t
N:
	*(*int32)(unsafe.Add(a, uint32(aH))) = b
	if b != 0 {
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto n
	}
	Fn2144(m, d)
	a = m.M
n:
	if F != 0 {
		goto P
	}
	Fn515(m, e+20)
	a = m.M
P:
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	bS = Fn1132(m, bR)
	a = m.M
	f = bS
	goto a
K:
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+3836)))
	aK = aJ + 4
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	aM = d + -4
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL | bP&3
	aN = aI + 3824
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bQ + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	goto L
l:
	b = 0
	goto N
m:
	Fn12725(m, S)
	a = m.M
	goto l
M:
	Fn12725(m, l)
	a = m.M
	goto m
O:
	if F != 0 {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if h < 2049 {
		goto Q
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, T)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	i = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p = *(*int64)(unsafe.Add(a, uint32(c)+8))
	J = base.I64_extend_i32_u(i)
	if uint64(2305843009213693951-p) < uint64(J) {
		goto R
	}
	aQ = 64
	bg = p & 63
	bh = 0
	aR = base.B2i32(bg == bh)
	aS = base.B2i32(p != bh) & aR
	if aS != 0 {
		goto S
	}
	v = base.I32_wrap_i64(bg)
T:
	n = aQ - v
	if uint32(n) < uint32(i) {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto V
	}
	base.MemoryCopy(m, aT+v, u, i)
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	ab = p + J
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ab
R:
	if T != 0 {
		goto W
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn515(m, e+20)
	a = m.M
	f = d
	goto a
Q:
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	K = base.I64_extend_i32_u(h)
	if uint64(2305843009213693951-q) < uint64(K) {
		goto X
	}
	a3 = 64
	bl = q & 63
	bm = 0
	a4 = base.B2i32(bl == bm)
	a5 = base.B2i32(q != bm) & a4
	if a5 != 0 {
		goto Y
	}
	y = base.I32_wrap_i64(bl)
Z:
	o = a3 - y
	if uint32(o) < uint32(h) {
		goto aa
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto ab
	}
	base.MemoryCopy(m, a6+y, x, h)
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	ad = q + K
q:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
X:
	goto p
U:
	if v != 0 {
		goto ac
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR^aS != 0 {
		goto ad
	}
	Fn8124(m, V, U, 1)
	a = m.M
ad:
	bi = J & 63
	if bi == 0 {
		goto ae
	}
	aU = base.I32_wrap_i64(bi)
af:
	aV = i - aU
	Fn8124(m, V, u, int32(uint32(aV)>>6))
	a = m.M
	aW = aV & -64
	aX = i - aW
	if aX == 0 {
		goto ag
	}
	base.MemoryCopy(m, U, u+aW, aX)
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	ab = p + J
	goto o
S:
	v = aQ
	goto T
ac:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto ah
	}
	base.MemoryCopy(m, w+v, u, n)
ah:
	aa = p + base.I64_extend_i32_u(n)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	aY = u + n
	if aa == 0 {
		goto ai
	}
	Fn8124(m, H, w, 1)
	a = m.M
ai:
	W = i - n
	bj = base.I64_extend_i32_u(W)
	bk = bj & 63
	if bk == 0 {
		goto aj
	}
	aZ = base.I32_wrap_i64(bk)
ak:
	a0 = W - aZ
	Fn8124(m, H, aY, int32(uint32(a0)>>6))
	a = m.M
	a1 = a0 & -64
	a2 = W - a1
	if a2 == 0 {
		goto al
	}
	base.MemoryCopy(m, w, aY+a1, a2)
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ab = aa + bj
	goto o
ae:
	aU = 64
	goto af
aj:
	aZ = 64
	goto ak
W:
	Fn4781(m, T)
	a = m.M
	goto p
aa:
	if y != 0 {
		goto am
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if a4^a5 != 0 {
		goto an
	}
	Fn8124(m, Y, X, 1)
	a = m.M
an:
	bn = K & 63
	if bn == 0 {
		goto ao
	}
	a7 = base.I32_wrap_i64(bn)
ap:
	a8 = h - a7
	Fn8124(m, Y, x, int32(uint32(a8)>>6))
	a = m.M
	a9 = a8 & -64
	ba = h - a9
	if ba == 0 {
		goto aq
	}
	base.MemoryCopy(m, X, x+a9, ba)
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	ad = q + K
	goto q
Y:
	y = a3
	goto Z
am:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto ar
	}
	base.MemoryCopy(m, z+y, x, o)
ar:
	ac = q + base.I64_extend_i32_u(o)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	bb = x + o
	if ac == 0 {
		goto as
	}
	Fn8124(m, I, z, 1)
	a = m.M
as:
	Z = h - o
	bo = base.I64_extend_i32_u(Z)
	bp = bo & 63
	if bp == 0 {
		goto at
	}
	bc = base.I32_wrap_i64(bp)
au:
	bd = Z - bc
	Fn8124(m, I, bb, int32(uint32(bd)>>6))
	a = m.M
	be = bd & -64
	bf = Z - be
	if bf == 0 {
		goto av
	}
	base.MemoryCopy(m, z, bb+be, bf)
av:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	ad = ac + bo
	goto q
ao:
	a7 = 64
	goto ap
at:
	bc = 64
	goto au
}
func Fn6092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, c, ao, u, g, B, l, n, C, i, D, E, F, G, ap, aq int32
	var h, H, I, J, ar, K, j, v, as, L, N, o, O, P, p, Q int32
	var R, S, q, at, au, av, aw, ax, T, ay, U, az, aA, V, aB, aC int32
	var aD, aE, w, x, r, aF, e, W, y, X, Y, aG, aH, Z, aa, b int32
	var ab, aI, ac, ad, s, aJ, ae, af, ag, ah, ai, aK, aj, aL, z, f int32
	var k, t, ak, al, aM, aN, am, A, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var d int32
	_, _ = aR, aT
	an = m.G0
	c = an - 64
	m.G0 = c
	if l3 == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	u = ao + l2
c:
	g = 0
	B = Fn4244(m, l1, l2, g, l3, 20450124, g, 1, g, g, c+8)
	a = m.M
	if B == g {
		d = g
		goto a
	}
	l = B
	n = u
p:
	if n != 0 {
		goto q
	}
	C = 1
	w = C
	x = C
d:
	if x == 0 {
		goto e
	}
	if w == 0 {
		goto e
	}
	r = 1
r:
	aF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	W = 0
	y = *(*int32)(unsafe.Add(a, uint32(e+84)))
	X = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if y&4 == W {
		aa = X
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+444)))
	aG = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	Z = aG + aH
	aa = X + Z<<2 + (Z+3)&-4 + 4
s:
	b = Fn4221(m, aa, (int32(uint32(y)>>14)&1+base.B2i32(y&24 != W))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
t:
	Fn2197(m, b)
	a = m.M
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if aI&4 == 0 {
		goto f
	}
	Fn1893(m, b, e)
	a = m.M
f:
	if b != 0 {
		goto u
	}
	ac = 0
	if r != 0 {
		d = ac
		goto a
	}
	Fn515(m, c+20)
	a = m.M
	d = ac
a:
	m.G0 = c + 64
	return d
o:
	if l1 == 0 {
		u = l2
		goto c
	}
	if 2 <= uint32(l2) {
		u = l2
		goto c
	}
	l = l1
	n = l2
	goto p
e:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aV, 17009833)
	a = m.M
	d = aU
	goto a
q:
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		E = n
		goto g
	}
	D = n + -1
	if D != 0 {
		E = D
		goto g
	}
	h = 0
h:
	if i == 0 {
		goto i
	}
	if h != 0 {
		goto i
	}
	q = i
v:
	at = *(*int32)(unsafe.Add(a, uint32(q+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+87))))
	if au&16 == 0 {
		goto w
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aw, 16904423)
	a = m.M
	d = av
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if F == 0 {
		goto x
	}
	G = 0
	ap = Fn2163(m, F)
	a = m.M
	if ap < G {
		d = G
		goto a
	}
	if E == 1 {
		h = 0
		goto h
	}
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l+8)))
	h = aq
	goto h
i:
	H = 0
	I = base.B2i32(h == H)
	J = base.B2i32(i == H)
	if i != 0 {
		w = I
		x = J
		goto d
	}
	if h == 0 {
		w = I
		x = J
		goto d
	}
	ar = 0
	K = *(*int32)(unsafe.Add(a, _consts[90]))
	j = Fn3052(m, 16955040)
	a = m.M
	if j != 0 {
		goto y
	}
	S = -1
z:
	if S < 0 {
		d = ar
		goto a
	}
	q = h
	goto v
y:
	v = 0
	as = *(*int32)(unsafe.Add(a, _consts[91]))
	if K != 0 {
		goto A
	}
	L = as
B:
	N = 0
	o = Fn3416(m, j, L, 1, N, N)
	a = m.M
	if o != 0 {
		goto C
	}
	p = -1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	S = p
	goto z
C:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		p = v
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		p = v
		goto b
	}
	Fn2144(m, o)
	a = m.M
	p = v
	goto b
A:
	L = K
	goto B
w:
	ax = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(ax+80)))
	if T != 0 {
		goto D
	}
	U = 0
E:
	if U == 0 {
		az = 0
		aA = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, aA, 16951514)
		a = m.M
		d = az
		goto a
	}
	V = 0
	aB = Fn516(m, q, c+20, V)
	a = m.M
	if aB == -1 {
		d = V
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 2 <= aC {
		goto F
	}
	r = 0
	goto r
D:
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	U = base.B2i32(ay != 0)
	goto E
F:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[92]))
	Fn4116(m, aE, 16887575)
	a = m.M
	Fn515(m, c+20)
	a = m.M
	d = aD
	goto a
u:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(ad)
	s = b + -8
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aJ == ad {
		goto G
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	z = Fn12727(m, 64, 1)
	a = m.M
	if z == 0 {
		goto k
	}
	f = Fn12727(m, 8, 4)
	a = m.M
	if f == 0 {
		goto l
	}
	k = Fn12722(m, 16)
	a = m.M
	if k == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	*(*int64)(unsafe.Add(a, uint32(f))) = 3926247204440088280
	*(*int64)(unsafe.Add(a, uint32(f+24))) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(f+16))) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(f+8))) = -644479594506691305
	t = k
J:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 28
	*(*int32)(unsafe.Add(a, uint32(b+16))) = t
	if t != 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	if al != 0 {
		goto m
	}
	Fn2144(m, b)
	a = m.M
m:
	if r != 0 {
		goto L
	}
	Fn515(m, c+20)
	a = m.M
L:
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	aN = Fn1132(m, aM)
	a = m.M
	d = aN
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	ai = b + -4
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aK&3
	aj = ae + 3824
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = s
	goto H
k:
	t = 0
	goto J
l:
	Fn12725(m, z)
	a = m.M
	goto k
I:
	Fn12725(m, f)
	a = m.M
	goto l
K:
	if r != 0 {
		d = b
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if am < 2049 {
		goto M
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, A)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = Fn8153(m, aO, aP, aQ)
	a = m.M
	if A != 0 {
		goto N
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn515(m, c+20)
	a = m.M
	d = b
	goto a
M:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = Fn8153(m, t, aS, am)
	a = m.M
	goto n
N:
	Fn4781(m, A)
	a = m.M
	goto n
}
func Fn6428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var z, A, f, d, S, T, U, b, V, B, g, C, j, D, W, k int32
	var E, X, l, Y, Z, aa, e, F, G, H, n, ab, ac, o, I, p int32
	var J, ad, q, K, h, r, L, s, N, ae, t, O, i, u, v, w int32
	var x, af, ag, P, Q, R, ah, y, ai, c int32
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 <= z {
		goto f
	}
	A = l2 + -1
	f = l7
	d = z
j:
	switch A {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3+d<<2)))
	b = U
g:
	if 127 < uint32(b) {
		goto m
	}
	if 1 <= f {
		goto n
	}
	return -1
a:
	return c
f:
	c = 0
	goto a
l:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d<<1))))
	b = T
	goto g
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d))))
	b = S
	goto g
h:
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = ah + Q
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	ai = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = ai + P
	if y < l5 {
		f = f + R
		d = y
		goto j
	}
	goto f
m:
	if 2 <= f {
		goto o
	}
	return -1
n:
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(b)
	B = 1
	P = B
	Q = B
	R = -1
	goto h
o:
	if 65535 < uint32(b) {
		goto p
	}
	g = int32(uint32(b)>>8) << 3
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	if C == 0 {
		goto b
	}
	j = b & 255
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))))
	if uint32(j) < uint32(D) {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[95]))))
	if uint32(W) < uint32(j) {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(C+(j-D)<<1))))
	if k == 65535 {
		goto b
	}
	E = 1
	if k != 65534 {
		i = k
		u = E
		goto d
	}
	X = base.B2i32(l5-d < 2)
	if l5-d < 2 {
		e = 0
		goto e
	}
	l = d + 1
	switch A {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3+l<<2)))
	e = aa
e:
	if b&65503 != 202 {
		goto c
	}
	if l5-d < 2 {
		goto c
	}
	if 65535 < uint32(e) {
		goto c
	}
	if e&65527 != 772 {
		goto c
	}
	F = 3
	G = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32(e)>>(uint(F)%32))|int32(uint32(b)>>4))&F<<1)+uint32(_consts[96]))))
	v = G
	w = 2
	x = int32(uint32(G) >> 8)
i:
	af = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(x)
	ag = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*uint8)(unsafe.Add(a, uint32(ag+1))) = uint8(v)
	P = 2
	Q = w
	R = -2
	goto h
d:
	v = i
	w = u
	x = int32(uint32(i) >> 8)
	goto i
p:
	h = 1
	if b&-65536 != 131072 {
		c = h
		goto a
	}
	r = int32(uint32(b)>>5) & 2040
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	if L == 0 {
		c = h
		goto a
	}
	s = b & 255
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[98]))))
	if uint32(s) < uint32(N) {
		c = h
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[99]))))
	if uint32(ae) < uint32(s) {
		c = h
		goto a
	}
	t = 1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(L+(s-N)<<(uint(t)%32)))))
	if O == 65535 {
		c = t
		goto a
	}
	i = O
	u = t
	goto d
b:
	n = 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	o = ac + g
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if I == 0 {
		c = n
		goto a
	}
	p = b & 255
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	if uint32(p) < uint32(J) {
		c = n
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	if uint32(ad) < uint32(p) {
		c = n
		goto a
	}
	q = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I+(p-J)<<(uint(q)%32)))))
	if K != 65535 {
		i = K
		u = q
		goto d
	}
	c = q
	goto a
r:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l3+l<<1))))
	e = Z
	goto e
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3+l))))
	e = Y
	goto e
c:
	if l8&1 != 0 {
		goto s
	}
	if X != 0 {
		return -2
	}
s:
	if b == 202 {
		goto t
	}
	H = -89
u:
	v = H
	w = E
	x = 136
	goto i
t:
	H = 102
	goto u
}
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ax, w, x, c, o, ay, az, S, aA, aB, e, y, aC, aD, z, T int32
	var d, A, v, p, f, q, aE, aF, U, aG, aH, g, B, aI, aJ, C int32
	var V, aK, r, aL, aM, W, aN, aO, h, D, aP, aQ, E, X, Y, aR int32
	var s, aS, aT, Z, aU, aV, i, F, aW, aX, G, aa, ab, aY, t, aZ int32
	var a0, ac, a1, a2, j, H, a3, a4, I, ad, a5, a6, a7, ae, u, a8 int32
	var a9, af, ba, bb, k, J, bc, bd, K, ag, ah, ai, aj, L, ak, al int32
	var N, be, O, am, an, P, ao, bf, ap, l, bg, bh, aq, bi, bj, n int32
	var Q, bk, bl, R, ar, as, at, bm, au, av, aw, b int32
	if !(1 <= l3) {
		return 0
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = l3
	x = ax
q:
	c = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if c < 0 {
		goto r
	}
	o = c & 255
	ay = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(ay) < uint32(o) {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	S = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < az-S {
		e = S
		goto c
	}
s:
	aA = Fn2996(m, l4, 1, o)
	a = m.M
	if 0 <= aA {
		goto t
	}
	T = -1
u:
	if T < 0 {
		goto v
	}
	as = 1
	at = -1
w:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = bm + as
	*(*int32)(unsafe.Add(a, uint32(l2))) = au
	av = 0
	aw = w + at
	if av < aw {
		w = aw
		x = au
		goto q
	}
	b = av
a:
	return b
r:
	if w != 1 {
		goto x
	}
	return -2
v:
	return -4
c:
	y = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aC + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(y+e<<2))) = o
	z = e
d:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = z + 1
	T = 0
	goto u
t:
	aB = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	e = aB
	goto c
z:
	*(*uint16)(unsafe.Add(a, uint32(y+e<<1))) = uint16(o)
	z = e
	goto d
y:
	*(*uint8)(unsafe.Add(a, uint32(y+e))) = uint8(o)
	aD = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	z = aD
	goto d
x:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if 4294967255 < uint32(c) {
		goto A
	}
	A = 1
	v = int32(uint32(c)>>2) & 31
	if uint32(v+-21) < 4294967276 {
		b = A
		goto a
	}
	p = int32(uint32(d&224)>>5) | c<<3&24
	if int32(base.Ui32(int32(-1023212797))>>(uint(p)%32))&1 != 0 {
		b = A
		goto a
	}
	if int32(base.Ui32(int32(-1073479679))>>(uint(d)%32))&1 != 0 {
		b = A
		goto a
	}
	f = d & 31
	if v != 1 {
		goto B
	}
	if p != 2 {
		goto C
	}
	if f != 1 {
		goto D
	}
	q = 12288
	aE = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aE) < uint32(q) {
		goto E
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aF-U {
		g = U
		goto e
	}
E:
	aG = Fn2996(m, l4, 1, q)
	a = m.M
	if 0 <= aG {
		goto F
	}
	V = -1
G:
	if !(0 <= V) {
		return -4
	}
b:
	as = 2
	at = -2
	goto w
A:
	ah = d & 255
	if 49 <= uint32(ah) {
		goto H
	}
	return 1
B:
	if p != 2 {
		goto I
	}
	ab = 1
	if f != ab {
		b = ab
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[100]))))
	t = aY | 12544
	aZ = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aZ) < uint32(t) {
		goto J
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a0-ac {
		j = ac
		goto f
	}
J:
	a1 = Fn2996(m, l4, 1, t)
	a = m.M
	if 0 <= a1 {
		goto K
	}
	ad = -1
L:
	if 0 <= ad {
		goto b
	}
	return -4
C:
	Y = 1
	if f != Y {
		b = Y
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[101]))))
	s = aR | 12544
	aS = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aS) < uint32(s) {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aT-Z {
		i = Z
		goto g
	}
M:
	aU = Fn2996(m, l4, 1, s)
	a = m.M
	if 0 <= aU {
		goto N
	}
	aa = -1
O:
	if 0 <= aa {
		goto b
	}
	return -4
D:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))))
	r = aK | 12544
	aL = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(aL) < uint32(r) {
		goto P
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < aM-W {
		h = W
		goto h
	}
P:
	aN = Fn2996(m, l4, 1, r)
	a = m.M
	if 0 <= aN {
		goto Q
	}
	X = -1
R:
	if 0 <= X {
		goto b
	}
	return -4
e:
	B = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aI + -1 {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(B+g<<2))) = q
	C = g
i:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = C + 1
	V = 0
	goto G
F:
	aH = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	g = aH
	goto e
T:
	*(*uint16)(unsafe.Add(a, uint32(B+g<<1))) = uint16(q)
	C = g
	goto i
S:
	*(*uint8)(unsafe.Add(a, uint32(B+g))) = uint8(q)
	aJ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	C = aJ
	goto i
h:
	D = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aP + -1 {
	case 0:
		goto U
	case 1:
		goto V
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+h<<2))) = r
	E = h
j:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = E + 1
	X = 0
	goto R
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	h = aO
	goto h
V:
	*(*uint16)(unsafe.Add(a, uint32(D+h<<1))) = uint16(r)
	E = h
	goto j
U:
	*(*uint8)(unsafe.Add(a, uint32(D+h))) = uint8(r)
	aQ = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	E = aQ
	goto j
g:
	F = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch aW + -1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(F+i<<2))) = s
	G = i
k:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = G + 1
	aa = 0
	goto O
N:
	aV = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	i = aV
	goto g
X:
	*(*uint16)(unsafe.Add(a, uint32(F+i<<1))) = uint16(s)
	G = i
	goto k
W:
	*(*uint8)(unsafe.Add(a, uint32(F+i))) = uint8(s)
	aX = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	G = aX
	goto k
I:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[103]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[104]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))))
	if f == 1 {
		goto Y
	}
	ae = a7
Z:
	u = a5*588 + a6*28 + ae&255 + 44032
	a8 = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(a8) < uint32(u) {
		goto aa
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	af = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < a9-af {
		k = af
		goto l
	}
aa:
	ba = Fn2996(m, l4, 1, u)
	a = m.M
	if 0 <= ba {
		goto ab
	}
	ag = -1
ac:
	if 0 <= ag {
		goto b
	}
	return -4
f:
	H = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch a3 + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(H+j<<2))) = t
	I = j
m:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = I + 1
	ad = 0
	goto L
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	j = a2
	goto f
ae:
	*(*uint16)(unsafe.Add(a, uint32(H+j<<1))) = uint16(t)
	I = j
	goto m
ad:
	*(*uint8)(unsafe.Add(a, uint32(H+j))) = uint8(t)
	a4 = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	I = a4
	goto m
Y:
	ae = 0
	goto Z
l:
	J = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bc + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(J+k<<2))) = u
	K = k
n:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = K + 1
	ag = 0
	goto ac
ab:
	bb = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	k = bb
	goto l
ag:
	*(*uint16)(unsafe.Add(a, uint32(J+k<<1))) = uint16(u)
	K = k
	goto n
af:
	*(*uint8)(unsafe.Add(a, uint32(J+k))) = uint8(u)
	bd = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	K = bd
	goto n
H:
	if uint32(c) <= 4294967262 {
		goto ah
	}
	ai = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(8455716865))>>(uint(base.I64_extend_i32_u(c+33)&255)%64)))&ai != 0 {
		b = ai
		goto a
	}
ah:
	if !(-111 <= base.I32_extend8_s(d)) {
		return 1
	}
	aj = 127
	if d&aj == aj {
		return 1
	}
	if c != -38 {
		goto ai
	}
	if uint32((d+95)&255) < 51 {
		b = 1
		goto a
	}
ai:
	L = 1
	if uint32(c) < 4294967264 {
		goto aj
	}
	ak = 105
ak:
	if uint32(ah) < 145 {
		goto al
	}
	al = -67
am:
	N = al + d
	be = base.B2i32(93 < uint32(N&255))
	O = base.I32_extend8_s(ak+c<<1+be) << 3
	am = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[106])))
	if am == 0 {
		b = L
		goto a
	}
	if 93 < uint32(N&255) {
		goto an
	}
	an = 33
ao:
	P = (an + N) & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[107]))))
	if uint32(P) < uint32(ao) {
		b = L
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[108]))))
	if uint32(bf) < uint32(P) {
		b = L
		goto a
	}
	ap = 1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(am+(P-ao)<<(uint(ap)%32)))))
	if l == 65534 {
		b = ap
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l4+12)))
	if uint32(bg) < uint32(l) {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l4+16)))
	aq = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	if 0 < bh-aq {
		n = aq
		goto o
	}
ap:
	bi = Fn2996(m, l4, 1, l)
	a = m.M
	if 0 <= bi {
		goto aq
	}
	ar = -1
ar:
	if 0 <= ar {
		goto b
	}
	return -4
aj:
	ak = 78
	goto ak
al:
	al = -49
	goto am
an:
	an = -61
	goto ao
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l4+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	switch bk + -1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Q+n<<2))) = l
	R = n
p:
	*(*int32)(unsafe.Add(a, uint32(l4+20))) = R + 1
	ar = 0
	goto ar
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	n = bj
	goto o
at:
	*(*uint16)(unsafe.Add(a, uint32(Q+n<<1))) = uint16(l)
	R = n
	goto p
as:
	*(*uint8)(unsafe.Add(a, uint32(Q+n))) = uint8(l)
	bl = *(*int32)(unsafe.Add(a, uint32(l4+20)))
	R = bl
	goto p
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, Q, b, R, s, S, T, f, t, u, g, d, U, V, W, X int32
	var j, Y, Z, aa, o, v, ab, w, ac, x, y, e, ad, z, ae, A int32
	var af, ag, B, C, D, ah, ai, k, aj, ak, al, am, h, an, E, F int32
	var G, ao, ap, aq, ar, i, as, H, at, au, I, av, J, aw, ax, ay int32
	var az, aA, aB, K, p, aC, aD, q, c, aE, l, L, N, n, O, P int32
	var aF, aG, aH, aI, aJ, aK, aL int64
	_, _, _ = ah, au, ay
	r = 0
	Q = m.G0
	b = Q - 160
	m.G0 = b
	if l3 == r {
		s = r
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	s = R
j:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	aF = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aF
	aG = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aG
	aH = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l1 == S {
		goto f
	}
	if l2 != 2 {
		goto f
	}
	if l3 == 0 {
		g = l1
		goto k
	}
f:
	f = 0
	t = 2
	u = Fn4244(m, l1, l2, f, l3, 20469568, t, t, f, f, b+128)
	a = m.M
	if u == f {
		c = f
		goto a
	}
	g = u
k:
	d = 0
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = Fn6812(m, U, b+64)
	a = m.M
	if V == d {
		c = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+4)))
	X = m.G0
	j = X - 16
	m.G0 = j
	Y = Fn1653(m, W, j+12)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Z == 0 {
		o = Y
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, aa, 16791302)
	a = m.M
	o = -1
l:
	m.G0 = j + 16
	if o != -1 {
		goto m
	}
	v = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if w == v {
		x = v
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = ac
n:
	if x != 0 {
		c = d
		goto a
	}
m:
	y = l2 + s + -2
	if y == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if e == 0 {
		goto g
	}
	if e == 20198636 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = *(*int32)(unsafe.Add(a, uint32(ad+48)))
	if z != 0 {
		goto o
	}
	A = 0
p:
	if A != 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, _consts[15]))
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	B = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	C = Fn12692(m, B, 46)
	a = m.M
	if C != 0 {
		goto r
	}
	D = B
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	ah = Fn4103(m, af, 16850624, b+32)
	a = m.M
	c = d
a:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2365(m, aE)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	Fn2144(m, l)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if n == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	if P != 0 {
		goto e
	}
	Fn2144(m, n)
	a = m.M
e:
	m.G0 = b + 160
	return c
c:
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	aA = 0
	aB = m.G0
	K = 16
	p = aB - K
	m.G0 = p
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	aD = Fn5018(m, aC, 16943127, 16897997, b)
	a = m.M
	m.G0 = p + K
	if aD < 0 {
		c = aA
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4764(m, q)
	a = m.M
	if q != 0 {
		goto t
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = 0
	av = *(*int32)(unsafe.Add(a, uint32(g+12)))
	J = Fn2163(m, av)
	a = m.M
	if J < I {
		c = I
		goto a
	}
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16943130
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 17053073
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16837780
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[117]))
	ay = Fn4103(m, ax, 16891180, b+16)
	a = m.M
	c = aw
	goto a
h:
	if y == 1 {
		goto c
	}
	goto g
q:
	ai = m.G0
	k = ai - 16
	m.G0 = k
	aj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aj != 20150792 {
		goto u
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[91]))
	am = Fn3418(m, al, 16860708, 1)
	a = m.M
	if am != 0 {
		i = ak
		goto b
	}
u:
	h = Fn507(m, e)
	a = m.M
	if h != 0 {
		goto v
	}
	i = 0
b:
	m.G0 = k + 16
	if i == 0 {
		c = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if as == -2 {
		goto h
	}
	H = 17063712
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 16946598
	at = *(*int32)(unsafe.Add(a, _consts[117]))
	au = Fn4103(m, at, 16891180, b+48)
	a = m.M
	c = d
	goto a
o:
	ae = *(*int32)(unsafe.Add(a, uint32(z+132)))
	A = base.B2i32(ae != 0)
	goto p
r:
	D = C + 1
	goto s
v:
	an = Fn1653(m, h, k+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if !(G < 1) {
		ao = 0
		ap = *(*int32)(unsafe.Add(a, _consts[40]))
		Fn4116(m, ap, 16890969)
		a = m.M
		i = ao
		goto b
	}
	if !(-1 < G) {
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[40]))
		Fn4116(m, ar, 16891150)
		a = m.M
		i = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+156))) = an
	i = 1
	goto b
w:
	c = 20198636
	goto a
t:
	Fn4781(m, q)
	a = m.M
	goto w
}
func Fn7187(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, B, C, al, am, an, D, E, F, ao, G, f, H, I, l int32
	var J, n, K, L, N, O, o, P, Q, R, ap, g, p, aq, q, S int32
	var T, U, V, h, r, W, X, Y, Z, aa, ar, ab, ac, s, ad, ae int32
	var d, c, e, b, af, ag, ah, t, u, v, i, j, k, w, x, ai int32
	var aj, ak, y int32
	_ = an
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z == 0 {
		goto a
	}
	A = l0 + 36
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		goto f
	}
	C = Fn2362(m, 264)
	a = m.M
	if C == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = al
	r = C
h:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = r
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	W = l0 + 20
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = 133143986208
	Y = l0 + 12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = r
	aa = l0 + 28
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ar + 1
	ab = Z + X<<2 + 4
	ac = 64 - X
	if ac < h {
		goto i
	}
	s = h
j:
	ad = l0 + 40
	ae = l0 + 36
	d = ab
	c = h - s
	e = ab + s<<2
	b = Z
b:
	if d == e {
		goto k
	}
	v = d
	i = c
	j = e
	k = b
l:
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(v)))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		d = w
		c = i
		e = j
		b = k
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aj
	if aj != 0 {
		d = w
		c = i
		e = j
		b = k
		goto b
	}
	Fn2144(m, x)
	a = m.M
	d = w
	c = i
	e = j
	b = k
	goto b
a:
	return 0
d:
	F = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ao + 88
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if f == F {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	l = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J == 0 {
		goto a
	}
	n = l0 + 24
	K = l0 + 28
	L = l0 + 16
	N = l0 + 36
	O = J
m:
	o = -1
	P = O + o
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	R = Q + o
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	p = *(*int32)(unsafe.Add(a, uint32(g+Q<<2+4)))
	if o < R {
		goto n
	}
	if P == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(N)))
	if 15 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0+40+q<<2))) = g
q:
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	S = 63
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = S
n:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto e
	}
	Fn2144(m, p)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if V != 0 {
		O = V
		goto m
	}
	goto a
f:
	D = B + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0+D<<2+40)))
	if E != 0 {
		h = z
		r = E
		goto h
	}
	goto d
g:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn1132(m, am)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 32
	S = 31
	goto r
p:
	Fn2365(m, g)
	a = m.M
	goto q
i:
	s = ac
	goto j
s:
	ak = l0 + 36
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 15 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(ad+y<<2))) = b
	return 0
k:
	if c == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+260)))
	ag = af + 4
	ah = 64
	if c < ah {
		goto u
	}
	t = ah
v:
	u = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 15 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ad+u<<2))) = b
x:
	v = ag
	i = c - t
	j = ag + t<<2
	k = af
	goto l
u:
	t = c
	goto v
w:
	Fn2365(m, b)
	a = m.M
	goto x
t:
	Fn2365(m, b)
	a = m.M
	return 0
}
func Fn7197(m *base.Module, l0 int32) int32 {
	a := m.M
	var at, d, E, g, F, au, h, av, k, aw, G, H, l, I, J, ax int32
	var n, ay, K, az, aA, aB, aC, o, p, L, q, N, f, aD, b, O int32
	var P, Q, aE, aF, R, S, T, U, r, V, s, W, X, aG, aH, aI int32
	var t, Y, i, u, Z, aJ, aK, aa, ab, ac, ad, aL, ae, af, ag, ah int32
	var aM, aN, v, ai, aO, w, aP, aQ, e, x, j, y, z, aj, ak, al int32
	var A, am, aR, an, B, C, ao, aS, ap, aT, aU, aV, aq, aW, aX, ar int32
	var as, D, c int32
	_, _, _ = aC, aF, aX
	at = m.G0
	d = at - 32
	m.G0 = d
	E = l0 + 4
	g = *(*int32)(unsafe.Add(a, uint32(E)))
	F = 20480516
	au = m.G0
	h = au - 16
	m.G0 = h
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if av&2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+448)))
	if k == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if aw == F {
		o = k
		goto e
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(g+172)))
	H = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if H < 2 {
		goto d
	}
	l = G + 20
	I = H + -1
k:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J+85))))
	if ax&2 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(J+448)))
	if n == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if ay == F {
		o = n
		goto e
	}
f:
	K = I + -1
	if K != 0 {
		l = l + 4
		I = K
		goto k
	}
d:
	az = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	aC = Fn4103(m, aB, 16923199, h)
	a = m.M
	o = aA
e:
	m.G0 = h + 16
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	L = *(*int32)(unsafe.Add(a, uint32(o+12)))
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	if p != q {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = 0
	aD = *(*int32)(unsafe.Add(a, uint32(q+152)))
	b = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, q, f)
	a = m.M
	if b == f {
		c = f
		goto a
	}
	O = b + 36
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		goto m
	}
	Q = Fn2362(m, 264)
	a = m.M
	if Q != 0 {
		r = Q
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = Fn1132(m, aE)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		c = f
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U == 0 {
		D = b
		goto b
	}
	c = f
a:
	m.G0 = d + 32
	return c
h:
	c = 0
	goto a
b:
	Fn2144(m, D)
	a = m.M
	goto h
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if -1 < ah {
		goto o
	}
	aM = Fn862(m, p, l0)
	a = m.M
	e = aM
p:
	if e == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = *(*int32)(unsafe.Add(a, uint32(L)))
	if x != j {
		goto q
	}
	c = e
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(b+28))) = -4294967296
	V = b + 20
	*(*int64)(unsafe.Add(a, uint32(V))) = 133143986208
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s
	*(*int32)(unsafe.Add(a, uint32(b+104))) = s
	*(*int32)(unsafe.Add(a, uint32(b+36))) = s
	W = 32
	X = b + W
	aG = *(*int32)(unsafe.Add(a, uint32(l0+W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	if 1 <= N {
		goto r
	}
	c = b
	goto a
m:
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = R
	S = *(*int32)(unsafe.Add(a, uint32(b+R<<2+40)))
	if S != 0 {
		r = S
		goto g
	}
	goto n
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int64)(unsafe.Add(a, uint32(V))) = 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = aH
	Y = N
	i = aI
s:
	u = *(*int32)(unsafe.Add(a, uint32(i+t<<2+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Z + 1
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = Fn7208(m, b, u, aJ)
	a = m.M
	if -1 < aK {
		goto u
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		c = aa
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac == 0 {
		D = b
		goto b
	}
	c = aa
	goto a
v:
	c = b
	goto a
u:
	ad = t + 1
	if ad != 64 {
		ae = ad
		af = i
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+260)))
	ae = 0
	af = aL
w:
	ag = Y + -1
	if ag != 0 {
		t = ae
		Y = ag
		i = af
		goto s
	}
	goto v
o:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	v = 16
	ai = d + v
	aO = m.G0
	w = aO - v
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	aQ = Fn868(m, aP, p, 16890628, ai)
	a = m.M
	m.G0 = w + v
	e = aQ
	goto p
q:
	y = *(*int32)(unsafe.Add(a, uint32(x+172)))
	if y != 0 {
		goto x
	}
	z = x
y:
	if z != j {
		goto z
	}
	C = 1
i:
	if C != 0 {
		c = e
		goto a
	}
	ao = 4
	aS = *(*int32)(unsafe.Add(a, uint32(e+ao)))
	ap = 12
	aT = *(*int32)(unsafe.Add(a, uint32(aS+ap)))
	aU = *(*int32)(unsafe.Add(a, uint32(l0+ao)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+ap)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aT
	aq = 0
	aW = *(*int32)(unsafe.Add(a, _consts[15]))
	aX = Fn4103(m, aW, 16850289, d)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		c = aq
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		c = aq
		goto a
	}
	D = e
	goto b
c:
	C = B
	goto i
x:
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if al < 1 {
		B = ak
		goto c
	}
	A = y + 16
	am = al
A:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR == j {
		goto B
	}
	an = am + -1
	if an == 0 {
		B = ak
		goto c
	}
	A = A + 4
	am = an
	goto A
C:
	B = base.B2i32(j == 20217688)
	goto c
z:
	aj = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if aj != 0 {
		z = aj
		goto y
	}
	goto C
B:
	C = 1
	goto i
}
func Fn7351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bS, U, al, bT, bU, o, bV, bW, bX, aG, bY, bZ, b0, b1, V, b2 int32
	var aH, aI, aJ, aK, b3, am, an, aL, b4, W, aM, aN, b5, aO, X, ao int32
	var b6, aP, b7, aQ, Y, u, aR, Z, aa, b8, b9, aS, r, aT, aU, aV int32
	var aW, ap, aX, ca, aY, cb, b, ab, aq, ar, cc, aZ, a0, a1, ac, v int32
	var a2, k, cd, B, C, a3, ce, D, a4, a5, E, cf, F, a6, a7, G int32
	var cg, H, a8, a9, I, ch, ba, p, g, h, ci, ad, as, cj, bb, bc int32
	var bd, at, au, ae, w, x, af, be, ck, bf, av, bg, e, cl, cm, cn int32
	var co, cp, s, bh, cq, bi, J, aw, c, cr, cs, bj, ct, bk, ax, cu int32
	var cv, ay, bl, bm, bn, bo, bp, cw, cx, cy, cz, bq, br, ag, y, l int32
	var cA, K, L, bs, cB, N, bt, bu, O, cC, P, bv, bw, Q, cD, R int32
	var bx, by, S, cE, bz, q, i, j, cF, ah, az, cG, bA, bB, bC, aA int32
	var aB, ai, z, A, aj, bD, cH, bE, aC, bF, f, cI, cJ, cK, cL, cM int32
	var t, bG, cN, bH, T, aD, d, cO, cP, bI, cQ, bJ, aE, cR, cS, aF int32
	var bK, bL, bM, bN, ak, bO, bP, bQ, bR, n int32
	_ = cz
	bS = m.G0
	U = bS - 16
	m.G0 = U
	if uint32(l2) < 2 {
		goto C
	}
	al = 0
	bT = Fn4245(m, 16844021, l2, al, 1)
	a = m.M
	if bT == al {
		n = al
		goto a
	}
C:
	if 1 <= l2 {
		goto D
	}
	o = 20198636
E:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if bV != 0 {
		goto F
	}
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, bX, 17015398)
	a = m.M
	n = bW
a:
	m.G0 = U + 16
	return n
D:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = bU
	goto E
F:
	aG = *(*int32)(unsafe.Add(a, uint32(o+4)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if bY&1 == 0 {
		goto G
	}
	if o != 0 {
		goto H
	}
	Fn4147(m, 16960771, 714)
	a = m.M
p:
	aO = -1
I:
	X = aO
q:
	if X != -1 {
		Y = X
		goto j
	}
	ao = 0
	b6 = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = *(*int32)(unsafe.Add(a, uint32(b6+88)))
	if aP == ao {
		aQ = ao
		goto J
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aQ = b7
J:
	if aQ == 0 {
		Y = -1
		goto j
	}
	n = ao
	goto a
e:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bQ {
		n = u
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	if bR != 0 {
		n = u
		goto a
	}
	Fn2144(m, b)
	a = m.M
	n = u
	goto a
r:
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bP
	if bP != 0 {
		goto e
	}
	Fn2144(m, ak)
	a = m.M
	goto e
b:
	n = b
	goto a
K:
	bq = l0 + 12
	br = aq
	ag = ab
	y = aZ
L:
	l = br - ag
	if l == 0 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	K = cA + ag
	L = K + 16
	bs = 0
	if L&3 == bs {
		goto s
	}
	if l == 0 {
		goto s
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cB != 10 {
		goto M
	}
	z = L
	A = l
f:
	aj = z
	bD = A
N:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cH != 10 {
		goto O
	}
	aC = aj
P:
	if aC == 0 {
		f = l
		goto Q
	}
	bF = aC - L + 1
	if bF == 0 {
		goto b
	}
	f = bF
Q:
	*(*int32)(unsafe.Add(a, uint32(bq))) = f + ag
	if -1 < f {
		goto R
	}
	cI = 0
	cJ = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cJ, 16907759)
	a = m.M
	d = cI
g:
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+84)))
	if cP&33554432 == 0 {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
S:
	cQ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bJ = b + 8
	aE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if cQ <= aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aE + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cR+aE<<2))) = d
	aF = 0
u:
	if aF == -1 {
		ak = d
		goto r
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto v
	}
	Fn2144(m, d)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(bq)))
	bN = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bM < bN {
		br = bN
		ag = bM
		y = y + f
		goto L
	}
	goto b
U:
	cw = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cw
	cx = 0
	cy = *(*int32)(unsafe.Add(a, _consts[15]))
	cz = Fn4103(m, cy, 17046424, U)
	a = m.M
	n = cx
	goto a
j:
	u = 0
	aR = 0
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	if aa == aR {
		goto V
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[52]))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[53]))) = b9 + -1
	Fn2197(m, aa)
	a = m.M
	r = aa
W:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = 0
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+3836)))
	aV = aU + 4
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	ap = r + -8
	*(*int32)(unsafe.Add(a, uint32(aW))) = ap
	aX = r + -4
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW | ca&3
	*(*int32)(unsafe.Add(a, uint32(r+16))) = u
	*(*int32)(unsafe.Add(a, uint32(r+8))) = u
	aY = aT + 3824
	cb = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cb + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV))) = ap
	b = r
X:
	if b == 0 {
		n = u
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aq <= ab {
		goto b
	}
	ar = l0 + 8
	cc = *(*int32)(unsafe.Add(a, uint32(ar)))
	aZ = cc + ab + 16
	if Y < 1 {
		goto K
	}
	a0 = l0 + 12
	a1 = aq
	ac = ab
	v = aZ
	a2 = 0
Y:
	k = a1 - ac
	if k == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ar)))
	B = cd + ac
	C = B + 16
	a3 = 0
	if C&3 == a3 {
		goto w
	}
	if k == 0 {
		goto w
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ce != 10 {
		goto Z
	}
	w = C
	x = k
h:
	af = w
	be = x
aa:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ck != 10 {
		goto ab
	}
	av = af
ac:
	if av == 0 {
		e = k
		goto ad
	}
	bg = av - C + 1
	if bg == 0 {
		goto b
	}
	e = bg
ad:
	*(*int32)(unsafe.Add(a, uint32(a0))) = e + ac
	if -1 < e {
		goto ae
	}
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, cm, 16907759)
	a = m.M
	c = cl
i:
	if c == 0 {
		goto e
	}
	if c == 0 {
		goto x
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+84)))
	if cs&33554432 == 0 {
		goto x
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bj + 1
af:
	ct = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bk = b + 8
	ax = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ct <= ax {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ax + 1
	cu = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(cu+ax<<2))) = c
	ay = 0
y:
	if ay == -1 {
		ak = c
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto z
	}
	Fn2144(m, c)
	a = m.M
z:
	bn = e + a2
	if Y <= bn {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(a0)))
	bp = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bo < bp {
		a1 = bp
		ac = bo
		v = v + e
		a2 = bn
		goto Y
	}
	goto b
G:
	if o != 20198636 {
		goto U
	}
	Y = -1
	goto j
H:
	bZ = *(*int32)(unsafe.Add(a, uint32(o+4)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+87))))
	if b0&1 == 0 {
		b1 = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, b1, 16951298)
		a = m.M
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if !(15 < uint32(V)) {
		b2 = *(*int32)(unsafe.Add(a, uint32(o+12)))
		X = b2 * (1 - V&3)
		goto q
	}
	aH = 3
	aI = int32(uint32(V) >> (uint(aH) % 32))
	aJ = V & aH
	aK = aI<<2 + o
	b3 = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	am = b3
	an = aK + 4
	aL = aI + -1
ah:
	if 3 < uint32(am) {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(an)))
	W = b4 | am<<30
	aM = aL + -1
	if 0 < aM {
		am = W
		an = an + -4
		aL = aM
		goto ah
	}
	if W < 0 {
		goto ai
	}
	X = W * (1 - aJ)
	goto q
k:
	b5 = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, b5, 16803312)
	a = m.M
	goto p
ai:
	if uint32(aJ) < 2 {
		goto k
	}
	aN = -2147483648
	if W == aN {
		aO = aN
		goto I
	}
	goto k
aj:
	b = aR
	goto X
V:
	aS = Fn4220(m, 20187664)
	a = m.M
	if aS == 0 {
		goto aj
	}
	r = aS
	goto W
l:
	av = 0
	goto ac
c:
	if p == 0 {
		goto l
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ci == 10 {
		au = g
		ae = h
		goto A
	}
	if uint32(h) < 4 {
		au = g
		ae = h
		goto A
	}
	ad = g
	as = h
ak:
	cj = *(*int32)(unsafe.Add(a, uint32(ad)))
	bb = cj ^ 168430090
	bc = -2139062144
	if (16843008-bb|bb)&bc != bc {
		w = ad
		x = as
		goto h
	}
	bd = ad + 4
	at = as + -4
	if 3 < uint32(at) {
		ad = bd
		as = at
		goto ak
	}
	au = bd
	ae = at
A:
	if ae == 0 {
		goto l
	}
	w = au
	x = ae
	goto h
w:
	p = base.B2i32(k != a3)
	g = C
	h = k
	goto c
Z:
	D = k + -1
	a4 = 0
	a5 = base.B2i32(D != a4)
	E = B + 17
	if E&3 == a4 {
		p = a5
		g = E
		h = D
		goto c
	}
	if D == 0 {
		p = a5
		g = E
		h = D
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cf == 10 {
		w = E
		x = D
		goto h
	}
	F = k + -2
	a6 = 0
	a7 = base.B2i32(F != a6)
	G = B + 18
	if G&3 == a6 {
		p = a7
		g = G
		h = F
		goto c
	}
	if F == 0 {
		p = a7
		g = G
		h = F
		goto c
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cg == 10 {
		w = G
		x = F
		goto h
	}
	H = k + -3
	a8 = 0
	a9 = base.B2i32(H != a8)
	I = B + 19
	if I&3 == a8 {
		p = a9
		g = I
		h = H
		goto c
	}
	if H == 0 {
		p = a9
		g = I
		h = H
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ch == 10 {
		w = I
		x = H
		goto h
	}
	ba = k + -4
	p = base.B2i32(ba != 0)
	g = B + 20
	h = ba
	goto c
ab:
	bf = be + -1
	if bf != 0 {
		af = af + 1
		be = bf
		goto aa
	}
	goto l
ae:
	if v == 0 {
		goto al
	}
	if e == 1 {
		cn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
		c = cn*24 + 20268852
		goto i
	}
al:
	if e == 0 {
		c = 20268832
		goto i
	}
	if !(uint32(e) < 2147483631) {
		co = 0
		cp = *(*int32)(unsafe.Add(a, _consts[40]))
		Fn4116(m, cp, 16928966)
		a = m.M
		c = co
		goto i
	}
	s = Fn2372(m, e+17)
	a = m.M
	if s == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s+4))) = 20154224
	bh = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < bh {
		goto an
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = bh + 1
an:
	Fn2197(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(s+8))) = e
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(s+e+16))) = uint8(cq)
	J = s
ao:
	if v == 0 {
		aw = J
		goto m
	}
	if e == 0 {
		aw = J
		goto m
	}
	base.MemoryCopy(m, J+16, v, e)
	c = J
	goto i
m:
	c = aw
	goto i
am:
	bi = Fn4137(m)
	a = m.M
	if bi != 0 {
		J = bi
		goto ao
	}
	aw = 0
	goto m
x:
	Fn4147(m, 16960581, 569)
	a = m.M
	ay = -1
	goto y
ag:
	cv = Fn1566(m, b, c)
	a = m.M
	ay = cv
	goto y
n:
	aC = 0
	goto P
d:
	if q == 0 {
		goto n
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cF == 10 {
		aB = i
		ai = j
		goto B
	}
	if uint32(j) < 4 {
		aB = i
		ai = j
		goto B
	}
	ah = i
	az = j
ap:
	cG = *(*int32)(unsafe.Add(a, uint32(ah)))
	bA = cG ^ 168430090
	bB = -2139062144
	if (16843008-bA|bA)&bB != bB {
		z = ah
		A = az
		goto f
	}
	bC = ah + 4
	aA = az + -4
	if 3 < uint32(aA) {
		ah = bC
		az = aA
		goto ap
	}
	aB = bC
	ai = aA
B:
	if ai == 0 {
		goto n
	}
	z = aB
	A = ai
	goto f
s:
	q = base.B2i32(l != bs)
	i = L
	j = l
	goto d
M:
	N = l + -1
	bt = 0
	bu = base.B2i32(N != bt)
	O = K + 17
	if O&3 == bt {
		q = bu
		i = O
		j = N
		goto d
	}
	if N == 0 {
		q = bu
		i = O
		j = N
		goto d
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cC == 10 {
		z = O
		A = N
		goto f
	}
	P = l + -2
	bv = 0
	bw = base.B2i32(P != bv)
	Q = K + 18
	if Q&3 == bv {
		q = bw
		i = Q
		j = P
		goto d
	}
	if P == 0 {
		q = bw
		i = Q
		j = P
		goto d
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cD == 10 {
		z = Q
		A = P
		goto f
	}
	R = l + -3
	bx = 0
	by = base.B2i32(R != bx)
	S = K + 19
	if S&3 == bx {
		q = by
		i = S
		j = R
		goto d
	}
	if R == 0 {
		q = by
		i = S
		j = R
		goto d
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if cE == 10 {
		z = S
		A = R
		goto f
	}
	bz = l + -4
	q = base.B2i32(bz != 0)
	i = K + 20
	j = bz
	goto d
O:
	bE = bD + -1
	if bE != 0 {
		aj = aj + 1
		bD = bE
		goto N
	}
	goto n
R:
	if y == 0 {
		goto aq
	}
	if f == 1 {
		cK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
		d = cK*24 + 20268852
		goto g
	}
aq:
	if f == 0 {
		d = 20268832
		goto g
	}
	if !(uint32(f) < 2147483631) {
		cL = 0
		cM = *(*int32)(unsafe.Add(a, _consts[40]))
		Fn4116(m, cM, 16928966)
		a = m.M
		d = cL
		goto g
	}
	t = Fn2372(m, f+17)
	a = m.M
	if t == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t+4))) = 20154224
	bG = *(*int32)(unsafe.Add(a, _consts[118]))
	if 1073741823 < bG {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[118])) = bG + 1
as:
	Fn2197(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(t+8))) = f
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(t+f+16))) = uint8(cN)
	T = t
at:
	if y == 0 {
		aD = T
		goto o
	}
	if f == 0 {
		aD = T
		goto o
	}
	base.MemoryCopy(m, T+16, y, f)
	d = T
	goto g
o:
	d = aD
	goto g
ar:
	bH = Fn4137(m)
	a = m.M
	if bH != 0 {
		T = bH
		goto at
	}
	aD = 0
	goto o
t:
	Fn4147(m, 16960581, 569)
	a = m.M
	aF = -1
	goto u
T:
	cS = Fn1566(m, b, d)
	a = m.M
	aF = cS
	goto u
}
func Fn7515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, aT, I, d, r, J, aU, f, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, j, K, L, b, N, v, w, bb int32
	var bc, bd, c, g, O, P, Q, R, S, x, be, bf, T, bg, bh, bi int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, bj, ae, af, bk, bl, ag int32
	var ah, ai, bm, aj, bn, bo, ak, al, bp, am, bq, an, y, ao, br, ap int32
	var bs, e, aq, ar, s, h, z, bt, as, at, l, au, bu, A, bv, bw int32
	var av, aw, ax, ay, bx, az, aA, aB, n, aC, by, t, u, B, i, C int32
	var aD, aE, o, aF, bz, aG, bA, bB, bC, bD, p, q, aH, bE, bF, D int32
	var bG, aI, bH, aJ, aK, bI, aL, aM, bJ, E, aN, bK, aO, aP, F, bL int32
	var aQ, G, aR, aS, k int32
	_, _, _, _, _ = aZ, a4, a9, bv, bB
	H = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if H == 0 {
		goto t
	}
	aT = Fn7435(m, H, l1, 1)
	a = m.M
	d = aT
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if r != 0 {
		goto u
	}
	b = d
d:
	N = -1
	if b == 0 {
		k = N
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if v <= w^2147483647 {
		goto v
	}
	bb = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, bb, 16929098)
	a = m.M
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aQ {
		k = N
		goto a
	}
	G = -1
	aR = aQ + G
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	if aR != 0 {
		k = G
		goto a
	}
	aS = G
w:
	Fn2144(m, b)
	a = m.M
	k = aS
a:
	return k
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		d = l1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
	d = l1
	goto g
u:
	J = 20302516
	aU = m.G0
	f = aU - 48
	m.G0 = f
	aV = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+87))))
	if aW&16 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[15]))
	aZ = Fn4103(m, aY, 16974082, f)
	a = m.M
	j = aX
e:
	m.G0 = f + 48
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = j
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = j
		goto d
	}
	Fn2144(m, d)
	a = m.M
	b = j
	goto d
x:
	a0 = *(*int32)(unsafe.Add(a, _consts[119]))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+87))))
	if a1&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
		a2 = 0
		a3 = *(*int32)(unsafe.Add(a, _consts[15]))
		a4 = Fn4103(m, a3, 16974082, f+16)
		a = m.M
		j = a2
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+87))))
	if a6&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
		a7 = 0
		a8 = *(*int32)(unsafe.Add(a, _consts[15]))
		a9 = Fn4103(m, a8, 16974082, f+32)
		a = m.M
		j = a7
		goto e
	}
	ba = Fn3185(m, d, J, r, -1)
	a = m.M
	j = ba
	goto e
v:
	bc = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if bc != 2 {
		t = v
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if bd != v {
		goto y
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g != 0 {
		goto z
	}
	y = 0
i:
	if y == 0 {
		goto j
	}
	goto b
k:
	bL = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, bL, 16929141)
	a = m.M
	goto b
j:
	aM = l0 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	E = bJ + w
	*(*int32)(unsafe.Add(a, uint32(aM))) = E
	aN = l0 + 16
	bK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if E <= bK {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = E
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aO {
		k = 0
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	F = 0
	if aP == F {
		aS = F
		goto w
	}
	k = F
	goto a
h:
	u = t + w
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u <= B {
		p = t
		q = B
		goto f
	}
	i = u + 1
	if i < 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(C)>>1)) <= uint32(i) {
		goto B
	}
	o = u + 2
l:
	if 1073741823 < uint32(o) {
		goto k
	}
	aF = l0 + 8
	bz = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = Fn2364(m, bz, o<<2)
	a = m.M
	if aG != 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, _consts[1]))
	bB = Fn1132(m, bA)
	a = m.M
	goto b
y:
	ao = l0 + 24
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	if br == 1 {
		n = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	ap = l0 + 28
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = Fn3012(m, bs)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	ar = -1
	if e == aq {
		n = ar
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(e+8)))
	h = s + 1
	if h < 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(z)>>1)) <= uint32(h) {
		goto D
	}
	l = s + 2
n:
	if 1073741823 < uint32(l) {
		goto m
	}
	au = l0 + 8
	bu = *(*int32)(unsafe.Add(a, uint32(au)))
	A = Fn2364(m, bu, l<<2)
	a = m.M
	if A != 0 {
		goto E
	}
	bv = Fn4137(m)
	a = m.M
F:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		n = ar
		goto c
	}
	aw = -1
	ax = av + aw
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		n = aw
		goto c
	}
	Fn2144(m, e)
	a = m.M
	aC = -1
G:
	if aC != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = by
	goto h
z:
	O = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if O&64 != 0 {
		x = 127
		goto H
	}
	P = 2
	Q = int32(uint32(O)>>(uint(P)%32)) & 7
	if Q == P {
		goto I
	}
	R = 1114111
J:
	if Q == 1 {
		goto K
	}
	S = R
L:
	x = S
H:
	be = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(be) < uint32(x) {
		goto M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if g <= bf-T {
		ak = T
		goto o
	}
M:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg != 0 {
		goto p
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c+32))))
	if bh != 0 {
		goto p
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(c+33))) = uint8(bi)
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	V = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W&64 != 0 {
		ab = 127
		goto O
	}
	X = 2
	Y = int32(uint32(W)>>(uint(X)%32)) & 7
	if Y == X {
		goto P
	}
	Z = 1114111
Q:
	if Y == 1 {
		goto R
	}
	aa = Z
S:
	ab = aa
O:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(V)))
	if ac&32 == 0 {
		goto T
	}
	if ac&64 != 0 {
		goto U
	}
	ad = 28
V:
	ae = b + ad
W:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ae
	af = 0
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+33))))
	if bk != 0 {
		ag = af
		ah = af
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ag = int32(uint32(bl)>>2) & 7
	ah = g
X:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ah
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ag
	ai = c + 20
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bm + g
	y = 0
	goto i
I:
	R = 65535
	goto J
K:
	S = 255
	goto L
q:
	y = an
	goto i
o:
	al = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn3044(m, bp, ak, b, al, g)
	a = m.M
	am = c + 20
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bq + g
	an = al
	goto q
p:
	aj = -1
	bn = Fn2996(m, c, g, x)
	a = m.M
	if bn == aj {
		an = aj
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ak = bo
	goto o
P:
	Z = 65535
	goto Q
R:
	aa = 255
	goto S
T:
	bj = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ae = bj
	goto W
U:
	ad = 20
	goto V
c:
	aC = n
	goto G
r:
	bx = Fn3061(m, e, ay, s, 0)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto s
	}
	Fn2144(m, e)
	a = m.M
s:
	if bx != 0 {
		goto Y
	}
	aB = -1
Z:
	n = aB
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(au))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l
	ay = A
	goto r
m:
	bw = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn4116(m, bw, 16929141)
	a = m.M
	goto F
D:
	if !(uint32(z) <= uint32(h)) {
		bt = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		ay = bt
		goto r
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(z), float64(1.125)), base.F64_convert_i32_u(h)) != 0 {
		goto aa
	}
	as = 3
	if uint32(h) < 9 {
		goto ab
	}
	at = 6
ac:
	l = int32(uint32(h)>>(uint(as)%32)) + h + at
	goto n
aa:
	l = s + 2
	goto n
ab:
	at = as
	goto ac
Y:
	aB = 0
	goto Z
f:
	if p <= q {
		D = p
		goto ad
	}
	aH = (p - q) << 2
	if aH == 0 {
		goto ae
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	base.MemoryFill(m, bE+q<<2, int32(0), aH)
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = bF
ad:
	bG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aI = bG + D<<2
	bH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aJ = bH - D
	aK = 0
	if aI == aK {
		goto af
	}
	if -1 < aJ {
		goto ag
	}
af:
	Fn4147(m, 16960939, 2558)
	a = m.M
	aL = 0
ah:
	if aL == 0 {
		goto b
	}
	goto j
B:
	if uint32(i) < uint32(C) {
		p = t
		q = B
		goto f
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(C), float64(1.125)), base.F64_convert_i32_u(i)) != 0 {
		goto ai
	}
	aD = 3
	if uint32(i) < 9 {
		goto aj
	}
	aE = 6
ak:
	o = int32(uint32(i)>>(uint(aD)%32)) + i + aE
	goto l
ai:
	o = u + 2
	goto l
aj:
	aE = aD
	goto ak
C:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = o
	bC = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = bD
	q = bC
	goto f
ag:
	bI = Fn3062(m, b, aI, aJ, aK)
	a = m.M
	aL = bI
	goto ah
}
func Fn7635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, an, i, ao, n, ap, y, z, o, A, B, aq, p, ar, C, as int32
	var at, au, av, q, aw, D, E, ax, ay, az, j, F, aA, aB, aC, aD int32
	var aE, k, G, H, aF, f, aG, aH, aI, e, aJ, aK, aL, I, aM, J int32
	var r, K, g, aN, L, c, N, s, O, P, aO, aP, Q, R, b, S int32
	var aQ, T, l, aR, U, V, W, X, Y, aS, Z, aT, d, aa, ab, ac int32
	var h, ad, ae, aU, t, af, aV, u, ag, v, ah, ai, aW, w, aj, aX int32
	var aY, ak, al, am, aZ, a0 int32
	_, _, _ = av, aE, aM
	x = 20489836
	an = m.G0
	i = an - 16
	m.G0 = i
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if ao&2 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if n == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if ap == x {
		q = n
		goto e
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 2 {
		goto d
	}
	o = y + 20
	A = z + -1
n:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if aq&2 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(B+448)))
	if p == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ar == x {
		q = p
		goto e
	}
f:
	C = A + -1
	if C != 0 {
		o = o + 4
		A = C
		goto n
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[15]))
	av = Fn4103(m, au, 16923199, i)
	a = m.M
	q = at
e:
	m.G0 = i + 16
	aw = *(*int32)(unsafe.Add(a, uint32(q+12)))
	D = *(*int32)(unsafe.Add(a, uint32(aw+80)))
	if l0 == D {
		goto o
	}
	if l2 == 0 {
		goto a
	}
	E = 148
	ax = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	ay = *(*int32)(unsafe.Add(a, uint32(D+E)))
	if ax == ay {
		goto g
	}
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if G == 3 {
		goto h
	}
	H = 3
	aF = Fn4245(m, 16798852, G, H, H)
	a = m.M
	if aF != 0 {
		goto h
	}
	return 0
g:
	az = m.G0
	j = az - 16
	m.G0 = j
	F = 1
	if l2 == 0 {
		k = F
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aA == 20190240 {
		goto p
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	k = 0
b:
	m.G0 = j + 16
	if k != 0 {
		goto a
	}
	return 0
o:
	if l2 == 0 {
		goto a
	}
	goto g
p:
	aB = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if aB == 0 {
		k = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 16798852
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[15]))
	aE = Fn4103(m, aD, 16806929, j)
	a = m.M
	k = aC
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aG = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+87))))
	if aH&2 != 0 {
		goto q
	}
	aI = m.G0
	e = aI - 16
	m.G0 = e
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	if f != 20198636 {
		goto r
	}
	I = 16920033
s:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16788568
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(e))) = 16798852
	aM = Fn4103(m, aJ, 16847981, e)
	a = m.M
	m.G0 = e + 16
	return 0
q:
	J = 16
	r = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	K = 24
	g = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	L = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	c = *(*int32)(unsafe.Add(a, uint32(L+80)))
	N = 0
	s = *(*int32)(unsafe.Add(a, uint32(c+84)))
	O = *(*int32)(unsafe.Add(a, uint32(c+J)))
	if s&4 == N {
		R = O
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+444)))
	aO = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(P+12)))
	Q = aO + aP
	R = O + Q<<2 + (Q+3)&-4 + 4
t:
	b = Fn4221(m, R, (int32(uint32(s)>>14)&1+base.B2i32(s&K != N))<<3)
	a = m.M
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
u:
	Fn2197(m, b)
	a = m.M
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if aQ&4 == 0 {
		goto i
	}
	Fn1893(m, b, c)
	a = m.M
i:
	if b != 0 {
		goto v
	}
	return 0
r:
	aK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	I = aL
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = T + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = r
	l = b + -8
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if aR == 0 {
		goto x
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	d = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if 57 < d {
		goto j
	}
	aa = 0
	if aa < d {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
A:
	if g == 20198636 {
		goto c
	}
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		goto k
	}
	Fn2144(m, b)
	a = m.M
k:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, a0, 16807048)
	a = m.M
	return aZ
x:
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(X))) = l
	Y = b + -4
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aS&3
	Z = U + 3824
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = l
	goto y
c:
	return b
z:
	if d == 1 {
		ah = aa
		goto B
	}
	ab = 0
	ac = f + 12
	h = ab
	ad = ab
C:
	ae = b + h
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = *(*int32)(unsafe.Add(a, uint32(aU+h)))
	*(*int32)(unsafe.Add(a, uint32(ae+24))) = t
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
D:
	aV = *(*int32)(unsafe.Add(a, uint32(ac)))
	u = *(*int32)(unsafe.Add(a, uint32(aV+h+4)))
	*(*int32)(unsafe.Add(a, uint32(ae+28))) = u
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
E:
	v = ad + 2
	if d&2147483646 != v {
		h = h + 8
		ad = v
		goto C
	}
	if d&1 == 0 {
		goto l
	}
	ah = v
B:
	ai = ah << 2
	aW = *(*int32)(unsafe.Add(a, uint32(f+12)))
	w = *(*int32)(unsafe.Add(a, uint32(aW+ai)))
	*(*int32)(unsafe.Add(a, uint32(b+24+ai))) = w
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	if d != 57 {
		goto A
	}
	if g == 20198636 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(L+80)))
	if aX != aY {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ak + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = g
	goto c
}
func Fn7639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aS, L, B, aT, f, C, aU, aV, aW, N, O, r, i, aX, P int32
	var Q, aY, R, aZ, S, T, a0, U, V, W, a1, a2, g, D, a3, X int32
	var a4, Y, a5, a6, j, l, b, a7, a8, s, t, a9, ba, Z, aa, E int32
	var n, ab, ac, ad, ae, af, F, ag, bb, ah, bc, c, u, ai, bd, aj int32
	var ak, al, am, be, bf, v, w, bg, bh, an, ao, G, o, ap, aq, ar int32
	var as, at, H, au, bi, av, bj, e, x, aw, ax, ay, I, az, aA, bk int32
	var bl, y, z, bm, bn, aB, aC, J, p, aD, aE, aF, aG, aH, K, aI int32
	var bo, aJ, bp, q, aK, aL, k, bq, h, aM, aN, aO, aP, aQ, aR, d int32
	_, _ = a0, a1
	A = 20198636
	if l2 == 0 {
		j = A
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if aS != 20190240 {
		j = A
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if L < 1 {
		j = A
		goto c
	}
	if L != 1 {
		goto r
	}
	B = 20289916
	aT = m.G0
	f = aT - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if C == 20193232 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C+84)))
	if aU&536870912 != 0 {
		goto d
	}
	aV = Fn2627(m, C, 20193232)
	a = m.M
	if aV != 0 {
		goto d
	}
	Fn4147(m, 16960634, 2624)
	a = m.M
	g = 0
b:
	m.G0 = f + 16
	if g != 0 {
		j = g
		goto c
	}
r:
	D = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(a3+88)))
	if X == D {
		Y = D
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = a4
s:
	if Y != 0 {
		d = D
		goto a
	}
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, a6, 16792498)
	a = m.M
	return a5
a:
	return d
c:
	l = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b != 0 {
		goto t
	}
	c = 20309452
e:
	if c == 0 {
		d = l
		goto a
	}
	if b < 1 {
		goto u
	}
	u = 16
	ai = b
v:
	bd = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	aj = Fn571(m, bd)
	a = m.M
	if aj != 0 {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		d = l
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		d = l
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
d:
	aW = *(*int32)(unsafe.Add(a, _consts[120]))
	if aW != 20225472 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, _consts[121]))
	if N != -1 {
		W = N
		goto i
	}
x:
	O = Fn2165(m, B)
	a = m.M
	if O != -1 {
		W = O
		goto i
	}
	r = 0
	i = Fn4125(m)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(i+4)))
	P = *(*int32)(unsafe.Add(a, _consts[15]))
	if aX == P {
		goto y
	}
	Fn4105(m, i)
	a = m.M
	g = r
	goto b
i:
	a1 = Fn1781(m, l2, B, W, f+12)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	g = a2
	goto b
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Q != 20193232 {
		goto z
	}
	S = 17036955
	T = P
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	a0 = Fn4103(m, T, S, f)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		g = r
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		g = r
		goto b
	}
	Fn2144(m, i)
	a = m.M
	g = r
	goto b
z:
	aY = Fn2627(m, Q, 20193232)
	a = m.M
	if aY != 0 {
		goto B
	}
	R = 17036996
C:
	aZ = *(*int32)(unsafe.Add(a, _consts[15]))
	S = R
	T = aZ
	goto A
B:
	R = 17036955
	goto C
t:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		c = 0
		goto e
	}
	if 20 < uint32(b) {
		goto D
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	s = a8 + b<<3
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	if t == a7 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37]))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38]))) = ba + -1
	Fn2197(m, t)
	a = m.M
	E = t
E:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = -1
	n = E
F:
	ab = b << 2
	if ab == 0 {
		goto G
	}
	base.MemoryFill(m, n+16, int32(0), ab)
G:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+3836)))
	ae = ad + 4
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	F = n + -8
	*(*int32)(unsafe.Add(a, uint32(af))) = F
	ag = n + -4
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af | bb&3
	ah = ac + 3824
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae))) = F
	c = n
	goto e
k:
	c = 0
	goto e
H:
	aa = Fn4137(m)
	a = m.M
	if aa != 0 {
		n = aa
		goto F
	}
	goto k
j:
	Z = Fn4222(m, 20216096, b)
	a = m.M
	if Z != 0 {
		E = Z
		goto E
	}
	goto k
D:
	if 536870907 < uint32(b) {
		goto H
	}
	goto j
f:
	bq = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	h = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if h != 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto l
	}
	Fn2144(m, c)
	a = m.M
l:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		d = aO
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		d = aO
		goto a
	}
	Fn2144(m, k)
	a = m.M
	return 0
m:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		d = l
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		d = l
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
u:
	if b != 0 {
		goto J
	}
	q = 20309452
g:
	if q != 0 {
		k = q
		goto f
	}
	goto m
K:
	if b != 0 {
		goto L
	}
	e = 20309452
h:
	if e == 0 {
		goto m
	}
	if b == 1 {
		az = 0
		goto M
	}
	x = e + 20
	aw = 0
N:
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = ax + 1
O:
	*(*int32)(unsafe.Add(a, uint32(x+-4))) = 20198636
	ay = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(x))) = 20198636
	I = aw + 2
	if b&2147483646 != I {
		x = x + 8
		aw = I
		goto N
	}
	if b&1 == 0 {
		k = e
		goto f
	}
	az = I
M:
	aA = *(*int32)(unsafe.Add(a, _consts[46]))
	if 1073741823 < aA {
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = aA + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(e+16+az<<2))) = 20198636
	k = e
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(c+u))) = aj
	am = ai + -1
	if am != 0 {
		u = u + 4
		ai = am
		goto v
	}
	goto K
L:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		e = 0
		goto h
	}
	if 20 < uint32(b) {
		goto R
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	v = bf + b<<3
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	if w == be {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37]))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38]))) = bh + -1
	Fn2197(m, w)
	a = m.M
	G = w
S:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = -1
	o = G
T:
	ap = b << 2
	if ap == 0 {
		goto U
	}
	base.MemoryFill(m, o+16, int32(0), ap)
U:
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+3836)))
	as = ar + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	H = o + -8
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	au = o + -4
	bi = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at | bi&3
	av = aq + 3824
	bj = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bj + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	e = o
	goto h
o:
	e = 0
	goto h
V:
	ao = Fn4137(m)
	a = m.M
	if ao != 0 {
		o = ao
		goto T
	}
	goto o
n:
	an = Fn4222(m, 20216096, b)
	a = m.M
	if an != 0 {
		G = an
		goto S
	}
	goto o
R:
	if 536870907 < uint32(b) {
		goto V
	}
	goto n
J:
	if !(-1 < b) {
		Fn4147(m, 16960884, 40)
		a = m.M
		q = 0
		goto g
	}
	if 20 < uint32(b) {
		goto W
	}
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[7]))
	y = bl + b<<3
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	if z == bk {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37]))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38]))) = bn + -1
	Fn2197(m, z)
	a = m.M
	J = z
X:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = -1
	p = J
Y:
	aD = b << 2
	if aD == 0 {
		goto Z
	}
	base.MemoryFill(m, p+16, int32(0), aD)
Z:
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+3836)))
	aG = aF + 4
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	K = p + -8
	*(*int32)(unsafe.Add(a, uint32(aH))) = K
	aI = p + -4
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH | bo&3
	aJ = aE + 3824
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG))) = K
	q = p
	goto g
q:
	q = 0
	goto g
aa:
	aC = Fn4137(m)
	a = m.M
	if aC != 0 {
		p = aC
		goto Y
	}
	goto q
p:
	aB = Fn4222(m, 20216096, b)
	a = m.M
	if aB != 0 {
		J = aB
		goto X
	}
	goto q
W:
	if 536870907 < uint32(b) {
		goto aa
	}
	goto p
I:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = k
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b
	*(*int32)(unsafe.Add(a, uint32(h+16))) = c
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(h+24))) = j
	d = h
	goto a
}
func Fn8014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, ay, i, az, aA, B, k, aB, aC, aD, aE, aF, aG, d, C, p int32
	var D, E, aH, aI, F, G, b, H, aJ, I, J, K, L, aK, N, aL int32
	var aM, O, aN, q, P, Q, R, aO, aP, S, r, T, aQ, s, U, V int32
	var aR, t, aS, aT, aU, W, X, j, c, u, aV, aW, aX, Y, aY, e int32
	var v, aZ, a0, w, x, Z, aa, g, ab, a1, ac, ad, ae, af, l, a2 int32
	var y, z, ag, a3, ah, a4, f, h, ai, aj, a5, ak, al, am, a6, an int32
	var ao, ap, n, a7, aq, ar, as, at, au, a8, av, a9, aw, ax, o int32
	A = 0
	ay = m.G0
	i = ay - 16
	m.G0 = i
	az = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if A < az {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn4116(m, aA, 16922426)
	a = m.M
	o = A
b:
	m.G0 = i + 16
	return o
p:
	B = 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	aB = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&B == 0 {
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[15]))
		Fn4116(m, aE, 16902827)
		a = m.M
		o = aD
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	d = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	C = 0
	p = *(*int32)(unsafe.Add(a, uint32(d+84)))
	D = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if p&4 == C {
		G = D
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+444)))
	aH = *(*int32)(unsafe.Add(a, uint32(E+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(E+12)))
	F = aH + aI
	G = D + F<<2 + (F+3)&-4 + 4
q:
	b = Fn4221(m, G, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != C))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
r:
	Fn2197(m, b)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+84))))
	if aJ&4 == 0 {
		goto h
	}
	Fn1893(m, b, d)
	a = m.M
h:
	if b == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b+28))) = I
	if l2 == I {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < J {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = J + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = K + 1
s:
	L = 0
	aK = *(*int32)(unsafe.Add(a, _consts[7]))
	N = i + 12
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	aM = Fn3053(m, aK, aL, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = aM
	O = 8
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b+O))) = aN
	q = 1
	P = l1 + O
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if l1 == 0 {
		goto t
	}
	R = 4
	aO = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+87))))
	if aP&R != 0 {
		goto u
	}
t:
	Fn4147(m, 16960884, 557)
	a = m.M
	s = 0
v:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	if s != 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto a
	}
x:
	Fn2144(m, b)
	a = m.M
a:
	o = 0
	goto b
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Q < S {
		goto y
	}
	r = S
z:
	if q < r {
		goto A
	}
	T = q
B:
	aQ = Fn2575(m, l1+20, T-q)
	a = m.M
	s = aQ
	goto v
y:
	r = Q
	goto z
A:
	T = r
	goto B
w:
	aR = *(*int32)(unsafe.Add(a, uint32(P)))
	if l2 == 0 {
		X = L
		goto C
	}
	if l2 == 0 {
		goto D
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if t == 20193232 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aS&536870912 != 0 {
		goto c
	}
	aT = Fn2627(m, t, 20193232)
	a = m.M
	if aT != 0 {
		goto c
	}
D:
	Fn4147(m, 16960634, 4611)
	a = m.M
	W = -1
E:
	X = W
C:
	if 7 < X+aR {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if c == 0 {
		goto k
	}
	if c == 0 {
		goto F
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if u == 20193232 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u+84)))
	if aV&536870912 != 0 {
		goto d
	}
	aW = Fn2627(m, u, 20193232)
	a = m.M
	if aW != 0 {
		goto d
	}
F:
	Fn4147(m, 16960634, 4611)
	a = m.M
	Y = -1
G:
	if Y == 0 {
		goto k
	}
	aY = m.G0
	e = aY - 16
	m.G0 = e
	if c == 0 {
		goto H
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if v == 20193232 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aZ&536870912 != 0 {
		goto e
	}
	a0 = Fn2627(m, v, 20193232)
	a = m.M
	if a0 != 0 {
		goto e
	}
H:
	Fn4147(m, 16960634, 3866)
	a = m.M
	f = 0
f:
	m.G0 = e + 16
	if f == 0 {
		goto g
	}
	h = Fn570(m, f)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto l
	}
	Fn2144(m, f)
	a = m.M
l:
	if h == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto I
	}
	ak = Fn566(m, j, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		an = ak
		goto J
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto K
	}
	Fn2144(m, h)
	a = m.M
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	an = a6
J:
	if an != 0 {
		goto m
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto a
	}
	goto x
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	W = aU
	goto E
j:
	n = b + -8
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7 == 0 {
		goto L
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 4332
	goto j
k:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = j
	goto n
d:
	aX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Y = aX
	goto G
e:
	w = 0
	x = c + 8
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = Fn1558(m, Z)
	a = m.M
	if aa == w {
		f = w
		goto f
	}
	g = aa
	ab = Z
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if ab == a1 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto o
	}
	Fn2144(m, g)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	af = Fn1558(m, ae)
	a = m.M
	if af != 0 {
		g = af
		ab = ae
		goto N
	}
	f = w
	goto f
O:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	a2 = Fn1785(m, c, e+12, l, e+8, l)
	a = m.M
	if a2 == l {
		goto P
	}
	y = 0
Q:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
R:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(a3+y))) = z
	ah = 0
	a4 = Fn1785(m, c, e+12, ah, e+8, ah)
	a = m.M
	if a4 != 0 {
		y = y + 4
		goto Q
	}
P:
	f = g
	goto f
m:
	ao = Fn570(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = ao
	if ao == 0 {
		goto g
	}
	goto n
I:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	goto m
S:
	o = b
	goto b
L:
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+3836)))
	as = ar + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = n
	au = b + -4
	a8 = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at | a8&3
	av = aq + 3824
	a9 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	*(*int32)(unsafe.Add(a, uint32(as))) = n
	goto S
}
func Fn8145(m *base.Module, l0 int32, l1 int32) {
	h := m.M
	var i, j, k, l, n, o, p, q, a, b, c, d, e, f, g int64
	i = *(*int64)(unsafe.Add(h, uint32(l0+8)))
	j = *(*int64)(unsafe.Add(h, uint32(l0+16)))
	k = *(*int64)(unsafe.Add(h, uint32(l0+24)))
	l = *(*int64)(unsafe.Add(h, uint32(l0+32)))
	n = *(*int64)(unsafe.Add(h, uint32(l0+40)))
	o = *(*int64)(unsafe.Add(h, uint32(l0+48)))
	p = *(*int64)(unsafe.Add(h, uint32(l0+56)))
	q = *(*int64)(unsafe.Add(h, uint32(l0)))
	a = 56
	b = 65280
	c = 40
	d = 16711680
	e = 24
	f = 4278190080
	g = 8
	*(*int64)(unsafe.Add(h, uint32(l1))) = q<<(uint(a)%64) | q&b<<(uint(c)%64) | (q&d<<(uint(e)%64) | q&f<<(uint(g)%64)) | (int64(uint64(q)>>(uint(g)%64))&f | int64(uint64(q)>>(uint(e)%64))&d | (int64(uint64(q)>>(uint(c)%64))&b | int64(uint64(q)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+56)) = p<<(uint(a)%64) | p&b<<(uint(c)%64) | (p&d<<(uint(e)%64) | p&f<<(uint(g)%64)) | (int64(uint64(p)>>(uint(g)%64))&f | int64(uint64(p)>>(uint(e)%64))&d | (int64(uint64(p)>>(uint(c)%64))&b | int64(uint64(p)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+48)) = o<<(uint(a)%64) | o&b<<(uint(c)%64) | (o&d<<(uint(e)%64) | o&f<<(uint(g)%64)) | (int64(uint64(o)>>(uint(g)%64))&f | int64(uint64(o)>>(uint(e)%64))&d | (int64(uint64(o)>>(uint(c)%64))&b | int64(uint64(o)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+40)) = n<<(uint(a)%64) | n&b<<(uint(c)%64) | (n&d<<(uint(e)%64) | n&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+32)) = l<<(uint(a)%64) | l&b<<(uint(c)%64) | (l&d<<(uint(e)%64) | l&f<<(uint(g)%64)) | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))&d | (int64(uint64(l)>>(uint(c)%64))&b | int64(uint64(l)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+24)) = k<<(uint(a)%64) | k&b<<(uint(c)%64) | (k&d<<(uint(e)%64) | k&f<<(uint(g)%64)) | (int64(uint64(k)>>(uint(g)%64))&f | int64(uint64(k)>>(uint(e)%64))&d | (int64(uint64(k)>>(uint(c)%64))&b | int64(uint64(k)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+16)) = j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64))))
	*(*int64)(unsafe.Add(h, uint32(l1)+8)) = i<<(uint(a)%64) | i&b<<(uint(c)%64) | (i&d<<(uint(e)%64) | i&f<<(uint(g)%64)) | (int64(uint64(i)>>(uint(g)%64))&f | int64(uint64(i)>>(uint(e)%64))&d | (int64(uint64(i)>>(uint(c)%64))&b | int64(uint64(i)>>(uint(a)%64))))
	return
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, b, E, s, t, F, G, u, aA, aB, aC, H, I, aD, aE, aF int32
	var J, K, aG, aH, aI, L, N, aJ, aK, aL, O, v, w, P, Q, x int32
	var aM, aN, aO, R, S, aP, aQ, aR, T, U, aS, aT, aU, V, W, aV int32
	var aW, aX, X, Y, k, aY, c, Z, aZ, a0, a1, g, l, y, a2, a3 int32
	var aa, ab, ac, ad, ae, z, af, ag, ah, A, a4, d, ai, a5, a6, a7 int32
	var h, n, B, a8, a9, aj, ak, al, am, an, o, ba, e, ao, bb, bc int32
	var bd, i, p, C, be, bf, ap, aq, ar, as, at, q, bg, f, au, bh int32
	var bi, bj, j, r, D, bk, bl, av, aw, ax, ay int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int64
	_, _, _, _ = a3, a9, bf, bl
	az = m.G0
	b = az - 448
	m.G0 = b
	E = 72
	base.MemoryFill(m, b+368, int32(0), E)
	if uint32(E) < uint32(l2) {
		goto v
	}
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, b+368, l1, l2)
e:
	base.MemoryFill(m, b+288, int32(54), int32(72))
	s = -72
w:
	t = b + 288 + s
	F = 72
	G = t + F
	u = b + 368 + s
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(u+F))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aC = aA ^ aB
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aC)
	H = 73
	I = t + H
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u+H))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aF = aD ^ aE
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aF)
	J = 74
	K = t + J
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+J))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aI = aG ^ aH
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aI)
	L = 75
	N = t + L
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u+L))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aL = aJ ^ aK
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aL)
	O = s + 4
	if O != 0 {
		s = O
		goto w
	}
	base.MemoryFill(m, b+208, int32(92), int32(72))
	v = -72
x:
	w = b + 208 + v
	P = 72
	Q = w + P
	x = b + 368 + v
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x+P))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aO = aM ^ aN
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aO)
	R = 73
	S = w + R
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x+R))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aR = aP ^ aQ
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aR)
	T = 74
	U = w + T
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(x+T))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aU = aS ^ aT
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aU)
	V = 75
	W = w + V
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+V))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aX)
	X = v + 4
	if X != 0 {
		v = X
		goto x
	}
	base.MemoryFill(m, b, int32(0), int32(200))
	if l4 != 0 {
		goto y
	}
	Fn8171(m, 11, b, b+288, 72)
	a = m.M
z:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bt
	base.MemoryFill(m, b, int32(0), int32(200))
	o = b + 208
	ba = m.G0
	e = ba - 288
	m.G0 = e
	ao = 3
	bb = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	bd = base.I32_div_u_s(1*bb, bc)
	i = 0
	p = o
	C = o
A:
	if uint32(bd) <= uint32(i) {
		goto B
	}
	base.MemoryFill(m, e+32, int32(0), int32(256))
	switch ao {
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
	be = *(*int32)(unsafe.Add(a, _consts[79]))
	bf = Fn12634(m, be, 17055801, e)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8187(m, b+368, l1, l2)
	a = m.M
	goto e
y:
	Y = 288
	k = b + Y
	aY = m.G0
	c = aY - Y
	m.G0 = c
	Z = 3
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	a1 = base.I32_div_u_s(1*aZ, a0)
	g = 0
	l = k
	y = k
H:
	if uint32(a1) <= uint32(g) {
		goto I
	}
	base.MemoryFill(m, c+32, int32(0), int32(256))
	switch Z {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[79]))
	a3 = Fn12634(m, a2, 17055801, c)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ae = 72
	z = base.I32_div_u_s(l4, ae)
	af = z + -1
	ag = l4 - z*ae
	ah = base.B2i32(71 < uint32(l4)) & base.B2i32(ag == 0)
	if ah != 0 {
		goto P
	}
	A = z
Q:
	a4 = m.G0
	d = a4 - 288
	m.G0 = d
	ai = 3
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	a7 = base.I32_div_u_s(A*a5, a6)
	h = 0
	n = l3
	B = l3
R:
	if uint32(a7) <= uint32(h) {
		goto S
	}
	base.MemoryFill(m, d+32, int32(0), int32(256))
	switch ai {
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
	a8 = *(*int32)(unsafe.Add(a, _consts[79]))
	a9 = Fn12634(m, a8, 17055801, d)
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
	base.MemoryCopy(m, c+32, ad, int32(168))
	goto a
N:
	ad = k + g*168
	goto f
g:
	base.MemoryCopy(m, c+32, ac, int32(72))
	goto a
M:
	ac = k + g*72
	goto g
h:
	base.MemoryCopy(m, c+32, ab, int32(104))
	goto a
L:
	ab = k + g*104
	goto h
i:
	base.MemoryCopy(m, c+32, aa, int32(144))
	goto a
K:
	aa = y
	goto i
J:
	switch Z {
	default:
		goto Y
	case 1:
		aa = k + g*136
		goto i
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
	}
	ad = l
	goto f
aa:
	ac = l
	goto g
Z:
	ab = l
	goto h
P:
	A = af
	goto Q
ab:
	if ah != 0 {
		goto ac
	}
	an = ag
ad:
	Fn8171(m, 11, b, l3+A*72, an)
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
	base.MemoryCopy(m, d+32, am, int32(168))
	goto b
X:
	am = l3 + h*168
	goto j
k:
	base.MemoryCopy(m, d+32, al, int32(72))
	goto b
W:
	al = l3 + h*72
	goto k
l:
	base.MemoryCopy(m, d+32, ak, int32(104))
	goto b
V:
	ak = l3 + h*104
	goto l
m:
	base.MemoryCopy(m, d+32, aj, int32(144))
	goto b
U:
	aj = B
	goto m
T:
	switch ai {
	default:
		goto ae
	case 1:
		aj = l3 + h*136
		goto m
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
	}
	am = n
	goto j
ag:
	al = n
	goto k
af:
	ak = n
	goto l
ac:
	an = af*-72 + l4
	goto ad
ah:
	at = 288
	q = b + at
	bg = m.G0
	f = bg - at
	m.G0 = f
	au = 3
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	bj = base.I32_div_u_s(0*bh, bi)
	j = 0
	r = q
	D = q
ai:
	if uint32(bj) <= uint32(j) {
		goto aj
	}
	base.MemoryFill(m, f+32, int32(0), int32(256))
	switch au {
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
	bk = *(*int32)(unsafe.Add(a, _consts[79]))
	bl = Fn12634(m, bk, 17055801, f)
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
	base.MemoryCopy(m, e+32, as, int32(168))
	goto c
G:
	as = o + i*168
	goto n
o:
	base.MemoryCopy(m, e+32, ar, int32(72))
	goto c
F:
	ar = o + i*72
	goto o
p:
	base.MemoryCopy(m, e+32, aq, int32(104))
	goto c
E:
	aq = o + i*104
	goto p
q:
	base.MemoryCopy(m, e+32, ap, int32(144))
	goto c
D:
	ap = C
	goto q
C:
	switch ao {
	default:
		goto ap
	case 1:
		ap = o + i*136
		goto q
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
	}
	as = p
	goto n
ar:
	ar = p
	goto o
aq:
	aq = p
	goto p
as:
	Fn8171(m, 11, b, b+288, 64)
	a = m.M
	bu = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bB
	m.G0 = b + 448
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
	base.MemoryCopy(m, f+32, ay, int32(168))
	goto d
ao:
	ay = q + j*168
	goto r
s:
	base.MemoryCopy(m, f+32, ax, int32(72))
	goto d
an:
	ax = q + j*72
	goto s
t:
	base.MemoryCopy(m, f+32, aw, int32(104))
	goto d
am:
	aw = q + j*104
	goto t
u:
	base.MemoryCopy(m, f+32, av, int32(144))
	goto d
al:
	av = D
	goto u
ak:
	switch au {
	default:
		goto at
	case 1:
		av = q + j*136
		goto u
	case 2:
		goto au
	case 3:
		goto av
	case 4:
	}
	ay = r
	goto r
av:
	ax = r
	goto s
au:
	aw = r
	goto t
}
func Fn8251(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, D, n, E, ab, F, G, o, ac, ad, p, ae, af, ag, H, I int32
	var J, q, r, K, L, N, s, ah, O, e, t, f, g, P, Q, u int32
	var R, ai, h, v, S, T, U, w, V, W, X, i, j, Y, x, aj int32
	var d, ak, k, l, Z, y, al, z, A, B, aa, C, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 0 {
		goto c
	}
	D = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if n != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	E = 4
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0+E))) = ab
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 8
	o = F + G
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = o
	ac = *(*int32)(unsafe.Add(a, uint32(F+E)))
	*(*int32)(unsafe.Add(a, uint32(l0+G))) = o + ac
b:
	b = 1
a:
	return b
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto d
	}
	if e != t+8 {
		goto d
	}
	f = (O - e) << 1
	if 0 <= f {
		goto h
	}
	return 0
g:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = ad - n
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ae <= p {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	H = l0 + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	if p == 0 {
		goto i
	}
	base.MemoryCopy(m, I+8, n, p)
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = J + 8
	r = 0
	K = l0 + 12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == r {
		s = r
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if N == 0 {
		s = r
		goto e
	}
	s = L - N
e:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = q
	*(*int32)(unsafe.Add(a, uint32(K))) = q + s
	ah = *(*int32)(unsafe.Add(a, uint32(J+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = q + ah
	goto b
d:
	U = 0
	w = O - e
	if w < U {
		b = U
		goto a
	}
	V = 1024
	if uint32(w) < uint32(V) {
		i = V
		goto j
	}
	W = 0
	X = w << 1
	if X < W {
		b = W
		goto a
	}
	i = X
j:
	j = 0
	Y = i + 8
	if j < Y {
		goto k
	}
	x = j
l:
	if x == 0 {
		b = j
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = Fn8243(m, aj, x, 8648)
	a = m.M
	if d == 0 {
		b = j
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	*(*int32)(unsafe.Add(a, uint32(d+4))) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == l {
		z = k
		goto m
	}
	if l != 0 {
		goto n
	}
	Z = 0
o:
	if k != 0 {
		goto p
	}
	y = 0
q:
	if y == 0 {
		goto r
	}
	base.MemoryCopy(m, d+8, l, y)
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = al
m:
	A = d + 8
	B = 0
	if z == B {
		C = B
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aa == 0 {
		C = B
		goto f
	}
	C = z - aa
f:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = A + C
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A + i
	goto b
h:
	g = 0
	if f == g {
		b = g
		goto a
	}
	P = f + 8
	Q = 0
	if Q < P {
		goto s
	}
	u = Q
t:
	if u == 0 {
		b = g
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = Fn8338(m, ai, t, u, 8608)
	a = m.M
	if h == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	v = h + 8
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = v
	if R != 0 {
		goto u
	}
	S = 0
v:
	if e != 0 {
		goto w
	}
	T = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = v + T
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v + f
	goto b
s:
	u = P
	goto t
u:
	S = R - e
	goto v
w:
	T = S
	goto x
k:
	x = Y
	goto l
n:
	Z = k - l
	goto o
p:
	y = Z
	goto q
}
func Fn8334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var S, b, T, h, p, i, e, q, d, r, s, t, u, U, v, w int32
	var V, c, x, y, W, X, z, Y, Z, A, B, C, D, E, F, aa int32
	var G, l, ab, ac, H, ad, I, J, ae, K, af, ag, L, N, O, ah int32
	var ai, P, aj, ak, j, Q, f, al, n, am, g, an, ao, ap, o, R int32
	var k int32
	_ = ab
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	T = *(*int32)(unsafe.Add(a, _consts[79]))
	h = l0 + 324
	p = l0 + 332
	i = l3
a:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto e
	}
	q = 12
	d = *(*int32)(unsafe.Add(a, uint32(e+q)))
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	s = d + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = d + q
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	v = t + U
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = d + 33
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if V != 0 {
		goto f
	}
	c = l0
g:
	x = *(*int32)(unsafe.Add(a, uint32(c+516)))
	if x != 0 {
		c = x
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+628)))
	if y == 0 {
		H = e
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+616)))
	X = *(*int32)(unsafe.Add(a, uint32(c+624)))
	z = *(*int32)(unsafe.Add(a, uint32(c+620)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d+34))))
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 6885
	*(*int32)(unsafe.Add(a, uint32(b+40))) = r
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 16990337
	*(*int32)(unsafe.Add(a, uint32(b+32))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 17063712
	if Y != 0 {
		goto i
	}
	A = 17051450
j:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = A
	B = z + -1
	C = base.B2i32(y == 1) & base.B2i32(10 < B)
	if C != 0 {
		goto k
	}
	D = 17063712
l:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = D
	E = 16
	if C != 0 {
		goto m
	}
	F = B << 1
n:
	*(*int32)(unsafe.Add(a, uint32(b+E))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	aa = m.G0
	G = 16
	l = aa - G
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	ab = Fn12717(m, T, 17058760, b)
	a = m.M
	m.G0 = l + G
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	H = ac
h:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(d+32))) = uint8(ad)
	I = 8
	J = *(*int32)(unsafe.Add(a, uint32(H+I)))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e+I))) = ae
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	K = c + 620
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = af + -1
	j = i
	Q = J
o:
	if Q != 0 {
		i = j
		goto a
	}
	if l4 != j {
		i = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	if l2 != 0 {
		g = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l5+16)))
	if f == al {
		g = f
		goto b
	}
	n = f + -1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if am != 32 {
		g = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5+12))) = n
	g = n
b:
	an = *(*int32)(unsafe.Add(a, uint32(l5+8)))
	if g != an {
		o = g
		goto d
	}
	ao = Fn8251(m, l5)
	a = m.M
	if ao != 0 {
		goto p
	}
	k = 1
c:
	m.G0 = b + 64
	return k
e:
	P = Fn8352(m, l0, l1, l2, i, l4, l5, l6, b+60)
	a = m.M
	if P != 0 {
		k = P
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = ak
	Q = aj
	goto o
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+244)))
	L = t + r
	N = Fn8352(m, l0, ag, l2, v, L, l5, 1, b+56)
	a = m.M
	if N != 0 {
		k = N
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(L) <= uint32(O) {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(u))) = O - ah
	goto a
i:
	A = 17051453
	goto j
k:
	D = 17052474
	goto l
m:
	F = E
	goto n
q:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ai)
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l5+12))) = o + 1
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	k = R
	goto c
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l5+12)))
	o = ap
	goto d
}
func Fn8427(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, B, C, D, j, E, k, c, l, F, G, H, n, I, o int32
	var d, p, J, K, L, q, N, e, f, r, O, P, Q, s, R, t int32
	var g, u, S, T, U, v, V, w, h, x, W, X, Y, y, Z, z int32
	var aa, A int32
	if l0 == 0 {
		return 6
	}
	b = 0
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b))))
	if uint32((i+-97)&255) < 26 {
		goto c
	}
	B = i
d:
	C = B & 255
	if C != 0 {
		goto e
	}
	D = 2
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))))
	if uint32((j+-97)&255) < 26 {
		goto g
	}
	E = j
h:
	if C == E&255 {
		goto i
	}
	k = 1
j:
	if k == 0 {
		b = b + 1
		goto b
	}
	switch k + -1 {
	default:
	case 1:
		goto k
	}
	c = 0
l:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if uint32((l+-97)&255) < 26 {
		goto m
	}
	F = l
n:
	G = F & 255
	if G != 0 {
		goto o
	}
	H = 2
p:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))))
	if uint32((n+-97)&255) < 26 {
		goto q
	}
	I = n
r:
	if G == I&255 {
		goto s
	}
	o = 1
t:
	if o == 0 {
		c = c + 1
		goto l
	}
	switch o + -1 {
	default:
	case 1:
		goto u
	}
	d = 0
v:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if uint32((p+-97)&255) < 26 {
		goto w
	}
	J = p
x:
	K = J & 255
	if K != 0 {
		goto y
	}
	L = 2
z:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[125]))))
	if uint32((q+-97)&255) < 26 {
		goto A
	}
	N = q
B:
	if K == N&255 {
		goto C
	}
	e = 1
D:
	if e == 0 {
		d = d + 1
		goto v
	}
	switch e + -1 {
	default:
	case 1:
		A = e
		goto a
	}
	f = 0
E:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if uint32((r+-97)&255) < 26 {
		goto F
	}
	O = r
G:
	P = O & 255
	if P != 0 {
		goto H
	}
	Q = 2
I:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))))
	if uint32((s+-97)&255) < 26 {
		goto J
	}
	R = s
K:
	if P == R&255 {
		goto L
	}
	t = 1
M:
	if t == 0 {
		f = f + 1
		goto E
	}
	switch t + -1 {
	default:
	case 1:
		goto N
	}
	g = 0
O:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	if uint32((u+-97)&255) < 26 {
		goto P
	}
	S = u
Q:
	T = S & 255
	if T != 0 {
		goto R
	}
	U = 2
S:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[127]))))
	if uint32((v+-97)&255) < 26 {
		goto T
	}
	V = v
U:
	if T == V&255 {
		goto V
	}
	w = 1
W:
	if w == 0 {
		g = g + 1
		goto O
	}
	switch w + -1 {
	default:
	case 1:
		goto X
	}
	h = 0
Y:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if uint32((x+-97)&255) < 26 {
		goto Z
	}
	W = x
aa:
	X = W & 255
	if X != 0 {
		goto ab
	}
	Y = 2
ac:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[128]))))
	if uint32((y+-97)&255) < 26 {
		goto ad
	}
	Z = y
ae:
	if X == Z&255 {
		goto af
	}
	z = 1
ag:
	if z == 0 {
		h = h + 1
		goto Y
	}
	aa = -1
	switch z + aa {
	default:
		A = aa
	case 1:
		goto ah
	}
a:
	return A
c:
	B = i + -32
	goto d
e:
	D = 0
	goto f
g:
	E = j + -32
	goto h
i:
	k = D
	goto j
k:
	A = 0
	goto a
m:
	F = l + -32
	goto n
o:
	H = 0
	goto p
q:
	I = n + -32
	goto r
s:
	o = H
	goto t
u:
	return 1
w:
	J = p + -32
	goto x
y:
	L = 0
	goto z
A:
	N = q + -32
	goto B
C:
	e = L
	goto D
F:
	O = r + -32
	goto G
H:
	Q = 0
	goto I
J:
	R = s + -32
	goto K
L:
	t = Q
	goto M
N:
	return 3
P:
	S = u + -32
	goto Q
R:
	U = 0
	goto S
T:
	V = v + -32
	goto U
V:
	w = U
	goto W
X:
	return 4
Z:
	W = x + -32
	goto aa
ab:
	Y = 0
	goto ac
ad:
	Z = y + -32
	goto ae
af:
	z = Y
	goto ag
ah:
	return 5
}
func Fn8762(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, N, O, P, n, o, Q, R, t, S, T, U, d, V, W int32
	var i, p, X, Y, j, Z, u, e, q, aa, ab, k, r, ac, ad, l int32
	var ae, v, f, s, af, c, g, w, x, y, z, A, B, h, C, D int32
	var E, F, G, H int32
	var ag, ah, ai, aj, ak, al, I, am, an, ao, ap, aq, ar int64
	var J, K float64
	L = m.G0
	b = L - 96
	m.G0 = b
	switch l1 & 255 {
	default:
	case 1:
		goto g
	case 2:
		goto h
	}
	Fn8854(m, b+40, l2)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if N != 0 {
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	O = Fn8855(m, b, b+80)
	a = m.M
	if O != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if -1 < o {
		goto k
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, R, 16907809)
	a = m.M
	d = Q
b:
	if d == 0 {
		goto l
	}
	if P != 0 {
		Fn12726(m, n)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(C) {
		goto m
	}
	D = 0
n:
	switch D {
	case 0:
		goto a
	case 1:
		goto o
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto a
	}
p:
	Fn2144(m, h)
	a = m.M
a:
	m.G0 = b + 96
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if 1 < uint32(w) {
		goto q
	}
	x = 0
r:
	switch x {
	case 0:
		goto a
	case 1:
		goto s
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto a
	}
t:
	Fn2144(m, g)
	a = m.M
	goto a
u:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = J
	goto c
v:
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = K
	goto c
w:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	af = m.G0
	c = af - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	I = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(I)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(I)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8857(m, b, l2)
	a = m.M
	K = *(*float64)(unsafe.Add(a, uint32(b)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa != 0 {
		goto v
	}
	ab = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	r = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	if r == ab {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89]))) = ad + -1
	f = r
e:
	Fn2197(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = K
	s = f
z:
	if s == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto d
g:
	Fn8856(m, b, l2)
	a = m.M
	J = *(*float64)(unsafe.Add(a, uint32(b)+8))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V != 0 {
		goto u
	}
	W = 0
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	if p == W {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89]))) = Y + -1
	e = p
f:
	Fn2197(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = J
	q = e
B:
	if q == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	goto d
i:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
k:
	if n != 0 {
		t = 0
		S = Fn3050(m, n, o, 1, t, t)
		a = m.M
		d = S
		goto b
	}
	if o == 0 {
		d = 20275416
		goto b
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, U, 16907861)
	a = m.M
	d = T
	goto b
A:
	j = Fn2372(m, 16)
	a = m.M
	if j == 0 {
		Z = Fn4137(m)
		a = m.M
		q = Z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20182860
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < u {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = u + 1
	e = j
	goto f
y:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		ae = Fn4137(m)
		a = m.M
		s = ae
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20182860
	v = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < v {
		f = l
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = v + 1
	f = l
	goto e
s:
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto a
	}
	goto t
q:
	x = w + -1
	goto r
o:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto a
	}
	goto p
m:
	D = C + -1
	goto n
}
func Fn8856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ar, b, v, F, as, at, au, G, av, aw, e, H, I, ax, ay, az int32
	var aA, J, aB, f, K, d, aC, aD, L, p, aE, aF, aG, aH, g, N int32
	var O, aI, aJ, aK, aL, q, P, aM, Q, c, aN, w, R, x, S, h int32
	var r, T, U, V, s, aO, t, aP, i, u, aQ, aR, aS, j, W, X int32
	var aT, aU, aV, aW, aX, aY, Y, Z, aa, ab, k, y, z, l, ac, A int64
	var ad, ae, af, ag, ah, B, aZ, ai, a0, a1, n, C, D, o, aj, E int64
	var ak, al, am, an, a2, ao, a3, a4, a5, a6, a7, a8, a9, ba, ap int64
	var aq, bb float64
	_ = as
	ar = m.G0
	b = ar - 96
	m.G0 = b
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if 1 < uint32(v) {
		goto g
	}
	F = 0
h:
	switch F {
	default:
	case 1:
		goto i
	case 2:
		goto j
	}
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	w = v & 1
	if w != 0 {
		goto k
	}
	Z = 0 - Y
l:
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	if w != 0 {
		goto m
	}
	ab = 0 - aa
n:
	k = Z*86400 + ab
	y = 1000000
	z = 0
	l = 32
	ac = int64(uint64(k) >> (uint(l) % 64))
	A = 4294967295
	ad = k & A
	ae = y * ad
	af = int64(uint64(ae)>>(uint(l)%64)) + y*ac
	ag = af&A + z*ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z*k + k>>63*y + z*ac + int64(uint64(af)>>(uint(l)%64)) + int64(uint64(ag)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag<<(uint(l)%64) | ae&A
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if w != 0 {
		goto o
	}
	B = 0 - ah
p:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	if aZ != ai>>63 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(base.F64_convert_i64_s(ai+B), float64(1e+06))
a:
	m.G0 = b + 96
	return
b:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	if d != 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 56
	a3 = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	goto a
s:
	Fn8570(m, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = b + 56
	r = Fn12722(m, 8)
	a = m.M
	if r != 0 {
		goto u
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	R = b + 16
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(x)+12)))
	a1 = int64(*(*int32)(unsafe.Add(a, uint32(x)+16)))
	n = a0*86400 + a1
	C = 1000000
	D = 0
	o = 32
	aj = int64(uint64(n) >> (uint(o) % 64))
	E = 4294967295
	ak = n & E
	al = C * ak
	am = int64(uint64(al)>>(uint(o)%64)) + C*aj
	an = am&E + D*ak
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = D*n + n>>63*C + D*aj + int64(uint64(am)>>(uint(o)%64)) + int64(uint64(an)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(R))) = an<<(uint(o)%64) | al&E
	S = *(*int32)(unsafe.Add(a, uint32(x)+20))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if a2 != ao>>63 {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_div(base.F64_convert_i64_s(ao+base.I64_extend_i32_s(S)), float64(1e+06))
	goto a
j:
	as = 0
	aT = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aT
	at = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 95
	if at == 2 {
		J = 20505884
		goto w
	}
	au = 20505880
	G = b + 36
	av = 0
	aw = m.G0
	e = aw - 32
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = av
	I = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	ax = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax
	aU = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aU
	ay = *(*int32)(unsafe.Add(a, _consts[130]))
	if ay != 2 {
		goto x
	}
	Fn4273(m, I)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = H
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if aA == az {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 32
	J = 20505884
w:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	d = Fn873(m, f, b+36, -2147483647, 0)
	a = m.M
	if d != 0 {
		goto b
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	L = aD + 88
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aC
	if p == 0 {
		goto t
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aF = *(*int32)(unsafe.Add(a, _consts[133]))
	if aF == 2 {
		goto z
	}
	aG = 0
	aH = m.G0
	g = aH - 16
	m.G0 = g
	N = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aG
	O = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 95
	aI = *(*int32)(unsafe.Add(a, _consts[133]))
	if aI != 2 {
		goto A
	}
	Fn4273(m, O)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = N
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if aK == aJ {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = g + 16
z:
	aL = *(*int32)(unsafe.Add(a, _consts[134]))
	if aE == aL {
		goto s
	}
	q = b + 56
	P = 0
	aM = m.G0
	Q = 48
	c = aM - Q
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(P)
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aN)
	Fn11411(m, c+36, c+47)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(q))) = aY
	m.G0 = c + Q
	goto b
g:
	F = v + -1
	goto h
x:
	Fn8670(m, au, e+8)
	a = m.M
	goto e
A:
	Fn11406(m, g+4)
	a = m.M
	goto f
k:
	Z = Y
	goto l
m:
	ab = aa
	goto n
o:
	B = ah
	goto p
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_div(base.F64_convert_i64_s(B), float64(1e+06)), base.F64_convert_i64_s(k))
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = base.F64_add(base.F64_div(base.F64_convert_i32_s(S), float64(1e+06)), base.F64_convert_i64_s(n))
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(r))) = 19765396
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
	goto b
r:
	aO = m.G0
	t = aO - 48
	m.G0 = t
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aP == 20182860 {
		goto B
	}
	i = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = i + 1
	if i == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = i
	if i != 0 {
		goto c
	}
	Fn2144(m, 20182860)
	a = m.M
c:
	aq = Fn1341(m, d)
	a = m.M
	if base.F64_eq(aq, float64(-1)) != 0 {
		goto C
	}
D:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = aq
E:
	ap = 0
F:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = t + 48
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
C:
	u = Fn4125(m)
	a = m.M
	if u == 0 {
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aR = *(*int32)(unsafe.Add(a, _consts[133]))
	if aR == 2 {
		goto G
	}
	Fn8564(m, t+47)
	a = m.M
G:
	aS = *(*int32)(unsafe.Add(a, _consts[134]))
	if aQ != aS {
		goto H
	}
	Fn8570(m, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bb = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = bb
	goto E
H:
	j = t + 8
	Fn8565(m, j, u)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	ap = 1
	goto F
}
func Fn9022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var O, b, P, Q, R, S, f, g, T, w, U, V, W, X, Y, Z int32
	var aa, c, ab, ac, l, h, ad, d, n, x, y, ae, z, A, o, p int32
	var af, ag, ah, ai, aj, q, ak, al, am, an, ao, r, i, ap, e, s int32
	var B, C, aq, D, E, t, u, ar, as, at, au, av, v, aw, ax, ay int32
	var az, j, k, F, G, H, I, J, K, L, N int32
	var aA, aB, aC, aD, aE int64
	O = m.G0
	b = O - 80
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8921(m, b+8, P, Q, l2, l4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != 1 {
		goto k
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
l:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T&base.B2i32(w == 20198636) != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w == U {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = f
	W = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = g
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if X == 1 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l6)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+1)))
	if ab == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != l {
		q = l
		goto g
	}
	h = 1
	ad = m.G0
	d = ad - 16
	m.G0 = d
	n = h + l
	if uint32(h) <= uint32(n) {
		goto m
	}
	x = 0
	Fn8633(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	if g == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
f:
	am = 2
	*(*uint8)(unsafe.Add(a, uint32(l7)+1)) = uint8(am)
	Fn9023(m, b+8, c, aa, Z)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an != -1 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao != r {
		v = r
		goto i
	}
	i = 1
	ap = m.G0
	e = ap - 16
	m.G0 = e
	s = i + r
	if uint32(i) <= uint32(s) {
		goto n
	}
	B = 0
	Fn8633(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + 1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = 44
	*(*uint8)(unsafe.Add(a, uint32(ak+q))) = uint8(al)
	goto f
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aj
	goto g
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 8
	A = y << 1
	if uint32(n) < uint32(A) {
		goto p
	}
	o = n
q:
	if uint32(o) < uint32(z) {
		goto r
	}
	p = o
s:
	Fn8635(m, d+4, y, ae, p, h, h)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af != 1 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = A
	goto q
r:
	p = z
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	m.G0 = d + 16
	goto o
j:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = V
	k = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = W
	if k == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	if j == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto j
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = 58
	*(*uint8)(unsafe.Add(a, uint32(aw+v))) = uint8(ax)
	Fn8994(m, b+8, Y+8, l3, c, l4)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay == -1 {
		goto u
	}
	goto h
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = av
	goto i
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = 8
	E = C << 1
	if uint32(s) < uint32(E) {
		goto w
	}
	t = s
x:
	if uint32(t) < uint32(D) {
		goto y
	}
	u = t
z:
	Fn8635(m, e+4, C, aq, u, i, i)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar != 1 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = E
	goto x
y:
	u = D
	goto z
A:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	m.G0 = e + 16
	goto v
}
func Fn9026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aZ, b, a0, ab, a1, K, ac, c, a2, a3, L, E, F, a4, r, N int32
	var ad, ae, a5, af, ag, O, P, a6, a7, a8, a9, ba, Q, bb, bc, bd int32
	var be, ah, bf, u, bg, bh, ai, d, l, bi, e, aj, bj, bk, v, bl int32
	var bm, ak, f, n, bn, g, al, bo, bp, bq, br, w, bs, s, bt, R int32
	var am, bu, S, bv, an, ao, ap, x, bw, G, aq, bx, H, by, T, bz int32
	var U, ar, bA, V, bB, as, bC, bD, bE, y, bF, bG, at, h, o, bH int32
	var i, au, bI, bJ, z, bK, bL, av, j, p, bM, k, aw, bN, bO, bP int32
	var bQ, A, bR, t, bS, W, ax, bT, X, bU, ay, az, aA, B, bV, I int32
	var aB, bW, J, bX, Y, bY, Z, aC, bZ, aa, b0, aD, b1, b2, b3, b4 int32
	var q int32
	var b5, b6, b7, b8, aE, b9, ca, cb, aF, aG, aH, cc, cd, ce, cf, cg int64
	var aI, aJ, aK, ch, ci, aL, C, aM, aN, aO, aP, cj, ck, cl, cm, cn int64
	var aQ, aR, aS, co, cp, aT, D, aU, aV int64
	var aW, aX, aY float64
	_, _, _, _ = bs, bC, bR, b1
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	Fn8848(m, b+40, l2)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a0 != 1 {
		goto n
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	Fn8999(m, b+24, b+104)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	aE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
e:
	m.G0 = b + 144
	return
f:
	b4 = m.G0
	q = b4 - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 143
	aV = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aV)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aV)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ca = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	c = b + 100
	switch l1 & 255 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(b+120)
	a2 = Fn8682(m, b+40, 19618064, 16780778, b+24)
	a = m.M
	if a2 != 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a3 != L {
		Q = L
		goto g
	}
	E = b + 40
	F = 1
	a4 = m.G0
	r = a4 - 16
	m.G0 = r
	N = F + L
	if uint32(F) <= uint32(N) {
		goto q
	}
	ad = 0
	Fn8633(m, ad, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if K != 1 {
		goto r
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bF = base.I32_rem_u_s(y, int32(100))
	if bF == 0 {
		goto s
	}
	at = y & 3
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	o = base.B2i32(at == 0)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bH + -1 {
	case 0:
		i = h
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
	}
	i = o + h + 334
a:
	aN = base.I64_extend_i32_u(y)
	if y != 0 {
		goto E
	}
	aP = 0
F:
	cj = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aT = (aN*365+base.I64_extend_i32_u(i+-1)&65535+aP)*86400 + -62167219200 - cj + ck*3600 + cl*60 + cm
G:
	aX = float64(1000)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aY = base.F64_add(base.F64_mul(base.F64_convert_i64_s(aT), aX), base.F64_div(base.F64_convert_i32_u(bP), aX))
	bQ = m.G0
	A = bQ - 32
	m.G0 = A
	D = base.I64_reinterpret_f64(aY)
	aU = D & 9218868437227405312
	if D&4503599627370495 != 0 {
		goto H
	}
	if aU != 9218868437227405312 {
		goto h
	}
	bR = base.B2i32(-1 < D)
	if -1 < D {
		goto I
	}
	t = 9
J:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(t) <= uint32(bS-W) {
		X = W
		goto K
	}
	ax = 1
	Fn8631(m, l3, W, t, ax, ax)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = bT
K:
	if t == 0 {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < D {
		goto M
	}
	ay = 19580168
N:
	base.MemoryCopy(m, bU+X, ay, t)
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + t
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = A + 32
	goto e
o:
	if K != 1 {
		goto O
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bg = base.I32_rem_u_s(u, int32(100))
	if bg == 0 {
		goto P
	}
	ai = u & 3
Q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = base.B2i32(ai == 0)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bi + -1 {
	case 0:
		e = d
		goto b
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	default:
	}
	e = l + d + 334
b:
	aF = base.I64_extend_i32_u(u)
	if u != 0 {
		goto ab
	}
	aH = 0
ac:
	cc = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aL = (aF*365+base.I64_extend_i32_u(e+-1)&65535+aH)*86400 + -62167219200 - cc + cd*3600 + ce*60 + cf
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = base.F64_add(base.F64_div(base.F64_convert_i32_u(bq), float64(1e+06)), base.F64_convert_i64_s(aL))
	br = m.G0
	w = br - 32
	m.G0 = w
	C = base.I64_reinterpret_f64(aW)
	aM = C & 9218868437227405312
	if C&4503599627370495 != 0 {
		goto ae
	}
	if aM != 9218868437227405312 {
		goto j
	}
	bs = base.B2i32(-1 < C)
	if -1 < C {
		goto af
	}
	s = 9
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(s) <= uint32(bt-R) {
		S = R
		goto ah
	}
	am = 1
	Fn8631(m, l3, R, s, am, am)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = bu
ah:
	if s == 0 {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < C {
		goto aj
	}
	an = 19580168
ak:
	base.MemoryCopy(m, bv+S, an, s)
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + s
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = w + 32
	goto e
g:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bc = 84
	*(*uint8)(unsafe.Add(a, uint32(bb+Q))) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(b+104)
	bd = Fn8682(m, b+40, 19618064, 16780778, b+24)
	a = m.M
	if bd != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9023(m, l0, l3, ah, bf)
	a = m.M
	if be == 0 {
		goto e
	}
	Fn12726(m, ah)
	a = m.M
	goto e
al:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = ba
	goto g
q:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	af = 8
	ag = ae << 1
	if uint32(N) < uint32(ag) {
		goto am
	}
	O = N
an:
	if uint32(O) < uint32(af) {
		goto ao
	}
	P = O
ap:
	Fn8635(m, r+4, ae, a5, P, F, F)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a6 != 1 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, a7, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	O = ag
	goto an
ao:
	P = af
	goto ap
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = P
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a9
	m.G0 = r + 16
	goto al
O:
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bl = base.I32_rem_u_s(v, int32(100))
	if bl == 0 {
		goto ar
	}
	ak = v & 3
as:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = base.B2i32(ak == 0)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bn + -1 {
	case 0:
		g = f
		goto c
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	g = n + f + 334
c:
	aI = base.I64_extend_i32_u(v)
	if v != 0 {
		goto aD
	}
	aK = 0
aE:
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aL = cg*3600 + ((aI*365+base.I64_extend_i32_u(g+-1)&65535+aK)*86400 + -62167219200) + ch*60 + ci
	goto ad
P:
	bh = base.I32_rem_u_s(u, int32(400))
	ai = bh
	goto Q
aa:
	e = l + d + 304
	goto b
Z:
	e = l + d + 273
	goto b
Y:
	e = l + d + 243
	goto b
X:
	e = l + d + 212
	goto b
W:
	e = l + d + 181
	goto b
V:
	e = l + d + 151
	goto b
U:
	e = l + d + 120
	goto b
T:
	e = l + d + 90
	goto b
S:
	e = l + d + 59
	goto b
R:
	e = d + 31
	goto b
ab:
	aG = aF + -1
	aj = base.I32_wrap_i64(aG) & 65535
	bj = base.I32_div_u_s(aj, int32(100))
	bk = base.I32_div_u_s(aj, int32(400))
	aH = int64(uint64(aG)>>2) - base.I64_extend_i32_u(bj) + base.I64_extend_i32_u(bk) + 1
	goto ac
ar:
	bm = base.I32_rem_u_s(v, int32(400))
	ak = bm
	goto as
aC:
	g = n + f + 304
	goto c
aB:
	g = n + f + 273
	goto c
aA:
	g = n + f + 243
	goto c
az:
	g = n + f + 212
	goto c
ay:
	g = n + f + 181
	goto c
ax:
	g = n + f + 151
	goto c
aw:
	g = n + f + 120
	goto c
av:
	g = n + f + 90
	goto c
au:
	g = n + f + 59
	goto c
at:
	g = f + 31
	goto c
aD:
	aJ = aI + -1
	al = base.I32_wrap_i64(aJ) & 65535
	bo = base.I32_div_u_s(al, int32(100))
	bp = base.I32_div_u_s(al, int32(400))
	aK = int64(uint64(aJ)>>2) - base.I64_extend_i32_u(bo) + base.I64_extend_i32_u(bp) + 1
	goto aE
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bz-U) {
		V = U
		goto aG
	}
	ar = 1
	Fn8631(m, l3, U, 3, ar, ar)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = bA
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V + 3
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	as = bB + V
	bC = 0
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(as)+2)) = uint8(bE)
	goto k
j:
	ao = w + 8
	ap = Fn9199(m, aW, ao)
	a = m.M
	x = ap - ao
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(x) <= uint32(bw-G) {
		goto aH
	}
	aq = 1
	Fn8631(m, l3, G, x, aq, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bx
aI:
	if x == 0 {
		T = H
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, by+H, w+8, x)
	T = H
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T + x
	goto k
ae:
	if aM == 9218868437227405312 {
		goto aF
	}
	goto j
af:
	s = 8
	goto ag
aj:
	an = 19580177
	goto ak
aH:
	if ap == w+8 {
		T = G
		goto l
	}
	H = G
	goto aI
r:
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bK = base.I32_rem_u_s(z, int32(100))
	if bK == 0 {
		goto aJ
	}
	av = z & 3
aK:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	p = base.B2i32(av == 0)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bM + -1 {
	case 0:
		k = j
		goto d
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	default:
	}
	k = p + j + 334
d:
	aQ = base.I64_extend_i32_u(z)
	if z != 0 {
		goto aV
	}
	aS = 0
aW:
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aT = cn*3600 + ((aQ*365+base.I64_extend_i32_u(k+-1)&65535+aS)*86400 + -62167219200) + co*60 + cp
	goto G
s:
	bG = base.I32_rem_u_s(y, int32(400))
	at = bG
	goto t
D:
	i = o + h + 304
	goto a
C:
	i = o + h + 273
	goto a
B:
	i = o + h + 243
	goto a
A:
	i = o + h + 212
	goto a
z:
	i = o + h + 181
	goto a
y:
	i = o + h + 151
	goto a
x:
	i = o + h + 120
	goto a
w:
	i = o + h + 90
	goto a
v:
	i = o + h + 59
	goto a
u:
	i = h + 31
	goto a
E:
	aO = aN + -1
	au = base.I32_wrap_i64(aO) & 65535
	bI = base.I32_div_u_s(au, int32(100))
	bJ = base.I32_div_u_s(au, int32(400))
	aP = int64(uint64(aO)>>2) - base.I64_extend_i32_u(bI) + base.I64_extend_i32_u(bJ) + 1
	goto F
aJ:
	bL = base.I32_rem_u_s(z, int32(400))
	av = bL
	goto aK
aU:
	k = p + j + 304
	goto d
aT:
	k = p + j + 273
	goto d
aS:
	k = p + j + 243
	goto d
aR:
	k = p + j + 212
	goto d
aQ:
	k = p + j + 181
	goto d
aP:
	k = p + j + 151
	goto d
aO:
	k = p + j + 120
	goto d
aN:
	k = p + j + 90
	goto d
aM:
	k = p + j + 59
	goto d
aL:
	k = j + 31
	goto d
aV:
	aR = aQ + -1
	aw = base.I32_wrap_i64(aR) & 65535
	bN = base.I32_div_u_s(aw, int32(100))
	bO = base.I32_div_u_s(aw, int32(400))
	aS = int64(uint64(aR)>>2) - base.I64_extend_i32_u(bN) + base.I64_extend_i32_u(bO) + 1
	goto aW
aX:
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bY-Z) {
		aa = Z
		goto aY
	}
	aC = 1
	Fn8631(m, l3, Z, 3, aC, aC)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = bZ
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = b0 + aa
	b1 = 0
	b2 = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(aD)+2)) = uint8(b3)
	goto i
h:
	az = A + 8
	aA = Fn9199(m, aY, az)
	a = m.M
	B = aA - az
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(B) <= uint32(bV-I) {
		goto aZ
	}
	aB = 1
	Fn8631(m, l3, I, B, aB, aB)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bW
a0:
	if B == 0 {
		Y = J
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bX+J, A+8, B)
	Y = J
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + B
	goto i
H:
	if aU == 9218868437227405312 {
		goto aX
	}
	goto h
I:
	t = 8
	goto J
M:
	ay = 19580177
	goto N
aZ:
	if aA == A+8 {
		Y = I
		goto m
	}
	J = I
	goto a0
}
func Fn9051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var O, b, P, Q, R, S, f, g, T, w, U, V, W, X, Y, Z int32
	var aa, c, ab, ac, l, h, ad, d, n, x, y, ae, z, A, o, p int32
	var af, ag, ah, ai, aj, q, ak, al, am, an, ao, r, i, ap, e, s int32
	var B, C, aq, D, E, t, u, ar, as, at, au, av, v, aw, ax, ay int32
	var az, j, k, F, G, H, I, J, K, L, N int32
	var aA, aB, aC, aD, aE int64
	O = m.G0
	b = O - 80
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn8921(m, b+8, P, Q, l2, l4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if R != 1 {
		goto k
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
l:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S != 1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+194)))
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T&base.B2i32(w == 20198636) != 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w == U {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = f
	W = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = g
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l7))))
	if X == 1 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l6)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+1)))
	if ab == 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac != l {
		q = l
		goto g
	}
	h = 1
	ad = m.G0
	d = ad - 16
	m.G0 = d
	n = h + l
	if uint32(h) <= uint32(n) {
		goto m
	}
	x = 0
	Fn8633(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
e:
	if g == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
f:
	am = 2
	*(*uint8)(unsafe.Add(a, uint32(l7)+1)) = uint8(am)
	Fn9052(m, b+8, c, aa, Z)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if an != -1 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao != r {
		v = r
		goto i
	}
	i = 1
	ap = m.G0
	e = ap - 16
	m.G0 = e
	s = i + r
	if uint32(i) <= uint32(s) {
		goto n
	}
	B = 0
	Fn8633(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q + 1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = 44
	*(*uint8)(unsafe.Add(a, uint32(ak+q))) = uint8(al)
	goto f
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aj
	goto g
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = 8
	A = y << 1
	if uint32(n) < uint32(A) {
		goto p
	}
	o = n
q:
	if uint32(o) < uint32(z) {
		goto r
	}
	p = o
s:
	Fn8635(m, d+4, y, ae, p, h, h)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if af != 1 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, ag, ah)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = A
	goto q
r:
	p = z
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	m.G0 = d + 16
	goto o
j:
	j = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = V
	k = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = W
	if k == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	if j == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto j
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	aE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = 58
	*(*uint8)(unsafe.Add(a, uint32(aw+v))) = uint8(ax)
	Fn8996(m, b+8, Y+8, l3, c, l4)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay == -1 {
		goto u
	}
	goto h
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = av
	goto i
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = 8
	E = C << 1
	if uint32(s) < uint32(E) {
		goto w
	}
	t = s
x:
	if uint32(t) < uint32(D) {
		goto y
	}
	u = t
z:
	Fn8635(m, e+4, C, aq, u, i, i)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar != 1 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = E
	goto x
y:
	u = D
	goto z
A:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au
	m.G0 = e + 16
	goto v
}
func Fn9056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aZ, b, a0, ab, a1, K, ac, c, a2, a3, L, E, F, a4, r, N int32
	var ad, ae, a5, af, ag, O, P, a6, a7, a8, a9, ba, Q, bb, bc, bd int32
	var be, ah, bf, u, bg, bh, ai, d, l, bi, e, aj, bj, bk, v, bl int32
	var bm, ak, f, n, bn, g, al, bo, bp, bq, br, w, bs, s, bt, R int32
	var am, bu, S, bv, an, ao, ap, x, bw, G, aq, bx, H, by, T, bz int32
	var U, ar, bA, V, bB, as, bC, bD, bE, y, bF, bG, at, h, o, bH int32
	var i, au, bI, bJ, z, bK, bL, av, j, p, bM, k, aw, bN, bO, bP int32
	var bQ, A, bR, t, bS, W, ax, bT, X, bU, ay, az, aA, B, bV, I int32
	var aB, bW, J, bX, Y, bY, Z, aC, bZ, aa, b0, aD, b1, b2, b3, b4 int32
	var q int32
	var b5, b6, b7, b8, aE, b9, ca, cb, aF, aG, aH, cc, cd, ce, cf, cg int64
	var aI, aJ, aK, ch, ci, aL, C, aM, aN, aO, aP, cj, ck, cl, cm, cn int64
	var aQ, aR, aS, co, cp, aT, D, aU, aV int64
	var aW, aX, aY float64
	_, _, _, _ = bs, bC, bR, b1
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	Fn8848(m, b+40, l2)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a0 != 1 {
		goto n
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	Fn8999(m, b+24, b+104)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	aE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
e:
	m.G0 = b + 144
	return
f:
	b4 = m.G0
	q = b4 - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 143
	aV = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aV)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aV)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ca = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	c = b + 100
	switch l1 & 255 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(b+120)
	a2 = Fn8682(m, b+40, 19618064, 16780778, b+24)
	a = m.M
	if a2 != 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a3 != L {
		Q = L
		goto g
	}
	E = b + 40
	F = 1
	a4 = m.G0
	r = a4 - 16
	m.G0 = r
	N = F + L
	if uint32(F) <= uint32(N) {
		goto q
	}
	ad = 0
	Fn8633(m, ad, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if K != 1 {
		goto r
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bF = base.I32_rem_u_s(y, int32(100))
	if bF == 0 {
		goto s
	}
	at = y & 3
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	o = base.B2i32(at == 0)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bH + -1 {
	case 0:
		i = h
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
	}
	i = o + h + 334
a:
	aN = base.I64_extend_i32_u(y)
	if y != 0 {
		goto E
	}
	aP = 0
F:
	cj = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aT = (aN*365+base.I64_extend_i32_u(i+-1)&65535+aP)*86400 + -62167219200 - cj + ck*3600 + cl*60 + cm
G:
	aX = float64(1000)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aY = base.F64_add(base.F64_mul(base.F64_convert_i64_s(aT), aX), base.F64_div(base.F64_convert_i32_u(bP), aX))
	bQ = m.G0
	A = bQ - 32
	m.G0 = A
	D = base.I64_reinterpret_f64(aY)
	aU = D & 9218868437227405312
	if D&4503599627370495 != 0 {
		goto H
	}
	if aU != 9218868437227405312 {
		goto h
	}
	bR = base.B2i32(-1 < D)
	if -1 < D {
		goto I
	}
	t = 9
J:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(t) <= uint32(bS-W) {
		X = W
		goto K
	}
	ax = 1
	Fn8631(m, l3, W, t, ax, ax)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = bT
K:
	if t == 0 {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < D {
		goto M
	}
	ay = 19580168
N:
	base.MemoryCopy(m, bU+X, ay, t)
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + t
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = A + 32
	goto e
o:
	if K != 1 {
		goto O
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bg = base.I32_rem_u_s(u, int32(100))
	if bg == 0 {
		goto P
	}
	ai = u & 3
Q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = base.B2i32(ai == 0)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bi + -1 {
	case 0:
		e = d
		goto b
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	default:
	}
	e = l + d + 334
b:
	aF = base.I64_extend_i32_u(u)
	if u != 0 {
		goto ab
	}
	aH = 0
ac:
	cc = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aL = (aF*365+base.I64_extend_i32_u(e+-1)&65535+aH)*86400 + -62167219200 - cc + cd*3600 + ce*60 + cf
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = base.F64_add(base.F64_div(base.F64_convert_i32_u(bq), float64(1e+06)), base.F64_convert_i64_s(aL))
	br = m.G0
	w = br - 32
	m.G0 = w
	C = base.I64_reinterpret_f64(aW)
	aM = C & 9218868437227405312
	if C&4503599627370495 != 0 {
		goto ae
	}
	if aM != 9218868437227405312 {
		goto j
	}
	bs = base.B2i32(-1 < C)
	if -1 < C {
		goto af
	}
	s = 9
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(s) <= uint32(bt-R) {
		S = R
		goto ah
	}
	am = 1
	Fn8631(m, l3, R, s, am, am)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = bu
ah:
	if s == 0 {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < C {
		goto aj
	}
	an = 19580168
ak:
	base.MemoryCopy(m, bv+S, an, s)
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + s
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = w + 32
	goto e
g:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bc = 84
	*(*uint8)(unsafe.Add(a, uint32(bb+Q))) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(b+104)
	bd = Fn8682(m, b+40, 19618064, 16780778, b+24)
	a = m.M
	if bd != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9052(m, l0, l3, ah, bf)
	a = m.M
	if be == 0 {
		goto e
	}
	Fn12726(m, ah)
	a = m.M
	goto e
al:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = ba
	goto g
q:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	af = 8
	ag = ae << 1
	if uint32(N) < uint32(ag) {
		goto am
	}
	O = N
an:
	if uint32(O) < uint32(af) {
		goto ao
	}
	P = O
ap:
	Fn8635(m, r+4, ae, a5, P, F, F)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a6 != 1 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, a7, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	O = ag
	goto an
ao:
	P = af
	goto ap
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = P
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a9
	m.G0 = r + 16
	goto al
O:
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bl = base.I32_rem_u_s(v, int32(100))
	if bl == 0 {
		goto ar
	}
	ak = v & 3
as:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = base.B2i32(ak == 0)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bn + -1 {
	case 0:
		g = f
		goto c
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	g = n + f + 334
c:
	aI = base.I64_extend_i32_u(v)
	if v != 0 {
		goto aD
	}
	aK = 0
aE:
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aL = cg*3600 + ((aI*365+base.I64_extend_i32_u(g+-1)&65535+aK)*86400 + -62167219200) + ch*60 + ci
	goto ad
P:
	bh = base.I32_rem_u_s(u, int32(400))
	ai = bh
	goto Q
aa:
	e = l + d + 304
	goto b
Z:
	e = l + d + 273
	goto b
Y:
	e = l + d + 243
	goto b
X:
	e = l + d + 212
	goto b
W:
	e = l + d + 181
	goto b
V:
	e = l + d + 151
	goto b
U:
	e = l + d + 120
	goto b
T:
	e = l + d + 90
	goto b
S:
	e = l + d + 59
	goto b
R:
	e = d + 31
	goto b
ab:
	aG = aF + -1
	aj = base.I32_wrap_i64(aG) & 65535
	bj = base.I32_div_u_s(aj, int32(100))
	bk = base.I32_div_u_s(aj, int32(400))
	aH = int64(uint64(aG)>>2) - base.I64_extend_i32_u(bj) + base.I64_extend_i32_u(bk) + 1
	goto ac
ar:
	bm = base.I32_rem_u_s(v, int32(400))
	ak = bm
	goto as
aC:
	g = n + f + 304
	goto c
aB:
	g = n + f + 273
	goto c
aA:
	g = n + f + 243
	goto c
az:
	g = n + f + 212
	goto c
ay:
	g = n + f + 181
	goto c
ax:
	g = n + f + 151
	goto c
aw:
	g = n + f + 120
	goto c
av:
	g = n + f + 90
	goto c
au:
	g = n + f + 59
	goto c
at:
	g = f + 31
	goto c
aD:
	aJ = aI + -1
	al = base.I32_wrap_i64(aJ) & 65535
	bo = base.I32_div_u_s(al, int32(100))
	bp = base.I32_div_u_s(al, int32(400))
	aK = int64(uint64(aJ)>>2) - base.I64_extend_i32_u(bo) + base.I64_extend_i32_u(bp) + 1
	goto aE
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bz-U) {
		V = U
		goto aG
	}
	ar = 1
	Fn8631(m, l3, U, 3, ar, ar)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = bA
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V + 3
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	as = bB + V
	bC = 0
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(as)+2)) = uint8(bE)
	goto k
j:
	ao = w + 8
	ap = Fn9199(m, aW, ao)
	a = m.M
	x = ap - ao
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(x) <= uint32(bw-G) {
		goto aH
	}
	aq = 1
	Fn8631(m, l3, G, x, aq, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bx
aI:
	if x == 0 {
		T = H
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, by+H, w+8, x)
	T = H
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T + x
	goto k
ae:
	if aM == 9218868437227405312 {
		goto aF
	}
	goto j
af:
	s = 8
	goto ag
aj:
	an = 19580177
	goto ak
aH:
	if ap == w+8 {
		T = G
		goto l
	}
	H = G
	goto aI
r:
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bK = base.I32_rem_u_s(z, int32(100))
	if bK == 0 {
		goto aJ
	}
	av = z & 3
aK:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	p = base.B2i32(av == 0)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bM + -1 {
	case 0:
		k = j
		goto d
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	default:
	}
	k = p + j + 334
d:
	aQ = base.I64_extend_i32_u(z)
	if z != 0 {
		goto aV
	}
	aS = 0
aW:
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aT = cn*3600 + ((aQ*365+base.I64_extend_i32_u(k+-1)&65535+aS)*86400 + -62167219200) + co*60 + cp
	goto G
s:
	bG = base.I32_rem_u_s(y, int32(400))
	at = bG
	goto t
D:
	i = o + h + 304
	goto a
C:
	i = o + h + 273
	goto a
B:
	i = o + h + 243
	goto a
A:
	i = o + h + 212
	goto a
z:
	i = o + h + 181
	goto a
y:
	i = o + h + 151
	goto a
x:
	i = o + h + 120
	goto a
w:
	i = o + h + 90
	goto a
v:
	i = o + h + 59
	goto a
u:
	i = h + 31
	goto a
E:
	aO = aN + -1
	au = base.I32_wrap_i64(aO) & 65535
	bI = base.I32_div_u_s(au, int32(100))
	bJ = base.I32_div_u_s(au, int32(400))
	aP = int64(uint64(aO)>>2) - base.I64_extend_i32_u(bI) + base.I64_extend_i32_u(bJ) + 1
	goto F
aJ:
	bL = base.I32_rem_u_s(z, int32(400))
	av = bL
	goto aK
aU:
	k = p + j + 304
	goto d
aT:
	k = p + j + 273
	goto d
aS:
	k = p + j + 243
	goto d
aR:
	k = p + j + 212
	goto d
aQ:
	k = p + j + 181
	goto d
aP:
	k = p + j + 151
	goto d
aO:
	k = p + j + 120
	goto d
aN:
	k = p + j + 90
	goto d
aM:
	k = p + j + 59
	goto d
aL:
	k = j + 31
	goto d
aV:
	aR = aQ + -1
	aw = base.I32_wrap_i64(aR) & 65535
	bN = base.I32_div_u_s(aw, int32(100))
	bO = base.I32_div_u_s(aw, int32(400))
	aS = int64(uint64(aR)>>2) - base.I64_extend_i32_u(bN) + base.I64_extend_i32_u(bO) + 1
	goto aW
aX:
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bY-Z) {
		aa = Z
		goto aY
	}
	aC = 1
	Fn8631(m, l3, Z, 3, aC, aC)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = bZ
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = b0 + aa
	b1 = 0
	b2 = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(aD)+2)) = uint8(b3)
	goto i
h:
	az = A + 8
	aA = Fn9199(m, aY, az)
	a = m.M
	B = aA - az
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(B) <= uint32(bV-I) {
		goto aZ
	}
	aB = 1
	Fn8631(m, l3, I, B, aB, aB)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bW
a0:
	if B == 0 {
		Y = J
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bX+J, A+8, B)
	Y = J
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + B
	goto i
H:
	if aU == 9218868437227405312 {
		goto aX
	}
	goto h
I:
	t = 8
	goto J
M:
	ay = 19580177
	goto N
aZ:
	if aA == A+8 {
		Y = I
		goto m
	}
	J = I
	goto a0
}
func Fn9088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aZ, b, a0, ab, a1, K, ac, c, a2, a3, L, E, F, a4, r, N int32
	var ad, ae, a5, af, ag, O, P, a6, a7, a8, a9, ba, Q, bb, bc, bd int32
	var be, ah, bf, u, bg, bh, ai, d, l, bi, e, aj, bj, bk, v, bl int32
	var bm, ak, f, n, bn, g, al, bo, bp, bq, br, w, bs, s, bt, R int32
	var am, bu, S, bv, an, ao, ap, x, bw, G, aq, bx, H, by, T, bz int32
	var U, ar, bA, V, bB, as, bC, bD, bE, y, bF, bG, at, h, o, bH int32
	var i, au, bI, bJ, z, bK, bL, av, j, p, bM, k, aw, bN, bO, bP int32
	var bQ, A, bR, t, bS, W, ax, bT, X, bU, ay, az, aA, B, bV, I int32
	var aB, bW, J, bX, Y, bY, Z, aC, bZ, aa, b0, aD, b1, b2, b3, b4 int32
	var q int32
	var b5, b6, b7, b8, aE, b9, ca, cb, aF, aG, aH, cc, cd, ce, cf, cg int64
	var aI, aJ, aK, ch, ci, aL, C, aM, aN, aO, aP, cj, ck, cl, cm, cn int64
	var aQ, aR, aS, co, cp, aT, D, aU, aV int64
	var aW, aX, aY float64
	_, _, _, _ = bs, bC, bR, b1
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	Fn8848(m, b+40, l2)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a0 != 1 {
		goto n
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	Fn8999(m, b+24, b+104)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	aE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
e:
	m.G0 = b + 144
	return
f:
	b4 = m.G0
	q = b4 - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 143
	aV = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aV)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aV)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ca = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	c = b + 100
	switch l1 & 255 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(b+120)
	a2 = Fn8682(m, b+40, 19618064, 16780778, b+24)
	a = m.M
	if a2 != 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a3 != L {
		Q = L
		goto g
	}
	E = b + 40
	F = 1
	a4 = m.G0
	r = a4 - 16
	m.G0 = r
	N = F + L
	if uint32(F) <= uint32(N) {
		goto q
	}
	ad = 0
	Fn8633(m, ad, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if K != 1 {
		goto r
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bF = base.I32_rem_u_s(y, int32(100))
	if bF == 0 {
		goto s
	}
	at = y & 3
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	o = base.B2i32(at == 0)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bH + -1 {
	case 0:
		i = h
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
	}
	i = o + h + 334
a:
	aN = base.I64_extend_i32_u(y)
	if y != 0 {
		goto E
	}
	aP = 0
F:
	cj = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aT = (aN*365+base.I64_extend_i32_u(i+-1)&65535+aP)*86400 + -62167219200 - cj + ck*3600 + cl*60 + cm
G:
	aX = float64(1000)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aY = base.F64_add(base.F64_mul(base.F64_convert_i64_s(aT), aX), base.F64_div(base.F64_convert_i32_u(bP), aX))
	bQ = m.G0
	A = bQ - 32
	m.G0 = A
	D = base.I64_reinterpret_f64(aY)
	aU = D & 9218868437227405312
	if D&4503599627370495 != 0 {
		goto H
	}
	if aU != 9218868437227405312 {
		goto h
	}
	bR = base.B2i32(-1 < D)
	if -1 < D {
		goto I
	}
	t = 9
J:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(t) <= uint32(bS-W) {
		X = W
		goto K
	}
	ax = 1
	Fn8631(m, l3, W, t, ax, ax)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = bT
K:
	if t == 0 {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < D {
		goto M
	}
	ay = 19580168
N:
	base.MemoryCopy(m, bU+X, ay, t)
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + t
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = A + 32
	goto e
o:
	if K != 1 {
		goto O
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bg = base.I32_rem_u_s(u, int32(100))
	if bg == 0 {
		goto P
	}
	ai = u & 3
Q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = base.B2i32(ai == 0)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bi + -1 {
	case 0:
		e = d
		goto b
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	default:
	}
	e = l + d + 334
b:
	aF = base.I64_extend_i32_u(u)
	if u != 0 {
		goto ab
	}
	aH = 0
ac:
	cc = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aL = (aF*365+base.I64_extend_i32_u(e+-1)&65535+aH)*86400 + -62167219200 - cc + cd*3600 + ce*60 + cf
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = base.F64_add(base.F64_div(base.F64_convert_i32_u(bq), float64(1e+06)), base.F64_convert_i64_s(aL))
	br = m.G0
	w = br - 32
	m.G0 = w
	C = base.I64_reinterpret_f64(aW)
	aM = C & 9218868437227405312
	if C&4503599627370495 != 0 {
		goto ae
	}
	if aM != 9218868437227405312 {
		goto j
	}
	bs = base.B2i32(-1 < C)
	if -1 < C {
		goto af
	}
	s = 9
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(s) <= uint32(bt-R) {
		S = R
		goto ah
	}
	am = 1
	Fn8631(m, l3, R, s, am, am)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = bu
ah:
	if s == 0 {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < C {
		goto aj
	}
	an = 19580168
ak:
	base.MemoryCopy(m, bv+S, an, s)
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + s
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = w + 32
	goto e
g:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bc = 84
	*(*uint8)(unsafe.Add(a, uint32(bb+Q))) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(b+104)
	bd = Fn8682(m, b+40, 19618064, 16780778, b+24)
	a = m.M
	if bd != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9094(m, l0, l3, ah, bf)
	a = m.M
	if be == 0 {
		goto e
	}
	Fn12726(m, ah)
	a = m.M
	goto e
al:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = ba
	goto g
q:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	af = 8
	ag = ae << 1
	if uint32(N) < uint32(ag) {
		goto am
	}
	O = N
an:
	if uint32(O) < uint32(af) {
		goto ao
	}
	P = O
ap:
	Fn8635(m, r+4, ae, a5, P, F, F)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a6 != 1 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, a7, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	O = ag
	goto an
ao:
	P = af
	goto ap
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = P
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a9
	m.G0 = r + 16
	goto al
O:
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bl = base.I32_rem_u_s(v, int32(100))
	if bl == 0 {
		goto ar
	}
	ak = v & 3
as:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = base.B2i32(ak == 0)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bn + -1 {
	case 0:
		g = f
		goto c
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	g = n + f + 334
c:
	aI = base.I64_extend_i32_u(v)
	if v != 0 {
		goto aD
	}
	aK = 0
aE:
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aL = cg*3600 + ((aI*365+base.I64_extend_i32_u(g+-1)&65535+aK)*86400 + -62167219200) + ch*60 + ci
	goto ad
P:
	bh = base.I32_rem_u_s(u, int32(400))
	ai = bh
	goto Q
aa:
	e = l + d + 304
	goto b
Z:
	e = l + d + 273
	goto b
Y:
	e = l + d + 243
	goto b
X:
	e = l + d + 212
	goto b
W:
	e = l + d + 181
	goto b
V:
	e = l + d + 151
	goto b
U:
	e = l + d + 120
	goto b
T:
	e = l + d + 90
	goto b
S:
	e = l + d + 59
	goto b
R:
	e = d + 31
	goto b
ab:
	aG = aF + -1
	aj = base.I32_wrap_i64(aG) & 65535
	bj = base.I32_div_u_s(aj, int32(100))
	bk = base.I32_div_u_s(aj, int32(400))
	aH = int64(uint64(aG)>>2) - base.I64_extend_i32_u(bj) + base.I64_extend_i32_u(bk) + 1
	goto ac
ar:
	bm = base.I32_rem_u_s(v, int32(400))
	ak = bm
	goto as
aC:
	g = n + f + 304
	goto c
aB:
	g = n + f + 273
	goto c
aA:
	g = n + f + 243
	goto c
az:
	g = n + f + 212
	goto c
ay:
	g = n + f + 181
	goto c
ax:
	g = n + f + 151
	goto c
aw:
	g = n + f + 120
	goto c
av:
	g = n + f + 90
	goto c
au:
	g = n + f + 59
	goto c
at:
	g = f + 31
	goto c
aD:
	aJ = aI + -1
	al = base.I32_wrap_i64(aJ) & 65535
	bo = base.I32_div_u_s(al, int32(100))
	bp = base.I32_div_u_s(al, int32(400))
	aK = int64(uint64(aJ)>>2) - base.I64_extend_i32_u(bo) + base.I64_extend_i32_u(bp) + 1
	goto aE
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bz-U) {
		V = U
		goto aG
	}
	ar = 1
	Fn8631(m, l3, U, 3, ar, ar)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = bA
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V + 3
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	as = bB + V
	bC = 0
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(as)+2)) = uint8(bE)
	goto k
j:
	ao = w + 8
	ap = Fn9199(m, aW, ao)
	a = m.M
	x = ap - ao
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(x) <= uint32(bw-G) {
		goto aH
	}
	aq = 1
	Fn8631(m, l3, G, x, aq, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bx
aI:
	if x == 0 {
		T = H
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, by+H, w+8, x)
	T = H
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T + x
	goto k
ae:
	if aM == 9218868437227405312 {
		goto aF
	}
	goto j
af:
	s = 8
	goto ag
aj:
	an = 19580177
	goto ak
aH:
	if ap == w+8 {
		T = G
		goto l
	}
	H = G
	goto aI
r:
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bK = base.I32_rem_u_s(z, int32(100))
	if bK == 0 {
		goto aJ
	}
	av = z & 3
aK:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	p = base.B2i32(av == 0)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bM + -1 {
	case 0:
		k = j
		goto d
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	default:
	}
	k = p + j + 334
d:
	aQ = base.I64_extend_i32_u(z)
	if z != 0 {
		goto aV
	}
	aS = 0
aW:
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aT = cn*3600 + ((aQ*365+base.I64_extend_i32_u(k+-1)&65535+aS)*86400 + -62167219200) + co*60 + cp
	goto G
s:
	bG = base.I32_rem_u_s(y, int32(400))
	at = bG
	goto t
D:
	i = o + h + 304
	goto a
C:
	i = o + h + 273
	goto a
B:
	i = o + h + 243
	goto a
A:
	i = o + h + 212
	goto a
z:
	i = o + h + 181
	goto a
y:
	i = o + h + 151
	goto a
x:
	i = o + h + 120
	goto a
w:
	i = o + h + 90
	goto a
v:
	i = o + h + 59
	goto a
u:
	i = h + 31
	goto a
E:
	aO = aN + -1
	au = base.I32_wrap_i64(aO) & 65535
	bI = base.I32_div_u_s(au, int32(100))
	bJ = base.I32_div_u_s(au, int32(400))
	aP = int64(uint64(aO)>>2) - base.I64_extend_i32_u(bI) + base.I64_extend_i32_u(bJ) + 1
	goto F
aJ:
	bL = base.I32_rem_u_s(z, int32(400))
	av = bL
	goto aK
aU:
	k = p + j + 304
	goto d
aT:
	k = p + j + 273
	goto d
aS:
	k = p + j + 243
	goto d
aR:
	k = p + j + 212
	goto d
aQ:
	k = p + j + 181
	goto d
aP:
	k = p + j + 151
	goto d
aO:
	k = p + j + 120
	goto d
aN:
	k = p + j + 90
	goto d
aM:
	k = p + j + 59
	goto d
aL:
	k = j + 31
	goto d
aV:
	aR = aQ + -1
	aw = base.I32_wrap_i64(aR) & 65535
	bN = base.I32_div_u_s(aw, int32(100))
	bO = base.I32_div_u_s(aw, int32(400))
	aS = int64(uint64(aR)>>2) - base.I64_extend_i32_u(bN) + base.I64_extend_i32_u(bO) + 1
	goto aW
aX:
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bY-Z) {
		aa = Z
		goto aY
	}
	aC = 1
	Fn8631(m, l3, Z, 3, aC, aC)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = bZ
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = b0 + aa
	b1 = 0
	b2 = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(aD)+2)) = uint8(b3)
	goto i
h:
	az = A + 8
	aA = Fn9199(m, aY, az)
	a = m.M
	B = aA - az
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(B) <= uint32(bV-I) {
		goto aZ
	}
	aB = 1
	Fn8631(m, l3, I, B, aB, aB)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bW
a0:
	if B == 0 {
		Y = J
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bX+J, A+8, B)
	Y = J
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + B
	goto i
H:
	if aU == 9218868437227405312 {
		goto aX
	}
	goto h
I:
	t = 8
	goto J
M:
	ay = 19580177
	goto N
aZ:
	if aA == A+8 {
		Y = I
		goto m
	}
	J = I
	goto a0
}
func Fn9116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aZ, b, a0, ab, a1, K, ac, c, a2, a3, L, E, F, a4, r, N int32
	var ad, ae, a5, af, ag, O, P, a6, a7, a8, a9, ba, Q, bb, bc, bd int32
	var be, ah, bf, u, bg, bh, ai, d, l, bi, e, aj, bj, bk, v, bl int32
	var bm, ak, f, n, bn, g, al, bo, bp, bq, br, w, bs, s, bt, R int32
	var am, bu, S, bv, an, ao, ap, x, bw, G, aq, bx, H, by, T, bz int32
	var U, ar, bA, V, bB, as, bC, bD, bE, y, bF, bG, at, h, o, bH int32
	var i, au, bI, bJ, z, bK, bL, av, j, p, bM, k, aw, bN, bO, bP int32
	var bQ, A, bR, t, bS, W, ax, bT, X, bU, ay, az, aA, B, bV, I int32
	var aB, bW, J, bX, Y, bY, Z, aC, bZ, aa, b0, aD, b1, b2, b3, b4 int32
	var q int32
	var b5, b6, b7, b8, aE, b9, ca, cb, aF, aG, aH, cc, cd, ce, cf, cg int64
	var aI, aJ, aK, ch, ci, aL, C, aM, aN, aO, aP, cj, ck, cl, cm, cn int64
	var aQ, aR, aS, co, cp, aT, D, aU, aV int64
	var aW, aX, aY float64
	_, _, _, _ = bs, bC, bR, b1
	aZ = m.G0
	b = aZ - 144
	m.G0 = b
	Fn8848(m, b+40, l2)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a0 != 1 {
		goto n
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	Fn8999(m, b+24, b+104)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	aE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = aE
e:
	m.G0 = b + 144
	return
f:
	b4 = m.G0
	q = b4 - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(q))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 143
	aV = 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(aV)%64) | base.I64_extend_i32_u(q+8)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(aV)%64) | base.I64_extend_i32_u(q)
	Fn8594(m, 16780435, q+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b9
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a1
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ca = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cb
	c = b + 100
	switch l1 & 255 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(b+120)
	a2 = Fn8682(m, b+40, 19618064, 16780778, b+24)
	a = m.M
	if a2 != 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a3 != L {
		Q = L
		goto g
	}
	E = b + 40
	F = 1
	a4 = m.G0
	r = a4 - 16
	m.G0 = r
	N = F + L
	if uint32(F) <= uint32(N) {
		goto q
	}
	ad = 0
	Fn8633(m, ad, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if K != 1 {
		goto r
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bF = base.I32_rem_u_s(y, int32(100))
	if bF == 0 {
		goto s
	}
	at = y & 3
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	o = base.B2i32(at == 0)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bH + -1 {
	case 0:
		i = h
		goto a
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto A
	case 8:
		goto B
	case 9:
		goto C
	case 10:
		goto D
	default:
	}
	i = o + h + 334
a:
	aN = base.I64_extend_i32_u(y)
	if y != 0 {
		goto E
	}
	aP = 0
F:
	cj = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aT = (aN*365+base.I64_extend_i32_u(i+-1)&65535+aP)*86400 + -62167219200 - cj + ck*3600 + cl*60 + cm
G:
	aX = float64(1000)
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aY = base.F64_add(base.F64_mul(base.F64_convert_i64_s(aT), aX), base.F64_div(base.F64_convert_i32_u(bP), aX))
	bQ = m.G0
	A = bQ - 32
	m.G0 = A
	D = base.I64_reinterpret_f64(aY)
	aU = D & 9218868437227405312
	if D&4503599627370495 != 0 {
		goto H
	}
	if aU != 9218868437227405312 {
		goto h
	}
	bR = base.B2i32(-1 < D)
	if -1 < D {
		goto I
	}
	t = 9
J:
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(t) <= uint32(bS-W) {
		X = W
		goto K
	}
	ax = 1
	Fn8631(m, l3, W, t, ax, ax)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	X = bT
K:
	if t == 0 {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < D {
		goto M
	}
	ay = 19580168
N:
	base.MemoryCopy(m, bU+X, ay, t)
L:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = X + t
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = A + 32
	goto e
o:
	if K != 1 {
		goto O
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bg = base.I32_rem_u_s(u, int32(100))
	if bg == 0 {
		goto P
	}
	ai = u & 3
Q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	l = base.B2i32(ai == 0)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bi + -1 {
	case 0:
		e = d
		goto b
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8:
		goto Y
	case 9:
		goto Z
	case 10:
		goto aa
	default:
	}
	e = l + d + 334
b:
	aF = base.I64_extend_i32_u(u)
	if u != 0 {
		goto ab
	}
	aH = 0
ac:
	cc = int64(*(*int32)(unsafe.Add(a, uint32(b)+88)))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aL = (aF*365+base.I64_extend_i32_u(e+-1)&65535+aH)*86400 + -62167219200 - cc + cd*3600 + ce*60 + cf
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aW = base.F64_add(base.F64_div(base.F64_convert_i32_u(bq), float64(1e+06)), base.F64_convert_i64_s(aL))
	br = m.G0
	w = br - 32
	m.G0 = w
	C = base.I64_reinterpret_f64(aW)
	aM = C & 9218868437227405312
	if C&4503599627370495 != 0 {
		goto ae
	}
	if aM != 9218868437227405312 {
		goto j
	}
	bs = base.B2i32(-1 < C)
	if -1 < C {
		goto af
	}
	s = 9
ag:
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(s) <= uint32(bt-R) {
		S = R
		goto ah
	}
	am = 1
	Fn8631(m, l3, R, s, am, am)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = bu
ah:
	if s == 0 {
		goto ai
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if -1 < C {
		goto aj
	}
	an = 19580168
ak:
	base.MemoryCopy(m, bv+S, an, s)
ai:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = S + s
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = w + 32
	goto e
g:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bc = 84
	*(*uint8)(unsafe.Add(a, uint32(bb+Q))) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4648))<<32 | base.I64_extend_i32_u(b+104)
	bd = Fn8682(m, b+40, 19618064, 16780778, b+24)
	a = m.M
	if bd != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9121(m, l0, l3, ah, bf)
	a = m.M
	if be == 0 {
		goto e
	}
	Fn12726(m, ah)
	a = m.M
	goto e
al:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Q = ba
	goto g
q:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	af = 8
	ag = ae << 1
	if uint32(N) < uint32(ag) {
		goto am
	}
	O = N
an:
	if uint32(O) < uint32(af) {
		goto ao
	}
	P = O
ap:
	Fn8635(m, r+4, ae, a5, P, F, F)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a6 != 1 {
		goto aq
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Fn8633(m, a7, a8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	O = ag
	goto an
ao:
	P = af
	goto ap
aq:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = P
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = a9
	m.G0 = r + 16
	goto al
O:
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bl = base.I32_rem_u_s(v, int32(100))
	if bl == 0 {
		goto ar
	}
	ak = v & 3
as:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	n = base.B2i32(ak == 0)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bn + -1 {
	case 0:
		g = f
		goto c
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	case 7:
		goto az
	case 8:
		goto aA
	case 9:
		goto aB
	case 10:
		goto aC
	default:
	}
	g = n + f + 334
c:
	aI = base.I64_extend_i32_u(v)
	if v != 0 {
		goto aD
	}
	aK = 0
aE:
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aL = cg*3600 + ((aI*365+base.I64_extend_i32_u(g+-1)&65535+aK)*86400 + -62167219200) + ch*60 + ci
	goto ad
P:
	bh = base.I32_rem_u_s(u, int32(400))
	ai = bh
	goto Q
aa:
	e = l + d + 304
	goto b
Z:
	e = l + d + 273
	goto b
Y:
	e = l + d + 243
	goto b
X:
	e = l + d + 212
	goto b
W:
	e = l + d + 181
	goto b
V:
	e = l + d + 151
	goto b
U:
	e = l + d + 120
	goto b
T:
	e = l + d + 90
	goto b
S:
	e = l + d + 59
	goto b
R:
	e = d + 31
	goto b
ab:
	aG = aF + -1
	aj = base.I32_wrap_i64(aG) & 65535
	bj = base.I32_div_u_s(aj, int32(100))
	bk = base.I32_div_u_s(aj, int32(400))
	aH = int64(uint64(aG)>>2) - base.I64_extend_i32_u(bj) + base.I64_extend_i32_u(bk) + 1
	goto ac
ar:
	bm = base.I32_rem_u_s(v, int32(400))
	ak = bm
	goto as
aC:
	g = n + f + 304
	goto c
aB:
	g = n + f + 273
	goto c
aA:
	g = n + f + 243
	goto c
az:
	g = n + f + 212
	goto c
ay:
	g = n + f + 181
	goto c
ax:
	g = n + f + 151
	goto c
aw:
	g = n + f + 120
	goto c
av:
	g = n + f + 90
	goto c
au:
	g = n + f + 59
	goto c
at:
	g = f + 31
	goto c
aD:
	aJ = aI + -1
	al = base.I32_wrap_i64(aJ) & 65535
	bo = base.I32_div_u_s(al, int32(100))
	bp = base.I32_div_u_s(al, int32(400))
	aK = int64(uint64(aJ)>>2) - base.I64_extend_i32_u(bo) + base.I64_extend_i32_u(bp) + 1
	goto aE
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bz-U) {
		V = U
		goto aG
	}
	ar = 1
	Fn8631(m, l3, U, 3, ar, ar)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	V = bA
aG:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V + 3
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	as = bB + V
	bC = 0
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(as))) = uint16(bD)
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(as)+2)) = uint8(bE)
	goto k
j:
	ao = w + 8
	ap = Fn9199(m, aW, ao)
	a = m.M
	x = ap - ao
	bw = *(*int32)(unsafe.Add(a, uint32(l3)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(x) <= uint32(bw-G) {
		goto aH
	}
	aq = 1
	Fn8631(m, l3, G, x, aq, aq)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	H = bx
aI:
	if x == 0 {
		T = H
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, by+H, w+8, x)
	T = H
l:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = T + x
	goto k
ae:
	if aM == 9218868437227405312 {
		goto aF
	}
	goto j
af:
	s = 8
	goto ag
aj:
	an = 19580177
	goto ak
aH:
	if ap == w+8 {
		T = G
		goto l
	}
	H = G
	goto aI
r:
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	bK = base.I32_rem_u_s(z, int32(100))
	if bK == 0 {
		goto aJ
	}
	av = z & 3
aK:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	p = base.B2i32(av == 0)
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch bM + -1 {
	case 0:
		k = j
		goto d
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	default:
	}
	k = p + j + 334
d:
	aQ = base.I64_extend_i32_u(z)
	if z != 0 {
		goto aV
	}
	aS = 0
aW:
	co = int64(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	cp = int64(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	aT = cn*3600 + ((aQ*365+base.I64_extend_i32_u(k+-1)&65535+aS)*86400 + -62167219200) + co*60 + cp
	goto G
s:
	bG = base.I32_rem_u_s(y, int32(400))
	at = bG
	goto t
D:
	i = o + h + 304
	goto a
C:
	i = o + h + 273
	goto a
B:
	i = o + h + 243
	goto a
A:
	i = o + h + 212
	goto a
z:
	i = o + h + 181
	goto a
y:
	i = o + h + 151
	goto a
x:
	i = o + h + 120
	goto a
w:
	i = o + h + 90
	goto a
v:
	i = o + h + 59
	goto a
u:
	i = h + 31
	goto a
E:
	aO = aN + -1
	au = base.I32_wrap_i64(aO) & 65535
	bI = base.I32_div_u_s(au, int32(100))
	bJ = base.I32_div_u_s(au, int32(400))
	aP = int64(uint64(aO)>>2) - base.I64_extend_i32_u(bI) + base.I64_extend_i32_u(bJ) + 1
	goto F
aJ:
	bL = base.I32_rem_u_s(z, int32(400))
	av = bL
	goto aK
aU:
	k = p + j + 304
	goto d
aT:
	k = p + j + 273
	goto d
aS:
	k = p + j + 243
	goto d
aR:
	k = p + j + 212
	goto d
aQ:
	k = p + j + 181
	goto d
aP:
	k = p + j + 151
	goto d
aO:
	k = p + j + 120
	goto d
aN:
	k = p + j + 90
	goto d
aM:
	k = p + j + 59
	goto d
aL:
	k = j + 31
	goto d
aV:
	aR = aQ + -1
	aw = base.I32_wrap_i64(aR) & 65535
	bN = base.I32_div_u_s(aw, int32(100))
	bO = base.I32_div_u_s(aw, int32(400))
	aS = int64(uint64(aR)>>2) - base.I64_extend_i32_u(bN) + base.I64_extend_i32_u(bO) + 1
	goto aW
aX:
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 2 < uint32(bY-Z) {
		aa = Z
		goto aY
	}
	aC = 1
	Fn8631(m, l3, Z, 3, aC, aC)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aa = bZ
aY:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = aa + 3
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = b0 + aa
	b1 = 0
	b2 = int32(*(*uint16)(unsafe.Add(a, _consts[135])))
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(aD)+2)) = uint8(b3)
	goto i
h:
	az = A + 8
	aA = Fn9199(m, aY, az)
	a = m.M
	B = aA - az
	bV = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(B) <= uint32(bV-I) {
		goto aZ
	}
	aB = 1
	Fn8631(m, l3, I, B, aB, aB)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = bW
a0:
	if B == 0 {
		Y = J
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, bX+J, A+8, B)
	Y = J
m:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Y + B
	goto i
H:
	if aU == 9218868437227405312 {
		goto aX
	}
	goto h
I:
	t = 8
	goto J
M:
	ay = 19580177
	goto N
aZ:
	if aA == A+8 {
		Y = I
		goto m
	}
	J = I
	goto a0
}
func Fn9174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, p, q, f, g, h, i, x, y, z, r, A, B, j, n int32
	var C, D, k, o, E, F, l, G, c, H, d, I, e int32
	var J, K, L, N, O, P, s, t, u int64
	var v float64
	w = m.G0
	b = w - 80
	m.G0 = b
	Fn8853(m, b+24, l2)
	a = m.M
	p = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x != p {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = K
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	l = p
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 80
	return
c:
	I = m.G0
	e = I - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(e))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 79
	u = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(u)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(u)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	t = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(t)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(t)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	s = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(s)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(s)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	switch l1 & 255 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	A = Fn8850(m, b+8, b+24)
	a = m.M
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	N = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = N
	l = r
	goto a
g:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	v = float64(1000)
	o = 255
	E = Fn9185(m, b+24, base.F64_add(base.F64_div(base.F64_convert_i32_u(i), v), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(h&o), float64(3.6e+06)), base.F64_mul(base.F64_convert_i32_u(g&o), float64(60000))), base.F64_mul(base.F64_convert_i32_u(f&o), v))), k, k)
	a = m.M
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F
	P = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = P
	l = k
	goto a
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 64
	n = 255
	C = Fn9185(m, b+24, base.F64_add(base.F64_div(base.F64_convert_i32_u(i), float64(1e+06)), base.F64_add(base.F64_add(base.F64_mul(base.F64_convert_i32_u(h&n), float64(3600)), base.F64_mul(base.F64_convert_i32_u(g&n), float64(60))), base.F64_convert_i32_u(f&n))), j, j)
	a = m.M
	if C != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = O
	l = j
	goto a
}
func Fn9194(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, q, ax, n, ay, j, J, D, E, K, L, N, F, O, az int32
	var P, G, H, o, r, Q, R, aA, k, S, s, aB, aC, aD, t, T int32
	var aE, u, v, aF, aG, U, g, V, W, X, Y, Z, I, aa, aH, ab int32
	var aI, i, ac, aJ, d, h, w, aK, aL, aM, x, ad, ae, af, f, ag int32
	var aN, c, ah, y, aO, aP, aQ, aR, z, aS, aT, aU, e, ai, aj, ak int32
	var p, A, al, aV, l, aW, B, aX, aY, aZ, C, am, an, ao, ap, aq int32
	var ar, as, at int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int64
	var bg, bh, bi, bj, au, bk, bl, bm, bn, av, bo, bp, bq, br, bs int64
	aw = m.G0
	b = aw - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if ax&32 != 0 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, _consts[137]))
	if 1073741823 < n {
		j = q
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = n + 1
	if n == 1073741823 {
		j = q
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = n
	if n != 0 {
		j = q
		goto b
	}
	Fn2144(m, 20190240)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = ay
b:
	if j == 20213584 {
		goto e
	}
	J = 20213584
	D = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if D != 0 {
		goto p
	}
	E = j
q:
	if E != J {
		goto r
	}
	H = 1
f:
	if H != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741824 <= o {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = o + 1
	if o == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, 20213584)
	a = m.M
c:
	r = Fn12723(m, 8)
	a = m.M
	if r == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 99
	*(*int32)(unsafe.Add(a, uint32(r))) = 19599209
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19578072
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
a:
	m.G0 = b + 80
	return
t:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = 0
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	if v == aE {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140]))) = aG + -1
	Fn2197(m, v)
	a = m.M
	g = v
v:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[7]))
	X = *(*int32)(unsafe.Add(a, uint32(W+3836)))
	Y = X + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	I = g + -8
	*(*int32)(unsafe.Add(a, uint32(Z))) = I
	aa = g + -4
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | aH&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = V
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = V
	ab = W + 3824
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = X
	*(*int32)(unsafe.Add(a, uint32(Y))) = I
	i = g
w:
	if i == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac + 1
x:
	aJ = m.G0
	d = aJ - 80
	m.G0 = d
	h = Fn571(m, l1)
	a = m.M
	if h != 0 {
		goto y
	}
	w = Fn4125(m)
	a = m.M
	if w == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aL = *(*int32)(unsafe.Add(a, _consts[133]))
	if aL == 2 {
		goto A
	}
	Fn8564(m, d+79)
	a = m.M
A:
	aM = *(*int32)(unsafe.Add(a, _consts[134]))
	if aK == aM {
		goto B
	}
	Fn8565(m, d+40, w)
	a = m.M
C:
	x = d + 40
	a4 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(d))) = a7
	Fn8600(m, 19764688, 29, d, 19763416, 19764720)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aA = m.G0
	k = aA - 48
	m.G0 = k
	S = Fn1843(m, l1)
	a = m.M
	if S == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	T = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = k + 48
	goto a
d:
	H = G
	goto f
p:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if N < 1 {
		G = L
		goto d
	}
	F = D + 16
	O = N
F:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if az == J {
		goto G
	}
	P = O + -1
	if P == 0 {
		G = L
		goto d
	}
	F = F + 4
	O = P
	goto F
H:
	G = 0
	goto d
r:
	K = *(*int32)(unsafe.Add(a, uint32(E+128)))
	if K != 0 {
		E = K
		goto q
	}
	goto H
G:
	H = 1
	goto f
D:
	s = Fn4125(m)
	a = m.M
	if s == 0 {
		goto I
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aC = *(*int32)(unsafe.Add(a, _consts[133]))
	if aC == 2 {
		goto J
	}
	Fn8564(m, k+47)
	a = m.M
J:
	aD = *(*int32)(unsafe.Add(a, _consts[134]))
	if aB == aD {
		goto K
	}
	Fn8565(m, k+8, s)
	a = m.M
L:
	t = k + 8
	a0 = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	T = 1
	goto E
K:
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn8566(m, k+8)
	a = m.M
	goto L
u:
	U = Fn4220(m, 20190240)
	a = m.M
	if U != 0 {
		g = U
		goto v
	}
	Fn1777(m, 20193444)
	a = m.M
	i = 0
	goto w
g:
	af = 8
	f = b + af
	ag = 0
	aN = m.G0
	c = aN - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	ah = Fn597(m, h, c+af)
	a = m.M
	if ah < ag {
		goto M
	}
	if ah != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
h:
	m.G0 = c + 96
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch aT {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bj
	aU = m.G0
	e = aU - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(e))) = 19765996
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 48
	au = 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(au)%64) | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(au)%64) | base.I64_extend_i32_u(e)
	Fn8594(m, 16780435, e+16, 19766032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8570(m, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	if ae != 0 {
		goto i
	}
	Fn2144(m, l1)
	a = m.M
i:
	m.G0 = d + 80
	goto g
z:
	Fn8566(m, d+40)
	a = m.M
	goto C
Q:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto j
	}
	Fn2144(m, h)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto a
	}
	Fn2144(m, i)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	z = c + 56
	a8 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = bf
	aS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aS
	goto h
R:
	Fn8566(m, c+56)
	a = m.M
	goto k
S:
	Fn8565(m, c+56, y)
	a = m.M
	goto k
N:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto h
M:
	y = Fn4125(m)
	a = m.M
	if y == 0 {
		goto R
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aP = *(*int32)(unsafe.Add(a, _consts[133]))
	if aP == 2 {
		goto T
	}
	Fn8564(m, c+95)
	a = m.M
T:
	aQ = *(*int32)(unsafe.Add(a, _consts[134]))
	if aO != aQ {
		goto S
	}
	Fn8570(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ak = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741824 <= ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = ak + 1
U:
	p = b + 8
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = 20214836
	aV = m.G0
	l = aV - 48
	m.G0 = l
	aW = Fn1807(m, i, A, al)
	a = m.M
	if -1 < aW {
		av = 0
		goto V
	}
	B = Fn4125(m)
	a = m.M
	if B == 0 {
		goto W
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aY = *(*int32)(unsafe.Add(a, _consts[133]))
	if aY == 2 {
		goto X
	}
	Fn8564(m, l+47)
	a = m.M
X:
	aZ = *(*int32)(unsafe.Add(a, _consts[134]))
	if aX == aZ {
		goto Y
	}
	Fn8565(m, l+8, B)
	a = m.M
Z:
	C = l + 8
	bk = *(*int64)(unsafe.Add(a, uint32(C)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(C)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = bn
	av = 1
V:
	*(*int64)(unsafe.Add(a, uint32(p))) = av
	am = *(*int32)(unsafe.Add(a, _consts[141]))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, _consts[141])) = an
	if an != 0 {
		goto l
	}
	Fn2144(m, al)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ap
	if ap != 0 {
		goto m
	}
	Fn2144(m, A)
	a = m.M
m:
	m.G0 = l + 48
	bo = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bo != 1 {
		goto g
	}
	goto Q
P:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto n
	}
	Fn2144(m, h)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto a
Y:
	Fn8570(m, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn8566(m, l+8)
	a = m.M
	goto Z
}
func Fn9788(m *base.Module, l0 int32) {
	a := m.M
	var b, s, i, t, e, j, u, k, l, v, w, n, x, y, o, z int32
	var A, X, Y, B, C, Z, c, aa, ab, D, E, F, G, H, p, I int32
	var f, ac, ad, J, K, L, d, ae, af, N, O, P, Q, q, R, g int32
	var ag, ah, S, T, U, ai int32
	var aj, r, ak, V, W, h int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if i == 0 {
		} else {
			t = i << 4
			if t+i == -25 {
			} else {
				Fn12726(m, s-t+-16)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+68))
		if j == 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)+76))
			if u == 0 {
			} else {
				aj = *(*int64)(unsafe.Add(a, uint32(e)))
				k = e
				l = e + 8
				v = u
				r = (aj ^ -1) & -9187201950435737472
				for {
					if r != 0 {
						o = k
						z = l
						h = r
					} else {
						w = k
						n = l
						for {
							x = n + 8
							y = w + -128
							ak = *(*int64)(unsafe.Add(a, uint32(n)))
							V = -9187201950435737472
							W = ak & V
							if W == V {
								w = y
								n = x
								continue
							}
							break
							break
						}
						o = y
						z = x
						h = W ^ -9187201950435737472
					}
					A = o - base.I32_wrap_i64(base.I64_ctz(h))<<1&240
					X = *(*int32)(unsafe.Add(a, uint32(A+-16)))
					if X == 0 {
					} else {
						Y = *(*int32)(unsafe.Add(a, uint32(A+-12)))
						Fn12726(m, Y)
						a = m.M
					}
					B = v + -1
					if B != 0 {
						k = o
						l = z
						v = B
						r = (h + -1) & h
						continue
					}
					break
					break
				}
			}
			C = j << 4
			if C+j == -25 {
			} else {
				Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
				Fn12726(m, Z-C+-16)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if c == 0 {
	} else {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[131]))
		if aa < ab {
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
			p = G
			I = H
			for {
				f = *(*int32)(unsafe.Add(a, uint32(p)))
				ac = 0
				ad = *(*int32)(unsafe.Add(a, _consts[131]))
				if ac < ad {
					J = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < J {
					} else {
						K = J + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = K
						if K != 0 {
						} else {
							Fn2144(m, f)
							a = m.M
						}
					}
				} else {
					Fn8601(m, f)
					a = m.M
				}
				L = I + -1
				if L != 0 {
					p = p + 8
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
		ae = 0
		af = *(*int32)(unsafe.Add(a, _consts[131]))
		if ae < af {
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
		q = P
		R = Q
		for {
			g = *(*int32)(unsafe.Add(a, uint32(q)))
			ag = 0
			ah = *(*int32)(unsafe.Add(a, _consts[131]))
			if ag < ah {
				S = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < S {
				} else {
					T = S + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = T
					if T != 0 {
					} else {
						Fn2144(m, g)
						a = m.M
					}
				}
			} else {
				Fn8601(m, g)
				a = m.M
			}
			U = R + -1
			if U != 0 {
				q = q + 4
				R = U
				continue
			}
			break
			break
		}
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ai == 0 {
	} else {
		Fn12726(m, P)
		a = m.M
	}
	Fn12726(m, b)
	a = m.M
	return
}
func Fn10167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aZ, b, B, e, aa, a0, a1, ab, a2, a3, a4, ac, a5, a6, ad, a7 int32
	var a8, ae, af, t, ag, a9, ba, ah, bb, ai, aj, bc, bd, ak, al, be int32
	var bf, am, C, an, u, bg, D, ao, ap, bh, v, E, g, bi, aq, F int32
	var G, bj, ar, H, I, bk, as, J, K, bl, at, L, N, bm, au, av int32
	var O, bn, aw, h, bo, w, f, bp, ax, P, bq, ay, Q, br, az, R int32
	var bs, aA, S, bt, aB, T, x, bu, aC, y, c, d, z, A, U, aD int32
	var aE, k, l, n, o, p, aF, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, q, bG, bH, bI, bJ, bK, bL, bM, r, aG, i, aH, s, bN int32
	var bO, bP, aI, bQ, bR, aJ, aK, j, bS, aL, bT, aM, bU, aN, bV, V int32
	var aO, W, bW, aP, aQ, aR, X, aS, bX, aT, bY, aU, aV, aW, bZ, b0 int32
	var b1, Y, Z, aX, aY, b2 int32
	aZ = m.G0
	b = aZ - 16
	m.G0 = b
	B = l2 - l3
	if uint32(B) < 5 {
		goto m
	}
	e = l1 + l3
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((aa+-48)&255) < 10 {
		goto n
	}
	a0 = 9
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a0)
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
b:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bH != 1 {
		goto o
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bI)
c:
	m.G0 = b + 16
	return
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(q)
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bG)
	goto b
p:
	bE = 24
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bE)
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bF)
	goto b
q:
	bC = 22
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bC)
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bD)
	goto b
r:
	bA = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bA)
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bB)
	goto b
m:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(by)
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bz)
	goto b
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if !(uint32((ab+-48)&255) < 10) {
		a2 = 9
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a2)
		a3 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a3)
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if a4 != 58 {
		goto r
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if !(uint32((ac+-48)&255) < 10) {
		a5 = 10
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a5)
		a6 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a6)
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if !(uint32((ad+-48)&255) < 10) {
		a7 = 10
		*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a7)
		a8 = 1
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a8)
		goto b
	}
	ae = ab + aa*10
	if 39 < uint32(ae&255) {
		goto q
	}
	af = ad + ac*10
	if 75 < uint32(af&255) {
		goto s
	}
	t = l3 + 5
	if uint32(t) < uint32(l2) {
		goto t
	}
	ag = 0
	n = t
	o = ag
	p = ag
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	aF = -16
	bv = af + aF
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bv)
	bw = ae + aF
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	bx = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bx)
	goto b
t:
	ah = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	if bb != 58 {
		n = t
		o = ah
		p = ah
		goto f
	}
	ai = l3 + 6
	if uint32(l2) <= uint32(ai) {
		goto u
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ai))))
	if uint32((aj+-48)&255) < 10 {
		goto v
	}
u:
	bc = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bc)
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bd)
	goto b
s:
	a9 = 23
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a9)
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ba)
	goto b
v:
	ak = l3 + 7
	if uint32(l2) <= uint32(ak) {
		goto w
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ak))))
	if uint32((al+-48)&255) < 10 {
		goto x
	}
w:
	be = 11
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(be)
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bf)
	goto b
x:
	am = al + aj*10
	if 75 < uint32(am&255) {
		goto p
	}
	C = am + -16
	an = 0
	u = l3 + 8
	if uint32(l2) <= uint32(u) {
		n = u
		o = an
		p = C
		goto f
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	if bg&253 != 44 {
		n = u
		o = an
		p = C
		goto f
	}
	D = l3 + 9
	if l4&1 == 0 {
		goto y
	}
	ao = 26
	ap = l2 + -9
	if ap == l3 {
		q = ao
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	v = (bh + -48) & 255
	if 9 < uint32(v) {
		q = ao
		goto d
	}
	E = 1
	g = ap - l3
	if g == E {
		c = E
		d = v
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	aq = (bi + -48) & 255
	if 9 < uint32(aq) {
		c = E
		d = v
		goto a
	}
	F = v*10 + aq
	G = 2
	if g == G {
		c = G
		d = F
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	ar = (bj + -48) & 255
	if 9 < uint32(ar) {
		c = G
		d = F
		goto a
	}
	H = F*10 + ar
	I = 3
	if g == I {
		c = I
		d = H
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	as = (bk + -48) & 255
	if 9 < uint32(as) {
		c = I
		d = H
		goto a
	}
	J = H*10 + as
	K = 4
	if g == K {
		c = K
		d = J
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	at = (bl + -48) & 255
	if 9 < uint32(at) {
		c = K
		d = J
		goto a
	}
	L = J*10 + at
	N = 5
	if g == N {
		c = N
		d = L
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	au = (bm + -48) & 255
	if 9 < uint32(au) {
		c = N
		d = L
		goto a
	}
	av = L*10 + au
	O = 6
	if g == O {
		k = O
		l = av
		goto e
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if 10 <= uint32((bn+-48)&255) {
		k = O
		l = av
		goto e
	}
	q = 25
	goto d
e:
	n = k + l3 + 9
	o = l
	p = C
	goto f
a:
	z = 10
	A = 6 - c
	U = 1
z:
	if A&1 == 0 {
		aE = U
		goto A
	}
	aD = U * z
	if A == 1 {
		goto B
	}
	aE = aD
A:
	z = z * z
	A = int32(uint32(A) >> 1)
	U = aE
	goto z
y:
	aw = 26
	if uint32(l2) <= uint32(D) {
		q = aw
		goto d
	}
	h = l1 + D
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = (bo + -48) & 255
	if 9 < uint32(w) {
		q = aw
		goto d
	}
	f = B + -9
	if f == 1 {
		c = 1
		d = w
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	ax = (bp + -48) & 255
	if !(uint32(ax) <= 9) {
		c = 1
		d = w
		goto a
	}
	P = w*10 + ax
	if f == 2 {
		c = 2
		d = P
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	ay = (bq + -48) & 255
	if !(uint32(ay) <= 9) {
		c = 2
		d = P
		goto a
	}
	Q = P*10 + ay
	if f == 3 {
		c = 3
		d = Q
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	az = (br + -48) & 255
	if !(uint32(az) <= 9) {
		c = 3
		d = Q
		goto a
	}
	R = Q*10 + az
	if f == 4 {
		c = 4
		d = R
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	aA = (bs + -48) & 255
	if !(uint32(aA) <= 9) {
		c = 4
		d = R
		goto a
	}
	S = R*10 + aA
	if f == 5 {
		c = 5
		d = S
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	aB = (bt + -48) & 255
	if !(uint32(aB) <= 9) {
		c = 5
		d = S
		goto a
	}
	T = S*10 + aB
	if f == 6 {
		k = 6
		l = T
		goto e
	}
	x = 15
C:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(e+x))))
	if 9 < uint32((bu+-48)&255) {
		goto D
	}
	aC = x + 1
	if B != aC {
		x = aC
		goto C
	}
	y = f
E:
	if 6 <= uint32(y) {
		k = y
		l = T
		goto e
	}
	c = y
	d = T
	goto a
D:
	y = x + -9
	goto E
B:
	k = c
	l = aD * d
	goto e
o:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(r) < uint32(l2) {
		goto F
	}
	aX = 0
	aY = l3
G:
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(bK)
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = aX
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b2)
	goto c
F:
	aG = 1
	i = r + aG
	aH = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	if 121 < s {
		goto I
	}
	switch s + -43 {
	case 0:
		aK = aG
		j = i
		goto i
	case 1:
		goto j
	case 2:
		aJ = i
		goto k
	default:
	}
	if s == 90 {
		Y = aH
		Z = i
		goto g
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bN = 13
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bN)
	goto c
g:
	if uint32(Z) < uint32(l2) {
		goto H
	}
	aX = 1
	aY = Y
	goto G
i:
	if uint32(l2) <= uint32(j) {
		goto J
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	aL = (bS + -48) & 255
	if uint32(aL) < 10 {
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bT = 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bT)
	goto c
k:
	aK = -1
	j = aJ
	goto i
L:
	if uint32(l2) <= uint32(i) {
		goto M
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	if bO == 136 {
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bP = 13
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bP)
	goto c
I:
	if s == 226 {
		goto L
	}
	if s != 122 {
		goto j
	}
	Y = aH
	Z = i
	goto g
N:
	aI = r + 2
	if uint32(l2) <= uint32(aI) {
		goto O
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aI))))
	if bQ == 146 {
		goto P
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bR = 13
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bR)
	goto c
P:
	aJ = r + 3
	goto k
K:
	aM = j + 1
	if uint32(l2) <= uint32(aM) {
		goto Q
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aM))))
	aN = (bU + -48) & 255
	if uint32(aN) < 10 {
		goto R
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bV = 14
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bV)
	goto c
R:
	V = j + 2
	if uint32(l2) <= uint32(V) {
		goto h
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	if aO != 58 {
		goto S
	}
	W = j + 3
	if uint32(l2) <= uint32(W) {
		goto h
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+W))))
	aP = bW + -48
	if uint32(aP&255) < 10 {
		aR = aP
		X = W
		goto l
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b1 = 15
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b1)
	goto c
l:
	aS = X + 1
	if uint32(l2) <= uint32(aS) {
		goto T
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aS))))
	aT = bX + -48
	if uint32(aT&255) < 10 {
		goto U
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bY = 15
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bY)
	goto c
S:
	aQ = aO + -48
	if 10 <= uint32(aQ&255) {
		goto h
	}
	aR = aQ
	X = V
	goto l
U:
	aU = 255
	aV = aT&aU*60 + aR&aU*600
	if 3599 < uint32(aV) {
		goto V
	}
	aW = (aN*3600 + aL*36000 + aV) * aK
	if uint32(aW+-86400) < 4294794497 {
		goto W
	}
	Y = aW
	Z = X + 2
	goto g
V:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	b0 = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b0)
	goto c
W:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	bZ = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bZ)
	goto c
}
func Fn10296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, d, u, K, L, p, N, O, v, i, P, Q, R, S int32
	var e, w, x, T, U, V, W, j, y, X, z, c, Y, k, A, Z int32
	var g, aa, ab, B, h, q, C, r, s, D, ac, f, l, E, t, n int32
	var F, ad, ae, af, G, H, o, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	I = m.G0
	b = I - 128
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn10267(m, b, J+8, l3, l4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == -1 {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
c:
	m.G0 = b + 128
	return
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if K != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = Fn862(m, L, d)
	a = m.M
	if p != 0 {
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	v = O + 88
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if i == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[133]))
	if Q == 2 {
		goto l
	}
	R = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = R
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 127
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	if T != 2 {
		goto m
	}
	Fn4273(m, x)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = w
	V = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if V == U {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 16
l:
	W = *(*int32)(unsafe.Add(a, _consts[134]))
	if P == W {
		goto n
	}
	j = b + 88
	y = 0
	X = m.G0
	z = 48
	c = X - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Y)
	Fn11411(m, c+36, c+47)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ap
	m.G0 = c + z
d:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if p != 0 {
		goto o
	}
	o = b + 88
	aq = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
p:
	au = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn10417(m, l0, b, ag)
	a = m.M
	goto c
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	goto g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if n == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10416(m, b+40, ae, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af != 0 {
		goto p
	}
	goto g
n:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = b + 88
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if k == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	h = Z
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
t:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if r != 0 {
		goto u
	}
	t = 0
	goto b
m:
	Fn11406(m, e+4)
	a = m.M
	goto e
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		h = 0
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[131]))
	if ab <= aa {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	h = g
	goto a
u:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= D {
		t = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	t = ac
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	goto d
}
func Fn10421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, b, N, u, O, P, v, o, Q, R, w, f, S, T, U, V int32
	var d, x, y, W, X, Y, Z, g, z, aa, A, c, ab, h, B, i int32
	var ac, ad, C, p, D, j, q, E, r, s, F, e, k, G, ae, t int32
	var l, H, af, I, ag, ah, J, K, n, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	L = m.G0
	b = L - 128
	m.G0 = b
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if N != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = u + 1
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	o = Fn859(m, O, b+52, -2147483646, v)
	a = m.M
	if o != 0 {
		goto c
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	w = R + 88
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	if f == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	if T == 2 {
		goto l
	}
	U = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = U
	y = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + 127
	W = *(*int32)(unsafe.Add(a, _consts[133]))
	if W != 2 {
		goto m
	}
	Fn4273(m, y)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = x
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if Y == X {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = d + 16
l:
	Z = *(*int32)(unsafe.Add(a, _consts[134]))
	if S == Z {
		goto n
	}
	g = b + 88
	z = 0
	aa = m.G0
	A = 48
	c = aa - A
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(z)
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ab)
	Fn11411(m, c+36, c+47)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = am
	m.G0 = c + A
c:
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = K
	if K != 0 {
		goto e
	}
	Fn2144(m, l3)
	a = m.M
e:
	if o != 0 {
		goto o
	}
	n = b + 88
	an = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
p:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn10417(m, l0, b+48, l3)
	a = m.M
q:
	m.G0 = b + 128
	return
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	goto f
a:
	l = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if l == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
g:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < I {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = I + 1
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10594(m, b+8, ag, b+48)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ah == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	t = ae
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
	h = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if h == 0 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B < 1073741824 {
		p = h
		D = B
		goto h
	}
	j = h
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
w:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+8))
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
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
	j = p
	goto b
v:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if i == 0 {
		j = 0
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[131]))
	if ad <= ac {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		j = i
		goto b
	}
	p = i
	D = C
	goto h
x:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if F < 1073741824 {
		goto s
	}
	t = s
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19765396
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(G)
	goto c
}
func Fn10523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, d, u, K, L, p, N, O, v, i, P, Q, R, S int32
	var e, w, x, T, U, V, W, j, y, X, z, c, Y, k, A, Z int32
	var g, aa, ab, B, h, q, C, r, s, D, ac, f, l, E, t, n int32
	var F, ad, ae, af, G, H, o, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	I = m.G0
	b = I - 128
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn10249(m, b, J+8, l3, l4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == -1 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
c:
	m.G0 = b + 128
	return
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if K != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = Fn862(m, L, d)
	a = m.M
	if p != 0 {
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	v = O + 88
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if i == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[133]))
	if Q == 2 {
		goto l
	}
	R = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = R
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 127
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	if T != 2 {
		goto m
	}
	Fn4273(m, x)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = w
	V = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if V == U {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 16
l:
	W = *(*int32)(unsafe.Add(a, _consts[134]))
	if P == W {
		goto n
	}
	j = b + 88
	y = 0
	X = m.G0
	z = 48
	c = X - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Y)
	Fn11411(m, c+36, c+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ao
	m.G0 = c + z
d:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if p != 0 {
		goto o
	}
	o = b + 88
	ap = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn10570(m, l0, b, l3)
	a = m.M
	goto c
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	goto g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if n == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10416(m, b+40, ae, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af != 0 {
		goto p
	}
	goto g
n:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = b + 88
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if k == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	h = Z
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
t:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if r != 0 {
		goto u
	}
	t = 0
	goto b
m:
	Fn11406(m, e+4)
	a = m.M
	goto e
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		h = 0
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[131]))
	if ab <= aa {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	h = g
	goto a
u:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= D {
		t = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	t = ac
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	goto d
}
func Fn10617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, j, E, F, G, H, I, J, K, e, k, l, L, n int32
	var f, o, N, O, p, q, c, r, P, Q, s, t, u, i, R, S int32
	var v, T, U, V, d, W, X, Y, Z, aa, w, x, ab, g, h, y int32
	var z, A, B int32
	var ac, ad int64
	C = m.G0
	b = C - 128
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if D != 0 {
		goto g
	}
	j = 0
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+189)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+188)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+191)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+187)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+192)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+186)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+190)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if e == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(F)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(l)
	L = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if L != 0 {
		goto i
	}
	n = l
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if f == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+193)))
	*(*uint8)(unsafe.Add(a, uint32(b)+46)) = uint8(N)
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	O = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	p = 8
	Fn10267(m, b+80, O+p, l2, b+p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == -1 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = l1 + 185
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	t = l1 + 184
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1 + 152
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 127
	u = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	if -1 < i {
		goto l
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, S, 16907809)
	a = m.M
	d = R
b:
	if d == 0 {
		goto m
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Fn10243(m, l0+8, d, 0, b+80, b+48, W, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+193)) = uint8(ab)
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+144)) = ad
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if h == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	if g == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	m.G0 = b + 128
	return
g:
	j = l1 + 172
	goto h
i:
	n = l1 + 180
	goto j
m:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	switch r {
	case 0:
		goto n
	case 1:
		goto o
	default:
		goto a
	}
l:
	if u != 0 {
		v = 0
		T = Fn3050(m, u, i, 1, v, v)
		a = m.M
		d = T
		goto b
	}
	if i == 0 {
		d = 20275416
		goto b
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, V, 16907861)
	a = m.M
	d = U
	goto b
o:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[131]))
	if Z < aa {
		goto p
	}
	Fn8601(m, c)
	a = m.M
	goto a
n:
	if c == 0 {
		goto a
	}
	Fn12726(m, q)
	a = m.M
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn10645(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, b, s, ad, ae, af, ag, j, t, A, ah, B, C, D, E, F int32
	var G, ai, u, v, H, I, J, aj, ak, w, K, h, al, am, L, N int32
	var x, i, an, ao, O, P, ap, aq, Q, k, ar, as, at, au, e, R int32
	var S, av, aw, ax, ay, az, aA, l, aB, f, n, T, o, U, aC, V int32
	var c, aD, p, aE, aF, aG, y, q, aH, aI, W, r, X, Y, aJ, g int32
	var aK, aL, aM, z, aN, d, Z, aa, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, ab int64
	_, _ = ah, aO
	ac = m.G0
	b = ac - 112
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	if s <= -1 {
		goto j
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = s + 1
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if ae == ad {
		goto k
	}
	af = 0
	ag = m.G0
	j = ag - 16
	m.G0 = j
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t == 1 {
		goto l
	}
	A = t
m:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(A)
	if t != 1 {
		goto c
	}
	ah = 0
	B = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	C = 1
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(B)
	if B == C {
		goto n
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[143]))
	if E == D {
		goto o
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[144]))
	ai = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, _consts[145])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[143])) = F
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(F)
	u = D
p:
	v = *(*int32)(unsafe.Add(a, uint32(G+u)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, v)
	a = m.M
e:
	J = u + 4
	if E<<2 != J {
		u = J
		goto p
	}
	if ai == 0 {
		goto c
	}
	Fn12725(m, G)
	a = m.M
c:
	m.G0 = j + 16
k:
	ak = Fn8891(m, l0, 4910)
	a = m.M
	if ak != 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto r
	}
	K = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K
	if w != 0 {
		goto t
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[131]))
	if al < am {
		goto u
	}
	Fn8601(m, h)
	a = m.M
a:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == x {
		goto b
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[131]))
	if an < ao {
		goto v
	}
	Fn8601(m, i)
	a = m.M
b:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = x
w:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aP + -1
	m.G0 = b + 112
	return aa
x:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aN = m.G0
	d = aN - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ab)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ab)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aM = m.G0
	z = aM - 16
	m.G0 = z
	if s != -1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, z+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	A = af
	goto m
o:
	aj = 0
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(aj)
	goto c
n:
	Fn10203(m, j+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aa = -1
	goto w
A:
	aK = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Fn8567(m, y, aK, aL)
	a = m.M
	goto f
B:
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if y != 0 {
		goto A
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	W = aI + 88
	r = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	if r == aH {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto d
	}
	Fn2144(m, r)
	a = m.M
d:
	goto f
h:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aE != 1 {
		goto B
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	y = aG
	q = aF
	goto g
C:
	o = b + 8
	U = 0
	aC = m.G0
	V = 48
	c = aC - V
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(U)
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aD)
	Fn11411(m, c+36, c+47)
	a = m.M
	aS = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = aV
	m.G0 = c + V
	p = b + 48
	aW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p))) = aZ
	goto h
D:
	f = b + 48
	n = Fn12722(m, 8)
	a = m.M
	if n != 0 {
		goto E
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	az = Fn8815(m, b, 19766309, 16)
	a = m.M
	if az != 0 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aA
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	l = Fn12723(m, 12)
	a = m.M
	if l == 0 {
		goto x
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aB
	aR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l))) = aR
	y = l
	q = 19765380
	goto g
q:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = aq + 88
	k = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap
	if k == 0 {
		goto D
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, _consts[133]))
	if as == 2 {
		goto F
	}
	at = 0
	au = m.G0
	e = au - 16
	m.G0 = e
	R = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = at
	S = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 111
	av = *(*int32)(unsafe.Add(a, _consts[133]))
	if av != 2 {
		goto G
	}
	Fn4273(m, S)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = R
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if ax == aw {
		goto i
	}
	Fn8563(m)
	a = m.M
i:
	m.G0 = e + 16
F:
	ay = *(*int32)(unsafe.Add(a, _consts[134]))
	if ar != ay {
		goto C
	}
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	K = w
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
v:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
G:
	Fn11406(m, e+4)
	a = m.M
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(n))) = 19765396
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(T)
	goto h
z:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, d, u, K, L, p, N, O, v, i, P, Q, R, S int32
	var e, w, x, T, U, V, W, j, y, X, z, c, Y, k, A, Z int32
	var g, aa, ab, B, h, q, C, r, s, D, ac, f, l, E, t, n int32
	var F, ad, ae, af, G, H, o, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	I = m.G0
	b = I - 128
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn10592(m, b, J+8, l3, l4, l5)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == -1 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
c:
	m.G0 = b + 128
	return
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if K != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = Fn862(m, L, d)
	a = m.M
	if p != 0 {
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	v = O + 88
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if i == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[133]))
	if Q == 2 {
		goto l
	}
	R = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = R
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 127
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	if T != 2 {
		goto m
	}
	Fn4273(m, x)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = w
	V = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if V == U {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 16
l:
	W = *(*int32)(unsafe.Add(a, _consts[134]))
	if P == W {
		goto n
	}
	j = b + 88
	y = 0
	X = m.G0
	z = 48
	c = X - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Y)
	Fn11411(m, c+36, c+47)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ao
	m.G0 = c + z
d:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if p != 0 {
		goto o
	}
	o = b + 88
	ap = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
p:
	at = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn10727(m, l0, b, l3, l4)
	a = m.M
	goto c
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	goto g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	if n == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10416(m, b+40, ae, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af != 0 {
		goto p
	}
	goto g
n:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = b + 88
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	if k == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	h = Z
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
t:
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if r != 0 {
		goto u
	}
	t = 0
	goto b
m:
	Fn11406(m, e+4)
	a = m.M
	goto e
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		h = 0
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[131]))
	if ab <= aa {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	h = g
	goto a
u:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= D {
		t = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	t = ac
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	goto d
}
func Fn10774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, ah, b, C, D, ai, aj, E, F, ak, c, G, k, al, am, an int32
	var ao, q, H, ap, aq, I, l, r, s, J, K, L, N, t, i, O int32
	var P, ar, as, at, Q, R, au, d, S, n, av, aw, ax, ay, u, T int32
	var az, aA, U, o, V, W, aB, e, v, X, w, Y, aC, Z, x, y int32
	var aD, aE, aF, aG, aH, z, aa, A, ab, ac, aI, aJ, g, h, j, aK int32
	var B, ad, p, aL, aM, ae, af, ag int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int64
	f = 0
	ah = m.G0
	b = ah - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 159
	D = Fn10775(m, b+84)
	a = m.M
	if D == f {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != -1 {
		goto f
	}
	E = b + 120
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ak = m.G0
	c = ak - 48
	m.G0 = c
	G = Fn503(m, F, 0)
	a = m.M
	if -1 < G {
		I = G
		goto g
	}
	k = Fn4125(m)
	a = m.M
	if k == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	am = *(*int32)(unsafe.Add(a, _consts[133]))
	if am == 2 {
		goto i
	}
	Fn8564(m, c+47)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, _consts[134]))
	if al == an {
		goto j
	}
	Fn8565(m, c+8, k)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ao != 1 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	H = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if H != 0 {
		goto m
	}
	Fn4105(m, q)
	a = m.M
n:
	Fn4155(m, F)
	a = m.M
	I = 0
g:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = I
	m.G0 = c + 48
f:
	l = Fn12723(m, 16)
	a = m.M
	if l != 0 {
		goto o
	}
	Fn8571(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aK == -1 {
		goto p
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	if g == 0 {
		goto q
	}
	B = h
	ad = g
r:
	p = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[131]))
	if aL < aM {
		goto s
	}
	Fn8601(m, p)
	a = m.M
b:
	ag = ad + -1
	if ag != 0 {
		B = B + 4
		ad = ag
		goto r
	}
q:
	if j != 0 {
		Fn12726(m, h)
		a = m.M
	}
t:
	m.G0 = b + 160
	return
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	L = 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	N = 4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+100))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aS
	t = N
	i = L
	O = l
u:
	P = Fn10775(m, b+120)
	a = m.M
	if P == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i != ar {
		z = O
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != -1 {
		goto w
	}
	Q = b + 144
	R = *(*int32)(unsafe.Add(a, uint32(b)+120))
	au = m.G0
	d = au - 48
	m.G0 = d
	S = Fn503(m, R, 0)
	a = m.M
	if -1 < S {
		U = S
		goto x
	}
	n = Fn4125(m)
	a = m.M
	if n == 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, _consts[133]))
	if aw == 2 {
		goto z
	}
	Fn8564(m, d+47)
	a = m.M
z:
	ax = *(*int32)(unsafe.Add(a, _consts[134]))
	if av == ax {
		goto A
	}
	Fn8565(m, d+8, n)
	a = m.M
B:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ay != 1 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	T = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if T != 0 {
		goto D
	}
	Fn4105(m, u)
	a = m.M
E:
	Fn4155(m, R)
	a = m.M
	U = 0
x:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = U
	m.G0 = d + 48
w:
	o = b + 108
	V = 1
	W = 4
	aB = m.G0
	e = aB - 16
	m.G0 = e
	v = V + i
	if uint32(V) <= uint32(v) {
		goto F
	}
	X = 0
	Fn8633(m, X, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J <= 1073741823 {
		goto G
	}
	g = f
	h = r
	j = 0
	goto a
j:
	Fn8570(m, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8566(m, c+8)
	a = m.M
	goto k
m:
	ap = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Fn8567(m, H, ap, aq)
	a = m.M
	goto n
l:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	if K != 0 {
		g = f
		h = r
		j = 0
		goto a
	}
	Fn2144(m, s)
	a = m.M
	g = f
	h = r
	j = 0
	goto a
v:
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	if ac != 0 {
		goto d
	}
	Fn2144(m, A)
	a = m.M
d:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g = i
	h = aJ
	j = aI
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(z+t))) = P
	aa = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	t = t + 4
	i = aa
	O = z
	goto u
A:
	Fn8570(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8566(m, d+8)
	a = m.M
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(u+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(u+12)))
	Fn8567(m, T, az, aA)
	a = m.M
	goto E
C:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	z = aH
	goto c
F:
	w = 4
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Z = Y << 1
	if uint32(v) < uint32(Z) {
		goto I
	}
	x = v
J:
	if uint32(x) < uint32(w) {
		goto K
	}
	y = x
L:
	Fn8635(m, e+w, Y, aC, y, W, W)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aD != 1 {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, aE, aF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	x = Z
	goto J
K:
	y = w
	goto L
M:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aG
	m.G0 = e + 16
	goto H
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto t
s:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto b
	}
	Fn2144(m, p)
	a = m.M
	goto b
}
func Fn10861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, d, u, K, L, p, N, O, v, i, P, Q, R, S int32
	var e, w, x, T, U, V, W, j, y, X, z, c, Y, k, A, Z int32
	var g, aa, ab, B, h, q, C, r, s, D, ac, f, l, E, t, n int32
	var F, ad, ae, af, G, H, o, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax int64
	I = m.G0
	b = I - 128
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn10252(m, b, J+8, l3, l4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == -1 {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
c:
	m.G0 = b + 128
	return
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if K != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = Fn862(m, L, d)
	a = m.M
	if p != 0 {
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	v = O + 88
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	if i == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = *(*int32)(unsafe.Add(a, _consts[133]))
	if Q == 2 {
		goto l
	}
	R = 0
	S = m.G0
	e = S - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = R
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 127
	T = *(*int32)(unsafe.Add(a, _consts[133]))
	if T != 2 {
		goto m
	}
	Fn4273(m, x)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = w
	V = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if V == U {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 16
l:
	W = *(*int32)(unsafe.Add(a, _consts[134]))
	if P == W {
		goto n
	}
	j = b + 88
	y = 0
	X = m.G0
	z = 48
	c = X - z
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(y)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(Y)
	Fn11411(m, c+36, c+47)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ap
	m.G0 = c + z
d:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, d)
	a = m.M
f:
	if p != 0 {
		goto o
	}
	o = b + 88
	aq = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
p:
	au = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Fn10417(m, l0, b, ag)
	a = m.M
	goto c
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	goto g
b:
	n = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if n == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+13)))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10416(m, b+40, ae, b)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af != 0 {
		goto p
	}
	goto g
n:
	Fn8570(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8594(m, 19765812, 145, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = b + 88
	l = Fn12722(m, 8)
	a = m.M
	if l != 0 {
		goto r
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if k == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		h = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	h = Z
a:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
t:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if r != 0 {
		goto u
	}
	t = 0
	goto b
m:
	Fn11406(m, e+4)
	a = m.M
	goto e
s:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		h = 0
		goto a
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[131]))
	if ab <= aa {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	h = g
	goto a
u:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= D {
		t = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	t = ac
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(l))) = 19765396
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	goto d
}
func Fn10893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, c, N, e, f, o, O, g, h, P, i, j, p, q, Q int32
	var r, s, t, R, S, u, v, k, T, U, V, W, w, l, d, x int32
	var y, X, Y, n, z, Z, aa, ab, A, B, C, D, E, F int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, G, H, I, J, K int64
	_, _ = U, W
	L = m.G0
	b = L - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	e = N
f:
	if e == 0 {
		goto a
	}
	if e <= -1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == e {
		goto h
	}
	o = f
i:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if f != e {
		e = f
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if O != 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if P == 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i+20)))
	p = 4
	q = *(*int32)(unsafe.Add(a, uint32(h+p)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(Q+p)))
	if r == -1 {
		goto k
	}
	s = 8
l:
	t = r + s
	R = Fn8720(m, j, q, t)
	a = m.M
	if R == 0 {
		goto m
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+136)))
	u = S + 1
	v = 255
	if uint32(u) < uint32(v) {
		goto n
	}
	k = v
o:
	*(*uint8)(unsafe.Add(a, uint32(j)+136)) = uint8(k)
	if uint32(k) <= 49 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = 0
	ac = *(*int64)(unsafe.Add(a, _consts[146]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[150]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	w = T
q:
	l = *(*int32)(unsafe.Add(a, uint32(w+4)))
	d = Fn12723(m, 72)
	a = m.M
	if d == 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	y = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	am = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
c:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + -1
	if A != 1 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if uint32(B) < 2 {
		goto b
	}
	switch B + -2 {
	default:
	case 1:
		goto t
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10252(m, l0, aa+8, h, ab)
	a = m.M
	goto c
a:
	Fn8672(m, 19631636, 43, 19581624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	o = e + 1
	goto i
p:
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn10252(m, l0, X+8, Y, i)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(i+20)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+136)))
	Z = z - base.B2i32(z != 0)
	*(*uint8)(unsafe.Add(a, uint32(n)+136)) = uint8(Z)
	Fn8793(m, n, q, t)
	a = m.M
	goto c
m:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	W = 0
	ah = *(*int64)(unsafe.Add(a, _consts[151]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	w = V
	goto q
k:
	s = 0
	goto l
n:
	k = u
	goto o
d:
	m.G0 = b + 96
	return
b:
	if c == -1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F + -1
	if F != 1 {
		goto e
	}
	Fn12725(m, c)
	a = m.M
e:
	goto d
t:
	C = c + 8
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + -1
	if E != 1 {
		goto b
	}
	Fn9750(m, C)
	a = m.M
	goto b
}
func Fn10976(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, b, s, ad, ae, af, ag, j, t, B, ah, C, D, E, F, G int32
	var H, ai, u, v, I, J, K, aj, ak, h, k, al, L, am, N, an int32
	var ao, O, l, ap, aq, ar, as, e, P, Q, at, au, av, aw, n, R int32
	var ax, S, c, ay, az, aA, o, aB, w, T, U, aC, x, y, aD, aE int32
	var V, aF, aG, aH, i, aI, f, p, W, aJ, aK, aL, aM, z, q, aN int32
	var aO, X, r, Y, Z, aP, g, aQ, aR, aa, aS, aT, aU, A, aV, d int32
	var aW, aX, aY, aZ, a0, a1, ab int64
	_, _ = ah, aS
	ac = m.G0
	b = ac - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	if s <= -1 {
		goto g
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = s + 1
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if ae == ad {
		goto h
	}
	af = 0
	ag = m.G0
	j = ag - 16
	m.G0 = j
	t = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if t == 1 {
		goto i
	}
	B = t
j:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(B)
	if t != 1 {
		goto b
	}
	ah = 0
	C = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(j)+15)) = uint8(C)
	if C == D {
		goto k
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[143]))
	if F == E {
		goto l
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[144]))
	ai = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, _consts[145])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[143])) = G
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(G)
	u = E
m:
	v = *(*int32)(unsafe.Add(a, uint32(H+u)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	if J != 0 {
		goto d
	}
	Fn2144(m, v)
	a = m.M
d:
	K = u + 4
	if F<<2 != K {
		u = K
		goto m
	}
	if ai == 0 {
		goto b
	}
	Fn12725(m, H)
	a = m.M
b:
	m.G0 = j + 16
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = ak
n:
	if h == -1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = base.B2i32(k == h)
	if k == h {
		goto p
	}
	L = k
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	if al == 0 {
		h = k
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = Fn2153(m, am)
	a = m.M
	if N != 0 {
		goto r
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	O = ao + 88
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = an
	if l == 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = *(*int32)(unsafe.Add(a, _consts[133]))
	if aq == 2 {
		goto t
	}
	ar = 0
	as = m.G0
	e = as - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = ar
	Q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b + 79
	at = *(*int32)(unsafe.Add(a, _consts[133]))
	if at != 2 {
		goto u
	}
	Fn4273(m, Q)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = P
	av = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if av == au {
		goto e
	}
	Fn8563(m)
	a = m.M
e:
	m.G0 = e + 16
t:
	aw = *(*int32)(unsafe.Add(a, _consts[134]))
	if ap == aw {
		goto v
	}
	n = b + 40
	R = 0
	ax = m.G0
	S = 48
	c = ax - S
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(R)
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ay)
	Fn11411(m, c+36, c+47)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = aZ
	m.G0 = c + S
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aM + -1
	if aL != 1 {
		goto x
	}
	z = aK
	q = aJ
y:
	if z != 0 {
		goto z
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	X = aO + 88
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = q
	if r == aN {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto a
	}
	Fn2144(m, r)
	a = m.M
a:
	aa = 0
A:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aT + -1
	m.G0 = b + 80
	return aa
B:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8570(m, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aV = m.G0
	d = aV - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19765504
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 79
	ab = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(ab)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(ab)%64) | base.I64_extend_i32_u(d)
	Fn8594(m, 16780435, d+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = m.G0
	A = aU - 16
	m.G0 = A
	if s != -1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, A+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	B = af
	goto j
l:
	aj = 0
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(aj)
	goto b
k:
	Fn10203(m, j+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(q+12)))
	Fn8567(m, z, aQ, aR)
	a = m.M
	goto a
x:
	aP = m.G0
	g = aP - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(g))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8594(m, 16780778, g+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	f = b + 40
	p = Fn12722(m, 8)
	a = m.M
	if p != 0 {
		goto F
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4643))<<32 | base.I64_extend_i32_u(b+8)
	Fn8591(m, b+20, 17041346, b+32)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = U
	if U != 0 {
		goto f
	}
	Fn2144(m, w)
	a = m.M
f:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if -1 < y {
		goto G
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aE, 16907809)
	a = m.M
	i = aD
c:
	if i == 0 {
		goto B
	}
	if aC != 0 {
		Fn12726(m, x)
		a = m.M
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI + -1
	aa = i
	goto A
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19766200
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 20
	az = Fn8815(m, b+32, 19766285, 24)
	a = m.M
	if az != 0 {
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	o = Fn12723(m, 12)
	a = m.M
	if o == 0 {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aB
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = a1
	z = o
	q = 19765380
	goto y
p:
	L = h + 1
	goto q
u:
	Fn11406(m, e+4)
	a = m.M
	goto e
G:
	if x != 0 {
		V = 0
		aF = Fn3050(m, x, y, 1, V, V)
		a = m.M
		i = aF
		goto c
	}
	if y == 0 {
		i = 20275416
		goto c
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aH, 16907861)
	a = m.M
	i = aG
	goto c
F:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(p))) = 19765396
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	goto w
E:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, b, i, Q, o, aF, f, R, p, q, aG, aH, d, j, r, k int32
	var S, T, U, s, V, W, X, Y, Z, aI, aJ, aa, t, g, ab, ac int32
	var ad, ae, aK, u, v, af, aL, w, ag, aM, x, y, aN, z, ah, ai int32
	var aO, A, B, aP, C, aj, ak, aQ, aR, aS, al, aT, e, l, D, n int32
	var am, an, ao, E, ap, aq, ar, as, at, aU, aV, au, F, h, av, aw int32
	var ax, ay, aW, G, H, az, aX, I, aA, aY, J, K, aZ, L, aB, a0 int32
	var N, O, a1, P, aC, a2, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var aD int64
	aE = m.G0
	b = aE - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aF = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19775253, 9)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aF != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aG = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630311, q)
	a = m.M
	if aG != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aH = m.G0
	d = aH - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	U = 10000
	s = base.I32_div_u_s(k, U)
	V = k - s*U
	W = 65535
	X = 100
	Y = base.I32_div_u_s(V&W, X)
	Z = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((V-Y*X)&W<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aJ)
	aa = r + T
	if 9999999 < uint32(k) {
		r = aa
		k = s
		goto i
	}
	t = aa
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	af = v + -1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(d+6+af))) = uint8(aL)
	w = af
m:
	ag = 1
	aM = Fn9165(m, l1, ag, ag, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aM == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, a7, 19775928, 1)
	a = m.M
	c = ba
	goto a
e:
	aR = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630312, 2)
	a = m.M
	if aR != 0 {
		c = R
		goto a
	}
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	al = base.I32_wrap_i64(aD)
	if al&33554432 != 0 {
		goto n
	}
	if al&67108864 != 0 {
		goto o
	}
	aT = m.G0
	e = aT - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	am = e + 6 + D
	an = -4
	ao = 10000
	E = base.I32_div_u_s(n, ao)
	ap = n - E*ao
	aq = 65535
	ar = 100
	as = base.I32_div_u_s(ap&aq, ar)
	at = 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+an))) = uint16(aU)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((ap-as*ar)&aq<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+-2))) = uint16(aV)
	au = D + an
	if 9999999 < uint32(n) {
		D = au
		n = E
		goto q
	}
	F = au
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	az = H + -1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(e+6+az))) = uint8(aX)
	I = az
u:
	aA = 1
	aY = Fn9165(m, b+24, aA, aA, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if aY == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aP)
	C = B + -1
	aj = int32(uint32(A) >> 4)
	if aj != 0 {
		A = aj
		B = C
		goto v
	}
	ak = 1
	aQ = Fn9165(m, l1, ak, 20106596, 2, b+24+C+-1, 9-C)
	a = m.M
	if aQ == 0 {
		goto b
	}
	c = ak
	goto a
f:
	x = f
	y = 9
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aN)
	z = y + -1
	ah = int32(uint32(x) >> 4)
	if ah != 0 {
		x = ah
		y = z
		goto w
	}
	ai = 1
	aO = Fn9165(m, l1, ai, 20106596, 2, b+24+z+-1, 9-z)
	a = m.M
	if aO == 0 {
		goto b
	}
	c = ai
	goto a
j:
	ab = t + -2
	ac = 65535
	ad = 100
	ae = base.I32_div_u_s(g&ac, ad)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((g-ae*ad)&ac<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ab))) = uint16(aK)
	u = ae
	v = ab
	goto k
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, 19630309, 2)
	a = m.M
	if a6 != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(a1)
	P = O + -1
	aC = int32(uint32(N) >> 4)
	if aC != 0 {
		N = aC
		O = P
		goto x
	}
	a2 = Fn9165(m, b+24, 1, 20106596, 2, b+40+P+-1, 9-P)
	a = m.M
	if a2 == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(aZ)
	L = K + -1
	aB = int32(uint32(J) >> 4)
	if aB != 0 {
		J = aB
		K = L
		goto y
	}
	a0 = Fn9165(m, b+24, 1, 20106596, 2, b+40+L+-1, 9-L)
	a = m.M
	if a0 != 0 {
		goto d
	}
	goto c
r:
	av = F + -2
	aw = 65535
	ax = 100
	ay = base.I32_div_u_s(h&aw, ax)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((h-ay*ax)&aw<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+av))) = uint16(aW)
	G = ay
	H = av
	goto s
}
func Fn11198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, b, y, z, A, B, e, j, C, k, D, l, E, F, n int32
	var o, c, G, g, H, p, q, r, I, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, s, X, Y, Z, aa, h, ab, ac, ad, ae int32
	var d, af, t, u, v, f, ag, ah, ai, aj, ak, al, am, an, ao, i int32
	var ap int64
	_, _ = C, D
	w = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 20107052, 5)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < 2147483649 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0 - e
	j = 8
	C = Fn8678(m, b+j, 19642982, j, b+16, 4855)
	a = m.M
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	v = t | u
	if t != 1 {
		i = v
		goto b
	}
	if u&1 != 0 {
		i = v
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if ag&128 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, ah, 19630533, 2)
	a = m.M
	i = ak
b:
	m.G0 = b + 32
	return i & 1
d:
	k = e + -65536
	if !(uint32(k) < 3) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		D = Fn8678(m, b+8, 19643014, 12, b+16, 4855)
		a = m.M
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[160])))
	E = Fn8678(m, b+8, 19642990, 13, b+16, 4855)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if F != 0 {
		d = 1
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if G&128 != 0 {
		goto f
	}
	g = 1
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	p = o & g
	if p != 0 {
		goto g
	}
	q = 19630303
h:
	if p != 0 {
		goto i
	}
	r = 3
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, q, r)
	a = m.M
	if K != 0 {
		d = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, L, 19643003, 11)
	a = m.M
	if P != 0 {
		d = g
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, Q, 19776222, 2)
	a = m.M
	if T != 0 {
		d = g
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = Fn9162(m, l, n, U, V)
	a = m.M
	d = W
a:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	goto c
f:
	s = 1
	if o&s != 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, X, 19630306, 3)
	a = m.M
	if aa != 0 {
		d = s
		goto a
	}
k:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(h)
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	ab = Fn9216(m, b+16, 19643003, 11)
	a = m.M
	if ab != 0 {
		d = h
		goto a
	}
	ac = Fn9216(m, b+16, 19776222, 2)
	a = m.M
	if ac != 0 {
		d = h
		goto a
	}
	ad = Fn9162(m, l, n, b+16, 19630584)
	a = m.M
	if ad != 0 {
		d = h
		goto a
	}
	ae = Fn9216(m, b+16, 19630309, 2)
	a = m.M
	d = ae
	goto a
g:
	q = 19774836
	goto h
i:
	r = 2
	goto j
e:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, al, 19774971, 1)
	a = m.M
	i = ao
	goto b
}
func Fn11298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, B, i, j, T, U, r, s, C, D, V, k, t int32
	var W, X, l, Y, E, g, u, Z, aa, ab, n, o, ac, ad, h, ae int32
	var F, p, v, G, H, w, q, x, e, af, ag, ah, f, y, I, ai int32
	var aj, ak, J, K, al, c, z int32
	var d, L, N, A, O, am, an, ao, ap, aq, P int64
	_ = ae
	Q = m.G0
	b = Q - 96
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn11262(m, b+40, R, S, B, l2, l3)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j != -3 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32((l2+-48)&255) < 10 {
		goto d
	}
	C = l2 & 255
	switch C + -73 {
	case 0, 5:
		goto d
	case 1, 2, 3, 4:
		goto h
	default:
	}
	if C == 45 {
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 11
	switch i + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	m.G0 = b + 96
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	goto a
k:
	al = m.G0
	c = al - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19761144
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 95
	P = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(P)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(P)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	goto a
g:
	d = *(*int64)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	switch j + 2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn8835(m, b+40, b+8)
	a = m.M
	if j != 0 {
		Fn12726(m, i)
		a = m.M
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Z == 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
		z = aa
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19761120
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 80
	af = Fn8814(m, b+8, b+40)
	a = m.M
	if af != 0 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+84))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ah == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I == 0 {
		goto o
	}
	m.T0[I].(func(*base.Module, int32))(m, y)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ai != 0 {
		Fn12726(m, y)
		a = m.M
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto a
m:
	if 1029 < uint64(d+5) {
		goto p
	}
	e = base.I32_wrap_i64(d)<<4 + 20252432
c:
	if e != 0 {
		z = e
		goto e
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	V = 0
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	if t == V {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89]))) = X + -1
	g = t
f:
	Fn2197(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = base.F64_reinterpret_i64(d)
	u = g
r:
	if u != 0 {
		z = u
		goto e
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l = Fn2372(m, 16)
	a = m.M
	if l == 0 {
		Y = Fn4137(m)
		a = m.M
		u = Y
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l+4))) = 20182860
	E = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < E {
		g = l
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = E + 1
	g = l
	goto f
p:
	if 2147483646 < uint64(d+1073741823) {
		goto s
	}
	ab = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	if o == ab {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38]))) = ad + -1
	Fn2197(m, o)
	a = m.M
	p = o
u:
	v = base.I32_wrap_i64(d)
	G = v >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = v ^ G - G
	H = 8
	*(*int32)(unsafe.Add(a, uint32(p+H))) = int32(uint32(v)>>30)&2 | H
	e = p
	goto c
s:
	L = d >> 63
	N = d ^ L - L
	if uint64(N) < 1152921504606846976 {
		goto v
	}
	w = 3
w:
	q = Fn1646(m, w)
	a = m.M
	if q != 0 {
		goto x
	}
	e = 0
	goto c
t:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		ae = Fn4137(m)
		a = m.M
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	F = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = F + 1
y:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	p = h
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = w<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	x = q + 12
	A = N
z:
	*(*int32)(unsafe.Add(a, uint32(x))) = base.I32_wrap_i64(A) & 1073741823
	O = int64(uint64(A) >> 30)
	if O != 0 {
		x = x + 4
		A = O
		goto z
	}
	e = q
	goto c
v:
	w = 2
	goto w
n:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[131]))
	if !(aj < ak) {
		Fn8601(m, f)
		a = m.M
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
j:
	if s == 0 {
		goto a
	}
	Fn12726(m, r)
	a = m.M
	goto a
i:
	if s == 0 {
		goto a
	}
	Fn12726(m, r)
	a = m.M
	goto a
	goto a
}
func Fn11462(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, d, n, ak, al, am, B, an, ao, ap, aq, p, x, C, ar, D int32
	var E, F, G, H, I, as, y, z, J, K, L, at, f, N, au, av int32
	var aw, ax, g, ay, az, aA, O, q, aB, aC, aD, aE, h, P, Q, aF int32
	var aG, aH, aI, r, R, aJ, S, b, aK, aL, aM, T, s, aN, aO, aP int32
	var aQ, i, U, V, aR, aS, aT, aU, j, t, W, X, Y, u, Z, aV int32
	var aa, c, aW, k, v, ab, w, e, aX, l, A, ac, aY, aZ, a0, ad int32
	var ae, af, a1, o, a2, a3, ag, ah, a4, ai int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int64
	var bl int64
	_ = ar
	aj = m.G0
	d = aj - 96
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	al = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = *(*int32)(unsafe.Add(a, uint32(n)+12))
	B = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if B != 0 {
		goto i
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = am
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if ao == an {
		goto k
	}
	ap = 0
	aq = m.G0
	p = aq - 16
	m.G0 = p
	x = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if x == 1 {
		goto l
	}
	C = x
m:
	*(*uint8)(unsafe.Add(a, _consts[132])) = uint8(C)
	if x != 1 {
		goto c
	}
	ar = 0
	D = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(p)+15)) = uint8(D)
	if D == E {
		goto n
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[143]))
	if G == F {
		goto o
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[144]))
	as = *(*int32)(unsafe.Add(a, _consts[145]))
	*(*int64)(unsafe.Add(a, _consts[145])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[143])) = H
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(H)
	y = F
p:
	z = *(*int32)(unsafe.Add(a, uint32(I+y)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	if K != 0 {
		goto e
	}
	Fn2144(m, z)
	a = m.M
e:
	L = y + 4
	if G<<2 != L {
		y = L
		goto p
	}
	if as == 0 {
		goto c
	}
	Fn12725(m, I)
	a = m.M
c:
	m.G0 = p + 16
k:
	f = d + 56
	N = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	au = *(*int32)(unsafe.Add(a, uint32(al)))
	if N != 0 {
		goto q
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, aw, 16804775)
	a = m.M
	g = av
r:
	if g == 0 {
		goto s
	}
	ay = Fn2103(m, g)
	a = m.M
	if -1 < ay {
		goto t
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	O = aA + 88
	q = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = az
	if q == 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aC = *(*int32)(unsafe.Add(a, _consts[133]))
	if aC == 2 {
		goto v
	}
	aD = 0
	aE = m.G0
	h = aE - 16
	m.G0 = h
	P = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aD
	Q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d + 95
	aF = *(*int32)(unsafe.Add(a, _consts[133]))
	if aF != 2 {
		goto w
	}
	Fn4273(m, Q)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = P
	aH = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if aH == aG {
		goto f
	}
	Fn8563(m)
	a = m.M
f:
	m.G0 = h + 16
v:
	aI = *(*int32)(unsafe.Add(a, _consts[134]))
	if aB == aI {
		goto x
	}
	r = d + 56
	R = 0
	aJ = m.G0
	S = 48
	b = aJ - S
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(R)
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aK)
	Fn11411(m, b+36, b+47)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = a8
	m.G0 = b + S
y:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int64)(unsafe.Add(a, uint32(e)))
	if bh == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aX == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+32))
	A = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if A == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if ac == 0 {
		goto A
	}
	m.T0[ac].(func(*base.Module, int32))(m, A)
	a = m.M
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aY != 0 {
		Fn12726(m, A)
		a = m.M
	}
a:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	bi = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = bl
	ai = 0
B:
	m.G0 = d + 96
	return ai
i:
	Fn4781(m, B)
	a = m.M
	goto j
l:
	C = ap
	goto m
o:
	at = 0
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(at)
	goto c
n:
	Fn10203(m, p+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8570(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	o = *(*int32)(unsafe.Add(a, uint32(a1)))
	if o == 0 {
		goto b
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[131]))
	if a2 < a3 {
		goto C
	}
	Fn8601(m, o)
	a = m.M
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = g
	ai = 1
	goto B
g:
	w = d + 16
	bd = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bg
	goto d
D:
	k = d + 16
	v = Fn12722(m, 8)
	a = m.M
	if v != 0 {
		goto E
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	u = d + 16
	Z = 0
	aV = m.G0
	aa = 48
	c = aV - aa
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(Z)
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(aW)
	Fn11411(m, c+36, c+47)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = bc
	m.G0 = c + aa
	goto g
u:
	j = d + 56
	t = Fn12722(m, 8)
	a = m.M
	if t != 0 {
		goto G
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	T = aM + 88
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	if s == 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = *(*int32)(unsafe.Add(a, _consts[133]))
	if aO == 2 {
		goto H
	}
	aP = 0
	aQ = m.G0
	i = aQ - 16
	m.G0 = i
	U = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = aP
	V = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d + 95
	aR = *(*int32)(unsafe.Add(a, _consts[133]))
	if aR != 2 {
		goto I
	}
	Fn4273(m, V)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = U
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if aT == aS {
		goto h
	}
	Fn8563(m)
	a = m.M
h:
	m.G0 = i + 16
H:
	aU = *(*int32)(unsafe.Add(a, _consts[134]))
	if aN != aU {
		goto F
	}
	Fn8570(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ax = Fn2101(m, N, au, 1013, 0)
	a = m.M
	g = ax
	goto r
w:
	Fn11406(m, h+4)
	a = m.M
	goto f
I:
	Fn11406(m, i+4)
	a = m.M
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(t))) = 19765396
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(W)
	goto y
E:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(v))) = 19765396
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+28)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ab)
	goto g
z:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[131]))
	if !(aZ < a0) {
		Fn8601(m, l)
		a = m.M
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
C:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
	goto b
}
func Fn11512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, b, aF, i, Q, o, aG, f, R, p, q, aH, aI, d, j, r int32
	var k, S, T, U, s, V, W, X, Y, Z, aJ, aK, aa, t, g, ab int32
	var ac, ad, ae, aL, u, v, af, aM, w, ag, aN, x, y, aO, z, ah int32
	var ai, aP, A, B, aQ, C, aj, ak, aR, aS, aT, al, aU, e, l, D int32
	var n, am, an, ao, E, ap, aq, ar, as, at, aV, aW, au, F, h, av int32
	var aw, ax, ay, aX, G, H, az, aY, I, aA, aZ, J, K, a0, L, aB int32
	var a1, N, O, a2, P, aC, a3, a4, a5, a6, a7, a8, a9, ba, bb, c int32
	var aD int64
	aE = m.G0
	b = aE - 48
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aG = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19775845, 7)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aG != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aH = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630311, q)
	a = m.M
	if aH != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aI = m.G0
	d = aI - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	U = 10000
	s = base.I32_div_u_s(k, U)
	V = k - s*U
	W = 65535
	X = 100
	Y = base.I32_div_u_s(V&W, X)
	Z = 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aJ)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((V-Y*X)&W<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aK)
	aa = r + T
	if 9999999 < uint32(k) {
		r = aa
		k = s
		goto i
	}
	t = aa
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	af = v + -1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(d+6+af))) = uint8(aM)
	w = af
m:
	ag = 1
	aN = Fn9165(m, l1, ag, ag, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aN == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a8, 19775928, 1)
	a = m.M
	c = bb
	goto a
e:
	aS = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630312, 2)
	a = m.M
	if aS != 0 {
		c = R
		goto a
	}
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	al = base.I32_wrap_i64(aD)
	if al&33554432 != 0 {
		goto n
	}
	if al&67108864 != 0 {
		goto o
	}
	aU = m.G0
	e = aU - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	am = e + 6 + D
	an = -4
	ao = 10000
	E = base.I32_div_u_s(n, ao)
	ap = n - E*ao
	aq = 65535
	ar = 100
	as = base.I32_div_u_s(ap&aq, ar)
	at = 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+an))) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((ap-as*ar)&aq<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+-2))) = uint16(aW)
	au = D + an
	if 9999999 < uint32(n) {
		D = au
		n = E
		goto q
	}
	F = au
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	az = H + -1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(e+6+az))) = uint8(aY)
	I = az
u:
	aA = 1
	aZ = Fn9165(m, b+24, aA, aA, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if aZ == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aQ)
	C = B + -1
	aj = int32(uint32(A) >> 4)
	if aj != 0 {
		A = aj
		B = C
		goto v
	}
	ak = 1
	aR = Fn9165(m, l1, ak, 20106596, 2, b+24+C+-1, 9-C)
	a = m.M
	if aR == 0 {
		goto b
	}
	c = ak
	goto a
f:
	x = f
	y = 9
w:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aO)
	z = y + -1
	ah = int32(uint32(x) >> 4)
	if ah != 0 {
		x = ah
		y = z
		goto w
	}
	ai = 1
	aP = Fn9165(m, l1, ai, 20106596, 2, b+24+z+-1, 9-z)
	a = m.M
	if aP == 0 {
		goto b
	}
	c = ai
	goto a
j:
	ab = t + -2
	ac = 65535
	ad = 100
	ae = base.I32_div_u_s(g&ac, ad)
	aL = int32(*(*uint16)(unsafe.Add(a, uint32((g-ae*ad)&ac<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ab))) = uint16(aL)
	u = ae
	v = ab
	goto k
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a4, 19630309, 2)
	a = m.M
	if a7 != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(a2)
	P = O + -1
	aC = int32(uint32(N) >> 4)
	if aC != 0 {
		N = aC
		O = P
		goto x
	}
	a3 = Fn9165(m, b+24, 1, 20106596, 2, b+40+P+-1, 9-P)
	a = m.M
	if a3 == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(a0)
	L = K + -1
	aB = int32(uint32(J) >> 4)
	if aB != 0 {
		J = aB
		K = L
		goto y
	}
	a1 = Fn9165(m, b+24, 1, 20106596, 2, b+40+L+-1, 9-L)
	a = m.M
	if a1 != 0 {
		goto d
	}
	goto c
r:
	av = F + -2
	aw = 65535
	ax = 100
	ay = base.I32_div_u_s(h&aw, ax)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32((h-ay*ax)&aw<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+av))) = uint16(aX)
	G = ay
	H = av
	goto s
}
func Fn11526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, b, i, Q, o, aF, f, R, p, q, aG, aH, d, j, r, k int32
	var S, T, U, s, V, W, X, Y, Z, aI, aJ, aa, t, g, ab, ac int32
	var ad, ae, aK, u, v, af, aL, w, ag, aM, x, y, aN, z, ah, ai int32
	var aO, A, B, aP, C, aj, ak, aQ, aR, aS, al, aT, e, l, D, n int32
	var am, an, ao, E, ap, aq, ar, as, at, aU, aV, au, F, h, av, aw int32
	var ax, ay, aW, G, H, az, aX, I, aA, aY, J, K, aZ, L, aB, a0 int32
	var N, O, a1, P, aC, a2, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var aD int64
	aE = m.G0
	b = aE - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aF = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19775845, 7)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aF != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aG = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630311, q)
	a = m.M
	if aG != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aH = m.G0
	d = aH - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	U = 10000
	s = base.I32_div_u_s(k, U)
	V = k - s*U
	W = 65535
	X = 100
	Y = base.I32_div_u_s(V&W, X)
	Z = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((V-Y*X)&W<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aJ)
	aa = r + T
	if 9999999 < uint32(k) {
		r = aa
		k = s
		goto i
	}
	t = aa
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	af = v + -1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(d+6+af))) = uint8(aL)
	w = af
m:
	ag = 1
	aM = Fn9165(m, l1, ag, ag, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aM == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, a7, 19775928, 1)
	a = m.M
	c = ba
	goto a
e:
	aR = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630312, 2)
	a = m.M
	if aR != 0 {
		c = R
		goto a
	}
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	al = base.I32_wrap_i64(aD)
	if al&33554432 != 0 {
		goto n
	}
	if al&67108864 != 0 {
		goto o
	}
	aT = m.G0
	e = aT - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	am = e + 6 + D
	an = -4
	ao = 10000
	E = base.I32_div_u_s(n, ao)
	ap = n - E*ao
	aq = 65535
	ar = 100
	as = base.I32_div_u_s(ap&aq, ar)
	at = 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+an))) = uint16(aU)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((ap-as*ar)&aq<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+-2))) = uint16(aV)
	au = D + an
	if 9999999 < uint32(n) {
		D = au
		n = E
		goto q
	}
	F = au
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	az = H + -1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(e+6+az))) = uint8(aX)
	I = az
u:
	aA = 1
	aY = Fn9165(m, b+24, aA, aA, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if aY == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aP)
	C = B + -1
	aj = int32(uint32(A) >> 4)
	if aj != 0 {
		A = aj
		B = C
		goto v
	}
	ak = 1
	aQ = Fn9165(m, l1, ak, 20106596, 2, b+24+C+-1, 9-C)
	a = m.M
	if aQ == 0 {
		goto b
	}
	c = ak
	goto a
f:
	x = f
	y = 9
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aN)
	z = y + -1
	ah = int32(uint32(x) >> 4)
	if ah != 0 {
		x = ah
		y = z
		goto w
	}
	ai = 1
	aO = Fn9165(m, l1, ai, 20106596, 2, b+24+z+-1, 9-z)
	a = m.M
	if aO == 0 {
		goto b
	}
	c = ai
	goto a
j:
	ab = t + -2
	ac = 65535
	ad = 100
	ae = base.I32_div_u_s(g&ac, ad)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((g-ae*ad)&ac<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ab))) = uint16(aK)
	u = ae
	v = ab
	goto k
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, 19630309, 2)
	a = m.M
	if a6 != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(a1)
	P = O + -1
	aC = int32(uint32(N) >> 4)
	if aC != 0 {
		N = aC
		O = P
		goto x
	}
	a2 = Fn9165(m, b+24, 1, 20106596, 2, b+40+P+-1, 9-P)
	a = m.M
	if a2 == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(aZ)
	L = K + -1
	aB = int32(uint32(J) >> 4)
	if aB != 0 {
		J = aB
		K = L
		goto y
	}
	a0 = Fn9165(m, b+24, 1, 20106596, 2, b+40+L+-1, 9-L)
	a = m.M
	if a0 != 0 {
		goto d
	}
	goto c
r:
	av = F + -2
	aw = 65535
	ax = 100
	ay = base.I32_div_u_s(h&aw, ax)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((h-ay*ax)&aw<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+av))) = uint16(aW)
	G = ay
	H = av
	goto s
}
func Fn11728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, b, aF, i, Q, o, aG, f, R, p, q, aH, aI, d, j, r int32
	var k, S, T, U, s, V, W, X, Y, Z, aJ, aK, aa, t, g, ab int32
	var ac, ad, ae, aL, u, v, af, aM, w, ag, aN, x, y, aO, z, ah int32
	var ai, aP, A, B, aQ, C, aj, ak, aR, aS, aT, al, aU, e, l, D int32
	var n, am, an, ao, E, ap, aq, ar, as, at, aV, aW, au, F, h, av int32
	var aw, ax, ay, aX, G, H, az, aY, I, aA, aZ, J, K, a0, L, aB int32
	var a1, N, O, a2, P, aC, a3, a4, a5, a6, a7, a8, a9, ba, bb, c int32
	var aD int64
	aE = m.G0
	b = aE - 48
	m.G0 = b
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aG = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19775253, 9)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aG != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aH = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630311, q)
	a = m.M
	if aH != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aI = m.G0
	d = aI - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	U = 10000
	s = base.I32_div_u_s(k, U)
	V = k - s*U
	W = 65535
	X = 100
	Y = base.I32_div_u_s(V&W, X)
	Z = 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aJ)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((V-Y*X)&W<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aK)
	aa = r + T
	if 9999999 < uint32(k) {
		r = aa
		k = s
		goto i
	}
	t = aa
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	af = v + -1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(d+6+af))) = uint8(aM)
	w = af
m:
	ag = 1
	aN = Fn9165(m, l1, ag, ag, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aN == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, a8, 19775928, 1)
	a = m.M
	c = bb
	goto a
e:
	aS = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630312, 2)
	a = m.M
	if aS != 0 {
		c = R
		goto a
	}
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	al = base.I32_wrap_i64(aD)
	if al&33554432 != 0 {
		goto n
	}
	if al&67108864 != 0 {
		goto o
	}
	aU = m.G0
	e = aU - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	am = e + 6 + D
	an = -4
	ao = 10000
	E = base.I32_div_u_s(n, ao)
	ap = n - E*ao
	aq = 65535
	ar = 100
	as = base.I32_div_u_s(ap&aq, ar)
	at = 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+an))) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((ap-as*ar)&aq<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+-2))) = uint16(aW)
	au = D + an
	if 9999999 < uint32(n) {
		D = au
		n = E
		goto q
	}
	F = au
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	az = H + -1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(e+6+az))) = uint8(aY)
	I = az
u:
	aA = 1
	aZ = Fn9165(m, b+24, aA, aA, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if aZ == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aQ)
	C = B + -1
	aj = int32(uint32(A) >> 4)
	if aj != 0 {
		A = aj
		B = C
		goto v
	}
	ak = 1
	aR = Fn9165(m, l1, ak, 20106596, 2, b+24+C+-1, 9-C)
	a = m.M
	if aR == 0 {
		goto b
	}
	c = ak
	goto a
f:
	x = f
	y = 9
w:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aO)
	z = y + -1
	ah = int32(uint32(x) >> 4)
	if ah != 0 {
		x = ah
		y = z
		goto w
	}
	ai = 1
	aP = Fn9165(m, l1, ai, 20106596, 2, b+24+z+-1, 9-z)
	a = m.M
	if aP == 0 {
		goto b
	}
	c = ai
	goto a
j:
	ab = t + -2
	ac = 65535
	ad = 100
	ae = base.I32_div_u_s(g&ac, ad)
	aL = int32(*(*uint16)(unsafe.Add(a, uint32((g-ae*ad)&ac<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ab))) = uint16(aL)
	u = ae
	v = ab
	goto k
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, a4, 19630309, 2)
	a = m.M
	if a7 != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(N&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(a2)
	P = O + -1
	aC = int32(uint32(N) >> 4)
	if aC != 0 {
		N = aC
		O = P
		goto x
	}
	a3 = Fn9165(m, b+24, 1, 20106596, 2, b+40+P+-1, 9-P)
	a = m.M
	if a3 == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(a0)
	L = K + -1
	aB = int32(uint32(J) >> 4)
	if aB != 0 {
		J = aB
		K = L
		goto y
	}
	a1 = Fn9165(m, b+24, 1, 20106596, 2, b+40+L+-1, 9-L)
	a = m.M
	if a1 != 0 {
		goto d
	}
	goto c
r:
	av = F + -2
	aw = 65535
	ax = 100
	ay = base.I32_div_u_s(h&aw, ax)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32((h-ay*ax)&aw<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+av))) = uint16(aX)
	G = ay
	H = av
	goto s
}
func Fn11825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, b, c, ay, G, H, az, f, U, aA, aB, aC, I, V, aD, W int32
	var B, k, X, Y, aE, aF, aG, Z, aa, aH, aI, d, l, aJ, ab, J int32
	var aK, ac, aL, n, o, C, p, ad, ae, aM, aN, q, D, af, aO, r int32
	var E, aP, g, aQ, s, aR, aS, ag, aT, F, aU, h, aV, t, aW, aX int32
	var ah, aY, u, K, L, v, w, aZ, ai, i, a0, x, a1, a2, aj, a3 int32
	var y, a4, ak, j, a5, z, a6, a7, al, a8, A, N, O, am, a9, ba int32
	var bb, an, P, ao, bc, Q, R, ap, aq, S, ar, bd, be, bf, bg, as int32
	var at, au, av, T, aw, bh, bi, bj, bk, e int32
	ax = m.G0
	b = ax - 16
	m.G0 = b
	c = l0
o:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	switch ay {
	default:
	case 1:
		goto p
	case 2:
		goto q
	case 4:
		goto r
	case 5:
		am = 4
		goto e
	case 6, 7:
		goto s
	}
t:
	e = 1
a:
	m.G0 = b + 16
	return e
f:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	Fn11588(m, b, av+4)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if bj != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn12726(m, bk)
		a = m.M
	}
	e = base.B2i32(bi == 0)
	goto a
g:
	au = as
	av = D
	T = at
	aw = l1
	goto f
h:
	as = F
	at = E
	goto g
i:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	Fn11591(m, b, aq+4)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if bf != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
		Fn12726(m, bg)
		a = m.M
	}
	e = base.B2i32(be == 0)
	goto a
c:
	ap = l1
	aq = D
	S = Q
	ar = R
	goto i
u:
	Fn8571(m, 1, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8571(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8571(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn8571(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = bb + -28
	P = ba * 28
y:
	if P == 0 {
		goto t
	}
	ao = an + 28
	bc = Fn11825(m, ao, l1)
	a = m.M
	if bc != 0 {
		an = ao
		P = P + -28
		goto y
	}
	e = 0
	goto a
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+am)))
	c = a9
	goto o
r:
	am = 12
	goto e
q:
	D = c + 4
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aO != 1 {
		goto z
	}
	if af != 0 {
		goto A
	}
	e = 0
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = m.G0
	f = az - 16
	m.G0 = f
	U = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aA != U {
		goto B
	}
	if H == 0 {
		q = U
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = G
C:
	V = I + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	W = aD & 255
	B = aB << 1
	k = aC
j:
	if B == 0 {
		goto D
	}
	X = B + -2
	Y = k + 2
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(W) < uint32(aE) {
		B = X
		k = Y
		goto j
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if uint32(aF&255) < uint32(W) {
		B = X
		k = Y
		goto j
	}
k:
	q = 0
b:
	m.G0 = f + 16
	e = q
	goto a
B:
	Fn8838(m, f+4, G, H)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aG != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Z != 0 {
		goto E
	}
	q = 1
	goto b
D:
	if V == G+H {
		q = 1
		goto b
	}
	I = V
	goto C
E:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = aa
F:
	l = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if l <= -1 {
		goto G
	}
	n = d + 1
	o = l & 255
d:
	C = aI << 3
	p = aH
l:
	if C == 0 {
		goto H
	}
	ad = C + -8
	ae = p + 8
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(o) < uint32(aM) {
		C = ad
		p = ae
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(aN) < uint32(o) {
		C = ad
		p = ae
		goto l
	}
	goto k
G:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ab = aJ & 63
	J = l & 31
	if !(4294967263 < uint32(l)) {
		n = d + 2
		o = J<<6 | ab
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ac = ab<<6 | aK&63
	if !(4294967280 <= uint32(l)) {
		n = d + 3
		o = ac | J<<12
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	n = d + 4
	o = ac<<6 | aL&63 | J<<18&1835008
	goto d
H:
	if n == aa+Z {
		q = 1
		goto b
	}
	d = n
	goto F
A:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(v) <= uint32(w) {
		goto I
	}
	if w != 0 {
		goto J
	}
	Q = 0
	R = 1
	goto c
z:
	if af != 0 {
		e = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(r) <= uint32(E) {
		goto K
	}
	if E != 0 {
		goto L
	}
	as = 4
	at = 0
	goto g
K:
	if r != 0 {
		goto M
	}
	K = 4
	L = 0
m:
	au = K
	av = l1
	T = L
	aw = D
	goto f
L:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = E << 3
	aQ = m.G0
	s = aQ - 16
	m.G0 = s
	if 4 <= uint32(g) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	aR = Fn12730(m, s+12, 4, g)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aR != 0 {
		goto O
	}
	ag = aS
P:
	F = ag
Q:
	m.G0 = s + 16
	if F == 0 {
		goto x
	}
	if g == 0 {
		goto h
	}
	base.MemoryCopy(m, F, aP, g)
	goto h
N:
	aT = Fn12722(m, g)
	a = m.M
	F = aT
	goto Q
O:
	ag = 0
	goto P
M:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = r << 3
	aV = m.G0
	t = aV - 16
	m.G0 = t
	if 4 <= uint32(h) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	aW = Fn12730(m, t+12, 4, h)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aW != 0 {
		goto S
	}
	ah = aX
T:
	u = ah
U:
	m.G0 = t + 16
	if u == 0 {
		goto w
	}
	if h == 0 {
		K = u
		L = r
		goto m
	}
	base.MemoryCopy(m, u, aU, h)
	K = u
	L = r
	goto m
R:
	aY = Fn12722(m, h)
	a = m.M
	u = aY
	goto U
S:
	ah = 0
	goto T
I:
	if v != 0 {
		goto V
	}
	N = 0
	O = 1
n:
	ap = D
	aq = l1
	S = N
	ar = O
	goto i
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = 1
	i = w << (uint(ai) % 32)
	a0 = m.G0
	x = a0 - 16
	m.G0 = x
	if uint32(ai) <= uint32(i) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 0
	a1 = Fn12730(m, x+12, 4, i)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if a1 != 0 {
		goto X
	}
	aj = a2
Y:
	y = aj
Z:
	m.G0 = x + 16
	if y == 0 {
		goto v
	}
	if i != 0 {
		goto aa
	}
	Q = w
	R = y
	goto c
W:
	a3 = Fn12722(m, i)
	a = m.M
	y = a3
	goto Z
X:
	aj = 0
	goto Y
aa:
	base.MemoryCopy(m, y, aZ, i)
	Q = w
	R = y
	goto c
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = 1
	j = v << (uint(ak) % 32)
	a5 = m.G0
	z = a5 - 16
	m.G0 = z
	if uint32(ak) <= uint32(j) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	a6 = Fn12730(m, z+12, 4, j)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a6 != 0 {
		goto ac
	}
	al = a7
ad:
	A = al
ae:
	m.G0 = z + 16
	if A == 0 {
		goto u
	}
	if j == 0 {
		N = v
		O = A
		goto n
	}
	base.MemoryCopy(m, A, a4, j)
	N = v
	O = A
	goto n
ab:
	a8 = Fn12722(m, j)
	a = m.M
	A = a8
	goto ae
ac:
	al = 0
	goto ad
}
func Fn11843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, j, b, g, z, h, A, B, i, C, D, E, F, G, H, I int32
	var J, K, k, l, n, L, N, e, o, O, P, p, q, r, s, Q int32
	var R, S, T, U, c, t, u, V, W, v, w, x, d, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, f int32
	var ag, ah int64
	y = m.G0
	j = 48
	b = y - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 396
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19775703, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	if A != 0 {
		c = 1
	} else {
		B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		if B&128 != 0 {
			N = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630306, 3)
			a = m.M
			if N != 0 {
				c = 1
			} else {
				ag = *(*int64)(unsafe.Add(a, uint32(l1)))
				e = 1
				*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(e)
				*(*int64)(unsafe.Add(a, uint32(b)+12)) = ag
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19630584
				ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
				*(*int64)(unsafe.Add(a, uint32(b)+36)) = ah
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 27
				o = b + 12
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
				O = Fn9216(m, o, 19775708, 8)
				a = m.M
				if O != 0 {
					c = e
				} else {
					P = Fn9216(m, b+12, 19776222, 2)
					a = m.M
					if P != 0 {
						c = e
					} else {
						p = 44
						*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + p
						q = 28
						r = 8
						s = 11
						Q = Fn9276(m, b+q, 19776179, r, 19775221, r, l0+24, 4992, 19777908, 9, l0, 4993, 19777917, s, l0+q, 4927, 19775348, s, b+p, 4711)
						a = m.M
						if Q != 0 {
							c = e
						} else {
							R = *(*int32)(unsafe.Add(a, uint32(b)+28))
							S = *(*int32)(unsafe.Add(a, uint32(b)+32))
							T = *(*int32)(unsafe.Add(a, uint32(S)+12))
							U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, R, 19630309, 2)
							a = m.M
							c = U
						}
					}
				}
			}
		} else {
			i = 1
			C = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, 19630303, 3)
			a = m.M
			if C != 0 {
				c = i
			} else {
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				F = *(*int32)(unsafe.Add(a, uint32(E)+12))
				G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, 19775708, 8)
				a = m.M
				if G != 0 {
					c = i
				} else {
					H = *(*int32)(unsafe.Add(a, uint32(l1)))
					I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
					J = *(*int32)(unsafe.Add(a, uint32(I)+12))
					K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, 19776222, 2)
					a = m.M
					if K != 0 {
						c = i
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 44
						k = 8
						l = 11
						n = 28
						L = Fn9276(m, l1, 19776179, k, 19775221, k, l0+24, 4992, 19777908, 9, l0, 4993, 19777917, l, l0+n, 4927, 19775348, l, b+n, 4711)
						a = m.M
						c = L
					}
				}
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(c)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(t)
	u = 11
	V = Fn8678(m, b+4, 19775716, u, l0+j, 4994)
	a = m.M
	W = Fn8678(m, V, 19775348, u, b, 4711)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	x = v | w
	if v != t {
		f = x
	} else {
		if w&1 != 0 {
			f = x
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(W)))
			X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
			if X&128 != 0 {
				ac = *(*int32)(unsafe.Add(a, uint32(d)))
				ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
				ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
				af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, ac, 19774971, 1)
				a = m.M
				f = af
			} else {
				Y = *(*int32)(unsafe.Add(a, uint32(d)))
				Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
				aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
				ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, Y, 19630533, 2)
				a = m.M
				f = ab
			}
		}
	}
	m.G0 = b + 48
	return f & 1
}
func Fn11854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, b, i, Q, o, aF, f, R, p, q, aG, aH, d, j, r, k int32
	var S, T, U, s, V, W, X, Y, Z, aI, aJ, aa, t, g, ab, ac int32
	var ad, ae, aK, u, v, af, aL, w, ag, aM, x, y, aN, z, ah, ai int32
	var aO, A, B, aP, C, aj, ak, aQ, aR, aS, al, aT, e, l, D, n int32
	var am, an, ao, E, ap, aq, ar, as, at, aU, aV, au, F, h, av, aw int32
	var ax, ay, aW, G, H, az, aX, I, aA, aY, J, K, aZ, L, aB, a0 int32
	var N, O, a1, P, aC, a2, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var aD int64
	aE = m.G0
	b = aE - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aF = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19775253, 9)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aF != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aG = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630311, q)
	a = m.M
	if aG != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aH = m.G0
	d = aH - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	U = 10000
	s = base.I32_div_u_s(k, U)
	V = k - s*U
	W = 65535
	X = 100
	Y = base.I32_div_u_s(V&W, X)
	Z = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((V-Y*X)&W<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aJ)
	aa = r + T
	if 9999999 < uint32(k) {
		r = aa
		k = s
		goto i
	}
	t = aa
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	af = v + -1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(d+6+af))) = uint8(aL)
	w = af
m:
	ag = 1
	aM = Fn9165(m, l1, ag, ag, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aM == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, a7, 19775928, 1)
	a = m.M
	c = ba
	goto a
e:
	aR = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630312, 2)
	a = m.M
	if aR != 0 {
		c = R
		goto a
	}
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	al = base.I32_wrap_i64(aD)
	if al&33554432 != 0 {
		goto n
	}
	if al&67108864 != 0 {
		goto o
	}
	aT = m.G0
	e = aT - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	am = e + 6 + D
	an = -4
	ao = 10000
	E = base.I32_div_u_s(n, ao)
	ap = n - E*ao
	aq = 65535
	ar = 100
	as = base.I32_div_u_s(ap&aq, ar)
	at = 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+an))) = uint16(aU)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((ap-as*ar)&aq<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+-2))) = uint16(aV)
	au = D + an
	if 9999999 < uint32(n) {
		D = au
		n = E
		goto q
	}
	F = au
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	az = H + -1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(e+6+az))) = uint8(aX)
	I = az
u:
	aA = 1
	aY = Fn9165(m, b+24, aA, aA, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if aY == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aP)
	C = B + -1
	aj = int32(uint32(A) >> 4)
	if aj != 0 {
		A = aj
		B = C
		goto v
	}
	ak = 1
	aQ = Fn9165(m, l1, ak, 20106596, 2, b+24+C+-1, 9-C)
	a = m.M
	if aQ == 0 {
		goto b
	}
	c = ak
	goto a
f:
	x = f
	y = 9
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aN)
	z = y + -1
	ah = int32(uint32(x) >> 4)
	if ah != 0 {
		x = ah
		y = z
		goto w
	}
	ai = 1
	aO = Fn9165(m, l1, ai, 20106596, 2, b+24+z+-1, 9-z)
	a = m.M
	if aO == 0 {
		goto b
	}
	c = ai
	goto a
j:
	ab = t + -2
	ac = 65535
	ad = 100
	ae = base.I32_div_u_s(g&ac, ad)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((g-ae*ad)&ac<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ab))) = uint16(aK)
	u = ae
	v = ab
	goto k
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, 19630309, 2)
	a = m.M
	if a6 != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(a1)
	P = O + -1
	aC = int32(uint32(N) >> 4)
	if aC != 0 {
		N = aC
		O = P
		goto x
	}
	a2 = Fn9165(m, b+24, 1, 20106596, 2, b+40+P+-1, 9-P)
	a = m.M
	if a2 == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(aZ)
	L = K + -1
	aB = int32(uint32(J) >> 4)
	if aB != 0 {
		J = aB
		K = L
		goto y
	}
	a0 = Fn9165(m, b+24, 1, 20106596, 2, b+40+L+-1, 9-L)
	a = m.M
	if a0 != 0 {
		goto d
	}
	goto c
r:
	av = F + -2
	aw = 65535
	ax = 100
	ay = base.I32_div_u_s(h&aw, ax)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((h-ay*ax)&aw<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+av))) = uint16(aW)
	G = ay
	H = av
	goto s
}
func Fn11865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bV, b, r, aL, v, bW, bX, w, bY, bZ, d, aM, k, aN, aO, aP int32
	var b0, x, y, aQ, b1, z, aR, b2, b3, A, B, aS, b4, C, aT, b5 int32
	var b6, D, E, aU, b7, F, aV, b8, G, b9, ca, H, aW, s, cb, e int32
	var aX, l, aY, aZ, a0, cc, I, J, a1, cd, K, a2, ce, cf, L, N int32
	var a3, cg, O, a4, ch, ci, P, Q, a5, cj, R, a6, ck, S, cl, cm int32
	var cn, co, a7, j, cp, cq, cr, cs, T, a8, t, ct, f, a9, n, ba int32
	var bb, bc, cu, U, V, bd, cv, W, be, cw, cx, X, Y, bf, cy, Z int32
	var bg, cz, cA, aa, ab, bh, cB, ac, bi, cC, ad, cD, cE, cF, cG, cH int32
	var g, bj, o, bk, bl, bm, cI, ae, af, bn, cJ, ag, bo, cK, cL, ah int32
	var ai, bp, cM, aj, bq, cN, cO, ak, al, br, cP, am, bs, cQ, an, cR int32
	var bt, cS, cT, cU, cV, ao, bu, bv, bw, u, cW, h, ap, bx, p, by int32
	var bz, bA, cX, aq, ar, bB, cY, as, bC, cZ, c0, at, au, bD, c1, av int32
	var bE, c2, c3, aw, ax, bF, c4, ay, bG, c5, az, c6, c7, c8, c9, da int32
	var i, aA, bH, q, bI, bJ, bK, db, aB, aC, bL, dc, aD, bM, dd, de int32
	var aE, aF, bN, df, aG, bO, dg, dh, aH, aI, bP, di, aJ, bQ, dj, aK int32
	var dk, dl, bR, bS, dm, dn, c int32
	var bT, do, bU, dp int64
	bV = m.G0
	b = bV - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 2
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bW = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, r, 19776573, 7)
	a = m.M
	if bW == 0 {
		goto j
	}
	c = 1
a:
	m.G0 = b + 48
	return c
j:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if bX&128 != 0 {
		goto k
	}
	w = 1
	bY = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, r, 19630311, w)
	a = m.M
	if bY != 0 {
		c = w
		goto a
	}
	bZ = m.G0
	d = bZ - 16
	m.G0 = d
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM&33554432 != 0 {
		goto l
	}
	if aM&67108864 != 0 {
		goto m
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(k) < 10 {
		x = 3
		y = k
		goto n
	}
	aN = 1
	aO = 100
	aP = base.I32_div_u_s(k, aO)
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32((k-aP*aO)&255<<(uint(aN)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(b0)
	x = aN
	y = aP
n:
	if k == 0 {
		goto o
	}
	if y == 0 {
		z = x
		goto p
	}
o:
	aQ = x + -1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(d+11+aQ))) = uint8(b1)
	z = aQ
p:
	aR = 1
	b2 = Fn9165(m, l1, aR, aR, 0, d+11+z, z^3)
	a = m.M
	G = b2
b:
	m.G0 = d + 16
	if G != 0 {
		c = w
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a7 = b9
q:
	j = l0 + 1
	if a7&8388608 != 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cs = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, cp, 19774836, 2)
	a = m.M
	if cs == 0 {
		goto s
	}
	c = 1
	goto a
k:
	ca = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, r, 19630312, 2)
	a = m.M
	if ca == 0 {
		goto t
	}
	c = 1
	goto a
m:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	D = 3
	E = b6
u:
	aU = 15
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(E&aU)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+D+-2))) = uint8(b7)
	F = D + -1
	aV = int32(uint32(E)>>4) & aU
	if aV != 0 {
		D = F
		E = aV
		goto u
	}
	b8 = Fn9165(m, l1, 1, 20106596, 2, d+14+F+-1, 3-F)
	a = m.M
	G = b8
	goto b
l:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	A = 3
	B = b3
v:
	aS = 15
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(B&aS)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+A+-2))) = uint8(b4)
	C = A + -1
	aT = int32(uint32(B)>>4) & aS
	if aT != 0 {
		A = C
		B = aT
		goto v
	}
	b5 = Fn9165(m, l1, 1, 20106596, 2, d+9+C+-1, 3-C)
	a = m.M
	G = b5
	goto b
t:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	aW = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + aW
	s = b + 32
	cb = m.G0
	e = cb - aW
	m.G0 = e
	aX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aX&33554432 != 0 {
		goto w
	}
	if aX&67108864 != 0 {
		goto x
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(l) < 10 {
		I = 3
		J = l
		goto y
	}
	aY = 1
	aZ = 100
	a0 = base.I32_div_u_s(l, aZ)
	cc = int32(*(*uint16)(unsafe.Add(a, uint32((l-a0*aZ)&255<<(uint(aY)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cc)
	I = aY
	J = a0
y:
	if l == 0 {
		goto z
	}
	if J == 0 {
		K = I
		goto A
	}
z:
	a1 = I + -1
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(e+11+a1))) = uint8(cd)
	K = a1
A:
	a2 = 1
	ce = Fn9165(m, s, a2, a2, 0, e+11+K, K^3)
	a = m.M
	S = ce
c:
	m.G0 = e + 16
	if S != 0 {
		c = H
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	co = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, cl, 19630309, 2)
	a = m.M
	if co != 0 {
		c = H
		goto a
	}
	a7 = base.I32_wrap_i64(bT)
	goto q
x:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	P = 3
	Q = ci
B:
	a5 = 15
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(Q&a5)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(e+14+P+-2))) = uint8(cj)
	R = P + -1
	a6 = int32(uint32(Q)>>4) & a5
	if a6 != 0 {
		P = R
		Q = a6
		goto B
	}
	ck = Fn9165(m, s, 1, 20106596, 2, e+14+R+-1, 3-R)
	a = m.M
	S = ck
	goto c
w:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	L = 3
	N = cf
C:
	a3 = 15
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(N&a3)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(e+9+L+-2))) = uint8(cg)
	O = L + -1
	a4 = int32(uint32(N)>>4) & a3
	if a4 != 0 {
		L = O
		N = a4
		goto C
	}
	ch = Fn9165(m, s, 1, 20106596, 2, e+9+O+-1, 3-O)
	a = m.M
	S = ch
	goto c
d:
	if bt&8388608 != 0 {
		goto D
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cV = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, cS, 19774836, 2)
	a = m.M
	if cV == 0 {
		goto E
	}
	c = 1
	goto a
s:
	cH = m.G0
	g = cH - 16
	m.G0 = g
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bj&33554432 != 0 {
		goto F
	}
	if bj&67108864 != 0 {
		goto G
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(o) < 10 {
		ae = 3
		af = o
		goto H
	}
	bk = 1
	bl = 100
	bm = base.I32_div_u_s(o, bl)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32((o-bm*bl)&255<<(uint(bk)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(cI)
	ae = bk
	af = bm
H:
	if o == 0 {
		goto I
	}
	if af == 0 {
		ag = ae
		goto J
	}
I:
	bn = ae + -1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(g+11+bn))) = uint8(cJ)
	ag = bn
J:
	bo = 1
	cK = Fn9165(m, l1, bo, bo, 0, g+11+ag, ag^3)
	a = m.M
	an = cK
e:
	m.G0 = g + 16
	if an == 0 {
		goto K
	}
	c = 1
	goto a
r:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = do
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	a8 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + a8
	t = b + 32
	ct = m.G0
	f = ct - a8
	m.G0 = f
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if a9&33554432 != 0 {
		goto L
	}
	if a9&67108864 != 0 {
		goto M
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(n) < 10 {
		U = 3
		V = n
		goto N
	}
	ba = 1
	bb = 100
	bc = base.I32_div_u_s(n, bb)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32((n-bc*bb)&255<<(uint(ba)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(cu)
	U = ba
	V = bc
N:
	if n == 0 {
		goto O
	}
	if V == 0 {
		W = U
		goto P
	}
O:
	bd = U + -1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(f+11+bd))) = uint8(cv)
	W = bd
P:
	be = 1
	cw = Fn9165(m, t, be, be, 0, f+11+W, W^3)
	a = m.M
	ad = cw
f:
	m.G0 = f + 16
	if ad != 0 {
		c = T
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cG = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, cD, 19630309, 2)
	a = m.M
	if cG != 0 {
		c = T
		goto a
	}
	bt = base.I32_wrap_i64(bU)
	goto d
M:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aa = 3
	ab = cA
Q:
	bh = 15
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ab&bh)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(f+14+aa+-2))) = uint8(cB)
	ac = aa + -1
	bi = int32(uint32(ab)>>4) & bh
	if bi != 0 {
		aa = ac
		ab = bi
		goto Q
	}
	cC = Fn9165(m, t, 1, 20106596, 2, f+14+ac+-1, 3-ac)
	a = m.M
	ad = cC
	goto f
L:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	X = 3
	Y = cx
R:
	bf = 15
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Y&bf)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(f+9+X+-2))) = uint8(cy)
	Z = X + -1
	bg = int32(uint32(Y)>>4) & bf
	if bg != 0 {
		X = Z
		Y = bg
		goto R
	}
	cz = Fn9165(m, t, 1, 20106596, 2, f+9+Z+-1, 3-Z)
	a = m.M
	ad = cz
	goto f
K:
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = cR
	goto d
G:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ak = 3
	al = cO
S:
	br = 15
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(al&br)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(g+14+ak+-2))) = uint8(cP)
	am = ak + -1
	bs = int32(uint32(al)>>4) & br
	if bs != 0 {
		ak = am
		al = bs
		goto S
	}
	cQ = Fn9165(m, l1, 1, 20106596, 2, g+14+am+-1, 3-am)
	a = m.M
	an = cQ
	goto e
F:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ah = 3
	ai = cL
T:
	bp = 15
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ai&bp)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(g+9+ah+-2))) = uint8(cM)
	aj = ah + -1
	bq = int32(uint32(ai)>>4) & bp
	if bq != 0 {
		ah = aj
		ai = bq
		goto T
	}
	cN = Fn9165(m, l1, 1, 20106596, 2, g+9+aj+-1, 3-aj)
	a = m.M
	an = cN
	goto e
g:
	dm = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	dn = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, bS, 19775928, 1)
	a = m.M
	c = dn
	goto a
E:
	da = m.G0
	i = da - 16
	m.G0 = i
	aA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bH&33554432 != 0 {
		goto U
	}
	if bH&67108864 != 0 {
		goto V
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if uint32(q) < 10 {
		aB = 3
		aC = q
		goto W
	}
	bI = 1
	bJ = 100
	bK = base.I32_div_u_s(q, bJ)
	db = int32(*(*uint16)(unsafe.Add(a, uint32((q-bK*bJ)&255<<(uint(bI)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(db)
	aB = bI
	aC = bK
W:
	if q == 0 {
		goto X
	}
	if aC == 0 {
		aD = aB
		goto Y
	}
X:
	bL = aB + -1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(i+11+bL))) = uint8(dc)
	aD = bL
Y:
	bM = 1
	dd = Fn9165(m, l1, bM, bM, 0, i+11+aD, aD^3)
	a = m.M
	aK = dd
h:
	m.G0 = i + 16
	if aK != 0 {
		c = 1
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = dk
	bS = dl
	goto g
D:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 19630584
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + bw
	u = b + 32
	cW = m.G0
	h = cW - bw
	m.G0 = h
	ap = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bx&33554432 != 0 {
		goto Z
	}
	if bx&67108864 != 0 {
		goto aa
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if uint32(p) < 10 {
		aq = 3
		ar = p
		goto ab
	}
	by = 1
	bz = 100
	bA = base.I32_div_u_s(p, bz)
	cX = int32(*(*uint16)(unsafe.Add(a, uint32((p-bA*bz)&255<<(uint(by)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(cX)
	aq = by
	ar = bA
ab:
	if p == 0 {
		goto ac
	}
	if ar == 0 {
		as = aq
		goto ad
	}
ac:
	bB = aq + -1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(h+11+bB))) = uint8(cY)
	as = bB
ad:
	bC = 1
	cZ = Fn9165(m, u, bC, bC, 0, h+11+as, as^3)
	a = m.M
	az = cZ
i:
	m.G0 = h + 16
	if az != 0 {
		c = ao
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	c9 = m.T0[c8].(func(*base.Module, int32, int32, int32) int32)(m, c6, 19630309, 2)
	a = m.M
	if c9 == 0 {
		bR = bu
		bS = bv
		goto g
	}
	c = ao
	goto a
aa:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aw = 3
	ax = c3
ae:
	bF = 15
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax&bF)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(h+14+aw+-2))) = uint8(c4)
	ay = aw + -1
	bG = int32(uint32(ax)>>4) & bF
	if bG != 0 {
		aw = ay
		ax = bG
		goto ae
	}
	c5 = Fn9165(m, u, 1, 20106596, 2, h+14+ay+-1, 3-ay)
	a = m.M
	az = c5
	goto i
Z:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	at = 3
	au = c0
af:
	bD = 15
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(au&bD)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(h+9+at+-2))) = uint8(c1)
	av = at + -1
	bE = int32(uint32(au)>>4) & bD
	if bE != 0 {
		at = av
		au = bE
		goto af
	}
	c2 = Fn9165(m, u, 1, 20106596, 2, h+9+av+-1, 3-av)
	a = m.M
	az = c2
	goto i
V:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aH = 3
	aI = dh
ag:
	bP = 15
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aI&bP)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(i+14+aH+-2))) = uint8(di)
	aJ = aH + -1
	bQ = int32(uint32(aI)>>4) & bP
	if bQ != 0 {
		aH = aJ
		aI = bQ
		goto ag
	}
	dj = Fn9165(m, l1, 1, 20106596, 2, i+14+aJ+-1, 3-aJ)
	a = m.M
	aK = dj
	goto h
U:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aE = 3
	aF = de
ah:
	bN = 15
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aF&bN)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(i+9+aE+-2))) = uint8(df)
	aG = aE + -1
	bO = int32(uint32(aF)>>4) & bN
	if bO != 0 {
		aE = aG
		aF = bO
		goto ah
	}
	dg = Fn9165(m, l1, 1, 20106596, 2, i+9+aG+-1, 3-aG)
	a = m.M
	aK = dg
	goto h
}
func Fn11889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, z, n, h, A, B, C, i, D, o, E, F, p int32
	var q, r, G, H, s, j, t, k, u, I, g, J, K, L, v, l int32
	var N, c, O, P, d, Q, R, e, S, T, f, U int32
	var V, W, X, Y, Z, aa int64
	w = m.G0
	b = w - 64
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x == 0 {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if y == 1 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V^2|W == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if z == 2 {
		goto g
	}
	Fn11704(m, b+8, l1, l2+216, l3)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 2 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 2 <= uint32(A) {
		goto i
	}
	Fn12726(m, h)
	a = m.M
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
a:
	m.G0 = b + 64
	return
i:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+36)
	T = m.G0
	f = T - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 16779917
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11145(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	R = m.G0
	e = R - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+60)
	P = m.G0
	d = P - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16779917
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8672(m, 19631636, 43, 19772760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 149
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19770656
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19770732
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8594(m, 19779544, 81, 19770748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8672(m, 19631636, 43, 19772728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19779544, 81, 19769236)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	if uint32(i) < uint32(l) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
o:
	if u == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = L
	l = K
	goto d
b:
	Fn11706(m, l0, l1, l2, l3)
	a = m.M
	goto a
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(C)
	i = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if E == o {
		goto n
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z^2|aa == 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if F == 2 {
		goto l
	}
	p = l2 + 408
	q = l1 + 656
	r = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+354)))
	if G != 1 {
		s = 0
		goto p
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(r)+355)))
	s = H
p:
	Fn11558(m, b+48, q, p, b+8)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t == 2 {
		g = j
		goto q
	}
	if t != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s&1 == 0 {
		v = j
		l = k
		goto d
	}
	Fn11557(m, b+36, b+8, j, k, k, q, p)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u != 2 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = I
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(J) {
		goto k
	}
	Fn12726(m, g)
	a = m.M
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto a
}
func Fn11891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, C, D, E, k, l, F, G, n, o, i, p, q, H, f int32
	var I, J, r, K, s, L, N, t, u, v, O, P, w, x, j, y int32
	var z, Q, g, R, S, A, T, c, U, V, d, W, X, e, Y, h int32
	var Z, aa, ab, ac, ad, ae int64
	B = m.G0
	b = B - 64
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C == 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if D == 1 {
		goto e
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if Z^2|aa == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if E == 2 {
		goto g
	}
	k = l1 + 216
	l = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+354)))
	if F != 1 {
		n = 0
		goto h
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+355)))
	n = G
h:
	Fn11534(m, b+8, l0, k, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 2 {
		f = o
		goto i
	}
	if i&n&1 == 0 {
		r = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11533(m, b+48, l2, o, p, p, l0, k)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q != 2 {
		r = q
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = H
i:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 2 <= uint32(I) {
		goto j
	}
	Fn12726(m, f)
	a = m.M
f:
	J = Fn11710(m, l0, l1, l2)
	a = m.M
	h = J
a:
	m.G0 = b + 64
	return h
k:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+60)
	X = m.G0
	e = X - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16779917
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+36)
	V = m.G0
	d = V - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16779917
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19777360
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8672(m, 19631636, 43, 19772760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	T = m.G0
	c = T - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 149
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19770656
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19770732
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8594(m, 19779544, 81, 19770748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8672(m, 19631636, 43, 19772744)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8594(m, 19779544, 81, 19771996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(K)
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	s = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if L == s {
		goto n
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if ad^2|ae == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if N == 2 {
		goto l
	}
	t = l1 + 408
	u = l0 + 656
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+354)))
	if O != 1 {
		w = 0
		goto o
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+355)))
	w = P
o:
	Fn11558(m, b+48, u, t, b+8)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j == 2 {
		g = x
		goto p
	}
	if j&w&1 == 0 {
		A = j
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11557(m, b+36, b+8, x, y, y, u, t)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z != 2 {
		A = z
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = Q
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 2 <= uint32(R) {
		goto k
	}
	Fn12726(m, g)
	a = m.M
	S = Fn11710(m, l0, l1, l2)
	a = m.M
	h = S
	goto a
b:
	h = base.B2i32(r == 1)
	goto a
c:
	h = base.B2i32(A != 0)
	goto a
}
func Fn11927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, b, i, Q, o, aF, f, R, p, q, aG, aH, d, j, r, k int32
	var S, T, U, s, V, W, X, Y, Z, aI, aJ, aa, t, g, ab, ac int32
	var ad, ae, aK, u, v, af, aL, w, ag, aM, x, y, aN, z, ah, ai int32
	var aO, A, B, aP, C, aj, ak, aQ, aR, aS, al, aT, e, l, D, n int32
	var am, an, ao, E, ap, aq, ar, as, at, aU, aV, au, F, h, av, aw int32
	var ax, ay, aW, G, H, az, aX, I, aA, aY, J, K, aZ, L, aB, a0 int32
	var N, O, a1, P, aC, a2, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var aD int64
	aE = m.G0
	b = aE - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aF = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19775253, 9)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	R = 1
	if aF != 0 {
		c = R
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&8388608 != 0 {
		goto e
	}
	q = 1
	aG = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630311, q)
	a = m.M
	if aG != 0 {
		c = q
		goto a
	}
	if p&33554432 != 0 {
		goto f
	}
	if p&67108864 != 0 {
		goto g
	}
	aH = m.G0
	d = aH - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(j) < 1000 {
		t = 10
		g = j
		goto h
	}
	r = 10
	k = j
i:
	S = d + 6 + r
	T = -4
	U = 10000
	s = base.I32_div_u_s(k, U)
	V = k - s*U
	W = 65535
	X = 100
	Y = base.I32_div_u_s(V&W, X)
	Z = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+T))) = uint16(aI)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32((V-Y*X)&W<<(uint(Z)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(S+-2))) = uint16(aJ)
	aa = r + T
	if 9999999 < uint32(k) {
		r = aa
		k = s
		goto i
	}
	t = aa
	g = s
h:
	if 9 < uint32(g) {
		goto j
	}
	u = g
	v = t
k:
	if j == 0 {
		goto l
	}
	if u == 0 {
		w = v
		goto m
	}
l:
	af = v + -1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(d+6+af))) = uint8(aL)
	w = af
m:
	ag = 1
	aM = Fn9165(m, l1, ag, ag, 0, d+6+w, 10-w)
	a = m.M
	m.G0 = d + 16
	if aM == 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 48
	return c
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, a7, 19775928, 1)
	a = m.M
	c = ba
	goto a
e:
	aR = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, i, 19630312, 2)
	a = m.M
	if aR != 0 {
		c = R
		goto a
	}
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19630584
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 23
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 8
	al = base.I32_wrap_i64(aD)
	if al&33554432 != 0 {
		goto n
	}
	if al&67108864 != 0 {
		goto o
	}
	aT = m.G0
	e = aT - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(l) < 1000 {
		F = 10
		h = l
		goto p
	}
	D = 10
	n = l
q:
	am = e + 6 + D
	an = -4
	ao = 10000
	E = base.I32_div_u_s(n, ao)
	ap = n - E*ao
	aq = 65535
	ar = 100
	as = base.I32_div_u_s(ap&aq, ar)
	at = 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+an))) = uint16(aU)
	aV = int32(*(*uint16)(unsafe.Add(a, uint32((ap-as*ar)&aq<<(uint(at)%32))+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(am+-2))) = uint16(aV)
	au = D + an
	if 9999999 < uint32(n) {
		D = au
		n = E
		goto q
	}
	F = au
	h = E
p:
	if 9 < uint32(h) {
		goto r
	}
	G = h
	H = F
s:
	if l == 0 {
		goto t
	}
	if G == 0 {
		I = H
		goto u
	}
t:
	az = H + -1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[159]))))
	*(*uint8)(unsafe.Add(a, uint32(e+6+az))) = uint8(aX)
	I = az
u:
	aA = 1
	aY = Fn9165(m, b+24, aA, aA, 0, e+6+I, 10-I)
	a = m.M
	m.G0 = e + 16
	if aY == 0 {
		goto c
	}
d:
	c = 1
	goto a
g:
	A = f
	B = 9
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(A&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+B+-2))) = uint8(aP)
	C = B + -1
	aj = int32(uint32(A) >> 4)
	if aj != 0 {
		A = aj
		B = C
		goto v
	}
	ak = 1
	aQ = Fn9165(m, l1, ak, 20106596, 2, b+24+C+-1, 9-C)
	a = m.M
	if aQ == 0 {
		goto b
	}
	c = ak
	goto a
f:
	x = f
	y = 9
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(x&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+24+y+-2))) = uint8(aN)
	z = y + -1
	ah = int32(uint32(x) >> 4)
	if ah != 0 {
		x = ah
		y = z
		goto w
	}
	ai = 1
	aO = Fn9165(m, l1, ai, 20106596, 2, b+24+z+-1, 9-z)
	a = m.M
	if aO == 0 {
		goto b
	}
	c = ai
	goto a
j:
	ab = t + -2
	ac = 65535
	ad = 100
	ae = base.I32_div_u_s(g&ac, ad)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((g-ae*ad)&ac<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(d+6+ab))) = uint16(aK)
	u = ae
	v = ab
	goto k
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, a3, 19630309, 2)
	a = m.M
	if a6 != 0 {
		c = 1
		goto a
	}
	goto b
o:
	N = f
	O = 9
x:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N&15)+uint32(_consts[157]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+O+-2))) = uint8(a1)
	P = O + -1
	aC = int32(uint32(N) >> 4)
	if aC != 0 {
		N = aC
		O = P
		goto x
	}
	a2 = Fn9165(m, b+24, 1, 20106596, 2, b+40+P+-1, 9-P)
	a = m.M
	if a2 == 0 {
		goto c
	}
	goto d
n:
	J = f
	K = 9
y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[156]))))
	*(*uint8)(unsafe.Add(a, uint32(b+40+K+-2))) = uint8(aZ)
	L = K + -1
	aB = int32(uint32(J) >> 4)
	if aB != 0 {
		J = aB
		K = L
		goto y
	}
	a0 = Fn9165(m, b+24, 1, 20106596, 2, b+40+L+-1, 9-L)
	a = m.M
	if a0 != 0 {
		goto d
	}
	goto c
r:
	av = F + -2
	aw = 65535
	ax = 100
	ay = base.I32_div_u_s(h&aw, ax)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((h-ay*ax)&aw<<1)+uint32(_consts[158]))))
	*(*uint16)(unsafe.Add(a, uint32(e+6+av))) = uint16(aW)
	G = ay
	H = av
	goto s
}
func Fn12129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var be, b, v, w, x, y, z, ag, ah, ai, aj, ak, c, al, A, am int32
	var an, ao, bf, B, C, D, E, F, ap, aq, ar, as, at, d, au, G int32
	var av, aw, bg, H, I, J, K, L, ax, ay, az, aA, aB, e, aC, N int32
	var aD, aE, bh, O, P, Q, R, S, aF, aG, aH, aI, aJ, f, aK, T int32
	var aL, aM, bi, U, V, W, X, Y, aN, aO, aP, aQ, aR, g, aS, h int32
	var i, bj, Z, aa, ab, ac, ad, aT, aU, aV, aW, aX, ae, aY, j, aZ int32
	var k, a0, l, a1, n, a2, o, p, q, a3, a4, a5, r, s, a6, a7 int32
	var af, a8, a9, ba, bb, t, u, bc, bd, bk, bl int32
	var bm, bn int64
	be = m.G0
	b = be - 16
	m.G0 = b
	v = 9
	if uint32(l2) < uint32(v) {
		goto h
	}
	w = v
i:
	x = 0
	if w == x {
		c = x
		goto a
	}
	y = 19950416
	z = l1
	ag = w
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ah != ai {
		goto k
	}
	aj = 1
	ak = ag + -1
	if ak != 0 {
		y = y + aj
		z = z + aj
		ag = ak
		goto j
	}
	c = x
a:
	if c != 0 {
		goto l
	}
	al = 9 - l2
m:
	if 0 < al {
		goto n
	}
	A = v
o:
	am = 4
	an = A | am
	ao = an << (uint(am) % 32)
	bf = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[162])))
	B = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[163])))
	if uint32(B) < uint32(l2) {
		goto p
	}
	C = l2
q:
	D = 0
	if C == D {
		d = D
		goto b
	}
	E = bf
	F = l1
	ap = C
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aq != ar {
		goto s
	}
	as = 1
	at = ap + -1
	if at != 0 {
		E = E + as
		F = F + as
		ap = at
		goto r
	}
	d = D
b:
	if d != 0 {
		goto t
	}
	au = B - l2
u:
	if 0 < au {
		goto v
	}
	G = an
w:
	av = G | 2
	aw = av << 4
	bg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[162])))
	H = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[163])))
	if uint32(H) < uint32(l2) {
		goto x
	}
	I = l2
y:
	J = 0
	if I == J {
		e = J
		goto c
	}
	K = bg
	L = l1
	ax = I
z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ay != az {
		goto A
	}
	aA = 1
	aB = ax + -1
	if aB != 0 {
		K = K + aA
		L = L + aA
		ax = aB
		goto z
	}
	e = J
c:
	if e != 0 {
		goto B
	}
	aC = H - l2
C:
	if 0 < aC {
		goto D
	}
	N = av
E:
	aD = N + 1
	aE = aD << 4
	bh = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[162])))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[163])))
	if uint32(O) < uint32(l2) {
		goto F
	}
	P = l2
G:
	Q = 0
	if P == Q {
		f = Q
		goto d
	}
	R = bh
	S = l1
	aF = P
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aG != aH {
		goto I
	}
	aI = 1
	aJ = aF + -1
	if aJ != 0 {
		R = R + aI
		S = S + aI
		aF = aJ
		goto H
	}
	f = Q
d:
	if f != 0 {
		goto J
	}
	aK = O - l2
K:
	if 0 < aK {
		goto L
	}
	T = aD
M:
	aL = T + 1
	aM = aL << 4
	bi = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[162])))
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[163])))
	if uint32(U) < uint32(l2) {
		goto N
	}
	V = l2
O:
	W = 0
	if V == W {
		g = W
		goto e
	}
	X = bi
	Y = l1
	aN = V
P:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aO != aP {
		goto Q
	}
	aQ = 1
	aR = aN + -1
	if aR != 0 {
		X = X + aQ
		Y = Y + aQ
		aN = aR
		goto P
	}
	g = W
e:
	if g != 0 {
		goto R
	}
	aS = U - l2
S:
	if 0 < aS {
		goto T
	}
	h = aL
U:
	i = h << 4
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	if uint32(Z) < uint32(l2) {
		goto V
	}
	aa = l2
W:
	ab = 0
	if aa == ab {
		ae = ab
		goto f
	}
	ac = bj
	ad = l1
	aT = aa
X:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aU != aV {
		goto Y
	}
	aW = 1
	aX = aT + -1
	if aX != 0 {
		ac = ac + aW
		ad = ad + aW
		aT = aX
		goto X
	}
	ae = ab
f:
	if Z != l2 {
		goto g
	}
	if ae != 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	aZ = j << 3
	k = Fn12723(m, aZ)
	a = m.M
	if k == 0 {
		goto Z
	}
	if int32(1)<<(uint(h)%32)&180486 != 0 {
		a8 = 0
		goto aa
	}
	a0 = 0
	l = a0
	a1 = a0
ab:
	n = k + l
	a2 = 4
	o = aY + l
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(o+a2)))
	if uint32(q) < uint32(p) {
		goto ac
	}
	a3 = q
ad:
	*(*int32)(unsafe.Add(a, uint32(n+a2))) = a3
	if uint32(p) < uint32(q) {
		goto ae
	}
	a4 = q
af:
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	a5 = 12
	r = *(*int32)(unsafe.Add(a, uint32(o+8)))
	s = *(*int32)(unsafe.Add(a, uint32(o+a5)))
	if uint32(s) < uint32(r) {
		goto ag
	}
	a6 = s
ah:
	*(*int32)(unsafe.Add(a, uint32(n+a5))) = a6
	if uint32(r) < uint32(s) {
		goto ai
	}
	a7 = s
aj:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = a7
	af = a1 + 2
	if j&-2 != af {
		l = l + 16
		a1 = af
		goto ab
	}
	if int32(1)<<(uint(h)%32)&76864 != 0 {
		goto ak
	}
	a8 = af
aa:
	a9 = a8 << 3
	ba = k + a9
	bb = aY + a9
	t = *(*int32)(unsafe.Add(a, uint32(bb)))
	u = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	if uint32(u) < uint32(t) {
		goto al
	}
	bc = u
am:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = bc
	if uint32(t) < uint32(u) {
		goto an
	}
	bd = u
ao:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bd
ak:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn11583(m, b)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bn
ap:
	m.G0 = b + 16
	return
h:
	w = l2
	goto i
k:
	c = ah - ai
	goto a
l:
	al = c
	goto m
n:
	A = 0
	goto o
p:
	C = B
	goto q
s:
	d = aq - ar
	goto b
t:
	au = d
	goto u
v:
	G = A
	goto w
x:
	I = H
	goto y
A:
	e = ay - az
	goto c
B:
	aC = e
	goto C
D:
	N = G
	goto E
F:
	P = O
	goto G
I:
	f = aG - aH
	goto d
J:
	aK = f
	goto K
L:
	T = N
	goto M
N:
	V = U
	goto O
Q:
	g = aO - aP
	goto e
R:
	aS = g
	goto S
T:
	h = T
	goto U
V:
	aa = Z
	goto W
Y:
	ae = aU - aV
	goto f
Z:
	Fn8571(m, 4, aZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(bl)
	goto ap
ac:
	a3 = p
	goto ad
ae:
	a4 = p
	goto af
ag:
	a6 = r
	goto ah
ai:
	a7 = r
	goto aj
al:
	bc = t
	goto am
an:
	bd = t
	goto ao
}
func Fn12169(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, ah, L, ai, N, k, x, y, O, z, h, aj, t, o, ak, P int32
	var A, al, Q, am, B, u, R, c, an, l, p, C, ao, g, ap, v int32
	var q, aq, S, D, ar, T, as, n, U, E, i, e, at, V, W, F int32
	var X, G, d, H, r, au, Y, I, av, Z, aw, j, b, aa, ab, ax int32
	var ay, ac, ad, ae, f, az, w, s, aA, af, J, aB, ag, aC int32
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(K)+100)))
	if ah != 0 {
		goto p
	}
	L = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+80))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N == k {
		B = L
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = Fn11568(m, l0)
	a = m.M
	if 128 <= uint32(y) {
		goto q
	}
	z = 1
k:
	h = z + N
	if h == 0 {
		goto e
	}
	if uint32(h) < uint32(k) {
		goto r
	}
	if h == k {
		goto e
	}
s:
	Fn8634(m, x, k, h, k, 19779908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	R = *(*int32)(unsafe.Add(a, uint32(K)+80))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R == c {
		goto l
	}
	an = m.G0
	l = an - 16
	m.G0 = l
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(ao)+80))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	if g == 0 {
		goto f
	}
	if uint32(g) < uint32(p) {
		goto t
	}
	if g == p {
		goto f
	}
u:
	Fn8634(m, C, p, g, p, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return u
d:
	u = B
	goto c
q:
	if !(2048 <= uint32(y)) {
		z = 2
		goto k
	}
	if uint32(y) < 65536 {
		goto v
	}
	O = 4
w:
	z = O
	goto k
v:
	O = 3
	goto w
e:
	if h == k {
		B = L
		goto d
	}
	t = x + h
	o = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if o <= -1 {
		goto x
	}
	u = o & 255
	goto c
r:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(x+h))))
	if aj < -64 {
		goto s
	}
	goto e
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	P = ak & 63
	A = o & 31
	if !(4294967263 < uint32(o)) {
		u = A<<6 | P
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	Q = P<<6 | al&63
	if !(4294967280 <= uint32(o)) {
		u = Q | A<<12
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	B = Q<<6 | am&63 | A<<18&1835008
	goto d
l:
	return -1
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = E + R
	if e == 0 {
		goto h
	}
	if uint32(e) < uint32(c) {
		goto y
	}
	if e == c {
		goto h
	}
z:
	Fn11158(m, i, c, e, c, 19779476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if 2048 <= uint32(n) {
		goto B
	}
	E = 2
	goto g
C:
	if 128 <= uint32(n) {
		goto A
	}
	E = 1
	goto g
f:
	if g == p {
		goto D
	}
	v = C + g
	q = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if q <= -1 {
		goto E
	}
	n = q & 255
i:
	m.G0 = l + 16
	goto C
t:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(C+g))))
	if ap < -64 {
		goto u
	}
	goto f
F:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	n = T<<6 | as&63 | D<<18&1835008
	goto i
D:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(l+4)
	Fn8594(m, 16778016, l+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	S = aq & 63
	D = q & 31
	if !(4294967263 < uint32(q)) {
		n = D<<6 | S
		goto i
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	T = S<<6 | ar&63
	if 4294967280 <= uint32(q) {
		goto F
	}
	n = T | D<<12
	goto i
B:
	if uint32(n) < 65536 {
		goto G
	}
	U = 4
H:
	E = U
	goto g
G:
	U = 3
	goto H
h:
	V = i + c
	W = 0
	F = i + e
	X = W
	G = W
I:
	if F == V {
		f = e
		goto m
	}
	d = F
	H = X
J:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if r <= -1 {
		goto K
	}
	j = d + 1
	b = r & 255
j:
	aa = H - d + j
	if uint32(b+-9) < 5 {
		goto a
	}
	if b == 32 {
		goto a
	}
	if uint32(b) < 133 {
		goto b
	}
	ab = int32(uint32(b) >> 8)
	switch ab + -22 {
	case 0:
		goto L
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25:
		goto b
	case 10:
		goto M
	case 26:
		goto N
	default:
	}
	if ab != 0 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b&255)+uint32(_consts[166]))))
	if ay&1 != 0 {
		goto a
	}
b:
	ac = 35
	ad = 1
	if G&ad != 0 {
		goto O
	}
	ae = ac
P:
	if b == ae {
		F = j
		X = aa
		G = base.B2i32(b == ac) & (G ^ ad)
		goto I
	}
	f = H + e
m:
	if f == 0 {
		goto n
	}
	if uint32(f) < uint32(c) {
		goto Q
	}
	if f != c {
		goto o
	}
n:
	if f == c {
		goto l
	}
	w = i + f
	s = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	if s <= -1 {
		goto R
	}
	return s & 255
y:
	at = int32(*(*int8)(unsafe.Add(a, uint32(i+e))))
	if at < -64 {
		goto z
	}
	goto h
S:
	f = e
	goto m
K:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Y = au & 63
	I = r & 31
	if !(4294967263 < uint32(r)) {
		j = d + 2
		b = I<<6 | Y
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Z = Y<<6 | av&63
	if !(4294967280 <= uint32(r)) {
		j = d + 3
		b = Z | I<<12
		goto j
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	j = d + 4
	b = Z<<6 | aw&63 | I<<18&1835008
	goto j
a:
	if j != V {
		d = j
		H = aa
		goto J
	}
	goto S
M:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b&255)+uint32(_consts[166]))))
	if ax&2 != 0 {
		goto a
	}
	goto b
N:
	if b == 12288 {
		goto a
	}
	goto b
L:
	if b == 5760 {
		goto a
	}
	goto b
O:
	ae = 10
	goto P
o:
	Fn11158(m, i, c, f, c, 19779492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	az = int32(*(*int8)(unsafe.Add(a, uint32(i+f))))
	if -65 < az {
		goto n
	}
	goto o
R:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	af = aA & 63
	J = s & 31
	if !(4294967263 < uint32(s)) {
		return J<<6 | af
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	ag = af<<6 | aB&63
	if !(4294967280 <= uint32(s)) {
		return ag | J<<12
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+3)))
	return ag<<6 | aC&63 | J<<18&1835008
}
func Fn12277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, l, P, B, q, Q, C, R, d, c, D, g, r, S, T int32
	var U, E, V, W, k, h, p, X, F, i, G, s, H, Y, Z, e int32
	var aa, I, t, u, f, v, ab, w, J, ac, j, x, K, L, ad, N int32
	var O, y, z, ae, af, ag, ah, ai, A, aj, n int32
	if l2 != l3 {
		goto k
	}
	n = l2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return
d:
	Fn11158(m, b, r, 0, g, 20105564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = l2
l:
	b = o
m:
	l = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if l <= -1 {
		goto n
	}
	d = b + 1
	c = l & 255
b:
	if 13 < uint32(c) {
		goto o
	}
	if int32(1)<<(uint(c)%32)&9728 != 0 {
		goto p
	}
o:
	if 128 <= uint32(c) {
		goto q
	}
	g = 1
e:
	r = l3 - b
	if uint32(g) < uint32(r) {
		goto r
	}
	if g == r {
		goto f
	}
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if E == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	W = *(*int32)(unsafe.Add(a, uint32(V+20)))
	Fn12284(m, E, W, c, d, l3)
	a = m.M
s:
	k = b
	h = g
t:
	if h == 0 {
		goto u
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.I32_extend8_s(p) <= -1 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&28)+uint32(_consts[167])))
	if int32(uint32(X)>>(uint(p)%32))&1 != 0 {
		goto g
	}
	F = 1
	i = F
v:
	if h != i {
		goto w
	}
	t = 0
	u = k
	f = h
	v = F
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) <= uint32(ab-w) {
		A = w
		goto i
	}
	J = 1
	ac = m.G0
	j = ac - 16
	m.G0 = j
	x = f + w
	if uint32(f) <= uint32(x) {
		goto x
	}
	K = 0
	Fn8633(m, K, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if U == 0 {
		n = o
		goto a
	}
	goto c
z:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if T != 0 {
		goto c
	}
	n = o
	goto a
n:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	B = P & 63
	q = l & 31
	if !(4294967263 < uint32(l)) {
		d = b + 2
		c = q<<6 | B
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	C = B<<6 | Q&63
	if !(4294967280 <= uint32(l)) {
		d = b + 3
		c = C | q<<12
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	d = b + 4
	c = C<<6 | R&63 | q<<18&1835008
	goto b
p:
	if d != l3 {
		b = d
		goto m
	}
	n = d
	goto a
q:
	if !(2048 <= uint32(c)) {
		g = 2
		goto e
	}
	if uint32(c) < 65536 {
		goto A
	}
	D = 4
B:
	g = D
	goto e
A:
	D = 3
	goto B
f:
	if c == 35 {
		goto y
	}
	if c == 63 {
		goto z
	}
	goto c
r:
	S = int32(*(*int8)(unsafe.Add(a, uint32(b+g))))
	if S <= -65 {
		goto d
	}
	goto f
g:
	I = 3
	t = h + -1
	u = p*I + 19762264
	f = I
	v = k + 1
	goto h
j:
	if uint32(h) <= uint32(i+-1) {
		goto C
	}
	t = h - i
	u = k
	f = i
	v = G
	goto h
u:
	if d != l3 {
		o = d
		goto l
	}
	n = d
	goto a
w:
	G = k + i
	s = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if s <= -1 {
		goto j
	}
	H = 1
	Y = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>3)&536870908)+uint32(_consts[167])))
	if int32(uint32(Y)>>(uint(s)%32))&H == 0 {
		i = i + H
		goto v
	}
	goto j
C:
	Z = m.G0
	e = Z - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19778828
	aa = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if f == 0 {
		goto D
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, aj+A, u, f)
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A + f
	k = v
	h = t
	goto t
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = ai
	goto i
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = 8
	O = L << 1
	if uint32(x) < uint32(O) {
		goto F
	}
	y = x
G:
	if uint32(y) < uint32(N) {
		goto H
	}
	z = y
I:
	Fn12274(m, j+4, L, ad, z, J, J)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ae != 1 {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn8633(m, af, ag)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	y = O
	goto G
H:
	z = N
	goto I
J:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah
	m.G0 = j + 16
	goto E
}
