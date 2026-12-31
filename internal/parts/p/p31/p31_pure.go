//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p30"
	"unsafe"
)

func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, bn, K, X, bo, bp, bq, br, bs, Y, L, A, s, bt, Z int32
	var d, t, bu, aa, e, ab, bv, ac, bw, bx, B, C, D, ad, ae, af int32
	var ag, by, ah, ai, bz, aj, bA, bB, bC, bD, bE, ak, al, am, bF, an int32
	var bG, bH, bI, bJ, bK, ao, ap, aq, bL, ar, as, bM, bN, bO, bP, at int32
	var bQ, au, av, aw, ax, bR, ay, az, bS, bT, bU, bV, aA, bW, aB, aC int32
	var aD, aE, bX, aF, aG, bY, bZ, b0, b1, aH, b2, aI, aJ, aK, aL, b3 int32
	var aM, b4, b5, b6, b7, b8, aN, b9, N, aO, aP, ca, cb, cc, cd, ce int32
	var cf, O, P, u, cg, aQ, h, aR, ch, ci, cj, ck, cl, cm, Q, R int32
	var cn, co, cp, S, T, v, cq, aS, n, cr, E, F, G, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, cs, ct, cu, p, cv, q, a1, cw, cx, a2, cy int32
	var cz, a3, a4, a5, cA, cB, cC, cD, w, cE, H, I, J, cF, a6, a7 int32
	var x, y, z, cG, cH, cI, cJ, a8, a9, ba, i, j, k, g, f, c int32
	var cK, cL, bb, cM, r, cN, bc, cO, U, bd, cP, cQ, V, cR, be, W int32
	var bf, bg, cS, l, cT int32
	var o, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, bh, dv, bi, bj, bk, bl int64
	bm = m.G0
	b = bm - 784
	m.G0 = b
	bn = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	if K <= -1 {
		goto p
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[0]))) = K + 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[1]))))
	if bo == 0 {
		goto q
	}
	Fn186(m)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	bp = m.G1
	Fn249(m, b+472, bp+499596, l1, l2, l3, b+8, 15)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if cU != 1 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+504))
	br = *(*int32)(unsafe.Add(a, uint32(b)+500))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+496))
	g = bs
	f = br
	c = bq
a:
	if g != 1 {
		goto s
	}
	if f != 0 {
		goto t
	}
	m.Env.PyErr_SetRaisedException(m, c)
	a = m.M
	U = 0
h:
	bd = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0]))) = cP + -1
	m.G0 = b + 784
	return U
u:
	bg = m.G1
	cS = m.G0
	l = cS - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bg + 202213
	cT = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+28)) = uint16(cT)
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bg + 523636
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 12
	Fn2771(m, l+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cQ = m.G0
	V = cQ - 16
	m.G0 = V
	if K != -1 {
		goto v
	}
	cR = m.G2
	be = 8
	W = m.G1
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = base.I64_extend_i32_u(cR+be)<<32 | base.I64_extend_i32_u(W+525684)
	Fn217(m, W+3861, V+be, W+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn318(m, b+472)
	a = m.M
	U = w
	goto h
r:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	A = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == A {
		d = A
		goto i
	}
	bt = m.G15
	if s == bt {
		d = 0
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Z + 1
x:
	d = s
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t == 0 {
		e = A
		goto j
	}
	bu = m.G15
	if t == bu {
		e = A
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 1
y:
	e = t
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ab == 0 {
		goto z
	}
	Fn310(m, b+472, ab)
	a = m.M
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if bv != 0 {
		goto A
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(ac)
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(bw)
	ah = ac
B:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ai == 0 {
		goto C
	}
	Fn310(m, b+472, ai)
	a = m.M
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if bz != 0 {
		goto D
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	*(*uint8)(unsafe.Add(a, uint32(b)+113)) = uint8(aj)
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(bA)
	al = aj
E:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if am == 0 {
		goto F
	}
	Fn310(m, b+472, am)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if bF != 0 {
		goto G
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	*(*uint8)(unsafe.Add(a, uint32(b)+153)) = uint8(an)
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bG)
	ap = an
H:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aq == 0 {
		goto I
	}
	Fn311(m, b+472, aq)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bL != 0 {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	av = ar
	aw = as
K:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ax == 0 {
		goto L
	}
	Fn311(m, b+472, ax)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bR != 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	aC = ay
	aD = az
N:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aE == 0 {
		goto O
	}
	Fn311(m, b+472, aE)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bX != 0 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	aJ = aF
	aK = aG
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aL == 0 {
		goto R
	}
	Fn311(m, b+472, aL)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if b3 != 0 {
		goto S
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+480))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aM
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+476))
	N = b4
	aO = aM
T:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aP == 0 {
		goto U
	}
	Fn310(m, b+472, aP)
	a = m.M
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if ca != 0 {
		goto V
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	O = cb
W:
	*(*uint8)(unsafe.Add(a, uint32(b)+353)) = uint8(O)
	P = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == P {
		h = P
		goto k
	}
	cg = m.G15
	if u == cg {
		h = P
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ + 1
X:
	h = u
k:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		goto Y
	}
	Fn310(m, b+472, aR)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if ch != 0 {
		goto Z
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	Q = ci
aa:
	*(*uint8)(unsafe.Add(a, uint32(b)+393)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto l
	}
	cn = m.G15
	if R == cn {
		goto l
	}
	Fn310(m, b+472, R)
	a = m.M
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+472)))
	if co != 0 {
		goto ab
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+473)))
	S = cp
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+433)) = uint8(S)
	T = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == T {
		n = T
		goto m
	}
	cq = m.G15
	if v == cq {
		n = T
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aS {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS + 1
ad:
	n = v
m:
	Fn312(m, b+736, aw, av, aD, aC, aK, aJ, N, aO)
	a = m.M
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+736)))
	if cr != 1 {
		goto ae
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+768))
	F = *(*int32)(unsafe.Add(a, uint32(b)+764))
	G = *(*int32)(unsafe.Add(a, uint32(b)+760))
	if n == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	if h == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if d == 0 {
		g = G
		f = F
		c = E
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		g = G
		f = F
		c = E
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		g = G
		f = F
		c = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = G
	f = F
	c = E
	goto a
z:
	by = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(by)
	ah = 1
	goto B
A:
	cV = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cY
	bx = m.G1
	Fn265(m, b+80, bx+52495, 8, b+736)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if e == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if d == 0 {
		g = D
		f = C
		c = B
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		g = D
		f = C
		c = B
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		g = D
		f = C
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = D
	f = C
	c = B
	goto a
b:
	Fn319(m, e)
	a = m.M
	Fn319(m, d)
	a = m.M
	g = i
	f = j
	c = k
	goto a
C:
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(ak)
	al = ak
	goto E
D:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c2
	bB = m.G1
	Fn265(m, b+120, bB+52532, 12, b+736)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	i = bC
	j = bD
	k = bE
	goto b
F:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(ao)
	ap = ao
	goto H
G:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c6
	bH = m.G1
	Fn265(m, b+160, bH+52567, 10, b+736)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	i = bI
	j = bJ
	k = bK
	goto b
I:
	at = 7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	bQ = m.G1
	au = bQ + 43025
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = au
	av = at
	aw = au
	goto K
J:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = da
	bM = m.G1
	Fn265(m, b+200, bM+53989, 14, b+736)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+220))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	i = bN
	j = bO
	k = bP
	goto b
L:
	aA = 7
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	bW = m.G1
	aB = bW + 43025
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aB
	aC = aA
	aD = aB
	goto N
M:
	db = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = de
	bS = m.G1
	Fn265(m, b+240, bS+54003, 13, b+736)
	a = m.M
	bT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+264))
	i = bT
	j = bU
	k = bV
	goto b
O:
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	b2 = m.G1
	aI = b2 + 208763
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aI
	aJ = aH
	aK = aI
	goto Q
P:
	df = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = di
	bY = m.G1
	Fn265(m, b+280, bY+54016, 10, b+736)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+304))
	i = bZ
	j = b0
	k = b1
	goto b
R:
	aN = 9
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = aN
	b9 = m.G1
	N = b9 + 43032
	aO = aN
	goto T
S:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dm
	b5 = m.G1
	Fn265(m, b+320, b5+54026, 12, b+736)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+340))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	i = b6
	j = b7
	k = b8
	goto b
U:
	O = 0
	goto W
V:
	dn = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dq
	cc = m.G1
	Fn265(m, b+360, cc+54038, 17, b+736)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(b)+376))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+380))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+384))
	i = cd
	j = ce
	k = cf
	goto b
n:
	Fn319(m, h)
	a = m.M
	i = a8
	j = a9
	k = ba
	goto b
Y:
	Q = 0
	goto aa
Z:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = du
	cj = m.G1
	Fn265(m, b+400, cj+52593, 16, b+736)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(b)+416))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+420))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+424))
	a8 = ck
	a9 = cl
	ba = cm
	goto n
ab:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+766)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+758)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+750)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+742)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bl
	cG = m.G1
	Fn265(m, b+440, cG+52609, 25, b+472)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+456))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+460))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+464))
	a8 = cH
	a9 = cI
	ba = cJ
	goto n
l:
	S = 2
	goto ac
ae:
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(b)+737))
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2])))
	if cu == 2 {
		goto af
	}
	Fn313(m, b+783)
	a = m.M
af:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+688)) = uint8(p)
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ct
	*(*uint8)(unsafe.Add(a, uint32(b)+672)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+671)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(b)+670)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(b)+669)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(b)+668)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(b)+667)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+666)) = uint8(al)
	*(*uint16)(unsafe.Add(a, uint32(b)+664)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+628)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(b)+608)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bh
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = cv + 604248
	q = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a1 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = q
	cw = m.G1
	cx = Fn314(m, cw+604248, b+68, b+776)
	a = m.M
	a2 = cx & 255
	if a2 != 39 {
		a3 = a2
		goto ah
	}
	cy = m.G1
	cz = Fn315(m, cy+604248, b+68)
	a = m.M
	a3 = cz & 255
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	Fn316(m, b+696, a3, b+68, b+472)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if cA != 1 {
		goto ai
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+728))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+724))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+720))
	x = cD
	y = cC
	z = cB
c:
	Fn318(m, b+472)
	a = m.M
	g = x
	f = y
	c = z
	goto a
ai:
	w = *(*int32)(unsafe.Add(a, uint32(b)+700))
	Fn317(m, b+696, b+616)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if dv != 1 {
		goto w
	}
	cE = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(b)+728))
	I = *(*int32)(unsafe.Add(a, uint32(b)+724))
	J = *(*int32)(unsafe.Add(a, uint32(b)+720))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[0])))
	if !(0 < cF) {
		Fn224(m, w)
		a = m.M
		x = J
		y = I
		z = H
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		x = J
		y = I
		z = H
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		x = J
		y = I
		z = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = J
	y = I
	z = H
	goto c
s:
	bb = m.G1
	cM = m.G0
	r = cM - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(r))) = bb + 205095
	cN = m.G2
	bc = 8
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(cN+bc)<<32 | base.I64_extend_i32_u(r)
	cO = m.G1
	Fn217(m, cO+3861, r+bc, bb+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Fn190(m, f, cK, cL)
	a = m.M
	U = 0
	goto h
v:
	bf = m.G1
	Fn217(m, bf+205296, 125, bf+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a6, b, a7, O, aa, a8, a9, ba, A, bb, g, ab, bc, bd, be, B int32
	var ac, ad, bf, j, bg, ae, af, C, ag, ah, D, bh, k, bi, ai, h int32
	var bj, p, l, bk, E, bl, bm, q, bn, bo, bp, bq, r, aj, br, bs int32
	var bt, bu, s, bv, bw, bx, by, bz, f, bA, P, bB, ak, Q, bC, bD int32
	var bE, bF, al, bG, bH, bI, bJ, bK, t, bL, bM, bN, bO, am, an, u int32
	var ao, bP, F, bQ, ap, bR, bS, bT, aq, G, ar, bU, as, d, bV, at int32
	var bW, H, au, av, aw, ax, bX, R, S, ay, az, T, bY, bZ, b0, aA int32
	var b1, b2, b3, c, n, b4, aB, I, b5, b6, v, b7, b8, b9, ca, w int32
	var cb, cc, cd, ce, x, cf, cg, ch, ci, cj, i, ck, U, cl, aC, V int32
	var cm, cn, co, cp, aD, cq, cr, cs, ct, cu, y, cv, cw, cx, cy, aE int32
	var aF, z, aG, cz, J, aH, cA, cB, cC, cD, aI, K, aJ, cE, aK, e int32
	var cF, aL, L, cG, W, aM, aN, aO, aP, cH, X, Y, aQ, aR, N, cI int32
	var o, cJ, cK, aS, cL, cM, cN, aT, aU int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3 int64
	var c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, aV, aW, aX, aY int64
	var dg, dh, di, dj, dk, dl, Z, aZ, a0, a1, dm, dn, do, dp, dq, dr int64
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, a2, a3, a4, a5, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK int64
	a6 = m.G0
	b = a6 - 240
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if a7 != 1 {
		goto B
	}
	h = l1 + 24
d:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	p = 0
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if l == p {
		c = p
		goto b
	}
	bk = m.G15
	if l == bk {
		c = p
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E)+87)))
	if bl&32 != 0 {
		goto C
	}
	bm = m.G14
	q = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < q {
		r = E
		goto g
	}
	bn = m.G14
	*(*int32)(unsafe.Add(a, uint32(bn))) = q + 1
	if q == 1073741823 {
		r = E
		goto g
	}
	bo = m.G14
	*(*int32)(unsafe.Add(a, uint32(bo))) = q
	if q != 0 {
		r = E
		goto g
	}
	bp = m.G14
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	r = bq
g:
	aj = h + 4
	br = m.G22
	if r == br {
		goto p
	}
	bs = m.G22
	bt = m.Env.PyType_IsSubtype(m, r, bs)
	a = m.M
	if bt != 0 {
		goto p
	}
	bu = m.G22
	s = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741824 <= s {
		goto h
	}
	bv = m.G22
	*(*int32)(unsafe.Add(a, uint32(bv))) = s + 1
	if s == 1073741823 {
		goto h
	}
	bw = m.G22
	*(*int32)(unsafe.Add(a, uint32(bw))) = s
	if s != 0 {
		goto h
	}
	bx = m.G22
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
h:
	Fn464(m, b+80, aj, l2)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if by == 0 {
		goto D
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 240
	return
e:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
B:
	O = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa == O {
		g = O
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn462(m, b+80, aa, a8, a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba&1 == 0 {
		goto E
	}
	A = b + 88
	cO = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cR
	goto e
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ab == 0 {
		j = O
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn462(m, b+152, ab, bc, bd)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if be&1 == 0 {
		goto F
	}
	B = b + 160
	cS = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cV
	if g == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
E:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = bb
	goto q
r:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bg != 1 {
		goto G
	}
	if g == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	C = l1 + 24
	if j == 0 {
		h = C
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		h = C
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		h = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = C
	goto d
F:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	j = bf
	goto r
G:
	D = l1 + 20
	bh = m.G0
	k = bh - 16
	m.G0 = k
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if bi != 1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l1 + 24
	ai = m.G1
	Fn1243(m, k+4)
	a = m.M
	Fn217(m, ai+38904, 29, ai+492752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	h = l1 + 24
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D))) = 1
	m.G0 = k + 16
	goto I
b:
	if bj == 0 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	b4 = m.G15
	if n != b4 {
		goto K
	}
J:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 1
	if c != 0 {
		goto L
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	goto a
j:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if R == 0 {
		goto M
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+110))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+102))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+94))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+86))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
N:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bX = m.G1
	Fn167(m, bX+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	switch bW {
	case 0:
		c = p
		goto b
	default:
	case 2:
		goto P
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	goto a
p:
	u = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l2))
	a = m.M
	if u == 0 {
		goto O
	}
	ao = 1
	bP = m.Env.PySet_Contains(m, l, u)
	a = m.M
	switch bP {
	case 0:
		goto Q
	case 1:
		R = 0
		S = ao
		goto j
	default:
	}
	F = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if F == 0 {
		goto R
	}
	bQ = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[3])))
	if bR == 2 {
		goto S
	}
	Fn187(m, b+239)
	a = m.M
S:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4])))
	if ap != bT {
		goto T
	}
	Fn193(m, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn465(m, b+152, l, l2)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bz == 1 {
		c0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c0
		c1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c1
		c2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c2
		c3 = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c3
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if f == 0 {
		c = p
		goto b
	}
	bA = m.G28
	P = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < P {
		Q = P
		goto U
	}
	bB = m.G28
	ak = P + 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ak
	Q = ak
U:
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[0])))
	if 0 < bD {
		goto V
	}
	bE = m.G28
	Fn224(m, bE)
	a = m.M
k:
	bH = m.G28
	if f == bH {
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = m.G18
	if bI == bJ {
		goto W
	}
	bK = m.G18
	t = *(*int32)(unsafe.Add(a, uint32(bK)))
	if t <= 1073741823 {
		goto X
	}
	c = f
	goto b
V:
	if 1073741823 < Q {
		goto k
	}
	bF = m.G28
	al = Q + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = al
	if al != 0 {
		goto k
	}
	bG = m.G28
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	goto k
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
W:
	bO = m.G19
	if f == bO {
		goto t
	}
	c = f
	goto b
X:
	bL = m.G18
	*(*int32)(unsafe.Add(a, uint32(bL))) = t + 1
	if t == 1073741823 {
		c = f
		goto b
	}
	bM = m.G18
	*(*int32)(unsafe.Add(a, uint32(bM))) = t
	if t != 0 {
		c = f
		goto b
	}
	bN = m.G18
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	c = f
	goto b
u:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+86)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+94)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+110)) = df
	R = 1
	S = at
	goto j
R:
	Fn189(m, b+120)
	a = m.M
	at = ao
	goto u
T:
	G = b + 160
	ar = 0
	bU = m.G0
	as = 48
	d = bU - as
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ar)
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bV)
	Fn3039(m, d+36, d+47)
	a = m.M
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(G))) = c7
	m.G0 = d + as
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = db
	at = ap
	goto u
Q:
	aq = 0
	R = aq
	S = aq
	goto j
P:
	H = m.Env.Malloc(m, int32(8))
	a = m.M
	if H == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 41
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = av
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 42603
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw + 493472
	goto a
M:
	if S&1 != 0 {
		goto v
	}
	T = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = dg
	bY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 239
	if bY != 2 {
		goto Y
	}
	aA = T + 504252
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	b3 = m.Env.PySet_Contains(m, b1, b2)
	a = m.M
	switch b3 {
	case 0:
		goto aa
	case 1:
		goto v
	default:
	}
	Fn286(m, b+152)
	a = m.M
	dh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if dh != 1 {
		goto ab
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dl
ac:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+102)) = Z
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a1
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
Y:
	bZ = m.G1
	b0 = Fn272(m, bZ+504248, b+152)
	a = m.M
	aA = b0
	goto Z
aa:
	c = 0
	goto b
ab:
	Fn189(m, b+120)
	a = m.M
	goto ac
c:
	if c == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ad:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto w
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if X == 0 {
		goto ae
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+182))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+174))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+166))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+158))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a2
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
af:
	cH = m.G1
	Fn167(m, cH+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	goto a
K:
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if b5&32 != 0 {
		goto ag
	}
	b6 = m.G14
	v = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < v {
		w = I
		goto m
	}
	b7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b7))) = v + 1
	if v == 1073741823 {
		w = I
		goto m
	}
	b8 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b8))) = v
	if v != 0 {
		w = I
		goto m
	}
	b9 = m.G14
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(n)+4))
	w = ca
m:
	cb = m.G22
	if w == cb {
		goto x
	}
	cc = m.G22
	cd = m.Env.PyType_IsSubtype(m, w, cc)
	a = m.M
	if cd != 0 {
		goto x
	}
	ce = m.G22
	x = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741824 <= x {
		goto n
	}
	cf = m.G22
	*(*int32)(unsafe.Add(a, uint32(cf))) = x + 1
	if x == 1073741823 {
		goto n
	}
	cg = m.G22
	*(*int32)(unsafe.Add(a, uint32(cg))) = x
	if x != 0 {
		goto n
	}
	ch = m.G22
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
n:
	Fn464(m, b+152, h, l2)
	a = m.M
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ci != 0 {
		dm = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dm
		dn = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dn
		do = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = do
		dp = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dp
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	switch cG {
	case 0:
		goto ah
	default:
	case 2:
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
x:
	z = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l2))
	a = m.M
	if z == 0 {
		goto af
	}
	aG = 1
	cz = m.Env.PySet_Contains(m, n, z)
	a = m.M
	switch cz {
	case 0:
		goto aj
	case 1:
		X = 0
		Y = aG
		goto l
	default:
	}
	J = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if J == 0 {
		goto ak
	}
	aH = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3])))
	if cB == 2 {
		goto al
	}
	Fn187(m, b+239)
	a = m.M
al:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[4])))
	if cA != cD {
		goto am
	}
	Fn193(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn465(m, b+152, n, l2)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cj == 1 {
		dq = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dq
		dr = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dr
		ds = *(*int64)(unsafe.Add(a, uint32(b)+168))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ds
		dt = *(*int64)(unsafe.Add(a, uint32(b)+160))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if i == 0 {
		goto ad
	}
	ck = m.G28
	U = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < U {
		V = U
		goto an
	}
	cl = m.G28
	aC = U + 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = aC
	V = aC
an:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[0])))
	if 0 < cn {
		goto ao
	}
	co = m.G28
	Fn224(m, co)
	a = m.M
o:
	cr = m.G28
	if i == cr {
		goto y
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ct = m.G18
	if cs == ct {
		goto ap
	}
	cu = m.G18
	y = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < y {
		goto f
	}
	cv = m.G18
	*(*int32)(unsafe.Add(a, uint32(cv))) = y + 1
	if y == 1073741823 {
		goto f
	}
	cw = m.G18
	*(*int32)(unsafe.Add(a, uint32(cw))) = y
	if y != 0 {
		goto f
	}
	cx = m.G18
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	goto f
ao:
	if 1073741823 < V {
		goto o
	}
	cp = m.G28
	aD = V + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = aD
	if aD != 0 {
		goto o
	}
	cq = m.G28
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	goto o
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
ap:
	cy = m.G19
	if i != cy {
		goto f
	}
	goto y
z:
	L = b + 200
	dy = *(*int64)(unsafe.Add(a, uint32(L)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+182)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(L)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+174)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+166)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+158)) = dB
	X = 1
	Y = aL
	goto l
ak:
	Fn189(m, b+200)
	a = m.M
	aL = aG
	goto z
am:
	K = b + 200
	aJ = 0
	cE = m.G0
	aK = 48
	e = cE - aK
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aJ)
	cF = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(cF)
	Fn3039(m, e+36, e+47)
	a = m.M
	du = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = dx
	m.G0 = e + aK
	aL = aH
	goto z
aj:
	aI = 0
	X = aI
	Y = aI
	goto l
ah:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(l0))) = aP
	goto c
ai:
	W = Fn289(m, 4, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 41
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 42644
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aM + 493472
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = W
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aO
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
	goto c
ae:
	if Y&1 != 0 {
		goto A
	}
	N = m.G1
	cI = m.G0
	o = cI - 16
	m.G0 = o
	dC = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = dC
	cJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(o))) = o + 15
	if cJ != 2 {
		goto aq
	}
	aS = N + 504268
ar:
	m.G0 = o + 16
	cL = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn466(m, b+152, n, cL)
	a = m.M
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if cM != 1 {
		goto as
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aq:
	cK = Fn272(m, N+504264, o)
	a = m.M
	aS = cK
	goto ar
as:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if cN != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bp, b, bq, k, y, br, bs, bt, bu, bv, z, W, bw, X, f, bx int32
	var A, j, B, by, bz, t, bA, bB, bC, bD, u, bE, bF, bG, bH, v int32
	var bI, bJ, bK, C, Y, Z, aa, ab, L, bL, D, o, ac, bM, N, bN int32
	var bO, d, ad, c, ae, af, ag, bP, e, O, bQ, ah, P, bR, bS, bT int32
	var E, bU, bV, bW, bX, bY, F, ai, bZ, aj, g, b0, Q, ak, al, b1 int32
	var am, b2, b3, b4, b5, b6, w, b7, b8, b9, ca, an, ao, ap, aq, ar int32
	var as, cb, at, cc, p, cd, ce, au, av, aw, ax, ay, az, l, cf, R int32
	var cg, aA, S, ch, ci, cj, ck, aB, cl, cm, cn, co, cp, x, cq, cr int32
	var cs, ct, cu, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, G, T, cv int32
	var H, cw, cx, cy, cz, cA, aM, cB, aN, h, cC, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, U, a4, a5, cD, a6 int32
	var cE, a7, cF, q, cG, a8, I, s, cH, V, cI, n, a9, ba, cJ, r int32
	var cK, J, cL, cM, cN, cO, cP, K, bb, cQ, bc, i, cR, bd, be, bf int32
	var bg, bh, bi, cS, bj, cT, cU, bk, bl, bm, bn int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int64
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, bo, dD, dE, dF int64
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	_ = cv
	bp = m.G0
	b = bp - 240
	m.G0 = b
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyDict_Copy(m, bq)
	a = m.M
	if k != 0 {
		goto J
	}
	y = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if y == 0 {
		goto K
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[3])))
	if bt == 2 {
		goto L
	}
	Fn187(m, b+239)
	a = m.M
L:
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[4])))
	if bs == bv {
		goto M
	}
	z = b + 128
	W = 0
	bw = m.G0
	X = 48
	f = bw - X
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(W)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(W)
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bx)
	Fn3039(m, f+36, f+47)
	a = m.M
	cV = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(z))) = cY
	m.G0 = f + X
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	A = b + 128
	cZ = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c2
e:
	m.G0 = b + 240
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	goto e
b:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a8 + 1
O:
	I = b + 88
	s = Fn361(m, j)
	a = m.M
f:
	Fn297(m, b+160, s)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	switch cH {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dC
	V = m.G1
	cI = m.G0
	n = cI - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 206143
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V + 525444
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 200
	a9 = m.G2
	bo = 32
	ba = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(a9+28)<<(uint(bo)%64) | base.I64_extend_i32_u(n+ba)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(a9+ba)<<(uint(bo)%64) | base.I64_extend_i32_u(n)
	cJ = m.G1
	Fn217(m, cJ+3518, n+16, V+526388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn193(m, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if by&32 != 0 {
		goto R
	}
	bz = m.G14
	t = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < t {
		u = B
		goto j
	}
	bA = m.G14
	*(*int32)(unsafe.Add(a, uint32(bA))) = t + 1
	if t == 1073741823 {
		u = B
		goto j
	}
	bB = m.G14
	*(*int32)(unsafe.Add(a, uint32(bB))) = t
	if t != 0 {
		u = B
		goto j
	}
	bC = m.G14
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = bD
j:
	bE = m.G22
	if u == bE {
		goto q
	}
	bF = m.G22
	bG = m.Env.PyType_IsSubtype(m, u, bF)
	a = m.M
	if bG != 0 {
		goto q
	}
	bH = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= v {
		goto k
	}
	bI = m.G22
	*(*int32)(unsafe.Add(a, uint32(bI))) = v + 1
	if v == 1073741823 {
		goto k
	}
	bJ = m.G22
	*(*int32)(unsafe.Add(a, uint32(bJ))) = v
	if v != 0 {
		goto k
	}
	bK = m.G22
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
k:
	C = m.Env.Malloc(m, int32(8))
	a = m.M
	if C == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 116
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 54721
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aa + 493472
	goto b
K:
	Fn189(m, b+128)
	a = m.M
	goto N
S:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
T:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	bL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if L != bL {
		goto r
	}
	D = b + 16
	o = b + 168
	ac = j
U:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bM == -1 {
		goto V
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	bN = m.Env.PyDict_Next(m, ac, b+204, b+4, b+160)
	a = m.M
	if bN == N {
		goto W
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bO + -1
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
X:
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = af
	ag = m.Env.PyDict_GetItemRef(m, k, d, b+160)
	a = m.M
	if ag < af {
		goto Z
	}
	if ag == 0 {
		goto aa
	}
	bP = m.G28
	e = *(*int32)(unsafe.Add(a, uint32(b)+160))
	O = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < O {
		P = O
		goto ab
	}
	bQ = m.G28
	ah = O + 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ah
	P = ah
ab:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[0])))
	if 0 < bS {
		goto ac
	}
	bT = m.G28
	Fn224(m, bT)
	a = m.M
l:
	b3 = m.G28
	if e == b3 {
		goto s
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G18
	if b4 == b5 {
		goto ad
	}
	b6 = m.G18
	w = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < w {
		goto g
	}
	b7 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b7))) = w + 1
	if w == 1073741823 {
		goto g
	}
	b8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b8))) = w
	if w != 0 {
		goto g
	}
	b9 = m.G18
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
g:
	Fn815(m, b+160, e)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ce == 0 {
		goto ae
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = di
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto b
r:
	a7 = m.G1
	cF = m.G0
	q = cF - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a7 + 50068
	cG = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+28)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = a7 + 495428
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 12
	Fn2771(m, q+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	goto r
a:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+208))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cE = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if cD == cE {
		ac = a6
		goto U
	}
	goto af
u:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
ag:
	Fn193(m, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	l = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	cf = m.G28
	R = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < R {
		S = R
		goto ah
	}
	cg = m.G28
	aA = R + 1
	*(*int32)(unsafe.Add(a, uint32(cg))) = aA
	S = aA
ah:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[0])))
	if 0 < ci {
		goto ai
	}
	cj = m.G28
	Fn224(m, cj)
	a = m.M
n:
	cm = m.G28
	if c == cm {
		goto v
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G18
	if cn == co {
		goto aj
	}
	cp = m.G18
	x = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < x {
		goto h
	}
	cq = m.G18
	*(*int32)(unsafe.Add(a, uint32(cq))) = x + 1
	if x == 1073741823 {
		goto h
	}
	cr = m.G18
	*(*int32)(unsafe.Add(a, uint32(cr))) = x
	if x != 0 {
		goto h
	}
	cs = m.G18
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
h:
	Fn816(m, b+160, b+4, b)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cu == 0 {
		goto ak
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
al:
	Fn193(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	at = m.G1
	cc = m.G0
	p = cc - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = at + 50028
	cd = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+28)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = at + 495412
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 12
	Fn2771(m, p+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	Fn544(m, b+160, k, d, c)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cb == 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
ac:
	if 1073741823 < P {
		goto l
	}
	b1 = m.G28
	am = P + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = am
	if am != 0 {
		goto l
	}
	b2 = m.G28
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c7 = *(*int64)(unsafe.Add(a, uint32(D)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = da
	goto m
am:
	Fn189(m, b+16)
	a = m.M
	goto y
W:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
Z:
	E = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if E == 0 {
		goto am
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[3])))
	if bW == 2 {
		goto an
	}
	Fn187(m, b+239)
	a = m.M
an:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4])))
	if bV == bY {
		goto al
	}
	F = b + 16
	ai = 0
	bZ = m.G0
	aj = 48
	g = bZ - aj
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(ai)
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(b0)
	Fn3039(m, g+36, g+47)
	a = m.M
	c3 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(F))) = c6
	m.G0 = g + aj
	goto y
s:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto A
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto a
	}
	goto u
ad:
	ca = m.G19
	if e != ca {
		goto g
	}
	goto s
ai:
	if 1073741823 < S {
		goto n
	}
	ck = m.G28
	aB = S + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = aB
	if aB != 0 {
		goto n
	}
	cl = m.G28
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	goto n
ao:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
ak:
	G = *(*int32)(unsafe.Add(a, uint32(b)+164))
	T = m.Env.PyDict_SetItem(m, k, d, G)
	a = m.M
	cv = base.B2i32(-1 < T)
	if -1 < T {
		goto D
	}
	H = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if H == 0 {
		goto ap
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[3])))
	if cy == 2 {
		goto aq
	}
	Fn187(m, b+239)
	a = m.M
aq:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[4])))
	if cx == cA {
		goto ag
	}
	aM = 0
	cB = m.G0
	aN = 48
	h = cB - aN
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aM)
	cC = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cC)
	Fn3039(m, h+36, h+47)
	a = m.M
	dn = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(o))) = dq
	m.G0 = h + aN
	dr = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = du
D:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if -1 < T {
		goto ao
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto o
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto G
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto H
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto I
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL == 0 {
		goto u
	}
	goto a
aj:
	ct = m.G19
	if c == ct {
		goto v
	}
	goto h
ap:
	Fn189(m, b+48)
	a = m.M
	goto D
ar:
	Fn193(m, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
as:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto i
at:
	cS = m.G28
	bj = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741824 <= bj {
		goto au
	}
	cT = m.G28
	*(*int32)(unsafe.Add(a, uint32(cT))) = bj + 1
au:
	cU = m.G28
	Fn544(m, b+160, k, r, cU)
	a = m.M
	dL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	if dL != 1 {
		goto f
	}
	goto as
av:
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bh {
		goto f
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bi
	if bi != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	dH = *(*int64)(unsafe.Add(a, uint32(I)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(I)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto i
aw:
	Fn189(m, b+88)
	a = m.M
	goto p
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
P:
	r = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cK = m.Env.PyDict_Contains(m, k, r)
	a = m.M
	switch cK {
	case 0:
		goto at
	case 1:
		goto av
	default:
	}
	J = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if J == 0 {
		goto aw
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[3])))
	if cN == 2 {
		goto ax
	}
	Fn187(m, b+239)
	a = m.M
ax:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[4])))
	if cM == cP {
		goto ar
	}
	K = b + 88
	bb = 0
	cQ = m.G0
	bc = 48
	i = cQ - bc
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(bb)
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(cR)
	Fn3039(m, i+36, i+47)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(K))) = dG
	m.G0 = i + bc
	goto p
	goto p
}
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aJ, b, v, aK, aL, aM, J, p, aN, aO, aP, w, aQ, aR, aS, K int32
	var aT, x, c, aU, aV, aW, L, aX, f, aY, N, aZ, e, y, a0, a1 int32
	var a2, O, a3, d, P, a4, l, Q, q, z, A, R, S, T, U, B int32
	var V, n, W, a5, r, X, Y, a6, g, C, Z, D, aa, a7, ab, E int32
	var F, a8, a9, ba, bb, bc, G, ac, H, ad, ae, bd, be, i, j, o int32
	var bf, bg, I, af, bh, s, bi, ag, ah, ai, aj, ak, al, am, an, ao int32
	var t, bj, k, bk, bl, ap, bm, bn, aq, ar, h, bo, as, at, au, av int32
	var aw, ax, ay, az, u, aA, aB, bp, bq, br, bs, aC, aD, aE, aF, aG int32
	var aH, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int64
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aI, cb, cc int64
	aJ = m.G0
	b = aJ - 272
	m.G0 = b
	v = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bu
	aK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 271
	if aK != 2 {
		goto n
	}
	J = v + 511196
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn960(m, b+16, p, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aO != 1 {
		goto p
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = b + 272
	return
n:
	aL = m.G1
	aM = Fn272(m, aL+511192, b+152)
	a = m.M
	J = aM
	goto o
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	w = m.G1
	bz = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bz
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 271
	if aQ != 2 {
		goto q
	}
	K = w + 511260
r:
	Fn967(m, b+16, p, K)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aT != 1 {
		goto s
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
q:
	aR = m.G1
	aS = Fn272(m, aR+511256, b+152)
	a = m.M
	K = aS
	goto r
t:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = ca
	bp = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bq
	aI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aI
	cb = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	br = 28
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(br)
	bs = Fn1052(m, b+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn319(m, bt)
	a = m.M
	goto b
s:
	x = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bE = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bE
	aU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 271
	if aU != 2 {
		goto u
	}
	L = x + 511212
v:
	Fn1047(m, b+16, p, L)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aX != 1 {
		goto w
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
u:
	aV = m.G1
	aW = Fn272(m, aV+511208, b+152)
	a = m.M
	L = aW
	goto v
w:
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aY != 0 {
		goto x
	}
	N = 0
y:
	Fn848(m, b+16, b+8, N, l2)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aZ != 1 {
		goto z
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
x:
	N = b + 4
	goto y
z:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	y = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = bN
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 271
	if a0 != 2 {
		goto A
	}
	O = y + 511228
B:
	Fn1090(m, b+16, p, O)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a3 != 1 {
		goto C
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
f:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = al + -1
	if al != 1 {
		goto a
	}
	Fn486(m, b+12)
	a = m.M
	goto a
A:
	a1 = m.G1
	a2 = Fn272(m, a1+511224, b+152)
	a = m.M
	O = a2
	goto B
D:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = o
	t = m.G1
	bj = m.G0
	k = bj - 16
	m.G0 = k
	b1 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = b1
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(k))) = k + 15
	if bk != 2 {
		goto F
	}
	ap = t + 511244
G:
	m.G0 = k + 16
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn385(m, b+152, c, bm)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bn != 1 {
		goto H
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b5
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq
	Fn934(m, b+256)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + -1
	if ar != aq {
		goto I
	}
	Fn486(m, b+148)
	a = m.M
I:
	Fn398(m, b+144)
	a = m.M
	goto a
C:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b + 16
	Q = Fn1109(m, b+120)
	a = m.M
	if Q == l {
		goto K
	}
	q = m.Env.Malloc(m, int32(16))
	a = m.M
	if q != 0 {
		goto L
	}
	Fn194(m, 4, 16)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bU != 1 {
		goto D
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i == 0 {
		goto M
	}
	I = j
	af = i
N:
	bh = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[0])))
	if 0 < bi {
		goto O
	}
	Fn224(m, s)
	a = m.M
g:
	ai = af + -1
	if ai != 0 {
		I = I + 4
		af = ai
		goto N
	}
M:
	if o == 0 {
		goto P
	}
	m.Env.Free(m, j)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	bY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	T = 1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = q
	U = 4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = U
	bS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bT
	B = U
	V = q
	n = T
Q:
	W = Fn1109(m, b+152)
	a = m.M
	if W == 0 {
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if n != a5 {
		G = V
		goto l
	}
	r = b + 256
	X = 1
	Y = 4
	a6 = m.G0
	g = a6 - 16
	m.G0 = g
	C = X + n
	if uint32(X) <= uint32(C) {
		goto S
	}
	Z = 0
	Fn257(m, Z, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	z = 4
	A = *(*int32)(unsafe.Add(a, uint32(b)+120))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(R <= 1073741823) {
		i = l
		j = z
		o = 0
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	if S != 0 {
		i = l
		j = z
		o = 0
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = l
	j = z
	o = 0
	goto c
R:
	H = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+256))
	be = *(*int32)(unsafe.Add(a, uint32(b)+260))
	i = n
	j = be
	o = bd
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(G+B))) = W
	ac = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ac
	B = B + 4
	V = G
	n = ac
	goto Q
T:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	G = bc
	goto l
S:
	D = 4
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = aa << 1
	if uint32(C) < uint32(ab) {
		goto U
	}
	E = C
V:
	if uint32(E) < uint32(D) {
		goto W
	}
	F = E
X:
	Fn259(m, g+D, aa, a7, F, Y, Y)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a8 != 1 {
		goto Y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, a9, ba)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	E = ab
	goto V
W:
	F = D
	goto X
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bb
	m.G0 = g + 16
	goto T
O:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto g
F:
	bl = Fn272(m, t+511240, k)
	a = m.M
	ap = bl
	goto G
H:
	h = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn431(m, b+216, h)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if bo != 1 {
		goto t
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	Fn934(m, b+256)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = at + -1
	if at != as {
		goto Z
	}
	Fn486(m, b+148)
	a = m.M
Z:
	Fn398(m, b+144)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn1098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aU, b, r, aV, aW, aX, O, aY, aZ, e, a0, a1, s, a2, a3, a4 int32
	var a5, P, a6, a7, a8, a9, ba, t, u, Q, R, v, w, S, x, y int32
	var bb, d, z, T, U, bc, bd, be, V, bf, bg, A, n, bh, W, X int32
	var bi, B, bj, bk, bl, Y, bm, C, o, p, f, bn, bo, bp, Z, bq int32
	var br, bs, D, bt, bu, bv, aa, bw, bx, by, bz, ab, ac, bA, E, bB int32
	var bC, bD, ad, bE, h, bF, q, F, bG, bH, bI, ae, bJ, bK, G, bL int32
	var bM, bN, af, bO, ag, ah, g, j, ai, aj, ak, k, al, bP, bQ, am int32
	var an, ao, bR, ap, aq, ar, as, at, bS, bT, au, av, aw, ax, ay, az int32
	var bU, H, aA, bV, I, l, aB, aC, aD, aE, aF, i, bW, bX, bY, bZ int32
	var J, K, aG, aH, aI, L, aJ, b0, aK, aL, N, b1, c, aM, b2, aN int32
	var aO, aP, b3, aQ, aR, b4, b5, aS, aT int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int64
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc int64
	aU = m.G0
	b = aU - 464
	m.G0 = b
	r = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b6
	aV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 463
	if aV != 2 {
		goto m
	}
	O = r + 507828
n:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn1090(m, b+416, aY, O)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if aZ != 1 {
		goto o
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = b + 464
	return
m:
	aW = m.G1
	aX = Fn272(m, aW+507824, b+372)
	a = m.M
	O = aX
	goto n
o:
	e = *(*int32)(unsafe.Add(a, uint32(b)+420))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn1125(m, b+64, a0)
	a = m.M
	Fn1108(m, b+128, l1, l2, 2)
	a = m.M
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if a1 != 1 {
		goto p
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
d:
	Fn491(m, b+112)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b4 == 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	m.Env.Free(m, b5)
	a = m.M
q:
	Fn492(m, b+64)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto c
	}
r:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
s:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	s = m.G1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+129)))
	cf = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = cf
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if a3 != 2 {
		goto t
	}
	P = s + 507940
u:
	if l2 != 0 {
		goto v
	}
	a6 = 512
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(a6)
	t = 2
w:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		R = u
		goto x
	}
	Q = u + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	R = Q
x:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		H = R
		goto g
	}
	w = b + 288 | 4
	S = 0
	x = S
	y = S
y:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = *(*int32)(unsafe.Add(a, uint32(bb+x)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		U = z
		goto z
	}
	T = z + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	U = T
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+87)))
	if bd&32 != 0 {
		goto A
	}
	be = m.G14
	V = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < V {
		A = U
		goto B
	}
	bf = m.G14
	*(*int32)(unsafe.Add(a, uint32(bf))) = V + 1
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	A = bg
B:
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
C:
	n = m.Env.Malloc(m, int32(8))
	a = m.M
	if n == 0 {
		goto D
	}
	bh = m.G14
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
	X = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bi + 526372
e:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
t:
	a4 = m.G1
	a5 = Fn272(m, a4+507936, b+416)
	a = m.M
	P = a5
	goto u
g:
	if 1073741823 < H {
		goto i
	}
	aA = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	Fn1126(m, b+328, l1, l2, l3)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bV == 0 {
		goto E
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
F:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	H = bU
	goto g
b:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[0])))
	if 0 < bT {
		goto G
	}
	Fn224(m, f)
	a = m.M
	goto e
D:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn971(m, b+168, a7, a8)
	a = m.M
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+168)))
	if a9 != 0 {
		goto H
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+169)))
	t = ba
	goto w
A:
	B = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cg
	bj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 463
	if bj != 2 {
		goto I
	}
	Y = B + 507844
J:
	Fn1120(m, b+416, d, Y)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if bm != 1 {
		goto K
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ck
	goto e
I:
	bk = m.G1
	bl = Fn272(m, bk+507840, b+372)
	a = m.M
	Y = bl
	goto J
K:
	C = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(b)+428))
	p = *(*int32)(unsafe.Add(a, uint32(b)+424))
	f = *(*int32)(unsafe.Add(a, uint32(b)+420))
	cl = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = cl
	bn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if bn != 2 {
		goto L
	}
	Z = C + 507860
M:
	bq = *(*int32)(unsafe.Add(a, uint32(Z)))
	Fn971(m, b+208, d, bq)
	a = m.M
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+208)))
	if br != 1 {
		goto N
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
L:
	bo = m.G1
	bp = Fn272(m, bo+507856, b+416)
	a = m.M
	Z = bp
	goto M
N:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+209)))
	if bs&1 != 0 {
		goto O
	}
	D = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = cq
	bt = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if bt != 2 {
		goto P
	}
	aa = D + 507876
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(aa)))
	Fn971(m, b+248, d, bw)
	a = m.M
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if bx == 0 {
		goto R
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cu
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
a:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	ar = y + 1
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) < uint32(as) {
		goto S
	}
	at = as
T:
	if uint32(at) <= uint32(ar) {
		goto F
	}
	x = x + 4
	y = ar
	goto y
R:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	if bA&1 != 0 {
		goto U
	}
	E = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cv
	bB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b + 463
	if bB != 2 {
		goto V
	}
	ad = E + 507892
W:
	Fn1047(m, b+416, d, ad)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(b)+416))
	if bE == 0 {
		goto X
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
O:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[0])))
	if 0 < bz {
		goto Y
	}
	Fn224(m, f)
	a = m.M
	goto a
P:
	bu = m.G1
	bv = Fn272(m, bu+507872, b+416)
	a = m.M
	aa = bv
	goto Q
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
U:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = f
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+449)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+448)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = 0
	Fn1129(m, b+64, b+372, b+416)
	a = m.M
	goto a
V:
	bC = m.G1
	bD = Fn272(m, bC+507888, b+372)
	a = m.M
	ad = bD
	goto W
X:
	h = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn848(m, b+24, b+16, l2, l3)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bF != 1 {
		goto aa
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cD
	Fn1132(m, b+32, b+12, b+416)
	a = m.M
	cE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
k:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = f
	bP = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+449)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+448)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = k
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bQ
	cX = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cX
	Fn1129(m, b+64, b+372, b+416)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
ac:
	k = 0
	goto f
aa:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	F = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = cI
	bG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if bG != 2 {
		goto ad
	}
	ae = F + 507908
ae:
	bJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	Fn1127(m, b+288, d, bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bK != 1 {
		goto af
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + -1
	if ai != 1 {
		goto k
	}
	Fn486(m, b+20)
	a = m.M
	goto k
ad:
	bH = m.G1
	bI = Fn272(m, bH+507904, b+416)
	a = m.M
	ae = bI
	goto ae
af:
	G = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = cN
	bL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b + 463
	if bL != 2 {
		goto ah
	}
	af = G + 507924
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ag
	ah = m.Env.PyDict_GetItemRef(m, d, bO, b+372)
	a = m.M
	if ah < ag {
		goto aj
	}
	if ah == 0 {
		goto ac
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+372))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= j {
		k = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
	if j == 1073741823 {
		k = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if j != 0 {
		k = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = g
	goto f
ah:
	bM = m.G1
	bN = Fn272(m, bM+507920, b+416)
	a = m.M
	af = bN
	goto ai
aj:
	Fn286(m, b+416)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if cO != 1 {
		goto ak
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cS
al:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn957(m, w)
	a = m.M
	goto ag
ak:
	Fn189(m, b+384)
	a = m.M
	goto al
S:
	at = v
	goto T
G:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
E:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if l != 0 {
		goto am
	}
	N = 0
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aM = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aM)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = db
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b2
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = N
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	if a2 != 0 {
		goto an
	}
	aO = aM
ao:
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(aO)
	aP = b + 328 | 4
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = b3
	dc = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = dc
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto c
	}
	goto r
am:
	aB = l & 3
	aC = 0
	if uint32(l) < 4 {
		aG = aC
		aH = aC
		goto ap
	}
	aD = 0
	aE = aD
	aF = aD
	i = I + 141
aq:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i+-108))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i+-72))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(i+-36))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	J = aE + bW + bX + bY + bZ
	K = aF + 4
	if l&-4 != K {
		aE = J
		aF = K
		i = i + 144
		goto aq
	}
	if aB == 0 {
		N = J
		goto l
	}
	aG = J
	aH = K
ap:
	aI = aG
	L = aH*36 + I + 33
	aJ = aB
ar:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aK = aI + b0
	aL = aJ + -1
	if aL != 0 {
		aI = aK
		L = L + 36
		aJ = aL
		goto ar
	}
	N = aK
	goto l
an:
	aO = aN
	goto ao
}
func Fn1270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, aU, Q, i, aV, s, b, p, d8, d9, aC, aW, aD, ea, aX, ai int32
	var aY, aZ, h, aE, j, a0, aF, c, D, a1, n, a2, R, eb, aj, ec int32
	var d, ed, ee, ef, eg, eh, ei, ej, a3, a4, a5, a6, a7, a8, a9, ba int32
	var t, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, u, v, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, w, x, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, y, z, bX, bY, ek, ak, el, e, em, en, eo int32
	var ep, eq, er, es, bZ, b0, b1, J, E, K, b2, F, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, et, al, eu, f, ev, ew, ex, ey, ez, eA, eB int32
	var cc, aG, aH, cd, ce, eC, cf, cg, q, aI, S, ch, T, G, ci, aJ int32
	var o, am, aK, cj, an, aL, eD, ck, eE, cl, r, cm, ao, cn, co, U int32
	var ap, V, aq, ar, W, eF, as, cp, eG, cq, eH, cr, eI, cs, aM, ct int32
	var cu, aN, at, cv, aO, au, av, eJ, cw, eK, cx, eL, cy, eM, cz, eN int32
	var eO, cA, A, eP, eQ, H, X, L, N, aP, Y, I, Z, O, aa, ab int32
	var ac, ad, cB, cC, cD, cE, cF, P, aQ, eR, cG, cH, cI, aR, eS, cJ int32
	var cK, eT, ae, cL, af, ag, ah, k, l, aw, eU, ax, eV, g, eW, eX int32
	var eY, eZ, e0, e1, e2, cM, e3, B, e4 int32
	var ay, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, e5, c6, e6, c7, c8, c9, da, db, dc, dd, de, df int64
	var dg, dh, di, dj, dk, dl, dm, dn, e7, do, e8, dp, dq, dr, ds, dt int64
	var du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, e9, dG, fa, dH int64
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int64
	var fb, dY, fc, az, dZ, d0, aA, d1, d2, d3, d4, C, d5, aS, aB, d6 int64
	var d7 int64
	aT = 3
	aU = l3 + aT
	Q = int32(uint32(aU) >> 2)
	i = Q * aT
	if Q == 0 {
		s = 1
		goto v
	}
	aV = m.Env.Calloc(m, i, int32(1))
	a = m.M
	if aV == 0 {
		goto w
	}
	s = aV
v:
	b = l1 + 67
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+323)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	aC = l3 & 3
	if aC != 1 {
		goto m
	}
	aW = l3 + -1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aW))))
	if aD == p&255 {
		goto m
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b+aD))))
	if ea != 255 {
		goto m
	}
	C = base.I64_extend_i32_u(aD)<<8 | base.I64_extend_i32_u(aW)<<32
f:
	d5 = 255
	if C&d5 == d5 {
		goto h
	}
	aS = C
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = aS
	if Q == 0 {
		goto x
	}
	m.Env.Free(m, s)
	a = m.M
x:
	return
h:
	cM = m.G1
	e3 = m.G0
	B = e3 - 32
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 139
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cM + 41916
	e4 = 1
	*(*uint16)(unsafe.Add(a, uint32(B)+28)) = uint16(e4)
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = cM + 493904
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = B + 12
	Fn2771(m, B+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aw = 0
	eU = m.G1
	ax = eU + 521596
	eV = m.G0
	g = eV - 32
	m.G0 = g
	if uint32(l3) < uint32(aw) {
		goto z
	}
	if uint32(l3) < uint32(j) {
		goto A
	}
	eW = m.G2
	aB = base.I64_extend_i32_u(eW+32) << 32
	if uint32(aw) <= uint32(j) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aB | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aB | base.I64_extend_i32_u(g+8)
	eX = m.G1
	Fn217(m, eX+1206, g+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aX = l3 - aC
	if uint32(l3) < uint32(aX) {
		goto C
	}
	ai = aX
D:
	aY = ai + -4
	if uint32(ai) < uint32(aY) {
		goto E
	}
	aZ = aY
F:
	if aC != 0 {
		goto G
	}
	h = aZ
H:
	aE = int32(uint32(h) >> 2)
	if uint32(Q) < uint32(aE) {
		goto h
	}
	j = h & 2147483616
	if uint32(l3) < uint32(j) {
		goto y
	}
	if j == 0 {
		goto r
	}
	a0 = int32(uint32(aU) >> 5)
	aF = 0
	c = l2
	D = aF
	a1 = aF - h&-32
	n = aF
I:
	if a0 != n {
		goto J
	}
	a2 = 24
	R = a0*a2 + a2
	eb = m.G1
	aj = eb + 521580
	ec = m.G0
	d = ec - 32
	m.G0 = d
	if uint32(i) < uint32(D) {
		goto K
	}
	if uint32(i) < uint32(R) {
		goto L
	}
	ed = m.G2
	ay = base.I64_extend_i32_u(ed+32) << 32
	if uint32(D) <= uint32(R) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ay | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay | base.I64_extend_i32_u(d+8)
	ee = m.G1
	Fn217(m, ee+1206, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ai = 0
	goto D
E:
	aZ = 0
	goto F
G:
	h = ai
	goto H
a:
	C = base.I64_extend_i32_u(k)<<8 | base.I64_extend_i32_u(l)<<32
	goto f
N:
	b0 = h & 28
	if b0 == 0 {
		goto s
	}
	b1 = 0
	J = b1
	E = int32(uint32(h)>>5) * 24
	K = l2 + j
	b2 = b1 - b0
O:
	F = E + 3
	if uint32(i) < uint32(F) {
		goto P
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+b3))))
	if b4 == 255 {
		goto Q
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+b5))))
	if b6 != 255 {
		goto R
	}
	k = b5
	l = J<<2 + j | 1
	goto a
S:
	k = a9
	l = n<<5 | 6
	goto a
T:
	bZ = 5
	k = a8
	l = n<<(uint(bZ)%32) | bZ
	goto a
U:
	k = a7
	l = n<<5 | 4
	goto a
V:
	k = a6
	l = n<<5 | 3
	goto a
W:
	k = a5
	l = n<<5 | 2
	goto a
X:
	k = a4
	l = n<<5 | 1
	goto a
r:
	if uint32(h) <= uint32(l3) {
		goto N
	}
	ek = m.G1
	ak = ek + 521564
	el = m.G0
	e = el - 32
	m.G0 = e
	if uint32(l3) < uint32(j) {
		goto Y
	}
	if uint32(l3) < uint32(h) {
		goto Z
	}
	em = m.G2
	az = base.I64_extend_i32_u(em+32) << 32
	if uint32(j) <= uint32(h) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = az | base.I64_extend_i32_u(e+8)
	en = m.G1
	Fn217(m, en+1206, e+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	goto r
J:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(b+a3))))
	if cP == 255 {
		goto ac
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(b+a4))))
	if cQ == 255 {
		goto X
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(b+a5))))
	if cR == 255 {
		goto W
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(b+a6))))
	if cS == 255 {
		goto V
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(b+a7))))
	if cT == 255 {
		goto U
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(b+a8))))
	if cU == 255 {
		goto T
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(b+a9))))
	if cV == 255 {
		goto S
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(b+ba))))
	if cW != 255 {
		goto ad
	}
	k = ba
	l = n<<5 | 7
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ay | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay | base.I64_extend_i32_u(d+8)
	ej = m.G1
	Fn217(m, ej+1881, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	eh = m.G2
	cO = base.I64_extend_i32_u(eh+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cO | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cO | base.I64_extend_i32_u(d+8)
	ei = m.G1
	Fn217(m, ei+1881, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	ef = m.G2
	cN = base.I64_extend_i32_u(ef+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cN | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cN | base.I64_extend_i32_u(d+8)
	eg = m.G1
	Fn217(m, eg+1824, d+16, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	t = s + D
	cX = cQ<<52 | cP<<58
	cY = cX | cR<<46
	cZ = 40
	c0 = cY | cS<<(uint(cZ)%64) | cT<<34
	c1 = c0 | cU<<28
	c2 = 8
	c3 = 4278190080
	c4 = 24
	c5 = 16711680
	e5 = int64(uint64(c1)>>(uint(c2)%64))&c3 | int64(uint64(c0)>>(uint(c4)%64))&c5 | (int64(uint64(cY)>>(uint(cZ)%64))&65280 | int64(uint64(cX)>>56))
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(e5)
	c6 = c1 | cV<<22 | cW<<16
	e6 = int64(uint64(c6&c5<<(uint(c4)%64)|c6&c3<<(uint(c2)%64)) >> 32)
	*(*uint16)(unsafe.Add(a, uint32(t+4))) = uint16(e6)
	bb = 8
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+bb))))
	c7 = int64(*(*uint8)(unsafe.Add(a, uint32(b+bc))))
	if c7 == 255 {
		u = bc
		v = bb
		goto b
	}
	bd = 9
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c+bd))))
	c8 = int64(*(*uint8)(unsafe.Add(a, uint32(b+be))))
	if c8 == 255 {
		u = be
		v = bd
		goto b
	}
	bf = 10
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c+bf))))
	c9 = int64(*(*uint8)(unsafe.Add(a, uint32(b+bg))))
	if c9 == 255 {
		u = bg
		v = bf
		goto b
	}
	bh = 11
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c+bh))))
	da = int64(*(*uint8)(unsafe.Add(a, uint32(b+bi))))
	if da == 255 {
		u = bi
		v = bh
		goto b
	}
	bj = 12
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c+bj))))
	db = int64(*(*uint8)(unsafe.Add(a, uint32(b+bk))))
	if db == 255 {
		u = bk
		v = bj
		goto b
	}
	bl = 13
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+bl))))
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(b+bm))))
	if dc == 255 {
		u = bm
		v = bl
		goto b
	}
	bn = 14
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+bn))))
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(b+bo))))
	if dd == 255 {
		u = bo
		v = bn
		goto b
	}
	bp = 15
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c+bp))))
	de = int64(*(*uint8)(unsafe.Add(a, uint32(b+bq))))
	if de != 255 {
		goto ae
	}
	u = bq
	v = bp
b:
	k = u
	l = v | n<<5
	goto a
ac:
	k = a3
	l = n << 5
	goto a
ae:
	df = c8<<52 | c7<<58
	dg = df | c9<<46
	dh = 40
	di = dg | da<<(uint(dh)%64) | db<<34
	dj = di | dc<<28
	dk = 8
	dl = 4278190080
	dm = 24
	dn = 16711680
	e7 = int64(uint64(dj)>>(uint(dk)%64))&dl | int64(uint64(di)>>(uint(dm)%64))&dn | (int64(uint64(dg)>>(uint(dh)%64))&65280 | int64(uint64(df)>>56))
	*(*uint32)(unsafe.Add(a, uint32(t+6))) = uint32(e7)
	do = dj | dd<<22 | de<<16
	e8 = int64(uint64(do&dn<<(uint(dm)%64)|do&dl<<(uint(dk)%64)) >> 32)
	*(*uint16)(unsafe.Add(a, uint32(t+10))) = uint16(e8)
	br = 16
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c+br))))
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(b+bs))))
	if dp == 255 {
		w = bs
		x = br
		goto c
	}
	bt = 17
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+bt))))
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(b+bu))))
	if dq == 255 {
		w = bu
		x = bt
		goto c
	}
	bv = 18
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c+bv))))
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(b+bw))))
	if dr == 255 {
		w = bw
		x = bv
		goto c
	}
	bx = 19
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c+bx))))
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(b+by))))
	if ds == 255 {
		w = by
		x = bx
		goto c
	}
	bz = 20
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c+bz))))
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(b+bA))))
	if dt == 255 {
		w = bA
		x = bz
		goto c
	}
	bB = 21
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+bB))))
	du = int64(*(*uint8)(unsafe.Add(a, uint32(b+bC))))
	if du == 255 {
		w = bC
		x = bB
		goto c
	}
	bD = 22
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+bD))))
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(b+bE))))
	if dv == 255 {
		w = bE
		x = bD
		goto c
	}
	bF = 23
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c+bF))))
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(b+bG))))
	if dw != 255 {
		goto af
	}
	w = bG
	x = bF
c:
	k = w
	l = x | n<<5
	goto a
af:
	dx = dq<<52 | dp<<58
	dy = dx | dr<<46
	dz = 40
	dA = dy | ds<<(uint(dz)%64) | dt<<34
	dB = dA | du<<28
	dC = 8
	dD = 4278190080
	dE = 24
	dF = 16711680
	e9 = int64(uint64(dB)>>(uint(dC)%64))&dD | int64(uint64(dA)>>(uint(dE)%64))&dF | (int64(uint64(dy)>>(uint(dz)%64))&65280 | int64(uint64(dx)>>56))
	*(*uint32)(unsafe.Add(a, uint32(t+12))) = uint32(e9)
	dG = dB | dv<<22 | dw<<16
	fa = int64(uint64(dG&dF<<(uint(dE)%64)|dG&dD<<(uint(dC)%64)) >> 32)
	*(*uint16)(unsafe.Add(a, uint32(t+16))) = uint16(fa)
	bH = 24
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c+bH))))
	dH = int64(*(*uint8)(unsafe.Add(a, uint32(b+bI))))
	if dH == 255 {
		y = bI
		z = bH
		goto d
	}
	bJ = 25
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+bJ))))
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(b+bK))))
	if dI == 255 {
		y = bK
		z = bJ
		goto d
	}
	bL = 26
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c+bL))))
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(b+bM))))
	if dJ == 255 {
		y = bM
		z = bL
		goto d
	}
	bN = 27
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c+bN))))
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(b+bO))))
	if dK == 255 {
		y = bO
		z = bN
		goto d
	}
	bP = 28
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+bP))))
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(b+bQ))))
	if dL == 255 {
		y = bQ
		z = bP
		goto d
	}
	bR = 29
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c+bR))))
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(b+bS))))
	if dM == 255 {
		y = bS
		z = bR
		goto d
	}
	bT = 30
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+bT))))
	dN = int64(*(*uint8)(unsafe.Add(a, uint32(b+bU))))
	if dN == 255 {
		y = bU
		z = bT
		goto d
	}
	bV = 31
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+bV))))
	dO = int64(*(*uint8)(unsafe.Add(a, uint32(b+bW))))
	if dO != 255 {
		goto ag
	}
	y = bW
	z = bV
d:
	k = y
	l = z | n<<5
	goto a
ag:
	dP = dI<<52 | dH<<58
	dQ = dP | dJ<<46
	dR = 40
	dS = dQ | dK<<(uint(dR)%64) | dL<<34
	dT = dS | dM<<28
	dU = 8
	dV = 4278190080
	dW = 24
	dX = 16711680
	fb = int64(uint64(dT)>>(uint(dU)%64))&dV | int64(uint64(dS)>>(uint(dW)%64))&dX | (int64(uint64(dQ)>>(uint(dR)%64))&65280 | int64(uint64(dP)>>56))
	*(*uint32)(unsafe.Add(a, uint32(t+18))) = uint32(fb)
	dY = dT | dN<<22 | dO<<16
	fc = int64(uint64(dY&dX<<(uint(dW)%64)|dY&dV<<(uint(dU)%64)) >> 32)
	*(*uint16)(unsafe.Add(a, uint32(t+22))) = uint16(fc)
	bX = 32
	bY = a1 + bX
	if bY != 0 {
		c = c + bX
		D = D + 24
		a1 = bY
		n = n + 1
		goto I
	}
	goto ab
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = az | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = az | base.I64_extend_i32_u(e+8)
	es = m.G1
	Fn217(m, es+1881, e+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	eq = m.G2
	d0 = base.I64_extend_i32_u(eq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = d0 | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d0 | base.I64_extend_i32_u(e+8)
	er = m.G1
	Fn217(m, er+1881, e+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	eo = m.G2
	dZ = base.I64_extend_i32_u(eo+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dZ | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dZ | base.I64_extend_i32_u(e+8)
	ep = m.G1
	Fn217(m, ep+1824, e+16, ak)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if h == l3 {
		goto ah
	}
	d3 = base.I64_extend_i32_u(p) & 255
	q = l2 + h
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aI != p&255 {
		goto ai
	}
	af = 0
l:
	C = base.I64_extend_i32_u(af+h)<<32 | d3<<8
	goto f
aj:
	cc = s + E
	aG = 8
	aH = b6<<20 | b4<<26 | b8<<14 | cb<<(uint(aG)%32)
	cd = 16
	ce = int32(uint32((aH^base.I32_rotr(aH, cd))&-16711936)>>(uint(aG)%32)) ^ base.I32_rotr(aH, aG)
	*(*uint16)(unsafe.Add(a, uint32(cc))) = uint16(ce)
	eC = int32(uint32(ce) >> (uint(cd) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cc+2))) = uint8(eC)
	cf = 4
	cg = b2 + cf
	if cg != 0 {
		J = J + 1
		E = F
		K = K + cf
		b2 = cg
		goto O
	}
	goto s
Q:
	k = b3
	l = J<<2 + j
	goto a
P:
	et = m.G1
	al = et + 521548
	eu = m.G0
	f = eu - 32
	m.G0 = f
	if uint32(i) < uint32(E) {
		goto ak
	}
	if uint32(i) < uint32(F) {
		goto al
	}
	ev = m.G2
	aA = base.I64_extend_i32_u(ev+32) << 32
	if uint32(E) <= uint32(F) {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aA | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aA | base.I64_extend_i32_u(f+8)
	ew = m.G1
	Fn217(m, ew+1206, f+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+b7))))
	if b8 == 255 {
		b9 = 2
		k = b7
		l = J<<(uint(b9)%32) + j | b9
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+ca))))
	if cb != 255 {
		goto aj
	}
	k = ca
	l = J<<2 + j | 3
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aA | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aA | base.I64_extend_i32_u(f+8)
	eB = m.G1
	Fn217(m, eB+1881, f+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	ez = m.G2
	d2 = base.I64_extend_i32_u(ez+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = d2 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d2 | base.I64_extend_i32_u(f+8)
	eA = m.G1
	Fn217(m, eA+1881, f+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	ex = m.G2
	d1 = base.I64_extend_i32_u(ex+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = d1 | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = d1 | base.I64_extend_i32_u(f+8)
	ey = m.G1
	Fn217(m, ey+1824, f+16, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	C = base.I64_extend_i32_u(ag)<<8 | base.I64_extend_i32_u(ah+h)<<32
	goto f
j:
	switch d8 {
	default:
	case 1:
		goto an
	case 2:
		goto ao
	}
t:
	cB = aa<<14 | ab<<8
	cC = ac<<20 | Z<<26
	cD = cB | cC
	cE = I * 6
	if d9&1 != 0 {
		goto ap
	}
	if cD<<(uint(cE&24)%32) != 0 {
		goto aq
	}
ap:
	cF = 3
	P = aE * cF
	aQ = int32(uint32(cE) >> (uint(cF) % 32))
	if aQ == 0 {
		ae = P
		goto n
	}
	if uint32(Q) <= uint32(aE) {
		goto h
	}
	eR = int32(uint32(cC) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(s+P))) = uint8(eR)
	cG = 1
	cH = P + cG
	if aQ != cG {
		goto ar
	}
	ae = cH
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if uint32(i) < uint32(ae) {
		goto as
	}
	cL = ae
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cL
	return
o:
	Y = T
	I = ci
	Z = S
	O = aP
	aa = 0
	ab = 0
	ac = G
	ad = G
	goto j
g:
	Y = am
	I = cn
	Z = S
	O = L
	aa = ao
	ab = N
	ac = G
	ad = ao
	goto j
k:
	Y = ap
	I = ct
	Z = S
	O = X
	aa = ao
	ab = aM
	ac = G
	ad = aM
	goto j
e:
	C = base.I64_extend_i32_u(H)<<32 | d3<<8
	goto f
au:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+am))))
	if ao != 255 {
		goto av
	}
	ag = am
	ah = 2
	goto i
u:
	C = base.I64_extend_i32_u(cm+h)<<32 | 1
	goto f
ah:
	r = 0
	if l3 == r {
		Y = r
		I = r
		Z = r
		O = r
		aa = r
		ab = r
		ac = r
		ad = r
		goto j
	}
	cm = r
	goto u
ai:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+aI))))
	if S == 255 {
		ag = aI
		ah = 0
		goto i
	}
	ch = 1
	if h+ch == l3 {
		cm = ch
		goto u
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if T == p&255 {
		af = 1
		goto l
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	if G == 255 {
		ag = T
		ah = 1
		goto i
	}
	ci = 2
	aJ = h + ci
	if aJ == l3 {
		aP = 0
		goto o
	}
	o = l2 + l3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if am != p&255 {
		goto au
	}
	aK = o - (q + 2)
	if h+3 == l3 {
		aP = aK
		goto o
	}
	cj = p & 255
	an = 3
aw:
	aL = q + an
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if eD != cj {
		H = aJ
		goto e
	}
	ck = aL + 1
	if ck == o {
		aP = aK
		goto o
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if eE != cj {
		H = aJ
		goto e
	}
	if an != -1 {
		goto ax
	}
	af = 0
	goto l
ay:
	Y = T
	I = 2
	Z = S
	O = aK
	aa = 0
	ab = 0
	ac = G
	ad = G
	goto j
ax:
	cl = 2
	if aL+cl != o {
		an = an + cl
		goto aw
	}
	goto ay
av:
	cn = 3
	co = 0
	U = h + cn
	if U == l3 {
		L = 0
		N = co
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if ap != p&255 {
		goto az
	}
	V = o - (q + 3)
	if h+4 == l3 {
		L = V
		N = co
		goto g
	}
	aq = p & 255
	ar = 4
aA:
	W = q + ar
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if eF != aq {
		H = U
		goto e
	}
	if ar != 0 {
		goto aB
	}
	af = 0
	goto l
az:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b+ap))))
	if aM != 255 {
		goto aC
	}
	ag = ap
	ah = 3
	goto i
aB:
	as = 0
	cp = W + 1
	if cp == o {
		L = V
		N = as
		goto g
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if eG != aq {
		H = U
		goto e
	}
	cq = W + 2
	if cq == o {
		L = V
		N = as
		goto g
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if eH != aq {
		H = U
		goto e
	}
	cr = W + 3
	if cr == o {
		L = V
		N = as
		goto g
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	if eI != aq {
		H = U
		goto e
	}
	cs = 4
	if W+cs == o {
		L = V
		N = as
		goto g
	}
	ar = ar + cs
	goto aA
aC:
	ct = 4
	if h+ct == l3 {
		X = 0
		goto k
	}
	cu = q + 4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if aN != p&255 {
		goto aD
	}
	at = o - cu
	cv = 5
	if h+cv == l3 {
		X = at
		goto k
	}
	aO = p & 255
	au = cv
aE:
	av = q + au
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if eJ != aO {
		goto p
	}
	cw = av + 1
	if cw == o {
		X = at
		goto k
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if eK != aO {
		goto p
	}
	cx = av + 2
	if cx == o {
		X = at
		goto k
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if eL != aO {
		goto p
	}
	if au != -2 {
		goto aF
	}
	af = 0
	goto l
p:
	H = h + 4
	goto e
aD:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b+aN))))
	if eM != 255 {
		goto aG
	}
	ag = aN
	ah = 4
	goto i
aF:
	cy = 3
	if av+cy == o {
		X = at
		goto k
	}
	au = au + cy
	goto aE
aG:
	cz = 4
	eN = m.G1
	eO = m.G0
	cA = 32
	A = eO - cA
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cz
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = cz
	eP = m.G2
	d4 = base.I64_extend_i32_u(eP+cA) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = d4 | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = d4 | base.I64_extend_i32_u(A+12)
	eQ = m.G1
	Fn217(m, eQ+1375, A+16, eN+521532)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if O == 0 {
		goto t
	}
	aS = 3
	goto q
an:
	if (I+O)&3 == 0 {
		goto t
	}
	aS = 3
	goto q
aq:
	C = base.I64_extend_i32_u(ad)<<16 | base.I64_extend_i32_u(h+I+-1)<<32 | base.I64_extend_i32_u(Y)<<8 | 2
	goto f
ar:
	cI = i - P
	if uint32(i) < uint32(cI) {
		goto aH
	}
	aR = cI
aI:
	if aR == 1 {
		goto h
	}
	eS = int32(uint32(cD) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(s+cH))) = uint8(eS)
	cJ = 2
	cK = P + cJ
	if aQ != cJ {
		goto aJ
	}
	ae = cK
	goto n
aH:
	aR = 0
	goto aI
aJ:
	if aR == 2 {
		goto h
	}
	eT = int32(uint32(cB) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(s+cK))) = uint8(eT)
	ae = P + 3
	goto n
as:
	cL = i
	goto at
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aB | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aB | base.I64_extend_i32_u(g+8)
	e2 = m.G1
	Fn217(m, e2+1881, g+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	e0 = m.G2
	d7 = base.I64_extend_i32_u(e0+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = d7 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = d7 | base.I64_extend_i32_u(g+8)
	e1 = m.G1
	Fn217(m, e1+1881, g+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	eY = m.G2
	d6 = base.I64_extend_i32_u(eY+32) << 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = d6 | base.I64_extend_i32_u(g+12)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = d6 | base.I64_extend_i32_u(g+8)
	eZ = m.G1
	Fn217(m, eZ+1824, g+16, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1630(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bi, b, I, bj, bk, bl, ab, bm, h, ac, ad, J, bn, q, bo, bp int32
	var bq, br, bs, K, r, ae, bt, e, bu, s, bv, bw, af, bx, ag, ah int32
	var L, by, t, bz, bA, bB, bC, bD, u, ai, bE, aj, f, bF, N, ak int32
	var al, v, bG, bH, am, bI, an, ao, w, bJ, i, bK, bL, ap, bM, bN int32
	var x, bO, bP, bQ, bR, bS, y, aq, bT, ar, g, bU, O, as, at, z int32
	var P, au, av, A, B, bV, j, bW, bX, aw, bY, bZ, ax, ay, az, b0 int32
	var c, Q, b1, b2, b3, aA, b4, aB, b5, aC, b6, b7, b8, C, aD, aE int32
	var aF, b9, ca, cb, cc, aG, cd, aH, aI, ce, cf, cg, ch, aJ, ci, aK int32
	var aL, cj, ck, D, R, cl, cm, cn, aM, k, aN, co, cp, S, cq, cr int32
	var cs, aO, aP, ct, T, cu, cv, cw, E, U, n, aQ, cx, F, aR, aS int32
	var aT, cy, cz, aU, o, p, V, cA, cB, cC, aV, G, H, aW, W, cD int32
	var cE, cF, aX, X, Y, aY, Z, cG, cH, cI, aZ, l, a0, d, a1, cJ int32
	var cK, a2, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int64
	var di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var dy, dz, dA, dB, a3, a4, a5, a6, a7, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, a8, dK, dL, dM, dN, a9, dO, dP, dQ, dR, ba, dS, dT, dU, dV int64
	var dW, bb, bc, bd, be, dX, dY, dZ, d0, aa, bf, bg, bh int64
	bi = m.G0
	b = bi - 448
	m.G0 = b
	I = m.G1
	cM = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cM
	bj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 447
	if bj != 2 {
		goto k
	}
	ab = I + 505180
l:
	bm = *(*int32)(unsafe.Add(a, uint32(ab)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = m.Env.PyDict_GetItemRef(m, h, bm, b+176)
	a = m.M
	if ad < ac {
		goto m
	}
	if ad != 0 {
		goto n
	}
	J = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cN
	bn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 447
	if bn != 2 {
		goto o
	}
	af = J + 505244
p:
	bx = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = m.Env.PyDict_GetItemRef(m, h, bx, b+176)
	a = m.M
	if ah < ag {
		goto q
	}
	if ah != 0 {
		goto r
	}
	L = m.G1
	cW = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = cW
	by = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b + 447
	if by != 2 {
		goto s
	}
	am = L + 505196
t:
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	ao = m.Env.PyDict_GetItemRef(m, h, bI, b+176)
	a = m.M
	if ao < an {
		goto u
	}
	if ao != 0 {
		goto v
	}
	w = m.G1
	bJ = m.G0
	i = bJ - 16
	m.G0 = i
	c5 = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c5
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(i))) = i + 15
	if bK != 2 {
		goto w
	}
	ap = w + 505212
x:
	m.G0 = i + 16
	bM = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn1103(m, b+176, h, bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bN == 0 {
		goto y
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 448
	return
k:
	bk = m.G1
	bl = Fn272(m, bk+505176, b+176)
	a = m.M
	ab = bl
	goto l
b:
	R = m.G1
	dA = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = dA
	cl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if cl != 2 {
		goto z
	}
	aM = R + 501084
A:
	Fn1719(m, b+176, h, aM)
	a = m.M
	k = b + 184
	dB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if dB != 1 {
		goto B
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = a6
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = a3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a5
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
c:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
e:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn193(m, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn193(m, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn193(m, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	A = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if A != 0 {
		goto F
	}
	B = m.G1
	bV = m.G0
	j = bV - 16
	m.G0 = j
	di = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = di
	bW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(j))) = j + 15
	if bW != 2 {
		goto G
	}
	aw = B + 505228
H:
	m.G0 = j + 16
	bY = *(*int32)(unsafe.Add(a, uint32(aw)))
	Fn1103(m, b+176, h, bY)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bZ == 0 {
		goto I
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(b)+176))
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = av
	if av == 0 {
		D = P
		goto c
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	z = b + 128
	de = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	goto a
J:
	Fn189(m, b+128)
	a = m.M
	goto f
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+176))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = at
	if at == 0 {
		D = O
		goto c
	}
	goto b
s:
	bG = m.G1
	bH = Fn272(m, bG+505192, b+176)
	a = m.M
	am = bH
	goto t
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	v = b + 88
	c1 = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	goto a
K:
	Fn189(m, b+88)
	a = m.M
	goto g
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	if al != 0 {
		goto b
	}
	D = N
	goto c
o:
	bv = m.G1
	bw = Fn272(m, bv+505240, b+176)
	a = m.M
	af = bw
	goto p
m:
	q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if q == 0 {
		goto L
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	if bq == 2 {
		goto M
	}
	Fn187(m, b+447)
	a = m.M
M:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[4])))
	if bp == bs {
		goto E
	}
	K = 48
	r = b + K
	ae = 0
	bt = m.G0
	e = bt - K
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(ae)
	bu = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(bu)
	Fn3039(m, e+36, e+47)
	a = m.M
	cO = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(r))) = cR
	m.G0 = e + K
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	s = b + 48
	cS = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cV
	goto a
L:
	Fn189(m, b+48)
	a = m.M
	goto N
q:
	t = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if t == 0 {
		goto K
	}
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[3])))
	if bB == 2 {
		goto O
	}
	Fn187(m, b+447)
	a = m.M
O:
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[4])))
	if bA == bD {
		goto D
	}
	u = b + 88
	ai = 0
	bE = m.G0
	aj = 48
	f = bE - aj
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ai)
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(bF)
	Fn3039(m, f+36, f+47)
	a = m.M
	cX = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(u))) = c0
	m.G0 = f + aj
	goto g
u:
	x = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if x == 0 {
		goto J
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[3])))
	if bQ == 2 {
		goto P
	}
	Fn187(m, b+447)
	a = m.M
P:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[4])))
	if bP == bS {
		goto C
	}
	y = b + 128
	aq = 0
	bT = m.G0
	ar = 48
	g = bT - ar
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(aq)
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(bU)
	Fn3039(m, g+36, g+47)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(y))) = dd
	m.G0 = g + ar
	goto f
w:
	bL = Fn272(m, w+505208, i)
	a = m.M
	ap = bL
	goto x
I:
	az = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn319(m, az)
	a = m.M
	if az != 0 {
		goto b
	}
	b0 = m.G0
	c = b0 - 96
	m.G0 = c
	Q = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = dn
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if b1 != 2 {
		goto Q
	}
	aA = Q + 502348
R:
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	Fn971(m, c+48, b4, aB)
	a = m.M
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if b5 != 1 {
		goto S
	}
	do = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dr
T:
	ds = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dv
	aF = 1
U:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aF)
	m.G0 = c + 96
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b9 == 0 {
		goto V
	}
	dw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay == 0 {
		D = A
		goto c
	}
	goto b
G:
	bX = Fn272(m, B+505224, j)
	a = m.M
	aw = bX
	goto H
Q:
	b2 = m.G1
	b3 = Fn272(m, b2+502344, c+48)
	a = m.M
	aA = b3
	goto R
S:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if aC != 2 {
		C = aC
		goto h
	}
	if l2 == 0 {
		C = 2
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, c+8, b6, aB)
	a = m.M
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b7 != 0 {
		goto T
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	C = b8
h:
	aD = 0
	if C&255 == 2 {
		goto W
	}
	aE = C
X:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aE)
	aF = aD
	goto U
W:
	aE = aD
	goto X
V:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ca != 0 {
		goto Y
	}
	cb = m.G1
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[49]))))
	if cc == 3 {
		goto Z
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG + 499880
	Fn1056(m, aG+499884, b+176)
	a = m.M
Z:
	cd = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[50])))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + 1
	if aI < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cf
	goto a
Y:
	cg = m.G1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[51]))))
	if ch == 3 {
		goto aa
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aJ + 499888
	Fn1056(m, aJ+499892, b+176)
	a = m.M
aa:
	ci = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[52])))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL + 1
	if aL < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck
	goto a
z:
	cm = m.G1
	cn = Fn272(m, cm+501080, b+360)
	a = m.M
	aM = cn
	goto A
B:
	a7 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a7
	dC = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dC
	aN = base.I32_wrap_i64(a7)
	if aN == -2 {
		goto ab
	}
	co = m.G1
	cp = Fn1720(m, b+160, co+49800)
	a = m.M
	if base.I32_extend8_s(cp) < 1 {
		goto ac
	}
ab:
	S = m.G1
	dD = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+404)) = dD
	cq = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 447
	if cq != 2 {
		goto ad
	}
	aO = S + 502348
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	Fn971(m, b+400, h, aP)
	a = m.M
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if ct != 1 {
		goto af
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dH
ag:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	bf = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+290)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+298)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+306)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+314)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	cK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a2 = cK
ah:
	if a2 < 1 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	m.Env.Free(m, cL)
	a = m.M
	goto a
ai:
	dX = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dY
	d = Fn289(m, 8, 88)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ba
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = a9
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dI
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if E&255 == 2 {
		goto aj
	}
	a1 = E
ak:
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(a1)
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 15
	cJ = Fn1052(m, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ
	goto a
al:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1719(m, b+400, h, aU)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	o = *(*int32)(unsafe.Add(a, uint32(b)+412))
	p = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dK = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if dK != 1 {
		goto am
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dM
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if 0 < n {
		goto d
	}
	goto a
an:
	cy = m.G1
	cz = Fn272(m, cy+501144, b+360)
	a = m.M
	aU = cz
	goto i
ac:
	F = m.Env.Malloc(m, int32(8))
	a = m.M
	if F == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 52
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = F
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l0))) = aS
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 49816
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aT + 493488
	a2 = aN
	goto ah
ad:
	cr = m.G1
	cs = Fn272(m, cr+502344, b+400)
	a = m.M
	aO = cs
	goto ae
af:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	if l2 == 0 {
		E = T
		goto j
	}
	if T&255 != 2 {
		E = T
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+360, cu, aP)
	a = m.M
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if cv != 0 {
		goto ag
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+361)))
	E = cw
j:
	U = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	dJ = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = dJ
	cx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if cx != 2 {
		goto an
	}
	aU = U + 501148
	goto i
d:
	m.Env.Free(m, aQ)
	a = m.M
	goto a
am:
	V = m.G1
	dN = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = dN
	cA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if cA != 2 {
		goto ao
	}
	aV = V + 501100
ap:
	Fn1719(m, b+400, h, aV)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	G = *(*int32)(unsafe.Add(a, uint32(b)+412))
	H = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dO = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if dO != 1 {
		goto aq
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dQ
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aW
	if p < aW {
		goto ar
	}
	m.Env.Free(m, o)
	a = m.M
ar:
	if 0 < n {
		goto d
	}
	goto a
ao:
	cB = m.G1
	cC = Fn272(m, cB+501096, b+360)
	a = m.M
	aV = cC
	goto ap
aq:
	W = m.G1
	dR = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = dR
	cD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if cD != 2 {
		goto as
	}
	aX = W + 501116
at:
	Fn1719(m, b+400, h, aX)
	a = m.M
	ba = *(*int64)(unsafe.Add(a, uint32(b)+416))
	X = *(*int32)(unsafe.Add(a, uint32(b)+412))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+408))
	dS = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if dS != 1 {
		goto au
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dU
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Y
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	if H < aY {
		goto av
	}
	m.Env.Free(m, G)
	a = m.M
av:
	if p < 1 {
		goto aw
	}
	m.Env.Free(m, o)
	a = m.M
aw:
	if 0 < n {
		goto d
	}
	goto a
as:
	cE = m.G1
	cF = Fn272(m, cE+501112, b+360)
	a = m.M
	aX = cF
	goto at
au:
	Z = m.G1
	dV = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = dV
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 447
	if cG != 2 {
		goto ax
	}
	aZ = Z + 501132
ay:
	Fn1719(m, b+400, h, aZ)
	a = m.M
	l = b + 408
	dW = *(*int64)(unsafe.Add(a, uint32(b)+400))
	if dW != 1 {
		goto ai
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = be
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bd
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = be
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = a0
	if Y < a0 {
		goto az
	}
	m.Env.Free(m, X)
	a = m.M
az:
	if H < 1 {
		goto aA
	}
	m.Env.Free(m, G)
	a = m.M
aA:
	if p < 1 {
		goto aB
	}
	m.Env.Free(m, o)
	a = m.M
aB:
	if n <= 0 {
		goto a
	}
	goto d
ax:
	cH = m.G1
	cI = Fn272(m, cH+501128, b+360)
	a = m.M
	aZ = cI
	goto ay
aj:
	a1 = 0
	goto ak
}
func Fn1869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, b3, b, c, g, aZ, a0, Z, aa, z, A, ab, B, C, ac, D int32
	var E, ad, ae, af, b4, b5, a1, ag, r, ah, a2, a3, ai, aj, j, F int32
	var ak, e, s, a4, b6, d, a5, G, b7, H, b8, n, b9, a6, al, a7 int32
	var a8, h, I, am, a9, ca, ba, bb, cb, cc, cd, ce, bc, bd, cf, cg int32
	var ch, be, bf, an, J, K, L, ao, ci, k, ap, bg, cj, bh, aq, ar int32
	var ck, cl, cm, cn, as, N, co, O, bi, bj, bk, bl, cp, cq, cr, cs int32
	var at, bm, ct, cu, bn, au, bo, P, Q, av, aw, o, R, ax, S, ay int32
	var cv, cw, cx, az, bp, cy, cz, cA, aA, bq, aB, br, cB, l, aC, bs int32
	var cC, bt, aD, aE, cD, cE, cF, cG, aF, i, bu, bv, aG, aH, aI, cH int32
	var aJ, T, cI, aK, aL, aM, cJ, bw, bx, t, u, by, cK, aN, cL, aO int32
	var U, cM, aP, aQ, aR, cN, bz, bA, p, q, cO, aS, V, cP, aT, aU int32
	var aV, cQ, bB, bC, v, w, cR, bD, bE, cS, aW, bF, bG, bH, bI, cT int32
	var x, bJ, cU, cV, bK, cW, cX, bL, bM, cY, W, cZ, bN, aX, bO, c0 int32
	var c1, bP, bQ, bR, f, aY, bS, bT, bU, c2, c3, c4, bV, bW, bX, c5 int32
	var bY, bZ, y, b0, c6, c7, b1, c8, b2 int32
	var X, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int64
	var do, dp, dq, dr int64
	_, _, _, _, _, _ = cI, cJ, cM, cN, cP, cQ
	Y = 0
	b3 = m.G0
	b = b3 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	if l2 == Y {
		goto n
	}
	c = Y
E:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	aZ = g + -9
	if 23 < uint32(aZ) {
		goto F
	}
	if int32(1)<<(uint(aZ)%32)&8388627 != 0 {
		goto G
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	switch g + -91 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto I
	case 11:
		goto J
	case 19:
		goto K
	case 25:
		goto L
	case 32:
		goto M
	default:
	}
	if g == 34 {
		goto N
	}
I:
	Fn2890(m, b+104, l1, l2, c, g, 1)
	a = m.M
	X = *(*int64)(unsafe.Add(a, uint32(b)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != -3 {
		goto O
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	if uint32((g+-48)&255) < 10 {
		goto f
	}
	switch g + -73 {
	case 0, 5:
		goto f
	case 1, 2, 3, 4:
		goto P
	default:
	}
	if g == 45 {
		goto f
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 47244640257
	Fn2936(m, b+84)
	a = m.M
a:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cR == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	if bD == bE {
		goto Q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = cS
	bF = bD
R:
	Fn2977(m, aW)
	a = m.M
	bG = bF + -1
	if bG != 0 {
		aW = aW + 16
		bF = bG
		goto R
	}
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bI
	if bH == bI {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = cT
	bJ = bH
S:
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if cU < 1 {
		goto T
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x+4)))
	m.Env.Free(m, cV)
	a = m.M
T:
	Fn2977(m, x+16)
	a = m.M
	bK = bJ + -1
	if bK != 0 {
		x = x + 32
		bJ = bK
		goto S
	}
o:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cW != 1 {
		goto U
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cX
	dm = *(*int64)(unsafe.Add(a, uint32(b)+116))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
g:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c0 == 0 {
		goto V
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.Env.Free(m, c1)
	a = m.M
V:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bQ == 0 {
		goto W
	}
	bR = bQ
	f = bP + 4
X:
	aY = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	if aY < 0 {
		goto Y
	}
	bS = 3
Z:
	switch bS {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	default:
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU + -1
	if bU != 1 {
		goto b
	}
	Fn1268(m, f)
	a = m.M
b:
	bX = bR + -1
	if bX != 0 {
		bR = bX
		f = f + 16
		goto X
	}
W:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if c5 == 0 {
		goto ad
	}
	m.Env.Free(m, bP)
	a = m.M
ad:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bZ == 0 {
		goto ae
	}
	y = bY
	b0 = bZ
af:
	c6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c6 < 1 {
		goto ag
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(y+4)))
	m.Env.Free(m, c7)
	a = m.M
ag:
	Fn2977(m, y+16)
	a = m.M
	b1 = b0 + -1
	if b1 != 0 {
		y = y + 32
		b0 = b1
		goto af
	}
ae:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c8 == 0 {
		goto ah
	}
	m.Env.Free(m, bY)
	a = m.M
ah:
	m.G0 = b + 128
	return
p:
	if uint32(l2) <= uint32(z) {
		goto q
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+z))))
	if cO != 114 {
		v = z
		w = 10
		goto d
	}
	aS = c + 2
	if uint32(l2) <= uint32(aS) {
		goto q
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aS))))
	cP = base.B2i32(V != 117)
	if V != 117 {
		goto ai
	}
	aT = 6
aj:
	if V != 117 {
		goto ak
	}
	aU = l2
al:
	if uint32(l2) <= uint32(A) {
		v = aU
		w = aT
		goto d
	}
	if V != 117 {
		v = aU
		w = aT
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	cQ = base.B2i32(aV == 101)
	if aV == 101 {
		goto am
	}
	bB = 10
an:
	if aV == 101 {
		goto ao
	}
	bC = A
ap:
	v = bC
	w = bB
d:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
r:
	if uint32(l2) <= uint32(B) {
		goto h
	}
	by = 10
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+B))))
	if cK != 97 {
		p = B
		q = by
		goto c
	}
	aN = c + 2
	if uint32(l2) <= uint32(aN) {
		goto h
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aN))))
	if cL != 108 {
		p = aN
		q = by
		goto c
	}
	aO = c + 3
	if uint32(l2) <= uint32(aO) {
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aO))))
	cM = base.B2i32(U != 115)
	if U != 115 {
		goto aq
	}
	aP = 6
ar:
	if U != 115 {
		goto as
	}
	aQ = l2
at:
	if uint32(l2) <= uint32(C) {
		p = aQ
		q = aP
		goto c
	}
	if U != 115 {
		p = aQ
		q = aP
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	cN = base.B2i32(aR == 101)
	if aR == 101 {
		goto au
	}
	bz = 10
av:
	if aR == 101 {
		goto aw
	}
	bA = C
ax:
	p = bA
	q = bz
c:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
s:
	if uint32(l2) <= uint32(D) {
		goto t
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1+D))))
	if cH != 117 {
		t = D
		u = 10
		goto e
	}
	aJ = c + 2
	if uint32(l2) <= uint32(aJ) {
		goto t
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aJ))))
	cI = base.B2i32(T != 108)
	if T != 108 {
		goto ay
	}
	aK = 6
az:
	if T != 108 {
		goto aA
	}
	aL = l2
aB:
	if uint32(l2) <= uint32(E) {
		t = aL
		u = aK
		goto e
	}
	if T != 108 {
		t = aL
		u = aK
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1+E))))
	cJ = base.B2i32(aM == 108)
	if aM == 108 {
		goto aC
	}
	bw = 10
aD:
	if aM == 108 {
		goto aE
	}
	bx = E
aF:
	t = bx
	u = bw
e:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
u:
	bv = 1
	if bu&bv == 0 {
		goto aG
	}
	aH = aF
	aI = -1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	aB = 8
	br = 16
	cB = m.G0
	l = cB - br
	m.G0 = l
	aC = 4
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = bs << 1
	if uint32(aB) < uint32(bt) {
		goto aJ
	}
	aD = aB
aK:
	if uint32(aD) < uint32(aC) {
		goto aL
	}
	aE = aD
aM:
	Fn2967(m, l+aC, bs, cC, aE, aB, br)
	a = m.M
	cD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cD != 1 {
		goto aN
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Fn257(m, cE, cF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cy = m.G1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[61]))))
	if cz == 3 {
		goto aO
	}
	Fn2980(m)
	a = m.M
aO:
	cA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[62])))
	bq = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bq + 1
	if -1 < bq {
		goto aH
	}
	goto i
x:
	if ah != 93 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 1
	goto w
j:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
k:
	cv = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[63]))))
	if cw == 3 {
		goto aP
	}
	Fn2978(m)
	a = m.M
aP:
	cx = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[64])))
	bp = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bp + 1
	if bp <= -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ax != 0 {
		goto a
	}
	switch ay + -1 {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		goto a
	}
aS:
	if 9 < uint32(o) {
		goto j
	}
	if int32(1)<<(uint(o)%32)&888 == 0 {
		goto j
	}
	R = P
	ax = 0
	S = Q
	ay = o
	goto k
aT:
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + b2
	R = l1
	ax = b2
	S = 2
	ay = -1
	goto k
l:
	if l3&255 != 0 {
		goto aS
	}
	goto j
y:
	if F == 125 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	P = l1
	Q = l2
	av = j
	aw = F
	o = 17
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	P = l1
	Q = l2
	av = au
	aw = bo
	o = 4
	goto l
A:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	Fn2979(m, b+104, bi, b+68, b+36, b+24, l3, b)
	a = m.M
	goto a
aU:
	Fn194(m, 1, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 25769803777
	goto g
G:
	bn = c + 1
	if l2 != bn {
		c = bn
		goto E
	}
	goto n
f:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cu
	dk = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
O:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ct
	switch Z + 2 {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
aX:
	be = 2
	if am != be {
		goto aY
	}
	R = I
	ax = 1
	S = be
	ay = a8
	goto k
aZ:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	goto a
a0:
	bd = l1 + D
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bd+2))))
	if cf|cg<<16 != 7105653 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
a1:
	ce = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	if ce != 1702063201 {
		goto r
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	goto a
a2:
	bb = l1 + z
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+2))))
	if cb|cc<<16 != 6649202 {
		goto p
	}
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+116)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
M:
	aj = c + 1
	if uint32(l2) <= uint32(aj) {
		au = aj
		bo = g
		goto z
	}
	j = aj
a3:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+j))))
	ak = F + -9
	if 25 < uint32(ak) {
		goto y
	}
	if int32(1)<<(uint(ak)%32)&8388627 != 0 {
		goto a4
	}
	if ak != 25 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	e = b + 104
	s = b + 36
	a4 = 24
	b6 = m.G0
	d = b6 - 48
	m.G0 = d
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	G = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Fn2927(m, d+a4, a5, G, b7, b+a4, 0)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = db
	H = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if b8 != 1 {
		goto a5
	}
	dc = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = dd
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
B:
	m.G0 = d + 48
	a8 = -1
	h = *(*int32)(unsafe.Add(a, uint32(b)+116))
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a9 == a8 {
		goto aX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+120))
	P = I
	Q = am
	av = ca
	aw = h
	o = a9
	goto l
H:
	ag = c + 1
	if uint32(l2) <= uint32(ag) {
		ai = ag
		goto a6
	}
	r = ag
a7:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	a2 = ah + -9
	if 23 < uint32(a2) {
		goto x
	}
	if int32(1)<<(uint(a2)%32)&8388627 == 0 {
		goto x
	}
	a3 = r + 1
	if l2 != a3 {
		r = a3
		goto a7
	}
	ai = l2
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	if l3&255 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 12884901889
	goto a
N:
	Fn2927(m, b+104, l1, l2, c, b+24, base.B2i32(l3&255 == 2))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b4 != 0 {
		goto a8
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b5
	aF = ae
	i = ad
	bu = af
	goto u
K:
	ac = c + 4
	D = c + 1
	E = c + 3
	if uint32(E) < uint32(l2) {
		goto a0
	}
	goto s
J:
	ab = c + 5
	B = c + 1
	C = c + 4
	if uint32(C) < uint32(l2) {
		goto a1
	}
	goto r
L:
	aa = c + 4
	z = c + 1
	A = c + 3
	if uint32(A) < uint32(l2) {
		goto a2
	}
	goto p
a8:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if af != -1 {
		goto aZ
	}
	aF = ad
	i = a1
	bu = ae
	goto u
a9:
	au = l2
	bo = F
	goto z
a4:
	ba = j + 1
	if l2 != ba {
		j = ba
		goto a3
	}
	goto a9
a5:
	de = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = de
	df = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = df
	if uint32(G) <= uint32(H) {
		al = H
		goto C
	}
	n = H
ba:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+n))))
	switch b9 + -9 {
	case 0, 1, 4, 23:
		goto bb
	default:
	case 49:
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	a7 = n
bd:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a7
	goto B
bc:
	dg = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = dh
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = n + 1
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	a7 = al
	goto bd
be:
	al = G
	goto C
bb:
	a6 = n + 1
	if G != a6 {
		n = a6
		goto ba
	}
	goto be
aY:
	bf = 1
	if am&bf == 0 {
		goto bf
	}
	J = I
	K = -1
D:
	L = b + 12
	ao = 8
	ci = m.G0
	k = ci - 16
	m.G0 = k
	ap = 4
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	cj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bh = bg << 1
	if uint32(ao) < uint32(bh) {
		goto bg
	}
	aq = ao
bh:
	if uint32(aq) < uint32(ap) {
		goto bi
	}
	ar = aq
bj:
	Fn2967(m, k+ap, bg, cj, ar, ao, 32)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ck != 1 {
		goto bk
	}
	cl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn257(m, cl, cm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	if h == 0 {
		J = bf
		K = 0
		goto D
	}
	an = Fn252(m, h, 1)
	a = m.M
	if an == 0 {
		goto aU
	}
	if h == 0 {
		goto bl
	}
	base.MemoryCopy(m, an, I, h)
bl:
	J = an
	K = h
	goto D
bm:
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(as) < uint32(N) {
		goto bn
	}
	bl = as
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 6
	if l3&255 != 0 {
		goto bp
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	di = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
bq:
	if 4294967293 < uint32(K+-1) {
		goto a
	}
	m.Env.Free(m, J)
	a = m.M
	goto a
bg:
	aq = bh
	goto bh
bi:
	ar = ap
	goto bj
bk:
	cn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(L))) = ar
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cn
	m.G0 = k + 16
	goto bm
bn:
	co = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = as
br:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(co+O))))
	bj = bi + -9
	if 23 < uint32(bj) {
		goto A
	}
	if int32(1)<<(uint(bj)%32)&8388627 == 0 {
		goto A
	}
	bk = O + 1
	if N != bk {
		O = bk
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	bl = N
	goto bo
bp:
	cq = m.G1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[63]))))
	if cr == 3 {
		goto bs
	}
	Fn2978(m)
	a = m.M
bs:
	cs = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[64])))
	bm = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bm + 1
	if bm <= -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	Fn2936(m, b+84)
	a = m.M
	goto bq
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483646
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483644
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto a
aR:
	if S == 0 {
		goto a
	}
	m.Env.Free(m, R)
	a = m.M
	goto a
aQ:
	if S == 0 {
		goto a
	}
	m.Env.Free(m, R)
	a = m.M
	goto a
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967294
	Fn2979(m, b+104, ah, b+84, b+36, b+24, l3, b)
	a = m.M
	goto a
aJ:
	aD = bt
	goto aK
aL:
	aE = aC
	goto aM
aN:
	cG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG
	m.G0 = l + 16
	goto bt
bu:
	Fn194(m, 1, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if i == 0 {
		aH = bv
		aI = 0
		goto v
	}
	aG = Fn252(m, i, 1)
	a = m.M
	if aG == 0 {
		goto bu
	}
	if i == 0 {
		goto bv
	}
	base.MemoryCopy(m, aG, aF, i)
bv:
	aH = aG
	aI = i
	goto v
t:
	t = l2
	u = 6
	goto e
ay:
	aK = 10
	goto az
aA:
	aL = aJ
	goto aB
aC:
	bw = 6
	goto aD
aE:
	bx = ac
	goto aF
h:
	p = l2
	q = 6
	goto c
aq:
	aP = 10
	goto ar
as:
	aQ = aO
	goto at
au:
	bz = 6
	goto av
aw:
	bA = ab
	goto ax
q:
	v = l2
	w = 6
	goto d
ai:
	aT = 10
	goto aj
ak:
	aU = aS
	goto al
am:
	bB = 6
	goto an
ao:
	bC = aa
	goto ap
U:
	do = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dp
	if l3&255 != 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(bM) <= uint32(bL) {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	W = bL
bw:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+W))))
	bN = cZ + -9
	if 23 < uint32(bN) {
		goto bx
	}
	if int32(1)<<(uint(bN)%32)&8388627 != 0 {
		goto by
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = 85899345921
	Fn2977(m, b+48)
	a = m.M
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bO = b + 112
	dq = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dr
	goto g
by:
	aX = W + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	if bM != aX {
		W = aX
		goto bw
	}
	goto m
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW + -1
	if bW != 1 {
		goto b
	}
	Fn1269(m, f)
	a = m.M
	goto b
ab:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c3 < 1 {
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.Env.Free(m, c4)
	a = m.M
	goto b
aa:
	if aY == 0 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	m.Env.Free(m, c2)
	a = m.M
	goto b
Y:
	bS = aY ^ -2147483648
	goto Z
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, cQ, b, cR, bu, bv, cS, aS, bw, bx, Z, cT, aT, by, bz, aa int32
	var cU, cV, cW, cX, bA, aU, T, cY, bB, cZ, bC, c0, x, bD, c1, c2 int32
	var bE, bF, bG, bH, bI, p, ar, bJ, aV, bK, aW, G, z, c, j, o int32
	var k, y, r, l, q, A, B, C, bL, c3, c4, D, E, f, g, h int32
	var bM, aX, as, bN, c5, c6, c7, c8, at, bO, c9, bP, n, da, db, bQ int32
	var bR, au, dc, bS, bT, bU, av, aw, aY, aZ, s, ax, dd, ab, bV, de int32
	var df, a0, ay, dg, H, a1, bW, dh, bX, a2, di, dj, dk, dl, dm, a3 int32
	var ac, bY, bZ, az, aA, b0, a4, dn, I, a5, b1, do, b2, a6, dp, dq int32
	var dr, ds, dt, aB, U, b3, du, aC, aD, dv, J, b4, dw, b5, a7, dx int32
	var dy, dz, dA, b6, a8, aE, b7, ad, b8, dB, aF, b9, dC, a9, ca, cb int32
	var cc, dD, dE, dF, dG, dH, ba, bb, bc, bd, be, d, bf, i, F, e int32
	var cd, ce, dI, dJ, cf, cg, V, W, dK, aG, aH, aI, aJ, ch, ci, cj int32
	var ck, K, ae, dL, dM, dN, dO, dP, cl, cm, dQ, aK, cn, dR, bg, dS int32
	var co, aL, cp, cq, L, bh, cr, dT, af, dU, aM, dV, N, bi, cs, bj int32
	var ct, dW, cu, bk, bl, dX, dY, dZ, d0, d1, d2, bm, bn, cv, bo, cw int32
	var bp, cx, aN, aO, cy, bq, d3, O, br, cz, d4, cA, bs, d5, d6, d7 int32
	var d8, d9, aP, X, cB, aQ, cC, cD, cE, aR, bt, ag, ah, ai, ea, eb int32
	var cF, cG, P, Q, R, S, ec, ed, cH, cI, aj, ak, al, am, ee, t int32
	var u, v, w, cJ, cK, cL, cM, cN, cO, an, ao, ap, aq, cP int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO int64
	Y = 0
	cQ = m.G0
	b = cQ - 336
	m.G0 = b
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if bu == 2 {
		goto z
	}
	bv = bu
A:
	if bv&1 != 0 {
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cS == -2147483641 {
		goto h
	}
	aS = m.Env.Malloc(m, int32(72))
	a = m.M
	if aS == 0 {
		goto C
	}
	bw = b + 144
	Fn2181(m, bw, l2)
	a = m.M
	bx = b + 216
	Fn2182(m, bx, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = -1
	Z = m.G1
	ef = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ej
	base.MemoryCopy(m, aS, bx, int32(72))
	cP = aS
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cP
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
E:
	m.G0 = b + 336
	return
i:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	T = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 34359738368
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if aU != 0 {
		goto G
	}
	bE = -2
	bF = aU
	bG = T
	bH = Y
	bI = Y
H:
	p = b + 304
	ar = 8
	bJ = cW + ar
	aV = T + aU<<5
	bK = b + 132
	aW = 0
	G = b + 272
	z = bE
	c = bF
	j = aW
	o = aW
	k = bG
	y = bH
	r = bI
	l = ar
	q = ar
	A = Y
	B = Y
	C = Y
a:
	bL = base.B2i32(k == aV)
	if bL == 0 {
		goto I
	}
	D = aV
	E = -2
	f = A
	g = B
	h = C
J:
	if z != -2 {
		goto K
	}
	if j != 0 {
		V = j
		W = l
		goto c
	}
	if c0 == 0 {
		goto L
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bM) < uint32(bC) {
		goto M
	}
L:
	aX = m.Env.PyFrozenDict_New(m, x)
	a = m.M
	if aX != 0 {
		goto N
	}
	as = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if as == 0 {
		goto O
	}
	bN = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[3])))
	if c6 == 2 {
		goto P
	}
	Fn187(m, b+335)
	a = m.M
P:
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[4])))
	if c5 == c8 {
		goto Q
	}
	at = b + 296
	bO = 0
	c9 = m.G0
	bP = 48
	n = c9 - bP
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bO)
	*(*uint8)(unsafe.Add(a, uint32(n)+36)) = uint8(bO)
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+47)) = uint8(da)
	Fn3039(m, n+36, n+47)
	a = m.M
	ep = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = er
	es = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(at))) = es
	m.G0 = n + bP
	cc = bN
R:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	t = 1
	u = cc
	v = dD
	w = dE
b:
	Fn1266(m, b+4)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cJ {
		an = t
		ao = u
		ap = v
		aq = w
		goto e
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cK
	if cK != 0 {
		an = t
		ao = u
		ap = v
		aq = w
		goto e
	}
	cL = t
	cM = u
	cN = v
	cO = w
S:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	an = cL
	ao = cM
	ap = cN
	aq = cO
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0))) = an
	eM = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eO
	goto E
T:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if cU != 2 {
		goto i
	}
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(cV)
	goto i
B:
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cT == -2147483641 {
		goto h
	}
	aT = m.Env.Malloc(m, int32(72))
	a = m.M
	if aT == 0 {
		goto T
	}
	by = b + 144
	Fn2181(m, by, l2)
	a = m.M
	bz = b + 216
	Fn2182(m, bz, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = -1
	aa = m.G1
	ek = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = el
	em = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = em
	en = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eo
	base.MemoryCopy(m, aT, bz, int32(72))
	cP = aT
	goto D
z:
	bv = cR
	goto A
F:
	ee = m.G1
	Fn167(m, ee+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	c1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bE = -1
	bF = c2
	bG = T + 32
	bH = T + 16
	bI = c1
	goto H
I:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	D = k + 32
	E = -1
	f = k + 16
	g = c3
	h = c4
	goto J
d:
	z = E
	c = h
	j = aj
	o = ak
	k = D
	y = f
	r = g
	l = al
	q = am
	A = f
	B = g
	C = h
	goto a
j:
	switch L {
	case 0:
		goto U
	default:
	case 2:
		goto V
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(p))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eL
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if e == 0 {
		t = L
		u = ai
		v = ag
		w = ah
		goto b
	}
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[0])))
	if 0 < eb {
		goto W
	}
	Fn224(m, e)
	a = m.M
	t = L
	u = ai
	v = ag
	w = ah
	goto b
X:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cq = 1
	t = 0
	u = cq
	v = cq
	w = cp
	goto b
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if e == 0 {
		goto Z
	}
	Fn544(m, b+216, x, e, ae)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if dL == 0 {
		goto aa
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(p))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eH
	dM = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+224))
	t = 1
	u = c
	v = dM
	w = dN
	goto b
ab:
	Fn1871(m, b+72, bJ, y, l3)
	a = m.M
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ck != -1 {
		L = ck
		bh = cj
		goto j
	}
	K = cj
	goto l
m:
	ch = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ch {
		an = aG
		ao = aH
		ap = aI
		aq = aJ
		goto e
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ci
	if ci != 0 {
		an = aG
		ao = aH
		ap = aI
		aq = aJ
		goto e
	}
	cL = aG
	cM = aH
	cN = aI
	cO = aJ
	goto S
c:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = 0
	aH = dK
	aI = V
	aJ = W
	goto m
n:
	if k == aV {
		goto ac
	}
	cd = 0
ad:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cd)
	if cY&1 != 0 {
		goto ae
	}
	Fn1871(m, b+72, bJ, y, l3)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ce == -1 {
		K = bf
		goto l
	}
	L = ce
	bh = bf
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	Fn1885(m, b+56)
	a = m.M
	d = ba
	bf = bb
	i = bc
	F = bd
	e = 0
	goto n
af:
	ba = bU
	bb = aw
	bc = aY
	bd = aZ
	be = s + 72
	goto f
ag:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn193(m, as)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn1259(m, b+16)
	a = m.M
	aj = j
	ak = o
	al = l
	am = q
	goto d
an:
	eC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(p))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = eE
	dF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = bQ
	u = dH
	v = dF
	w = dG
	goto b
N:
	Fn1266(m, b+4)
	a = m.M
	aG = -1
	aH = aX
	aI = j
	aJ = l
	goto m
O:
	Fn189(m, b+296)
	a = m.M
	cc = aX
	goto R
M:
	aF = m.Env.Malloc(m, int32(10))
	a = m.M
	if aF == 0 {
		goto ah
	}
	b9 = m.G1
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(b9)+uint32(_consts[70]))))
	*(*uint16)(unsafe.Add(a, uint32(aF)+8)) = uint16(dC)
	eB = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(aF))) = eB
	a9 = m.Env.Malloc(m, int32(72))
	a = m.M
	if a9 == 0 {
		goto ag
	}
	ca = b + 144
	Fn2181(m, ca, l2)
	a = m.M
	cb = b + 216
	Fn2182(m, cb, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 45097156633
	base.MemoryCopy(m, a9, cb, int32(72))
	cp = a9
	goto k
K:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(db)
	Fn2214(m, b+16, cX+ar, r, c, l3)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch bQ + 1 {
	case 0:
	case 1:
		goto ao
	default:
		goto an
	case 3:
		goto am
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = j
	bf = o
	i = l
	F = q
	e = dB
	goto n
ao:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	bS = bR * 72
	bT = au + bS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	if bR == 0 {
		ba = j
		bb = o
		bc = l
		bd = q
		be = au
		goto f
	}
	bU = j
	av = 0
	aw = o
	aY = l
	aZ = q
ap:
	s = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if ax == -2 {
		goto af
	}
	et = *(*int64)(unsafe.Add(a, uint32(s+60)))
	*(*int64)(unsafe.Add(a, uint32(bK))) = et
	dd = *(*int32)(unsafe.Add(a, uint32(s+68)))
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	eu = *(*int64)(unsafe.Add(a, uint32(s)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(s)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(s)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(s)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	ab = m.Env.Malloc(m, int32(5))
	a = m.M
	if ab == 0 {
		goto al
	}
	bV = m.G1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(ab)+4)) = uint8(de)
	df = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(ab))) = df
	if ax == -1 {
		goto aq
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 != ax {
		goto o
	}
	ay = b + 128
	dg = m.G0
	H = dg - 16
	m.G0 = H
	a1 = 4
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	dh = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bX = bW << 1
	if uint32(a1) < uint32(bX) {
		goto ar
	}
	a2 = a1
as:
	Fn259(m, H+a1, bW, dh, a2, 8, 16)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if di != 1 {
		goto at
	}
	dj = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, dj, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ba = ad
	bb = ad
	bc = a8
	bd = aE
	be = bT
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	bZ = 72
	base.MemoryCopy(m, b+216, b+bZ, bZ)
	if c != 0 {
		goto av
	}
	aA = 1
q:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if b0 == -1 {
		goto aw
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if a4 != b0 {
		goto r
	}
	dn = m.G0
	I = dn - 16
	m.G0 = I
	a5 = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	do = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b2 = b1 << 1
	if uint32(a5) < uint32(b2) {
		goto ax
	}
	a6 = a5
ay:
	Fn259(m, I+a5, b1, do, a6, 8, 16)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dp != 1 {
		goto az
	}
	dq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(I)+12))
	Fn257(m, dq, dr)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ac = m.Env.Malloc(m, int32(48))
	a = m.M
	if ac == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(ac))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 3
	bY = 1
	goto p
o:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	a3 = dm + a0<<4
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(a3))) = 21474836480
	bY = a0 + 1
	goto p
ar:
	a2 = bX
	goto as
at:
	dl = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = dl
	m.G0 = H + 16
	goto o
av:
	az = m.Env.Malloc(m, c)
	a = m.M
	if az == 0 {
		goto aj
	}
	if c == 0 {
		aA = az
		goto q
	}
	base.MemoryCopy(m, az, r, c)
	aA = az
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b3
	base.MemoryCopy(m, b+144, b+216, int32(72))
	du = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aw != du {
		a8 = aY
		aE = aZ
		goto t
	}
	aC = 4
	aD = b + aC
	dv = m.G0
	J = dv - 16
	m.G0 = J
	b4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	dw = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	b5 = b4 << 1
	if uint32(aC) < uint32(b5) {
		goto aA
	}
	a7 = aC
aB:
	Fn259(m, J+aC, b4, dw, a7, 8, 72)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if dx != 1 {
		goto aC
	}
	dy = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn257(m, dy, dz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	U = m.Env.Malloc(m, int32(48))
	a = m.M
	if U == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	b3 = 1
	goto s
r:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aB = dt + a4<<4
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	b3 = a4 + 1
	goto s
ax:
	a6 = b2
	goto ay
az:
	ds = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ds
	m.G0 = I + 16
	goto r
t:
	b7 = 72
	base.MemoryCopy(m, aE+o*72+av, b+144, b7)
	ad = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	b8 = av + b7
	if bS != b8 {
		bU = ad
		av = b8
		aw = ad
		aY = a8
		aZ = aE
		goto ap
	}
	goto au
aD:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = b6
	aE = b6
	goto t
aA:
	a7 = b5
	goto aB
aC:
	dA = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(aD))) = a7
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = dA
	m.G0 = J + 16
	goto aD
ac:
	cd = bD
	goto ad
ae:
	if d == 0 {
		goto ab
	}
	if e == 0 {
		V = d
		W = i
		goto c
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[0])))
	if !(0 < dJ) {
		Fn224(m, e)
		a = m.M
		V = d
		W = i
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		V = d
		W = i
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		V = d
		W = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = d
	W = i
	goto c
aa:
	if cZ == 0 {
		z = E
		c = h
		j = d
		o = K
		k = D
		y = f
		r = g
		l = i
		q = F
		A = f
		B = g
		C = h
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(dQ) <= uint32(bB) {
		z = E
		c = h
		j = d
		o = K
		k = D
		y = f
		r = g
		l = i
		q = F
		A = f
		B = g
		C = h
		goto a
	}
	aK = m.Env.Malloc(m, int32(10))
	a = m.M
	if aK == 0 {
		goto Y
	}
	cn = m.G1
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+uint32(_consts[70]))))
	*(*uint16)(unsafe.Add(a, uint32(aK)+8)) = uint16(dR)
	eI = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(aK))) = eI
	bg = m.Env.Malloc(m, int32(72))
	a = m.M
	if bg == 0 {
		goto X
	}
	dS = m.G0
	co = 16
	aL = dS - co
	m.G0 = aL
	Fn2181(m, aL, l2)
	a = m.M
	Fn2182(m, b+216, aL)
	a = m.M
	m.G0 = aL + co
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 2147483674
	base.MemoryCopy(m, bg, b+216, int32(72))
	cp = bg
	goto k
Z:
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[0])))
	if !(0 < dP) {
		Fn224(m, ae)
		a = m.M
		aj = d
		ak = K
		al = i
		am = F
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		z = E
		c = h
		j = d
		o = K
		k = D
		y = f
		r = g
		l = i
		q = F
		A = f
		B = g
		C = h
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		z = E
		c = h
		j = d
		o = K
		k = D
		y = f
		r = g
		l = i
		q = F
		A = f
		B = g
		C = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	aj = d
	ak = K
	al = i
	am = F
	goto d
g:
	if e == 0 {
		z = E
		c = h
		j = P
		o = Q
		k = D
		y = f
		r = g
		l = R
		q = S
		A = f
		B = g
		C = h
		goto a
	}
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[0])))
	if 0 < ed {
		goto aE
	}
	Fn224(m, e)
	a = m.M
	aj = P
	ak = Q
	al = R
	am = S
	goto d
aF:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn1259(m, b+72)
	a = m.M
	P = d
	Q = bh
	R = i
	S = F
	goto g
U:
	if base.B2i32(bD&255 != aW)&bL != 0 {
		goto aH
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(af) <= uint32(dU-d) {
		goto aI
	}
	aM = b + 4
	dV = m.G0
	N = dV - 16
	m.G0 = N
	bi = af + d
	if uint32(af) <= uint32(bi) {
		goto aJ
	}
	cs = 0
	Fn257(m, cs, cs)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn1266(m, b+72|4)
	a = m.M
	P = d
	Q = bh
	R = i
	S = F
	goto g
u:
	if dT == 0 {
		goto aK
	}
	m.Env.Free(m, cr)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	P = aR
	Q = aR
	R = bt
	S = bt
	goto g
v:
	cv = 72
	bo = cr
	cw = bm
	bp = bn + bm*cv
	cx = af * cv
aL:
	base.MemoryCopy(m, b+216, bo, int32(72))
	if c != 0 {
		goto aM
	}
	aO = 1
w:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if cy == -1 {
		goto aN
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if bq != cy {
		goto x
	}
	d3 = m.G0
	O = d3 - 16
	m.G0 = O
	br = 4
	cz = *(*int32)(unsafe.Add(a, uint32(G)))
	d4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cA = cz << 1
	if uint32(br) < uint32(cA) {
		goto aO
	}
	bs = br
aP:
	Fn259(m, O+br, cz, d4, bs, 8, 16)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if d5 != 1 {
		goto aQ
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Fn257(m, d6, d7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	if af == 0 {
		aR = d
		bt = i
		goto u
	}
	bm = d
	bn = i
	goto v
aR:
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bm = d2
	bn = d1
	goto v
aJ:
	bj = 4
	ct = *(*int32)(unsafe.Add(a, uint32(aM)))
	dW = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	cu = ct << 1
	if uint32(bi) < uint32(cu) {
		goto aS
	}
	bk = bi
aT:
	if uint32(bk) < uint32(bj) {
		goto aU
	}
	bl = bk
aV:
	Fn259(m, N+bj, ct, dW, bl, 8, 72)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if dX != 1 {
		goto aW
	}
	dY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, dY, dZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bk = cu
	goto aT
aU:
	bl = bj
	goto aV
aW:
	d0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bl
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = d0
	m.G0 = N + 16
	goto aR
aX:
	aR = cD
	bt = bn
	goto u
aM:
	aN = m.Env.Malloc(m, c)
	a = m.M
	if aN == 0 {
		goto aG
	}
	if c == 0 {
		aO = aN
		goto w
	}
	base.MemoryCopy(m, aN, r, c)
	aO = aN
	goto w
y:
	aQ = 72
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cB
	cC = b + 144
	base.MemoryCopy(m, cC, b+216, aQ)
	base.MemoryCopy(m, bp, cC, aQ)
	cD = cw + 1
	cE = cx + -72
	if cE != 0 {
		bo = bo + aQ
		cw = cD
		bp = bp + aQ
		cx = cE
		goto aL
	}
	goto aX
aN:
	X = m.Env.Malloc(m, int32(48))
	a = m.M
	if X == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 3
	cB = 1
	goto y
x:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aP = d9 + bq<<4
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	cB = bq + 1
	goto y
aO:
	bs = cA
	goto aP
aQ:
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d8
	m.G0 = O + 16
	goto x
W:
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cF {
		t = L
		u = ai
		v = ag
		w = ah
		goto b
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cG
	if cG != 0 {
		t = L
		u = ai
		v = ag
		w = ah
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = L
	u = ai
	v = ag
	w = ah
	goto b
aE:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cH {
		z = E
		c = h
		j = P
		o = Q
		k = D
		y = f
		r = g
		l = R
		q = S
		A = f
		B = g
		C = h
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cI
	if cI != 0 {
		z = E
		c = h
		j = P
		o = Q
		k = D
		y = f
		r = g
		l = R
		q = S
		A = f
		B = g
		C = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aj = P
	ak = Q
	al = R
	am = S
	goto d
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b4, b, d, ah, ai, k, b5, aj, ak, al, b6, b7, am, an, b8, b9 int32
	var h, ao, ap, aq, ar, I, as, at, J, ca, cb, cc, cd, c, p, q int32
	var au, av, aw, ax, r, ce, cf, cg, ch, ci, g, ay, cj, ck, K, cl int32
	var az, aA, aB, aC, aD, cm, aE, aF, s, cn, co, cp, t, cq, u, L int32
	var v, l, cr, aG, aH, w, aI, aJ, aK, x, y, z, cs, ct, cu, cv int32
	var A, B, aL, C, cw, cx, cy, cz, N, cA, aM, aN, aO, aP, cB, cC int32
	var aQ, aR, aS, aT, D, cD, cE, E, cF, F, cG, cH, cI, cJ, cK, cL int32
	var cM, i, e, aU, cN, O, P, Q, R, aV, aW, aX, S, T, U, V int32
	var aY, aZ, W, n, j, f, a0, cO, X, Y, Z, aa, a1, a2, a3, ab int32
	var ac, ad, ae, a4, a5, af, o, cP, G, cQ, cR, cS, cT, cU, cV, cW int32
	var H, cX, cY, cZ, c0, c1, c2, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf int32
	var c3, bg, bh, bi, bj, bk, c4, bl, c5, c6, c7, c8, c9, bm, bn, bo int64
	var bp, bq, br, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, do, bE, bF int64
	var bG, ag, dp, bH, bI, bJ, dq, dr, bK, bL, bM, bN, ds, dt, du, dv int64
	var bO, bP, bQ, bR, dw, dx, dy, dz, bS, bT, bU, bV, dA, dB, dC, dD int64
	var bW, bX, bY, bZ, dE, dF, dG, dH, b0, b1, b2, b3, dI, dJ, dK, dL int64
	b4 = m.G0
	b = b4 - 288
	m.G0 = b
	if l2 != 1 {
		goto u
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ah {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ah + 1
w:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	ai = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c3
	k = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bg
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ai
	aq = d
	ar = k + 60408
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 4294967296
	I = b + 48 | 4
	as = ar
	at = 0
y:
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l0))) = at
	c6 = *(*int64)(unsafe.Add(a, uint32(I)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = c7
	J = b + 69
	c8 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(l0)+21)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+29)) = c9
	ca = *(*int32)(unsafe.Add(a, uint32(J)+15))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ca
a:
	m.G0 = b + 288
	return
o:
	c = *(*int32)(unsafe.Add(a, uint32(b)+224))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+236)))
	if 1 < uint32(p) {
		goto z
	}
	q = 0
A:
	switch q {
	default:
	case 1:
		goto B
	case 2:
		goto C
	}
	if 2 <= uint32(p) {
		goto f
	}
	ax = 1
	if p&ax != 0 {
		goto D
	}
	r = -1
E:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cf = *(*int32)(unsafe.Add(a, uint32(b)+232))
	Fn1344(m, b+240, c*r, ce*r, cf*r)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cg != 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+244))
	g = ch
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	if ay == 255 {
		goto j
	}
	Fn475(m, b+152, b+224)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cj == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	de = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dl
	ck = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ck
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	switch q {
	case 0:
		goto a
	case 1:
		goto I
	default:
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto a
	}
q:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
J:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bn
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bn
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if cc != 2 {
		goto o
	}
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(cd)
	goto o
u:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	Fn1263(m, b+240, l3)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+244))
	al = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if al != -1 {
		b6 = *(*int32)(unsafe.Add(a, uint32(b)+276))
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
		c4 = *(*int64)(unsafe.Add(a, uint32(b)+268))
		*(*int64)(unsafe.Add(a, uint32(b)+76)) = c4
		bl = *(*int64)(unsafe.Add(a, uint32(b)+260))
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = bl
		c5 = *(*int64)(unsafe.Add(a, uint32(b)+252))
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = c5
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
		I = b + 48 | 4
		as = base.I32_wrap_i64(bl)
		at = al
		goto y
	}
	Fn1771(m, b+240, ak, aj, b5)
	a = m.M
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+252)))
	if b7 != 2 {
		goto K
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	an = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(an+601200+am<<2)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(am+(an+491044)))))
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < ao {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao + 1
L:
	ap = -1
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b9
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b8
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = -2147483566
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	aq = h
	ar = l3
	goto x
f:
	g = c
	goto G
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	goto f
C:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= av {
		goto f
	}
	aw = av
	goto r
B:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au < 1073741824 {
		aw = au
		goto r
	}
	goto f
z:
	q = p + -1
	goto A
D:
	r = ax
	goto E
F:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = br
	da = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bq
	db = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bp
	dc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bo
	dd = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dd
	ci = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ci
	goto a
s:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
M:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto a
	}
	goto s
N:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd == 0 {
		goto s
	}
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if cW != 0 {
		goto P
	}
	H = -1
Q:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn1344(m, b+240, H*cX, H*cY, cZ*H)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if c0 != 1 {
		goto R
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = b3
	dI = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = b2
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = b1
	dK = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = b0
	dL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dL
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c1
	Fn981(m, b+148)
	a = m.M
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if cP != 0 {
		goto T
	}
	G = -1
U:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn1344(m, b+240, G*cQ, G*cR, cS*G)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cT != 1 {
		goto V
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bZ
	dE = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bY
	dF = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bX
	dG = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bW
	dH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dH
	cU = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cU
	Fn981(m, b+148)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	switch q {
	case 0:
		goto a
	case 1:
		goto N
	default:
		goto M
	}
H:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+164))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dn
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if K == 2 {
		goto t
	}
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+92)))
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+88)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if cl != 0 {
		goto W
	}
	bu = bt*-86400 - bs
	bv = bu
	bw = bu >> 63
	az = -1
X:
	bx = 0
	m.Env.X__multi3(m, b+32, bv, bw, int64(1000000), bx)
	a = m.M
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = base.I64_extend_i32_u(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = base.I64_extend_i32_u(aC)
	if K&aA != 0 {
		goto Y
	}
	bA = bz*-86400 - by
	bB = bA >> 63
	bC = bA
	aD = -1
Z:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+32))
	do = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bE = 0
	m.Env.X__multi3(m, b+16, bC, bB, int64(1000000), bE)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = base.I64_extend_i32_s(aE * aD)
	ag = bF + bG
	dp = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bH = dp + bG>>63 + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(bF)))
	if ag|bH == bE {
		goto aa
	}
	bI = base.I64_extend_i32_s(cm * az)
	bJ = bD + bI
	m.Env.X__modti3(m, b, bJ, do+bI>>63+base.I64_extend_i32_u(base.B2i32(uint64(bJ) < uint64(bD))), ag, bH)
	a = m.M
	dq = *(*int64)(unsafe.Add(a, uint32(b)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if dq|dr == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	aF = 1
	if K&aF != 0 {
		goto ab
	}
	s = -1
ac:
	Fn1344(m, b+240, s*aC, s*aB, aE*s)
	a = m.M
	cn = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cn != 1 {
		goto ad
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bN
	ds = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bM
	dt = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bL
	du = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bK
	dv = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dv
	co = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = co
	Fn981(m, b+192)
	a = m.M
	goto b
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if N == 2 {
		goto g
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if cA != 0 {
		goto ae
	}
	if N&1 != 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aM == aN {
		goto af
	}
	D = base.B2i32(uint32(aM) < uint32(aN))
k:
	if D == 0 {
		goto h
	}
g:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if cM == 2 {
		goto ag
	}
	i = b + 88
	e = l1 + 48
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if cN != 0 {
		goto ah
	}
	if aU&1 != 0 {
		W = 255
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if O == P {
		goto ai
	}
	n = base.B2i32(uint32(P) < uint32(O)) - base.B2i32(uint32(O) < uint32(P))
d:
	if base.I32_extend8_s(n) < 0 {
		goto S
	}
ag:
	if ay == 2 {
		goto j
	}
	j = b + 88
	f = l1 + 64
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if cO != 0 {
		goto aj
	}
	if a0&1 != 0 {
		af = 255
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if X == Y {
		goto ak
	}
	o = base.B2i32(uint32(Y) < uint32(X)) - base.B2i32(uint32(X) < uint32(Y))
e:
	if base.I32_extend8_s(o) < 1 {
		goto O
	}
	goto j
i:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	aL = 1
	if t&aL != 0 {
		goto al
	}
	C = -1
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn1344(m, b+240, C*A, C*cw, B*C)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cx != 1 {
		goto an
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bR
	dw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bQ
	dx = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bP
	dy = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bO
	dz = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dz
	cy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cy
	Fn981(m, b+148)
	a = m.M
	goto b
ao:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(cv) <= uint32(w) {
		goto c
	}
	A = l
	B = w
	goto i
aa:
	ct = m.G1
	cu = m.G1
	Fn217(m, cu+76458, 115, ct+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if t == 2 {
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if cq != 0 {
		goto ap
	}
	if t&1 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == v {
		goto aq
	}
	x = L
	y = u
	z = base.B2i32(uint32(L) <= uint32(v))
n:
	if z == 0 {
		A = x
		B = y
		goto i
	}
	goto c
W:
	bv = bt*86400 + bs
	bw = 0
	az = 1
	goto X
Y:
	bB = bx
	bC = bz*86400 + by
	aD = aA
	goto Z
ab:
	s = aF
	goto ac
ad:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2065(m, b+252, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -2147483625
	Fn1265(m, l0, b+240, g)
	a = m.M
	goto b
ar:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(u) <= uint32(cs) {
		goto c
	}
	A = v
	B = u
	goto i
as:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == l {
		goto at
	}
	x = l
	y = w
	z = base.B2i32(uint32(aI) <= uint32(l))
	goto n
aq:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aG == aH {
		goto ar
	}
	x = v
	y = u
	z = base.B2i32(uint32(aG) <= uint32(aH))
	goto n
ap:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&1 != 0 {
		goto as
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = l
	B = cr
	goto i
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aJ == aK {
		goto ao
	}
	x = l
	y = w
	z = base.B2i32(uint32(aJ) <= uint32(aK))
	goto n
al:
	C = aL
	goto am
an:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2065(m, b+116, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -2147483626
	Fn1265(m, l0, b+104, g)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	E = l1 + 32
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+12)))
	if cF != 0 {
		goto au
	}
	F = -1
av:
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	cH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Fn1344(m, b+240, F*cG, F*cH, cI*F)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if cJ != 1 {
		goto aw
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bV
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = bV
	dA = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = bU
	dB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = bT
	dC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = bS
	dD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dD
	cK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cK
	Fn981(m, b+148)
	a = m.M
	goto b
ax:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(cD) < uint32(cE) {
		goto g
	}
	goto h
ae:
	if N&1 == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aQ == aR {
		goto ay
	}
	D = base.B2i32(uint32(aQ) < uint32(aR))
	goto k
af:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO != aP {
		D = base.B2i32(uint32(aO) < uint32(aP))
		goto k
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(cB) < uint32(cC) {
		goto g
	}
	goto h
ay:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aS == aT {
		goto ax
	}
	D = base.B2i32(uint32(aS) < uint32(aT))
	goto k
au:
	F = 1
	goto av
aw:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2065(m, b+116, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -2147483627
	Fn1265(m, l0, b+104, g)
	a = m.M
	goto b
l:
	n = W
	goto d
ah:
	aX = 1
	if aU&aX == 0 {
		W = aX
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if S == T {
		goto az
	}
	n = base.B2i32(uint32(T) < uint32(S)) - base.B2i32(uint32(S) < uint32(T))
	goto d
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q != R {
		n = base.B2i32(uint32(R) < uint32(Q)) - base.B2i32(uint32(Q) < uint32(R))
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = base.B2i32(uint32(aW) < uint32(aV)) - base.B2i32(uint32(aV) < uint32(aW))
	goto l
az:
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if U != V {
		n = base.B2i32(uint32(V) < uint32(U)) - base.B2i32(uint32(U) < uint32(V))
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = base.B2i32(uint32(aZ) < uint32(aY)) - base.B2i32(uint32(aY) < uint32(aZ))
	goto d
m:
	o = af
	goto e
aj:
	a3 = 1
	if a0&a3 == 0 {
		af = a3
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ab == ac {
		goto aA
	}
	o = base.B2i32(uint32(ac) < uint32(ab)) - base.B2i32(uint32(ab) < uint32(ac))
	goto e
ak:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Z != aa {
		o = base.B2i32(uint32(aa) < uint32(Z)) - base.B2i32(uint32(Z) < uint32(aa))
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = base.B2i32(uint32(a2) < uint32(a1)) - base.B2i32(uint32(a1) < uint32(a2))
	goto m
aA:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad != ae {
		o = base.B2i32(uint32(ae) < uint32(ad)) - base.B2i32(uint32(ad) < uint32(ae))
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = base.B2i32(uint32(a5) < uint32(a4)) - base.B2i32(uint32(a4) < uint32(a5))
	goto e
T:
	G = 1
	goto U
V:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2065(m, b+116, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -2147483628
	Fn1265(m, l0, b+104, g)
	a = m.M
	goto b
P:
	H = 1
	goto Q
R:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	Fn2065(m, b+116, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -2147483629
	Fn1265(m, l0, b+104, g)
	a = m.M
	goto b
I:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn2718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, c0, b, c1, g, k, q, c2, w, z, aN, c3, c4, c5, l, Y int32
	var p, bi, bj, aO, c6, x, c7, c8, bk, c9, da, db, bl, dc, dd, bm int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, bn, dq, dr, ds int32
	var dt, h, j, Z, n, aj, du, dv, dw, bo, A, dx, dy, bp, aP, bq int32
	var br, bs, ak, U, dz, dA, dB, bt, dC, dD, bu, B, dE, dF, bv, dG int32
	var dH, bw, C, dI, dJ, D, V, bx, W, dK, by, bz, bA, bB, bC, bD int32
	var P, aQ, s, aR, al, bE, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, bF, E, dX, dY, bG, dZ, d0, bH, F, d1, d2, am, d3, an int32
	var d4, c, d5, d6, d7, d8, d9, ea, eb, bI, ec, ed, bJ, G, ee, ef int32
	var ao, eg, ap, eh, d, ei, ej, ek, el, em, en, eo, aq, ep, eq, aS int32
	var r, ar, aa, aT, er, es, bK, bL, et, o, Q, t, bM, bN, as, aU int32
	var ab, aV, bO, aW, eu, aX, bP, bQ, aY, aZ, bR, bS, ac, a0, a1, a2 int32
	var bT, a3, bU, bV, bW, bX, ev, ew, bY, H, ex, ey, at, au, av, aw int32
	var ax, ay, bZ, R, S, ez, eA, b0, b1, a4, b2, b3, eB, eC, eD, eE int32
	var ad, eF, eG, eH, eI, az, b4, ae, b5, a5, eJ, b6, eK, eL, aA, aB int32
	var b7, af, eM, b8, a6, eN, ag, eO, b9, ca, cb, cc, eP, eQ, eR, eS int32
	var eT, cd, ce, eU, eV, cf, I, eW, eX, cg, eY, eZ, ch, J, e0, e1 int32
	var ci, e2, e3, cj, e4, e5, ck, K, cl, a7, a8, e6, e7, cm, L, e8 int32
	var e9, cn, a9, fa, fb, co, N, fc, fd, cp, ba, cq, bb, cr, X, y int32
	var fe, aC, ff, e, fg, fh, fi, fj, fk, fl, fm, bc, fn, u, cs, ct int32
	var fo, fp, fq, i, aD, fr, aE, fs, f, ft, fu, fv, fw, fx, fy, fz int32
	var bd, ah, be, aF, cu, cv, cw, bf, aG, cx, cy, cz, cA, cB, cC, aH int64
	var cD, cE, cF, aI, cG, cH, v, cI, cJ, cK, cL, ai, bg, aJ, cM, cN int64
	var bh, cO, cP, cQ, T, O, cR, cS, cT, cU, aK, cV, cW, cX, aL, cY int64
	var cZ int64
	_ = du
	aM = 0
	c0 = m.G0
	b = c0 - 48
	m.G0 = b
	c1 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c2 = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, c1+68949, 17)
	a = m.M
	if c2 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = w + 2
	aN = m.G2
	bd = 32
	ah = base.I64_extend_i32_u(aN+39) << (uint(bd) % 64)
	be = base.I64_extend_i32_u(b + 20)
	aF = ah | be
	cu = base.I64_extend_i32_u(aN+335) << (uint(bd) % 64)
	cv = base.I64_extend_i32_u(b + 12)
	cw = cu | cv
	bf = base.I64_extend_i32_u(aN+32) << (uint(bd) % 64)
	aG = bf | be
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	cx = bf
	p = 0
	bi = aM
	bj = aM
	aO = aM
u:
	if l != p {
		goto v
	}
	c6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(c6+336)<<32 | base.I64_extend_i32_u(l0+324)
	x = 1
	c7 = m.G1
	c8 = Fn421(m, g, k, c7+38772, b+24)
	a = m.M
	if c8 != 0 {
		i = x
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(bk != 0))
	c9 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(c9+94)<<32 | be
	da = m.G1
	db = Fn421(m, g, k, da+38603, b+24)
	a = m.M
	if db != 0 {
		i = x
		goto a
	}
	bl = 24
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(l0+bl)
	dc = m.G1
	dd = Fn2721(m, g, k, dc+38721, b+bl)
	a = m.M
	if dd != 0 {
		i = x
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	de = m.G1
	df = Fn2721(m, g, k, de+38700, b+24)
	a = m.M
	if df != 0 {
		i = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(l0+300)
	dg = m.G1
	dh = Fn2721(m, g, k, dg+38641, b+24)
	a = m.M
	if dh != 0 {
		i = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(l0+304)
	di = m.G1
	dj = Fn2721(m, g, k, di+38671, b+24)
	a = m.M
	if dj != 0 {
		i = x
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(l0+40)
	dk = m.G1
	dl = Fn2721(m, g, k, dk+38619, b+24)
	a = m.M
	if dl != 0 {
		i = x
		goto a
	}
	dm = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(dm+337)<<32 | base.I64_extend_i32_u(l0+44)
	dn = m.G1
	do = Fn2721(m, g, k, dn+38547, b+24)
	a = m.M
	if do != 0 {
		i = x
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bk != 0 {
		goto w
	}
	bn = 0
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn + (bm+l)<<2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	dq = m.G1
	dr = Fn2721(m, g, k, dq+38740, b+24)
	a = m.M
	if dr != 0 {
		i = x
		goto a
	}
	ds = m.G1
	dt = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, ds+208869, 2)
	a = m.M
	i = dt
a:
	m.G0 = b + 48
	return i
y:
	aD = 0
	fr = m.G1
	aE = fr + 519304
	fs = m.G0
	f = fs - 32
	m.G0 = f
	if uint32(V) < uint32(aD) {
		goto z
	}
	if uint32(V) < uint32(D) {
		goto A
	}
	ft = m.G2
	aL = base.I64_extend_i32_u(ft+32) << 32
	if uint32(aD) <= uint32(D) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aL | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aL | base.I64_extend_i32_u(f+8)
	fu = m.G1
	Fn217(m, fu+1206, f+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = 1
	goto a
C:
	fp = m.G1
	fq = m.G1
	Fn296(m, fq+76155, 43, fp+521108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(y)
	bc = m.G1
	fn = m.G0
	u = fn - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(u))) = bc + 475794
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bc + 520264
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b + 24
	cs = m.G2
	cX = 32
	ct = 8
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = base.I64_extend_i32_u(cs+28)<<(uint(cX)%64) | base.I64_extend_i32_u(u+ct)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = base.I64_extend_i32_u(cs+ct)<<(uint(cX)%64) | base.I64_extend_i32_u(u)
	fo = m.G1
	Fn217(m, fo+3518, u+16, bc+521092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	fe = m.G1
	aC = fe + 521124
	ff = m.G0
	e = ff - 32
	m.G0 = e
	if uint32(l) < uint32(y) {
		goto F
	}
	if uint32(l) < uint32(l) {
		goto G
	}
	fg = m.G2
	aK = base.I64_extend_i32_u(fg+32) << 32
	if uint32(y) <= uint32(l) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aK | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aK | base.I64_extend_i32_u(e+8)
	fh = m.G1
	Fn217(m, fh+1206, e+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	h = l - p
	j = c5 + p<<2
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	n = Z & 255
	aj = p + -1
	du = base.B2i32(uint32(Y) <= uint32(aj))
	if uint32(Y) <= uint32(aj) {
		ak = 0
		goto j
	}
	if n != 255 {
		goto I
	}
	if uint32(z) < uint32(h) {
		bq = z
		goto k
	}
	dv = m.G1
	dw = m.G0
	bo = 32
	A = dw - bo
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	dx = m.G2
	cy = base.I64_extend_i32_u(dx+bo) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = cy | base.I64_extend_i32_u(A+8)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = cy | base.I64_extend_i32_u(A+12)
	dy = m.G1
	Fn217(m, dy+1375, A+16, dv+529240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bn = dp
	goto x
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bf | cv
	aq = 1
	ep = m.G1
	eq = Fn421(m, g, k, ep+68966, b+24)
	a = m.M
	if eq != 0 {
		i = aq
		goto a
	}
	aS = 0
	r = aS
	v = cx
	ar = aS
	aa = aS
g:
	switch aQ {
	default:
	case 1:
		goto J
	case 2:
		goto K
	}
	if uint32(n) <= uint32(r) {
		goto h
	}
	aT = int32(uint32(r) >> 2)
	if uint32(s) <= uint32(aT) {
		bX = aT
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(P+aT<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = er
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b+24|r&3))))
	bK = al
	bL = es
L:
	et = *(*int32)(unsafe.Add(a, uint32(bK+r<<2)))
	o = r + 1
	Q = bL
	t = et
M:
	if aa&1 != 0 {
		goto N
	}
	cI = base.I64_extend_i32_u(Q) & 255
	cJ = base.I64_extend_i32_u(t)<<32 | cI
	ai = cJ | cI<<8
	bg = cJ
	as = Q
O:
	aU = 0
	switch aQ {
	default:
	case 1:
		R = o
		T = ai
		O = ai
		S = aU
		goto e
	case 2:
		goto P
	}
	if uint32(n) <= uint32(o) {
		aY = o
		aJ = ai
		goto m
	}
	ab = o
	aV = al + o<<2
	bO = Q
Q:
	aW = int32(uint32(ab) >> 2)
	if uint32(s) <= uint32(aW) {
		bX = aW
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(P+aW<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eu
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b+24|ab&3))))
	bP = *(*int32)(unsafe.Add(a, uint32(aV)))
	if t != bP {
		goto R
	}
	bQ = ab + 1
	if n != bQ {
		ab = bQ
		aV = aV + 4
		bO = aX
		goto Q
	}
	aY = n
	aJ = base.I64_extend_i32_u(aX)&255<<8 + bg
m:
	R = aY
	T = aJ
	O = aJ
	S = aU
e:
	if O&-4294967296 == 4294967296 {
		r = R
		v = T
		aa = S
		goto g
	}
	if ar == 0 {
		goto S
	}
	ez = m.G1
	eA = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, ez+208540, 2)
	a = m.M
	if eA != 0 {
		i = aq
		goto a
	}
S:
	b0 = ar + 1
	b1 = base.I32_wrap_i64(int64(uint64(O) >> 32))
	a4 = base.I32_wrap_i64(O)
	b2 = 255
	b3 = base.I32_wrap_i64(int64(uint64(O) >> 8))
	if a4&b2 == b3&b2 {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu | base.I64_extend_i32_u(b+19)
	eB = m.G1
	eC = Fn421(m, g, k, eB+2284, b+24)
	a = m.M
	if eC != 0 {
		i = aq
		goto a
	}
	r = R
	v = T
	ar = b0
	aa = S
	goto g
U:
	ao = 0
	eg = m.G1
	ap = eg + 519288
	eh = m.G0
	d = eh - 32
	m.G0 = d
	if uint32(W) < uint32(ao) {
		goto V
	}
	if uint32(W) < uint32(n) {
		goto W
	}
	ei = m.G2
	aI = base.I64_extend_i32_u(ei+32) << 32
	if uint32(ao) <= uint32(n) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aI | base.I64_extend_i32_u(d+8)
	ej = m.G1
	Fn217(m, ej+1206, d+16, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bI = 1
	ec = m.G1
	ed = m.G0
	bJ = 32
	G = ed - bJ
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bI
	ee = m.G2
	cF = base.I64_extend_i32_u(ee+bJ) << 32
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = cF | base.I64_extend_i32_u(G+8)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = cF | base.I64_extend_i32_u(G+12)
	ef = m.G1
	Fn217(m, ef+1375, G+16, ec+519240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	am = 0
	d3 = m.G1
	an = d3 + 519224
	d4 = m.G0
	c = d4 - 32
	m.G0 = c
	if uint32(U) < uint32(am) {
		goto aa
	}
	if uint32(U) < uint32(w) {
		goto ab
	}
	d5 = m.G2
	aH = base.I64_extend_i32_u(d5+32) << 32
	if uint32(am) <= uint32(w) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH | base.I64_extend_i32_u(c+8)
	d6 = m.G1
	Fn217(m, d6+1206, c+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bG = 1
	dZ = m.G1
	d0 = m.G0
	bH = 32
	F = d0 - bH
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bG
	d1 = m.G2
	cC = base.I64_extend_i32_u(d1+bH) << 32
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cC | base.I64_extend_i32_u(F+8)
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cC | base.I64_extend_i32_u(F+12)
	d2 = m.G1
	Fn217(m, d2+1375, F+16, dZ+519208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dV = m.G1
	dW = m.G0
	bF = 32
	E = dW - bF
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aP
	dX = m.G2
	cB = base.I64_extend_i32_u(dX+bF) << 32
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = cB | base.I64_extend_i32_u(E+8)
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cB | base.I64_extend_i32_u(E+12)
	dY = m.G1
	Fn217(m, dY+1375, E+16, dV+529256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	switch Z&255 + -254 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	if 1 < uint32(h) {
		goto ah
	}
	bv = 1
	dG = m.G1
	dH = m.G0
	bw = 32
	C = dH - bw
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bv
	dI = m.G2
	cA = base.I64_extend_i32_u(dI+bw) << 32
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = cA | base.I64_extend_i32_u(C+8)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = cA | base.I64_extend_i32_u(C+12)
	dJ = m.G1
	Fn217(m, dJ+1375, C+16, dG+519272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	br = *(*int32)(unsafe.Add(a, uint32(j+bq<<2)))
	if -1 < br {
		goto ai
	}
	bs = 1
aj:
	ak = bs
	goto j
I:
	bp = 2
	aP = n + int32(uint32(n)>>(uint(bp)%32)) + base.B2i32(Z&3 != 0) + bp
	if uint32(h) <= uint32(aP) {
		goto ae
	}
	bq = aP
	goto k
ai:
	bs = br
	goto aj
n:
	if p == 0 {
		goto ak
	}
	bE = base.B2i32(p == c4) | base.B2i32(p == c3)
	if uint32(p) <= uint32(Y) {
		goto al
	}
	if bE != 0 {
		goto am
	}
	dL = m.G1
	dM = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, dL+209292, 2)
	a = m.M
	if dM == 0 {
		goto d
	}
	goto b
o:
	bD = by
	P = bz
	aQ = bA
	s = bB
	aR = bj
	al = bC
	goto n
af:
	if uint32(h) <= 1 {
		goto Y
	}
	if h == 2 {
		goto an
	}
	dA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bD = dB
	P = dA
	aQ = 1
	s = bi
	aR = int32(uint32(Z) >> 8)
	al = aO
	goto n
ag:
	if uint32(h) < 2 {
		goto ad
	}
	U = h + -2
	if uint32(U) < uint32(w) {
		goto Z
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = dz
	bz = j + 8
	bA = 2
	bB = w
	bC = aO
	goto o
an:
	bt = 2
	dC = m.G1
	dD = m.G0
	bu = 32
	B = dD - bu
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bt
	dE = m.G2
	cz = base.I64_extend_i32_u(dE+bu) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = cz | base.I64_extend_i32_u(B+8)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = cz | base.I64_extend_i32_u(B+12)
	dF = m.G1
	Fn217(m, dF+1375, B+16, dC+519256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	D = int32(uint32(n)>>2) + base.B2i32(Z&3 != 0)
	V = h + -2
	if uint32(V) < uint32(D) {
		goto y
	}
	bx = D + 2
	W = h - bx
	if uint32(W) < uint32(n) {
		goto U
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = dK
	bz = j + 8
	bA = 0
	bB = D
	bC = j + bx<<2
	goto o
al:
	if bE != 0 {
		goto ao
	}
	dR = m.G1
	dS = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, dR+209294, 2)
	a = m.M
	if dS != 0 {
		goto b
	}
	goto d
am:
	dP = m.G1
	dQ = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, dP+68432, 2)
	a = m.M
	if dQ == 0 {
		goto d
	}
	goto b
ak:
	dN = m.G1
	dO = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, dN+209290, 2)
	a = m.M
	if dO == 0 {
		goto d
	}
	goto b
ao:
	dT = m.G1
	dU = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, dT+68434, 2)
	a = m.M
	if dU == 0 {
		goto d
	}
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aH | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH | base.I64_extend_i32_u(c+8)
	eb = m.G1
	Fn217(m, eb+1881, c+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	d9 = m.G2
	cE = base.I64_extend_i32_u(d9+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cE | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cE | base.I64_extend_i32_u(c+8)
	ea = m.G1
	Fn217(m, ea+1881, c+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	d7 = m.G2
	cD = base.I64_extend_i32_u(d7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cD | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cD | base.I64_extend_i32_u(c+8)
	d8 = m.G1
	Fn217(m, d8+1824, c+16, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aI | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aI | base.I64_extend_i32_u(d+8)
	eo = m.G1
	Fn217(m, eo+1881, d+16, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	em = m.G2
	cH = base.I64_extend_i32_u(em+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cH | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cH | base.I64_extend_i32_u(d+8)
	en = m.G1
	Fn217(m, en+1881, d+16, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	ek = m.G2
	cG = base.I64_extend_i32_u(ek+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cG | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cG | base.I64_extend_i32_u(d+8)
	el = m.G1
	Fn217(m, el+1824, d+16, ap)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ad = 1
	eF = m.G1
	eG = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, eF+208868, ad)
	a = m.M
	if eG != 0 {
		i = ad
		goto a
	}
	if uint32(Y) <= uint32(aj) {
		goto p
	}
	eH = m.G1
	eI = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, eH+68987, 18)
	a = m.M
	if eI != 0 {
		i = ad
		goto a
	}
	if ak == 0 {
		goto i
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if az == 255 {
		ae = z
		goto aq
	}
	b4 = 2
	ae = az + int32(uint32(az)>>(uint(b4)%32)) + base.B2i32(az&3 != 0) + b4
aq:
	if uint32(h) <= uint32(ae) {
		cg = ae
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(j+ae<<2)))
	if -1 < b5 {
		goto ar
	}
	b6 = b5 & 2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	eK = m.G1
	eL = Fn421(m, g, k, eK+3861, b+24)
	a = m.M
	if eL != 0 {
		i = ad
		goto a
	}
	if ak == 1 {
		goto i
	}
	aA = 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aB == 255 {
		af = z
		goto au
	}
	b7 = 2
	af = aB + int32(uint32(aB)>>(uint(b7)%32)) + base.B2i32(aB&3 != 0) + b7
au:
	if uint32(h) <= uint32(af) {
		cg = af
		goto q
	}
	eM = *(*int32)(unsafe.Add(a, uint32(j+af<<2)))
	if -1 < eM {
		goto av
	}
	b8 = 0
	a6 = m.G1
	eN = m.G0
	ag = eN - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = a6 + 211940
	eO = m.G1
	b9 = eO + 521628
	Fn781(m, b8, ag+8, b9, ag+12, b9, b8, a6, a6+529224)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bZ = 0
	if aa&1 == bZ {
		goto ap
	}
	R = r
	T = v
	O = v
	S = bZ
	goto e
f:
	bh = 255
	cO = 8
	cP = 32
	cQ = base.I64_extend_i32_u(av) & bh
	R = at
	T = base.I64_extend_i32_u(aw)<<(uint(cP)%64) | cQ<<(uint(cO)%64) | cQ
	O = base.I64_extend_i32_u(ay)&bh<<(uint(cO)%64) | base.I64_extend_i32_u(ax)&bh | base.I64_extend_i32_u(au)<<(uint(cP)%64)
	S = 1
	goto e
aw:
	at = ac + 1
	au = t
	av = ac
	aw = bU
	ax = as
	ay = bT
	goto f
R:
	at = ab + 1
	au = t
	av = aX
	aw = bP
	ax = as
	ay = bO
	goto f
l:
	ev = m.G1
	ew = m.G0
	bY = 32
	H = ew - bY
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bX
	ex = m.G2
	cN = base.I64_extend_i32_u(ex+bY) << 32
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = cN | base.I64_extend_i32_u(H+8)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = cN | base.I64_extend_i32_u(H+12)
	ey = m.G1
	Fn217(m, ey+1375, H+16, ev+518820)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if r != 0 {
		goto h
	}
	o = 1
	Q = aR
	t = P
	goto M
K:
	if uint32(s) <= uint32(r) {
		goto h
	}
	bK = P
	bL = r
	goto L
N:
	bM = base.I32_wrap_i64(v)
	bN = base.I32_wrap_i64(int64(uint64(v) >> 32))
	if t != bN {
		at = o
		au = bN
		av = Q
		aw = t
		ax = bM
		ay = base.I32_wrap_i64(int64(uint64(v) >> 8))
		goto f
	}
	cK = 255
	cL = base.I64_extend_i32_u(t)<<32 | v&cK
	ai = cL | base.I64_extend_i32_u(Q)&cK<<8
	bg = cL
	as = bM
	goto O
ax:
	aZ = o + 1
	bR = o << 2
	bS = *(*int32)(unsafe.Add(a, uint32(P+bR)))
	if t == bS {
		goto ay
	}
	at = aZ
	au = t
	av = o
	aw = bS
	ax = as
	ay = Q
	goto f
P:
	if uint32(o) < uint32(s) {
		goto ax
	}
	aY = o
	aJ = ai
	goto m
ay:
	if aZ == s {
		bW = o
		goto az
	}
	a0 = aZ
	a2 = P + 4 + bR
	a3 = o
	ac = a0
	a1 = a2
	bT = a3
aA:
	bU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if t != bU {
		goto aw
	}
	bV = ac + 1
	if s != bV {
		a0 = bV
		a2 = a1 + 4
		a3 = ac
		ac = a0
		a1 = a2
		bT = a3
		goto aA
	}
	bW = s + -1
az:
	cM = bg | base.I64_extend_i32_u(bW<<8&65280)
	R = s
	T = cM
	O = cM
	S = aU
	goto e
T:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cw
	eD = m.G1
	eE = Fn421(m, g, k, eD+2287, b+24)
	a = m.M
	if eE != 0 {
		i = aq
		goto a
	}
	r = R
	v = T
	ar = b0
	aa = S
	goto g
p:
	if p != 0 {
		goto aB
	}
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	e4 = m.G1
	e5 = Fn421(m, g, k, e4+68914, b+24)
	a = m.M
	if e5 != 0 {
		i = cj
		goto a
	}
aB:
	ck = 2
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch K + -254 {
	case 0:
		goto aC
	case 1:
		a7 = ck
		a8 = w
		goto r
	default:
	}
	cl = 2
	a7 = int32(uint32(K)>>(uint(cl)%32)) + base.B2i32(K&3 != 0) + cl
	a8 = K
r:
	if uint32(Y) <= uint32(aj) {
		X = 0
		goto c
	}
	if K != 255 {
		goto aD
	}
	if uint32(z) < uint32(h) {
		goto aE
	}
	e6 = m.G1
	e7 = m.G0
	cm = 32
	L = e7 - cm
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = z
	e8 = m.G2
	cT = base.I64_extend_i32_u(e8+cm) << 32
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = cT | base.I64_extend_i32_u(L+8)
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = cT | base.I64_extend_i32_u(L+12)
	e9 = m.G1
	Fn217(m, e9+1375, L+16, e6+529240)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ci = 1
	e2 = m.G1
	e3 = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, e2+208868, ci)
	a = m.M
	if e3 != 0 {
		i = ci
		goto a
	}
	goto p
q:
	eY = m.G1
	eZ = m.G0
	ch = 32
	J = eZ - ch
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = cg
	e0 = m.G2
	cS = base.I64_extend_i32_u(e0+ch) << 32
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cS | base.I64_extend_i32_u(J+8)
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cS | base.I64_extend_i32_u(J+12)
	e1 = m.G1
	Fn217(m, e1+1375, J+16, eY+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	eU = m.G1
	eV = m.G0
	cf = 32
	I = eV - cf
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ce
	eW = m.G2
	cR = base.I64_extend_i32_u(eW+cf) << 32
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = cR | base.I64_extend_i32_u(I+8)
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = cR | base.I64_extend_i32_u(I+12)
	eX = m.G1
	Fn217(m, eX+1375, I+16, eU+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	a5 = ae + 1
	if uint32(h) <= uint32(a5) {
		ce = a5
		goto s
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(j+a5<<2)))
	b6 = eJ
	goto as
av:
	ca = af + aA
	cb = ca + 1
	if !(uint32(cb) < uint32(h)) {
		ce = ca + 1
		goto s
	}
	cc = 2
	eP = *(*int32)(unsafe.Add(a, uint32(j+cb<<(uint(cc)%32))))
	eQ = m.G1
	eR = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, g, eQ+208540, cc)
	a = m.M
	if eR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	eS = m.G1
	eT = Fn421(m, g, k, eS+3861, b+24)
	a = m.M
	if eT != 0 {
		i = ad
		goto a
	}
	cd = aA + 1
	if ak != cd {
		aA = cd
		goto at
	}
	goto i
aC:
	a7 = ck
	a8 = 1
	goto r
c:
	y = a7 + p + a8 + X
	if uint32(y) < uint32(p) {
		goto C
	}
	if 2147483646 < uint32(y) {
		goto D
	}
	if uint32(y) <= uint32(l) {
		cx = v
		p = y
		bi = s
		bj = aR
		aO = al
		goto u
	}
	goto E
t:
	X = cr + 1
	goto c
aF:
	cq = 1
	bb = *(*int32)(unsafe.Add(a, uint32(j+a9<<2)))
	if bb < 0 {
		X = cq
		goto c
	}
	if bb == 1 {
		X = cq
		goto c
	}
	cr = bb
	goto t
aE:
	cp = 1
	ba = *(*int32)(unsafe.Add(a, uint32(j+z<<2)))
	if ba < 0 {
		X = cp
		goto c
	}
	if ba != 1 {
		cr = ba
		goto t
	}
	X = cp
	goto c
aD:
	cn = 2
	a9 = K + int32(uint32(K)>>(uint(cn)%32)) + base.B2i32(K&3 != 0) + cn
	if uint32(a9) < uint32(h) {
		goto aF
	}
	fa = m.G1
	fb = m.G0
	co = 32
	N = fb - co
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a9
	fc = m.G2
	cU = base.I64_extend_i32_u(fc+co) << 32
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = cU | base.I64_extend_i32_u(N+8)
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = cU | base.I64_extend_i32_u(N+12)
	fd = m.G1
	Fn217(m, fd+1375, N+16, fa+529256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aK | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aK | base.I64_extend_i32_u(e+8)
	fm = m.G1
	Fn217(m, fm+1881, e+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	fk = m.G2
	cW = base.I64_extend_i32_u(fk+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cW | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cW | base.I64_extend_i32_u(e+8)
	fl = m.G1
	Fn217(m, fl+1881, e+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	fi = m.G2
	cV = base.I64_extend_i32_u(fi+32) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cV | base.I64_extend_i32_u(e+12)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cV | base.I64_extend_i32_u(e+8)
	fj = m.G1
	Fn217(m, fj+1824, e+16, aC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aL | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aL | base.I64_extend_i32_u(f+8)
	fz = m.G1
	Fn217(m, fz+1881, f+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	fx = m.G2
	cZ = base.I64_extend_i32_u(fx+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cZ | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cZ | base.I64_extend_i32_u(f+8)
	fy = m.G1
	Fn217(m, fy+1881, f+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	fv = m.G2
	cY = base.I64_extend_i32_u(fv+32) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cY | base.I64_extend_i32_u(f+12)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cY | base.I64_extend_i32_u(f+8)
	fw = m.G1
	Fn217(m, fw+1824, f+16, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2926(m, l0, l1+12, l2, c5)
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
	Fn2907(m, aU, l1, aq)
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
	Fn2907(m, a6, l1, at)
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
	Fn2907(m, b+96, l1, aL)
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
	Fn2907(m, b+96, l1, Y)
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
func Fn2913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, c8, b, aI, c9, ad, ae, r, af, L, s, da, ag, ah, t, ai int32
	var N, u, db, O, aj, v, P, Q, j, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, bB, bC, bD, bE, dm, dn, aJ, ak, bF, do, A, aK, bG int32
	var bH, aL, dp, w, bI, dq, aM, al, c, bJ, B, bK, R, g, dr, d int32
	var bL, am, ds, an, dt, C, du, bM, aN, bN, bO, ao, bP, bQ, ap, bR int32
	var aO, aP, bS, aQ, aR, aq, aS, aT, bT, dv, dw, dx, dy, bU, bV, dz int32
	var aU, bW, bX, e, dA, i, aV, D, bY, E, bZ, aW, k, b0, aX, dB int32
	var dC, b1, aY, aZ, b2, b3, ar, b4, as, a0, a1, a2, a3, at, a4, a5 int32
	var b5, dD, dE, dF, dG, b6, b7, dH, a6, b8, dI, dJ, dK, b9, dL, dM int32
	var ca, dN, dO, dP, cb, dQ, dR, dS, dT, cc, dU, dV, cd, ce, dW, dX int32
	var cf, cg, ch, ci, au, av, aw, ax, ay, cj, ck, S, T, U, V, W int32
	var cl, cm, az, a7, a8, cn, co, cp, l, n, o, p, h, dY, cq, cr int32
	var dZ, cs, ct, cu, d0, d1, cv, a9, cw, d2, aA, cx, d3, ba, d4, cy int32
	var d5, d6, bb, cz, cA, d7, bc, cB, cC, cD, F, bd, G, cE, H, cF int32
	var be, aB, cG, X, Y, cH, bf, cI, d8, d9, cJ, cK, ea, cL, cM, eb int32
	var cN, aC, cO, ec, bg, ed, ee, ef, cP, bh, cQ, eg, bi, cR, x, y int32
	var z, aD, I, aE, eh, ei, ej, aF, ek, cS, el, f, em, en, bj, eo int32
	var ep, eq, q, cT, aG, cU, er, bk, cV, es, cW, et, eu, bl, bm, bn int32
	var ev, bo, ew, bp, ex, bq, ey, cX, cY, J, K, br, cZ, ez, bs, eA int32
	var bt, eB, c0, c1, Z, aa, bu, c2, eC, bv, eD, bw, eE, c3, c4, ab int32
	var ac int32
	var bx, eF, eG, eH, eI, eJ, eK, eL, eM, c5, c6, eN, eO, eP, eQ, by int64
	var c7, bz, eR, eS, aH, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6 int64
	_, _, _, _, _, _ = da, db, dc, ey, eB, eE
	bA = 0
	bx = 0
	c8 = m.G0
	b = c8 - 144
	m.G0 = b
	aI = l2 & 255
	switch aI + -91 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto I
	case 11:
		goto J
	case 19:
		goto K
	case 25:
		goto L
	case 32:
		goto M
	default:
	}
	if aI == 34 {
		goto N
	}
I:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2926(m, l0, l1+12, l2, c9)
	a = m.M
a:
	m.G0 = b + 144
	return
i:
	if uint32(r) < uint32(s) {
		goto O
	}
	bu = r
P:
	if uint32(s) <= uint32(r) {
		goto q
	}
	c2 = 10
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if eC != 117 {
		ab = c2
		ac = r
		goto f
	}
	bv = ad + 2
	if uint32(s) <= uint32(bv) {
		goto q
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(af+bv))))
	if eD != 108 {
		ab = c2
		ac = bv
		goto f
	}
	if uint32(s) <= uint32(L) {
		ab = 6
		ac = bu
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af+L))))
	eE = base.B2i32(bw == 108)
	if bw == 108 {
		goto Q
	}
	c3 = 10
R:
	if bw == 108 {
		goto S
	}
	c4 = L
T:
	ab = c3
	ac = c4
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
j:
	if uint32(t) < uint32(u) {
		goto U
	}
	br = t
V:
	if uint32(u) <= uint32(t) {
		goto r
	}
	cZ = 10
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ai+t))))
	if ez != 114 {
		Z = cZ
		aa = t
		goto g
	}
	bs = ag + 2
	if uint32(u) <= uint32(bs) {
		goto r
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bs))))
	if eA != 117 {
		Z = cZ
		aa = bs
		goto g
	}
	if uint32(u) <= uint32(N) {
		Z = 6
		aa = br
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ai+N))))
	eB = base.B2i32(bt == 101)
	if bt == 101 {
		goto W
	}
	c0 = 10
X:
	if bt == 101 {
		goto Y
	}
	c1 = N
Z:
	Z = c0
	aa = c1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
k:
	if uint32(v) < uint32(j) {
		goto aa
	}
	bm = v
ab:
	if uint32(j) <= uint32(v) {
		goto l
	}
	bn = 10
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(P+v))))
	if ev != 97 {
		J = bn
		K = v
		goto e
	}
	bo = O + 2
	if uint32(j) <= uint32(bo) {
		goto l
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(P+bo))))
	if ew != 108 {
		J = bn
		K = bo
		goto e
	}
	bp = O + 3
	if uint32(j) <= uint32(bp) {
		goto l
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(P+bp))))
	if ex != 115 {
		J = bn
		K = bp
		goto e
	}
	if uint32(j) <= uint32(Q) {
		J = 6
		K = bm
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	ey = base.B2i32(bq == 101)
	if bq == 101 {
		goto ac
	}
	cX = 10
ad:
	if bq == 101 {
		goto ae
	}
	cY = Q
af:
	J = cX
	K = cY
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
s:
	if cT&1 != 0 {
		goto ag
	}
	cU = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cU != 0 {
		bl = cU
		goto m
	}
	er = m.G1
	Fn167(m, er+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if aK != 93 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	dZ = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dZ
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
b:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dY == 0 {
		goto u
	}
	if 9 < uint32(h) {
		goto u
	}
	if int32(1)<<(uint(h)%32)&888 != 0 {
		goto h
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cr
	if cr != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
v:
	l = cn
	n = co
	o = base.I32_wrap_i64(int64(uint64(bz) >> 32))
	p = base.I32_wrap_i64(bz)
	h = cp
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az
	cn = az
	co = a7
	cp = a8
	bz = bx
	goto v
w:
	if bK != 125 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B + 1
	goto h
o:
	cl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cl {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cm
	if cm != 0 {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	l = S
	n = T
	o = U
	p = V
	h = W
	goto b
x:
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cj {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ck
	if ck != 0 {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	l = au
	n = av
	o = aw
	p = ax
	h = ay
	goto b
y:
	au = cf
	av = cg
	aw = ch
	ax = ci
	ay = 6
	goto x
aj:
	dX = m.G1
	Fn167(m, dX+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = m.G1
	Fn167(m, dW+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cd = 0
	ce = m.Env.PyList_New(m, cd)
	a = m.M
	if ce == cd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ce
	goto a
am:
	dS = *(*int32)(unsafe.Add(a, uint32(P+v)))
	if dS != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aj
	dT = m.G31
	cc = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < cc {
		goto an
	}
	dU = m.G31
	*(*int32)(unsafe.Add(a, uint32(dU))) = cc + 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dV = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dV
	goto a
ao:
	ca = ai + t
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ca+2))))
	if dN|dO<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ah
	dP = m.G19
	cb = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < cb {
		goto ap
	}
	dQ = m.G19
	*(*int32)(unsafe.Add(a, uint32(dQ))) = cb + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dR = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dR
	goto a
aq:
	b8 = af + r
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b8+2))))
	if dI|dJ<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	dK = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < b9 {
		goto ar
	}
	dL = m.G15
	*(*int32)(unsafe.Add(a, uint32(dL))) = b9 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dM = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dM
	goto a
M:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto ak
	}
	bI = 4
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = dq + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(al) <= uint32(aM) {
		az = aM
		a7 = aI
		a8 = bI
		goto n
	}
	c = l1 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aM
as:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+B))))
	R = bK + -9
	if 25 < uint32(R) {
		goto w
	}
	if int32(1)<<(uint(R)%32)&8388627 != 0 {
		goto at
	}
	if R != 25 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	g = b + 80
	dr = m.G0
	d = dr - 48
	m.G0 = d
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, d+24, bL, am, ds, l1, 0)
	a = m.M
	eF = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eG
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dt != 1 {
		goto au
	}
	eH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = eI
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
z:
	m.G0 = d + 48
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP != -1 {
		cn = bO
		co = ao
		cp = bP
		bz = c5
		goto v
	}
	if ao == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	bQ = l1 + 24
	ap = Fn2929(m, bQ, b)
	a = m.M
	bR = 6
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aO) < uint32(aP) {
		goto av
	}
	S = aO
	T = ao
	U = al
	V = bJ
	W = bR
	goto o
H:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = dn + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ak) <= uint32(aJ) {
		aL = aJ
		goto aw
	}
	bF = b + 132
	do = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = aJ
ax:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(do+A))))
	bG = aK + -9
	if 23 < uint32(bG) {
		goto t
	}
	if int32(1)<<(uint(bG)%32)&8388627 == 0 {
		goto t
	}
	bH = A + 1
	if ak != bH {
		A = bH
		goto ax
	}
	aL = ak
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aL
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dp != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
N:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+80, dd, de, df, l1, base.B2i32(dg == 2))
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dh != 0 {
		goto ay
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dl
	q = dj
	cT = di
	aG = dk
	goto s
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = O + 5
	v = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = O + 4
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dc = base.B2i32(uint32(j) <= uint32(Q))
	if uint32(j) <= uint32(Q) {
		goto k
	}
	if uint32(v) <= uint32(aj) {
		goto am
	}
	goto k
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = ag + 4
	t = ag + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = ag + 3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = base.B2i32(uint32(u) <= uint32(N))
	if uint32(u) <= uint32(N) {
		goto j
	}
	if uint32(t) <= uint32(ah) {
		goto ao
	}
	goto j
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = ad + 4
	r = ad + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ad + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	da = base.B2i32(uint32(s) <= uint32(L))
	if uint32(s) <= uint32(L) {
		goto i
	}
	if uint32(r) <= uint32(ae) {
		goto aq
	}
	goto i
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == -1 {
		q = bC
		cT = bB
		aG = bD
		goto s
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	goto a
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = aO
az:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR))))
	aS = aq + -9
	if 23 < uint32(aS) {
		goto aA
	}
	if int32(1)<<(uint(aS)%32)&8388627 != 0 {
		goto aB
	}
aA:
	aT = b + 80
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bT == 0 {
		goto aC
	}
	dv = bT + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dv)
	Fn2913(m, aT, l1, aq)
	a = m.M
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dx = dw + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dx)
aD:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bV == -1 {
		goto aE
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = dz
	T = bU
	U = base.I32_wrap_i64(int64(uint64(c6) >> 32))
	V = base.I32_wrap_i64(c6)
	W = bV
	goto o
aF:
	az = al
	a7 = R
	a8 = bI
	goto n
at:
	bS = B + 1
	if al != bS {
		B = bS
		goto as
	}
	goto aF
au:
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eK
	if uint32(am) <= uint32(an) {
		aN = an
		goto A
	}
	C = an
aG:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C))))
	switch du + -9 {
	case 0, 1, 4, 23:
		goto aH
	default:
	case 49:
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	bN = C
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN
	goto z
aI:
	eL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	bN = aN
	goto aJ
aK:
	aN = am
	goto A
aH:
	bM = C + 1
	if am != bM {
		C = bM
		goto aG
	}
	goto aK
aE:
	Fn2931(m, w, ap, bU)
	a = m.M
	bW = aQ
	bX = aq
aL:
	e = b + 80
	dA = m.G0
	i = dA - 32
	m.G0 = i
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(D) <= uint32(aV) {
		b2 = aV
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aV
aM:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+E))))
	switch bZ + -9 {
	case 0, 1, 4, 23:
		goto aN
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto aO
	case 35:
		goto aP
	default:
	}
	if bZ == 125 {
		goto aQ
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = i + 32
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b4 == -1 {
		goto aR
	}
	l = b3
	n = ar
	o = base.I32_wrap_i64(int64(uint64(by) >> 32))
	p = base.I32_wrap_i64(by)
	h = b4
	goto b
aS:
	S = aP
	T = aS
	U = aQ
	V = aq
	W = bR
	goto o
aB:
	aU = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	if aP != aU {
		aR = aU
		goto az
	}
	goto aS
aC:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 22
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = dy
	goto aD
C:
	if b0 == 125 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
aU:
	b2 = D
	goto B
aN:
	aZ = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	if D != aZ {
		E = aZ
		goto aM
	}
	goto aU
aQ:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	goto c
aP:
	aW = E + 1
	if uint32(D) <= uint32(aW) {
		aY = aW
		goto D
	}
	k = aW
aV:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bY+k))))
	aX = b0 + -9
	if 25 < uint32(aX) {
		goto C
	}
	if int32(1)<<(uint(aX)%32)&8388627 != 0 {
		goto aW
	}
	if aX != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Fn2928(m, i+12, c, l1)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dB != -1 {
		dC = *(*int32)(unsafe.Add(a, uint32(i)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = dC
		eN = *(*int64)(unsafe.Add(a, uint32(i)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = eN
		eO = *(*int64)(unsafe.Add(a, uint32(i)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = eO
		goto c
	}
	eP = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	goto c
aX:
	aY = D
	goto D
aW:
	b1 = k + 1
	if uint32(b1) < uint32(D) {
		k = b1
		goto aV
	}
	goto aX
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
aR:
	if ar == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = Fn2929(m, bQ, b+40)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a0) < uint32(a1)) {
		cf = a0
		cg = ar
		ch = bW
		ci = bX
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = a0
aY:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a3))))
	a4 = at + -9
	if 23 < uint32(a4) {
		goto aZ
	}
	if int32(1)<<(uint(a4)%32)&8388627 != 0 {
		goto a0
	}
aZ:
	a5 = b + 80
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b5 == 0 {
		goto a1
	}
	dD = b5 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dD)
	Fn2913(m, a5, l1, at)
	a = m.M
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dF = dE + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dF)
a2:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 != -1 {
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
		dH = *(*int32)(unsafe.Add(a, uint32(b)+96))
		au = dH
		av = b6
		aw = base.I32_wrap_i64(int64(uint64(c7) >> 32))
		ax = base.I32_wrap_i64(c7)
		ay = b7
		goto x
	}
	Fn2931(m, w, as, b6)
	a = m.M
	bW = a2
	bX = at
	goto aL
a3:
	cf = a1
	cg = a4
	ch = a2
	ci = at
	goto y
a0:
	a6 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	if a1 != a6 {
		a3 = a6
		goto aY
	}
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 22
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dG
	goto a2
ai:
	az = B
	a7 = R
	a8 = 17
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if ct != 0 {
		goto a4
	}
	aD = A
	I = 22
	aE = ak
	aH = bx
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eh == 0 {
		goto E
	}
	if 9 < uint32(I) {
		goto E
	}
	if int32(1)<<(uint(I)%32)&888 != 0 {
		goto a5
	}
E:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ei
	eT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	Fn284(m, b)
	a = m.M
	goto a
F:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	Fn2937(m, b+40, b+80)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ej == 0 {
		goto a6
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	aF = b + 124
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cS = 0
	el = m.G0
	f = el - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	em = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = em + 524284
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	en = Fn435(m, b+80, f+12)
	a = m.M
	if en == cS {
		goto a7
	}
	bj = m.G1
	Fn223(m, bj+461777, 55, f+31, bj+524308, bj+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	cu = -1
	d0 = ct + cu
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d0)
	Fn2913(m, b+80, l1, aK)
	a = m.M
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cv = d1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cv)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cw != cu {
		d2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		eR = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aD = d2
		I = cw
		aE = a9
		aH = eR
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aA) < 9 {
		goto a8
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cx != aA {
		ba = cx
		goto a9
	}
	Fn2935(m, b)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = d3
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d4+ba<<2))) = a9
ba:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bc) < uint32(cB) {
		goto bb
	}
	x = bc
	y = 3
	z = bA
d:
	aD = x
	I = y
	aE = z&255<<8 | 1
	aH = bx
	goto p
a8:
	cy = b + 4
	if aA == 8 {
		goto bc
	}
	bb = b + 36
	cz = aA
	cA = cy
bd:
	*(*int32)(unsafe.Add(a, uint32(cA+cz<<2))) = a9
	d7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = d7 + 1
	goto ba
bc:
	Fn2935(m, b)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = cy
	cz = d5
	cA = d6
	goto bd
bb:
	cC = b + 4
	cD = bc
	F = cB
	bd = cv
	G = bA
be:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = cD
bf:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+H))))
	switch cF + -9 {
	case 0, 1, 4, 23:
		goto bg
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bh
	case 35:
		goto bi
	default:
	}
	if cF == 93 {
		goto bj
	}
bh:
	x = H
	y = 8
	z = G
	goto d
bk:
	x = bi
	y = 3
	z = Y
	goto d
G:
	if Y != 93 {
		goto bl
	}
	x = X
	y = 19
	z = G
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H + 1
	goto F
bi:
	aB = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aB
	cG = 6
	if uint32(F) <= uint32(aB) {
		x = aB
		y = cG
		z = G
		goto d
	}
	X = aB
bm:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(cE+X))))
	cH = Y + -9
	if 23 < uint32(cH) {
		goto G
	}
	if int32(1)<<(uint(cH)%32)&8388627 == 0 {
		goto G
	}
	bf = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bf
	if F != bf {
		X = bf
		goto bm
	}
	x = F
	y = cG
	z = G
	goto d
bn:
	x = F
	y = 3
	z = G
	goto d
bg:
	be = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	if F != be {
		H = be
		goto bf
	}
	goto bn
bl:
	if bd&255 != 0 {
		goto bo
	}
	cL = X
	cM = 22
bp:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = cL
	I = cM
	aE = eb
	aH = eS
	goto p
bq:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aC) < 9 {
		goto br
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cO != aC {
		bg = cO
		goto bs
	}
	Fn2935(m, b)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = ec
bs:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ed+bg<<2))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg + 1
bt:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bi) < uint32(cR) {
		cD = bi
		F = cR
		bd = cJ
		G = Y
		goto be
	}
	goto bk
bo:
	cI = -1
	d8 = bd + cI
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d8)
	Fn2913(m, b+80, l1, Y)
	a = m.M
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cJ = d9 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cK == cI {
		goto bq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cL = ea
	cM = cK
	goto bp
br:
	if aC != 8 {
		cP = aC
		bh = b + 36
		cQ = cC
		goto bu
	}
	Fn2935(m, b)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cP = ee
	bh = cC
	cQ = ef
bu:
	*(*int32)(unsafe.Add(a, uint32(cQ+cP<<2))) = cN
	eg = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = eg + 1
	goto bt
a5:
	Fn2936(m, b+80)
	a = m.M
	goto F
a6:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eq
	goto a
bv:
	Fn656(m, b+80)
	a = m.M
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	ep = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ep
	goto a
a7:
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = eo
	e4 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	m.G0 = f + 32
	goto bv
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	goto a
ag:
	if uint32(q) < 2 {
		goto bw
	}
	bk = m.Env.PyUnicode_New(m, q, int32(127))
	a = m.M
	if bk == 0 {
		goto bx
	}
	cV = m.Env.PyUnicode_DATA(m, bk)
	a = m.M
	if q == 0 {
		goto by
	}
	base.MemoryCopy(m, cV, aG, q)
by:
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(cV+q))) = uint8(es)
	bl = bk
	goto m
bx:
	eu = m.G1
	Fn167(m, eu+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	cW = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cW != 0 {
		bl = cW
		goto m
	}
	et = m.G1
	Fn167(m, et+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bm = j
	goto ab
l:
	J = 6
	K = bm
	goto e
ac:
	cX = 6
	goto ad
ae:
	cY = aj
	goto af
U:
	br = u
	goto V
r:
	Z = 6
	aa = br
	goto g
W:
	c0 = 6
	goto X
Y:
	c1 = ah
	goto Z
O:
	bu = s
	goto P
q:
	ab = 6
	ac = bu
	goto f
Q:
	c3 = 6
	goto R
S:
	c4 = ae
	goto T
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, c8, b, aI, c9, ad, ae, r, af, L, s, da, ag, ah, t, ai int32
	var N, u, db, O, aj, v, P, Q, j, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, bB, bC, bD, bE, dm, dn, aJ, ak, bF, do, A, aK, bG int32
	var bH, aL, dp, w, bI, dq, aM, al, c, bJ, B, bK, R, g, dr, d int32
	var bL, am, ds, an, dt, C, du, bM, aN, bN, bO, ao, bP, bQ, ap, bR int32
	var aO, aP, bS, aQ, aR, aq, aS, aT, bT, dv, dw, dx, dy, bU, bV, dz int32
	var aU, bW, bX, e, dA, i, aV, D, bY, E, bZ, aW, k, b0, aX, dB int32
	var dC, b1, aY, aZ, b2, b3, ar, b4, as, a0, a1, a2, a3, at, a4, a5 int32
	var b5, dD, dE, dF, dG, b6, b7, dH, a6, b8, dI, dJ, dK, b9, dL, dM int32
	var ca, dN, dO, dP, cb, dQ, dR, dS, dT, cc, dU, dV, cd, ce, dW, dX int32
	var cf, cg, ch, ci, au, av, aw, ax, ay, cj, ck, S, T, U, V, W int32
	var cl, cm, az, a7, a8, cn, co, cp, l, n, o, p, h, dY, cq, cr int32
	var dZ, cs, ct, cu, d0, d1, cv, a9, cw, d2, aA, cx, d3, ba, d4, cy int32
	var d5, d6, bb, cz, cA, d7, bc, cB, cC, cD, F, bd, G, cE, H, cF int32
	var be, aB, cG, X, Y, cH, bf, cI, d8, d9, cJ, cK, ea, cL, cM, eb int32
	var cN, aC, cO, ec, bg, ed, ee, ef, cP, bh, cQ, eg, bi, cR, x, y int32
	var z, aD, I, aE, eh, ei, ej, aF, ek, cS, el, f, em, en, bj, eo int32
	var ep, eq, q, cT, aG, cU, er, bk, cV, es, cW, et, eu, bl, bm, bn int32
	var ev, bo, ew, bp, ex, bq, ey, cX, cY, J, K, br, cZ, ez, bs, eA int32
	var bt, eB, c0, c1, Z, aa, bu, c2, eC, bv, eD, bw, eE, c3, c4, ab int32
	var ac int32
	var bx, eF, eG, eH, eI, eJ, eK, eL, eM, c5, c6, eN, eO, eP, eQ, by int64
	var c7, bz, eR, eS, aH, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6 int64
	_, _, _, _, _, _ = da, db, dc, ey, eB, eE
	bA = 0
	bx = 0
	c8 = m.G0
	b = c8 - 144
	m.G0 = b
	aI = l2 & 255
	switch aI + -91 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto I
	case 11:
		goto J
	case 19:
		goto K
	case 25:
		goto L
	case 32:
		goto M
	default:
	}
	if aI == 34 {
		goto N
	}
I:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2939(m, l0, l1+12, l2, c9)
	a = m.M
a:
	m.G0 = b + 144
	return
i:
	if uint32(r) < uint32(s) {
		goto O
	}
	bu = r
P:
	if uint32(s) <= uint32(r) {
		goto q
	}
	c2 = 10
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if eC != 117 {
		ab = c2
		ac = r
		goto f
	}
	bv = ad + 2
	if uint32(s) <= uint32(bv) {
		goto q
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(af+bv))))
	if eD != 108 {
		ab = c2
		ac = bv
		goto f
	}
	if uint32(s) <= uint32(L) {
		ab = 6
		ac = bu
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af+L))))
	eE = base.B2i32(bw == 108)
	if bw == 108 {
		goto Q
	}
	c3 = 10
R:
	if bw == 108 {
		goto S
	}
	c4 = L
T:
	ab = c3
	ac = c4
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
j:
	if uint32(t) < uint32(u) {
		goto U
	}
	br = t
V:
	if uint32(u) <= uint32(t) {
		goto r
	}
	cZ = 10
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ai+t))))
	if ez != 114 {
		Z = cZ
		aa = t
		goto g
	}
	bs = ag + 2
	if uint32(u) <= uint32(bs) {
		goto r
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bs))))
	if eA != 117 {
		Z = cZ
		aa = bs
		goto g
	}
	if uint32(u) <= uint32(N) {
		Z = 6
		aa = br
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ai+N))))
	eB = base.B2i32(bt == 101)
	if bt == 101 {
		goto W
	}
	c0 = 10
X:
	if bt == 101 {
		goto Y
	}
	c1 = N
Z:
	Z = c0
	aa = c1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
k:
	if uint32(v) < uint32(j) {
		goto aa
	}
	bm = v
ab:
	if uint32(j) <= uint32(v) {
		goto l
	}
	bn = 10
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(P+v))))
	if ev != 97 {
		J = bn
		K = v
		goto e
	}
	bo = O + 2
	if uint32(j) <= uint32(bo) {
		goto l
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(P+bo))))
	if ew != 108 {
		J = bn
		K = bo
		goto e
	}
	bp = O + 3
	if uint32(j) <= uint32(bp) {
		goto l
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(P+bp))))
	if ex != 115 {
		J = bn
		K = bp
		goto e
	}
	if uint32(j) <= uint32(Q) {
		J = 6
		K = bm
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	ey = base.B2i32(bq == 101)
	if bq == 101 {
		goto ac
	}
	cX = 10
ad:
	if bq == 101 {
		goto ae
	}
	cY = Q
af:
	J = cX
	K = cY
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
s:
	if cT&1 != 0 {
		goto ag
	}
	cU = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cU != 0 {
		bl = cU
		goto m
	}
	er = m.G1
	Fn167(m, er+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if aK != 93 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	dZ = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dZ
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
b:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dY == 0 {
		goto u
	}
	if 9 < uint32(h) {
		goto u
	}
	if int32(1)<<(uint(h)%32)&888 != 0 {
		goto h
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cr
	if cr != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
v:
	l = cn
	n = co
	o = base.I32_wrap_i64(int64(uint64(bz) >> 32))
	p = base.I32_wrap_i64(bz)
	h = cp
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az
	cn = az
	co = a7
	cp = a8
	bz = bx
	goto v
w:
	if bK != 125 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B + 1
	goto h
o:
	cl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cl {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cm
	if cm != 0 {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	l = S
	n = T
	o = U
	p = V
	h = W
	goto b
x:
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cj {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ck
	if ck != 0 {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	l = au
	n = av
	o = aw
	p = ax
	h = ay
	goto b
y:
	au = cf
	av = cg
	aw = ch
	ax = ci
	ay = 6
	goto x
aj:
	dX = m.G1
	Fn167(m, dX+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = m.G1
	Fn167(m, dW+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cd = 0
	ce = m.Env.PyList_New(m, cd)
	a = m.M
	if ce == cd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ce
	goto a
am:
	dS = *(*int32)(unsafe.Add(a, uint32(P+v)))
	if dS != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aj
	dT = m.G31
	cc = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < cc {
		goto an
	}
	dU = m.G31
	*(*int32)(unsafe.Add(a, uint32(dU))) = cc + 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dV = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dV
	goto a
ao:
	ca = ai + t
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ca+2))))
	if dN|dO<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ah
	dP = m.G19
	cb = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < cb {
		goto ap
	}
	dQ = m.G19
	*(*int32)(unsafe.Add(a, uint32(dQ))) = cb + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dR = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dR
	goto a
aq:
	b8 = af + r
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b8+2))))
	if dI|dJ<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	dK = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < b9 {
		goto ar
	}
	dL = m.G15
	*(*int32)(unsafe.Add(a, uint32(dL))) = b9 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dM = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dM
	goto a
M:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto ak
	}
	bI = 4
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = dq + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(al) <= uint32(aM) {
		az = aM
		a7 = aI
		a8 = bI
		goto n
	}
	c = l1 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aM
as:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+B))))
	R = bK + -9
	if 25 < uint32(R) {
		goto w
	}
	if int32(1)<<(uint(R)%32)&8388627 != 0 {
		goto at
	}
	if R != 25 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	g = b + 80
	dr = m.G0
	d = dr - 48
	m.G0 = d
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, d+24, bL, am, ds, l1, 0)
	a = m.M
	eF = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eG
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dt != 1 {
		goto au
	}
	eH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = eI
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
z:
	m.G0 = d + 48
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP != -1 {
		cn = bO
		co = ao
		cp = bP
		bz = c5
		goto v
	}
	if ao == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	bQ = l1 + 24
	ap = Fn2929(m, bQ, b)
	a = m.M
	bR = 6
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aO) < uint32(aP) {
		goto av
	}
	S = aO
	T = ao
	U = al
	V = bJ
	W = bR
	goto o
H:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = dn + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ak) <= uint32(aJ) {
		aL = aJ
		goto aw
	}
	bF = b + 132
	do = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = aJ
ax:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(do+A))))
	bG = aK + -9
	if 23 < uint32(bG) {
		goto t
	}
	if int32(1)<<(uint(bG)%32)&8388627 == 0 {
		goto t
	}
	bH = A + 1
	if ak != bH {
		A = bH
		goto ax
	}
	aL = ak
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aL
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dp != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
N:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+80, dd, de, df, l1, base.B2i32(dg == 2))
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dh != 0 {
		goto ay
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dl
	q = dj
	cT = di
	aG = dk
	goto s
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = O + 5
	v = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = O + 4
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dc = base.B2i32(uint32(j) <= uint32(Q))
	if uint32(j) <= uint32(Q) {
		goto k
	}
	if uint32(v) <= uint32(aj) {
		goto am
	}
	goto k
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = ag + 4
	t = ag + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = ag + 3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = base.B2i32(uint32(u) <= uint32(N))
	if uint32(u) <= uint32(N) {
		goto j
	}
	if uint32(t) <= uint32(ah) {
		goto ao
	}
	goto j
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = ad + 4
	r = ad + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ad + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	da = base.B2i32(uint32(s) <= uint32(L))
	if uint32(s) <= uint32(L) {
		goto i
	}
	if uint32(r) <= uint32(ae) {
		goto aq
	}
	goto i
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == -1 {
		q = bC
		cT = bB
		aG = bD
		goto s
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	goto a
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = aO
az:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR))))
	aS = aq + -9
	if 23 < uint32(aS) {
		goto aA
	}
	if int32(1)<<(uint(aS)%32)&8388627 != 0 {
		goto aB
	}
aA:
	aT = b + 80
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bT == 0 {
		goto aC
	}
	dv = bT + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dv)
	Fn2914(m, aT, l1, aq)
	a = m.M
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dx = dw + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dx)
aD:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bV == -1 {
		goto aE
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = dz
	T = bU
	U = base.I32_wrap_i64(int64(uint64(c6) >> 32))
	V = base.I32_wrap_i64(c6)
	W = bV
	goto o
aF:
	az = al
	a7 = R
	a8 = bI
	goto n
at:
	bS = B + 1
	if al != bS {
		B = bS
		goto as
	}
	goto aF
au:
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eK
	if uint32(am) <= uint32(an) {
		aN = an
		goto A
	}
	C = an
aG:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C))))
	switch du + -9 {
	case 0, 1, 4, 23:
		goto aH
	default:
	case 49:
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	bN = C
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN
	goto z
aI:
	eL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	bN = aN
	goto aJ
aK:
	aN = am
	goto A
aH:
	bM = C + 1
	if am != bM {
		C = bM
		goto aG
	}
	goto aK
aE:
	Fn2931(m, w, ap, bU)
	a = m.M
	bW = aQ
	bX = aq
aL:
	e = b + 80
	dA = m.G0
	i = dA - 32
	m.G0 = i
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(D) <= uint32(aV) {
		b2 = aV
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aV
aM:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+E))))
	switch bZ + -9 {
	case 0, 1, 4, 23:
		goto aN
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto aO
	case 35:
		goto aP
	default:
	}
	if bZ == 125 {
		goto aQ
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = i + 32
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b4 == -1 {
		goto aR
	}
	l = b3
	n = ar
	o = base.I32_wrap_i64(int64(uint64(by) >> 32))
	p = base.I32_wrap_i64(by)
	h = b4
	goto b
aS:
	S = aP
	T = aS
	U = aQ
	V = aq
	W = bR
	goto o
aB:
	aU = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	if aP != aU {
		aR = aU
		goto az
	}
	goto aS
aC:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 22
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = dy
	goto aD
C:
	if b0 == 125 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
aU:
	b2 = D
	goto B
aN:
	aZ = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	if D != aZ {
		E = aZ
		goto aM
	}
	goto aU
aQ:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	goto c
aP:
	aW = E + 1
	if uint32(D) <= uint32(aW) {
		aY = aW
		goto D
	}
	k = aW
aV:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bY+k))))
	aX = b0 + -9
	if 25 < uint32(aX) {
		goto C
	}
	if int32(1)<<(uint(aX)%32)&8388627 != 0 {
		goto aW
	}
	if aX != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Fn2928(m, i+12, c, l1)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dB != -1 {
		dC = *(*int32)(unsafe.Add(a, uint32(i)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = dC
		eN = *(*int64)(unsafe.Add(a, uint32(i)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = eN
		eO = *(*int64)(unsafe.Add(a, uint32(i)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = eO
		goto c
	}
	eP = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	goto c
aX:
	aY = D
	goto D
aW:
	b1 = k + 1
	if uint32(b1) < uint32(D) {
		k = b1
		goto aV
	}
	goto aX
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
aR:
	if ar == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = Fn2929(m, bQ, b+40)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a0) < uint32(a1)) {
		cf = a0
		cg = ar
		ch = bW
		ci = bX
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = a0
aY:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a3))))
	a4 = at + -9
	if 23 < uint32(a4) {
		goto aZ
	}
	if int32(1)<<(uint(a4)%32)&8388627 != 0 {
		goto a0
	}
aZ:
	a5 = b + 80
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b5 == 0 {
		goto a1
	}
	dD = b5 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dD)
	Fn2914(m, a5, l1, at)
	a = m.M
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dF = dE + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dF)
a2:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 != -1 {
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
		dH = *(*int32)(unsafe.Add(a, uint32(b)+96))
		au = dH
		av = b6
		aw = base.I32_wrap_i64(int64(uint64(c7) >> 32))
		ax = base.I32_wrap_i64(c7)
		ay = b7
		goto x
	}
	Fn2931(m, w, as, b6)
	a = m.M
	bW = a2
	bX = at
	goto aL
a3:
	cf = a1
	cg = a4
	ch = a2
	ci = at
	goto y
a0:
	a6 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	if a1 != a6 {
		a3 = a6
		goto aY
	}
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 22
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dG
	goto a2
ai:
	az = B
	a7 = R
	a8 = 17
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if ct != 0 {
		goto a4
	}
	aD = A
	I = 22
	aE = ak
	aH = bx
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eh == 0 {
		goto E
	}
	if 9 < uint32(I) {
		goto E
	}
	if int32(1)<<(uint(I)%32)&888 != 0 {
		goto a5
	}
E:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ei
	eT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	Fn284(m, b)
	a = m.M
	goto a
F:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	Fn2937(m, b+40, b+80)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ej == 0 {
		goto a6
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	aF = b + 124
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cS = 0
	el = m.G0
	f = el - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	em = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = em + 524284
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	en = Fn435(m, b+80, f+12)
	a = m.M
	if en == cS {
		goto a7
	}
	bj = m.G1
	Fn223(m, bj+461777, 55, f+31, bj+524308, bj+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	cu = -1
	d0 = ct + cu
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d0)
	Fn2914(m, b+80, l1, aK)
	a = m.M
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cv = d1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cv)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cw != cu {
		d2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		eR = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aD = d2
		I = cw
		aE = a9
		aH = eR
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aA) < 9 {
		goto a8
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cx != aA {
		ba = cx
		goto a9
	}
	Fn2935(m, b)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = d3
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d4+ba<<2))) = a9
ba:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bc) < uint32(cB) {
		goto bb
	}
	x = bc
	y = 3
	z = bA
d:
	aD = x
	I = y
	aE = z&255<<8 | 1
	aH = bx
	goto p
a8:
	cy = b + 4
	if aA == 8 {
		goto bc
	}
	bb = b + 36
	cz = aA
	cA = cy
bd:
	*(*int32)(unsafe.Add(a, uint32(cA+cz<<2))) = a9
	d7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = d7 + 1
	goto ba
bc:
	Fn2935(m, b)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = cy
	cz = d5
	cA = d6
	goto bd
bb:
	cC = b + 4
	cD = bc
	F = cB
	bd = cv
	G = bA
be:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = cD
bf:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+H))))
	switch cF + -9 {
	case 0, 1, 4, 23:
		goto bg
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bh
	case 35:
		goto bi
	default:
	}
	if cF == 93 {
		goto bj
	}
bh:
	x = H
	y = 8
	z = G
	goto d
bk:
	x = bi
	y = 3
	z = Y
	goto d
G:
	if Y != 93 {
		goto bl
	}
	x = X
	y = 19
	z = G
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H + 1
	goto F
bi:
	aB = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aB
	cG = 6
	if uint32(F) <= uint32(aB) {
		x = aB
		y = cG
		z = G
		goto d
	}
	X = aB
bm:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(cE+X))))
	cH = Y + -9
	if 23 < uint32(cH) {
		goto G
	}
	if int32(1)<<(uint(cH)%32)&8388627 == 0 {
		goto G
	}
	bf = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bf
	if F != bf {
		X = bf
		goto bm
	}
	x = F
	y = cG
	z = G
	goto d
bn:
	x = F
	y = 3
	z = G
	goto d
bg:
	be = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	if F != be {
		H = be
		goto bf
	}
	goto bn
bl:
	if bd&255 != 0 {
		goto bo
	}
	cL = X
	cM = 22
bp:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = cL
	I = cM
	aE = eb
	aH = eS
	goto p
bq:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aC) < 9 {
		goto br
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cO != aC {
		bg = cO
		goto bs
	}
	Fn2935(m, b)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = ec
bs:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ed+bg<<2))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg + 1
bt:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bi) < uint32(cR) {
		cD = bi
		F = cR
		bd = cJ
		G = Y
		goto be
	}
	goto bk
bo:
	cI = -1
	d8 = bd + cI
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d8)
	Fn2914(m, b+80, l1, Y)
	a = m.M
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cJ = d9 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cK == cI {
		goto bq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cL = ea
	cM = cK
	goto bp
br:
	if aC != 8 {
		cP = aC
		bh = b + 36
		cQ = cC
		goto bu
	}
	Fn2935(m, b)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cP = ee
	bh = cC
	cQ = ef
bu:
	*(*int32)(unsafe.Add(a, uint32(cQ+cP<<2))) = cN
	eg = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = eg + 1
	goto bt
a5:
	Fn2936(m, b+80)
	a = m.M
	goto F
a6:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eq
	goto a
bv:
	Fn656(m, b+80)
	a = m.M
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	ep = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ep
	goto a
a7:
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = eo
	e4 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	m.G0 = f + 32
	goto bv
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	goto a
ag:
	if uint32(q) < 2 {
		goto bw
	}
	bk = m.Env.PyUnicode_New(m, q, int32(127))
	a = m.M
	if bk == 0 {
		goto bx
	}
	cV = m.Env.PyUnicode_DATA(m, bk)
	a = m.M
	if q == 0 {
		goto by
	}
	base.MemoryCopy(m, cV, aG, q)
by:
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(cV+q))) = uint8(es)
	bl = bk
	goto m
bx:
	eu = m.G1
	Fn167(m, eu+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	cW = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cW != 0 {
		bl = cW
		goto m
	}
	et = m.G1
	Fn167(m, et+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bm = j
	goto ab
l:
	J = 6
	K = bm
	goto e
ac:
	cX = 6
	goto ad
ae:
	cY = aj
	goto af
U:
	br = u
	goto V
r:
	Z = 6
	aa = br
	goto g
W:
	c0 = 6
	goto X
Y:
	c1 = ah
	goto Z
O:
	bu = s
	goto P
q:
	ab = 6
	ac = bu
	goto f
Q:
	c3 = 6
	goto R
S:
	c4 = ae
	goto T
}
func Fn2915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, c8, b, aI, c9, ad, ae, r, af, L, s, da, ag, ah, t, ai int32
	var N, u, db, O, aj, v, P, Q, j, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, bB, bC, bD, bE, dm, dn, aJ, ak, bF, do, A, aK, bG int32
	var bH, aL, dp, w, bI, dq, aM, al, c, bJ, B, bK, R, g, dr, d int32
	var bL, am, ds, an, dt, C, du, bM, aN, bN, bO, ao, bP, bQ, ap, bR int32
	var aO, aP, bS, aQ, aR, aq, aS, aT, bT, dv, dw, dx, dy, bU, bV, dz int32
	var aU, bW, bX, e, dA, i, aV, D, bY, E, bZ, aW, k, b0, aX, dB int32
	var dC, b1, aY, aZ, b2, b3, ar, b4, as, a0, a1, a2, a3, at, a4, a5 int32
	var b5, dD, dE, dF, dG, b6, b7, dH, a6, b8, dI, dJ, dK, b9, dL, dM int32
	var ca, dN, dO, dP, cb, dQ, dR, dS, dT, cc, dU, dV, cd, ce, dW, dX int32
	var cf, cg, ch, ci, au, av, aw, ax, ay, cj, ck, S, T, U, V, W int32
	var cl, cm, az, a7, a8, cn, co, cp, l, n, o, p, h, dY, cq, cr int32
	var dZ, cs, ct, cu, d0, d1, cv, a9, cw, d2, aA, cx, d3, ba, d4, cy int32
	var d5, d6, bb, cz, cA, d7, bc, cB, cC, cD, F, bd, G, cE, H, cF int32
	var be, aB, cG, X, Y, cH, bf, cI, d8, d9, cJ, cK, ea, cL, cM, eb int32
	var cN, aC, cO, ec, bg, ed, ee, ef, cP, bh, cQ, eg, bi, cR, x, y int32
	var z, aD, I, aE, eh, ei, ej, aF, ek, cS, el, f, em, en, bj, eo int32
	var ep, eq, q, cT, aG, cU, er, bk, cV, es, cW, et, eu, bl, bm, bn int32
	var ev, bo, ew, bp, ex, bq, ey, cX, cY, J, K, br, cZ, ez, bs, eA int32
	var bt, eB, c0, c1, Z, aa, bu, c2, eC, bv, eD, bw, eE, c3, c4, ab int32
	var ac int32
	var bx, eF, eG, eH, eI, eJ, eK, eL, eM, c5, c6, eN, eO, eP, eQ, by int64
	var c7, bz, eR, eS, aH, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6 int64
	_, _, _, _, _, _ = da, db, dc, ey, eB, eE
	bA = 0
	bx = 0
	c8 = m.G0
	b = c8 - 144
	m.G0 = b
	aI = l2 & 255
	switch aI + -91 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto I
	case 11:
		goto J
	case 19:
		goto K
	case 25:
		goto L
	case 32:
		goto M
	default:
	}
	if aI == 34 {
		goto N
	}
I:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2941(m, l0, l1+12, l2, c9)
	a = m.M
a:
	m.G0 = b + 144
	return
i:
	if uint32(r) < uint32(s) {
		goto O
	}
	bu = r
P:
	if uint32(s) <= uint32(r) {
		goto q
	}
	c2 = 10
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if eC != 117 {
		ab = c2
		ac = r
		goto f
	}
	bv = ad + 2
	if uint32(s) <= uint32(bv) {
		goto q
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(af+bv))))
	if eD != 108 {
		ab = c2
		ac = bv
		goto f
	}
	if uint32(s) <= uint32(L) {
		ab = 6
		ac = bu
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af+L))))
	eE = base.B2i32(bw == 108)
	if bw == 108 {
		goto Q
	}
	c3 = 10
R:
	if bw == 108 {
		goto S
	}
	c4 = L
T:
	ab = c3
	ac = c4
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
j:
	if uint32(t) < uint32(u) {
		goto U
	}
	br = t
V:
	if uint32(u) <= uint32(t) {
		goto r
	}
	cZ = 10
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ai+t))))
	if ez != 114 {
		Z = cZ
		aa = t
		goto g
	}
	bs = ag + 2
	if uint32(u) <= uint32(bs) {
		goto r
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bs))))
	if eA != 117 {
		Z = cZ
		aa = bs
		goto g
	}
	if uint32(u) <= uint32(N) {
		Z = 6
		aa = br
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ai+N))))
	eB = base.B2i32(bt == 101)
	if bt == 101 {
		goto W
	}
	c0 = 10
X:
	if bt == 101 {
		goto Y
	}
	c1 = N
Z:
	Z = c0
	aa = c1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
k:
	if uint32(v) < uint32(j) {
		goto aa
	}
	bm = v
ab:
	if uint32(j) <= uint32(v) {
		goto l
	}
	bn = 10
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(P+v))))
	if ev != 97 {
		J = bn
		K = v
		goto e
	}
	bo = O + 2
	if uint32(j) <= uint32(bo) {
		goto l
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(P+bo))))
	if ew != 108 {
		J = bn
		K = bo
		goto e
	}
	bp = O + 3
	if uint32(j) <= uint32(bp) {
		goto l
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(P+bp))))
	if ex != 115 {
		J = bn
		K = bp
		goto e
	}
	if uint32(j) <= uint32(Q) {
		J = 6
		K = bm
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	ey = base.B2i32(bq == 101)
	if bq == 101 {
		goto ac
	}
	cX = 10
ad:
	if bq == 101 {
		goto ae
	}
	cY = Q
af:
	J = cX
	K = cY
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
s:
	if cT&1 != 0 {
		goto ag
	}
	cU = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cU != 0 {
		bl = cU
		goto m
	}
	er = m.G1
	Fn167(m, er+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if aK != 93 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	dZ = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dZ
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
b:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dY == 0 {
		goto u
	}
	if 9 < uint32(h) {
		goto u
	}
	if int32(1)<<(uint(h)%32)&888 != 0 {
		goto h
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cr
	if cr != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
v:
	l = cn
	n = co
	o = base.I32_wrap_i64(int64(uint64(bz) >> 32))
	p = base.I32_wrap_i64(bz)
	h = cp
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az
	cn = az
	co = a7
	cp = a8
	bz = bx
	goto v
w:
	if bK != 125 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B + 1
	goto h
o:
	cl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cl {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cm
	if cm != 0 {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	l = S
	n = T
	o = U
	p = V
	h = W
	goto b
x:
	cj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cj {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ck
	if ck != 0 {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	l = au
	n = av
	o = aw
	p = ax
	h = ay
	goto b
y:
	au = cf
	av = cg
	aw = ch
	ax = ci
	ay = 6
	goto x
aj:
	dX = m.G1
	Fn167(m, dX+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = m.G1
	Fn167(m, dW+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cd = 0
	ce = m.Env.PyList_New(m, cd)
	a = m.M
	if ce == cd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ce
	goto a
am:
	dS = *(*int32)(unsafe.Add(a, uint32(P+v)))
	if dS != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aj
	dT = m.G31
	cc = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < cc {
		goto an
	}
	dU = m.G31
	*(*int32)(unsafe.Add(a, uint32(dU))) = cc + 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dV = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dV
	goto a
ao:
	ca = ai + t
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(ca+2))))
	if dN|dO<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ah
	dP = m.G19
	cb = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < cb {
		goto ap
	}
	dQ = m.G19
	*(*int32)(unsafe.Add(a, uint32(dQ))) = cb + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dR = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dR
	goto a
aq:
	b8 = af + r
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b8+2))))
	if dI|dJ<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	dK = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < b9 {
		goto ar
	}
	dL = m.G15
	*(*int32)(unsafe.Add(a, uint32(dL))) = b9 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dM = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dM
	goto a
M:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto ak
	}
	bI = 4
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = dq + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(al) <= uint32(aM) {
		az = aM
		a7 = aI
		a8 = bI
		goto n
	}
	c = l1 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aM
as:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+B))))
	R = bK + -9
	if 25 < uint32(R) {
		goto w
	}
	if int32(1)<<(uint(R)%32)&8388627 != 0 {
		goto at
	}
	if R != 25 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	g = b + 80
	dr = m.G0
	d = dr - 48
	m.G0 = d
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, d+24, bL, am, ds, l1, 0)
	a = m.M
	eF = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eG
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dt != 1 {
		goto au
	}
	eH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = eI
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
z:
	m.G0 = d + 48
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP != -1 {
		cn = bO
		co = ao
		cp = bP
		bz = c5
		goto v
	}
	if ao == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	bQ = l1 + 24
	ap = Fn2929(m, bQ, b)
	a = m.M
	bR = 6
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aO) < uint32(aP) {
		goto av
	}
	S = aO
	T = ao
	U = al
	V = bJ
	W = bR
	goto o
H:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = dn + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ak) <= uint32(aJ) {
		aL = aJ
		goto aw
	}
	bF = b + 132
	do = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = aJ
ax:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(do+A))))
	bG = aK + -9
	if 23 < uint32(bG) {
		goto t
	}
	if int32(1)<<(uint(bG)%32)&8388627 == 0 {
		goto t
	}
	bH = A + 1
	if ak != bH {
		A = bH
		goto ax
	}
	aL = ak
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aL
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dp != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
N:
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	df = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+80, dd, de, df, l1, base.B2i32(dg == 2))
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dh != 0 {
		goto ay
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dl
	q = dj
	cT = di
	aG = dk
	goto s
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = O + 5
	v = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = O + 4
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dc = base.B2i32(uint32(j) <= uint32(Q))
	if uint32(j) <= uint32(Q) {
		goto k
	}
	if uint32(v) <= uint32(aj) {
		goto am
	}
	goto k
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = ag + 4
	t = ag + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = ag + 3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = base.B2i32(uint32(u) <= uint32(N))
	if uint32(u) <= uint32(N) {
		goto j
	}
	if uint32(t) <= uint32(ah) {
		goto ao
	}
	goto j
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = ad + 4
	r = ad + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ad + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	da = base.B2i32(uint32(s) <= uint32(L))
	if uint32(s) <= uint32(L) {
		goto i
	}
	if uint32(r) <= uint32(ae) {
		goto aq
	}
	goto i
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == -1 {
		q = bC
		cT = bB
		aG = bD
		goto s
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dm
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	goto a
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = aO
az:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR))))
	aS = aq + -9
	if 23 < uint32(aS) {
		goto aA
	}
	if int32(1)<<(uint(aS)%32)&8388627 != 0 {
		goto aB
	}
aA:
	aT = b + 80
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bT == 0 {
		goto aC
	}
	dv = bT + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dv)
	Fn2915(m, aT, l1, aq)
	a = m.M
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dx = dw + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dx)
aD:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bV == -1 {
		goto aE
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = dz
	T = bU
	U = base.I32_wrap_i64(int64(uint64(c6) >> 32))
	V = base.I32_wrap_i64(c6)
	W = bV
	goto o
aF:
	az = al
	a7 = R
	a8 = bI
	goto n
at:
	bS = B + 1
	if al != bS {
		B = bS
		goto as
	}
	goto aF
au:
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eK
	if uint32(am) <= uint32(an) {
		aN = an
		goto A
	}
	C = an
aG:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C))))
	switch du + -9 {
	case 0, 1, 4, 23:
		goto aH
	default:
	case 49:
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	bN = C
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN
	goto z
aI:
	eL = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	bN = aN
	goto aJ
aK:
	aN = am
	goto A
aH:
	bM = C + 1
	if am != bM {
		C = bM
		goto aG
	}
	goto aK
aE:
	Fn2931(m, w, ap, bU)
	a = m.M
	bW = aQ
	bX = aq
aL:
	e = b + 80
	dA = m.G0
	i = dA - 32
	m.G0 = i
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(D) <= uint32(aV) {
		b2 = aV
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aV
aM:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+E))))
	switch bZ + -9 {
	case 0, 1, 4, 23:
		goto aN
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto aO
	case 35:
		goto aP
	default:
	}
	if bZ == 125 {
		goto aQ
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = i + 32
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b4 == -1 {
		goto aR
	}
	l = b3
	n = ar
	o = base.I32_wrap_i64(int64(uint64(by) >> 32))
	p = base.I32_wrap_i64(by)
	h = b4
	goto b
aS:
	S = aP
	T = aS
	U = aQ
	V = aq
	W = bR
	goto o
aB:
	aU = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	if aP != aU {
		aR = aU
		goto az
	}
	goto aS
aC:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 22
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = dy
	goto aD
C:
	if b0 == 125 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
aU:
	b2 = D
	goto B
aN:
	aZ = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	if D != aZ {
		E = aZ
		goto aM
	}
	goto aU
aQ:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	goto c
aP:
	aW = E + 1
	if uint32(D) <= uint32(aW) {
		aY = aW
		goto D
	}
	k = aW
aV:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bY+k))))
	aX = b0 + -9
	if 25 < uint32(aX) {
		goto C
	}
	if int32(1)<<(uint(aX)%32)&8388627 != 0 {
		goto aW
	}
	if aX != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Fn2928(m, i+12, c, l1)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dB != -1 {
		dC = *(*int32)(unsafe.Add(a, uint32(i)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = dC
		eN = *(*int64)(unsafe.Add(a, uint32(i)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = eN
		eO = *(*int64)(unsafe.Add(a, uint32(i)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = eO
		goto c
	}
	eP = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	goto c
aX:
	aY = D
	goto D
aW:
	b1 = k + 1
	if uint32(b1) < uint32(D) {
		k = b1
		goto aV
	}
	goto aX
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
aR:
	if ar == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = Fn2929(m, bQ, b+40)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a0) < uint32(a1)) {
		cf = a0
		cg = ar
		ch = bW
		ci = bX
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = a0
aY:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a3))))
	a4 = at + -9
	if 23 < uint32(a4) {
		goto aZ
	}
	if int32(1)<<(uint(a4)%32)&8388627 != 0 {
		goto a0
	}
aZ:
	a5 = b + 80
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b5 == 0 {
		goto a1
	}
	dD = b5 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dD)
	Fn2915(m, a5, l1, at)
	a = m.M
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dF = dE + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dF)
a2:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b7 != -1 {
		c7 = *(*int64)(unsafe.Add(a, uint32(b)+88))
		dH = *(*int32)(unsafe.Add(a, uint32(b)+96))
		au = dH
		av = b6
		aw = base.I32_wrap_i64(int64(uint64(c7) >> 32))
		ax = base.I32_wrap_i64(c7)
		ay = b7
		goto x
	}
	Fn2931(m, w, as, b6)
	a = m.M
	bW = a2
	bX = at
	goto aL
a3:
	cf = a1
	cg = a4
	ch = a2
	ci = at
	goto y
a0:
	a6 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	if a1 != a6 {
		a3 = a6
		goto aY
	}
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 22
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dG
	goto a2
ai:
	az = B
	a7 = R
	a8 = 17
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	*(*int32)(unsafe.Add(a, uint32(b))) = cs
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if ct != 0 {
		goto a4
	}
	aD = A
	I = 22
	aE = ak
	aH = bx
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eh == 0 {
		goto E
	}
	if 9 < uint32(I) {
		goto E
	}
	if int32(1)<<(uint(I)%32)&888 != 0 {
		goto a5
	}
E:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ei
	eT = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eU
	Fn284(m, b)
	a = m.M
	goto a
F:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eZ
	Fn2937(m, b+40, b+80)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ej == 0 {
		goto a6
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e3
	aF = b + 124
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cS = 0
	el = m.G0
	f = el - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cS
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	em = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = em + 524284
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	en = Fn435(m, b+80, f+12)
	a = m.M
	if en == cS {
		goto a7
	}
	bj = m.G1
	Fn223(m, bj+461777, 55, f+31, bj+524308, bj+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	cu = -1
	d0 = ct + cu
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d0)
	Fn2915(m, b+80, l1, aK)
	a = m.M
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cv = d1 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cv)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cw != cu {
		d2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		eR = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aD = d2
		I = cw
		aE = a9
		aH = eR
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aA) < 9 {
		goto a8
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cx != aA {
		ba = cx
		goto a9
	}
	Fn2935(m, b)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = d3
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d4+ba<<2))) = a9
ba:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bc) < uint32(cB) {
		goto bb
	}
	x = bc
	y = 3
	z = bA
d:
	aD = x
	I = y
	aE = z&255<<8 | 1
	aH = bx
	goto p
a8:
	cy = b + 4
	if aA == 8 {
		goto bc
	}
	bb = b + 36
	cz = aA
	cA = cy
bd:
	*(*int32)(unsafe.Add(a, uint32(cA+cz<<2))) = a9
	d7 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = d7 + 1
	goto ba
bc:
	Fn2935(m, b)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = cy
	cz = d5
	cA = d6
	goto bd
bb:
	cC = b + 4
	cD = bc
	F = cB
	bd = cv
	G = bA
be:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = cD
bf:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE+H))))
	switch cF + -9 {
	case 0, 1, 4, 23:
		goto bg
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bh
	case 35:
		goto bi
	default:
	}
	if cF == 93 {
		goto bj
	}
bh:
	x = H
	y = 8
	z = G
	goto d
bk:
	x = bi
	y = 3
	z = Y
	goto d
G:
	if Y != 93 {
		goto bl
	}
	x = X
	y = 19
	z = G
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H + 1
	goto F
bi:
	aB = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aB
	cG = 6
	if uint32(F) <= uint32(aB) {
		x = aB
		y = cG
		z = G
		goto d
	}
	X = aB
bm:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(cE+X))))
	cH = Y + -9
	if 23 < uint32(cH) {
		goto G
	}
	if int32(1)<<(uint(cH)%32)&8388627 == 0 {
		goto G
	}
	bf = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bf
	if F != bf {
		X = bf
		goto bm
	}
	x = F
	y = cG
	z = G
	goto d
bn:
	x = F
	y = 3
	z = G
	goto d
bg:
	be = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	if F != be {
		H = be
		goto bf
	}
	goto bn
bl:
	if bd&255 != 0 {
		goto bo
	}
	cL = X
	cM = 22
bp:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = cL
	I = cM
	aE = eb
	aH = eS
	goto p
bq:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aC) < 9 {
		goto br
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cO != aC {
		bg = cO
		goto bs
	}
	Fn2935(m, b)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = ec
bs:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ed+bg<<2))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg + 1
bt:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bi) < uint32(cR) {
		cD = bi
		F = cR
		bd = cJ
		G = Y
		goto be
	}
	goto bk
bo:
	cI = -1
	d8 = bd + cI
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d8)
	Fn2915(m, b+80, l1, Y)
	a = m.M
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cJ = d9 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cK == cI {
		goto bq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cL = ea
	cM = cK
	goto bp
br:
	if aC != 8 {
		cP = aC
		bh = b + 36
		cQ = cC
		goto bu
	}
	Fn2935(m, b)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cP = ee
	bh = cC
	cQ = ef
bu:
	*(*int32)(unsafe.Add(a, uint32(cQ+cP<<2))) = cN
	eg = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = eg + 1
	goto bt
a5:
	Fn2936(m, b+80)
	a = m.M
	goto F
a6:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eq
	goto a
bv:
	Fn656(m, b+80)
	a = m.M
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	ep = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ep
	goto a
a7:
	eo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = eo
	e4 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ek
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	m.G0 = f + 32
	goto bv
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	goto a
ag:
	if uint32(q) < 2 {
		goto bw
	}
	bk = m.Env.PyUnicode_New(m, q, int32(127))
	a = m.M
	if bk == 0 {
		goto bx
	}
	cV = m.Env.PyUnicode_DATA(m, bk)
	a = m.M
	if q == 0 {
		goto by
	}
	base.MemoryCopy(m, cV, aG, q)
by:
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(cV+q))) = uint8(es)
	bl = bk
	goto m
bx:
	eu = m.G1
	Fn167(m, eu+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	cW = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cW != 0 {
		bl = cW
		goto m
	}
	et = m.G1
	Fn167(m, et+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bm = j
	goto ab
l:
	J = 6
	K = bm
	goto e
ac:
	cX = 6
	goto ad
ae:
	cY = aj
	goto af
U:
	br = u
	goto V
r:
	Z = 6
	aa = br
	goto g
W:
	c0 = 6
	goto X
Y:
	c1 = ah
	goto Z
O:
	bu = s
	goto P
q:
	ab = 6
	ac = bu
	goto f
Q:
	c3 = 6
	goto R
S:
	c4 = ae
	goto T
}
func Fn2919(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, c7, b, aI, c8, ad, ae, r, af, L, s, c9, ag, ah, t, ai int32
	var N, u, da, O, aj, v, P, Q, j, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, bB, bC, bD, bE, dl, dm, aJ, ak, bF, dn, A, aK, bG int32
	var bH, aL, do, w, bI, dp, aM, al, c, bJ, B, bK, R, g, dq, d int32
	var bL, am, dr, an, ds, C, dt, bM, aN, bN, bO, ao, bP, ap, bQ, aO int32
	var aP, bR, aQ, aR, aq, aS, aT, bS, du, dv, dw, dx, bT, bU, dy, aU int32
	var bV, bW, e, dz, i, aV, D, bX, E, bY, aW, k, bZ, aX, dA, dB int32
	var b0, aY, aZ, b1, b2, ar, b3, as, a0, a1, a2, a3, at, a4, a5, b4 int32
	var dC, dD, dE, dF, b5, b6, dG, a6, b7, dH, dI, dJ, b8, dK, dL, b9 int32
	var dM, dN, dO, ca, dP, dQ, dR, dS, cb, dT, dU, cc, cd, dV, dW, ce int32
	var cf, cg, ch, au, av, aw, ax, ay, ci, cj, S, T, U, V, W, ck int32
	var cl, az, a7, a8, cm, cn, co, l, n, o, p, h, dX, cp, cq, dY int32
	var cr, cs, ct, dZ, d0, cu, a9, cv, d1, aA, cw, d2, ba, d3, cx, d4 int32
	var d5, bb, cy, cz, d6, bc, cA, cB, cC, F, bd, G, cD, H, cE, be int32
	var aB, cF, X, Y, cG, bf, cH, d7, d8, cI, cJ, d9, cK, cL, ea, cM int32
	var aC, cN, eb, bg, ec, ed, ee, cO, bh, cP, ef, bi, cQ, x, y, z int32
	var aD, I, aE, eg, eh, ei, aF, ej, cR, ek, f, el, em, bj, en, eo int32
	var ep, q, cS, aG, cT, eq, bk, cU, er, cV, es, et, bl, bm, bn, eu int32
	var bo, ev, bp, ew, bq, ex, cW, cX, J, K, br, cY, ey, bs, ez, bt int32
	var eA, cZ, c0, Z, aa, bu, c1, eB, bv, eC, bw, eD, c2, c3, ab, ac int32
	var bx, eE, eF, eG, eH, eI, eJ, eK, eL, c4, c5, eM, eN, eO, eP, by int64
	var c6, bz, eQ, eR, aH, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5 int64
	_, _, _, _, _, _ = c9, da, db, ex, eA, eD
	bA = 0
	bx = 0
	c7 = m.G0
	b = c7 - 144
	m.G0 = b
	aI = l2 & 255
	switch aI + -91 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto I
	case 11:
		goto J
	case 19:
		goto K
	case 25:
		goto L
	case 32:
		goto M
	default:
	}
	if aI == 34 {
		goto N
	}
I:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2926(m, l0, l1+12, l2, c8)
	a = m.M
a:
	m.G0 = b + 144
	return
i:
	if uint32(r) < uint32(s) {
		goto O
	}
	bu = r
P:
	if uint32(s) <= uint32(r) {
		goto q
	}
	c1 = 10
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if eB != 117 {
		ab = c1
		ac = r
		goto f
	}
	bv = ad + 2
	if uint32(s) <= uint32(bv) {
		goto q
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(af+bv))))
	if eC != 108 {
		ab = c1
		ac = bv
		goto f
	}
	if uint32(s) <= uint32(L) {
		ab = 6
		ac = bu
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af+L))))
	eD = base.B2i32(bw == 108)
	if bw == 108 {
		goto Q
	}
	c2 = 10
R:
	if bw == 108 {
		goto S
	}
	c3 = L
T:
	ab = c2
	ac = c3
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
j:
	if uint32(t) < uint32(u) {
		goto U
	}
	br = t
V:
	if uint32(u) <= uint32(t) {
		goto r
	}
	cY = 10
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ai+t))))
	if ey != 114 {
		Z = cY
		aa = t
		goto g
	}
	bs = ag + 2
	if uint32(u) <= uint32(bs) {
		goto r
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bs))))
	if ez != 117 {
		Z = cY
		aa = bs
		goto g
	}
	if uint32(u) <= uint32(N) {
		Z = 6
		aa = br
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ai+N))))
	eA = base.B2i32(bt == 101)
	if bt == 101 {
		goto W
	}
	cZ = 10
X:
	if bt == 101 {
		goto Y
	}
	c0 = N
Z:
	Z = cZ
	aa = c0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
k:
	if uint32(v) < uint32(j) {
		goto aa
	}
	bm = v
ab:
	if uint32(j) <= uint32(v) {
		goto l
	}
	bn = 10
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(P+v))))
	if eu != 97 {
		J = bn
		K = v
		goto e
	}
	bo = O + 2
	if uint32(j) <= uint32(bo) {
		goto l
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(P+bo))))
	if ev != 108 {
		J = bn
		K = bo
		goto e
	}
	bp = O + 3
	if uint32(j) <= uint32(bp) {
		goto l
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(P+bp))))
	if ew != 115 {
		J = bn
		K = bp
		goto e
	}
	if uint32(j) <= uint32(Q) {
		J = 6
		K = bm
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	ex = base.B2i32(bq == 101)
	if bq == 101 {
		goto ac
	}
	cW = 10
ad:
	if bq == 101 {
		goto ae
	}
	cX = Q
af:
	J = cW
	K = cX
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
s:
	if cS&1 != 0 {
		goto ag
	}
	cT = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cT != 0 {
		bl = cT
		goto m
	}
	eq = m.G1
	Fn167(m, eq+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if aK != 93 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	dY = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dY
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
b:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dX == 0 {
		goto u
	}
	if 9 < uint32(h) {
		goto u
	}
	if int32(1)<<(uint(h)%32)&888 != 0 {
		goto h
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
v:
	l = cm
	n = cn
	o = base.I32_wrap_i64(int64(uint64(bz) >> 32))
	p = base.I32_wrap_i64(bz)
	h = co
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az
	cm = az
	cn = a7
	co = a8
	bz = bx
	goto v
w:
	if bK != 125 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B + 1
	goto h
o:
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	l = S
	n = T
	o = U
	p = V
	h = W
	goto b
x:
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ci {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cj
	if cj != 0 {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	l = au
	n = av
	o = aw
	p = ax
	h = ay
	goto b
y:
	au = ce
	av = cf
	aw = cg
	ax = ch
	ay = 6
	goto x
aj:
	dW = m.G1
	Fn167(m, dW+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dV = m.G1
	Fn167(m, dV+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cc = 0
	cd = m.Env.PyList_New(m, cc)
	a = m.M
	if cd == cc {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd
	goto a
am:
	dR = *(*int32)(unsafe.Add(a, uint32(P+v)))
	if dR != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aj
	dS = m.G31
	cb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < cb {
		goto an
	}
	dT = m.G31
	*(*int32)(unsafe.Add(a, uint32(dT))) = cb + 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dU = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU
	goto a
ao:
	b9 = ai + t
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b9+2))))
	if dM|dN<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ah
	dO = m.G19
	ca = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ca {
		goto ap
	}
	dP = m.G19
	*(*int32)(unsafe.Add(a, uint32(dP))) = ca + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dQ = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dQ
	goto a
aq:
	b7 = af + r
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b7+2))))
	if dH|dI<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	dJ = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < b8 {
		goto ar
	}
	dK = m.G15
	*(*int32)(unsafe.Add(a, uint32(dK))) = b8 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dL = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dL
	goto a
M:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto ak
	}
	bI = 4
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = dp + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(al) <= uint32(aM) {
		az = aM
		a7 = aI
		a8 = bI
		goto n
	}
	c = l1 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aM
as:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+B))))
	R = bK + -9
	if 25 < uint32(R) {
		goto w
	}
	if int32(1)<<(uint(R)%32)&8388627 != 0 {
		goto at
	}
	if R != 25 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	g = b + 80
	dq = m.G0
	d = dq - 48
	m.G0 = d
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, d+24, bL, am, dr, l1, 0)
	a = m.M
	eE = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eF
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ds != 1 {
		goto au
	}
	eG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = eH
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
z:
	m.G0 = d + 48
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP != -1 {
		cm = bO
		cn = ao
		co = bP
		bz = c4
		goto v
	}
	if ao == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = Fn2953(m, b)
	a = m.M
	bQ = 6
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aO) < uint32(aP) {
		goto av
	}
	S = aO
	T = ao
	U = al
	V = bJ
	W = bQ
	goto o
H:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = dm + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ak) <= uint32(aJ) {
		aL = aJ
		goto aw
	}
	bF = b + 132
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = aJ
ax:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(dn+A))))
	bG = aK + -9
	if 23 < uint32(bG) {
		goto t
	}
	if int32(1)<<(uint(bG)%32)&8388627 == 0 {
		goto t
	}
	bH = A + 1
	if ak != bH {
		A = bH
		goto ax
	}
	aL = ak
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aL
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if do != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
N:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+80, dc, dd, de, l1, base.B2i32(df == 2))
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dg != 0 {
		goto ay
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	di = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dk
	q = di
	cS = dh
	aG = dj
	goto s
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = O + 5
	v = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = O + 4
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = base.B2i32(uint32(j) <= uint32(Q))
	if uint32(j) <= uint32(Q) {
		goto k
	}
	if uint32(v) <= uint32(aj) {
		goto am
	}
	goto k
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = ag + 4
	t = ag + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = ag + 3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	da = base.B2i32(uint32(u) <= uint32(N))
	if uint32(u) <= uint32(N) {
		goto j
	}
	if uint32(t) <= uint32(ah) {
		goto ao
	}
	goto j
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = ad + 4
	r = ad + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ad + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c9 = base.B2i32(uint32(s) <= uint32(L))
	if uint32(s) <= uint32(L) {
		goto i
	}
	if uint32(r) <= uint32(ae) {
		goto aq
	}
	goto i
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == -1 {
		q = bC
		cS = bB
		aG = bD
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	goto a
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = aO
az:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR))))
	aS = aq + -9
	if 23 < uint32(aS) {
		goto aA
	}
	if int32(1)<<(uint(aS)%32)&8388627 != 0 {
		goto aB
	}
aA:
	aT = b + 80
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bS == 0 {
		goto aC
	}
	du = bS + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(du)
	Fn2919(m, aT, l1, aq)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dw = dv + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dw)
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bU == -1 {
		goto aE
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = dy
	T = bT
	U = base.I32_wrap_i64(int64(uint64(c5) >> 32))
	V = base.I32_wrap_i64(c5)
	W = bU
	goto o
aF:
	az = al
	a7 = R
	a8 = bI
	goto n
at:
	bR = B + 1
	if al != bR {
		B = bR
		goto as
	}
	goto aF
au:
	eI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eJ
	if uint32(am) <= uint32(an) {
		aN = an
		goto A
	}
	C = an
aG:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C))))
	switch dt + -9 {
	case 0, 1, 4, 23:
		goto aH
	default:
	case 49:
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	bN = C
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN
	goto z
aI:
	eK = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	bN = aN
	goto aJ
aK:
	aN = am
	goto A
aH:
	bM = C + 1
	if am != bM {
		C = bM
		goto aG
	}
	goto aK
aE:
	Fn2931(m, w, ap, bT)
	a = m.M
	bV = aQ
	bW = aq
aL:
	e = b + 80
	dz = m.G0
	i = dz - 32
	m.G0 = i
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(D) <= uint32(aV) {
		b1 = aV
		goto B
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aV
aM:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+E))))
	switch bY + -9 {
	case 0, 1, 4, 23:
		goto aN
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto aO
	case 35:
		goto aP
	default:
	}
	if bY == 125 {
		goto aQ
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = i + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b3 == -1 {
		goto aR
	}
	l = b2
	n = ar
	o = base.I32_wrap_i64(int64(uint64(by) >> 32))
	p = base.I32_wrap_i64(by)
	h = b3
	goto b
aS:
	S = aP
	T = aS
	U = aQ
	V = aq
	W = bQ
	goto o
aB:
	aU = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	if aP != aU {
		aR = aU
		goto az
	}
	goto aS
aC:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 22
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = dx
	goto aD
C:
	if bZ == 125 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
aU:
	b1 = D
	goto B
aN:
	aZ = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	if D != aZ {
		E = aZ
		goto aM
	}
	goto aU
aQ:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	goto c
aP:
	aW = E + 1
	if uint32(D) <= uint32(aW) {
		aY = aW
		goto D
	}
	k = aW
aV:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bX+k))))
	aX = bZ + -9
	if 25 < uint32(aX) {
		goto C
	}
	if int32(1)<<(uint(aX)%32)&8388627 != 0 {
		goto aW
	}
	if aX != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Fn2928(m, i+12, c, l1)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dA != -1 {
		dB = *(*int32)(unsafe.Add(a, uint32(i)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = dB
		eM = *(*int64)(unsafe.Add(a, uint32(i)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(i)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = eN
		goto c
	}
	eO = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	goto c
aX:
	aY = D
	goto D
aW:
	b0 = k + 1
	if uint32(b0) < uint32(D) {
		k = b0
		goto aV
	}
	goto aX
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
aR:
	if ar == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = Fn2953(m, b+40)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a0) < uint32(a1)) {
		ce = a0
		cf = ar
		cg = bV
		ch = bW
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = a0
aY:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a3))))
	a4 = at + -9
	if 23 < uint32(a4) {
		goto aZ
	}
	if int32(1)<<(uint(a4)%32)&8388627 != 0 {
		goto a0
	}
aZ:
	a5 = b + 80
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b4 == 0 {
		goto a1
	}
	dC = b4 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dC)
	Fn2919(m, a5, l1, at)
	a = m.M
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dE = dD + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dE)
a2:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b6 != -1 {
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+96))
		au = dG
		av = b5
		aw = base.I32_wrap_i64(int64(uint64(c6) >> 32))
		ax = base.I32_wrap_i64(c6)
		ay = b6
		goto x
	}
	Fn2931(m, w, as, b5)
	a = m.M
	bV = a2
	bW = at
	goto aL
a3:
	ce = a1
	cf = a4
	cg = a2
	ch = at
	goto y
a0:
	a6 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	if a1 != a6 {
		a3 = a6
		goto aY
	}
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 22
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dF
	goto a2
ai:
	az = B
	a7 = R
	a8 = 17
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cs != 0 {
		goto a4
	}
	aD = A
	I = 22
	aE = ak
	aH = bx
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eg == 0 {
		goto E
	}
	if 9 < uint32(I) {
		goto E
	}
	if int32(1)<<(uint(I)%32)&888 != 0 {
		goto a5
	}
E:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eh
	eS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eT
	Fn284(m, b)
	a = m.M
	goto a
F:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	Fn2937(m, b+40, b+80)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ei == 0 {
		goto a6
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	aF = b + 124
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = 0
	ek = m.G0
	f = ek - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = el + 524284
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	em = Fn435(m, b+80, f+12)
	a = m.M
	if em == cR {
		goto a7
	}
	bj = m.G1
	Fn223(m, bj+461777, 55, f+31, bj+524308, bj+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	ct = -1
	dZ = cs + ct
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dZ)
	Fn2919(m, b+80, l1, aK)
	a = m.M
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cu = d0 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cu)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cv != ct {
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		eQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aD = d1
		I = cv
		aE = a9
		aH = eQ
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aA) < 9 {
		goto a8
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cw != aA {
		ba = cw
		goto a9
	}
	Fn2935(m, b)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = d2
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d3+ba<<2))) = a9
ba:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bc) < uint32(cA) {
		goto bb
	}
	x = bc
	y = 3
	z = bA
d:
	aD = x
	I = y
	aE = z&255<<8 | 1
	aH = bx
	goto p
a8:
	cx = b + 4
	if aA == 8 {
		goto bc
	}
	bb = b + 36
	cy = aA
	cz = cx
bd:
	*(*int32)(unsafe.Add(a, uint32(cz+cy<<2))) = a9
	d6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = d6 + 1
	goto ba
bc:
	Fn2935(m, b)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = cx
	cy = d4
	cz = d5
	goto bd
bb:
	cB = b + 4
	cC = bc
	F = cA
	bd = cu
	G = bA
be:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = cC
bf:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+H))))
	switch cE + -9 {
	case 0, 1, 4, 23:
		goto bg
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bh
	case 35:
		goto bi
	default:
	}
	if cE == 93 {
		goto bj
	}
bh:
	x = H
	y = 8
	z = G
	goto d
bk:
	x = bi
	y = 3
	z = Y
	goto d
G:
	if Y != 93 {
		goto bl
	}
	x = X
	y = 19
	z = G
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H + 1
	goto F
bi:
	aB = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aB
	cF = 6
	if uint32(F) <= uint32(aB) {
		x = aB
		y = cF
		z = G
		goto d
	}
	X = aB
bm:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(cD+X))))
	cG = Y + -9
	if 23 < uint32(cG) {
		goto G
	}
	if int32(1)<<(uint(cG)%32)&8388627 == 0 {
		goto G
	}
	bf = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bf
	if F != bf {
		X = bf
		goto bm
	}
	x = F
	y = cF
	z = G
	goto d
bn:
	x = F
	y = 3
	z = G
	goto d
bg:
	be = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	if F != be {
		H = be
		goto bf
	}
	goto bn
bl:
	if bd&255 != 0 {
		goto bo
	}
	cK = X
	cL = 22
bp:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = cK
	I = cL
	aE = ea
	aH = eR
	goto p
bq:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aC) < 9 {
		goto br
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cN != aC {
		bg = cN
		goto bs
	}
	Fn2935(m, b)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = eb
bs:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ec+bg<<2))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg + 1
bt:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bi) < uint32(cQ) {
		cC = bi
		F = cQ
		bd = cI
		G = Y
		goto be
	}
	goto bk
bo:
	cH = -1
	d7 = bd + cH
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d7)
	Fn2919(m, b+80, l1, Y)
	a = m.M
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cI = d8 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ == cH {
		goto bq
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cK = d9
	cL = cJ
	goto bp
br:
	if aC != 8 {
		cO = aC
		bh = b + 36
		cP = cB
		goto bu
	}
	Fn2935(m, b)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = ed
	bh = cB
	cP = ee
bu:
	*(*int32)(unsafe.Add(a, uint32(cP+cO<<2))) = cM
	ef = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ef + 1
	goto bt
a5:
	Fn2936(m, b+80)
	a = m.M
	goto F
a6:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ep
	goto a
bv:
	Fn656(m, b+80)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	eo = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eo
	goto a
a7:
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = en
	e3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = e3
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	m.G0 = f + 32
	goto bv
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	goto a
ag:
	if uint32(q) < 2 {
		goto bw
	}
	bk = m.Env.PyUnicode_New(m, q, int32(127))
	a = m.M
	if bk == 0 {
		goto bx
	}
	cU = m.Env.PyUnicode_DATA(m, bk)
	a = m.M
	if q == 0 {
		goto by
	}
	base.MemoryCopy(m, cU, aG, q)
by:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(cU+q))) = uint8(er)
	bl = bk
	goto m
bx:
	et = m.G1
	Fn167(m, et+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	cV = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cV != 0 {
		bl = cV
		goto m
	}
	es = m.G1
	Fn167(m, es+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bm = j
	goto ab
l:
	J = 6
	K = bm
	goto e
ac:
	cW = 6
	goto ad
ae:
	cX = aj
	goto af
U:
	br = u
	goto V
r:
	Z = 6
	aa = br
	goto g
W:
	cZ = 6
	goto X
Y:
	c0 = ah
	goto Z
O:
	bu = s
	goto P
q:
	ab = 6
	ac = bu
	goto f
Q:
	c2 = 6
	goto R
S:
	c3 = ae
	goto T
}
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, c7, b, aI, c8, ad, ae, r, af, L, s, c9, ag, ah, t, ai int32
	var N, u, da, O, aj, v, P, Q, j, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, bB, bC, bD, bE, dl, dm, aJ, ak, bF, dn, A, aK, bG int32
	var bH, aL, do, w, bI, dp, aM, al, c, bJ, B, bK, R, g, dq, d int32
	var bL, am, dr, an, ds, C, dt, bM, aN, bN, bO, ao, bP, ap, bQ, aO int32
	var aP, bR, aQ, aR, aq, aS, aT, bS, du, dv, dw, dx, bT, bU, dy, aU int32
	var bV, bW, e, dz, i, aV, D, bX, E, bY, aW, k, bZ, aX, dA, dB int32
	var b0, aY, aZ, b1, b2, ar, b3, as, a0, a1, a2, a3, at, a4, a5, b4 int32
	var dC, dD, dE, dF, b5, b6, dG, a6, b7, dH, dI, dJ, b8, dK, dL, b9 int32
	var dM, dN, dO, ca, dP, dQ, dR, dS, cb, dT, dU, cc, cd, dV, dW, ce int32
	var cf, cg, ch, au, av, aw, ax, ay, ci, cj, S, T, U, V, W, ck int32
	var cl, az, a7, a8, cm, cn, co, l, n, o, p, h, dX, cp, cq, dY int32
	var cr, cs, ct, dZ, d0, cu, a9, cv, d1, aA, cw, d2, ba, d3, cx, d4 int32
	var d5, bb, cy, cz, d6, bc, cA, cB, cC, F, bd, G, cD, H, cE, be int32
	var aB, cF, X, Y, cG, bf, cH, d7, d8, cI, cJ, d9, cK, cL, ea, cM int32
	var aC, cN, eb, bg, ec, ed, ee, cO, bh, cP, ef, bi, cQ, x, y, z int32
	var aD, I, aE, eg, eh, ei, aF, ej, cR, ek, f, el, em, bj, en, eo int32
	var ep, q, cS, aG, cT, eq, bk, cU, er, cV, es, et, bl, bm, bn, eu int32
	var bo, ev, bp, ew, bq, ex, cW, cX, J, K, br, cY, ey, bs, ez, bt int32
	var eA, cZ, c0, Z, aa, bu, c1, eB, bv, eC, bw, eD, c2, c3, ab, ac int32
	var bx, eE, eF, eG, eH, eI, eJ, eK, eL, c4, c5, eM, eN, eO, eP, by int64
	var c6, bz, eQ, eR, aH, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5 int64
	_, _, _, _, _, _ = c9, da, db, ex, eA, eD
	bA = 0
	bx = 0
	c7 = m.G0
	b = c7 - 144
	m.G0 = b
	aI = l2 & 255
	switch aI + -91 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto I
	case 11:
		goto J
	case 19:
		goto K
	case 25:
		goto L
	case 32:
		goto M
	default:
	}
	if aI == 34 {
		goto N
	}
I:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2939(m, l0, l1+12, l2, c8)
	a = m.M
a:
	m.G0 = b + 144
	return
i:
	if uint32(r) < uint32(s) {
		goto O
	}
	bu = r
P:
	if uint32(s) <= uint32(r) {
		goto q
	}
	c1 = 10
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if eB != 117 {
		ab = c1
		ac = r
		goto f
	}
	bv = ad + 2
	if uint32(s) <= uint32(bv) {
		goto q
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(af+bv))))
	if eC != 108 {
		ab = c1
		ac = bv
		goto f
	}
	if uint32(s) <= uint32(L) {
		ab = 6
		ac = bu
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af+L))))
	eD = base.B2i32(bw == 108)
	if bw == 108 {
		goto Q
	}
	c2 = 10
R:
	if bw == 108 {
		goto S
	}
	c3 = L
T:
	ab = c2
	ac = c3
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
j:
	if uint32(t) < uint32(u) {
		goto U
	}
	br = t
V:
	if uint32(u) <= uint32(t) {
		goto r
	}
	cY = 10
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ai+t))))
	if ey != 114 {
		Z = cY
		aa = t
		goto g
	}
	bs = ag + 2
	if uint32(u) <= uint32(bs) {
		goto r
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bs))))
	if ez != 117 {
		Z = cY
		aa = bs
		goto g
	}
	if uint32(u) <= uint32(N) {
		Z = 6
		aa = br
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ai+N))))
	eA = base.B2i32(bt == 101)
	if bt == 101 {
		goto W
	}
	cZ = 10
X:
	if bt == 101 {
		goto Y
	}
	c0 = N
Z:
	Z = cZ
	aa = c0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
k:
	if uint32(v) < uint32(j) {
		goto aa
	}
	bm = v
ab:
	if uint32(j) <= uint32(v) {
		goto l
	}
	bn = 10
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(P+v))))
	if eu != 97 {
		J = bn
		K = v
		goto e
	}
	bo = O + 2
	if uint32(j) <= uint32(bo) {
		goto l
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(P+bo))))
	if ev != 108 {
		J = bn
		K = bo
		goto e
	}
	bp = O + 3
	if uint32(j) <= uint32(bp) {
		goto l
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(P+bp))))
	if ew != 115 {
		J = bn
		K = bp
		goto e
	}
	if uint32(j) <= uint32(Q) {
		J = 6
		K = bm
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	ex = base.B2i32(bq == 101)
	if bq == 101 {
		goto ac
	}
	cW = 10
ad:
	if bq == 101 {
		goto ae
	}
	cX = Q
af:
	J = cW
	K = cX
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
s:
	if cS&1 != 0 {
		goto ag
	}
	cT = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cT != 0 {
		bl = cT
		goto m
	}
	eq = m.G1
	Fn167(m, eq+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if aK != 93 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	dY = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dY
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
b:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dX == 0 {
		goto u
	}
	if 9 < uint32(h) {
		goto u
	}
	if int32(1)<<(uint(h)%32)&888 != 0 {
		goto h
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
v:
	l = cm
	n = cn
	o = base.I32_wrap_i64(int64(uint64(bz) >> 32))
	p = base.I32_wrap_i64(bz)
	h = co
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az
	cm = az
	cn = a7
	co = a8
	bz = bx
	goto v
w:
	if bK != 125 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B + 1
	goto h
o:
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	l = S
	n = T
	o = U
	p = V
	h = W
	goto b
x:
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ci {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cj
	if cj != 0 {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	l = au
	n = av
	o = aw
	p = ax
	h = ay
	goto b
y:
	au = ce
	av = cf
	aw = cg
	ax = ch
	ay = 6
	goto x
aj:
	dW = m.G1
	Fn167(m, dW+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dV = m.G1
	Fn167(m, dV+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cc = 0
	cd = m.Env.PyList_New(m, cc)
	a = m.M
	if cd == cc {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd
	goto a
am:
	dR = *(*int32)(unsafe.Add(a, uint32(P+v)))
	if dR != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aj
	dS = m.G31
	cb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < cb {
		goto an
	}
	dT = m.G31
	*(*int32)(unsafe.Add(a, uint32(dT))) = cb + 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dU = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU
	goto a
ao:
	b9 = ai + t
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b9+2))))
	if dM|dN<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ah
	dO = m.G19
	ca = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ca {
		goto ap
	}
	dP = m.G19
	*(*int32)(unsafe.Add(a, uint32(dP))) = ca + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dQ = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dQ
	goto a
aq:
	b7 = af + r
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b7+2))))
	if dH|dI<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	dJ = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < b8 {
		goto ar
	}
	dK = m.G15
	*(*int32)(unsafe.Add(a, uint32(dK))) = b8 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dL = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dL
	goto a
M:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto ak
	}
	bI = 4
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = dp + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(al) <= uint32(aM) {
		az = aM
		a7 = aI
		a8 = bI
		goto n
	}
	c = l1 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aM
as:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+B))))
	R = bK + -9
	if 25 < uint32(R) {
		goto w
	}
	if int32(1)<<(uint(R)%32)&8388627 != 0 {
		goto at
	}
	if R != 25 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	g = b + 80
	dq = m.G0
	d = dq - 48
	m.G0 = d
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, d+24, bL, am, dr, l1, 0)
	a = m.M
	eE = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eF
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ds != 1 {
		goto au
	}
	eG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = eH
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
z:
	m.G0 = d + 48
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP != -1 {
		cm = bO
		cn = ao
		co = bP
		bz = c4
		goto v
	}
	if ao == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = Fn2953(m, b)
	a = m.M
	bQ = 6
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aO) < uint32(aP) {
		goto av
	}
	S = aO
	T = ao
	U = al
	V = bJ
	W = bQ
	goto o
H:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = dm + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ak) <= uint32(aJ) {
		aL = aJ
		goto aw
	}
	bF = b + 132
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = aJ
ax:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(dn+A))))
	bG = aK + -9
	if 23 < uint32(bG) {
		goto t
	}
	if int32(1)<<(uint(bG)%32)&8388627 == 0 {
		goto t
	}
	bH = A + 1
	if ak != bH {
		A = bH
		goto ax
	}
	aL = ak
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aL
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if do != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
N:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+80, dc, dd, de, l1, base.B2i32(df == 2))
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dg != 0 {
		goto ay
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	di = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dk
	q = di
	cS = dh
	aG = dj
	goto s
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = O + 5
	v = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = O + 4
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = base.B2i32(uint32(j) <= uint32(Q))
	if uint32(j) <= uint32(Q) {
		goto k
	}
	if uint32(v) <= uint32(aj) {
		goto am
	}
	goto k
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = ag + 4
	t = ag + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = ag + 3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	da = base.B2i32(uint32(u) <= uint32(N))
	if uint32(u) <= uint32(N) {
		goto j
	}
	if uint32(t) <= uint32(ah) {
		goto ao
	}
	goto j
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = ad + 4
	r = ad + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ad + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c9 = base.B2i32(uint32(s) <= uint32(L))
	if uint32(s) <= uint32(L) {
		goto i
	}
	if uint32(r) <= uint32(ae) {
		goto aq
	}
	goto i
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == -1 {
		q = bC
		cS = bB
		aG = bD
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	goto a
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = aO
az:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR))))
	aS = aq + -9
	if 23 < uint32(aS) {
		goto aA
	}
	if int32(1)<<(uint(aS)%32)&8388627 != 0 {
		goto aB
	}
aA:
	aT = b + 80
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bS == 0 {
		goto aC
	}
	du = bS + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(du)
	Fn2920(m, aT, l1, aq)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dw = dv + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dw)
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bU == -1 {
		goto aE
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = dy
	T = bT
	U = base.I32_wrap_i64(int64(uint64(c5) >> 32))
	V = base.I32_wrap_i64(c5)
	W = bU
	goto o
aF:
	az = al
	a7 = R
	a8 = bI
	goto n
at:
	bR = B + 1
	if al != bR {
		B = bR
		goto as
	}
	goto aF
au:
	eI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eJ
	if uint32(am) <= uint32(an) {
		aN = an
		goto A
	}
	C = an
aG:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C))))
	switch dt + -9 {
	case 0, 1, 4, 23:
		goto aH
	default:
	case 49:
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	bN = C
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN
	goto z
aI:
	eK = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	bN = aN
	goto aJ
aK:
	aN = am
	goto A
aH:
	bM = C + 1
	if am != bM {
		C = bM
		goto aG
	}
	goto aK
aE:
	Fn2931(m, w, ap, bT)
	a = m.M
	bV = aQ
	bW = aq
aL:
	e = b + 80
	dz = m.G0
	i = dz - 32
	m.G0 = i
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(D) <= uint32(aV) {
		b1 = aV
		goto B
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aV
aM:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+E))))
	switch bY + -9 {
	case 0, 1, 4, 23:
		goto aN
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto aO
	case 35:
		goto aP
	default:
	}
	if bY == 125 {
		goto aQ
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = i + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b3 == -1 {
		goto aR
	}
	l = b2
	n = ar
	o = base.I32_wrap_i64(int64(uint64(by) >> 32))
	p = base.I32_wrap_i64(by)
	h = b3
	goto b
aS:
	S = aP
	T = aS
	U = aQ
	V = aq
	W = bQ
	goto o
aB:
	aU = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	if aP != aU {
		aR = aU
		goto az
	}
	goto aS
aC:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 22
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = dx
	goto aD
C:
	if bZ == 125 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
aU:
	b1 = D
	goto B
aN:
	aZ = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	if D != aZ {
		E = aZ
		goto aM
	}
	goto aU
aQ:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	goto c
aP:
	aW = E + 1
	if uint32(D) <= uint32(aW) {
		aY = aW
		goto D
	}
	k = aW
aV:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bX+k))))
	aX = bZ + -9
	if 25 < uint32(aX) {
		goto C
	}
	if int32(1)<<(uint(aX)%32)&8388627 != 0 {
		goto aW
	}
	if aX != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Fn2928(m, i+12, c, l1)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dA != -1 {
		dB = *(*int32)(unsafe.Add(a, uint32(i)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = dB
		eM = *(*int64)(unsafe.Add(a, uint32(i)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(i)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = eN
		goto c
	}
	eO = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	goto c
aX:
	aY = D
	goto D
aW:
	b0 = k + 1
	if uint32(b0) < uint32(D) {
		k = b0
		goto aV
	}
	goto aX
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
aR:
	if ar == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = Fn2953(m, b+40)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a0) < uint32(a1)) {
		ce = a0
		cf = ar
		cg = bV
		ch = bW
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = a0
aY:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a3))))
	a4 = at + -9
	if 23 < uint32(a4) {
		goto aZ
	}
	if int32(1)<<(uint(a4)%32)&8388627 != 0 {
		goto a0
	}
aZ:
	a5 = b + 80
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b4 == 0 {
		goto a1
	}
	dC = b4 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dC)
	Fn2920(m, a5, l1, at)
	a = m.M
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dE = dD + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dE)
a2:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b6 != -1 {
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+96))
		au = dG
		av = b5
		aw = base.I32_wrap_i64(int64(uint64(c6) >> 32))
		ax = base.I32_wrap_i64(c6)
		ay = b6
		goto x
	}
	Fn2931(m, w, as, b5)
	a = m.M
	bV = a2
	bW = at
	goto aL
a3:
	ce = a1
	cf = a4
	cg = a2
	ch = at
	goto y
a0:
	a6 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	if a1 != a6 {
		a3 = a6
		goto aY
	}
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 22
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dF
	goto a2
ai:
	az = B
	a7 = R
	a8 = 17
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cs != 0 {
		goto a4
	}
	aD = A
	I = 22
	aE = ak
	aH = bx
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eg == 0 {
		goto E
	}
	if 9 < uint32(I) {
		goto E
	}
	if int32(1)<<(uint(I)%32)&888 != 0 {
		goto a5
	}
E:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eh
	eS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eT
	Fn284(m, b)
	a = m.M
	goto a
F:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	Fn2937(m, b+40, b+80)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ei == 0 {
		goto a6
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	aF = b + 124
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = 0
	ek = m.G0
	f = ek - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = el + 524284
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	em = Fn435(m, b+80, f+12)
	a = m.M
	if em == cR {
		goto a7
	}
	bj = m.G1
	Fn223(m, bj+461777, 55, f+31, bj+524308, bj+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	ct = -1
	dZ = cs + ct
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dZ)
	Fn2920(m, b+80, l1, aK)
	a = m.M
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cu = d0 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cu)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cv != ct {
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		eQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aD = d1
		I = cv
		aE = a9
		aH = eQ
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aA) < 9 {
		goto a8
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cw != aA {
		ba = cw
		goto a9
	}
	Fn2935(m, b)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = d2
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d3+ba<<2))) = a9
ba:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bc) < uint32(cA) {
		goto bb
	}
	x = bc
	y = 3
	z = bA
d:
	aD = x
	I = y
	aE = z&255<<8 | 1
	aH = bx
	goto p
a8:
	cx = b + 4
	if aA == 8 {
		goto bc
	}
	bb = b + 36
	cy = aA
	cz = cx
bd:
	*(*int32)(unsafe.Add(a, uint32(cz+cy<<2))) = a9
	d6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = d6 + 1
	goto ba
bc:
	Fn2935(m, b)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = cx
	cy = d4
	cz = d5
	goto bd
bb:
	cB = b + 4
	cC = bc
	F = cA
	bd = cu
	G = bA
be:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = cC
bf:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+H))))
	switch cE + -9 {
	case 0, 1, 4, 23:
		goto bg
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bh
	case 35:
		goto bi
	default:
	}
	if cE == 93 {
		goto bj
	}
bh:
	x = H
	y = 8
	z = G
	goto d
bk:
	x = bi
	y = 3
	z = Y
	goto d
G:
	if Y != 93 {
		goto bl
	}
	x = X
	y = 19
	z = G
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H + 1
	goto F
bi:
	aB = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aB
	cF = 6
	if uint32(F) <= uint32(aB) {
		x = aB
		y = cF
		z = G
		goto d
	}
	X = aB
bm:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(cD+X))))
	cG = Y + -9
	if 23 < uint32(cG) {
		goto G
	}
	if int32(1)<<(uint(cG)%32)&8388627 == 0 {
		goto G
	}
	bf = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bf
	if F != bf {
		X = bf
		goto bm
	}
	x = F
	y = cF
	z = G
	goto d
bn:
	x = F
	y = 3
	z = G
	goto d
bg:
	be = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	if F != be {
		H = be
		goto bf
	}
	goto bn
bl:
	if bd&255 != 0 {
		goto bo
	}
	cK = X
	cL = 22
bp:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = cK
	I = cL
	aE = ea
	aH = eR
	goto p
bq:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aC) < 9 {
		goto br
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cN != aC {
		bg = cN
		goto bs
	}
	Fn2935(m, b)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = eb
bs:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ec+bg<<2))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg + 1
bt:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bi) < uint32(cQ) {
		cC = bi
		F = cQ
		bd = cI
		G = Y
		goto be
	}
	goto bk
bo:
	cH = -1
	d7 = bd + cH
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d7)
	Fn2920(m, b+80, l1, Y)
	a = m.M
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cI = d8 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ == cH {
		goto bq
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cK = d9
	cL = cJ
	goto bp
br:
	if aC != 8 {
		cO = aC
		bh = b + 36
		cP = cB
		goto bu
	}
	Fn2935(m, b)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = ed
	bh = cB
	cP = ee
bu:
	*(*int32)(unsafe.Add(a, uint32(cP+cO<<2))) = cM
	ef = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ef + 1
	goto bt
a5:
	Fn2936(m, b+80)
	a = m.M
	goto F
a6:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ep
	goto a
bv:
	Fn656(m, b+80)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	eo = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eo
	goto a
a7:
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = en
	e3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = e3
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	m.G0 = f + 32
	goto bv
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	goto a
ag:
	if uint32(q) < 2 {
		goto bw
	}
	bk = m.Env.PyUnicode_New(m, q, int32(127))
	a = m.M
	if bk == 0 {
		goto bx
	}
	cU = m.Env.PyUnicode_DATA(m, bk)
	a = m.M
	if q == 0 {
		goto by
	}
	base.MemoryCopy(m, cU, aG, q)
by:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(cU+q))) = uint8(er)
	bl = bk
	goto m
bx:
	et = m.G1
	Fn167(m, et+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	cV = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cV != 0 {
		bl = cV
		goto m
	}
	es = m.G1
	Fn167(m, es+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bm = j
	goto ab
l:
	J = 6
	K = bm
	goto e
ac:
	cW = 6
	goto ad
ae:
	cX = aj
	goto af
U:
	br = u
	goto V
r:
	Z = 6
	aa = br
	goto g
W:
	cZ = 6
	goto X
Y:
	c0 = ah
	goto Z
O:
	bu = s
	goto P
q:
	ab = 6
	ac = bu
	goto f
Q:
	c2 = 6
	goto R
S:
	c3 = ae
	goto T
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bA, c7, b, aI, c8, ad, ae, r, af, L, s, c9, ag, ah, t, ai int32
	var N, u, da, O, aj, v, P, Q, j, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, bB, bC, bD, bE, dl, dm, aJ, ak, bF, dn, A, aK, bG int32
	var bH, aL, do, w, bI, dp, aM, al, c, bJ, B, bK, R, g, dq, d int32
	var bL, am, dr, an, ds, C, dt, bM, aN, bN, bO, ao, bP, ap, bQ, aO int32
	var aP, bR, aQ, aR, aq, aS, aT, bS, du, dv, dw, dx, bT, bU, dy, aU int32
	var bV, bW, e, dz, i, aV, D, bX, E, bY, aW, k, bZ, aX, dA, dB int32
	var b0, aY, aZ, b1, b2, ar, b3, as, a0, a1, a2, a3, at, a4, a5, b4 int32
	var dC, dD, dE, dF, b5, b6, dG, a6, b7, dH, dI, dJ, b8, dK, dL, b9 int32
	var dM, dN, dO, ca, dP, dQ, dR, dS, cb, dT, dU, cc, cd, dV, dW, ce int32
	var cf, cg, ch, au, av, aw, ax, ay, ci, cj, S, T, U, V, W, ck int32
	var cl, az, a7, a8, cm, cn, co, l, n, o, p, h, dX, cp, cq, dY int32
	var cr, cs, ct, dZ, d0, cu, a9, cv, d1, aA, cw, d2, ba, d3, cx, d4 int32
	var d5, bb, cy, cz, d6, bc, cA, cB, cC, F, bd, G, cD, H, cE, be int32
	var aB, cF, X, Y, cG, bf, cH, d7, d8, cI, cJ, d9, cK, cL, ea, cM int32
	var aC, cN, eb, bg, ec, ed, ee, cO, bh, cP, ef, bi, cQ, x, y, z int32
	var aD, I, aE, eg, eh, ei, aF, ej, cR, ek, f, el, em, bj, en, eo int32
	var ep, q, cS, aG, cT, eq, bk, cU, er, cV, es, et, bl, bm, bn, eu int32
	var bo, ev, bp, ew, bq, ex, cW, cX, J, K, br, cY, ey, bs, ez, bt int32
	var eA, cZ, c0, Z, aa, bu, c1, eB, bv, eC, bw, eD, c2, c3, ab, ac int32
	var bx, eE, eF, eG, eH, eI, eJ, eK, eL, c4, c5, eM, eN, eO, eP, by int64
	var c6, bz, eQ, eR, aH, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5 int64
	_, _, _, _, _, _ = c9, da, db, ex, eA, eD
	bA = 0
	bx = 0
	c7 = m.G0
	b = c7 - 144
	m.G0 = b
	aI = l2 & 255
	switch aI + -91 {
	case 0:
		goto H
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31:
		goto I
	case 11:
		goto J
	case 19:
		goto K
	case 25:
		goto L
	case 32:
		goto M
	default:
	}
	if aI == 34 {
		goto N
	}
I:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	Fn2941(m, l0, l1+12, l2, c8)
	a = m.M
a:
	m.G0 = b + 144
	return
i:
	if uint32(r) < uint32(s) {
		goto O
	}
	bu = r
P:
	if uint32(s) <= uint32(r) {
		goto q
	}
	c1 = 10
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(af+r))))
	if eB != 117 {
		ab = c1
		ac = r
		goto f
	}
	bv = ad + 2
	if uint32(s) <= uint32(bv) {
		goto q
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(af+bv))))
	if eC != 108 {
		ab = c1
		ac = bv
		goto f
	}
	if uint32(s) <= uint32(L) {
		ab = 6
		ac = bu
		goto f
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af+L))))
	eD = base.B2i32(bw == 108)
	if bw == 108 {
		goto Q
	}
	c2 = 10
R:
	if bw == 108 {
		goto S
	}
	c3 = L
T:
	ab = c2
	ac = c3
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	goto a
j:
	if uint32(t) < uint32(u) {
		goto U
	}
	br = t
V:
	if uint32(u) <= uint32(t) {
		goto r
	}
	cY = 10
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ai+t))))
	if ey != 114 {
		Z = cY
		aa = t
		goto g
	}
	bs = ag + 2
	if uint32(u) <= uint32(bs) {
		goto r
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ai+bs))))
	if ez != 117 {
		Z = cY
		aa = bs
		goto g
	}
	if uint32(u) <= uint32(N) {
		Z = 6
		aa = br
		goto g
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ai+N))))
	eA = base.B2i32(bt == 101)
	if bt == 101 {
		goto W
	}
	cZ = 10
X:
	if bt == 101 {
		goto Y
	}
	c0 = N
Z:
	Z = cZ
	aa = c0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	goto a
k:
	if uint32(v) < uint32(j) {
		goto aa
	}
	bm = v
ab:
	if uint32(j) <= uint32(v) {
		goto l
	}
	bn = 10
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(P+v))))
	if eu != 97 {
		J = bn
		K = v
		goto e
	}
	bo = O + 2
	if uint32(j) <= uint32(bo) {
		goto l
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(P+bo))))
	if ev != 108 {
		J = bn
		K = bo
		goto e
	}
	bp = O + 3
	if uint32(j) <= uint32(bp) {
		goto l
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(P+bp))))
	if ew != 115 {
		J = bn
		K = bp
		goto e
	}
	if uint32(j) <= uint32(Q) {
		J = 6
		K = bm
		goto e
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(P+Q))))
	ex = base.B2i32(bq == 101)
	if bq == 101 {
		goto ac
	}
	cW = 10
ad:
	if bq == 101 {
		goto ae
	}
	cX = Q
af:
	J = cW
	K = cX
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	goto a
s:
	if cS&1 != 0 {
		goto ag
	}
	cT = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cT != 0 {
		bl = cT
		goto m
	}
	eq = m.G1
	Fn167(m, eq+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if aK != 93 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A + 1
	dY = Fn2933(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dY
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	goto a
b:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if dX == 0 {
		goto u
	}
	if 9 < uint32(h) {
		goto u
	}
	if int32(1)<<(uint(h)%32)&888 != 0 {
		goto h
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
v:
	l = cm
	n = cn
	o = base.I32_wrap_i64(int64(uint64(bz) >> 32))
	p = base.I32_wrap_i64(bz)
	h = co
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = az
	cm = az
	cn = a7
	co = a8
	bz = bx
	goto v
w:
	if bK != 125 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B + 1
	goto h
o:
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		l = S
		n = T
		o = U
		p = V
		h = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	l = S
	n = T
	o = U
	p = V
	h = W
	goto b
x:
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ci {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cj
	if cj != 0 {
		l = au
		n = av
		o = aw
		p = ax
		h = ay
		goto b
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	l = au
	n = av
	o = aw
	p = ax
	h = ay
	goto b
y:
	au = ce
	av = cf
	aw = cg
	ax = ch
	ay = 6
	goto x
aj:
	dW = m.G1
	Fn167(m, dW+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dV = m.G1
	Fn167(m, dV+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cc = 0
	cd = m.Env.PyList_New(m, cc)
	a = m.M
	if cd == cc {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cd
	goto a
am:
	dR = *(*int32)(unsafe.Add(a, uint32(P+v)))
	if dR != 1702063201 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aj
	dS = m.G31
	cb = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < cb {
		goto an
	}
	dT = m.G31
	*(*int32)(unsafe.Add(a, uint32(dT))) = cb + 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dU = m.G31
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dU
	goto a
ao:
	b9 = ai + t
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(b9+2))))
	if dM|dN<<16 != 6649202 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ah
	dO = m.G19
	ca = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < ca {
		goto ap
	}
	dP = m.G19
	*(*int32)(unsafe.Add(a, uint32(dP))) = ca + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dQ = m.G19
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dQ
	goto a
aq:
	b7 = af + r
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b7+2))))
	if dH|dI<<16 != 7105653 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ae
	dJ = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < b8 {
		goto ar
	}
	dK = m.G15
	*(*int32)(unsafe.Add(a, uint32(dK))) = b8 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	dL = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dL
	goto a
M:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		goto ak
	}
	bI = 4
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aM = dp + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(al) <= uint32(aM) {
		az = aM
		a7 = aI
		a8 = bI
		goto n
	}
	c = l1 + 12
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aM
as:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+B))))
	R = bK + -9
	if 25 < uint32(R) {
		goto w
	}
	if int32(1)<<(uint(R)%32)&8388627 != 0 {
		goto at
	}
	if R != 25 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = B
	g = b + 80
	dq = m.G0
	d = dq - 48
	m.G0 = d
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn2927(m, d+24, bL, am, dr, l1, 0)
	a = m.M
	eE = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eF
	an = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ds != 1 {
		goto au
	}
	eG = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = eH
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
z:
	m.G0 = d + 48
	bO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bP != -1 {
		cm = bO
		cn = ao
		co = bP
		bz = c4
		goto v
	}
	if ao == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = Fn2953(m, b)
	a = m.M
	bQ = 6
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(aO) < uint32(aP) {
		goto av
	}
	S = aO
	T = ao
	U = al
	V = bJ
	W = bQ
	goto o
H:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aJ = dm + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(ak) <= uint32(aJ) {
		aL = aJ
		goto aw
	}
	bF = b + 132
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = aJ
ax:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(dn+A))))
	bG = aK + -9
	if 23 < uint32(bG) {
		goto t
	}
	if int32(1)<<(uint(bG)%32)&8388627 == 0 {
		goto t
	}
	bH = A + 1
	if ak != bH {
		A = bH
		goto ax
	}
	aL = ak
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aL
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if do != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3
	goto a
N:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	Fn2927(m, b+80, dc, dd, de, l1, base.B2i32(df == 2))
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dg != 0 {
		goto ay
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	di = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = dk
	q = di
	cS = dh
	aG = dj
	goto s
J:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = O + 5
	v = O + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = O + 4
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	db = base.B2i32(uint32(j) <= uint32(Q))
	if uint32(j) <= uint32(Q) {
		goto k
	}
	if uint32(v) <= uint32(aj) {
		goto am
	}
	goto k
L:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = ag + 4
	t = ag + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = ag + 3
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	da = base.B2i32(uint32(u) <= uint32(N))
	if uint32(u) <= uint32(N) {
		goto j
	}
	if uint32(t) <= uint32(ah) {
		goto ao
	}
	goto j
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ae = ad + 4
	r = ad + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = ad + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c9 = base.B2i32(uint32(s) <= uint32(L))
	if uint32(s) <= uint32(L) {
		goto i
	}
	if uint32(r) <= uint32(ae) {
		goto aq
	}
	goto i
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bE == -1 {
		q = bC
		cS = bB
		aG = bD
		goto s
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	goto a
av:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = aO
az:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR))))
	aS = aq + -9
	if 23 < uint32(aS) {
		goto aA
	}
	if int32(1)<<(uint(aS)%32)&8388627 != 0 {
		goto aB
	}
aA:
	aT = b + 80
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if bS == 0 {
		goto aC
	}
	du = bS + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(du)
	Fn2921(m, aT, l1, aq)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dw = dv + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dw)
aD:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bU == -1 {
		goto aE
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+96))
	S = dy
	T = bT
	U = base.I32_wrap_i64(int64(uint64(c5) >> 32))
	V = base.I32_wrap_i64(c5)
	W = bU
	goto o
aF:
	az = al
	a7 = R
	a8 = bI
	goto n
at:
	bR = B + 1
	if al != bR {
		B = bR
		goto as
	}
	goto aF
au:
	eI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = eJ
	if uint32(am) <= uint32(an) {
		aN = an
		goto A
	}
	C = an
aG:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bL+C))))
	switch dt + -9 {
	case 0, 1, 4, 23:
		goto aH
	default:
	case 49:
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	bN = C
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bN
	goto z
aI:
	eK = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C + 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	bN = aN
	goto aJ
aK:
	aN = am
	goto A
aH:
	bM = C + 1
	if am != bM {
		C = bM
		goto aG
	}
	goto aK
aE:
	Fn2931(m, w, ap, bT)
	a = m.M
	bV = aQ
	bW = aq
aL:
	e = b + 80
	dz = m.G0
	i = dz - 32
	m.G0 = i
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(D) <= uint32(aV) {
		b1 = aV
		goto B
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aV
aM:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX+E))))
	switch bY + -9 {
	case 0, 1, 4, 23:
		goto aN
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto aO
	case 35:
		goto aP
	default:
	}
	if bY == 125 {
		goto aQ
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
c:
	m.G0 = i + 32
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b3 == -1 {
		goto aR
	}
	l = b2
	n = ar
	o = base.I32_wrap_i64(int64(uint64(by) >> 32))
	p = base.I32_wrap_i64(by)
	h = b3
	goto b
aS:
	S = aP
	T = aS
	U = aQ
	V = aq
	W = bQ
	goto o
aB:
	aU = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aU
	if aP != aU {
		aR = aU
		goto az
	}
	goto aS
aC:
	*(*int32)(unsafe.Add(a, uint32(aT))) = 22
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = dx
	goto aD
C:
	if bZ == 125 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	goto c
aU:
	b1 = D
	goto B
aN:
	aZ = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aZ
	if D != aZ {
		E = aZ
		goto aM
	}
	goto aU
aQ:
	*(*int64)(unsafe.Add(a, uint32(e))) = 12884901887
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E + 1
	goto c
aP:
	aW = E + 1
	if uint32(D) <= uint32(aW) {
		aY = aW
		goto D
	}
	k = aW
aV:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bX+k))))
	aX = bZ + -9
	if 25 < uint32(aX) {
		goto C
	}
	if int32(1)<<(uint(aX)%32)&8388627 != 0 {
		goto aW
	}
	if aX != 25 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Fn2928(m, i+12, c, l1)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if dA != -1 {
		dB = *(*int32)(unsafe.Add(a, uint32(i)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = dB
		eM = *(*int64)(unsafe.Add(a, uint32(i)+20))
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = eM
		eN = *(*int64)(unsafe.Add(a, uint32(i)+12))
		*(*int64)(unsafe.Add(a, uint32(e))) = eN
		goto c
	}
	eO = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(e))) = 6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aY
	goto c
aX:
	aY = D
	goto D
aW:
	b0 = k + 1
	if uint32(b0) < uint32(D) {
		k = b0
		goto aV
	}
	goto aX
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto c
aR:
	if ar == 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	as = Fn2953(m, b+40)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if !(uint32(a0) < uint32(a1)) {
		ce = a0
		cf = ar
		cg = bV
		ch = bW
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = a0
aY:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a3))))
	a4 = at + -9
	if 23 < uint32(a4) {
		goto aZ
	}
	if int32(1)<<(uint(a4)%32)&8388627 != 0 {
		goto a0
	}
aZ:
	a5 = b + 80
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if b4 == 0 {
		goto a1
	}
	dC = b4 + -1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dC)
	Fn2921(m, a5, l1, at)
	a = m.M
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	dE = dD + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dE)
a2:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b6 != -1 {
		c6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
		dG = *(*int32)(unsafe.Add(a, uint32(b)+96))
		au = dG
		av = b5
		aw = base.I32_wrap_i64(int64(uint64(c6) >> 32))
		ax = base.I32_wrap_i64(c6)
		ay = b6
		goto x
	}
	Fn2931(m, w, as, b5)
	a = m.M
	bV = a2
	bW = at
	goto aL
a3:
	ce = a1
	cf = a4
	cg = a2
	ch = at
	goto y
a0:
	a6 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a6
	if a1 != a6 {
		a3 = a6
		goto aY
	}
	goto a3
a1:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 22
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(a5)+16)) = dF
	goto a2
ai:
	az = B
	a7 = R
	a8 = 17
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = A
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	*(*int32)(unsafe.Add(a, uint32(b))) = cr
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	if cs != 0 {
		goto a4
	}
	aD = A
	I = 22
	aE = ak
	aH = bx
p:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if eg == 0 {
		goto E
	}
	if 9 < uint32(I) {
		goto E
	}
	if int32(1)<<(uint(I)%32)&888 != 0 {
		goto a5
	}
E:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eh
	eS = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eT
	Fn284(m, b)
	a = m.M
	goto a
F:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	Fn2937(m, b+40, b+80)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ei == 0 {
		goto a6
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	aF = b + 124
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cR = 0
	ek = m.G0
	f = ek - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cR
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967296
	el = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = el + 524284
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	em = Fn435(m, b+80, f+12)
	a = m.M
	if em == cR {
		goto a7
	}
	bj = m.G1
	Fn223(m, bj+461777, 55, f+31, bj+524308, bj+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	ct = -1
	dZ = cs + ct
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(dZ)
	Fn2921(m, b+80, l1, aK)
	a = m.M
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cu = d0 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cu)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cv != ct {
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+96))
		eQ = *(*int64)(unsafe.Add(a, uint32(b)+88))
		aD = d1
		I = cv
		aE = a9
		aH = eQ
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aA) < 9 {
		goto a8
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cw != aA {
		ba = cw
		goto a9
	}
	Fn2935(m, b)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = d2
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d3+ba<<2))) = a9
ba:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bc) < uint32(cA) {
		goto bb
	}
	x = bc
	y = 3
	z = bA
d:
	aD = x
	I = y
	aE = z&255<<8 | 1
	aH = bx
	goto p
a8:
	cx = b + 4
	if aA == 8 {
		goto bc
	}
	bb = b + 36
	cy = aA
	cz = cx
bd:
	*(*int32)(unsafe.Add(a, uint32(cz+cy<<2))) = a9
	d6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = d6 + 1
	goto ba
bc:
	Fn2935(m, b)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = cx
	cy = d4
	cz = d5
	goto bd
bb:
	cB = b + 4
	cC = bc
	F = cA
	bd = cu
	G = bA
be:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = cC
bf:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD+H))))
	switch cE + -9 {
	case 0, 1, 4, 23:
		goto bg
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34:
		goto bh
	case 35:
		goto bi
	default:
	}
	if cE == 93 {
		goto bj
	}
bh:
	x = H
	y = 8
	z = G
	goto d
bk:
	x = bi
	y = 3
	z = Y
	goto d
G:
	if Y != 93 {
		goto bl
	}
	x = X
	y = 19
	z = G
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = H + 1
	goto F
bi:
	aB = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aB
	cF = 6
	if uint32(F) <= uint32(aB) {
		x = aB
		y = cF
		z = G
		goto d
	}
	X = aB
bm:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(cD+X))))
	cG = Y + -9
	if 23 < uint32(cG) {
		goto G
	}
	if int32(1)<<(uint(cG)%32)&8388627 == 0 {
		goto G
	}
	bf = X + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bf
	if F != bf {
		X = bf
		goto bm
	}
	x = F
	y = cF
	z = G
	goto d
bn:
	x = F
	y = 3
	z = G
	goto d
bg:
	be = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = be
	if F != be {
		H = be
		goto bf
	}
	goto bn
bl:
	if bd&255 != 0 {
		goto bo
	}
	cK = X
	cL = 22
bp:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = cK
	I = cL
	aE = ea
	aH = eR
	goto p
bq:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(aC) < 9 {
		goto br
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cN != aC {
		bg = cN
		goto bs
	}
	Fn2935(m, b)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = eb
bs:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ec+bg<<2))) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg + 1
bt:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(bi) < uint32(cQ) {
		cC = bi
		F = cQ
		bd = cI
		G = Y
		goto be
	}
	goto bk
bo:
	cH = -1
	d7 = bd + cH
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(d7)
	Fn2921(m, b+80, l1, Y)
	a = m.M
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	cI = d8 + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ == cH {
		goto bq
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cK = d9
	cL = cJ
	goto bp
br:
	if aC != 8 {
		cO = aC
		bh = b + 36
		cP = cB
		goto bu
	}
	Fn2935(m, b)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cO = ed
	bh = cB
	cP = ee
bu:
	*(*int32)(unsafe.Add(a, uint32(cP+cO<<2))) = cM
	ef = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ef + 1
	goto bt
a5:
	Fn2936(m, b+80)
	a = m.M
	goto F
a6:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ep
	goto a
bv:
	Fn656(m, b+80)
	a = m.M
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e5
	eo = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = eo
	goto a
a7:
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = en
	e3 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(aF)+4)) = e3
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = ej
	*(*int32)(unsafe.Add(a, uint32(aF))) = 2
	m.G0 = f + 32
	goto bv
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bl
	goto a
ag:
	if uint32(q) < 2 {
		goto bw
	}
	bk = m.Env.PyUnicode_New(m, q, int32(127))
	a = m.M
	if bk == 0 {
		goto bx
	}
	cU = m.Env.PyUnicode_DATA(m, bk)
	a = m.M
	if q == 0 {
		goto by
	}
	base.MemoryCopy(m, cU, aG, q)
by:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(cU+q))) = uint8(er)
	bl = bk
	goto m
bx:
	et = m.G1
	Fn167(m, et+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	cV = m.Env.PyUnicode_FromStringAndSize(m, aG, q)
	a = m.M
	if cV != 0 {
		bl = cV
		goto m
	}
	es = m.G1
	Fn167(m, es+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bm = j
	goto ab
l:
	J = 6
	K = bm
	goto e
ac:
	cW = 6
	goto ad
ae:
	cX = aj
	goto af
U:
	br = u
	goto V
r:
	Z = 6
	aa = br
	goto g
W:
	cZ = 6
	goto X
Y:
	c0 = ah
	goto Z
O:
	bu = s
	goto P
q:
	ab = 6
	ac = bu
	goto f
Q:
	c2 = 6
	goto R
S:
	c3 = ae
	goto T
}
func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2907(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2947(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2913(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2914(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2949(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2915(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2954(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2919(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2955(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2920(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn2956(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2921(m, l0, l1, l2)
	a = m.M
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	e = d + 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+30)) = uint8(e)
	return
}
func Fn3854(m *base.Module) {
	m.Env.Abort(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
