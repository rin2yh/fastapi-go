//go:build !arm64 && !amd64

package p48

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p47"
	"unsafe"
)

func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, b, au, cx, N, av, Z, aw, aa, ax, cy, cz, ab, ay, ac, az int32
	var O, cA, cB, cC, cD, cE, aA, ad, ae, aB, cF, aC, aD, af, y, z int32
	var cG, cH, cI, cJ, aE, n, ag, aF, cK, ah, aG, cL, cM, aH, f, d int32
	var cN, cO, cP, cQ, aI, aJ, aK, aL, aM, aN, aO, cR, cS, cT, cU, h int32
	var P, aP, cV, aQ, cW, cX, cY, cZ, C, ai, aR, aS, c0, aT, c1, c2 int32
	var c3, c4, c5, aU, c6, aV, c7, D, c8, aW, Q, aX, aY, aZ, a0, c9 int32
	var da, A, aj, a1, a2, a3, db, dc, dd, de, df, dg, dh, di, a4, a5 int32
	var dj, s, R, dk, dl, a6, dm, a7, a8, e, c, dn, do, dp, dq, a9 int32
	var ba, bb, bc, bd, be, dr, ds, dt, du, g, bf, dv, bg, dw, dx, dy int32
	var dz, E, ak, bh, bi, dA, bj, dB, dC, dD, dE, dF, bk, dG, bl, dH int32
	var F, dI, bm, bn, S, bo, bp, bq, dJ, dK, br, al, dL, bs, bt, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, bu, dU, dV, B, am, bv, bw, bx, dW int32
	var dX, dY, dZ, d0, d1, d2, d3, by, bz, d4, t, bA, bB, d5, q, bC int32
	var an, d6, bD, d7, G, d8, bE, bF, bG, bH, bI, d9, ea, eb, ec, ed int32
	var o, bJ, bK, bL, ee, ef, bM, ao, eg, bN, bO, eh, ei, ej, ek, el int32
	var em, en, eo, bP, bQ, ep, p, bR, bS, ap, aq, ar, u, v, w, x int32
	var bT, bU, as, bV, bW, bX, eq, er, bY, at, es, bZ, b0, et, eu, ev int32
	var ew, ex, ey, ez, eA, b1, b2, eB, r, b3, b4, b5, i, j, k, l int32
	var b6, H, T, I, J, b7, b8, b9, ca, cb, cc, U, cd, ce, V, cf int32
	var cg, K, W, eC, eD, eE, X, ch, ci, Y, cj, ck, cl, L int32
	var eF, eG, eH, cm, cn, eI, eJ, co, cp, eK, eL, cq, cr, eM, eN, cs int64
	var ct, eO, eP, cu, cv int64
	var eQ, eR, eS, eT, eU float64
	_, _, _ = cC, ed, eE
	cw = m.G0
	b = cw - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	au = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cx
	eF = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eF
	if l3 == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto i
	}
	if N == 0 {
		goto v
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto U
	case 1:
		goto w
	case 2:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 55960
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O + 27635
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, O+124861, b+16)
	a = m.M
j:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Y == 0 {
		goto o
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cj {
		goto o
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ck
	if ck != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	cl = m.G1
	Fn249(m, cl+55953, 168, cl+3523)
	a = m.M
	L = 0
k:
	m.G0 = b + 96
	return L
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W + 55960
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W + 27635
	eC = m.G15
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, W+124861, b+48)
	a = m.M
	goto i
X:
	K = y + 2
	goto c
Y:
	K = y + 3
	goto c
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
Z:
	cK = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[2])))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		aH = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[2])))
	aH = cM
aa:
	f = ag
	d = aH
ab:
	cN = m.G18
	if f == cN {
		goto x
	}
	cO = m.G17
	if f == cO {
		goto x
	}
	cP = m.G5
	if f != cP {
		goto ac
	}
x:
	cQ = m.G18
	aK = base.B2i32(f == cQ)
ad:
	if aK == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+52))
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+56))
	if aN == 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if aO == 0 {
		goto y
	}
	cR = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, n, d)
	a = m.M
	h = cR
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	P = 0
	if h == P {
		b5 = P
		goto A
	}
	aP = 1
	cV = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[3])))
	if h == aQ {
		Q = aP
		goto p
	}
	cW = m.G5
	if h == cW {
		goto B
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = m.G27
	if cX != cY {
		goto af
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cZ != 1 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ai = C & 32
	aR = int32(uint32(C)>>2) & 7
	if aR == 1 {
		goto ag
	}
	if aR != 2 {
		goto ah
	}
	if ai == 0 {
		goto ai
	}
	if C&64 != 0 {
		goto aj
	}
	aS = 28
ak:
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(h+aS))))
	D = c0
m:
	if D == 32 {
		Q = aP
		goto p
	}
B:
	Q = 0
p:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if Q != 0 {
		goto al
	}
ae:
	aZ = m.Env.PyObject_Size(m, n)
	a = m.M
	if aZ != -1 {
		goto am
	}
an:
	i = f
	j = 0
	k = d
	l = 173
a:
	b6 = m.G1
	Fn249(m, b6+55953, l, b6+3523)
	a = m.M
	H = 0
	T = i
	I = j
	J = k
ao:
	if J == 0 {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if I == 0 {
		goto r
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b9 {
		goto r
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ca
	if ca != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cb {
		goto D
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cc
	if cc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto s
	}
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		goto s
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ce
	if ce != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		L = H
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cf {
		L = H
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cg
	if cg != 0 {
		L = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	L = H
	goto k
E:
	aA = (2 - l2) & 3
	if aA == 0 {
		af = l2
		goto ap
	}
	ad = l2
	ae = b + 88 + l2<<2
	aB = aA
aq:
	cF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cF == 0 {
		K = ad
		goto c
	}
	aC = ad + 1
	aD = aB + -1
	if aD != 0 {
		ad = aC
		ae = ae + 4
		aB = aD
		goto aq
	}
	af = aC
ap:
	if uint32(l2+1) < 3 {
		goto l
	}
	y = af
	z = b + 88 + af<<2
ar:
	cG = *(*int32)(unsafe.Add(a, uint32(z)))
	if cG == 0 {
		K = y
		goto c
	}
	cH = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if cH != 0 {
		goto as
	}
	K = y + 1
	goto c
U:
	cD = m.G1
	cE = Fn346(m, l3, av, b+72, b+88, l2, N, cD+55960)
	a = m.M
	if cE < 0 {
		goto i
	}
	goto E
v:
	if l2 != 2 {
		goto W
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	goto l
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	cy = m.G1
	cz = Fn346(m, l3, av, b+72, b+88, l2, N, cy+55960)
	a = m.M
	if cz < 0 {
		goto i
	}
	if 1 < uint32(l2) {
		goto l
	}
	goto E
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	goto w
as:
	cI = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if cI == 0 {
		goto X
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if cJ == 0 {
		goto Y
	}
	aE = y + 4
	if aE != 2 {
		y = aE
		z = z + 16
		goto ar
	}
	goto l
A:
	i = f
	j = b5
	k = d
	l = 170
	goto a
ac:
	aI = 0
	aJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aJ < aI {
		b5 = aI
		goto A
	}
	aK = aJ
	goto ad
F:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto G
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eq = m.G26
	er = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[4])))
	if bX != eq {
		goto ax
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if at&1 == 0 {
		goto ay
	}
	es = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	r = es
d:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if r != 0 {
		goto az
	}
	i = f
	j = P
	k = as
	l = 172
	goto a
e:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		i = u
		j = w
		k = d
		l = x
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		i = u
		j = w
		k = d
		l = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = u
	j = w
	k = d
	l = x
	goto a
H:
	if ap == 0 {
		i = f
		j = aq
		k = d
		l = ar
		goto a
	}
	u = f
	v = ap
	w = aq
	x = ar
	goto e
am:
	R = m.Env.PyLong_FromSsize_t(m, aZ+-1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	if R == 0 {
		goto an
	}
	dk = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dl = m.G26
	if dk == dl {
		a8 = R
		goto aA
	}
	a6 = 0
	dm = Fn385(m, b+72)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dm < a6 {
		goto aB
	}
	a8 = a7
aA:
	e = f
	c = a8
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dn = m.G18
	if e == dn {
		goto I
	}
	do = m.G17
	if e == do {
		goto I
	}
	dp = m.G5
	if e != dp {
		goto aC
	}
I:
	dq = m.G18
	ba = base.B2i32(e == dq)
aD:
	if ba == 0 {
		goto J
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+52))
	bd = *(*int32)(unsafe.Add(a, uint32(bb)+56))
	if bd == 0 {
		goto K
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be == 0 {
		goto K
	}
	dr = m.T0[be].(func(*base.Module, int32, int32) int32)(m, n, c)
	a = m.M
	g = dr
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	if g != 0 {
		goto aE
	}
	i = e
	j = c
	k = d
	l = 174
	goto a
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = m.G26
	da = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[4])))
	if a0 != c9 {
		goto aF
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj&1 == 0 {
		goto aG
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	as = A
	goto F
y:
	if aM == 0 {
		goto aI
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if cS != 0 {
		cT = Fn376(m, n, d)
		a = m.M
		h = cT
		goto z
	}
aI:
	cU = Fn377(m, n, d)
	a = m.M
	h = cU
	goto z
af:
	c8 = m.Env.PyObject_RichCompare(m, h, aQ, int32(2))
	a = m.M
	aW = Fn363(m, c8)
	a = m.M
	if 0 <= aW {
		Q = aW
		goto p
	}
	ap = h
	aq = 0
	ar = 170
	goto H
ah:
	if ai == 0 {
		goto aJ
	}
	if C&64 != 0 {
		goto aK
	}
	aU = 28
aL:
	aV = h + aU
aM:
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	D = c7
	goto m
ai:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c4))))
	D = c5
	goto m
ag:
	if ai == 0 {
		goto aN
	}
	if C&64 != 0 {
		goto aO
	}
	aT = 28
aP:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aT))))
	D = c1
	goto m
aj:
	aS = 20
	goto ak
aN:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	D = c3
	goto m
aO:
	aT = 20
	goto aP
aJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aV = c6
	goto aM
aK:
	aU = 20
	goto aL
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	if s != 0 {
		as = s
		goto F
	}
	i = f
	j = P
	k = d
	l = 171
	goto a
aQ:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a2 != 0 {
		goto aR
	}
	a5 = a4
aS:
	dj = m.Env.PyLong_FromLong(m, a5+1)
	a = m.M
	s = dj
	goto f
aF:
	dg = m.G10
	if a0 != dg {
		goto aT
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dh = m.Env.PyFloat_FromDouble(m, base.F64_add(eQ, float64(1)))
	a = m.M
	s = dh
	goto f
aG:
	a2 = aj & 2
	a3 = int32(uint32(aj) >> 3)
	if a3 == 1 {
		goto aQ
	}
	if a3 != 2 {
		goto aU
	}
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	cm = eG<<30 | eH
	if a2 != 0 {
		goto aV
	}
	cn = cm
aW:
	db = m.Env.PyLong_FromLongLong(m, cn+1)
	a = m.M
	s = db
	goto f
aU:
	dc = m.G26
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+48))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.T0[de].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	s = df
	goto f
aV:
	cn = 0 - cm
	goto aW
aT:
	di = m.Env.PyNumber_InPlaceAdd(m, d, A)
	a = m.M
	s = di
	goto f
aR:
	a5 = 0 - a4
	goto aS
aB:
	ap = a7
	aq = a6
	ar = 173
	goto H
aC:
	a9 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= a9 {
		ba = a9
		goto aD
	}
	i = e
	j = c
	k = d
	l = 174
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	if o != 0 {
		goto aX
	}
	i = e
	j = c
	k = d
	l = 175
	goto a
M:
	bC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bC)+56))
	if an == 0 {
		goto N
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if d6 == 0 {
		goto N
	}
	bD = 177
	d7 = m.G5
	G = m.Env.PySlice_New(m, d, q, d7)
	a = m.M
	if G == 0 {
		u = e
		v = q
		w = c
		x = bD
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bE = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, n, G)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto O
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	if bE == 0 {
		u = e
		v = q
		w = c
		x = bD
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto P
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	H = bE
	T = e
	I = c
	J = d
	goto ao
aY:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bs != 0 {
		goto aZ
	}
	bB = bA
a0:
	d5 = m.Env.PyLong_FromLong(m, bB+-1)
	a = m.M
	o = d5
	goto b
J:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dU = m.G26
	dV = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[4])))
	if bu != dU {
		goto a1
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if am&1 == 0 {
		goto a2
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	q = B
	goto M
K:
	if bc == 0 {
		goto a4
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if ds != 0 {
		dt = Fn376(m, n, c)
		a = m.M
		g = dt
		goto L
	}
a4:
	du = Fn377(m, n, c)
	a = m.M
	g = du
	goto L
aE:
	bf = 1
	dv = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[3])))
	if g == bg {
		S = bf
		goto u
	}
	dw = m.G5
	if g == dw {
		goto Q
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = m.G27
	if dx != dy {
		goto a5
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dz != 1 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = E & 32
	bh = int32(uint32(E)>>2) & 7
	if bh == 1 {
		goto a6
	}
	if bh != 2 {
		goto a7
	}
	if ak == 0 {
		goto a8
	}
	if E&64 != 0 {
		goto a9
	}
	bi = 28
ba:
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(g+bi))))
	F = dA
n:
	if F == 32 {
		S = bf
		goto u
	}
Q:
	S = 0
u:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto R
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if S == 0 {
		goto J
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = m.G26
	dK = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[4])))
	if bq != dJ {
		goto bb
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al&1 == 0 {
		goto bc
	}
	dL = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = dL
	goto b
a5:
	dI = m.Env.PyObject_RichCompare(m, g, bg, int32(2))
	a = m.M
	bm = Fn363(m, dI)
	a = m.M
	if 0 <= bm {
		S = bm
		goto u
	}
	bn = 174
	if g != 0 {
		u = e
		v = g
		w = c
		x = bn
		goto e
	}
	i = e
	j = c
	k = d
	l = bn
	goto a
a7:
	if ak == 0 {
		goto bd
	}
	if E&64 != 0 {
		goto be
	}
	bk = 28
bf:
	bl = g + bk
bg:
	dH = *(*int32)(unsafe.Add(a, uint32(bl)))
	F = dH
	goto n
a8:
	dE = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE))))
	F = dF
	goto n
a6:
	if ak == 0 {
		goto bh
	}
	if E&64 != 0 {
		goto bi
	}
	bj = 28
bj:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g+bj))))
	F = dB
	goto n
a9:
	bi = 20
	goto ba
bh:
	dC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	F = dD
	goto n
bi:
	bj = 20
	goto bj
bd:
	dG = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = dG
	goto bg
be:
	bk = 20
	goto bf
bb:
	dR = m.G10
	if bq != dR {
		goto bk
	}
	eR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dS = m.Env.PyFloat_FromDouble(m, base.F64_add(eR, float64(-1)))
	a = m.M
	o = dS
	goto b
bc:
	bs = al & 2
	bt = int32(uint32(al) >> 3)
	if bt == 1 {
		goto aY
	}
	if bt != 2 {
		goto bl
	}
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	co = eI<<30 | eJ
	if bs != 0 {
		goto bm
	}
	cp = co
bn:
	dM = m.Env.PyLong_FromLongLong(m, cp+-1)
	a = m.M
	o = dM
	goto b
bl:
	dN = m.G26
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+48))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	dQ = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	o = dQ
	goto b
bm:
	cp = 0 - co
	goto bn
bk:
	dT = m.Env.PyNumber_InPlaceSubtract(m, c, br)
	a = m.M
	o = dT
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	if t != 0 {
		q = t
		goto M
	}
	i = e
	j = c
	k = d
	l = 177
	goto a
bo:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bw != 0 {
		goto bp
	}
	bz = by
bq:
	d4 = m.Env.PyLong_FromLong(m, bz+1)
	a = m.M
	t = d4
	goto g
a1:
	d1 = m.G10
	if bu != d1 {
		goto br
	}
	eS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d2 = m.Env.PyFloat_FromDouble(m, base.F64_add(eS, float64(1)))
	a = m.M
	t = d2
	goto g
a2:
	bw = am & 2
	bx = int32(uint32(am) >> 3)
	if bx == 1 {
		goto bo
	}
	if bx != 2 {
		goto bs
	}
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cq = eK<<30 | eL
	if bw != 0 {
		goto bt
	}
	cr = cq
bu:
	dW = m.Env.PyLong_FromLongLong(m, cr+1)
	a = m.M
	t = dW
	goto g
bs:
	dX = m.G26
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+48))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	t = d0
	goto g
bt:
	cr = 0 - cq
	goto bu
br:
	d3 = m.Env.PyNumber_Add(m, c, B)
	a = m.M
	t = d3
	goto g
bp:
	bz = 0 - by
	goto bq
aZ:
	bB = 0 - bA
	goto a0
N:
	d9 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = d9
	ea = m.G1
	eb = m.G15
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, ea+65850, b)
	a = m.M
	u = e
	v = q
	w = c
	x = 177
	goto e
aX:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ee = m.G26
	ef = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[4])))
	if bL != ee {
		goto bv
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ao&1 == 0 {
		goto bw
	}
	eg = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	p = eg
h:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	if p != 0 {
		goto bx
	}
	i = e
	j = o
	k = d
	l = 176
	goto a
by:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bN != 0 {
		goto bz
	}
	bQ = bP
bA:
	ep = m.Env.PyLong_FromLong(m, bQ+-1)
	a = m.M
	p = ep
	goto h
bv:
	em = m.G10
	if bL != em {
		goto bB
	}
	eT = *(*float64)(unsafe.Add(a, uint32(e)+8))
	en = m.Env.PyFloat_FromDouble(m, base.F64_add(eT, float64(-1)))
	a = m.M
	p = en
	goto h
bw:
	bN = ao & 2
	bO = int32(uint32(ao) >> 3)
	if bO == 1 {
		goto by
	}
	if bO != 2 {
		goto bC
	}
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	cs = eM<<30 | eN
	if bN != 0 {
		goto bD
	}
	ct = cs
bE:
	eh = m.Env.PyLong_FromLongLong(m, ct+-1)
	a = m.M
	p = eh
	goto h
bC:
	ei = m.G26
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+48))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	el = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, e, bM)
	a = m.M
	p = el
	goto h
bD:
	ct = 0 - cs
	goto bE
bB:
	eo = m.Env.PyNumber_InPlaceSubtract(m, e, bM)
	a = m.M
	p = eo
	goto h
bz:
	bQ = 0 - bP
	goto bA
bx:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		e = p
		c = o
		goto t
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		e = p
		c = o
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = p
	c = o
	goto t
bF:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bZ != 0 {
		goto bG
	}
	b2 = b1
bH:
	eB = m.Env.PyLong_FromLong(m, b2+-1)
	a = m.M
	r = eB
	goto d
ax:
	ey = m.G10
	if bX != ey {
		goto bI
	}
	eU = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ez = m.Env.PyFloat_FromDouble(m, base.F64_add(eU, float64(-1)))
	a = m.M
	r = ez
	goto d
ay:
	bZ = at & 2
	b0 = int32(uint32(at) >> 3)
	if b0 == 1 {
		goto bF
	}
	if b0 != 2 {
		goto bJ
	}
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	cu = eO<<30 | eP
	if bZ != 0 {
		goto bK
	}
	cv = cu
bL:
	et = m.Env.PyLong_FromLongLong(m, cv+-1)
	a = m.M
	r = et
	goto d
bJ:
	eu = m.G26
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+48))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	ex = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, f, bY)
	a = m.M
	r = ex
	goto d
bK:
	cv = 0 - cu
	goto bL
bI:
	eA = m.Env.PyNumber_InPlaceSubtract(m, f, bY)
	a = m.M
	r = eA
	goto d
bG:
	b2 = 0 - b1
	goto bH
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto T
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f = r
	d = as
	goto ab
}
func Fn413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, iV, b, c, ar, iW, iX, iY, iZ, k, dz, b6, i0, i1, b7, b8 int32
	var b9, Z, dA, i2, dB, i3, as, dC, dD, ca, i4, i5, i6, a5, dE, i7 int32
	var i8, at, a6, dF, dG, dH, dI, a7, dJ, i9, ja, au, a8, dK, dL, dM int32
	var dN, cb, dO, jb, cc, jc, av, dP, dQ, jd, je, jf, dR, x, jg, jh int32
	var cd, ce, dS, dT, dU, dV, aw, dW, dX, dY, ji, f, a9, dZ, d0, d1 int32
	var d2, O, ba, d3, jj, jk, d4, d5, cf, d6, jl, d7, cg, d8, d9, ax int32
	var jm, jn, jo, jp, ch, ea, eb, jq, jr, js, bb, ec, ci, ed, ay, ee int32
	var l, ef, eg, cj, jt, ck, P, eh, ei, ej, ek, cl, ju, el, em, jv int32
	var jw, jx, en, jy, jz, eo, ep, eq, er, es, et, eu, ev, ew, az, g int32
	var ex, n, jA, jB, jC, jD, ey, ez, eA, eB, jE, cm, eC, jF, jG, Q int32
	var jH, cn, jI, eD, bc, co, jJ, jK, jL, eE, eF, jM, jN, aa, bd, eG int32
	var eH, eI, eJ, eK, eL, eM, jO, jP, jQ, jR, eN, eO, eP, eQ, jS, cp int32
	var eR, jT, jU, aA, cq, jV, eS, be, cr, jW, jX, jY, eT, eU, jZ, j0 int32
	var ab, cs, eV, eW, ct, eX, eY, cu, j1, j2, aB, bf, eZ, e0, e1, e2 int32
	var bg, e3, j3, j4, aC, bh, e4, e5, e6, e7, bi, e8, j5, j6, aD, bj int32
	var e9, fa, fb, fc, fd, fe, ff, j7, u, fg, aE, A, B, C, D, j8 int32
	var cv, fh, j9, cw, cx, fi, ka, kb, E, F, fj, fk, fl, fm, fn, fo int32
	var cy, kc, bk, cz, kd, ke, kf, fp, fq, kg, kh, aF, bl, fr, fs, cA int32
	var ft, fu, fv, fw, ki, cB, kj, aG, fx, fy, kk, kl, km, cC, cD, fz int32
	var fA, bm, kn, ko, fB, kp, kq, kr, aH, bn, ks, kt, cE, aI, fC, fD int32
	var cF, cG, cH, fE, fF, bo, aJ, bp, ku, kv, kw, aK, fG, fH, fI, cI int32
	var fJ, fK, cJ, fL, fM, cK, kx, ky, aL, kz, fN, fO, bq, fP, kA, kB int32
	var aM, kC, fQ, fR, br, fS, kD, kE, aN, kF, fT, fU, fV, fW, bs, R int32
	var bt, bu, S, aO, fX, fY, fZ, kG, bv, aP, bw, f0, kH, kI, aQ, kJ int32
	var f1, f2, G, H, kK, kL, I, kM, kN, cL, aR, f3, f4, cM, cN, f5 int32
	var f6, bx, T, by, kO, h, kP, f7, f8, f9, kQ, kR, ga, gb, cO, gc int32
	var kS, gd, cP, ge, gf, aS, kT, kU, kV, kW, cQ, gg, gh, kX, kY, kZ int32
	var bz, gi, cR, gj, cS, gk, gl, o, gm, gn, cT, k0, cU, U, gp, gq int32
	var gr, gs, gt, k1, gu, gv, k2, k3, k4, k5, k6, gw, gx, gy, i, gz int32
	var gA, q, gB, gC, k7, k8, k9, la, gD, gE, gF, gG, bA, lb, lc, ld int32
	var gH, gI, le, cV, gJ, lf, lg, V, lh, gK, li, lj, aT, lk, gL, gM int32
	var gN, gO, ll, lm, ln, lo, gP, gQ, gR, gS, lp, cW, gT, lq, lr, aU int32
	var gU, ls, lt, aV, cX, gV, gW, cY, gX, gY, cZ, lu, lv, aW, lw, gZ int32
	var g0, lx, ly, g1, c0, c1, g2, g3, g4, W, X, c2, c3, c4, c5, c6 int32
	var c7, bB, lz, lA, bC, g5, g6, g7, g8, lB, lC, bD, g9, ha, hb, hc int32
	var lD, lE, bE, hd, he, lF, c8, lG, lH, lI, lJ, lK, c9, da, db, dc int32
	var hf, hg, hh, ac, ad, bF, bG, bH, bI, bJ, bK, bL, lL, lM, lN, J int32
	var lO, lP, dd, ae, hi, hj, de, df, hk, hl, bM, bN, Y, lQ, d, bO int32
	var hm, hn, ho, hp, bP, K, hq, lR, lS, hr, hs, bQ, ht, lT, hu, dg int32
	var hv, hw, aX, lU, lV, lW, lX, dh, hx, hy, lY, lZ, l2, aY, hz, di int32
	var hA, aZ, hB, hC, p, hD, hE, l3, dj, af, hF, hG, l4, l5, hH, hI int32
	var hJ, hK, e, hL, hM, j, hN, hO, l6, l7, l8, l9, hP, hQ, hR, hS int32
	var ma, dk, hT, mb, mc, L, md, dl, me, bR, dm, mf, mg, mh, hU, hV int32
	var mi, mj, a0, bS, hW, hX, hY, hZ, dn, h0, h1, mk, ml, mm, mn, h2 int32
	var h3, h4, h5, mo, do, h6, mp, mq, a1, dp, mr, bT, dq, ms, mt, mu int32
	var h7, h8, mv, mw, a2, dr, h9, ia, ds, ib, ic, id, mx, my, bU, bV int32
	var ie, ig, ih, ii, ij, mz, ik, mA, il, im, in, io, mB, mC, mD, ip int32
	var iq, bW, bX, bY, bZ, b0, b1, ir, is, it, dt, mE, iu, iv, mF, mG int32
	var mH, r, s, t, iw, ix, a3, a4, du, v, w, dv, dw, dx, b2, y int32
	var ag, ah, ai, z, aj, ak, al, b3, iy, iz, b4, iA, iB, iC, iD, b5 int32
	var iE, iF, iG, iH, iI, dy, am, an, ao, ap, aq, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU int32
	_, _, _, _, _, _, _, _, _ = jp, js, jx, kW, kZ, k4, lX, l2, mH
	N = 0
	iV = m.G0
	b = iV - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	c = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	if c != 0 {
		goto bs
	}
	b8 = N
	b9 = 1950
T:
	Z = 0
	y = b8
	ag = b9
	ah = Z
	ai = Z
	z = Z
	aj = Z
	ak = Z
	al = Z
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b3 == 0 {
		goto i
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iy {
		goto i
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iz
	if iz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
i:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b4 == 0 {
		goto j
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iA {
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iB
	if iB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	iC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iC {
		goto k
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iD
	if iD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if b5 == 0 {
		goto l
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iE {
		goto l
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iF
	if iF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
l:
	if z == 0 {
		goto m
	}
	iG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iG {
		goto m
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iH
	if iH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	iI = m.G1
	Fn249(m, iI+66003, ag, iI+3523)
	a = m.M
	dy = 0
	am = ah
	an = ai
	ao = aj
	ap = ak
	aq = al
U:
	if c == 0 {
		goto n
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iJ {
		goto n
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iK
	if iK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	iL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iL {
		goto o
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iM
	if iM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	if an == 0 {
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iN {
		goto p
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iO
	if iO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
p:
	if aq == 0 {
		goto q
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iP {
		goto q
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iQ
	if iQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	if ap == 0 {
		goto r
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iR {
		goto r
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iS
	if iS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
r:
	if ao == 0 {
		goto s
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iT {
		goto s
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iU
	if iU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	m.G0 = b + 192
	return dy
bt:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		dB = b7
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
	i2 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dB = i2
bu:
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = c
	i3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = i3 + 12
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	as = Fn253(m, k, b+144|4, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	if as != 0 {
		goto bv
	}
	v = b6
	w = 1955
b:
	dv = v
	dw = w
	dx = 0
V:
	b2 = 0
	y = dv
	ag = dw
	ah = k
	ai = b2
	z = dx
	aj = b2
	ak = b2
	al = b2
	goto d
bs:
	ar = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[5])))
	iX = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[6])))
	iY = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	iZ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
	k = Fn245(m, ar+774168, iW, iX, iY, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	dz = 1951
	if k == 0 {
		b8 = N
		b9 = dz
		goto T
	}
	b6 = 0
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[9])))
	b7 = m.Env.PyObject_CallObject(m, i1, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = b7
	if b7 != 0 {
		goto bt
	}
	b8 = b6
	b9 = dz
	goto T
bv:
	dC = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dC {
		goto W
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dD
	if dD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[10])))
	i6 = m.Env.PyDict_DelItem(m, c, i5)
	a = m.M
	if !(ca <= i6) {
		v = ca
		w = 1956
		goto b
	}
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	dE = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[12])))
	at = Fn253(m, i8, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = at
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a6 == a5 {
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if at == 0 {
		v = a5
		w = 1958
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dH {
		goto X
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dI
	if dI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	dJ = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[12])))
	au = Fn253(m, ja, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = au
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a8 == a7 {
		goto u
	}
	dK = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dK {
		goto u
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dL
	if dL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if au == 0 {
		v = a7
		w = 1959
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dM {
		goto Y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cb
	dO = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[7])))
	cc = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[14])))
	jc = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, jb, cc, jc)
	a = m.M
	if av == cb {
		goto bw
	}
	dP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dP {
		x = av
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dP + 1
	x = av
Z:
	jg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jh = m.G12
	if jg == jh {
		goto bx
	}
	aw = x
	dW = b + 148
	dX = -2147483648
by:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dY
	ji = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ji
	f = Fn253(m, aw, dW, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if a9 == dY {
		goto v
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dZ {
		goto v
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = d0
	if d0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d1 {
		goto aa
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2
	if d2 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aa:
	O = 1960
	ba = 0
	if f == ba {
		v = ba
		w = O
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	jj = m.G13
	if d3 == jj {
		goto bz
	}
	jk = m.G14
	if d3 != jk {
		goto bA
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d4 != 2 {
		ax = d4
		goto ab
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < d6 {
		d7 = d5
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = d6 + 1
	jl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d7 = jl
bB:
	cg = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < d8 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = d8 + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	ay = cf
ac:
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if ee <= 1073741823 {
		goto bD
	}
	az = b + 184
	g = ay
f:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = ex
	n = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	jA = m.G18
	if g == jA {
		goto ad
	}
	jB = m.G17
	if g == jB {
		goto ad
	}
	jC = m.G5
	if g != jC {
		goto bE
	}
ad:
	jD = m.G18
	eA = base.B2i32(g == jD)
bF:
	if eA == 0 {
		goto bG
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		Q = g
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eB + 1
	Q = g
w:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	cn = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jI
	eD = b + 148
	bc = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[12])))
	co = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[16])))
	if co != jJ {
		goto bH
	}
	eE = 24
bI:
	eF = *(*int32)(unsafe.Add(a, uint32(bc+eE)))
	if eF == 0 {
		goto ae
	}
	jM = m.T0[eF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, eD, -2147483646, 0)
	a = m.M
	aa = jM
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aa
	bd = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bd == 0 {
		goto x
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eG {
		goto x
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eH
	if eH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
x:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eJ {
		goto af
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eK
	if eK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	if aa == 0 {
		ix = eI
		goto ag
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eL {
		goto ah
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eM
	if eM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	jO = m.G18
	if n == jO {
		goto ai
	}
	jP = m.G17
	if n == jP {
		goto ai
	}
	jQ = m.G5
	if n != jQ {
		goto bK
	}
ai:
	jR = m.G18
	eP = base.B2i32(n == jR)
bL:
	if eP == 0 {
		goto bM
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		aA = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ + 1
	aA = n
y:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	cq = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jV
	eS = b + 148
	be = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[12])))
	cr = *(*int32)(unsafe.Add(a, uint32(be)+4))
	jW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[16])))
	if cr != jW {
		goto bN
	}
	eT = 24
bO:
	eU = *(*int32)(unsafe.Add(a, uint32(be+eT)))
	if eU == 0 {
		goto aj
	}
	jZ = m.T0[eU].(func(*base.Module, int32, int32, int32, int32) int32)(m, be, eS, -2147483646, 0)
	a = m.M
	ab = jZ
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	cs = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eV {
		goto ak
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ak:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ct
	if ab == ct {
		iw = ct
		goto al
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		goto am
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY
	if eY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[12])))
	aB = Fn253(m, j2, b+148, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aB
	bf = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bf == cu {
		goto z
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eZ {
		goto z
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e0
	if e0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aB != 0 {
		goto bQ
	}
	a3 = cu
	a4 = 1963
g:
	du = 0
	y = a3
	ag = a4
	ah = k
	ai = g
	z = du
	aj = du
	ak = du
	al = n
	goto d
an:
	v = 0
	w = 1960
	goto b
bw:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bR
	}
	jd = m.G22
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_GivenExceptionMatches(m, dQ, je)
	a = m.M
	if jf == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dR = Fn269(m, cc)
	a = m.M
	if dR == 0 {
		goto an
	}
	x = dR
	goto Z
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dS + 1
bS:
	dT = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dT {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dT + 1
bT:
	dU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dU {
		goto ao
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dV
	if dV != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	aw = ce
	dW = b + 144
	dX = 1
	goto by
ap:
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	az = eu
	g = ev
	goto f
bD:
	es = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	et = b + 184
	if es != 0 {
		az = et
		g = ay
		goto f
	}
	eu = et
	ev = ay
	ew = f
	goto ap
bA:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l
	if l == 0 {
		v = ba
		w = O
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ef {
		goto aq
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eg
	if eg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cj
	jt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(jt)+112))
	P = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if P == cj {
		ei = cj
		goto bU
	}
	eh = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eh
	if eh != 0 {
		goto bV
	}
	ei = 1
bU:
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ej {
		goto ar
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ek
	if ek != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cl
	ju = Fn256(m)
	a = m.M
	if ju != 0 {
		eo = cl
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ei
	el = m.G1
	if P != 0 {
		goto bW
	}
	em = 27635
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el + em
	jv = m.G9
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, el+53039, b+128)
	a = m.M
	dv = P
	dw = O
	dx = cl
	goto V
bY:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ec {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = ec + 1
bZ:
	ci = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	ed = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ed {
		ay = bb
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ed + 1
	ay = bb
	goto ac
ab:
	if ax < 3 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	jm = m.G1
	jn = m.G9
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, jm+124945, b+96)
	a = m.M
	v = ba
	w = O
	goto b
bz:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d9 == 2 {
		goto bY
	}
	ax = d9
	goto ab
b0:
	ch = 0
	if ax < ch {
		v = ch
		w = O
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ea = m.G1
	if ax == 1 {
		goto b1
	}
	eb = 27635
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ea + eb
	jq = m.G9
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = m.Env.PyErr_Format(m, jr, ea+53039, b+112)
	a = m.M
	v = ch
	w = O
	goto b
b1:
	eb = 125320
	goto b2
b3:
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if ep <= 1073741823 {
		goto b4
	}
	az = b + 176
	g = P
	goto f
as:
	dv = P
	dw = O
	dx = eo
	goto V
bV:
	en = 0
	jy = m.T0[ck].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	jz = Fn257(m, jy, 2)
	a = m.M
	if en <= jz {
		goto b3
	}
	eo = en
	goto as
bW:
	em = 125320
	goto bX
b4:
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eq
	er = b + 176
	if eq == 0 {
		eu = er
		ev = P
		ew = l
		goto ap
	}
	az = er
	g = P
	goto f
ag:
	a3 = ix
	a4 = 1961
	goto g
bE:
	ey = 0
	ez = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ez < ey {
		ix = ey
		goto ag
	}
	eA = ez
	goto bF
bG:
	jE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[18])))
	eC = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < eC {
		Q = cm
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = eC + 1
	jF = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[18])))
	Q = jG
	goto w
ae:
	jN = m.Env.PyObject_VectorcallDict(m, bc, eD, int32(-2147483646), int32(0))
	a = m.M
	aa = jN
	goto bJ
bH:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(co)+85)))
	if jK&8 == 0 {
		goto ae
	}
	jL = *(*int32)(unsafe.Add(a, uint32(co)+28))
	eE = jL
	goto bI
al:
	a3 = iw
	a4 = 1962
	goto g
bK:
	eN = 0
	eO = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eO < eN {
		iw = eN
		goto al
	}
	eP = eO
	goto bL
bM:
	jS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[18])))
	eR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eR {
		aA = cp
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eR + 1
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[18])))
	aA = jU
	goto y
aj:
	j0 = m.Env.PyObject_VectorcallDict(m, be, eS, int32(-2147483646), int32(0))
	a = m.M
	ab = j0
	goto bP
bN:
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+85)))
	if jX&8 == 0 {
		goto aj
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cr)+28))
	eT = jY
	goto bO
bQ:
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e1 {
		goto at
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e2
	if e2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
at:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bg
	e3 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[12])))
	aC = Fn253(m, j4, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aC
	bh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bh == bg {
		goto A
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e4 {
		goto A
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e5
	if e5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aC == 0 {
		a3 = bg
		a4 = 1965
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto au
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
au:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bi
	e8 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[12])))
	aD = Fn253(m, j6, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aD
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj == bi {
		goto B
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < e9 {
		goto B
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fa
	if fa != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if aD == 0 {
		a3 = bi
		a4 = 1966
		goto g
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fb {
		goto av
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fc
	if fc != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fd
	fe = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ff + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	j7 = m.Env.PyDict_Size(m, c)
	a = m.M
	if fe == j7 {
		goto b6
	}
	il = fd
	im = 0
	in = n
	io = g
b7:
	mB = m.G1
	mC = m.G6
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	m.Env.PyErr_SetString(m, mD, mB+48711)
	a = m.M
	bW = 0
	bX = 1967
	bY = il
	bZ = im
	b0 = in
	b1 = io
C:
	y = bW
	ag = bX
	ah = k
	ai = b1
	z = 0
	aj = bY
	ak = bZ
	al = b0
	goto d
a:
	y = r
	ag = s
	ah = k
	ai = D
	z = t
	aj = E
	ak = F
	al = C
	goto d
aw:
	is = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < is {
		goto ax
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = it
	if it != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	dt = 0
	mE = Fn256(m)
	a = m.M
	if mE == dt {
		goto b8
	}
	r = dt
	s = K
	t = 0
	goto a
ay:
	bW = iq
	bX = 1970
	bY = E
	bZ = F
	b0 = j
	b1 = e
	goto C
az:
	bW = ip
	bX = 1971
	bY = E
	bZ = F
	b0 = j
	b1 = e
	goto C
b6:
	u = b + 148
	fg = 0
	aE = c
	A = fg
	B = fg
	C = n
	D = g
b9:
	j8 = m.Env.PyDict_Next(m, aE, b+172, b+144, b+188)
	a = m.M
	if j8 == 0 {
		goto ca
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fh = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fh {
		cw = cv
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = fh + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	cw = j9
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fi = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fi {
		E = cx
		F = cw
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fi + 1
	ka = *(*int32)(unsafe.Add(a, uint32(b)+180))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	E = kb
	F = ka
cc:
	if B == 0 {
		goto D
	}
	fj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fj {
		goto D
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fk
	if fk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	if A == fl {
		goto E
	}
	fm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fm {
		goto E
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fn
	if fn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fo
	cy = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kc
	bk = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[12])))
	cz = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[16])))
	if cz != kd {
		goto cd
	}
	fp = 24
ce:
	fq = *(*int32)(unsafe.Add(a, uint32(bk+fp)))
	if fq == 0 {
		goto aA
	}
	kg = m.T0[fq].(func(*base.Module, int32, int32, int32, int32) int32)(m, bk, u, -2147483646, 0)
	a = m.M
	aF = kg
cf:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bl == 0 {
		goto F
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fr {
		goto F
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fs
	if fs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
F:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cA
	if aF != 0 {
		goto cg
	}
	r = cA
	s = 1968
	t = 0
	goto a
ch:
	il = E
	im = F
	in = j
	io = e
	goto b7
aB:
	lO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lP = m.G12
	if lO == lP {
		goto ci
	}
	bM = -2147483647
	bN = u
	Y = J
G:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lQ
	d = Fn253(m, Y, bN, bM)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bO == 0 {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto H
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	ho = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ho {
		goto aC
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hp
	if hp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	K = 1969
	if d != 0 {
		goto cj
	}
	r = 0
	s = K
	t = bP
	goto a
ca:
	fz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fz {
		goto aD
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fA
	if fA != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aD:
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn246(m, bm, b+164, b+160, b+156)
	a = m.M
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[21])))
	fB = Fn252(m, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fB
	if fB != 0 {
		goto ck
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	c5 = 0
	c6 = kp
aE:
	Fn233(m, c5)
	a = m.M
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c7
	Fn233(m, c6)
	a = m.M
	bB = m.G1
	Fn249(m, bB+66003, 1975, bB+3523)
	a = m.M
	Fn250(m, bm, b+184, b+176, b+180)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c7
	lz = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[12])))
	bC = Fn253(m, lA, b+148, -2147483647)
	a = m.M
	if bC != 0 {
		goto cl
	}
	ac = c7
	ad = 1977
e:
	bF = ac
	bG = ad
	bH = D
	bI = 0
	bJ = A
	bK = B
	bL = C
I:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn251(m, bm, lL, lM, lN)
	a = m.M
	y = bF
	ag = bG
	ah = k
	ai = bH
	z = bI
	aj = bJ
	ak = bK
	al = bL
	goto d
aA:
	kh = m.Env.PyObject_VectorcallDict(m, bk, u, int32(-2147483646), int32(0))
	a = m.M
	aF = kh
	goto cf
cd:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+85)))
	if ke&8 == 0 {
		goto aA
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cz)+28))
	fp = kf
	goto ce
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		goto aF
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fu
	if fu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aF:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fv
	fw = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[7])))
	cB = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[23])))
	kj = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ki, cB, kj)
	a = m.M
	if aG == fv {
		goto cm
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fx {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = fx + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	J = aG
	goto aB
cm:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto aG
	}
	kk = m.G22
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = m.Env.PyErr_GivenExceptionMatches(m, fy, kl)
	a = m.M
	if km != 0 {
		goto co
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	r = cC
	s = 1969
	t = cC
	goto a
aG:
	cD = Fn269(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cD
	if cD != 0 {
		J = cD
		goto aB
	}
	r = cA
	s = 1969
	t = 0
	goto a
co:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
aH:
	hf = m.G5
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < hg {
		dy = hf
		am = k
		an = c9
		ao = da
		ap = db
		aq = dc
		goto U
	}
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(hh))) = hg + 1
	dy = hh
	am = k
	an = c9
	ao = da
	ap = db
	aq = dc
	goto U
ck:
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[10])))
	aH = Fn252(m, kr)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aH == 0 {
		c5 = bn
		c6 = 0
		goto aE
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	kt = m.G12
	if ks == kt {
		goto cp
	}
	bo = -2147483646
	aJ = 0
	bp = u
J:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aJ
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	kw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aK = Fn253(m, kw, bp, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aK
	Fn233(m, aJ)
	a = m.M
	fG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aI:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fI
	cI = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aJ:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cJ
	if aK == cJ {
		c5 = fI
		c6 = cJ
		goto aE
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fL {
		goto aK
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fM
	if fM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aK:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[12])))
	aL = Fn253(m, ky, b+148, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aL
	kz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn233(m, kz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	if aL != 0 {
		goto cq
	}
	ac = cK
	ad = 1981
	goto e
cp:
	cE = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fC + 1
cr:
	fD = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < fD {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = fD + 1
cs:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cE
	cG = 3
	cH = b + 144
	fE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fE {
		bo = cG
		aJ = aI
		bp = cH
		goto J
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = fF
	if fF != 0 {
		bo = cG
		aJ = aI
		bp = cH
		goto J
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	bo = cG
	aJ = aI
	bp = cH
	goto J
cq:
	fN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fN {
		goto aL
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fO
	if fO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	fP = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[12])))
	aM = Fn253(m, kB, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	kC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn233(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bq
	if aM == 0 {
		ac = bq
		ad = 1982
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fQ {
		goto aM
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fR
	if fR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aM:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = br
	fS = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[12])))
	aN = Fn253(m, kE, b+148, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aN
	kF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn233(m, kF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = br
	if aN == 0 {
		ac = br
		ad = 1983
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	fV = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fW {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fW + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c
	bs = b + 148
	R = D
	bt = A
	bu = B
	S = C
	aO = c
	fX = fV
cu:
	fY = 0
	fZ = 1
	kG = Fn415(m, aO, fX, b+168, b+180, b+176, fZ)
	a = m.M
	switch kG + fZ {
	case 0:
		bF = fY
		bG = 1984
		bH = R
		bI = fY
		bJ = bt
		bK = bu
		bL = S
		goto I
	case 1:
		goto cv
	default:
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn233(m, bu)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	bw = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn233(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	f0 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[12])))
	aQ = Fn253(m, kI, bs, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aQ
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn233(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aP
	if aQ != 0 {
		goto cw
	}
	W = aP
	X = 1985
c:
	c2 = W
	c3 = X
	c4 = 0
aO:
	bF = c2
	bG = c3
	bH = R
	bI = c4
	bJ = bw
	bK = bv
	bL = S
	goto I
aP:
	bF = g2
	bG = g3
	bH = i
	bI = g4
	bJ = bw
	bK = bv
	bL = q
	goto I
K:
	g2 = c0
	g3 = c1
	g4 = 0
	goto aP
cx:
	c0 = g1
	c1 = 1988
	goto K
aQ:
	if gH == 0 {
		goto cy
	}
	gI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gI {
		V = i
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gI + 1
	V = i
L:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lh
	gK = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	aT = Fn253(m, lj, bs, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	lk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn233(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aR:
	if aT != 0 {
		goto cz
	}
	c0 = G
	c1 = 1987
	goto K
cv:
	gF = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gF {
		goto aS
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gG
	if gG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aS:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	lb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn233(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bA
	lc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn233(m, lc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bA
	ld = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn233(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bA
	c9 = R
	da = bt
	db = bu
	dc = S
	goto aH
cw:
	f1 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f1 {
		goto aT
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f2
	if f2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aT:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = G
	H = 1986
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[23])))
	I = Fn252(m, kL)
	a = m.M
	if I == G {
		W = G
		X = H
		goto c
	}
	kM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kN = m.G12
	if kM == kN {
		goto cA
	}
	bx = -2147483647
	T = I
	by = u
M:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bw
	kO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kO
	h = Fn253(m, T, by, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	kP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn233(m, kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f7 {
		goto aU
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = f8
	if f8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aU:
	if h == 0 {
		W = G
		X = H
		goto c
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kQ = m.G13
	if f9 == kQ {
		goto cB
	}
	kR = m.G14
	if f9 != kR {
		goto cC
	}
	ga = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ga != 2 {
		aS = ga
		goto aV
	}
	gb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gc {
		gd = gb
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gc + 1
	kS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gd = kS
cD:
	cP = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ge {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = ge + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	cS = cO
aW:
	gk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gk {
		goto aX
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gl
	if gl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	i = cS
N:
	gz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gz {
		goto aY
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gA
	if gA != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gB {
		goto aZ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gC
	if gC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	k7 = m.G18
	if i == k7 {
		goto a0
	}
	k8 = m.G17
	if i == k8 {
		goto a0
	}
	k9 = m.G5
	if i != k9 {
		goto cF
	}
a0:
	la = m.G18
	gH = base.B2i32(i == la)
	goto aQ
cA:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cL
	aR = *(*int32)(unsafe.Add(a, uint32(I)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < f3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = f3 + 1
cG:
	f4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f4 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f4 + 1
cH:
	cM = 2
	cN = b + 144
	f5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f5 {
		bx = cM
		T = aR
		by = cN
		goto M
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f6
	if f6 != 0 {
		bx = cM
		T = aR
		by = cN
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bx = cM
	T = aR
	by = cN
	goto M
cC:
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o == 0 {
		W = G
		X = H
		goto c
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gm {
		goto a1
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gn
	if gn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a1:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cT
	k0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(k0)+112))
	U = m.T0[cU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if U == cT {
		gq = cT
		goto cI
	}
	gp = m.T0[cU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gp
	if gp != 0 {
		goto cJ
	}
	gq = 1
cI:
	gr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gr {
		goto a2
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gs
	if gs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a2:
	gt = 0
	k1 = Fn256(m)
	a = m.M
	if k1 != 0 {
		gw = gt
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gq
	gu = m.G1
	if U != 0 {
		goto cK
	}
	gv = 27635
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gu + gv
	k2 = m.G9
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, gu+53039, b+32)
	a = m.M
	c2 = U
	c3 = H
	c4 = gt
	goto aO
cM:
	bz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gi = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gi {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gi + 1
cN:
	cR = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cR
	gj = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gj {
		cS = bz
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gj + 1
	cS = bz
	goto aW
aV:
	if aS < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	kT = m.G1
	kU = m.G9
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_Format(m, kV, kT+124945, b)
	a = m.M
	W = G
	X = H
	goto c
cB:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gf == 2 {
		goto cM
	}
	aS = gf
	goto aV
cO:
	cQ = 0
	if aS < cQ {
		W = cQ
		X = H
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	gg = m.G1
	if aS == 1 {
		goto cP
	}
	gh = 27635
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gg + gh
	kX = m.G9
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = m.Env.PyErr_Format(m, kY, gg+53039, b+16)
	a = m.M
	W = cQ
	X = H
	goto c
cP:
	gh = 125320
	goto cQ
cR:
	gx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gx {
		i = U
		goto N
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gy
	if gy != 0 {
		i = U
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = U
	goto N
a3:
	c2 = U
	c3 = H
	c4 = gw
	goto aO
cJ:
	k5 = m.T0[cU].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	k6 = Fn257(m, k5, 2)
	a = m.M
	if 0 <= k6 {
		goto cR
	}
	gw = o
	goto a3
cK:
	gv = 125320
	goto cL
cF:
	gD = 0
	gE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if gD <= gE {
		gH = gE
		goto aQ
	}
	g2 = 0
	g3 = 1987
	g4 = gD
	goto aP
cy:
	le = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[18])))
	gJ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < gJ {
		V = cV
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = gJ + 1
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[18])))
	V = lg
	goto L
cz:
	gN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gN {
		goto a4
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gO
	if gO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	ll = m.G18
	if q == ll {
		goto a5
	}
	lm = m.G17
	if q == lm {
		goto a5
	}
	ln = m.G5
	if q != ln {
		goto cS
	}
a5:
	lo = m.G18
	gR = base.B2i32(q == lo)
cT:
	if gR == 0 {
		goto cU
	}
	gS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gS {
		aU = q
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = gS + 1
	aU = q
O:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aU
	gU = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[12])))
	aV = Fn253(m, lt, bs, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aV
	cX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gV = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < gV {
		goto a6
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = gW
	if gW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
a6:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cY
	if aV == cY {
		g1 = cY
		goto a7
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gX {
		goto a8
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gY
	if gY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a8:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[12])))
	aW = Fn253(m, lv, bs, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aW
	lw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn233(m, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cZ
	if aW != 0 {
		goto cV
	}
	c0 = cZ
	c1 = 1989
	goto K
a7:
	goto cx
cS:
	gP = 0
	gQ = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if gQ < gP {
		g1 = gP
		goto a7
	}
	gR = gQ
	goto cT
cU:
	lp = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[18])))
	gT = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gT {
		aU = cW
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gT + 1
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[18])))
	aU = lr
	goto O
cV:
	gZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gZ {
		goto a9
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = g0
	if g0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	lx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+184))
	R = i
	bt = bw
	bu = bv
	S = q
	aO = ly
	fX = lx
	goto cu
cl:
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		goto ba
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g6
	if g6 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ba:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g7
	g8 = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[12])))
	bD = Fn253(m, lC, b+148, -2147483647)
	a = m.M
	if bD == 0 {
		ac = g7
		ad = 1978
		goto e
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < g9 {
		goto bb
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ha
	if ha != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bb:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hb
	hc = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[12])))
	bE = Fn253(m, lE, b+148, -2147483647)
	a = m.M
	if bE == 0 {
		ac = hb
		ad = 1979
		goto e
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hd {
		goto bc
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = he
	if he != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bc:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn233(m, lF)
	a = m.M
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c8
	lG = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn233(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c8
	lH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn233(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c8
	lI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	lK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn251(m, bm, lI, lJ, lK)
	a = m.M
	c9 = D
	da = A
	db = B
	dc = C
	goto aH
ci:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	ae = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hi = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hi {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hi + 1
cW:
	hj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hj {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hj + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ae
	de = 2
	df = b + 144
	hk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hk {
		bM = de
		bN = df
		Y = ae
		goto G
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hl
	if hl != 0 {
		bM = de
		bN = df
		Y = ae
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bM = de
	bN = df
	Y = ae
	goto G
cj:
	hq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lR = m.G13
	if hq == lR {
		goto cY
	}
	lS = m.G14
	if hq != lS {
		goto cZ
	}
	hr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hr != 2 {
		aX = hr
		goto bd
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ht {
		hu = hs
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ht + 1
	lT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hu = lT
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bQ
	dg = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hv {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = hv + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dg
	aZ = bQ
be:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hB {
		e = aZ
		goto h
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hC
	if hC == 0 {
		hJ = d
		hK = aZ
		goto bf
	}
	e = aZ
h:
	hL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hL {
		goto bg
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hM
	if hM != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hN {
		goto bh
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hO
	if hO != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	l6 = m.G18
	if e == l6 {
		goto bi
	}
	l7 = m.G17
	if e == l7 {
		goto bi
	}
	l8 = m.G5
	if e != l8 {
		goto c2
	}
bi:
	l9 = m.G18
	hR = base.B2i32(e == l9)
c3:
	if hR == 0 {
		goto c4
	}
	hS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hS {
		L = e
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hS + 1
	L = e
P:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = L
	md = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = md
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	dl = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = me
	bR = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[12])))
	dm = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[16])))
	if dm != mf {
		goto c5
	}
	hU = 24
c6:
	hV = *(*int32)(unsafe.Add(a, uint32(bR+hU)))
	if hV == 0 {
		goto bj
	}
	mi = m.T0[hV].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, u, -2147483646, 0)
	a = m.M
	a0 = mi
c7:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bS == 0 {
		goto Q
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hW {
		goto Q
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hX
	if hX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hY {
		goto bk
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hZ
	if hZ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bk:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dn
	if a0 == dn {
		iq = dn
		goto ay
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < h0 {
		goto bl
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h1
	if h1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	mk = m.G18
	if j == mk {
		goto bm
	}
	ml = m.G17
	if j == ml {
		goto bm
	}
	mm = m.G5
	if j != mm {
		goto c8
	}
bm:
	mn = m.G18
	h4 = base.B2i32(j == mn)
c9:
	if h4 == 0 {
		goto da
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h5 {
		a1 = j
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = h5 + 1
	a1 = j
R:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	dp = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mr
	bT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[12])))
	dq = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[16])))
	if dq != ms {
		goto db
	}
	h7 = 24
dc:
	h8 = *(*int32)(unsafe.Add(a, uint32(bT+h7)))
	if h8 == 0 {
		goto bn
	}
	mv = m.T0[h8].(func(*base.Module, int32, int32, int32, int32) int32)(m, bT, u, -2147483646, 0)
	a = m.M
	a2 = mv
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	h9 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < h9 {
		goto bo
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = ia
	if ia != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bo:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ds
	if a2 == ds {
		ip = ds
		goto az
	}
	ib = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ib {
		goto bp
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ic
	if ic != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bp:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[12])))
	bU = Fn253(m, my, u, -2147483648)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bV == id {
		goto S
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ie {
		goto S
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ig
	if ig != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
S:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ih
	if bU != 0 {
		goto de
	}
	bW = ih
	bX = 1972
	bY = E
	bZ = F
	b0 = j
	b1 = e
	goto C
bf:
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
	e = hK
	goto h
cZ:
	p = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if p == 0 {
		r = d
		s = K
		t = bP
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hD {
		goto bq
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hE
	if hE != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bq:
	l3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	af = m.T0[dj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = af
	if af != 0 {
		goto df
	}
	ir = 0
	goto aw
dg:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	hz = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hz {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hz + 1
dh:
	di = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = di
	hA = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hA {
		aZ = aY
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hA + 1
	aZ = aY
	goto be
bd:
	if aX < 3 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lU = m.G1
	lV = m.G9
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_Format(m, lW, lU+124945, b+48)
	a = m.M
	r = d
	s = K
	t = bP
	goto a
cY:
	hw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hw == 2 {
		goto dg
	}
	aX = hw
	goto bd
di:
	dh = 0
	if aX < dh {
		r = d
		s = K
		t = dh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	hx = m.G1
	if aX == 1 {
		goto dj
	}
	hy = 27635
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hx + hy
	lY = m.G9
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	l2 = m.Env.PyErr_Format(m, lZ, hx+53039, b+64)
	a = m.M
	r = d
	s = K
	t = dh
	goto a
dj:
	hy = 125320
	goto dk
df:
	hF = m.T0[dj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hF
	if hF == 0 {
		ir = 1
		goto aw
	}
	hG = 0
	l4 = m.T0[dj].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	l5 = Fn257(m, l4, 2)
	a = m.M
	if !(hG <= l5) {
		r = hG
		s = K
		t = p
		goto a
	}
	hH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hH {
		e = af
		goto h
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hI
	if hI != 0 {
		e = af
		goto h
	}
	hJ = p
	hK = af
	goto bf
c2:
	hP = 0
	hQ = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hQ < hP {
		iq = hP
		goto ay
	}
	hR = hQ
	goto c3
c4:
	ma = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[18])))
	hT = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hT {
		L = dk
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hT + 1
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[18])))
	L = mc
	goto P
bj:
	mj = m.Env.PyObject_VectorcallDict(m, bR, u, int32(-2147483646), int32(0))
	a = m.M
	a0 = mj
	goto c7
c5:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+85)))
	if mg&8 == 0 {
		goto bj
	}
	mh = *(*int32)(unsafe.Add(a, uint32(dm)+28))
	hU = mh
	goto c6
c8:
	h2 = 0
	h3 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if h3 < h2 {
		ip = h2
		goto az
	}
	h4 = h3
	goto c9
da:
	mo = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[18])))
	h6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h6 {
		a1 = do
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = h6 + 1
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[18])))
	a1 = mq
	goto R
bn:
	mw = m.Env.PyObject_VectorcallDict(m, bT, u, int32(-2147483646), int32(0))
	a = m.M
	a2 = mw
	goto dd
db:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+85)))
	if mt&8 == 0 {
		goto bn
	}
	mu = *(*int32)(unsafe.Add(a, uint32(dq)+28))
	h7 = mu
	goto dc
de:
	ii = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ii {
		goto br
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ij
	if ij != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
br:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mA = m.Env.PyDict_Size(m, ik)
	a = m.M
	if mz == mA {
		aE = ik
		A = E
		B = F
		C = j
		D = e
		goto b9
	}
	goto ch
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ir
	iu = m.G1
	if af != 0 {
		goto dl
	}
	iv = 27635
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iu + iv
	mF = m.G9
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, iu+53039, b+80)
	a = m.M
	r = dt
	s = K
	t = 0
	goto a
dl:
	iv = 125320
	goto dm
}
func Fn972(m *base.Module, l0 int32) int32 {
	a := m.M
	var i1, d, i2, dg, i3, i4, i5, dh, di, bK, cc, dj, dk, dl, dm, dn int32
	var do, cd, i6, i7, i8, i9, ce, dp, cf, dq, ja, dr, cg, jb, ds, jc int32
	var dt, du, dv, dw, dx, dy, dz, ch, s, aY, dA, dB, ci, jd, je, aA int32
	var bL, ah, jf, jg, dC, dD, jh, dE, dF, cj, aZ, ji, jj, ck, bM, cl int32
	var cm, bN, bO, cn, co, bP, cp, jk, jl, dG, dH, bQ, jm, bR, dI, dJ int32
	var jn, dK, dL, cq, bS, dM, jo, dN, dO, cr, cs, dP, dQ, dR, dS, dT int32
	var ct, cu, jp, jq, jr, dU, Q, js, dV, jt, dW, ai, ju, dX, jv, dY int32
	var jw, dZ, jx, d0, jy, d1, jz, d2, jA, jB, d3, a0, d4, d5, d6, d7 int32
	var jC, jD, d8, jE, jF, cv, jG, d9, jH, jI, jJ, cw, jK, jL, jM, jN int32
	var cx, jO, jP, ea, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, cy int32
	var j1, a1, j2, z, cz, eb, ec, aB, ed, aC, ee, j3, j4, j5, ef, eg int32
	var aD, eh, j6, j7, j8, ei, ej, aE, ek, j9, ka, kb, el, em, en, eo int32
	var ep, kc, kd, aj, eq, ke, er, aF, es, kf, kg, kh, et, eu, ev, ew int32
	var cA, ki, kj, kk, R, ex, ey, bT, ez, aG, eA, kl, km, kn, eB, eC int32
	var aH, eD, ko, kp, kq, eE, eF, eG, eH, bU, kr, ks, kt, j, bV, eI int32
	var eJ, eK, Z, eL, aI, eM, ku, kv, kw, eN, eO, aJ, eP, kx, ky, kz int32
	var eQ, eR, aK, eS, kA, kB, kC, eT, eU, aL, eV, kD, kE, kF, eW, eX int32
	var eY, eZ, e0, kG, kH, ak, e1, kI, e2, aM, e3, kJ, kK, kL, e4, e5 int32
	var e6, e7, e8, kM, kN, al, e9, kO, fa, aN, fb, kP, kQ, kR, fc, fd int32
	var fe, ff, fg, kS, kT, am, fh, kU, fi, aO, fj, kV, kW, kX, fk, fl int32
	var fm, fn, kY, kZ, aP, k0, k1, a2, aQ, fo, fp, fq, fr, fs, ft, k2 int32
	var k3, k4, fu, fv, cB, k5, k6, k7, k8, l, fw, aR, fx, k9, la, lb int32
	var fy, fz, lc, ld, le, cC, fA, lf, lg, lh, a3, li, lj, lk, ll, A int32
	var lm, bW, ln, lo, fB, lp, lq, fC, lr, ls, a4, fD, fE, lt, lu, lv int32
	var fF, fG, n, fH, bX, fI, lw, lx, ly, fJ, fK, lz, lA, lB, cD, fL int32
	var lC, lD, lE, a5, lF, lG, lH, lI, B, lJ, bY, lK, lL, fM, cE, lM int32
	var lN, fN, lO, lP, a6, fO, fP, lQ, lR, lS, fQ, fR, h, fS, aS, fT int32
	var lT, lU, lV, fU, fV, lW, lX, lY, fW, fX, lZ, l1, l2, fY, fZ, l3 int32
	var l4, l5, cF, f0, l6, l7, l8, a7, l9, ma, mb, mc, aa, md, a8, f1 int32
	var f2, me, mf, mg, f3, f4, o, f5, a9, f6, mh, mi, mj, f7, f8, mk int32
	var ml, mm, f9, ga, mn, mo, mp, cG, gb, mq, mr, ms, ba, mt, mu, mv int32
	var mw, S, mx, my, cH, gc, bb, gd, ge, mz, mA, mB, gf, gg, f, gh int32
	var an, gi, mC, mD, mE, gj, gk, mF, mG, mH, gl, gm, mI, mJ, mK, gn int32
	var gp, mL, mM, mN, gq, gr, mO, mP, mQ, cI, gs, mR, mS, mT, bc, mU int32
	var mV, mW, mX, T, mY, mZ, cJ, gt, bd, cK, gu, m0, m1, m2, gv, gw int32
	var m3, m4, ab, m5, gx, m6, gy, m7, m8, ao, gz, gA, cL, gB, i, gC int32
	var gD, gE, g, bZ, gF, gG, k, cM, b0, cN, gH, m9, na, e, cO, gI int32
	var nb, nc, gJ, gK, nd, ne, gL, gM, gN, nf, ng, gO, gP, nh, ni, gQ int32
	var gR, gS, nj, nk, gT, gU, nl, nm, gV, gW, gX, nn, no, gY, gZ, np int32
	var nq, g0, g1, g2, nr, ns, g3, g4, nt, nu, g5, g6, g7, nv, nw, g8 int32
	var cP, t, g9, ha, nx, ny, nz, hb, hc, nA, nB, nC, hd, he, nD, nE int32
	var nF, cQ, hf, nG, nH, nI, be, nJ, nK, nL, nM, p, nN, cR, nO, nP int32
	var hg, nQ, nR, ac, nS, hh, nT, hi, nU, nV, cS, hj, hk, nW, nX, bf int32
	var nY, nZ, n0, hl, n1, n2, hm, hn, ho, hp, u, hq, hr, n3, n4, n5 int32
	var hs, ht, n6, n7, n8, hu, hv, n9, oa, ob, cT, hw, oc, od, oe, bg int32
	var of, og, oh, oi, q, oj, b1, ok, ol, hx, om, on, ad, oo, hy, op int32
	var hz, oq, or, cU, hA, hB, os, ot, bh, ou, ov, ow, hC, ox, oy, hD int32
	var hE, hF, hG, ae, hH, hI, oz, oA, oB, bi, oC, oD, oE, oF, ap, oG int32
	var bj, hJ, oH, oI, aq, hK, hL, oJ, oK, oL, hM, oM, oN, hN, hO, hP int32
	var hQ, oO, oP, ar, oQ, hR, hS, oR, oS, oT, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, O, h1, cV, h2, oU, oV, oW, cW, h3, oX, oY, oZ, bk, o0 int32
	var o1, o2, o3, af, o4, bl, h4, h5, o5, o6, o7, h6, h7, P, h8, cX int32
	var h9, o8, o9, pa, cY, ia, pb, pc, pd, bm, pe, pf, pg, ph, ag, pi int32
	var bn, ib, ic, pj, pk, pl, id, ie, aT, ig, ih, pm, pn, po, ii, ij int32
	var bo, bp, bq, ik, br, cZ, c0, c1, il, bs, U, V, im, in, io, ip int32
	var bt, bu, bv, iq, K, L, N, W, X, Y, bw, bx, by, ir, is, it int32
	var iu, iv, b2, b3, b4, b5, c2, as, at, au, av, aU, aV, aW, aX, iw int32
	var ix, iy, iz, iA, c3, C, D, v, w, x, iB, iC, iD, iE, c4, c5 int32
	var c6, c7, c8, c9, da, db, E, r, F, y, G, H, I, J, iF, iG int32
	var iH, iI, bz, bA, bB, bC, bD, bE, iJ, iK, bF, bG, bH, bI, bJ, b6 int32
	var b7, b8, b9, ca, iL, iM, aw, ax, ay, az, iN, iO, iP, iQ, iR, iS int32
	var iT, pp, pq, pr, dc, dd, iU, iV, b, c, ps, iW, pt, pu, de, iX int32
	var cb, pv, iY, iZ, pw, px, py, pz, pA, pB, i0, df int32
	var pC, pD int64
	_, _, _, _, _, _, _, _, _, _, _, _ = ja, lm, lJ, md, mx, mY, nN, oj, oG, oQ, o4, pi
	i1 = m.G0
	d = i1 - 256
	m.G0 = d
	i2 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[30])))
	if dg == 0 {
		goto aN
	}
	if dg != l0 {
		goto aO
	}
	df = 0
I:
	m.G0 = d + 256
	return df
aN:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dh {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dh + 1
aP:
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[30]))) = l0
	bK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[31]))) = bK
	cc = 0
	if bK != 0 {
		goto aQ
	}
	b = cc
	c = 1
a:
	ps = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[30])))
	if iW == 0 {
		goto aR
	}
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[31])))
	if b^1|base.B2i32(pu == 0) != 0 {
		cb = iW
		goto aS
	}
	de = m.G1
	Fn996(m, de+48783, c, de+4083)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[30])))
	if iX == 0 {
		goto h
	}
	cb = iX
aS:
	pv = m.G1
	*(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[30]))) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iY {
		goto h
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iZ
	if iZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
h:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[30])))
	if pB != 0 {
		goto aT
	}
	i0 = -1
aU:
	df = i0
	goto I
aO:
	i3 = m.G1
	i4 = m.G6
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+122570)
	a = m.M
	df = -1
	goto I
aQ:
	dj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < dj {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = dj + 1
aV:
	dk = m.G1
	dl = m.Env.PyImport_AddModuleRef(m, dk+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[32]))) = dl
	if dl == 0 {
		b = cc
		c = 1
		goto a
	}
	dm = m.G1
	dn = m.Env.PyImport_AddModuleRef(m, dm+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[33]))) = dn
	if dn == 0 {
		b = cc
		c = 1
		goto a
	}
	do = 0
	cd = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[30])))
	i7 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[32])))
	i8 = m.Env.PyObject_SetAttrString(m, i6, cd+95811, i7)
	a = m.M
	if !(do <= i8) {
		b = do
		c = 1
		goto a
	}
	i9 = m.G7
	ce = *(*int32)(unsafe.Add(a, uint32(i9)))
	if ce&-65536 == 51314688 {
		goto aW
	}
	dp = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ce) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ce)>>(uint(dp)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cf + 48788
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cf + 54375
	dq = d + 48
	ja = m.Env.PyOS_snprintf(m, dq, int32(200), cf+72655, d+dp)
	a = m.M
	dr = 1
	cg = 0
	jb = m.Env.PyErr_WarnEx(m, cg, dq, dr)
	a = m.M
	if jb < cg {
		b = cg
		c = dr
		goto a
	}
aW:
	ds = 0
	jc = m.G1
	dt = m.Env.PyTuple_New(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[34]))) = dt
	if dt == 0 {
		b = ds
		c = 1
		goto a
	}
	du = 0
	dv = m.G1
	dw = m.Env.PyBytes_FromStringAndSize(m, dv+125320, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[35]))) = dw
	if dw == 0 {
		b = du
		c = 1
		goto a
	}
	dx = 0
	dy = m.G1
	dz = m.Env.PyUnicode_FromStringAndSize(m, dy+125320, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[36]))) = dz
	if dz == 0 {
		b = dx
		c = 1
		goto a
	}
	ch = 0
	s = m.Env.PyBytes_FromStringAndSize(m, ch, int32(2678))
	a = m.M
	if s == ch {
		b = ch
		c = 1
		goto a
	}
	aY = s + 16
	dA = 0
	dB = dA
	ci = dA
aX:
	jd = m.G1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd+177232+ci))))
	aA = dB
	bL = je | 65280
	ah = ci + 1
aY:
	if bL&1 == 0 {
		goto aZ
	}
	jf = m.G1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf+177232+ah))))
	*(*uint8)(unsafe.Add(a, uint32(aY+aA))) = uint8(jg)
	dC = 1
	bN = aA + dC
	bO = ah + dC
a0:
	if 2678 <= uint32(bN) {
		goto a1
	}
	if bL&512 == 0 {
		dB = bN
		ci = bO
		goto aX
	}
	aA = bN
	bL = int32(uint32(bL) >> 1)
	ah = bO
	goto aY
a1:
	if bO != 1845 {
		goto a2
	}
	cn = 0
	co = cn
	bP = cn
	cp = cn
a3:
	jk = m.G1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk+176576+bP))))
	dG = jl & 127
	dH = 0
	bQ = m.Env.PyUnicode_DecodeUTF8(m, aY+co, dG, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bQ
	if bQ == dH {
		bR = bQ
		goto J
	}
	if uint32(cp) < 31 {
		bR = bQ
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bR = jm
J:
	if bR != 0 {
		goto a4
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto K
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	b = 0
	c = 1
	goto a
aZ:
	dD = ah + 2
	jh = m.G1
	dE = jh + 177232 + ah
	dF = int32(*(*int8)(unsafe.Add(a, uint32(dE))))
	cj = dF & 255
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(dE+1))))
	if dF <= -1 {
		goto a5
	}
	ck = dD
	bM = aZ
	cl = cj
L:
	cm = bM + 3
	if cm == 0 {
		goto a6
	}
	base.MemoryCopy(m, aY+aA, aY+(aA-(cl+bM))+-3, cm)
a6:
	bN = cm + aA
	bO = ck
	goto a0
a5:
	if !(base.I32_extend8_s(aZ) < 0) {
		ck = dD
		bM = aZ & 31
		cl = aZ<<2&384 + cj
		goto L
	}
	ji = m.G1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+177232+ah+2))))
	ck = ah + 3
	bM = jj
	cl = aZ<<7&16256 + cj
	goto L
a2:
	pp = m.G1
	pq = m.G6
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	m.Env.PyErr_SetString(m, pr, pp+71636)
	a = m.M
	dc = 1
	dd = 0
	iU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iU {
		b = dd
		c = dc
		goto a
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iV
	if iV != 0 {
		b = dd
		c = dc
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = dd
	c = dc
	goto a
a7:
	cq = dK
	bS = -40
a8:
	dM = m.G1
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(dM+177184+bS+40))))
	dN = jo & 511
	dO = m.Env.PyBytes_FromStringAndSize(m, aY+cq, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM+959316+bS+840))) = dO
	if dO != 0 {
		goto a9
	}
	cr = 1
	cs = 0
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		b = cs
		c = cr
		goto a
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		b = cs
		c = cr
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	b = cs
	c = cr
	goto a
a4:
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(jn+959316+bP+196))) = bR
	dK = co + dG
	dL = cp + 1
	if dL != 151 {
		co = dK
		bP = bP + 4
		cp = dL
		goto a3
	}
	goto a7
ba:
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	ct = 196
bb:
	cu = 1
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp+959316+ct)))
	jr = m.Env.PyObject_Hash(m, jq)
	a = m.M
	if jr == -1 {
		goto bc
	}
	dU = ct + 4
	if dU == 840 {
		goto bd
	}
	ct = dU
	goto bb
a9:
	dR = bS + 4
	if dR != 0 {
		cq = cq + dN
		bS = dR
		goto a8
	}
	goto ba
bd:
	Q = 0
	js = m.G1
	dV = m.Env.PyLong_FromLong(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[37]))) = dV
	if dV == Q {
		b = Q
		c = cu
		goto a
	}
	jt = m.G1
	dW = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[38]))) = dW
	if dW == 0 {
		b = Q
		c = cu
		goto a
	}
	ai = 1
	ju = m.G1
	dX = m.Env.PyLong_FromLong(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[39]))) = dX
	if dX == 0 {
		b = Q
		c = ai
		goto a
	}
	jv = m.G1
	dY = m.Env.PyLong_FromLong(m, int32(64))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[40]))) = dY
	if dY == 0 {
		b = Q
		c = ai
		goto a
	}
	jw = m.G1
	dZ = m.Env.PyLong_FromLong(m, int32(180))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[41]))) = dZ
	if dZ == 0 {
		b = Q
		c = ai
		goto a
	}
	jx = m.G1
	d0 = m.Env.PyLong_FromLong(m, int32(4096))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[42]))) = d0
	if d0 == 0 {
		b = Q
		c = ai
		goto a
	}
	jy = m.G1
	d1 = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[43]))) = d1
	if d1 == 0 {
		b = Q
		c = ai
		goto a
	}
	jz = m.G1
	d2 = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[44]))) = d2
	if d2 == 0 {
		b = Q
		c = ai
		goto a
	}
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA != 0 {
		goto b
	}
	jB = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = jB
	d3 = 1
	a0 = m.Env.PyTuple_Pack(m, d3, d)
	a = m.M
	if a0 == 0 {
		goto be
	}
	d4 = m.G1
	d5 = Fn973(m, 0, d4+782000, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[45]))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d6 {
		d8 = d5
		goto bf
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d7
	if d7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bg:
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[45])))
	d8 = jD
bf:
	if d8 != 0 {
		goto N
	}
be:
	jE = m.Env.PyErr_Occurred(m)
	a = m.M
	if jE == 0 {
		goto N
	}
	b = d3
	c = 1
	goto a
bc:
	b = 0
	c = cu
	goto a
b:
	iT = 1
	b = iT
	c = iT
	goto a
N:
	jF = m.Env.PyErr_Occurred(m)
	a = m.M
	if jF != 0 {
		goto b
	}
	cv = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[45])))
	d9 = Fn973(m, jG, cv+782088, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[46]))) = d9
	if d9 != 0 {
		goto bh
	}
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH != 0 {
		goto b
	}
bh:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[47])))
	if jJ == 0 {
		goto bi
	}
	cw = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[30])))
	jL = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[48])))
	jM = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[49])))
	jN = m.Env.PyObject_SetAttr(m, jK, jL, jM)
	a = m.M
	if jN < 0 {
		goto b
	}
bi:
	cx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cx == 0 {
		goto b
	}
	jO = m.G1
	jP = m.Env.PyDict_GetItemString(m, cx, jO+48788)
	a = m.M
	if jP != 0 {
		goto bj
	}
	ea = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[30])))
	jR = m.Env.PyDict_SetItemString(m, cx, ea+48788, jQ)
	a = m.M
	if jR < 0 {
		goto b
	}
bj:
	jS = Fn974(m)
	a = m.M
	if jS < 0 {
		goto b
	}
	jT = Fn975(m)
	a = m.M
	if jT < 0 {
		goto b
	}
	jU = Fn976(m)
	a = m.M
	if jU < 0 {
		goto b
	}
	jV = Fn977(m)
	a = m.M
	if jV < 0 {
		goto b
	}
	jW = Fn978(m)
	a = m.M
	if jW < 0 {
		goto b
	}
	jX = Fn979(m)
	a = m.M
	if jX < 0 {
		goto b
	}
	jY = Fn980(m)
	a = m.M
	if jY < 0 {
		goto b
	}
	jZ = Fn981(m)
	a = m.M
	if jZ < 0 {
		goto b
	}
	j0 = Fn982(m)
	a = m.M
	if j0 < 0 {
		goto b
	}
	cy = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j1
	pC = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = pC
	a1 = 1
	j2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[52])))
	z = Fn983(m, j2, d+48, 3)
	a = m.M
	if z == 0 {
		b = a1
		c = 4
		goto a
	}
	cz = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[53])))
	ec = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[51])))
	aB = 4
	ed = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[50])))
	aC = Fn984(m, z, ed)
	a = m.M
	if aC == 0 {
		C = aB
		D = z
		goto d
	}
	ee = 0
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[31])))
	j5 = m.Env.PyDict_SetItem(m, j4, ed, aC)
	a = m.M
	if j5 < ee {
		aU = aB
		aV = aC
		aW = z
		aX = ee
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto O
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
O:
	aD = Fn984(m, z, ec)
	a = m.M
	if aD == 0 {
		C = aB
		D = z
		goto d
	}
	eh = 0
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[31])))
	j8 = m.Env.PyDict_SetItem(m, j7, ec, aD)
	a = m.M
	if j8 < eh {
		aU = aB
		aV = aD
		aW = z
		aX = eh
		goto k
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ei {
		goto P
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ej
	if ej != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	aE = Fn984(m, z, eb)
	a = m.M
	if aE == 0 {
		C = aB
		D = z
		goto d
	}
	ek = 0
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[31])))
	kb = m.Env.PyDict_SetItem(m, ka, eb, aE)
	a = m.M
	if kb < ek {
		as = aB
		at = aE
		au = z
		av = ek
		goto j
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		goto Q
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = em
	if em != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
Q:
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto R
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eo
	if eo != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
R:
	ep = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[55])))
	aj = Fn983(m, kd, d+48, 1)
	a = m.M
	if aj != 0 {
		goto bk
	}
	b = 1
	c = 5
	goto a
p:
	if ax == 0 {
		goto t
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iN {
		goto t
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iO
	if iO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	iP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iP {
		goto u
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iQ
	if iQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	if ay == 0 {
		b = a1
		c = aw
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iR {
		b = a1
		c = aw
		goto a
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iS
	if iS != 0 {
		b = a1
		c = aw
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	b = a1
	c = aw
	goto a
S:
	iL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iL {
		aw = b6
		ax = b8
		ay = b9
		az = ca
		goto p
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iM
	if iM != 0 {
		aw = b6
		ax = b8
		ay = b9
		az = ca
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	aw = b6
	ax = b8
	ay = b9
	az = ca
	goto p
q:
	if bG == 0 {
		aw = bF
		ax = bH
		ay = bI
		az = bJ
		goto p
	}
	b6 = bF
	b7 = bG
	b8 = bH
	b9 = bI
	ca = bJ
	goto S
v:
	iJ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iJ {
		bF = bz
		bG = bA
		bH = bB
		bI = bC
		bJ = bD
		goto q
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iK
	if iK != 0 {
		bF = bz
		bG = bA
		bH = bB
		bI = bC
		bJ = bD
		goto q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	bF = bz
	bG = bA
	bH = bB
	bI = bC
	bJ = bD
	goto q
e:
	iF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iF {
		goto T
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iG
	if iG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	if r == 0 {
		goto w
	}
	iH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iH {
		goto w
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iI
	if iI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if J == 0 {
		bF = E
		bG = F
		bH = G
		bI = H
		bJ = I
		goto q
	}
	bz = E
	bA = F
	bB = G
	bC = H
	bD = I
	bE = J
	goto v
x:
	E = c5
	r = 0
	F = c6
	y = c7
	G = c8
	H = c9
	I = da
	J = db
	goto e
U:
	c4 = 0
	c5 = iB
	c6 = c4
	c7 = iC
	c8 = c4
	c9 = iD
	da = iE
	db = c4
	goto x
c:
	iB = v
	iC = w
	iD = x
	iE = 0
	goto U
d:
	v = C
	w = D
	x = 0
	goto c
V:
	c3 = 0
	E = iw
	r = ix
	F = c3
	y = iy
	G = c3
	H = iz
	I = iA
	J = c3
	goto e
k:
	iw = aU
	ix = aV
	iy = aW
	iz = aX
	iA = 0
	goto V
j:
	iw = as
	ix = at
	iy = au
	iz = 0
	iA = av
	goto V
bk:
	eq = 5
	ke = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[54])))
	aF = Fn984(m, aj, er)
	a = m.M
	if aF == 0 {
		C = eq
		D = aj
		goto d
	}
	es = 0
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[31])))
	kh = m.Env.PyDict_SetItem(m, kg, er, aF)
	a = m.M
	if kh < es {
		as = eq
		at = aF
		au = aj
		av = es
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < et {
		goto W
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eu
	if eu != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	ev = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ev {
		goto X
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ew
	if ew != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
X:
	cA = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[58])))
	R = Fn983(m, kk, d+48, 2)
	a = m.M
	if R == 0 {
		b = 1
		c = 6
		goto a
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[57])))
	bT = 6
	ez = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[56])))
	aG = Fn984(m, R, ez)
	a = m.M
	if aG == 0 {
		C = bT
		D = R
		goto d
	}
	eA = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[31])))
	kn = m.Env.PyDict_SetItem(m, km, ez, aG)
	a = m.M
	if kn < eA {
		aU = bT
		aV = aG
		aW = R
		aX = eA
		goto k
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eB {
		goto Y
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eC
	if eC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Y:
	aH = Fn984(m, R, ey)
	a = m.M
	if aH == 0 {
		C = bT
		D = R
		goto d
	}
	eD = 0
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[31])))
	kq = m.Env.PyDict_SetItem(m, kp, ey, aH)
	a = m.M
	if kq < eD {
		as = bT
		at = aH
		au = R
		av = eD
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eE {
		goto Z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eF
	if eF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Z:
	eG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	bU = m.G1
	pD = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = pD
	kr = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[62])))
	j = Fn983(m, kt, d+48, 4)
	a = m.M
	if j == 0 {
		b = 1
		c = 8
		goto a
	}
	bV = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[61])))
	eJ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[60])))
	eK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[63])))
	Z = 8
	eL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[59])))
	aI = Fn984(m, j, eL)
	a = m.M
	if aI == 0 {
		C = Z
		D = j
		goto d
	}
	eM = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[31])))
	kw = m.Env.PyDict_SetItem(m, kv, eL, aI)
	a = m.M
	if kw < eM {
		aU = Z
		aV = aI
		aW = j
		aX = eM
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eN {
		goto ab
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eO
	if eO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ab:
	aJ = Fn984(m, j, eK)
	a = m.M
	if aJ == 0 {
		C = Z
		D = j
		goto d
	}
	eP = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[31])))
	kz = m.Env.PyDict_SetItem(m, ky, eK, aJ)
	a = m.M
	if kz < eP {
		aU = Z
		aV = aJ
		aW = j
		aX = eP
		goto k
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eQ {
		goto ac
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eR
	if eR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ac:
	aK = Fn984(m, j, eJ)
	a = m.M
	if aK == 0 {
		C = Z
		D = j
		goto d
	}
	eS = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[31])))
	kC = m.Env.PyDict_SetItem(m, kB, eJ, aK)
	a = m.M
	if kC < eS {
		aU = Z
		aV = aK
		aW = j
		aX = eS
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ad:
	aL = Fn984(m, j, eI)
	a = m.M
	if aL == 0 {
		C = Z
		D = j
		goto d
	}
	eV = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[31])))
	kF = m.Env.PyDict_SetItem(m, kE, eI, aL)
	a = m.M
	if kF < eV {
		as = Z
		at = aL
		au = j
		av = eV
		goto j
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eW {
		goto ae
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eX
	if eX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ae:
	eY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eY {
		goto af
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eZ
	if eZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	e0 = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[65])))
	ak = Fn983(m, kH, d+48, 1)
	a = m.M
	if ak == 0 {
		b = 1
		c = 14
		goto a
	}
	e1 = 14
	kI = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[64])))
	aM = Fn984(m, ak, e2)
	a = m.M
	if aM == 0 {
		C = e1
		D = ak
		goto d
	}
	e3 = 0
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[31])))
	kL = m.Env.PyDict_SetItem(m, kK, e2, aM)
	a = m.M
	if kL < e3 {
		as = e1
		at = aM
		au = ak
		av = e3
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e4 {
		goto ag
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e5
	if e5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	e6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e6 {
		goto ah
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e7
	if e7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	e8 = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kM
	kN = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[67])))
	al = Fn983(m, kN, d+48, 1)
	a = m.M
	if al == 0 {
		b = 1
		c = 15
		goto a
	}
	e9 = 15
	kO = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[66])))
	aN = Fn984(m, al, fa)
	a = m.M
	if aN == 0 {
		C = e9
		D = al
		goto d
	}
	fb = 0
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[31])))
	kR = m.Env.PyDict_SetItem(m, kQ, fa, aN)
	a = m.M
	if kR < fb {
		as = e9
		at = aN
		au = al
		av = fb
		goto j
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fc {
		goto ai
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fd
	if fd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ai:
	fe = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fe {
		goto aj
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ff
	if ff != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aj:
	fg = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[69])))
	am = Fn983(m, kT, d+48, 1)
	a = m.M
	if am == 0 {
		b = 1
		c = 16
		goto a
	}
	fh = 16
	kU = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[68])))
	aO = Fn984(m, am, fi)
	a = m.M
	if aO == 0 {
		C = fh
		D = am
		goto d
	}
	fj = 0
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[31])))
	kX = m.Env.PyDict_SetItem(m, kW, fi, aO)
	a = m.M
	if kX < fj {
		as = fh
		at = aO
		au = am
		av = fj
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fk {
		goto ak
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fl
	if fl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	fm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fm {
		goto al
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fn
	if fn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[54])))
	aP = Fn985(m, kZ)
	a = m.M
	if aP == 0 {
		goto am
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[48])))
	a2 = Fn985(m, k1)
	a = m.M
	if a2 != 0 {
		goto bl
	}
	bw = 18
	bx = 0
	by = aP
r:
	ir = bw
	is = bx
	it = 0
	iu = by
bm:
	iv = 0
	bz = ir
	bA = iv
	bB = iv
	bC = is
	bD = it
	bE = iu
	goto v
am:
	b = 1
	c = 18
	goto a
s:
	c2 = 0
	c5 = b2
	c6 = c2
	c7 = b3
	c8 = c2
	c9 = b4
	da = c2
	db = b5
	goto x
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a2
	aQ = Fn986(m, aP, d+52, -2147483647)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fo {
		goto an
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fp
	if fp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
an:
	fq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fq {
		goto ao
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fr
	if fr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	if aQ == 0 {
		goto am
	}
	fs = 0
	ft = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[31])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[70])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aQ)
	a = m.M
	if !(fs <= k4) {
		v = 18
		w = aQ
		x = fs
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fu {
		goto ap
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fv
	if fv != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ap:
	cB = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[31])))
	k6 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[71])))
	k7 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[40])))
	k8 = m.Env.PyDict_SetItem(m, k5, k6, k7)
	a = m.M
	if !(0 <= k8) {
		b = 1
		c = 19
		goto a
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 22
		goto a
	}
	fw = 0
	aR = 22
	fx = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[72])))
	la = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[73])))
	lb = m.Env.PyDict_SetItem(m, l, k9, la)
	a = m.M
	if lb < fw {
		v = aR
		w = l
		x = fw
		goto c
	}
	fy = 0
	fz = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[74])))
	ld = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[75])))
	le = m.Env.PyDict_SetItem(m, l, lc, ld)
	a = m.M
	if le < fy {
		v = aR
		w = l
		x = fy
		goto c
	}
	cC = 0
	fA = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[76])))
	lg = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[73])))
	lh = m.Env.PyDict_SetItem(m, l, lf, lg)
	a = m.M
	if lh < cC {
		v = aR
		w = l
		x = cC
		goto c
	}
	a3 = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[77])))
	lj = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[78])))
	lk = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[31])))
	ll = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[79])))
	A = Fn987(m, a3+781840, li, lj, lk, ll)
	a = m.M
	if A == 0 {
		v = aR
		w = l
		x = cC
		goto c
	}
	lm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	bW = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[80])))
	fB = m.Env.PyObject_CallObject(m, lo, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = fB
	if fB == bW {
		b2 = aR
		b3 = l
		b4 = bW
		b5 = A
		goto s
	}
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[71])))
	fC = Fn985(m, lq)
	a = m.M
	if fC == 0 {
		b2 = aR
		b3 = l
		b4 = bW
		b5 = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A)+76)) = l
	lr = *(*int32)(unsafe.Add(a, uint32(A)+56))
	*(*int32)(unsafe.Add(a, uint32(lr)+8)) = fC
	ls = m.G2
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = ls + 394
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4 + 1
	if a4 == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	fD = 0
	fE = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[31])))
	lu = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[77])))
	lv = m.Env.PyDict_SetItem(m, lt, lu, A)
	a = m.M
	if !(fD <= lv) {
		bw = 22
		bx = fD
		by = A
		goto r
	}
	fF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fF {
		goto aq
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fG
	if fG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aq:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 1
		c = 29
		goto a
	}
	fH = 0
	bX = 29
	fI = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[81])))
	lx = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[73])))
	ly = m.Env.PyDict_SetItem(m, n, lw, lx)
	a = m.M
	if ly < fH {
		W = bX
		X = fH
		Y = n
		goto g
	}
	fJ = 0
	fK = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[74])))
	lA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[75])))
	lB = m.Env.PyDict_SetItem(m, n, lz, lA)
	a = m.M
	if lB < fJ {
		W = bX
		X = fJ
		Y = n
		goto g
	}
	cD = 0
	fL = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[76])))
	lD = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[73])))
	lE = m.Env.PyDict_SetItem(m, n, lC, lD)
	a = m.M
	if lE < cD {
		W = bX
		X = cD
		Y = n
		goto g
	}
	a5 = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[82])))
	lG = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[78])))
	lH = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[31])))
	lI = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[83])))
	B = Fn987(m, a5+781856, lF, lG, lH, lI)
	a = m.M
	if B == 0 {
		W = bX
		X = cD
		Y = n
		goto g
	}
	lJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	bY = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[80])))
	fM = m.Env.PyObject_CallObject(m, lL, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = fM
	cE = 29
	if fM == bY {
		b2 = cE
		b3 = B
		b4 = bY
		b5 = n
		goto s
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[71])))
	fN = Fn985(m, lN)
	a = m.M
	if fN == 0 {
		b2 = cE
		b3 = B
		b4 = bY
		b5 = n
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = n
	lO = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(lO)+8)) = fN
	lP = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = lP + 395
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6 + 1
	if a6 == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	fO = 0
	fP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[31])))
	lR = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[82])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, B)
	a = m.M
	if lS < fO {
		K = cE
		L = B
		N = fO
		goto f
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fQ {
		goto ar
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fR
	if fR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto bn
	}
	b = 1
	c = 37
	goto a
g:
	ir = W
	is = 0
	it = X
	iu = Y
	goto bm
f:
	iB = K
	iC = L
	iD = 0
	iE = N
	goto U
bn:
	fS = 0
	aS = 37
	fT = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[84])))
	lU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[85])))
	lV = m.Env.PyDict_SetItem(m, h, lT, lU)
	a = m.M
	if lV < fS {
		v = aS
		w = h
		x = fS
		goto c
	}
	fU = 0
	fV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[86])))
	lX = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[73])))
	lY = m.Env.PyDict_SetItem(m, h, lW, lX)
	a = m.M
	if lY < fU {
		v = aS
		w = h
		x = fU
		goto c
	}
	fW = 0
	fX = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[87])))
	l1 = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[73])))
	l2 = m.Env.PyDict_SetItem(m, h, lZ, l1)
	a = m.M
	if l2 < fW {
		v = aS
		w = h
		x = fW
		goto c
	}
	fY = 0
	fZ = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[88])))
	l4 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[89])))
	l5 = m.Env.PyDict_SetItem(m, h, l3, l4)
	a = m.M
	if l5 < fY {
		v = aS
		w = h
		x = fY
		goto c
	}
	cF = 0
	f0 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[76])))
	l7 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[90])))
	l8 = m.Env.PyDict_SetItem(m, h, l6, l7)
	a = m.M
	if l8 < cF {
		v = aS
		w = h
		x = cF
		goto c
	}
	a7 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[91])))
	ma = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[78])))
	mb = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[31])))
	mc = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[92])))
	aa = Fn987(m, a7+781872, l9, ma, mb, mc)
	a = m.M
	if aa == 0 {
		v = aS
		w = h
		x = cF
		goto c
	}
	md = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = h
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
	if a8 == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	f1 = 0
	f2 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[31])))
	mf = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[91])))
	mg = m.Env.PyDict_SetItem(m, me, mf, aa)
	a = m.M
	if !(f1 <= mg) {
		bw = 37
		bx = f1
		by = aa
		goto r
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f3 {
		goto as
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f4
	if f4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 1
		c = 51
		goto a
	}
	f5 = 0
	a9 = 51
	f6 = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[93])))
	mi = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[94])))
	mj = m.Env.PyDict_SetItem(m, o, mh, mi)
	a = m.M
	if mj < f5 {
		W = a9
		X = f5
		Y = o
		goto g
	}
	f7 = 0
	f8 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[95])))
	ml = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[75])))
	mm = m.Env.PyDict_SetItem(m, o, mk, ml)
	a = m.M
	if mm < f7 {
		W = a9
		X = f7
		Y = o
		goto g
	}
	f9 = 0
	ga = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[84])))
	mo = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[85])))
	mp = m.Env.PyDict_SetItem(m, o, mn, mo)
	a = m.M
	if mp < f9 {
		W = a9
		X = f9
		Y = o
		goto g
	}
	cG = 0
	gb = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[76])))
	mr = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[96])))
	ms = m.Env.PyDict_SetItem(m, o, mq, mr)
	a = m.M
	if ms < cG {
		W = a9
		X = cG
		Y = o
		goto g
	}
	ba = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[97])))
	mu = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[78])))
	mv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[31])))
	mw = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[98])))
	S = Fn987(m, ba+781888, mt, mu, mv, mw)
	a = m.M
	if S == 0 {
		W = a9
		X = cG
		Y = o
		goto g
	}
	mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	my = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cH
	gc = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gc {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = gc + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = o
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb + 1
	if bb == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	gd = 0
	ge = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[31])))
	mA = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[97])))
	mB = m.Env.PyDict_SetItem(m, mz, mA, S)
	a = m.M
	if !(gd <= mB) {
		v = 51
		w = S
		x = gd
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gf {
		goto at
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gg
	if gg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		b = 1
		c = 79
		goto a
	}
	gh = 0
	an = 79
	gi = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[93])))
	mD = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[94])))
	mE = m.Env.PyDict_SetItem(m, f, mC, mD)
	a = m.M
	if mE < gh {
		K = an
		L = f
		N = gh
		goto f
	}
	gj = 0
	gk = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[100])))
	mG = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[75])))
	mH = m.Env.PyDict_SetItem(m, f, mF, mG)
	a = m.M
	if mH < gj {
		K = an
		L = f
		N = gj
		goto f
	}
	gl = 0
	gm = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[95])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[75])))
	mK = m.Env.PyDict_SetItem(m, f, mI, mJ)
	a = m.M
	if mK < gl {
		K = an
		L = f
		N = gl
		goto f
	}
	gn = 0
	gp = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[101])))
	mM = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[75])))
	mN = m.Env.PyDict_SetItem(m, f, mL, mM)
	a = m.M
	if mN < gn {
		K = an
		L = f
		N = gn
		goto f
	}
	gq = 0
	gr = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[84])))
	mP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[85])))
	mQ = m.Env.PyDict_SetItem(m, f, mO, mP)
	a = m.M
	if mQ < gq {
		K = an
		L = f
		N = gq
		goto f
	}
	cI = 0
	gs = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[76])))
	mS = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[96])))
	mT = m.Env.PyDict_SetItem(m, f, mR, mS)
	a = m.M
	if mT < cI {
		K = an
		L = f
		N = cI
		goto f
	}
	bc = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[102])))
	mV = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[78])))
	mW = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[31])))
	mX = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[103])))
	T = Fn987(m, bc+781904, mU, mV, mW, mX)
	a = m.M
	if T == 0 {
		K = an
		L = f
		N = cI
		goto f
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	mZ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cJ
	gt = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gt {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gt + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
	if bd == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cK = 0
	gu = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[31])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[102])))
	m2 = m.Env.PyDict_SetItem(m, m0, m1, T)
	a = m.M
	if !(cK <= m2) {
		bw = 79
		bx = cK
		by = T
		goto r
	}
	gv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gv {
		goto au
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gw
	if gw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[68])))
	ab = Fn985(m, m4)
	a = m.M
	if ab == 0 {
		b = 1
		c = 104
		goto a
	}
	m5 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[104])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if gy == 0 {
		goto bq
	}
	m7 = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, ab, gx)
	a = m.M
	ao = m7
br:
	if ao != 0 {
		goto bs
	}
	bw = 104
	bx = cK
	by = ab
	goto r
bq:
	m8 = m.Env.PyObject_GetAttr(m, ab, gx)
	a = m.M
	ao = m8
	goto br
bs:
	gz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gz {
		goto av
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gA
	if gA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ao
	cL = 0
	gB = 104
	i = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if i == cL {
		K = gB
		L = ao
		N = cL
		goto f
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gC {
		goto aw
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gD
	if gD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gE {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gE + 1
bt:
	g = Fn990(m, i)
	a = m.M
	if g == 0 {
		bZ = 0
		E = gB
		r = bZ
		F = bZ
		y = i
		G = bZ
		H = bZ
		I = cL
		J = i
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gF {
		goto ax
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gG
	if gG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	k = Fn991(m, g)
	a = m.M
	if k == 0 {
		cM = 0
		bz = 104
		bA = g
		bB = cM
		bC = cM
		bD = cM
		bE = i
		goto v
	}
	b0 = 104
	cN = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[105])))
	m9 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[78])))
	na = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[106])))
	e = Fn992(m, k, g, gH, gH, m9, na)
	a = m.M
	if e == 0 {
		cO = 0
		c5 = b0
		c6 = g
		c7 = k
		c8 = cO
		c9 = cO
		da = cO
		db = i
		goto x
	}
	if g == i {
		goto bu
	}
	gI = 0
	nb = m.G1
	nc = m.Env.PyDict_SetItemString(m, e, nb+96764, i)
	a = m.M
	if nc < gI {
		bt = b0
		bu = gI
		bv = i
		goto l
	}
bu:
	gJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gJ {
		goto ay
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gK
	if gK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	nd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ne = m.G16
	gL = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[43])))
	gN = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[107])))
	if nd != ne {
		goto bv
	}
	nf = m.Env.PyDict_SetItem(m, e, gN, gM)
	a = m.M
	gO = nf
bw:
	gP = 0
	if gP <= gO {
		goto bx
	}
	U = 107
	V = gP
i:
	im = U
	in = V
	io = 0
by:
	ip = 0
	E = im
	r = e
	F = g
	y = k
	G = ip
	H = in
	I = io
	J = ip
	goto e
l:
	iq = 0
	E = bt
	r = e
	F = g
	y = k
	G = iq
	H = iq
	I = bu
	J = bv
	goto e
bv:
	ng = m.Env.PyObject_SetItem(m, e, gN, gM)
	a = m.M
	gO = ng
	goto bw
bx:
	nh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ni = m.G16
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[42])))
	gS = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[108])))
	if nh != ni {
		goto bz
	}
	nj = m.Env.PyDict_SetItem(m, e, gS, gR)
	a = m.M
	gT = nj
bA:
	gU = 0
	if gU <= gT {
		goto bB
	}
	U = 108
	V = gU
	goto i
bz:
	nk = m.Env.PyObject_SetItem(m, e, gS, gR)
	a = m.M
	gT = nk
	goto bA
bB:
	nl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nm = m.G16
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[41])))
	gX = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[109])))
	if nl != nm {
		goto bC
	}
	nn = m.Env.PyDict_SetItem(m, e, gX, gW)
	a = m.M
	gY = nn
bD:
	gZ = 0
	if gZ <= gY {
		goto bE
	}
	U = 109
	V = gZ
	goto i
bC:
	no = m.Env.PyObject_SetItem(m, e, gX, gW)
	a = m.M
	gY = no
	goto bD
bE:
	np = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nq = m.G16
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[44])))
	g2 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[110])))
	if np != nq {
		goto bF
	}
	nr = m.Env.PyDict_SetItem(m, e, g2, g1)
	a = m.M
	g3 = nr
bG:
	g4 = 0
	if g4 <= g3 {
		goto bH
	}
	U = 113
	V = g4
	goto i
bF:
	ns = m.Env.PyObject_SetItem(m, e, g2, g1)
	a = m.M
	g3 = ns
	goto bG
bH:
	nt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nu = m.G16
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[111])))
	g7 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[112])))
	if nt != nu {
		goto bI
	}
	nv = m.Env.PyDict_SetItem(m, e, g7, g6)
	a = m.M
	g8 = nv
bJ:
	cP = 0
	if cP <= g8 {
		goto bK
	}
	U = 114
	V = cP
	goto i
bI:
	nw = m.Env.PyObject_SetItem(m, e, g7, g6)
	a = m.M
	g8 = nw
	goto bJ
bK:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		U = 116
		V = cP
		goto i
	}
	g9 = 0
	ha = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[113])))
	ny = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[114])))
	nz = m.Env.PyDict_SetItem(m, t, nx, ny)
	a = m.M
	if nz < g9 {
		bs = g9
		goto m
	}
	hb = 0
	hc = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[115])))
	nB = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[116])))
	nC = m.Env.PyDict_SetItem(m, t, nA, nB)
	a = m.M
	if nC < hb {
		bs = hb
		goto m
	}
	hd = 0
	he = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[117])))
	nE = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[118])))
	nF = m.Env.PyDict_SetItem(m, t, nD, nE)
	a = m.M
	if nF < hd {
		bs = hd
		goto m
	}
	cQ = 0
	hf = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[76])))
	nH = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[66])))
	nI = m.Env.PyDict_SetItem(m, t, nG, nH)
	a = m.M
	if nI < cQ {
		bs = cQ
		goto m
	}
	be = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[119])))
	nK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	nL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[31])))
	nM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[120])))
	p = Fn987(m, be+781920, nJ, nK, nL, nM)
	a = m.M
	if p == 0 {
		bs = cQ
		goto m
	}
	nN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	cR = 0
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[80])))
	hg = m.Env.PyObject_CallObject(m, nP, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = hg
	if hg != 0 {
		goto bL
	}
	E = 116
	r = e
	F = g
	y = k
	G = p
	H = 0
	I = cR
	J = t
	goto e
m:
	bt = 116
	bu = bs
	bv = t
	goto l
bL:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[68])))
	ac = Fn985(m, nR)
	a = m.M
	if ac == 0 {
		E = 120
		r = e
		F = g
		y = k
		G = p
		H = 0
		I = cR
		J = t
		goto e
	}
	nS = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[121])))
	nT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if hi == 0 {
		goto bM
	}
	nU = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, ac, hh)
	a = m.M
	cS = nU
bN:
	if cS != 0 {
		goto bO
	}
	E = 120
	r = e
	F = g
	y = k
	G = p
	H = 0
	I = ac
	J = t
	goto e
bM:
	nV = m.Env.PyObject_GetAttr(m, ac, hh)
	a = m.M
	cS = nV
	goto bN
bO:
	hj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hj {
		goto az
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hk
	if hk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = t
	nW = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(nW)+8)) = cS
	nX = m.G2
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = nX + 396
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bf {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf + 1
	if bf == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	nY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nZ = m.G16
	n0 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[122])))
	if nY != nZ {
		goto bP
	}
	n1 = m.Env.PyDict_SetItem(m, e, hl, p)
	a = m.M
	hm = n1
bQ:
	hn = 0
	if hn <= hm {
		goto bR
	}
	cZ = 116
	c0 = p
	c1 = hn
aA:
	il = 0
	E = cZ
	r = e
	F = g
	y = k
	G = c0
	H = il
	I = c1
	J = il
	goto e
bP:
	n2 = m.Env.PyObject_SetItem(m, e, hl, p)
	a = m.M
	hm = n2
	goto bQ
bR:
	ho = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ho {
		goto aB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hp
	if hp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		U = 186
		V = 0
		goto i
	}
	hq = 0
	hr = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[113])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[114])))
	n5 = m.Env.PyDict_SetItem(m, u, n3, n4)
	a = m.M
	if n5 < hq {
		br = hq
		goto n
	}
	hs = 0
	ht = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[115])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[116])))
	n8 = m.Env.PyDict_SetItem(m, u, n6, n7)
	a = m.M
	if n8 < hs {
		br = hs
		goto n
	}
	hu = 0
	hv = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[123])))
	oa = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[124])))
	ob = m.Env.PyDict_SetItem(m, u, n9, oa)
	a = m.M
	if ob < hu {
		br = hu
		goto n
	}
	cT = 0
	hw = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[76])))
	od = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[90])))
	oe = m.Env.PyDict_SetItem(m, u, oc, od)
	a = m.M
	if oe < cT {
		br = cT
		goto n
	}
	bg = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[125])))
	og = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[78])))
	oh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[31])))
	oi = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[126])))
	q = Fn987(m, bg+781936, of, og, oh, oi)
	a = m.M
	if q == 0 {
		br = cT
		goto n
	}
	oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	b1 = 0
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[80])))
	hx = m.Env.PyObject_CallObject(m, ol, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = hx
	if hx != 0 {
		goto bS
	}
	E = 186
	r = e
	F = g
	y = k
	G = u
	H = 0
	I = b1
	J = q
	goto e
n:
	cZ = 186
	c0 = u
	c1 = br
	goto aA
bS:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[68])))
	ad = Fn985(m, on)
	a = m.M
	if ad == 0 {
		E = 190
		r = e
		F = g
		y = k
		G = u
		H = 0
		I = b1
		J = q
		goto e
	}
	oo = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[127])))
	op = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if hz == 0 {
		goto bT
	}
	oq = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, ad, hy)
	a = m.M
	cU = oq
bU:
	if cU != 0 {
		goto bV
	}
	E = 190
	r = e
	F = g
	y = k
	G = u
	H = ad
	I = b1
	J = q
	goto e
bT:
	or = m.Env.PyObject_GetAttr(m, ad, hy)
	a = m.M
	cU = or
	goto bU
bV:
	hA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hA {
		goto aC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hB
	if hB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = u
	os = *(*int32)(unsafe.Add(a, uint32(q)+56))
	*(*int32)(unsafe.Add(a, uint32(os)+8)) = cU
	ot = m.G2
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = ot + 397
	bh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bh {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh + 1
	if bh == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	ou = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ov = m.G16
	ow = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[128])))
	if ou != ov {
		goto bW
	}
	ox = m.Env.PyDict_SetItem(m, e, hC, q)
	a = m.M
	hD = ox
bX:
	hE = 0
	if hE <= hD {
		goto bY
	}
	bt = 186
	bu = hE
	bv = q
	goto l
bW:
	oy = m.Env.PyObject_SetItem(m, e, hC, q)
	a = m.M
	hD = oy
	goto bX
bY:
	hF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hF {
		goto aD
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hG
	if hG != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aD:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		U = 213
		V = 0
		goto i
	}
	hH = 0
	hI = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[76])))
	oA = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[129])))
	oB = m.Env.PyDict_SetItem(m, ae, oz, oA)
	a = m.M
	if oB < hH {
		goto aE
	}
	bi = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[130])))
	oD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[78])))
	oE = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[31])))
	oF = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[131])))
	ap = Fn987(m, bi+781952, oC, oD, oE, oF)
	a = m.M
	if ap == 0 {
		goto aE
	}
	oG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+76)) = ae
	bj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj + 1
	if bj == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hJ
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ap
	aq = Fn986(m, oI, d+52, -2147483647)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hK {
		goto aF
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hL
	if hL != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aF:
	if aq != 0 {
		goto bZ
	}
	im = 213
	in = 0
	io = hJ
	goto by
aE:
	cZ = 213
	c0 = hH
	c1 = ae
	goto aA
bZ:
	oJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oK = m.G16
	oL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[133])))
	if oJ != oK {
		goto b0
	}
	oM = m.Env.PyDict_SetItem(m, e, hM, aq)
	a = m.M
	hN = oM
b1:
	hO = 0
	if hO <= hN {
		goto b2
	}
	bt = 213
	bu = hO
	bv = aq
	goto l
b0:
	oN = m.Env.PyObject_SetItem(m, e, hM, aq)
	a = m.M
	hN = oN
	goto b1
b2:
	hP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hP {
		goto aG
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hQ
	if hQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[105])))
	ar = Fn995(m, k, oP, g, e)
	a = m.M
	if ar == 0 {
		U = b0
		V = 0
		goto i
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	hR = 0
	hS = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[31])))
	oS = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[105])))
	oT = m.Env.PyDict_SetItem(m, oR, oS, ar)
	a = m.M
	if oT < hR {
		bt = b0
		bu = hR
		bv = ar
		goto l
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto aH
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hV {
		goto aI
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hW
	if hW != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	hX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hX {
		goto aJ
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hY
	if hY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hZ {
		goto aK
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h0
	if h0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aK:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		b = 1
		c = 219
		goto a
	}
	h1 = 0
	cV = 219
	h2 = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[134])))
	oV = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[94])))
	oW = m.Env.PyDict_SetItem(m, O, oU, oV)
	a = m.M
	if oW < h1 {
		bo = cV
		bp = O
		bq = h1
		goto o
	}
	cW = 0
	h3 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[76])))
	oY = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[96])))
	oZ = m.Env.PyDict_SetItem(m, O, oX, oY)
	a = m.M
	if oZ < cW {
		bo = cV
		bp = O
		bq = cW
		goto o
	}
	bk = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[135])))
	o1 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[78])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[31])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[136])))
	af = Fn987(m, bk+781968, o0, o1, o2, o3)
	a = m.M
	if af == 0 {
		bo = cV
		bp = O
		bq = cW
		goto o
	}
	o4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = O
	bl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bl {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bl + 1
	if bl == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
G:
	h4 = 0
	h5 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[31])))
	o6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[135])))
	o7 = m.Env.PyDict_SetItem(m, o5, o6, af)
	a = m.M
	if h4 <= o7 {
		goto b3
	}
	v = 219
	w = af
	x = h4
	goto c
o:
	ik = 0
	b6 = bo
	b7 = bp
	b8 = bq
	b9 = ik
	ca = ik
	goto S
b3:
	h6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h6 {
		goto aL
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = h7
	if h7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aL:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		b = 1
		c = 232
		goto a
	}
	h8 = 0
	cX = 232
	h9 = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[137])))
	o9 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[138])))
	pa = m.Env.PyDict_SetItem(m, P, o8, o9)
	a = m.M
	if pa < h8 {
		K = cX
		L = P
		N = h8
		goto f
	}
	cY = 0
	ia = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[76])))
	pc = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[96])))
	pd = m.Env.PyDict_SetItem(m, P, pb, pc)
	a = m.M
	if pd < cY {
		K = cX
		L = P
		N = cY
		goto f
	}
	bm = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[139])))
	pf = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[78])))
	pg = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[31])))
	ph = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[140])))
	ag = Fn987(m, bm+781984, pe, pf, pg, ph)
	a = m.M
	if ag == 0 {
		K = cX
		L = P
		N = cY
		goto f
	}
	pi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = P
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn + 1
	if bn == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	ib = 0
	ic = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[31])))
	pk = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[139])))
	pl = m.Env.PyDict_SetItem(m, pj, pk, ag)
	a = m.M
	if !(ib <= pl) {
		bo = 232
		bp = ag
		bq = ib
		goto o
	}
	id = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < id {
		goto aM
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ie
	if ie != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aM:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		goto b
	}
	ig = 0
	ih = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[31])))
	pn = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[141])))
	po = m.Env.PyDict_SetItem(m, pm, pn, aT)
	a = m.M
	if !(ig <= po) {
		bo = 1
		bp = aT
		bq = ig
		goto o
	}
	ii = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ii {
		goto h
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ij
	if ij != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto h
aR:
	pw = m.Env.PyErr_Occurred(m)
	a = m.M
	if pw != 0 {
		goto h
	}
	px = m.G1
	py = m.G3
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	m.Env.PyErr_SetString(m, pz, px+48783)
	a = m.M
	goto h
aT:
	i0 = 0
	goto aU
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l7, b, fa, l8, c6, fb, dN, fc, dO, fd, l9, ma, dP, fe, dQ, ff int32
	var c7, mb, mc, md, me, mf, fg, dR, dS, fh, mg, fi, fj, dT, a4, a5 int32
	var mh, mi, mj, mk, fk, fl, c8, c9, dU, fm, ml, fn, fo, ab, mm, mn int32
	var fp, fq, fr, fs, ft, c, fu, mo, da, mp, fv, mq, fw, mr, ms, o int32
	var fx, fy, fz, mt, mu, k, fA, dV, fB, fC, fD, mv, mw, mx, fE, fF int32
	var fG, a6, my, db, dW, fH, dc, fI, mz, dX, mA, bS, fJ, fK, mB, mC int32
	var mD, fL, z, mE, fM, mF, fN, mG, mH, A, fO, fP, mI, mJ, dY, dZ int32
	var fQ, fR, fS, fT, bT, fU, a7, fV, mK, fW, fX, fY, fZ, f0, mL, f1 int32
	var d0, mM, f2, mN, mO, p, d1, mP, mQ, mR, mS, f3, f4, dd, f5, f6 int32
	var f7, f8, f9, ga, gb, mT, d2, mU, bU, gc, gd, mV, mW, mX, ge, B int32
	var mY, gf, mZ, gg, m0, m1, v, gh, gi, m2, gj, d3, m3, gk, m4, m5 int32
	var a8, m6, m7, d4, d5, gl, gm, gn, gp, a9, gq, bV, gr, gs, gt, gu int32
	var gv, gw, gx, gy, h, m8, bW, m9, na, d6, nb, nc, nd, ne, C, nf int32
	var ng, nh, ni, nj, d7, gz, gA, gB, gC, d8, gD, nk, gE, nl, gF, nm int32
	var gG, nn, no, d, ac, np, gH, d9, nq, gI, nr, ns, ad, ea, gJ, gK int32
	var nt, nu, nv, bX, gL, gM, gN, nw, nx, ny, ba, gO, l, gP, gQ, nz int32
	var bb, gR, gS, D, E, nA, eb, gT, nB, bY, ec, gU, nC, bc, gV, gW int32
	var gX, gY, nD, nE, nF, gZ, g0, nG, nH, nI, bZ, b0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, ed, g9, ha, nJ, hb, nK, nL, ae, hc, ee, nM, hd int32
	var he, hf, i, hg, hh, hi, nN, ef, hj, nO, nP, hk, eg, hl, hm, hn int32
	var nQ, eh, nR, b1, ho, hp, nS, nT, nU, hq, F, nV, hr, nW, hs, nX int32
	var nY, G, ht, hu, nZ, n0, ei, ej, hv, hw, hx, hy, b2, bd, hz, hA int32
	var n1, n2, hB, hC, hD, hE, hF, af, hG, n3, hH, hI, hJ, n4, ek, hK int32
	var n5, n6, hL, el, hM, hN, n7, n8, R, n9, hO, oa, hP, ob, oc, H int32
	var be, hQ, hR, od, oe, em, en, hS, hT, hU, hV, eo, b3, hW, hX, of int32
	var og, hY, hZ, h0, ag, h1, oh, h2, h3, h4, oi, ep, h5, oj, ok, h6 int32
	var eq, h7, h8, ol, om, S, on, h9, oo, ia, op, oq, I, ib, ic, id int32
	var ie, ig, or, os, er, es, ih, ii, ij, ik, et, b4, il, im, ot, ou int32
	var in, io, ip, ov, ow, T, ox, iq, oy, ir, oz, oA, w, is, it, eu int32
	var b5, oB, oC, oD, oE, b6, oF, oG, ev, ew, iu, iv, iw, ix, ex, iy int32
	var b7, iz, iA, iB, iC, iD, iE, e, oH, oI, f, iF, de, iG, oJ, oK int32
	var oL, iH, iI, oM, oN, oO, iJ, iK, oP, oQ, oR, ey, b8, oS, oT, oU int32
	var oV, g, b9, oW, oX, U, iL, oY, iM, oZ, iN, o0, o1, n, iO, iP int32
	var iQ, J, df, ah, iR, iS, iT, iU, dg, iV, o2, iW, o3, o4, o5, iX int32
	var iY, iZ, o6, o7, ez, eA, i0, i1, i2, i3, i4, bf, dh, i5, o8, o9 int32
	var pa, pb, pc, ai, i6, j, i7, i8, i9, ja, jb, jc, eB, jd, je, jf int32
	var di, pd, jg, pe, jh, pf, pg, K, ph, ji, pi, jj, pj, pk, q, jk int32
	var jl, pl, pm, pn, po, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, pp, pq, pr, jy, jz, ps, pt, pu, jA, ca, pv, pw, px, py, r int32
	var jB, cb, pz, pA, V, jC, pB, jD, pC, jE, pD, pE, s, jF, jG, jH int32
	var jI, jJ, W, dj, aj, jK, pF, jL, pG, pH, pI, jM, jN, eC, jO, jP int32
	var pJ, pK, eD, eE, jQ, jR, jS, jT, bg, jU, dk, jV, pL, pM, ak, jW int32
	var jX, jY, jZ, j0, j1, j2, j3, eF, j4, j5, j6, dl, j7, j8, j9, ka int32
	var kb, kc, kd, ke, kf, kg, pN, pO, X, pP, kh, pQ, ki, pR, pS, x int32
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, pT, pU, Y, pV int32
	var pW, eG, eH, kv, kw, kx, ky, kz, cc, eI, kA, pX, pY, bh, kB, kC int32
	var pZ, p0, eJ, eK, kD, kE, kF, kG, kH, bi, dm, kI, p1, al, kJ, dn int32
	var kK, kL, kM, kN, kO, kP, eL, kQ, kR, kS, eM, kT, kU, L, kV, kW int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, cd, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, e6 int32
	var kX, kY, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, N, O, P int32
	var Q, cp, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc int32
	var ld, le, lf, lg, am, cq, bu, bv, e7, an, ao, ap, aq, ar, as, lh int32
	var li, lj, lk, Z, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, ll int32
	var lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, ly, lz, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, lA, lB, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var lC, lD, cN, cO, cP, cQ, cR, cS, cT, cU, cV, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, lE, lF, dH, cW, cX, cY, cZ, c0, c1, c2, lG, e8 int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, lH, lI, aW, aX, aY, aZ, a0, a1 int32
	var a2, lJ, lK, lL, lM, lN, lO, lP, lQ, t, u, lR, aa, y, a3, lS int32
	var lT, dI, lU, lV, dJ, lW, lX, c3, dK, p2, p3, p4, dL, lY, lZ, dM int32
	var l4, l5, l6, c4, c5 int32
	var p5, e9 int64
	_, _, _ = md, mm, p4
	l7 = m.G0
	b = l7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	fa = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l8
	p5 = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p5
	if l3 == 0 {
		goto T
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c6 < 0 {
		goto h
	}
	if c6 == 0 {
		goto T
	}
	fb = l1 + l2<<2
	switch l2 {
	case 0:
		goto bp
	case 1:
		goto U
	case 2:
		goto bq
	default:
	}
br:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	c7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c7 + 80558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c7 + 27635
	mb = m.G15
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, c7+124861, b)
	a = m.M
i:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dM == 0 {
		goto s
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < l4 {
		goto s
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = l5
	if l5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
s:
	l6 = m.G1
	Fn5700(m, l6+80507, 569, l6+3818)
	a = m.M
	c4 = 0
	c5 = b
j:
	m.G0 = c5 + 96
	return c4
h:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dL == 0 {
		goto i
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < lY {
		goto i
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = lZ
	if lZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dK + 80558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dK + 27635
	p2 = m.G15
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	p4 = m.Env.PyErr_Format(m, p3, dK+124861, b+32)
	a = m.M
	goto h
bs:
	c3 = a4 + 2
	goto e
bt:
	c3 = a4 + 3
	goto e
k:
	fl = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[144])))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[145])))
	if fm < 1 {
		goto V
	}
	ml = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	if ml != 28 {
		goto V
	}
	fn = m.G1
	fo = fm + -1
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[145]))) = fo
	ab = *(*int32)(unsafe.Add(a, uint32(fn+1000052+fo<<2)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = 0
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = e9
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = e9
	*(*int64)(unsafe.Add(a, uint32(ab))) = e9
	mm = m.Env.PyObject_Init(m, ab, c8)
	a = m.M
	m.Env.PyObject_GC_Track(m, ab)
	a = m.M
	c = ab
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	fu = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fu {
		da = c9
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fu + 1
	mo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	da = mo
bv:
	mp = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[147])))
	mq = *(*int32)(unsafe.Add(a, uint32(da)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if fw == 0 {
		goto bw
	}
	mr = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, da, fv)
	a = m.M
	o = mr
bx:
	fx = 570
	if o == 0 {
		t = fx
		u = c
		goto a
	}
	fy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fy {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fy + 1
by:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fz
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	k = m.Env.PyObject_VectorcallMethod(m, mu, b+64, int32(-2147483647), fz)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fA {
		goto t
	}
	dV = fA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dV
	if dV != 0 {
		fC = dV
		goto bz
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		goto t
	}
	fC = fB
bz:
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fD
	if fD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if k == 0 {
		t = fx
		u = c
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mw = m.G14
	if mv != mw {
		goto W
	}
	mx = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, k)
	a = m.M
	if mx == 0 {
		goto W
	}
	fE = *(*int32)(unsafe.Add(a, uint32(k)))
	if fE <= 1073741823 {
		goto bA
	}
	dc = k
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dc
	fI = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[149])))
	dX = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[150])))
	mA = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, mz, dX, mA)
	a = m.M
	if bS == 0 {
		goto bB
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fJ {
		z = bS
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fJ + 1
	z = bS
X:
	mE = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[151])))
	mF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if fN == 0 {
		goto bC
	}
	mG = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, z, fM)
	a = m.M
	A = mG
bD:
	if A != 0 {
		goto bE
	}
	li = 572
	lj = z
	lk = 0
bF:
	Z = 0
	at = li
	au = lj
	av = Z
	aw = Z
	ax = Z
	ay = Z
	az = lk
	aA = Z
	aB = Z
	aC = Z
	aD = Z
l:
	ll = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ll {
		aE = at
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		goto f
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lm
	if lm != 0 {
		aE = at
		aF = av
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		aK = aA
		aL = aB
		aM = aC
		aN = aD
		goto f
	}
	ln = at
	lo = au
	lp = aw
	lq = az
	lr = aA
	ls = aD
	lt = ax
	lu = ay
	lv = aC
	lw = av
	lx = aB
bG:
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
	aE = ln
	aF = lw
	aG = lp
	aH = lt
	aI = lu
	aJ = lq
	aK = lr
	aL = lx
	aM = lv
	aN = ls
f:
	if aN == 0 {
		bw = aE
		bx = b
		by = aF
		bz = aG
		bA = aH
		bB = aI
		bC = aJ
		bD = c
		bE = aK
		bF = aL
		bG = aM
		goto m
	}
	cr = aE
	cs = b
	ct = aF
	cu = aG
	cv = aH
	cw = aI
	cx = aJ
	cy = c
	cz = aK
	cA = aL
	cB = aM
	cC = aN
Y:
	ly = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ly {
		bw = cr
		bx = cs
		by = ct
		bz = cu
		bA = cv
		bB = cw
		bC = cx
		bD = cy
		bE = cz
		bF = cA
		bG = cB
		goto m
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = lz
	if lz != 0 {
		bw = cr
		bx = cs
		by = ct
		bz = cu
		bA = cv
		bB = cw
		bC = cx
		bD = cy
		bE = cz
		bF = cA
		bG = cB
		goto m
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	bw = cr
	bx = cs
	by = ct
	bz = cu
	bA = cv
	bB = cw
	bC = cx
	bD = cy
	bE = cz
	bF = cA
	bG = cB
m:
	if bz == 0 {
		cD = bw
		cE = bx
		cF = by
		cG = bA
		cH = bB
		cI = bC
		cJ = bD
		cK = bE
		cL = bF
		cM = bG
		goto v
	}
	bH = bw
	bI = bx
	bJ = by
	bK = bz
	bL = bA
	bM = bB
	bN = bC
	bO = bD
	bP = bE
	bQ = bF
	bR = bG
w:
	lA = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lA {
		cD = bH
		cE = bI
		cF = bJ
		cG = bL
		cH = bM
		cI = bN
		cJ = bO
		cK = bP
		cL = bQ
		cM = bR
		goto v
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = lB
	if lB != 0 {
		cD = bH
		cE = bI
		cF = bJ
		cG = bL
		cH = bM
		cI = bN
		cJ = bO
		cK = bP
		cL = bQ
		cM = bR
		goto v
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	cD = bH
	cE = bI
	cF = bJ
	cG = bL
	cH = bM
	cI = bN
	cJ = bO
	cK = bP
	cL = bQ
	cM = bR
v:
	if cF == 0 {
		cN = cD
		cO = cE
		cP = cG
		cQ = cH
		cR = cI
		cS = cJ
		cT = cK
		cU = cL
		cV = cM
		goto x
	}
	do = cD
	dp = cE
	dq = cF
	dr = cG
	ds = cH
	dt = cI
	du = cJ
	dv = cK
	dw = cL
	dx = cM
bH:
	lC = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lC {
		cN = do
		cO = dp
		cP = dr
		cQ = ds
		cR = dt
		cS = du
		cT = dv
		cU = dw
		cV = dx
		goto x
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = lD
	if lD != 0 {
		cN = do
		cO = dp
		cP = dr
		cQ = ds
		cR = dt
		cS = du
		cT = dv
		cU = dw
		cV = dx
		goto x
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	cN = do
	cO = dp
	cP = dr
	cQ = ds
	cR = dt
	cS = du
	cT = dv
	cU = dw
	cV = dx
x:
	if cR == 0 {
		dH = cN
		cW = cO
		cX = cP
		cY = cQ
		cZ = cS
		c0 = cT
		c1 = cU
		c2 = cV
		goto y
	}
	dy = cN
	dz = cO
	dA = cP
	dB = cQ
	dC = cR
	dD = cS
	dE = cT
	dF = cU
	dG = cV
bI:
	lE = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < lE {
		dH = dy
		cW = dz
		cX = dA
		cY = dB
		cZ = dD
		c0 = dE
		c1 = dF
		c2 = dG
		goto y
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = lF
	if lF != 0 {
		dH = dy
		cW = dz
		cX = dA
		cY = dB
		cZ = dD
		c0 = dE
		c1 = dF
		c2 = dG
		goto y
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	dH = dy
	cW = dz
	cX = dA
	cY = dB
	cZ = dD
	c0 = dE
	c1 = dF
	c2 = dG
y:
	lG = m.G1
	Fn5700(m, lG+80507, dH, lG+3818)
	a = m.M
	e8 = 0
	if c0 == e8 {
		aW = e8
		aX = cW
		aY = cX
		aZ = cY
		a0 = cZ
		a1 = c1
		a2 = c2
		goto z
	}
	aO = e8
	aP = cW
	aQ = cX
	aR = cY
	aS = cZ
	aT = c0
	aU = c1
	aV = c2
n:
	lH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lH {
		aW = aO
		aX = aP
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aU
		a2 = aV
		goto z
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lI
	if lI != 0 {
		aW = aO
		aX = aP
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = aU
		a2 = aV
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	aW = aO
	aX = aP
	aY = aQ
	aZ = aR
	a0 = aS
	a1 = aU
	a2 = aV
z:
	if aZ == 0 {
		goto A
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lJ {
		goto A
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lK
	if lK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
A:
	if a1 == 0 {
		goto B
	}
	lL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < lL {
		goto B
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = lM
	if lM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	if a2 == 0 {
		goto C
	}
	lN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < lN {
		goto C
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = lO
	if lO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
C:
	if aY == 0 {
		aa = aW
		y = aX
		a3 = a0
		goto o
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lP {
		aa = aW
		y = aX
		a3 = a0
		goto o
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lQ
	if lQ != 0 {
		aa = aW
		y = aX
		a3 = a0
		goto o
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aa = aW
	y = aX
	a3 = a0
o:
	lS = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < lS {
		goto Z
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = lT
	if lT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
Z:
	dI = *(*int32)(unsafe.Add(a, uint32(y)+56))
	if dI == 0 {
		goto D
	}
	lU = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < lU {
		goto D
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = lV
	if lV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
D:
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+60))
	if dJ == 0 {
		c4 = aa
		c5 = y
		goto j
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < lW {
		c4 = aa
		c5 = y
		goto j
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = lX
	if lX != 0 {
		c4 = aa
		c5 = y
		goto j
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
	c4 = aa
	c5 = y
	goto j
aa:
	fg = (2 - l2) & 3
	if fg == 0 {
		dT = l2
		goto bJ
	}
	dR = l2
	dS = b + 56 + l2<<2
	fh = fg
bK:
	mg = *(*int32)(unsafe.Add(a, uint32(dS)))
	if mg == 0 {
		c3 = dR
		goto e
	}
	fi = dR + 1
	fj = fh + -1
	if fj != 0 {
		dR = fi
		dS = dS + 4
		fh = fj
		goto bK
	}
	dT = fi
bJ:
	if uint32(l2+1) < 3 {
		goto k
	}
	a4 = dT
	a5 = b + 56 + dT<<2
bL:
	mh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if mh == 0 {
		c3 = a4
		goto e
	}
	mi = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	if mi != 0 {
		goto bM
	}
	c3 = a4 + 1
	goto e
bp:
	me = m.G1
	mf = Fn5903(m, l3, fb, b+64, b+56, l2, c6, me+80558)
	a = m.M
	if mf < 0 {
		goto h
	}
	goto aa
T:
	if l2 != 2 {
		goto br
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	fe = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < fe {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = fe + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ff {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ff + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dQ
	goto k
U:
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < fd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = fd + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dO
	l9 = m.G1
	ma = Fn5903(m, l3, fb, b+64, b+56, l2, c6, l9+80558)
	a = m.M
	if ma < 0 {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aa
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < fc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = fc + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dN
	goto U
bM:
	mj = *(*int32)(unsafe.Add(a, uint32(a5+8)))
	if mj == 0 {
		goto bs
	}
	mk = *(*int32)(unsafe.Add(a, uint32(a5+12)))
	if mk == 0 {
		goto bt
	}
	fk = a4 + 4
	if fk != 2 {
		a4 = fk
		a5 = a5 + 16
		goto bL
	}
	goto k
a:
	lR = m.G1
	Fn5700(m, lR+80507, t, lR+3818)
	a = m.M
	aa = 0
	y = b
	a3 = u
	goto o
V:
	mn = *(*int32)(unsafe.Add(a, uint32(c8)+152))
	fp = m.T0[mn].(func(*base.Module, int32, int32) int32)(m, c8, 0)
	a = m.M
	if fp != 0 {
		c = fp
		goto bu
	}
	fq = 569
	fr = m.G5
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < fs {
		t = fq
		u = fr
		goto a
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = fs + 1
	t = fq
	u = ft
	goto a
bw:
	ms = m.Env.PyObject_GetAttr(m, da, fv)
	a = m.M
	o = ms
	goto bx
c:
	lh = m.G1
	Fn5700(m, lh+80507, an, lh+3818)
	a = m.M
	aO = 0
	aP = b
	aQ = ao
	aR = ap
	aS = c
	aT = aq
	aU = ar
	aV = as
	goto n
d:
	e7 = 0
	an = bu
	ao = bv
	ap = e7
	aq = d
	ar = e7
	as = e7
	goto c
ab:
	cq = 0
	aE = 579
	aF = cq
	aG = l
	aH = cq
	aI = cq
	aJ = 0
	aK = d
	aL = cq
	aM = cq
	aN = ba
	goto f
E:
	bu = 584
	bv = 0
	goto d
ac:
	am = 0
	at = le
	au = lf
	av = am
	aw = am
	ax = am
	ay = am
	az = lg
	aA = d
	aB = am
	aC = am
	aD = am
	goto l
ad:
	bu = 588
	bv = 0
	goto d
ae:
	bu = 591
	bv = 0
	goto d
af:
	ld = 0
	do = k7
	dp = b
	dq = k8
	dr = ld
	ds = k9
	dt = ld
	du = c
	dv = la
	dw = lb
	dx = lc
	goto bH
ag:
	k6 = 0
	k7 = k2
	k8 = k3
	k9 = k4
	la = k5
	lb = k6
	lc = k6
	goto af
ah:
	bu = 594
	bv = 0
	goto d
ai:
	k1 = 0
	an = kZ
	ao = k0
	ap = e
	aq = d
	ar = k1
	as = k1
	goto c
b:
	cp = 0
	cr = N
	cs = b
	ct = O
	cu = cp
	cv = cp
	cw = P
	cx = cp
	cy = c
	cz = d
	cA = cp
	cB = cp
	cC = Q
	goto Y
g:
	if bk == 0 {
		aE = bj
		aF = bl
		aG = bm
		aH = bn
		aI = bo
		aJ = bp
		aK = bq
		aL = br
		aM = bs
		aN = bt
		goto f
	}
	at = bj
	au = bk
	av = bl
	aw = bm
	ax = bn
	ay = bo
	az = bp
	aA = bq
	aB = br
	aC = bs
	aD = bt
	goto l
F:
	e6 = 0
	kX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kX {
		bj = cf
		bk = cg
		bl = ch
		bm = ci
		bn = cj
		bo = ck
		bp = cl
		bq = cm
		br = cn
		bs = co
		bt = e6
		goto g
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kY
	if kY != 0 {
		bj = cf
		bk = cg
		bl = ch
		bm = ci
		bn = cj
		bo = ck
		bp = cl
		bq = cm
		br = cn
		bs = co
		bt = e6
		goto g
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	bj = cf
	bk = cg
	bl = ch
	bm = ci
	bn = cj
	bo = ck
	bp = cl
	bq = cm
	br = cn
	bs = co
	bt = e6
	goto g
G:
	ce = eW
	cf = eX
	cg = eY
	ch = eZ
	ci = e0
	cj = e1
	ck = e2
	cl = 0
	cm = e3
	cn = e4
	co = e5
	goto F
aj:
	cd = 0
	at = 614
	au = x
	av = cd
	aw = cd
	ax = cd
	ay = e
	az = cd
	aA = d
	aB = g
	aC = j
	aD = cd
	goto l
ak:
	if eN != 0 {
		ce = eN
		cf = eO
		cg = eP
		ch = eQ
		ci = eR
		cj = eS
		ck = e
		cl = eT
		cm = d
		cn = eU
		co = eV
		goto F
	}
	bj = eO
	bk = eP
	bl = eQ
	bm = eR
	bn = eS
	bo = e
	bp = eT
	bq = d
	br = eU
	bs = eV
	bt = 0
	goto g
p:
	kV = 0
	kW = *(*int32)(unsafe.Add(a, uint32(L)))
	if kW <= 1073741823 {
		goto bR
	}
	aO = L
	aP = b
	aQ = kV
	aR = e
	aS = c
	aT = d
	aU = g
	aV = L
	goto n
bS:
	kt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kt {
		goto al
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ku
	if ku != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[152])))
	Y = Fn5681(m, pU)
	a = m.M
	if Y == 0 {
		goto aj
	}
	pV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	pW = m.G12
	if pV == pW {
		goto bT
	}
	kz = -2147483647
	cc = Y
	eI = 0
	kA = bb
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pY
	bh = Fn5687(m, cc, kA, kz)
	a = m.M
	Fn5650(m, eI)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kB {
		goto am
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kC
	if kC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
am:
	if bh == 0 {
		goto aj
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p0 = m.G12
	if pZ == p0 {
		goto bV
	}
	kH = -2147483646
	bi = x
	dm = 0
	kI = gR
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	p1 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[154])))
	if al == 0 {
		kQ = bh
		kR = bi
		kS = dm
		goto bX
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kJ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = kJ + 1
bY:
	dn = m.Env.PyObject_Vectorcall(m, bi, kI, kH, al)
	a = m.M
	Fn5650(m, dm)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kK {
		goto an
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kL
	if kL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
an:
	kM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kM {
		goto ao
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kN
	if kN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	kO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kO {
		goto ap
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kP
	if kP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ap:
	if dn != 0 {
		goto bZ
	}
	eL = 0
	kQ = eL
	kR = eL
	kS = eL
bX:
	eM = 0
	eN = kQ
	eO = 613
	eP = kR
	eQ = kS
	eR = eM
	eS = eM
	eT = eM
	eU = g
	eV = j
	goto ak
aq:
	ks = 0
	eW = kk
	eX = kl
	eY = km
	eZ = kn
	e0 = ks
	e1 = ks
	e2 = ko
	e3 = kp
	e4 = kq
	e5 = kr
	goto G
ar:
	if 1073741823 < dW {
		dc = db
		goto u
	}
	fH = dW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fH
	if fH != 0 {
		dc = db
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dc = db
	goto u
W:
	fG = m.Env.PySequence_List(m, k)
	a = m.M
	if fG != 0 {
		goto b0
	}
	a6 = 0
	kk = k
	kl = 570
	km = a6
	kn = a6
	ko = a6
	kp = a6
	kq = a6
	kr = a6
	goto aq
bA:
	fF = fE + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = fF
	db = k
	dW = fF
	goto ar
b0:
	my = *(*int32)(unsafe.Add(a, uint32(k)))
	db = fG
	dW = my
	goto ar
bB:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto as
	}
	mB = m.G22
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_GivenExceptionMatches(m, fK, mC)
	a = m.M
	if mD != 0 {
		goto b1
	}
	t = 572
	u = c
	goto a
as:
	fL = Fn5703(m, dX)
	a = m.M
	if fL != 0 {
		z = fL
		goto X
	}
	t = 572
	u = c
	goto a
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bC:
	mH = m.Env.PyObject_GetAttr(m, z, fM)
	a = m.M
	A = mH
	goto bD
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fO {
		goto at
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fP
	if fP != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	mI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mJ = m.G12
	if mI == mJ {
		goto b2
	}
	bT = A
	fU = -2147483647
	a7 = 0
	fV = b + 68
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	mK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mK
	fW = Fn5687(m, bT, fV, fU)
	a = m.M
	if a7 == 0 {
		goto H
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fX {
		goto H
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fY
	if fY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
H:
	fZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fZ {
		goto au
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = f0
	if f0 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
au:
	if fW != 0 {
		goto b4
	}
	t = 572
	u = c
	goto a
b2:
	dY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fQ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fQ + 1
b5:
	fR = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < fR {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = fR + 1
b6:
	fS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fS {
		goto av
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fT
	if fT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	bT = dY
	fU = 2
	a7 = dZ
	fV = b + 64
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fW
	mL = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[155])))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if f2 == 0 {
		goto b7
	}
	mN = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, d0, f1)
	a = m.M
	p = mN
b8:
	d1 = 573
	if p == 0 {
		t = d1
		u = c
		goto a
	}
	mP = m.G18
	if p == mP {
		goto aw
	}
	mQ = m.G17
	if p == mQ {
		goto aw
	}
	mR = m.G5
	if p != mR {
		goto b9
	}
aw:
	mS = m.G18
	f5 = base.B2i32(p == mS)
ca:
	f6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f6 {
		goto ax
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f7
	if f7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	if f5 != 0 {
		goto cb
	}
	f8 = m.G5
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < f9 {
		h = f8
		goto ay
	}
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(ga))) = f9 + 1
	h = ga
ay:
	m8 = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[156])))
	m9 = m.G5
	if bW != m9 {
		goto cc
	}
	na = m.G5
	if h != na {
		goto q
	}
I:
	nk = m.G5
	gE = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < gE {
		goto cd
	}
	nl = m.G5
	*(*int32)(unsafe.Add(a, uint32(nl))) = gE + 1
cd:
	gF = *(*int32)(unsafe.Add(a, uint32(h)))
	nm = m.G5
	if 1073741823 < gF {
		d = nm
		goto J
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gG
	nn = m.G5
	if gG != 0 {
		d = nn
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	no = m.G5
	d = no
J:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac != 0 {
		goto ce
	}
	bu = 578
	bv = 0
	goto d
b7:
	mO = m.Env.PyObject_GetAttr(m, d0, f1)
	a = m.M
	p = mO
	goto b8
az:
	kf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kf {
		goto aA
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kg
	if kg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	if ke != 0 {
		goto cf
	}
	L = j
	goto p
cg:
	if f != 0 {
		goto ch
	}
	kZ = 621
	k0 = 0
	goto ai
aB:
	jv = 0
	bw = jo
	bx = b
	by = jp
	bz = jq
	bA = jv
	bB = jr
	bC = jv
	bD = c
	bE = js
	bF = jt
	bG = ju
	goto m
b9:
	f3 = 0
	f4 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if f3 <= f4 {
		f5 = f4
		goto ca
	}
	dd = 0
	jo = 573
	jp = f3
	jq = p
	jr = dd
	js = dd
	jt = dd
	ju = dd
	goto aB
r:
	oH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(oH)+8))
	f = m.Env.PyDict_New(m)
	a = m.M
	if oI == 0 {
		goto cg
	}
	if f != 0 {
		goto ci
	}
	kZ = 598
	k0 = 0
	goto ai
cj:
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[157])))
	T = Fn5681(m, ow)
	a = m.M
	if T == 0 {
		goto ah
	}
	ox = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[158])))
	oy = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if ir == 0 {
		goto ck
	}
	oz = m.T0[ir].(func(*base.Module, int32, int32) int32)(m, T, iq)
	a = m.M
	w = oz
cl:
	if w != 0 {
		goto cm
	}
	le = 594
	lf = T
	lg = 0
	goto ac
cn:
	ie = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ie {
		goto aC
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ig
	if ig != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aC:
	or = *(*int32)(unsafe.Add(a, uint32(I)+4))
	os = m.G12
	if or == os {
		goto co
	}
	et = 0
	b4 = I
	il = -2147483647
	im = bb
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = et
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ou
	in = Fn5687(m, b4, im, il)
	a = m.M
	Fn5650(m, et)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < io {
		goto aD
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ip
	if ip != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aD:
	if in == 0 {
		goto ae
	}
	e = in
	goto r
aE:
	k2 = ib
	k3 = ic
	k4 = 0
	k5 = id
	goto ag
cb:
	gb = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[149])))
	d2 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[160])))
	mU = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, mT, d2, mU)
	a = m.M
	if bU == 0 {
		goto cq
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gc {
		B = bU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = gc + 1
	B = bU
aF:
	mY = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[161])))
	mZ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(mZ)+72))
	if gg == 0 {
		goto cr
	}
	m0 = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, B, gf)
	a = m.M
	v = m0
cs:
	if v != 0 {
		goto ct
	}
	li = 573
	lj = B
	lk = 0
	goto bF
cq:
	gd = m.Env.PyErr_Occurred(m)
	a = m.M
	if gd == 0 {
		goto cu
	}
	mV = m.G22
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = m.Env.PyErr_GivenExceptionMatches(m, gd, mW)
	a = m.M
	if mX == 0 {
		t = d1
		u = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	ge = Fn5703(m, d2)
	a = m.M
	if ge == 0 {
		t = d1
		u = c
		goto a
	}
	B = ge
	goto aF
cr:
	m1 = m.Env.PyObject_GetAttr(m, B, gf)
	a = m.M
	v = m1
	goto cs
ct:
	gh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gh {
		goto aG
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gi
	if gi != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	m2 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[155])))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m3 = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(m3)+72))
	if gk == 0 {
		goto cv
	}
	m4 = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, d3, gj)
	a = m.M
	a8 = m4
cw:
	if a8 != 0 {
		goto cx
	}
	ib = 573
	ic = v
	id = 0
	goto aE
cv:
	m5 = m.Env.PyObject_GetAttr(m, d3, gj)
	a = m.M
	a8 = m5
	goto cw
cx:
	m6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m7 = m.G12
	if m6 == m7 {
		goto cy
	}
	a9 = 0
	gq = b + 68
	bV = v
	gr = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	gs = Fn5687(m, bV, gq, gr)
	a = m.M
	if a9 == 0 {
		goto K
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gt {
		goto K
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gu
	if gu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
K:
	gv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gv {
		goto aH
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gw
	if gw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aH:
	gx = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gx {
		goto aI
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gy
	if gy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aI:
	if gs != 0 {
		h = gs
		goto ay
	}
	t = 573
	u = c
	goto a
cy:
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < gl {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = gl + 1
cA:
	gm = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < gm {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = gm + 1
cB:
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto aJ
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aJ:
	a9 = d5
	gq = b + 64
	bV = d4
	gr = 2
	goto cz
aK:
	if gD != 0 {
		goto I
	}
	d = h
	goto J
q:
	C = m.Env.PyObject_RichCompare(m, h, bW, int32(2))
	a = m.M
	if C != 0 {
		goto cC
	}
	gC = 0
cD:
	d8 = 0
	an = 575
	ao = gC
	ap = d8
	aq = h
	ar = d8
	as = d8
	goto c
cc:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nb = m.G10
	if d6 == nb {
		goto q
	}
	nc = m.G26
	if d6 != nc {
		goto cE
	}
	if h == bW {
		goto I
	}
	goto q
cE:
	nd = m.G27
	if d6 != nd {
		goto q
	}
	if h == bW {
		goto I
	}
	ne = m.Env.PyUnicode_Equal(m, h, bW)
	a = m.M
	gD = base.B2i32(ne != 0)
	goto aK
cC:
	nf = m.G18
	if C == nf {
		goto aL
	}
	ng = m.G17
	if C == ng {
		goto aL
	}
	nh = m.G5
	if C != nh {
		goto cF
	}
aL:
	ni = m.G18
	d7 = base.B2i32(C == ni)
cG:
	gz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gz {
		goto aM
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gA
	if gA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	gB = 0
	if gB <= d7 {
		gD = d7
		goto aK
	}
	gC = gB
	goto cD
cF:
	nj = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	d7 = nj
	goto cG
ce:
	np = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[162])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nq = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if gI == 0 {
		goto cH
	}
	nr = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, d9, gH)
	a = m.M
	ad = nr
cI:
	ea = 578
	if ad != 0 {
		goto cJ
	}
	gJ = 0
	N = ea
	O = gJ
	P = gJ
	Q = ac
	goto b
cH:
	ns = m.Env.PyObject_GetAttr(m, d9, gH)
	a = m.M
	ad = ns
	goto cI
cJ:
	gK = 0
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[163])))
	nv = m.Env.PyDict_SetItem(m, ac, nu, ad)
	a = m.M
	if !(gK <= nv) {
		bX = 0
		cr = ea
		cs = b
		ct = gK
		cu = ad
		cv = bX
		cw = bX
		cx = bX
		cy = c
		cz = d
		cA = bX
		cB = bX
		cC = ac
		goto Y
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		goto aN
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gM
	if gM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aN:
	gN = 0
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[164])))
	ny = m.Env.PyDict_SetItem(m, ac, nx, d)
	a = m.M
	if !(gN <= ny) {
		N = ea
		O = gN
		P = 0
		Q = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		bu = 579
		bv = 0
		goto d
	}
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gO
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gP = m.Env.PyDict_Size(m, l)
	a = m.M
	gQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gQ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gQ + 1
cK:
	nz = m.Env.PyDict_Size(m, l)
	a = m.M
	if gP != nz {
		gZ = 0
		g0 = gO
		goto cL
	}
	bb = b + 68
	gR = b + 64 | 4
	gS = 0
	D = gS
	E = gS
cM:
	nA = m.Env.PyDict_Next(m, l, b+88, b+64, b+92)
	a = m.M
	if nA == 0 {
		goto cN
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gT = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < gT {
		bY = eb
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = gT + 1
	nB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bY = nB
cO:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gU = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < gU {
		bc = ec
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = gU + 1
	nC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bc = nC
cP:
	if E == 0 {
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gV {
		goto L
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gW
	if gW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if D == 0 {
		goto M
	}
	gX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gX {
		goto M
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gY
	if gY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	nD = m.G5
	if bc == nD {
		goto cQ
	}
	nE = m.Env.PyDict_SetItem(m, ba, bY, bc)
	a = m.M
	if nE != 0 {
		bZ = bY
		b0 = bc
		goto cR
	}
cQ:
	nF = m.Env.PyDict_Size(m, l)
	a = m.M
	if gP == nF {
		D = bc
		E = bY
		goto cM
	}
	gZ = bY
	g0 = bc
cL:
	nG = m.G1
	nH = m.G6
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	m.Env.PyErr_SetString(m, nI, nG+48711)
	a = m.M
	bZ = gZ
	b0 = g0
cR:
	if bZ == 0 {
		goto N
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < g1 {
		goto N
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = g2
	if g2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
N:
	if b0 != 0 {
		goto cS
	}
	goto ab
cT:
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hh {
		goto aO
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hi
	if hi != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aO:
	if hd == 0 {
		goto cU
	}
	nN = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[165])))
	hj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hj {
		hk = ef
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hj + 1
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[165])))
	hk = nP
cV:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hl {
		goto aP
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = hm
	if hm != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
aP:
	hn = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[149])))
	eh = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[157])))
	nR = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, nQ, eh, nR)
	a = m.M
	if b1 == 0 {
		goto cW
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ho {
		F = b1
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ho + 1
	F = b1
aQ:
	nV = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[166])))
	nW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if hs == 0 {
		goto cX
	}
	nX = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, F, hr)
	a = m.M
	G = nX
cY:
	if G != 0 {
		goto cZ
	}
	le = 584
	lf = F
	lg = 0
	goto ac
cS:
	he = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < he {
		goto ab
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hf
	i = 0
	hg = 579
	if hf == i {
		ln = hg
		lo = b0
		lp = l
		lq = i
		lr = d
		ls = ba
		lt = i
		lu = i
		lv = i
		lw = i
		lx = i
		goto bG
	}
	aE = hg
	aF = i
	aG = l
	aH = i
	aI = i
	aJ = i
	aK = d
	aL = i
	aM = i
	aN = ba
	goto f
cN:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		goto aR
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aR:
	if E == 0 {
		goto O
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < g5 {
		goto O
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = g6
	if g6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	if D == 0 {
		goto P
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g7 {
		goto P
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = g8
	if g8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
P:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ba
	g9 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < g9 {
		goto aS
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ha
	if ha != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aS:
	nJ = m.G5
	hb = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < hb {
		goto c0
	}
	nK = m.G5
	*(*int32)(unsafe.Add(a, uint32(nK))) = hb + 1
c0:
	nL = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = nL
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hc {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = hc + 1
c1:
	ee = 0
	nM = m.G26
	hd = m.Env.PyObject_IsSubclass(m, ae, nM)
	a = m.M
	if hd != -1 {
		goto cT
	}
	N = 582
	O = ee
	P = 0
	Q = ae
	goto b
cU:
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hG {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = hG + 1
c2:
	n3 = m.G27
	hH = m.Env.PyObject_IsSubclass(m, af, n3)
	a = m.M
	if hH != -1 {
		goto c3
	}
	N = 585
	O = ee
	P = 0
	Q = af
	goto b
cW:
	hp = m.Env.PyErr_Occurred(m)
	a = m.M
	if hp == 0 {
		goto c4
	}
	nS = m.G22
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_GivenExceptionMatches(m, hp, nT)
	a = m.M
	if nU == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	hq = Fn5703(m, eh)
	a = m.M
	if hq == 0 {
		goto E
	}
	F = hq
	goto aQ
cX:
	nY = m.Env.PyObject_GetAttr(m, F, hr)
	a = m.M
	G = nY
	goto cY
cZ:
	ht = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ht {
		goto aT
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hu
	if hu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	nZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	n0 = m.G12
	if nZ == n0 {
		goto c5
	}
	b2 = G
	bd = 0
	hz = -2147483647
	hA = bb
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n2
	hB = Fn5687(m, b2, hA, hz)
	a = m.M
	if bd == 0 {
		goto Q
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hC {
		goto Q
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hD
	if hD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Q:
	hE = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hE {
		goto aU
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hF
	if hF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aU:
	if hB == 0 {
		goto E
	}
	e = hB
	goto r
c5:
	ei = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hv {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hv + 1
c7:
	hw = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hw {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hw + 1
c8:
	hx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hx {
		goto aV
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hy
	if hy != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aV:
	b2 = ei
	bd = ej
	hz = 2
	hA = b + 64
	goto c6
c3:
	hI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hI {
		goto aW
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hJ
	if hJ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	if hH == 0 {
		goto c9
	}
	n4 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[167])))
	hK = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < hK {
		hL = ek
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = hK + 1
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[167])))
	hL = n6
da:
	el = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hM {
		goto aX
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = hN
	if hN != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
aX:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[157])))
	R = Fn5681(m, n8)
	a = m.M
	if R == 0 {
		goto ad
	}
	n9 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[166])))
	oa = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if hP == 0 {
		goto db
	}
	ob = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, R, hO)
	a = m.M
	H = ob
dc:
	if H != 0 {
		goto dd
	}
	be = 0
	bH = 588
	bI = b
	bJ = be
	bK = R
	bL = be
	bM = be
	bN = be
	bO = c
	bP = d
	bQ = be
	bR = be
	goto w
c9:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h1 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = h1 + 1
de:
	oh = m.G10
	h2 = m.Env.PyObject_IsSubclass(m, ag, oh)
	a = m.M
	if h2 != -1 {
		goto df
	}
	N = 589
	O = ee
	P = 0
	Q = ag
	goto b
db:
	oc = m.Env.PyObject_GetAttr(m, R, hO)
	a = m.M
	H = oc
	goto dc
dd:
	hQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hQ {
		goto aY
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hR
	if hR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aY:
	od = *(*int32)(unsafe.Add(a, uint32(H)+4))
	oe = m.G12
	if od == oe {
		goto dg
	}
	eo = 0
	b3 = H
	hW = -2147483647
	hX = bb
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eo
	of = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = og
	hY = Fn5687(m, b3, hX, hW)
	a = m.M
	Fn5650(m, eo)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hZ {
		goto aZ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = h0
	if h0 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aZ:
	if hY == 0 {
		goto ad
	}
	e = hY
	goto r
dg:
	em = *(*int32)(unsafe.Add(a, uint32(H)+8))
	en = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hS = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hS {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hS + 1
di:
	hT = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hT {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hT + 1
dj:
	hU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hU {
		goto a0
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hV
	if hV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	eo = en
	b3 = em
	hW = 2
	hX = b + 64
	goto dh
df:
	h3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h3 {
		goto a1
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h4
	if h4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a1:
	if h2 == 0 {
		goto cj
	}
	oi = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[159])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < h5 {
		h6 = ep
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = h5 + 1
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[159])))
	h6 = ok
dk:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < h7 {
		goto a2
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = h8
	if h8 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
a2:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[157])))
	S = Fn5681(m, om)
	a = m.M
	if S == 0 {
		goto ae
	}
	on = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[166])))
	oo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if ia == 0 {
		goto dl
	}
	op = m.T0[ia].(func(*base.Module, int32, int32) int32)(m, S, h9)
	a = m.M
	I = op
dm:
	if I != 0 {
		goto cn
	}
	ib = 591
	ic = S
	id = d
	goto aE
dl:
	oq = m.Env.PyObject_GetAttr(m, S, h9)
	a = m.M
	I = oq
	goto dm
co:
	er = *(*int32)(unsafe.Add(a, uint32(I)+8))
	es = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ih {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ih + 1
dn:
	ii = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ii {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = ii + 1
do:
	ij = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ij {
		goto a3
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ik
	if ik != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a3:
	et = es
	b4 = er
	il = 2
	im = b + 64
	goto cp
ck:
	oA = m.Env.PyObject_GetAttr(m, T, iq)
	a = m.M
	w = oA
	goto cl
cm:
	is = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < is {
		goto a4
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = it
	if it != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a4:
	eu = 0
	b5 = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[168])))
	oC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[169])))
	oD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[149])))
	oE = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[170])))
	b6 = Fn5688(m, b5+857624, eu, oB, eu, oC, oD, oE)
	a = m.M
	if b6 == 0 {
		k2 = 594
		k3 = w
		k4 = eu
		k5 = d
		goto ag
	}
	oF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oG = m.G12
	if oF == oG {
		goto dp
	}
	ex = 0
	iy = -2147483647
	b7 = w
	iz = bb
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	iA = Fn5687(m, b7, iz, iy)
	a = m.M
	Fn5650(m, ex)
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iB {
		goto a5
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iC
	if iC != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
a5:
	iD = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iD {
		goto a6
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iE
	if iE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
a6:
	if iA == 0 {
		goto ah
	}
	e = iA
	goto r
dp:
	ev = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < iu {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = iu + 1
dr:
	iv = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < iv {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = iv + 1
ds:
	iw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iw {
		goto a7
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ix
	if ix != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a7:
	ex = ew
	iy = 2
	b7 = ev
	iz = b + 64
	goto dq
ci:
	iF = 0
	de = 598
	iG = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[171])))
	oK = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[172])))
	oL = m.Env.PyDict_SetItem(m, f, oJ, oK)
	a = m.M
	if oL < iF {
		N = de
		O = iF
		P = e
		Q = f
		goto b
	}
	iH = 0
	iI = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[173])))
	oN = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[174])))
	oO = m.Env.PyDict_SetItem(m, f, oM, oN)
	a = m.M
	if oO < iH {
		N = de
		O = iH
		P = e
		Q = f
		goto b
	}
	iJ = 0
	iK = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[175])))
	oQ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[176])))
	oR = m.Env.PyDict_SetItem(m, f, oP, oQ)
	a = m.M
	if oR < iJ {
		N = de
		O = iJ
		P = e
		Q = f
		goto b
	}
	ey = 0
	b8 = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[177])))
	oT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[169])))
	oU = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[149])))
	oV = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[178])))
	g = Fn5688(m, b8+857640, ey, oS, c, oT, oU, oV)
	a = m.M
	if g == ey {
		N = de
		O = ey
		P = e
		Q = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
	if b9 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[157])))
	U = Fn5681(m, oX)
	a = m.M
	if U == 0 {
		iL = 0
		an = 604
		ao = iL
		ap = e
		aq = d
		ar = g
		as = iL
		goto c
	}
	oY = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[179])))
	oZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(oZ)+72))
	if iN == 0 {
		goto dt
	}
	o0 = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, U, iM)
	a = m.M
	n = o0
du:
	if n != 0 {
		goto dv
	}
	iO = 0
	iR = 604
	iS = U
	iT = iO
	iU = iO
dw:
	dg = 0
	at = iR
	au = iS
	av = dg
	aw = iT
	ax = dg
	ay = e
	az = iU
	aA = d
	aB = g
	aC = dg
	aD = dg
	goto l
dt:
	o1 = m.Env.PyObject_GetAttr(m, U, iM)
	a = m.M
	n = o1
	goto du
dx:
	iV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iV {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iV + 1
dy:
	o2 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(o2))) = g
	iW = 0
	o3 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[180])))
	o5 = m.Env.PyDict_SetItem(m, J, o4, ah)
	a = m.M
	if iW <= o5 {
		goto dz
	}
	iX = 0
	eW = ah
	eX = 609
	eY = J
	eZ = iW
	e0 = n
	e1 = iX
	e2 = e
	e3 = d
	e4 = g
	e5 = iX
	goto G
dv:
	iP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < iP {
		goto a8
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = iQ
	if iQ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a8:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		df = 0
		bH = 609
		bI = b
		bJ = df
		bK = n
		bL = df
		bM = e
		bN = df
		bO = c
		bP = d
		bQ = g
		bR = df
		goto w
	}
	ah = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ah != 0 {
		goto dx
	}
	iR = 609
	iS = J
	iT = n
	iU = 0
	goto dw
dz:
	iY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iY {
		goto a9
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iZ
	if iZ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a9:
	o6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o7 = m.G12
	if o6 == o7 {
		goto dA
	}
	i4 = -2147483646
	bf = n
	dh = 0
	i5 = gR
dB:
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dh
	pa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o8
	pb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = pb
	pc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[181])))
	if ai == 0 {
		jd = J
		je = bf
		jf = dh
		goto dC
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i6 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = i6 + 1
dD:
	j = m.Env.PyObject_Vectorcall(m, bf, i5, i4, ai)
	a = m.M
	Fn5650(m, dh)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i7 {
		goto ba
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i8
	if i8 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ba:
	i9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i9 {
		goto bb
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ja
	if ja != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bb:
	jb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jb {
		goto bc
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jc
	if jc != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bc:
	if j != 0 {
		goto dE
	}
	eB = 0
	jd = eB
	je = eB
	jf = eB
dC:
	di = 0
	bj = 604
	bk = jd
	bl = di
	bm = je
	bn = di
	bo = e
	bp = di
	bq = d
	br = g
	bs = di
	bt = jf
	goto g
dA:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < i0 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = i0 + 1
dF:
	i1 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < i1 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = i1 + 1
dG:
	i2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i2 {
		goto bd
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = i3
	if i3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bd:
	i4 = 3
	bf = ez
	dh = eA
	i5 = b + 64
	goto dB
dE:
	pd = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[182])))
	pe = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(pe)+72))
	if jh == 0 {
		goto dH
	}
	pf = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, dU, jg)
	a = m.M
	K = pf
dI:
	if K != 0 {
		goto dJ
	}
	an = 612
	ao = 0
	ap = e
	aq = d
	ar = g
	as = j
	goto c
dH:
	pg = m.Env.PyObject_GetAttr(m, dU, jg)
	a = m.M
	K = pg
	goto dI
dJ:
	ph = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[183])))
	pi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if jj == 0 {
		goto dK
	}
	pj = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, K, ji)
	a = m.M
	q = pj
dL:
	if q != 0 {
		goto dM
	}
	k7 = 612
	k8 = K
	k9 = e
	la = d
	lb = g
	lc = j
	goto af
dK:
	pk = m.Env.PyObject_GetAttr(m, K, ji)
	a = m.M
	q = pk
	goto dL
dM:
	jk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jk {
		goto be
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jl
	if jl != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
be:
	pl = m.G18
	if q == pl {
		goto bf
	}
	pm = m.G17
	if q == pm {
		goto bf
	}
	pn = m.G5
	if q != pn {
		goto dN
	}
bf:
	po = m.G18
	ke = base.B2i32(q == po)
	goto az
dN:
	jm = 0
	jn = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if jm <= jn {
		ke = jn
		goto az
	}
	jo = 612
	jp = jm
	jq = q
	jr = e
	js = d
	jt = g
	ju = j
	goto aB
ch:
	jw = 0
	jx = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[173])))
	pq = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[174])))
	pr = m.Env.PyDict_SetItem(m, f, pp, pq)
	a = m.M
	if pr < jw {
		j8 = jw
		goto bg
	}
	jy = 0
	jz = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[175])))
	pt = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[176])))
	pu = m.Env.PyDict_SetItem(m, f, ps, pt)
	a = m.M
	if pu < jy {
		j8 = jy
		goto bg
	}
	jA = 0
	ca = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[184])))
	pw = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[169])))
	px = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[149])))
	py = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[185])))
	r = Fn5688(m, ca+857656, jA, pv, c, pw, px, py)
	a = m.M
	if r != 0 {
		goto dO
	}
	jB = 0
	ka = jB
	kb = jB
	kc = jA
dP:
	kd = 0
	bH = 621
	bI = b
	bJ = kd
	bK = f
	bL = ka
	bM = e
	bN = kb
	bO = c
	bP = d
	bQ = kd
	bR = kc
	goto w
bg:
	j9 = 0
	ka = j9
	kb = j8
	kc = j9
	goto dP
dO:
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = f
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb + 1
	if cb == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[157])))
	V = Fn5681(m, pA)
	a = m.M
	if V == 0 {
		jC = 0
		an = 633
		ao = r
		ap = e
		aq = d
		ar = jC
		as = jC
		goto c
	}
	pB = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[186])))
	pC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if jE == 0 {
		goto dQ
	}
	pD = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, V, jD)
	a = m.M
	s = pD
dR:
	if s != 0 {
		goto dS
	}
	jF = 0
	dy = 633
	dz = b
	dA = r
	dB = e
	dC = V
	dD = c
	dE = d
	dF = jF
	dG = jF
	goto bI
dQ:
	pE = m.Env.PyObject_GetAttr(m, V, jD)
	a = m.M
	s = pE
	goto dR
dS:
	jG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jG {
		goto bh
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jH
	if jH != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bh:
	jI = 635
	jJ = 0
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		dj = 0
		eW = s
		eX = jI
		eY = jJ
		eZ = dj
		e0 = dj
		e1 = r
		e2 = e
		e3 = d
		e4 = dj
		e5 = dj
		goto G
	}
	aj = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aj != 0 {
		goto dT
	}
	jM = jJ
	jN = 0
dU:
	eC = 0
	ce = s
	cf = jI
	cg = jM
	ch = jN
	ci = eC
	cj = r
	ck = e
	cl = W
	cm = d
	cn = eC
	co = eC
	goto F
dV:
	jO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < jO {
		goto bi
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jP
	if jP != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bi:
	pJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pK = m.G12
	if pJ == pK {
		goto dW
	}
	bg = s
	jU = -2147483647
	dk = 0
	jV = bb
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	pL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pL
	pM = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[187])))
	if ak == 0 {
		j4 = bg
		j5 = dk
		j6 = W
		goto dY
	}
	jW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jW {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = jW + 1
dZ:
	jX = m.Env.PyObject_Vectorcall(m, bg, jV, jU, ak)
	a = m.M
	Fn5650(m, dk)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jY {
		goto bj
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jZ
	if jZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bj:
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < j0 {
		goto bk
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = j1
	if j1 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bk:
	j2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < j2 {
		goto bl
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = j3
	if j3 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bl:
	if jX != 0 {
		goto d0
	}
	eF = 0
	j4 = eF
	j5 = eF
	j6 = eF
dY:
	dl = 0
	eN = j4
	eO = 633
	eP = dl
	eQ = dl
	eR = j5
	eS = r
	eT = j6
	eU = dl
	eV = dl
	goto ak
dT:
	jK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jK {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = jK + 1
d1:
	pF = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(pF))) = r
	jL = 0
	pG = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[180])))
	pI = m.Env.PyDict_SetItem(m, W, pH, aj)
	a = m.M
	if jL <= pI {
		goto dV
	}
	jM = jL
	jN = aj
	goto dU
dW:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	jQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < jQ {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = jQ + 1
d2:
	jR = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jR {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = jR + 1
d3:
	jS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jS {
		goto bm
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jT
	if jT != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bm:
	bg = eD
	jU = 2
	dk = eE
	jV = b + 64
	goto dX
d0:
	j7 = 0
	aO = jX
	aP = b
	aQ = r
	aR = e
	aS = c
	aT = d
	aU = j7
	aV = j7
	goto n
cf:
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[157])))
	X = Fn5681(m, pO)
	a = m.M
	if X == 0 {
		an = 613
		ao = 0
		ap = e
		aq = d
		ar = g
		as = j
		goto c
	}
	pP = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[188])))
	pQ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if ki == 0 {
		goto d4
	}
	pR = m.T0[ki].(func(*base.Module, int32, int32) int32)(m, X, kh)
	a = m.M
	x = pR
d5:
	if x != 0 {
		goto bS
	}
	kj = 0
	kk = X
	kl = 613
	km = kj
	kn = kj
	ko = e
	kp = d
	kq = g
	kr = j
	goto aq
d4:
	pS = m.Env.PyObject_GetAttr(m, X, kh)
	a = m.M
	x = pS
	goto d5
bT:
	eG = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kv {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kv + 1
d6:
	kw = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < kw {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = kw + 1
d7:
	kx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kx {
		goto bn
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ky
	if ky != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bn:
	kz = 2
	cc = eG
	eI = eH
	kA = b + 64
	goto bU
bV:
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	kD = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < kD {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = kD + 1
d8:
	kE = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < kE {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kE + 1
d9:
	kF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kF {
		goto bo
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kG
	if kG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bo:
	kH = 3
	bi = eJ
	dm = eK
	kI = b + 64
	goto bW
bZ:
	kT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kT {
		L = dn
		goto p
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kU
	if kU != 0 {
		L = dn
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	L = dn
	goto p
bR:
	*(*int32)(unsafe.Add(a, uint32(L))) = kW + 1
	aO = L
	aP = b
	aQ = kV
	aR = e
	aS = c
	aT = d
	aU = g
	aV = L
	goto n
}
func Fn6008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var nh, b, fO, db, fP, ni, fQ, fR, a6, nj, nk, fS, fT, fU, fV, fW int32
	var c, fX, fY, fZ, nl, eP, nm, bI, f0, f1, nn, no, np, f2, B, nq int32
	var f3, nr, f4, ns, nt, a7, f5, f6, nu, f7, f8, eQ, f9, nv, n, nw int32
	var C, nx, ny, nz, nA, nB, eR, ga, gb, nC, D, nD, nE, nF, nG, nH int32
	var eS, gc, gd, ge, gf, gg, nI, eT, nJ, bJ, gh, gi, gj, gk, nK, nL int32
	var nM, gl, E, nN, gm, nO, gn, nP, nQ, F, gp, gq, nR, nS, eU, eV int32
	var gr, gs, gt, gu, a8, bK, gv, gw, nT, t, gx, gy, gz, gA, nU, nV int32
	var nW, nX, gB, gC, gD, gE, dc, nY, nZ, Z, n0, n1, eW, eX, gF, gG int32
	var gH, gI, a9, dd, gJ, gK, eY, n2, n3, aI, gL, bL, gM, gN, gO, gP int32
	var gQ, gR, gS, G, eZ, gT, gU, ba, gV, gW, gX, n4, e0, n5, bM, gY int32
	var gZ, n6, n7, n8, g0, H, n9, g1, oa, g2, ob, oc, bb, g3, g4, od int32
	var g5, g6, g7, oe, e1, of, bN, g8, g9, og, oh, oi, ha, e2, hb, oj int32
	var I, ok, hc, ol, hd, om, on, bO, he, hf, bP, oo, op, hg, oq, de int32
	var or, u, hh, hi, os, ot, ou, hj, hk, hl, ov, ow, ox, hm, J, oy int32
	var hn, oz, ho, oA, oB, K, hp, hq, oC, oD, e3, e4, hr, hs, ht, hu int32
	var hv, bc, hw, aJ, oE, oF, aK, hx, hy, hz, hA, hB, hC, hD, hE, L int32
	var oG, hF, oH, hG, oI, oJ, N, hH, r, hI, hJ, oK, oL, e5, e6, hK int32
	var hL, hM, hN, hO, aL, hP, bd, oM, oN, aM, hQ, hR, hS, hT, hU, hV int32
	var hW, hX, hY, e7, e8, v, d, oO, oP, hZ, oQ, df, oR, w, h0, h1 int32
	var oS, oT, oU, h2, O, oV, h3, oW, h4, oX, oY, P, x, h5, h6, oZ int32
	var o0, e9, fa, h7, h8, h9, ia, bQ, be, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, o1, o2, o3, im, Q, o4, in, o5, io, o6, o7, R, dg int32
	var ip, iq, o8, o9, fb, fc, ir, is, it, iu, bR, bf, iv, iw, ix, iy int32
	var iz, iA, iB, iC, e, s, fd, fe, iD, pa, pb, pc, iE, pd, pe, pf int32
	var bS, iF, pg, ph, pi, pj, f, bT, o, iG, iH, dh, iI, pk, pl, pm int32
	var iJ, iK, pn, po, pp, iL, iM, pq, pr, ps, iN, bU, pt, pu, pv, pw int32
	var g, bV, iO, px, ff, py, bW, iP, iQ, pz, pA, pB, iR, S, pC, iS int32
	var pD, iT, pE, pF, q, aN, iU, iV, iW, pG, fg, pH, bX, iX, iY, pI int32
	var pJ, pK, iZ, T, pL, i0, pM, i1, pN, pO, U, i2, i3, i4, pP, pQ int32
	var fh, fi, i5, i6, i7, i8, bY, i9, bg, ja, aa, jb, jc, jd, je, fj int32
	var jf, pR, pS, ab, pT, jg, pU, jh, pV, pW, V, di, ji, jj, pX, pY int32
	var fk, fl, jk, jl, jm, jn, bZ, fm, jo, jp, pZ, bh, jq, jr, p0, p1 int32
	var fn, fo, js, jt, ju, jv, dj, jw, bi, jx, p2, aO, jy, h, jz, jA int32
	var jB, jC, jD, jE, jF, jG, dk, jH, jI, jJ, jK, fp, p3, p4, ac, p5 int32
	var jL, p6, jM, p7, p8, i, jN, jO, jP, p9, qa, ad, qb, jQ, qc, jR int32
	var qd, qe, l, jS, jT, jU, jV, fq, qf, qg, ae, qh, jW, qi, jX, qj int32
	var qk, W, dl, jY, jZ, ql, qm, fr, fs, j0, j1, j2, j3, j4, ft, b0 int32
	var j5, fu, j6, j7, dm, X, j8, j9, ka, kb, kc, kd, aP, fv, qn, ke int32
	var qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, b1, b2, bj, qA int32
	var qB, bk, kf, kg, kh, qC, qD, fw, fx, ki, kj, kk, kl, dn, bl, km int32
	var kn, ko, qE, aQ, kp, p, kq, kr, ks, kt, ku, kv, kw, kx, do, ky int32
	var kz, kA, kB, kC, qF, qG, af, kD, kE, kF, qH, kG, qI, kH, qJ, qK int32
	var Y, kI, kJ, kK, qL, qM, fy, fz, kL, kM, kN, kO, dp, kP, bm, kQ int32
	var qN, kR, qO, aR, kS, y, kT, kU, kV, kW, kX, kY, kZ, k0, fA, z int32
	var fB, dq, b3, qP, qQ, qR, qS, fC, fD, aS, k1, qT, k2, qU, qV, qW int32
	var k3, k4, qX, qY, fE, fF, k5, k6, k7, k8, k9, la, dr, bn, qZ, aT int32
	var lb, ds, lc, ld, le, lf, lg, lh, li, lj, lk, ll, b4, lm, ln, lo int32
	var lp, lq, lr, ls, bo, bp, bq, br, lt, lu, lv, bs, lw, lx, ly, b5 int32
	var lz, lA, lB, lC, lD, dt, lE, lF, du, dv, dw, dx, dy, dz, lG, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, lH, lI, b6, lJ int32
	var lK, lL, lM, lN, lO, lP, dN, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var lZ, l2, l3, l4, l5, l6, l7, l8, l9, ma, mb, mc, md, me, mf, mg int32
	var mh, dO, dP, dQ, dR, dS, dT, dU, mi, mj, mk, ml, mm, mn, mo, dV int32
	var mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, bt, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, mB, mC, b7, b8, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, fG, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, mD, mE, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, mF, mG, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, mH, mI, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, mJ, mK, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, mL, mM, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, eF, eG, eH, eI, eJ, eK, eL, eM, eN, mN int32
	var mO, aU, aV, aW, aX, aY, aZ, a0, a1, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, mY, mZ, fH, fI, fJ, fK, fL, fM, c0, c1, eO, c2, c3, c4 int32
	var m0, fN, c5, c6, c7, c8, c9, da, m1, m2, a2, A, a3, a4, a5, m3 int32
	var m4, m5, m6, m7, m8, m9, na, nb, nc, j, k, nd, bH, aH, ne, nf int32
	var ng int64
	_ = nj
	nh = m.G0
	b = nh - 32
	m.G0 = b
	fO = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[189])))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[190])))
	if fP < 1 {
		goto L
	}
	ni = *(*int32)(unsafe.Add(a, uint32(db)+16))
	if ni != 20 {
		goto L
	}
	fQ = m.G1
	fR = fP + -1
	*(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[190]))) = fR
	a6 = *(*int32)(unsafe.Add(a, uint32(fQ+1000052+fR<<2)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = 0
	ng = 0
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = ng
	*(*int64)(unsafe.Add(a, uint32(a6))) = ng
	nj = m.Env.PyObject_Init(m, a6, db)
	a = m.M
	m.Env.PyObject_GC_Track(m, a6)
	a = m.M
	c = a6
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	fX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fX {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fX + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fY {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fY + 1
bx:
	fZ = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[149])))
	eP = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[191])))
	nm = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, nl, eP, nm)
	a = m.M
	if bI == 0 {
		goto by
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f0 {
		B = bI
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = f0 + 1
	B = bI
M:
	nq = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[192])))
	nr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if f4 == 0 {
		goto bz
	}
	ns = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, B, f3)
	a = m.M
	a7 = ns
bA:
	if a7 != 0 {
		goto bB
	}
	mg = B
	mh = 672
bC:
	dO = 0
	dP = mg
	dQ = mh
	dR = dO
	dS = dO
	dT = dO
	dU = dO
l:
	mi = dP
	mj = dQ
	mk = dR
	ml = dS
	mm = 0
	mn = dT
	mo = dU
bD:
	dV = 0
	mp = mi
	mq = dV
	mr = mj
	ms = dV
	mt = mk
	mu = ml
	mv = dV
	mw = mm
	mx = mn
	my = mo
	mz = dV
bE:
	mA = 0
	bt = mp
	dW = mq
	dX = mA
	dY = mr
	dZ = ms
	d0 = mt
	d1 = mu
	d2 = mA
	d3 = mv
	d4 = mw
	d5 = mx
	d6 = my
	d7 = mz
m:
	mB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mB {
		goto N
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mC
	if mC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
N:
	b7 = dW
	b8 = d7
	b9 = dX
	ca = dY
	cb = dZ
	cc = d0
	cd = d1
	ce = d2
	cf = d3
	cg = d4
	ch = d5
	ci = d6
	cj = 0
n:
	fG = 0
	if b8 == fG {
		bu = b7
		bv = b9
		bw = ca
		bx = cb
		by = cc
		bz = cd
		bA = ce
		bB = cf
		bC = cg
		bD = ch
		bE = ci
		bF = fG
		bG = cj
		goto i
	}
	ag = b7
	ah = b8
	ai = b9
	aj = ca
	ak = cb
	al = cc
	am = cd
	an = ce
	ao = cf
	ap = cg
	aq = ch
	ar = ci
	as = fG
	at = cj
d:
	mD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mD {
		bu = ag
		bv = ai
		bw = aj
		bx = ak
		by = al
		bz = am
		bA = an
		bB = ao
		bC = ap
		bD = aq
		bE = ar
		bF = as
		bG = at
		goto i
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mE
	if mE != 0 {
		bu = ag
		bv = ai
		bw = aj
		bx = ak
		by = al
		bz = am
		bA = an
		bB = ao
		bC = ap
		bD = aq
		bE = ar
		bF = as
		bG = at
		goto i
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	bu = ag
	bv = ai
	bw = aj
	bx = ak
	by = al
	bz = am
	bA = an
	bB = ao
	bC = ap
	bD = aq
	bE = ar
	bF = as
	bG = at
i:
	if bu == 0 {
		ck = bv
		cl = bw
		cm = bx
		cn = by
		co = bz
		cp = bA
		cq = bB
		cr = bC
		cs = bD
		ct = bE
		cu = bF
		cv = bG
		goto o
	}
	au = bu
	av = bv
	aw = bw
	ax = bx
	ay = by
	az = bz
	aA = bA
	aB = bB
	aC = bC
	aD = bD
	aE = bE
	aF = bF
	aG = bG
e:
	mF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mF {
		ck = av
		cl = aw
		cm = ax
		cn = ay
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		goto o
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mG
	if mG != 0 {
		ck = av
		cl = aw
		cm = ax
		cn = ay
		co = az
		cp = aA
		cq = aB
		cr = aC
		cs = aD
		ct = aE
		cu = aF
		cv = aG
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	ck = av
	cl = aw
	cm = ax
	cn = ay
	co = az
	cp = aA
	cq = aB
	cr = aC
	cs = aD
	ct = aE
	cu = aF
	cv = aG
o:
	if cm == 0 {
		cw = ck
		cx = cl
		cy = cn
		cz = co
		cA = cp
		cB = cq
		cC = cr
		cD = cs
		cE = ct
		cF = cu
		cG = cv
		goto p
	}
	d8 = ck
	d9 = cl
	ea = cm
	eb = cn
	ec = co
	ed = cp
	ee = cq
	ef = cr
	eg = cs
	eh = ct
	ei = cu
	ej = cv
bF:
	mH = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < mH {
		cw = d8
		cx = d9
		cy = eb
		cz = ec
		cA = ed
		cB = ee
		cC = ef
		cD = eg
		cE = eh
		cF = ei
		cG = ej
		goto p
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = mI
	if mI != 0 {
		cw = d8
		cx = d9
		cy = eb
		cz = ec
		cA = ed
		cB = ee
		cC = ef
		cD = eg
		cE = eh
		cF = ei
		cG = ej
		goto p
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	cw = d8
	cx = d9
	cy = eb
	cz = ec
	cA = ed
	cB = ee
	cC = ef
	cD = eg
	cE = eh
	cF = ei
	cG = ej
p:
	if cG == 0 {
		cH = cw
		cI = cx
		cJ = cy
		cK = cz
		cL = cA
		cM = cB
		cN = cC
		cO = cD
		cP = cE
		cQ = cF
		goto q
	}
	ek = cw
	el = cx
	em = cy
	en = cz
	eo = cA
	ep = cB
	eq = cC
	er = cD
	es = cE
	et = cF
	eu = cG
bG:
	mJ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < mJ {
		cH = ek
		cI = el
		cJ = em
		cK = en
		cL = eo
		cM = ep
		cN = eq
		cO = er
		cP = es
		cQ = et
		goto q
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = mK
	if mK != 0 {
		cH = ek
		cI = el
		cJ = em
		cK = en
		cL = eo
		cM = ep
		cN = eq
		cO = er
		cP = es
		cQ = et
		goto q
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	cH = ek
	cI = el
	cJ = em
	cK = en
	cL = eo
	cM = ep
	cN = eq
	cO = er
	cP = es
	cQ = et
q:
	if cM == 0 {
		cR = cH
		cS = cI
		cT = cJ
		cU = cK
		cV = cL
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		goto r
	}
	ev = cH
	ew = cI
	ex = cJ
	ey = cK
	ez = cL
	eA = cM
	eB = cN
	eC = cO
	eD = cP
	eE = cQ
bH:
	mL = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < mL {
		cR = ev
		cS = ew
		cT = ex
		cU = ey
		cV = ez
		cW = eB
		cX = eC
		cY = eD
		cZ = eE
		goto r
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = mM
	if mM != 0 {
		cR = ev
		cS = ew
		cT = ex
		cU = ey
		cV = ez
		cW = eB
		cX = eC
		cY = eD
		cZ = eE
		goto r
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	cR = ev
	cS = ew
	cT = ex
	cU = ey
	cV = ez
	cW = eB
	cX = eC
	cY = eD
	cZ = eE
r:
	if cV == 0 {
		aU = cR
		aV = cS
		aW = cT
		aX = cU
		aY = cW
		aZ = cX
		a0 = cY
		a1 = cZ
		goto s
	}
	eF = cR
	eG = cS
	eH = cT
	eI = cU
	eJ = cV
	eK = cW
	eL = cX
	eM = cY
	eN = cZ
bI:
	mN = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < mN {
		aU = eF
		aV = eG
		aW = eH
		aX = eI
		aY = eK
		aZ = eL
		a0 = eM
		a1 = eN
		goto s
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = mO
	if mO != 0 {
		aU = eF
		aV = eG
		aW = eH
		aX = eI
		aY = eK
		aZ = eL
		a0 = eM
		a1 = eN
		goto s
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	aU = eF
	aV = eG
	aW = eH
	aX = eI
	aY = eK
	aZ = eL
	a0 = eM
	a1 = eN
s:
	if a1 == 0 {
		goto t
	}
	mP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mP {
		goto t
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mQ
	if mQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
t:
	if aU == 0 {
		fH = aV
		fI = aW
		fJ = aX
		fK = aY
		fL = aZ
		fM = a0
		goto O
	}
	mR = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < mR {
		fH = aV
		fI = aW
		fJ = aX
		fK = aY
		fL = aZ
		fM = a0
		goto O
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = mS
	if mS != 0 {
		c0 = aZ
		c1 = a0
		eO = aV
		c2 = aW
		c3 = aX
		c4 = aY
		goto u
	}
	mT = aU
	mU = aV
	mV = aW
	mW = aX
	mX = aY
	mY = aZ
	mZ = a0
bJ:
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
	fH = mU
	fI = mV
	fJ = mW
	fK = mX
	fL = mY
	fM = mZ
O:
	c0 = fL
	c1 = fM
	eO = fH
	c2 = fI
	c3 = fJ
	c4 = fK
u:
	m0 = m.G1
	Fn5700(m, m0+81521, eO, m0+3818)
	a = m.M
	fN = 0
	if c3 == fN {
		a2 = c0
		A = fN
		a3 = c1
		a4 = c2
		a5 = c4
		goto v
	}
	c5 = c0
	c6 = fN
	c7 = c1
	c8 = c2
	c9 = c3
	da = c4
P:
	m1 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < m1 {
		a2 = c5
		A = c6
		a3 = c7
		a4 = c8
		a5 = da
		goto v
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = m2
	if m2 != 0 {
		a2 = c5
		A = c6
		a3 = c7
		a4 = c8
		a5 = da
		goto v
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	a2 = c5
	A = c6
	a3 = c7
	a4 = c8
	a5 = da
v:
	if a4 == 0 {
		goto w
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < m3 {
		goto w
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = m4
	if m4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
w:
	if a3 == 0 {
		goto x
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < m5 {
		goto x
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = m6
	if m6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
x:
	if a2 == 0 {
		goto y
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < m7 {
		goto y
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = m8
	if m8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
y:
	if a5 == 0 {
		goto z
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < m9 {
		goto z
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = na
	if na != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
z:
	if A != 0 {
		goto bK
	}
	bH = 0
	aH = c
f:
	ne = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ne {
		goto Q
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = nf
	if nf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	m.G0 = b + 32
	return bH
a:
	nd = m.G1
	Fn5700(m, nd+81521, k, nd+3818)
	a = m.M
	bH = 0
	aH = j
	goto f
L:
	nk = *(*int32)(unsafe.Add(a, uint32(db)+152))
	fS = m.T0[nk].(func(*base.Module, int32, int32) int32)(m, db, 0)
	a = m.M
	if fS != 0 {
		c = fS
		goto bv
	}
	fT = 671
	fU = m.G5
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < fV {
		j = fU
		k = fT
		goto a
	}
	fW = m.G5
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV + 1
	j = fW
	k = fT
	goto a
by:
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto R
	}
	nn = m.G22
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.Env.PyErr_GivenExceptionMatches(m, f1, no)
	a = m.M
	if np != 0 {
		goto bL
	}
	j = c
	k = 672
	goto a
R:
	f2 = Fn5703(m, eP)
	a = m.M
	if f2 != 0 {
		B = f2
		goto M
	}
	j = c
	k = 672
	goto a
bL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
bz:
	nt = m.Env.PyObject_GetAttr(m, B, f3)
	a = m.M
	a7 = nt
	goto bA
bB:
	f5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	nu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f7 {
		goto T
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f8
	if f8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	if nu != a7 {
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < f9 {
		n = eQ
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = f9 + 1
	nv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = nv
bM:
	nw = m.G27
	C = m.Env.PyObject_RichCompare(m, n, nw, int32(3))
	a = m.M
	if C == 0 {
		ba = n
		goto g
	}
	nx = m.G18
	if C == nx {
		goto U
	}
	ny = m.G17
	if C == ny {
		goto U
	}
	nz = m.G5
	if C != nz {
		goto bN
	}
U:
	nA = m.G18
	eR = base.B2i32(C == nA)
bO:
	ga = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ga {
		goto V
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gb
	if gb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	if eR < 0 {
		ba = n
		goto g
	}
	if eR == 0 {
		goto bP
	}
	nC = m.G31
	D = m.Env.PyObject_RichCompare(m, n, nC, int32(3))
	a = m.M
	if D == 0 {
		ba = n
		goto g
	}
	nD = m.G18
	if D == nD {
		goto W
	}
	nE = m.G17
	if D == nE {
		goto W
	}
	nF = m.G5
	if D != nF {
		goto bQ
	}
W:
	nG = m.G18
	eS = base.B2i32(D == nG)
bR:
	gc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gc {
		goto X
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gd
	if gd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	if eS < 0 {
		ba = n
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto Y
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if eS == 0 {
		goto b
	}
	gg = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[149])))
	eT = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[195])))
	nJ = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, nI, eT, nJ)
	a = m.M
	if bJ == 0 {
		goto bS
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gh {
		E = bJ
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gh + 1
	E = bJ
Z:
	nN = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[196])))
	nO = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if gn == 0 {
		goto bT
	}
	nP = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, E, gm)
	a = m.M
	F = nP
bU:
	if F != 0 {
		goto bV
	}
	lH = E
	lI = 672
bW:
	b6 = 0
	lJ = lH
	lK = lI
	lL = b6
	lM = b6
	lN = b6
	lO = b6
	lP = b6
bX:
	dN = 0
	lQ = dN
	lR = lJ
	lS = lK
	lT = dN
	lU = lL
	lV = lM
	lW = dN
	lX = lN
	lY = lO
	lZ = lP
	l2 = dN
bY:
	l3 = lQ
	l4 = lR
	l5 = lS
	l6 = lT
	l7 = lU
	l8 = lV
	l9 = 0
	ma = lW
	mb = lX
	mc = lY
	md = lZ
	me = l2
bZ:
	mf = 0
	ag = l3
	ah = l4
	ai = mf
	aj = l5
	ak = l6
	al = l7
	am = l8
	an = l9
	ao = ma
	ap = mb
	aq = mc
	ar = md
	as = mf
	at = me
	goto d
A:
	dM = 0
	if dA == dM {
		bu = dB
		bv = dC
		bw = dD
		bx = dE
		by = dF
		bz = dG
		bA = dH
		bB = dI
		bC = dJ
		bD = dK
		bE = dL
		bF = dM
		bG = dM
		goto i
	}
	bt = dA
	dW = dB
	dX = dC
	dY = dD
	dZ = dE
	d0 = dF
	d1 = dG
	d2 = dH
	d3 = dI
	d4 = dJ
	d5 = dK
	d6 = dL
	d7 = dM
	goto m
j:
	lG = m.G1
	Fn5700(m, lG+81521, dw, lG+3818)
	a = m.M
	c5 = dv
	c6 = 0
	c7 = dx
	c8 = dy
	c9 = d
	da = dz
	goto P
c:
	du = 0
	dv = du
	dw = 681
	dx = du
	dy = du
	dz = du
	goto j
aa:
	dv = g
	dw = lE
	dx = f
	dy = e
	dz = lF
	goto j
ab:
	lE = 709
	lF = 0
	goto aa
ac:
	dt = 0
	d8 = dt
	d9 = lB
	ea = q
	eb = e
	ec = d
	ed = dt
	ee = dt
	ef = lC
	eg = g
	eh = f
	ei = dt
	ej = lD
	goto bF
ad:
	lA = 0
	lB = lz
	lC = lA
	lD = lA
	goto ac
ae:
	lz = 710
	goto ad
af:
	b5 = 0
	au = aa
	av = ly
	aw = jf
	ax = q
	ay = e
	az = d
	aA = b5
	aB = b5
	aC = b5
	aD = g
	aE = f
	aF = b5
	aG = b5
	goto e
ag:
	lx = 0
	lQ = lw
	lR = l
	lS = jV
	lT = lx
	lU = e
	lV = d
	lW = i
	lX = h
	lY = g
	lZ = f
	l2 = lx
	goto bY
ah:
	c5 = g
	c6 = ds
	c7 = f
	c8 = e
	c9 = d
	da = h
	goto P
k:
	lt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if lt <= 1073741823 {
		goto b0
	}
	lu = 0
	c0 = 0
	c1 = lu
	eO = bp
	c2 = bq
	c3 = br
	c4 = lu
	goto u
b:
	gX = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[149])))
	e0 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[191])))
	n5 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, n4, e0, n5)
	a = m.M
	if bM == 0 {
		goto b1
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gY {
		H = bM
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gY + 1
	H = bM
ai:
	n9 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[192])))
	oa = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if g2 == 0 {
		goto b2
	}
	ob = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, H, g1)
	a = m.M
	bb = ob
b3:
	if bb != 0 {
		goto b4
	}
	mg = H
	mh = 677
	goto bC
g:
	if ba == 0 {
		goto b5
	}
	gV = 0
	bo = ba
	bp = 672
	bq = gV
	br = gV
	goto k
bN:
	nB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	eR = nB
	goto bO
bS:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto aj
	}
	nK = m.G22
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_GivenExceptionMatches(m, gk, nL)
	a = m.M
	if nM != 0 {
		goto b6
	}
	j = c
	k = 672
	goto a
bP:
	gi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gi {
		goto b
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gj
	if gj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
bQ:
	nH = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	eS = nH
	goto bR
aj:
	gl = Fn5703(m, eT)
	a = m.M
	if gl != 0 {
		E = gl
		goto Z
	}
	j = c
	k = 672
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bT:
	nQ = m.Env.PyObject_GetAttr(m, E, gm)
	a = m.M
	F = nQ
	goto bU
bV:
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gp {
		goto ak
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gq
	if gq != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	nR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	nS = m.G12
	if nR == nS {
		goto b7
	}
	a8 = 0
	bK = F
	gv = b + 4
	gw = -2147483647
b8:
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	nT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nT
	t = Fn5687(m, bK, gv, gw)
	a = m.M
	if a8 == 0 {
		goto B
	}
	gx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gx {
		goto B
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gy
	if gy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	gz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gz {
		goto al
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gA
	if gA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
al:
	if t != 0 {
		goto b9
	}
	j = c
	k = 672
	goto a
b7:
	eU = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < gr {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = gr + 1
ca:
	gs = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < gs {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = gs + 1
cb:
	gt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gt {
		goto am
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gu
	if gu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
am:
	a8 = eV
	bK = eU
	gv = b
	gw = 2
	goto b8
b9:
	nU = m.G18
	if t == nU {
		goto an
	}
	nV = m.G17
	if t == nV {
		goto an
	}
	nW = m.G5
	if t != nW {
		goto cc
	}
an:
	nX = m.G18
	gC = base.B2i32(t == nX)
cd:
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto ao
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ao:
	if gC != 0 {
		goto b
	}
	dc = 673
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[197])))
	Z = Fn5681(m, nZ)
	a = m.M
	if Z == 0 {
		j = c
		k = dc
		goto a
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	n1 = m.G12
	if n0 == n1 {
		goto ce
	}
	a9 = Z
	dd = 0
	gJ = b + 4
	gK = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	eY = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n3
	aI = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[200])))
	if aI == 0 {
		gR = a9
		gS = dd
		goto cg
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gL {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gL + 1
ch:
	bL = m.Env.PyObject_Vectorcall(m, a9, gJ, gK, aI)
	a = m.M
	Fn5650(m, dd)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gM {
		goto ap
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gN
	if gN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ap:
	gO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gO {
		goto aq
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gP
	if gP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aq:
	if bL != 0 {
		goto ci
	}
	gQ = 0
	gR = gQ
	gS = gQ
cg:
	G = 0
	dA = gR
	dB = gS
	dC = G
	dD = 673
	dE = G
	dF = G
	dG = G
	dH = G
	dI = G
	dJ = G
	dK = G
	dL = G
	goto A
cc:
	gB = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if gB < 0 {
		ba = t
		goto g
	}
	gC = gB
	goto cd
ce:
	eW = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < gF {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = gF + 1
cj:
	gG = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < gG {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = gG + 1
ck:
	gH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gH {
		goto ar
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gI
	if gI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	a9 = eW
	dd = eX
	gJ = b
	gK = 2
	goto cf
ci:
	eZ = 0
	Fn5735(m, bL, eZ, eZ, eZ)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gT {
		j = c
		k = dc
		goto a
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gU
	if gU != 0 {
		j = c
		k = dc
		goto a
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	j = c
	k = dc
	goto a
b5:
	gW = m.G1
	Fn5700(m, gW+81521, 672, gW+3818)
	a = m.M
	bH = 0
	aH = c
	goto f
b1:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto as
	}
	n6 = m.G22
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, gZ, n7)
	a = m.M
	if n8 != 0 {
		goto cl
	}
	j = c
	k = 677
	goto a
as:
	g0 = Fn5703(m, e0)
	a = m.M
	if g0 != 0 {
		H = g0
		goto ai
	}
	j = c
	k = 677
	goto a
cl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
b2:
	oc = m.Env.PyObject_GetAttr(m, H, g1)
	a = m.M
	bb = oc
	goto b3
b4:
	g3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g3 {
		goto at
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g4
	if g4 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	od = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < g5 {
		goto au
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = g6
	if g6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
au:
	if od != bb {
		goto cm
	}
	g7 = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[149])))
	e1 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[201])))
	of = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, oe, e1, of)
	a = m.M
	if bN == 0 {
		goto cn
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g8 {
		I = bN
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = g8 + 1
	I = bN
av:
	ok = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[202])))
	ol = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(ol)+72))
	if hd == 0 {
		goto co
	}
	om = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, I, hc)
	a = m.M
	bO = om
cp:
	if bO != 0 {
		goto cq
	}
	lH = I
	lI = 677
	goto bW
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	oo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	op = m.G31
	hg = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[149])))
	de = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[157])))
	or = *(*int32)(unsafe.Add(a, uint32(de)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, oq, de, or)
	a = m.M
	if oo != op {
		goto cr
	}
	if u == 0 {
		goto cs
	}
	hh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hh {
		L = u
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hh + 1
	L = u
aw:
	oG = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[203])))
	oH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if hG == 0 {
		goto ct
	}
	oI = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, L, hF)
	a = m.M
	N = oI
cu:
	if N != 0 {
		goto cv
	}
	hH = L
cw:
	r = 0
	au = hH
	av = r
	aw = 679
	ax = r
	ay = r
	az = r
	aA = r
	aB = r
	aC = r
	aD = r
	aE = r
	aF = r
	aG = r
	goto e
cm:
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hb = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < hb {
		bP = e2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = hb + 1
	oj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bP = oj
	goto h
cn:
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 == 0 {
		goto ax
	}
	og = m.G22
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	oi = m.Env.PyErr_GivenExceptionMatches(m, g9, oh)
	a = m.M
	if oi != 0 {
		goto cx
	}
	j = c
	k = 677
	goto a
ax:
	ha = Fn5703(m, e1)
	a = m.M
	if ha != 0 {
		I = ha
		goto av
	}
	j = c
	k = 677
	goto a
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ax
co:
	on = m.Env.PyObject_GetAttr(m, I, hc)
	a = m.M
	bO = on
	goto cp
cq:
	he = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < he {
		bP = bO
		goto h
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hf
	if hf != 0 {
		bP = bO
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bP = bO
	goto h
ay:
	oO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oP = m.G31
	hZ = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[149])))
	df = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[157])))
	oR = *(*int32)(unsafe.Add(a, uint32(df)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, oQ, df, oR)
	a = m.M
	if oO != oP {
		goto cy
	}
	if w == 0 {
		goto cz
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h0 {
		O = w
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h0 + 1
	O = w
az:
	oV = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[203])))
	oW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if h4 == 0 {
		goto cA
	}
	oX = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, O, h3)
	a = m.M
	P = oX
cB:
	if P != 0 {
		goto cC
	}
	x = 0
	au = O
	av = x
	aw = 681
	ax = x
	ay = x
	az = d
	aA = x
	aB = x
	aC = x
	aD = x
	aE = x
	aF = x
	aG = x
	goto e
C:
	v = 0
	b7 = v
	b8 = e7
	b9 = v
	ca = 679
	cb = e8
	cc = v
	cd = v
	ce = v
	cf = v
	cg = v
	ch = v
	ci = v
	cj = v
	goto n
aA:
	hY = 0
	e7 = hY
	e8 = hY
	goto C
cv:
	hI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hI {
		goto aB
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hJ
	if hJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aB:
	oK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	oL = m.G12
	if oK == oL {
		goto cD
	}
	hO = b + 4
	aL = 0
	hP = -2147483648
	bd = N
cE:
	oM = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oM
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	oN = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[204])))
	if aM == 0 {
		e7 = aL
		e8 = bd
		goto C
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = hQ + 1
cF:
	hR = m.Env.PyObject_Vectorcall(m, bd, hO, hP, aM)
	a = m.M
	if aL == 0 {
		goto D
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hS {
		goto D
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hT
	if hT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
D:
	hU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hU {
		goto aC
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hV
	if hV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	hW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hW {
		goto aD
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hX
	if hX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aD:
	if hR != 0 {
		d = hR
		goto ay
	}
	goto aA
cr:
	if u == 0 {
		goto cG
	}
	hk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hk {
		J = u
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = hk + 1
	J = u
aE:
	oy = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[193])))
	oz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if ho == 0 {
		goto cH
	}
	oA = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, J, hn)
	a = m.M
	K = oA
cI:
	if K == 0 {
		hH = J
		goto cw
	}
	hp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hp {
		goto aF
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hq
	if hq != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aF:
	oC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	oD = m.G12
	if oC == oD {
		goto cJ
	}
	hv = b + 4
	bc = K
	hw = -2147483648
	aJ = 0
cK:
	oE = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = oE
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	oF = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[204])))
	if aK == 0 {
		e7 = bc
		e8 = aJ
		goto C
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hx {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = hx + 1
cL:
	hy = m.Env.PyObject_Vectorcall(m, bc, hv, hw, aK)
	a = m.M
	if aJ == 0 {
		goto E
	}
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hz {
		goto E
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hA
	if hA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	hB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hB {
		goto aG
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hC
	if hC != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aG:
	hD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hD {
		goto aH
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hE
	if hE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aH:
	if hy == 0 {
		goto aA
	}
	d = hy
	goto ay
cs:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto aI
	}
	os = m.G22
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_GivenExceptionMatches(m, hi, ot)
	a = m.M
	if ou != 0 {
		goto cM
	}
	j = c
	k = 679
	goto a
aI:
	hj = Fn5703(m, de)
	a = m.M
	if hj != 0 {
		L = hj
		goto aw
	}
	j = c
	k = 679
	goto a
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cG:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto aJ
	}
	ov = m.G22
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = m.Env.PyErr_GivenExceptionMatches(m, hl, ow)
	a = m.M
	if ox != 0 {
		goto cN
	}
	j = c
	k = 679
	goto a
aJ:
	hm = Fn5703(m, de)
	a = m.M
	if hm != 0 {
		J = hm
		goto aE
	}
	j = c
	k = 679
	goto a
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
cH:
	oB = m.Env.PyObject_GetAttr(m, J, hn)
	a = m.M
	K = oB
	goto cI
cJ:
	e3 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hr = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < hr {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = hr + 1
cO:
	hs = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < hs {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = hs + 1
cP:
	ht = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aK:
	hv = b
	bc = e3
	hw = 1
	aJ = e4
	goto cK
ct:
	oJ = m.Env.PyObject_GetAttr(m, L, hF)
	a = m.M
	N = oJ
	goto cu
cD:
	e5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < hK {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = hK + 1
cQ:
	hL = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < hL {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = hL + 1
cR:
	hM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hM {
		goto aL
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hN
	if hN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	hO = b
	aL = e6
	hP = 1
	bd = e5
	goto cE
aM:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s != 0 {
		goto cS
	}
	fd = 0
	dv = fd
	dw = 683
	dx = fd
	dy = e
	dz = fd
	goto j
cy:
	if w == 0 {
		goto cT
	}
	ik = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ik {
		Q = w
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ik + 1
	Q = w
aN:
	o4 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[193])))
	o5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	io = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if io == 0 {
		goto cU
	}
	o6 = m.T0[io].(func(*base.Module, int32, int32) int32)(m, Q, in)
	a = m.M
	R = o6
cV:
	if R != 0 {
		goto cW
	}
	dg = 0
	lJ = Q
	lK = 681
	lL = dg
	lM = d
	lN = dg
	lO = dg
	lP = dg
	goto bX
cz:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto cX
	}
	oS = m.G22
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	oU = m.Env.PyErr_GivenExceptionMatches(m, h1, oT)
	a = m.M
	if oU == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cX:
	h2 = Fn5703(m, df)
	a = m.M
	if h2 == 0 {
		goto c
	}
	O = h2
	goto az
cA:
	oY = m.Env.PyObject_GetAttr(m, O, h3)
	a = m.M
	P = oY
	goto cB
cC:
	h5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h5 {
		goto aO
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h6
	if h6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	oZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o0 = m.G12
	if oZ == o0 {
		goto cY
	}
	bQ = P
	be = 0
	ib = b + 4
	ic = -2147483648
cZ:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	ie = Fn5687(m, bQ, ib, ic)
	a = m.M
	if be == id {
		goto F
	}
	ig = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ig {
		goto F
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ih
	if ih != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	ii = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ii {
		goto aP
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ij
	if ij != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aP:
	if ie == 0 {
		goto c
	}
	e = ie
	goto aM
cY:
	e9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < h7 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = h7 + 1
c0:
	h8 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < h8 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = h8 + 1
c1:
	h9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h9 {
		goto aQ
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ia
	if ia != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	bQ = e9
	be = fa
	ib = b
	ic = 1
	goto cZ
cT:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto c2
	}
	o1 = m.G22
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_GivenExceptionMatches(m, il, o2)
	a = m.M
	if o3 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c2:
	im = Fn5703(m, df)
	a = m.M
	if im == 0 {
		goto c
	}
	Q = im
	goto aN
cU:
	o7 = m.Env.PyObject_GetAttr(m, Q, in)
	a = m.M
	R = o7
	goto cV
cW:
	ip = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ip {
		goto aR
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iq
	if iq != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aR:
	o8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	o9 = m.G12
	if o8 == o9 {
		goto c3
	}
	bR = R
	bf = 0
	iv = b + 4
	iw = -2147483648
c4:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ix
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	iy = Fn5687(m, bR, iv, iw)
	a = m.M
	if bf == ix {
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iz {
		goto G
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iA
	if iA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	iB = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iB {
		goto aS
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iC
	if iC != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aS:
	if iy == 0 {
		goto c
	}
	e = iy
	goto aM
c3:
	fb = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < ir {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = ir + 1
c5:
	is = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < is {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = is + 1
c6:
	it = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < it {
		goto aT
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iu
	if iu != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	bR = fb
	bf = fc
	iv = b
	iw = 1
	goto c4
cS:
	fe = 683
	iD = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[205])))
	pb = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[206])))
	pc = m.Env.PyDict_SetItem(m, s, pa, pb)
	a = m.M
	if pc < 0 {
		bo = s
		bp = fe
		bq = e
		br = d
		goto k
	}
	iE = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[175])))
	pe = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[207])))
	pf = m.Env.PyDict_SetItem(m, s, pd, pe)
	a = m.M
	if pf < 0 {
		bo = s
		bp = fe
		bq = e
		br = d
		goto k
	}
	bS = m.G1
	iF = 0
	pg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[208])))
	ph = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[169])))
	pi = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[149])))
	pj = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[209])))
	f = Fn5688(m, bS+857760, iF, pg, c, ph, pi, pj)
	a = m.M
	if f == iF {
		bo = s
		bp = fe
		bq = e
		br = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = s
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bT + 1
	if bT == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bT
	if bT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		iG = 0
		dv = iG
		dw = 700
		dx = f
		dy = e
		dz = iG
		goto j
	}
	iH = 0
	dh = 700
	iI = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[210])))
	pl = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[211])))
	pm = m.Env.PyDict_SetItem(m, o, pk, pl)
	a = m.M
	if pm < iH {
		dP = o
		dQ = dh
		dR = e
		dS = d
		dT = iH
		dU = f
		goto l
	}
	iJ = 0
	iK = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[212])))
	po = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[213])))
	pp = m.Env.PyDict_SetItem(m, o, pn, po)
	a = m.M
	if pp < iJ {
		dP = o
		dQ = dh
		dR = e
		dS = d
		dT = iJ
		dU = f
		goto l
	}
	iL = 0
	iM = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[175])))
	pr = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[214])))
	ps = m.Env.PyDict_SetItem(m, o, pq, pr)
	a = m.M
	if ps < iL {
		dP = o
		dQ = dh
		dR = e
		dS = d
		dT = iL
		dU = f
		goto l
	}
	iN = 0
	bU = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[215])))
	pu = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[169])))
	pv = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[149])))
	pw = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[216])))
	g = Fn5688(m, bU+857776, iN, pt, c, pu, pv, pw)
	a = m.M
	if g == 0 {
		mi = o
		mj = dh
		mk = e
		ml = d
		mm = iN
		mn = 0
		mo = f
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = o
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bV {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bV + 1
	if bV == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bV
	if bV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	iO = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[149])))
	ff = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[157])))
	py = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, px, ff, py)
	a = m.M
	if bW == 0 {
		goto c7
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iP {
		S = bW
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = iP + 1
	S = bW
aU:
	pC = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[217])))
	pD = *(*int32)(unsafe.Add(a, uint32(S)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if iT == 0 {
		goto c8
	}
	pE = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, S, iS)
	a = m.M
	q = pE
c9:
	if q != 0 {
		goto da
	}
	aN = 0
	au = S
	av = aN
	aw = 709
	ax = aN
	ay = e
	az = d
	aA = aN
	aB = aN
	aC = aN
	aD = g
	aE = f
	aF = aN
	aG = aN
	goto e
c7:
	iQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iQ == 0 {
		goto db
	}
	pz = m.G22
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, iQ, pA)
	a = m.M
	if pB == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
db:
	iR = Fn5703(m, ff)
	a = m.M
	if iR == 0 {
		goto ab
	}
	S = iR
	goto aU
c8:
	pF = m.Env.PyObject_GetAttr(m, S, iS)
	a = m.M
	q = pF
	goto c9
da:
	iU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iU {
		goto aV
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iV
	if iV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	iW = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[149])))
	fg = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[157])))
	pH = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, pG, fg, pH)
	a = m.M
	if bX == 0 {
		goto dc
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iX {
		T = bX
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = iX + 1
	T = bX
aW:
	pL = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[188])))
	pM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(pM)+72))
	if i1 == 0 {
		goto dd
	}
	pN = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, T, i0)
	a = m.M
	U = pN
de:
	i2 = 710
	if U != 0 {
		goto df
	}
	lB = i2
	lC = 0
	lD = T
	goto ac
dc:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto dg
	}
	pI = m.G22
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_GivenExceptionMatches(m, iY, pJ)
	a = m.M
	if pK == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dg:
	iZ = Fn5703(m, fg)
	a = m.M
	if iZ == 0 {
		goto ae
	}
	T = iZ
	goto aW
dd:
	pO = m.Env.PyObject_GetAttr(m, T, i0)
	a = m.M
	U = pO
	goto de
df:
	i3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < i3 {
		goto aX
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = i4
	if i4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aX:
	pP = *(*int32)(unsafe.Add(a, uint32(U)+4))
	pQ = m.G12
	if pP == pQ {
		goto dh
	}
	bY = U
	i9 = b + 4
	bg = 0
	ja = -2147483646
di:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	aa = Fn5687(m, bY, i9, ja)
	a = m.M
	if bg == 0 {
		goto J
	}
	jb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jb {
		goto J
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jc
	if jc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
J:
	jd = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jd {
		goto aY
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = je
	if je != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aY:
	if aa == 0 {
		lz = i2
		goto ad
	}
	fj = 0
	jf = 711
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[157])))
	ab = Fn5681(m, pS)
	a = m.M
	if ab == fj {
		ly = fj
		goto af
	}
	pT = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[186])))
	pU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(pU)+72))
	if jh == 0 {
		goto dj
	}
	pV = m.T0[jh].(func(*base.Module, int32, int32) int32)(m, ab, jg)
	a = m.M
	V = pV
dk:
	if V != 0 {
		goto dl
	}
	di = 0
	au = aa
	av = fj
	aw = jf
	ax = q
	ay = e
	az = d
	aA = di
	aB = di
	aC = di
	aD = g
	aE = f
	aF = di
	aG = ab
	goto e
dh:
	fh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(U)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < i5 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = i5 + 1
dm:
	i6 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < i6 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = i6 + 1
dn:
	i7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i7 {
		goto aZ
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i8
	if i8 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aZ:
	bY = fh
	i9 = b
	bg = fi
	ja = 3
	goto di
dj:
	pW = m.Env.PyObject_GetAttr(m, ab, jg)
	a = m.M
	V = pW
	goto dk
dl:
	ji = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ji {
		goto a0
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = jj
	if jj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	pX = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pY = m.G12
	if pX == pY {
		goto do
	}
	bZ = V
	fm = 0
	jo = b + 4
	jp = -2147483647
dp:
	*(*int32)(unsafe.Add(a, uint32(b))) = fm
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pZ
	bh = Fn5687(m, bZ, jo, jp)
	a = m.M
	Fn5650(m, fm)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jq {
		goto a1
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jr
	if jr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
a1:
	if bh != 0 {
		goto dq
	}
	ly = 0
	goto af
do:
	fk = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < jk {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(fl))) = jk + 1
dr:
	jl = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jl {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jl + 1
ds:
	jm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jm {
		goto a2
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jn
	if jn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a2:
	bZ = fk
	fm = fl
	jo = b
	jp = 2
	goto dp
dq:
	p0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	p1 = m.G12
	if p0 == p1 {
		goto dt
	}
	dj = 0
	jw = b + 4
	bi = q
	jx = -2147483648
du:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = dj
	p2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[218])))
	if aO == 0 {
		jH = dj
		jI = aa
		jJ = bi
		jK = bh
		goto dv
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jy {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = jy + 1
dw:
	h = m.Env.PyObject_Vectorcall(m, bi, jw, jx, aO)
	a = m.M
	Fn5650(m, dj)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jz {
		goto a3
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jA
	if jA != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a3:
	jB = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jB {
		goto a4
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jC
	if jC != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a4:
	jD = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jD {
		goto a5
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jE
	if jE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a5:
	jF = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jF {
		goto a6
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jG
	if jG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	if h != 0 {
		goto dx
	}
	dk = 0
	jH = dk
	jI = dk
	jJ = dk
	jK = dk
dv:
	fp = 0
	dA = jH
	dB = jI
	dC = fp
	dD = 709
	dE = jJ
	dF = e
	dG = d
	dH = fp
	dI = jK
	dJ = fp
	dK = g
	dL = f
	goto A
dt:
	fn = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(q)+12))
	js = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < js {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = js + 1
dy:
	jt = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < jt {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = jt + 1
dz:
	ju = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ju {
		goto a7
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jv
	if jv != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a7:
	dj = fo
	jw = b
	bi = fn
	jx = 1
	goto du
dx:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[157])))
	ac = Fn5681(m, p4)
	a = m.M
	if ac == 0 {
		lE = 714
		lF = h
		goto aa
	}
	p5 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[219])))
	p6 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(p6)+72))
	if jM == 0 {
		goto dA
	}
	p7 = m.T0[jM].(func(*base.Module, int32, int32) int32)(m, ac, jL)
	a = m.M
	i = p7
dB:
	if i != 0 {
		goto dC
	}
	jN = 0
	eF = jN
	eG = 714
	eH = e
	eI = d
	eJ = ac
	eK = h
	eL = g
	eM = f
	eN = jN
	goto bI
dA:
	p8 = m.Env.PyObject_GetAttr(m, ac, jL)
	a = m.M
	i = p8
	goto dB
dC:
	jO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jO {
		goto a8
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jP
	if jP != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a8:
	p9 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[157])))
	ad = Fn5681(m, qa)
	a = m.M
	if ad != 0 {
		goto dD
	}
	kD = 715
	kE = 0
dE:
	kF = 0
	ev = kF
	ew = kD
	ex = e
	ey = d
	ez = kE
	eA = i
	eB = h
	eC = g
	eD = f
	eE = kF
	goto bH
dF:
	qH = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[158])))
	qI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qI)+72))
	if kH == 0 {
		goto dG
	}
	qJ = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, af, kG)
	a = m.M
	Y = qJ
dH:
	if Y != 0 {
		goto dI
	}
	kI = 0
	ek = kI
	el = 724
	em = e
	en = d
	eo = p
	ep = i
	eq = h
	er = g
	es = f
	et = kI
	eu = af
	goto bG
dD:
	qb = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[220])))
	qc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(qc)+72))
	if jR == 0 {
		goto dJ
	}
	qd = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, ad, jQ)
	a = m.M
	l = qd
dK:
	if l != 0 {
		goto dL
	}
	jS = 0
	j8 = ad
	j9 = jS
	ka = 715
	kb = jS
dM:
	mp = j8
	mq = j9
	mr = ka
	ms = 0
	mt = e
	mu = d
	mv = i
	mw = h
	mx = g
	my = f
	mz = kb
	goto bE
dJ:
	qe = m.Env.PyObject_GetAttr(m, ad, jQ)
	a = m.M
	l = qe
	goto dK
dN:
	kc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kc {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kc + 1
dO:
	kd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(kd)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(kd))) = h
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	qn = m.G27
	if fv != qn {
		goto dP
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ke {
		bj = aP
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ke + 1
	qo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b1 = qo
K:
	if b1 != 0 {
		bj = b1
		goto a9
	}
	b2 = 0
	ag = b2
	ah = l
	ai = X
	aj = 721
	ak = b2
	al = e
	am = d
	an = b2
	ao = i
	ap = h
	aq = g
	ar = f
	as = b2
	at = b2
	goto d
dL:
	jT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jT {
		goto ba
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jU
	if jU != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	jV = 718
	fq = 0
	qf = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[157])))
	ae = Fn5681(m, qg)
	a = m.M
	if ae == fq {
		lw = fq
		goto ag
	}
	qh = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[188])))
	qi = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if jX == 0 {
		goto dQ
	}
	qj = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, ae, jW)
	a = m.M
	W = qj
dR:
	if W != 0 {
		goto dS
	}
	dl = 0
	ag = fq
	ah = l
	ai = dl
	aj = jV
	ak = dl
	al = e
	am = d
	an = dl
	ao = i
	ap = h
	aq = g
	ar = f
	as = ae
	at = dl
	goto d
dQ:
	qk = m.Env.PyObject_GetAttr(m, ae, jW)
	a = m.M
	W = qk
	goto dR
dS:
	jY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jY {
		goto bb
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jZ
	if jZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bb:
	ql = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qm = m.G12
	if ql == qm {
		goto dT
	}
	j4 = b + 4
	ft = 0
	b0 = W
	j5 = -2147483646
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = ft
	fu = Fn5687(m, b0, j4, j5)
	a = m.M
	Fn5650(m, ft)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < j6 {
		goto bc
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = j7
	if j7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bc:
	dm = 0
	if fu == dm {
		lw = dm
		goto ag
	}
	X = m.Env.PyList_New(m, int32(2))
	a = m.M
	if X != 0 {
		goto dN
	}
	j8 = fu
	j9 = dm
	ka = 716
	kb = l
	goto dM
dT:
	fr = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(W)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < j0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(fs))) = j0 + 1
dV:
	j1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < j1 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = j1 + 1
dW:
	j2 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < j2 {
		goto bd
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = j3
	if j3 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bd:
	j4 = b
	ft = fs
	b0 = fr
	j5 = 3
	goto dU
a9:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[221])))
	bk = m.Env.PyUnicode_Concat(m, qB, bj)
	a = m.M
	if bk != 0 {
		goto dX
	}
	kf = 0
	bt = bj
	dW = dm
	dX = X
	dY = 721
	dZ = kf
	d0 = e
	d1 = d
	d2 = kf
	d3 = i
	d4 = h
	d5 = g
	d6 = f
	d7 = l
	goto m
dP:
	qp = m.G26
	if fv == qp {
		qq = m.G26
		qr = *(*int32)(unsafe.Add(a, uint32(qq)+44))
		qs = m.T0[qr].(func(*base.Module, int32) int32)(m, aP)
		a = m.M
		b1 = qs
		goto K
	}
	qt = m.G10
	if fv == qt {
		qu = m.G10
		qv = *(*int32)(unsafe.Add(a, uint32(qu)+44))
		qw = m.T0[qv].(func(*base.Module, int32) int32)(m, aP)
		a = m.M
		b1 = qw
		goto K
	}
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[222])))
	qz = m.Env.PyObject_Format(m, aP, qy)
	a = m.M
	b1 = qz
	goto K
dX:
	kg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kg {
		goto be
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kh
	if kh != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
be:
	qC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qD = m.G12
	if qC == qD {
		goto dY
	}
	dn = 0
	bl = l
	km = -2147483647
	kn = b | 4
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	ko = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qE
	aQ = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[224])))
	if aQ == 0 {
		ky = dn
		kz = bl
		kA = X
		kB = bk
		goto d0
	}
	kp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kp {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kp + 1
d1:
	p = m.Env.PyObject_Vectorcall(m, bl, kn, km, aQ)
	a = m.M
	Fn5650(m, dn)
	a = m.M
	kq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kq {
		goto bf
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kr
	if kr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bf:
	ks = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ks {
		goto bg
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kt
	if kt != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bg:
	ku = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ku {
		goto bh
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kv
	if kv != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bh:
	kw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kw {
		goto bi
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kx
	if kx != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bi:
	if p != 0 {
		goto d2
	}
	do = 0
	ky = do
	kz = do
	kA = do
	kB = do
d0:
	kC = 0
	b7 = ky
	b8 = kz
	b9 = kA
	ca = 715
	cb = kC
	cc = e
	cd = d
	ce = kC
	cf = i
	cg = h
	ch = g
	ci = f
	cj = kB
	goto n
dY:
	fw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < ki {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = ki + 1
d3:
	kj = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < kj {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = kj + 1
d4:
	kk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kk {
		goto bj
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kl
	if kl != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bj:
	dn = fx
	bl = fw
	km = 2
	kn = b
	goto dZ
d2:
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[157])))
	af = Fn5681(m, qG)
	a = m.M
	if af != 0 {
		goto dF
	}
	kD = 724
	kE = p
	goto dE
dG:
	qK = m.Env.PyObject_GetAttr(m, af, kG)
	a = m.M
	Y = qK
	goto dH
dI:
	kJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kJ {
		goto bk
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kK
	if kK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	qL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	qM = m.G12
	if qL == qM {
		goto d5
	}
	dp = 0
	kP = b | 4
	bm = Y
	kQ = -2147483647
d6:
	qN = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qN
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = dp
	kR = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qO
	aR = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[226])))
	if aR == 0 {
		kY = dp
		kZ = bm
		goto d7
	}
	kS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kS {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = kS + 1
d8:
	y = m.Env.PyObject_Vectorcall(m, bm, kP, kQ, aR)
	a = m.M
	Fn5650(m, dp)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kT {
		goto bl
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kU
	if kU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bl:
	kV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kV {
		goto bm
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kW
	if kW != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bm:
	if y != 0 {
		goto d9
	}
	kX = 0
	kY = kX
	kZ = kX
d7:
	k0 = 0
	dA = kY
	dB = k0
	dC = kZ
	dD = 724
	dE = k0
	dF = e
	dG = d
	dH = p
	dI = i
	dJ = h
	dK = g
	dL = f
	goto A
d5:
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < kL {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = kL + 1
ea:
	kM = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < kM {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = kM + 1
eb:
	kN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kN {
		goto bn
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kO
	if kO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bn:
	dp = fz
	kP = b
	bm = fy
	kQ = 2
	goto d6
d9:
	fA = 725
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		fB = 0
		l3 = fB
		l4 = y
		l5 = fA
		l6 = fB
		l7 = e
		l8 = d
		l9 = p
		ma = i
		mb = h
		mc = g
		md = f
		me = fB
		goto bZ
	}
	dq = 0
	b3 = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[227])))
	qQ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[169])))
	qR = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[149])))
	qS = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[228])))
	fC = Fn5688(m, b3+857792, dq, qP, dq, qQ, qR, qS)
	a = m.M
	if fC == 0 {
		fD = 0
		ag = dq
		ah = y
		ai = z
		aj = fA
		ak = fD
		al = e
		am = d
		an = p
		ao = i
		ap = h
		aq = g
		ar = f
		as = fD
		at = fD
		goto d
	}
	aS = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aS == 0 {
		k1 = 0
		ag = dq
		ah = y
		ai = z
		aj = fA
		ak = k1
		al = e
		am = d
		an = p
		ao = i
		ap = h
		aq = g
		ar = f
		as = k1
		at = fC
		goto d
	}
	qT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	*(*int32)(unsafe.Add(a, uint32(qT))) = fC
	k2 = 0
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[180])))
	qW = m.Env.PyDict_SetItem(m, z, qV, aS)
	a = m.M
	if !(k2 <= qW) {
		bt = aS
		dW = k2
		dX = z
		dY = 725
		dZ = 0
		d0 = e
		d1 = d
		d2 = p
		d3 = i
		d4 = h
		d5 = g
		d6 = f
		d7 = y
		goto m
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < k3 {
		goto bo
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = k4
	if k4 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bo:
	qX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qY = m.G12
	if qX == qY {
		goto ec
	}
	k9 = b | 4
	la = -2147483648
	dr = 0
	bn = i
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	qZ = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[229])))
	if aT == 0 {
		lm = y
		ln = z
		lo = dr
		lp = p
		lq = bn
		goto ee
	}
	lb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lb {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = lb + 1
ef:
	ds = m.Env.PyObject_Vectorcall(m, bn, k9, la, aT)
	a = m.M
	Fn5650(m, dr)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lc {
		goto bp
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ld
	if ld != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bp:
	le = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < le {
		goto bq
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = lf
	if lf != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bq:
	lg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lg {
		goto br
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lh
	if lh != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
br:
	li = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < li {
		goto bs
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lj
	if lj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	lk = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < lk {
		goto bt
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ll
	if ll != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bt:
	if ds != 0 {
		goto eg
	}
	b4 = 0
	lm = b4
	ln = b4
	lo = b4
	lp = b4
	lq = b4
ee:
	lr = 0
	b7 = lr
	b8 = lm
	b9 = ln
	ca = 714
	cb = lo
	cc = e
	cd = d
	ce = lp
	cf = lq
	cg = h
	ch = g
	ci = f
	cj = lr
	goto n
ec:
	fE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < k5 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = k5 + 1
eh:
	k6 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < k6 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = k6 + 1
ei:
	k7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k7 {
		goto bu
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k8
	if k8 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bu:
	k9 = b
	la = 1
	dr = fF
	bn = fE
	goto ed
eg:
	ls = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ls {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ls + 1
	goto ah
b0:
	lv = lt + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lv
	bs = 0
	if lv != 0 {
		c0 = bs
		c1 = bs
		eO = bp
		c2 = bq
		c3 = br
		c4 = bs
		goto u
	}
	mT = bo
	mU = bp
	mV = bq
	mW = br
	mX = bs
	mY = bs
	mZ = bs
	goto bJ
bK:
	nb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nb {
		bH = A
		aH = c
		goto f
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nc
	if nc != 0 {
		bH = A
		aH = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bH = A
	aH = c
	goto f
}
func Fn9122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dV, jk, b, dW, bT, dX, cM, dY, cN, dZ, cO, d0, jl, jm, cP, d1 int32
	var cQ, d2, cR, d3, bU, jn, jo, jp, jq, jr, d4, d5, cS, cT, js, cU int32
	var cV, aJ, aK, jt, ju, jv, jw, d6, q, jx, l, cW, jy, d7, jz, d8 int32
	var jA, jB, p, d9, ea, eb, jC, jD, jE, jF, ec, ed, bd, ee, al, ef int32
	var jG, eg, jH, eh, jI, jJ, C, cX, be, cY, bf, e, ei, jK, jL, bg int32
	var bh, ej, ek, cZ, c0, el, em, U, bV, am, bW, d, en, eo, ep, eq int32
	var er, jM, es, jN, et, jO, jP, an, eu, ev, ew, ex, bX, ey, ez, jQ int32
	var jR, c, eA, eB, jS, eC, jT, c1, jU, bi, eD, eE, jV, jW, jX, jY int32
	var jZ, eF, v, j0, eG, j1, eH, j2, j3, aL, j4, eI, j5, j6, c2, c3 int32
	var eJ, eK, eL, eM, bj, eN, aM, eO, aN, eP, eQ, eR, eS, eT, eU, j7 int32
	var j8, j9, ka, kb, eV, eW, kc, kd, ke, eX, kf, eY, kg, kh, aO, ki int32
	var kj, eZ, e0, kk, e1, kl, c4, km, bk, e2, e3, kn, ko, kp, e4, kq int32
	var c5, kr, bl, e5, e6, ks, kt, ku, c6, V, kv, kw, kx, ky, kz, kA int32
	var kB, e7, kC, e8, w, kD, e9, kE, fa, kF, kG, x, bY, bZ, kH, kI int32
	var kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS, kT, kU, kV, fb, fc, kW int32
	var kX, b0, c7, fd, fe, ff, fg, bm, fh, aP, fi, aQ, fj, fk, fl, fm int32
	var fn, fo, fp, kY, kZ, k0, fq, fr, D, k1, fs, k2, ft, k3, k4, E int32
	var fu, fv, k5, k6, c8, c9, fw, fx, fy, fz, bn, aR, fA, fB, k7, k8 int32
	var k9, la, b1, fC, fD, fE, fF, fG, fH, fI, lb, da, lc, bo, fJ, fK int32
	var ld, le, lf, fL, n, b2, fM, o, fN, lg, fO, lh, li, lj, lk, db int32
	var ll, lm, fP, fQ, ln, dc, ao, fR, lo, fS, fT, fU, lp, lq, dd, de int32
	var fV, fW, lr, aS, W, fX, F, fY, fZ, ap, aT, f0, ls, lt, G, f1 int32
	var f2, f3, lu, lv, f4, f5, f6, b3, lw, f7, df, dg, b4, H, aq, ar int32
	var lx, ly, f8, lz, dh, f9, di, ga, dj, gb, b5, dk, gc, lA, lB, lC int32
	var gd, ge, lD, as, gf, gg, gh, lE, dl, gi, lF, lG, lH, gj, gk, lI int32
	var gl, lJ, gm, lK, lL, at, gn, gp, dm, gq, gr, gs, gt, lM, lN, dn int32
	var do, gu, gv, gw, gx, bp, dp, gy, gz, aU, dq, gA, gB, gC, gD, lO int32
	var lP, lQ, gE, gF, gG, lR, lS, lT, gH, lU, gI, lV, lW, aV, lX, lY int32
	var gJ, gK, gL, gM, lZ, dr, l4, bq, gN, gO, l5, l6, l7, gP, l8, gQ int32
	var l9, gR, ma, mb, aW, mc, md, gS, gT, me, mf, X, mg, gU, mh, gV int32
	var mi, mj, y, gW, gX, mk, ml, b6, ds, gY, gZ, g0, g1, br, g2, dt int32
	var g3, mm, mn, mo, mp, b7, g4, g5, g6, g7, g8, mq, mr, z, bs, s int32
	var g9, ms, ha, mt, hb, mu, mv, Y, hc, hd, mw, he, mx, my, mz, mA int32
	var hf, mB, mC, t, du, dv, dw, hg, hh, au, I, Z, hi, mD, mE, mF int32
	var r, hj, hk, hl, mG, mH, hm, hn, ho, b8, mI, hp, hq, hr, bt, hs int32
	var ht, mJ, mK, mL, b9, dx, hu, hv, hw, hx, hy, dy, bu, hz, aX, hA int32
	var hB, hC, hD, mM, mN, mO, hE, hF, dz, dA, ca, J, av, K, mP, mQ int32
	var hG, mR, dB, hH, dC, hI, dD, hJ, dE, hK, hL, mS, mT, mU, hM, hN int32
	var aw, hO, hP, hQ, mV, dF, hR, mW, mX, mY, ax, ay, az, aA, u, mZ int32
	var hS, m0, hT, m1, m2, k, hU, hV, m3, cb, m4, m5, m6, hW, m7, hX int32
	var hY, m8, m9, na, nb, hZ, h0, nc, h1, h2, nd, h3, ne, h4, nf, h5 int32
	var ng, nh, ni, nj, nk, nl, nm, nn, no, np, dG, nq, h6, nr, h7, h8 int32
	var h9, ns, ia, ib, nt, nu, ic, nv, id, ie, nw, nx, ig, ny, ih, ii int32
	var nz, nA, ij, ik, nB, il, nC, im, nD, in, nE, nF, nG, nH, nI, nJ int32
	var nK, nL, nM, nN, A, dH, bv, nO, dI, dJ, cc, io, aa, nP, nQ, cd int32
	var dK, ip, iq, ir, is, it, iu, iv, bw, aY, ce, iw, ix, iy, iz, iA int32
	var iB, nR, nS, nT, iC, iD, iE, iF, dL, dM, dN, cf, cg, iG, iH, aB int32
	var bx, ch, iI, iJ, L, N, O, P, Q, R, S, T, aZ, a0, a1, a2 int32
	var a3, ci, cj, ck, cl, cm, cn, co, cp, iK, iL, a4, a5, a6, a7, a8 int32
	var a9, ba, ab, ac, ad, ae, af, ag, ah, ai, iM, iN, by, bz, bA, bB int32
	var bC, bD, bE, cq, cr, cs, ct, cu, cv, cw, iO, iP, bF, bG, bH, bI int32
	var bJ, bK, cx, cy, cz, cA, cB, cC, iQ, iR, bb, aj, bc, iS, iT, g int32
	var f, h, i, j, cD, iU, iV, aC, ak, aD, aE, aF, cE, iW, iX, iY int32
	var dO, dP, dQ, dR, dS, bL, bM, bN, bO, bP, iZ, i0, aG, aH, B, aI int32
	var i1, i2, i3, i4, cF, i5, i6, cG, i7, i8, cH, i9, ja, bQ, cI, nU int32
	var nV, nW, cJ, jb, jc, cK, jd, je, cL, jf, jg, jh, bR, bS int32
	var nX, nY int64
	var nZ, n0, ji, dT, n1, jj, dU, n2 float64
	_, _, _, _, _, _, _ = jp, kV, lj, mz, no, nM, nW
	dV = 0
	jk = m.G0
	b = jk - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	dW = m.G1
	nX = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(dW)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nY
	if l3 == dV {
		goto ad
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bT < 0 {
		goto p
	}
	if bT == 0 {
		goto ad
	}
	dX = l1 + l2<<2
	switch l2 {
	case 0:
		goto br
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bU + 27635
	jn = m.G15
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, bU+124861, b+80)
	a = m.M
q:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cK == 0 {
		goto D
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jd {
		goto D
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = je
	if je != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
D:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cL == 0 {
		goto E
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jf {
		goto E
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jg
	if jg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
E:
	jh = m.G1
	Fn8765(m, jh+106539, 3102, jh+3787)
	a = m.M
	bR = 0
	bS = b
r:
	m.G0 = bS + 192
	return bR
p:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cJ == 0 {
		goto q
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jb {
		goto q
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jc
	if jc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 3
	cI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cI + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cI + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cI + 27635
	nU = m.G15
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, cI+124861, b+112)
	a = m.M
	goto p
bu:
	bQ = aK + 2
	goto l
bv:
	bQ = aK + 3
	goto l
bw:
	bQ = l2 + cT
	goto l
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	jy = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[232])))
	jz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(jz)+72))
	if d8 == cW {
		goto bx
	}
	jA = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, l, d7)
	a = m.M
	p = jA
by:
	d9 = 3105
	ea = 0
	if p != 0 {
		goto bz
	}
	eb = 0
	g = eb
	f = b
	h = eb
	i = ea
	j = d9
a:
	cD = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if cD == 0 {
		aC = g
		ak = f
		aD = h
		aE = i
		aF = j
		goto e
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < iU {
		aC = g
		ak = f
		aD = h
		aE = i
		aF = j
		goto e
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = iV
	if iV != 0 {
		aC = g
		ak = f
		aD = h
		aE = i
		aF = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	aC = g
	ak = f
	aD = h
	aE = i
	aF = j
e:
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if cE == 0 {
		goto F
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iW {
		goto F
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iX
	if iX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
F:
	iY = m.G1
	Fn8765(m, iY+106539, aF, iY+3787)
	a = m.M
	dO = 0
	dP = aC
	dQ = ak
	dR = aD
	dS = aE
bA:
	if dS == 0 {
		aG = dO
		aH = dP
		B = dQ
		aI = dR
		goto G
	}
	bL = dO
	bM = dP
	bN = dQ
	bO = dR
	bP = dS
ag:
	iZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iZ {
		aG = bL
		aH = bM
		B = bN
		aI = bO
		goto G
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = i0
	if i0 != 0 {
		aG = bL
		aH = bM
		B = bN
		aI = bO
		goto G
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	aG = bL
	aH = bM
	B = bN
	aI = bO
G:
	if aH == 0 {
		goto H
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i1 {
		goto H
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i2
	if i2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	if aI == 0 {
		goto I
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i3 {
		goto I
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i4
	if i4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
I:
	cF = *(*int32)(unsafe.Add(a, uint32(B)+160))
	if cF == 0 {
		goto J
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < i5 {
		goto J
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = i6
	if i6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
J:
	cG = *(*int32)(unsafe.Add(a, uint32(B)+164))
	if cG == 0 {
		goto K
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < i7 {
		goto K
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = i8
	if i8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
K:
	cH = *(*int32)(unsafe.Add(a, uint32(B)+168))
	if cH == 0 {
		bR = aG
		bS = B
		goto r
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i9 {
		bR = aG
		bS = B
		goto r
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ja
	if ja != 0 {
		bR = aG
		bS = B
		goto r
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	bR = aG
	bS = B
	goto r
ah:
	d4 = 3
	d5 = l2 & d4
	if d5 == d4 {
		cV = l2
		goto bB
	}
	cS = b + 160 + l2<<2
	cT = 0
bC:
	js = *(*int32)(unsafe.Add(a, uint32(cS)))
	if js == 0 {
		goto bw
	}
	cU = cT + 1
	if d5^cU != 3 {
		cS = cS + 4
		cT = cU
		goto bC
	}
	cV = l2 + cU
bB:
	if uint32(l2) < 3 {
		goto s
	}
	aJ = b + 160 + cV<<2
	aK = cV
bD:
	jt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if jt == 0 {
		bQ = aK
		goto l
	}
	ju = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	if ju != 0 {
		goto bE
	}
	bQ = aK + 1
	goto l
br:
	jq = m.G1
	jr = Fn8903(m, l3, dX, b+144, b+160, l2, bT, jq+107328)
	a = m.M
	if jr < 0 {
		goto p
	}
	goto ah
ad:
	if l2 != 3 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = d1 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = d2 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < d3 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = d3 + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cR
	goto s
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)))
	d0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < d0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = d0 + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	jl = m.G1
	jm = Fn8903(m, l3, dX, b+144, b+160, l2, bT, jl+107328)
	a = m.M
	if jm < 0 {
		goto p
	}
	if 2 < uint32(l2) {
		goto s
	}
	goto ah
af:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < dZ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = dZ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	goto ae
bs:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < dY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = dY + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	goto af
bE:
	jv = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	if jv == 0 {
		goto bu
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	if jw == 0 {
		goto bv
	}
	d6 = aK + 4
	if d6 != 3 {
		aJ = aJ + 16
		aK = d6
		goto bD
	}
	goto s
bx:
	jB = m.Env.PyObject_GetAttr(m, l, d7)
	a = m.M
	p = jB
	goto by
bz:
	jC = m.G18
	if p == jC {
		goto ai
	}
	jD = m.G17
	if p == jD {
		goto ai
	}
	jE = m.G5
	if p != jE {
		goto bL
	}
ai:
	jF = m.G18
	ee = base.B2i32(p == jF)
bM:
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if ee != 0 {
		goto bN
	}
	if 1073741823 < al {
		goto aj
	}
	ef = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	jG = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[232])))
	jH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if eh == 0 {
		goto bO
	}
	jI = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, q, eg)
	a = m.M
	C = jI
bP:
	cX = 0
	if C == cX {
		g = cX
		f = b
		h = cX
		i = ea
		j = d9
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		bf = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	if be == 1073741823 {
		bf = C
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be == 0 {
		cY = C
		goto ak
	}
	e = C
al:
	ei = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ei {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ei + 1
bQ:
	jK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jL = m.G12
	if jK == jL {
		goto bR
	}
	U = 0
	bV = b + 148
	am = q
	bW = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jx
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	d = Fn8758(m, am, bV, bW)
	a = m.M
	if U == 0 {
		goto M
	}
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < en {
		goto M
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eo
	if eo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
M:
	ep = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
am:
	er = 0
	if d != 0 {
		goto bS
	}
	g = 0
	f = b
	h = er
	i = e
	j = 3106
	goto a
f:
	iS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iS {
		goto an
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iT
	if iT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
an:
	g = d
	f = b
	h = bb
	i = e
	j = bc
	goto a
ao:
	iQ = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iQ {
		g = cx
		f = cy
		h = cz
		i = cA
		j = cB
		goto a
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iR
	if iR != 0 {
		g = cx
		f = cy
		h = cz
		i = cA
		j = cB
		goto a
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	g = cx
	f = cy
	h = cz
	i = cA
	j = cB
	goto a
t:
	if bK == 0 {
		g = bF
		f = bG
		h = bH
		i = bI
		j = bJ
		goto a
	}
	cx = bF
	cy = bG
	cz = bH
	cA = bI
	cB = bJ
	cC = bK
	goto ao
ap:
	iO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iO {
		bF = cq
		bG = cr
		bH = cs
		bI = ct
		bJ = cv
		bK = cw
		goto t
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iP
	if iP != 0 {
		bF = cq
		bG = cr
		bH = cs
		bI = ct
		bJ = cv
		bK = cw
		goto t
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	bF = cq
	bG = cr
	bH = cs
	bI = ct
	bJ = cv
	bK = cw
	goto t
u:
	if bC == 0 {
		bF = by
		bG = bz
		bH = bA
		bI = bB
		bJ = bD
		bK = bE
		goto t
	}
	cq = by
	cr = bz
	cs = bA
	ct = bB
	cu = bC
	cv = bD
	cw = bE
	goto ap
g:
	iM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iM {
		by = ab
		bz = ac
		bA = ad
		bB = ae
		bC = af
		bD = ag
		bE = ah
		goto u
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iN
	if iN != 0 {
		by = ab
		bz = ac
		bA = ad
		bB = ae
		bC = af
		bD = ag
		bE = ah
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	by = ab
	bz = ac
	bA = ad
	bB = ae
	bC = af
	bD = ag
	bE = ah
	goto u
n:
	if ba == 0 {
		by = a4
		bz = b
		bA = a5
		bB = a6
		bC = a7
		bD = a8
		bE = a9
		goto u
	}
	ab = a4
	ac = b
	ad = a5
	ae = a6
	af = a7
	ag = a8
	ah = a9
	ai = ba
	goto g
aq:
	iK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iK {
		a4 = cj
		a5 = ck
		a6 = cl
		a7 = cm
		a8 = cn
		a9 = co
		ba = cp
		goto n
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iL
	if iL != 0 {
		a4 = cj
		a5 = ck
		a6 = cl
		a7 = cm
		a8 = cn
		a9 = co
		ba = cp
		goto n
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	a4 = cj
	a5 = ck
	a6 = cl
	a7 = cm
	a8 = cn
	a9 = co
	ba = cp
	goto n
h:
	ci = aZ
	cj = d
	ck = a0
	cl = e
	cm = a1
	cn = a2
	co = 0
	cp = a3
	goto aq
b:
	if L != 0 {
		ci = L
		cj = N
		ck = O
		cl = P
		cm = Q
		cn = R
		co = S
		cp = T
		goto aq
	}
	a4 = N
	a5 = O
	a6 = P
	a7 = Q
	a8 = R
	a9 = S
	ba = T
	goto n
bL:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if ec <= ed {
		ee = ed
		goto bM
	}
	bd = 0
	L = p
	N = bd
	O = bd
	P = bd
	Q = bd
	R = 3105
	S = ec
	T = bd
	goto b
m:
	e = bf
	goto al
ak:
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	bf = cY
	goto m
bN:
	if 1073741823 < al {
		bf = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	if al == 1073741823 {
		bf = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		e = p
		goto al
	}
	cY = p
	goto ak
bO:
	jJ = m.Env.PyObject_GetAttr(m, q, eg)
	a = m.M
	C = jJ
	goto bP
bR:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ej {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ej + 1
bT:
	ek = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ek {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ek + 1
bU:
	cZ = 2
	c0 = b + 144
	el = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < el {
		U = bh
		bV = c0
		am = bg
		bW = cZ
		goto L
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = em
	if em != 0 {
		U = bh
		bV = c0
		am = bg
		bW = cZ
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	U = bh
	bV = c0
	am = bg
	bW = cZ
	goto L
bS:
	jM = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[232])))
	jN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jN)+72))
	if et == 0 {
		goto bV
	}
	jO = m.T0[et].(func(*base.Module, int32, int32) int32)(m, q, es)
	a = m.M
	an = jO
bW:
	if an != 0 {
		goto bX
	}
	g = d
	f = b
	h = er
	i = e
	j = 3107
	goto a
bV:
	jP = m.Env.PyObject_GetAttr(m, q, es)
	a = m.M
	an = jP
	goto bW
bX:
	eu = 0
	ev = Fn8953(m, e, an)
	a = m.M
	if !(eu <= ev) {
		bb = eu
		aj = an
		bc = 3107
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ew {
		goto ar
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ex
	if ex != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ar:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if ev == 0 {
		goto bY
	}
	ey = 0
	if bX <= 1073741823 {
		goto bZ
	}
	bL = d
	bM = d
	bN = b
	bO = ey
	bP = e
	goto ag
bY:
	if 1073741823 < bX {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
b0:
	ez = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	c = m.Env.PyObject_VectorcallMethod(m, jR, b+144, int32(-2147483646), int32(0))
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto as
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	if c != 0 {
		goto b1
	}
	g = d
	f = b
	h = 0
	i = e
	j = 3109
	goto a
bZ:
	*(*int32)(unsafe.Add(a, uint32(d))) = bX + 1
	bL = d
	bM = d
	bN = b
	bO = ey
	bP = e
	goto ag
b1:
	jS = m.G5
	if c != jS {
		goto v
	}
	eC = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[235])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[236])))
	jU = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, jT, c1, jU)
	a = m.M
	if bi == 0 {
		goto b2
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < eD {
		v = bi
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = eD + 1
	v = bi
at:
	j0 = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[233])))
	j1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if eH == 0 {
		goto b3
	}
	j2 = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, l, eG)
	a = m.M
	aL = j2
b4:
	j4 = m.G5
	if aL != 0 {
		goto b5
	}
	eI = 0
	aZ = v
	a0 = j4
	a1 = eI
	a2 = 3111
	a3 = eI
	goto h
v:
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(kc)+87)))
	if kd&32 == 0 {
		goto i
	}
	ke = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[233])))
	kf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kf)+72))
	if eY == 0 {
		goto b6
	}
	kg = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, l, eX)
	a = m.M
	aO = kg
b7:
	if aO != 0 {
		goto b8
	}
	g = d
	f = b
	h = c
	i = e
	j = 3113
	goto a
b2:
	eE = m.Env.PyErr_Occurred(m)
	a = m.M
	if eE == 0 {
		goto au
	}
	jV = m.G22
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = m.G5
	jY = m.Env.PyErr_GivenExceptionMatches(m, eE, jW)
	a = m.M
	if jY != 0 {
		goto b9
	}
	g = d
	f = b
	h = jX
	i = e
	j = 3111
	goto a
au:
	jZ = m.G5
	eF = Fn8768(m, c1)
	a = m.M
	if eF != 0 {
		v = eF
		goto at
	}
	g = d
	f = b
	h = jZ
	i = e
	j = 3111
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
b3:
	j3 = m.Env.PyObject_GetAttr(m, l, eG)
	a = m.M
	aL = j3
	goto b4
b5:
	j5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j6 = m.G12
	if j5 == j6 {
		goto ca
	}
	bj = v
	eN = b + 148
	aM = 0
	eO = -2147483647
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	aN = Fn8758(m, bj, eN, eO)
	a = m.M
	if aM == 0 {
		goto N
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eP {
		goto N
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eQ
	if eQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
N:
	eR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eR {
		goto av
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eS
	if eS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
av:
	eT = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eT {
		goto aw
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eU
	if eU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aw:
	j7 = m.G5
	if aN != 0 {
		goto cc
	}
	g = d
	f = b
	h = j7
	i = e
	j = 3111
	goto a
ca:
	c2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < eJ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = eJ + 1
cd:
	eK = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < eK {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = eK + 1
ce:
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	bj = c2
	eN = b + 144
	aM = c3
	eO = 2
	goto cb
cc:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[233])))
	ka = m.Env.PyObject_SetItem(m, d, j9, aN)
	a = m.M
	kb = m.G5
	if !(0 <= ka) {
		bb = kb
		aj = aN
		bc = 3111
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eW
	if eW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto v
w:
	bx = 0
	ch = 3121
	if aB == bx {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = ch
		S = F
		T = bx
		goto b
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iI {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = ch
		S = F
		T = bx
		goto b
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iJ
	if iJ != 0 {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = ch
		S = F
		T = bx
		goto b
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	L = n
	N = d
	O = c
	P = e
	Q = o
	R = ch
	S = F
	T = bx
	goto b
ay:
	iG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iG {
		aB = cf
		goto w
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iH
	if iH != 0 {
		aB = cf
		goto w
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aB = cf
	goto w
az:
	if dN == 0 {
		aB = dM
		goto w
	}
	cf = dM
	cg = dN
	goto ay
O:
	dM = G
	dN = dL
	goto az
i:
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(lR)+87)))
	if lS&2 == 0 {
		goto d
	}
	lT = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[233])))
	lU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if gI == 0 {
		goto cf
	}
	lV = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, l, gH)
	a = m.M
	aV = lV
cg:
	if aV != 0 {
		goto ch
	}
	g = d
	f = b
	h = c
	i = e
	j = 3126
	goto a
b6:
	kh = m.Env.PyObject_GetAttr(m, l, eX)
	a = m.M
	aO = kh
	goto b7
b8:
	ki = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+84))
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eZ {
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e0
	if e0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aA:
	kk = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[235])))
	if kj&33554432 == 0 {
		goto ci
	}
	kl = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[237])))
	km = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, e1, c4, km)
	a = m.M
	if bk == 0 {
		goto cj
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < e2 {
		D = bk
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = e2 + 1
	D = bk
aB:
	k1 = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[238])))
	k2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if ft == 0 {
		goto ck
	}
	k3 = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, D, fs)
	a = m.M
	E = k3
cl:
	if E != 0 {
		goto cm
	}
	cq = d
	cr = b
	cs = c
	ct = e
	cu = D
	cv = 3114
	cw = 0
	goto ap
aC:
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
	goto i
ci:
	kq = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[236])))
	kr = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, e1, c5, kr)
	a = m.M
	if bl == 0 {
		goto cn
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < e5 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = e5 + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	V = bl
cp:
	kv = m.G5
	if c != kv {
		goto cq
	}
	kw = m.G1
	kx = m.G15
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetString(m, ky, kw+62604)
	a = m.M
	kz = m.G5
	g = d
	f = b
	h = kz
	i = e
	j = 3124
	goto a
cj:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 == 0 {
		goto aD
	}
	kn = m.G22
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, e3, ko)
	a = m.M
	if kp != 0 {
		goto cr
	}
	g = d
	f = b
	h = c
	i = e
	j = 3114
	goto a
aD:
	e4 = Fn8768(m, c4)
	a = m.M
	if e4 != 0 {
		D = e4
		goto aB
	}
	g = d
	f = b
	h = c
	i = e
	j = 3114
	goto a
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
P:
	aC = d
	ak = b
	aD = c
	aE = e
	aF = 3124
	goto e
cn:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto aE
	}
	ks = m.G22
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, e6, kt)
	a = m.M
	if ku != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	goto P
aE:
	c6 = Fn8768(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c6
	if c6 == 0 {
		goto P
	}
	V = c6
	goto cp
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
cq:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kB = m.G16
	if kA != kB {
		goto ct
	}
	e7 = m.Env.PyDict_Copy(m, c)
	a = m.M
	if e7 != 0 {
		w = e7
		goto aF
	}
	g = d
	f = b
	h = c
	i = e
	j = 3124
	goto a
aF:
	kD = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[233])))
	kE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kE)+72))
	if fa == 0 {
		goto cu
	}
	kF = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, l, e9)
	a = m.M
	x = kF
cv:
	bY = 3124
	bZ = 0
	if x != 0 {
		goto cw
	}
	ab = d
	ac = b
	ad = c
	ae = e
	af = bZ
	ag = bY
	ah = 0
	ai = w
	goto g
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	kC = m.G16
	e8 = Fn8758(m, kC, b+148, -2147483647)
	a = m.M
	if e8 != 0 {
		w = e8
		goto aF
	}
	g = d
	f = b
	h = c
	i = e
	j = 3124
	goto a
cu:
	kG = m.Env.PyObject_GetAttr(m, l, e9)
	a = m.M
	x = kG
	goto cv
cw:
	kH = m.G5
	if x == kH {
		kI = m.G1
		kJ = m.G15
		kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
		m.Env.PyErr_SetString(m, kK, kI+62604)
		a = m.M
		kL = m.G5
		ab = d
		ac = b
		ad = c
		ae = e
		af = bZ
		ag = bY
		ah = kL
		ai = w
		goto g
	}
	kM = m.Env.PyDict_Update(m, w, x)
	a = m.M
	if -1 < kM {
		goto cx
	}
	kN = m.G4
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_ExceptionMatches(m, kO)
	a = m.M
	if kP == 0 {
		ab = d
		ac = b
		ad = c
		ae = e
		af = bZ
		ag = bY
		ah = x
		ai = w
		goto g
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kR
	kS = m.G1
	kT = m.G15
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	kV = m.Env.PyErr_Format(m, kU, kS+55495, b+48)
	a = m.M
	ab = d
	ac = b
	ad = c
	ae = e
	af = bZ
	ag = bY
	ah = x
	ai = w
	goto g
cx:
	fb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fb {
		goto aG
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fc
	if fc != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aG:
	kW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kX = m.G12
	if kW == kX {
		goto cy
	}
	bm = V
	fh = b + 148
	aP = 0
	fi = -2147483647
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	aQ = Fn8758(m, bm, fh, fi)
	a = m.M
	if aP == 0 {
		goto Q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fj {
		goto Q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fk
	if fk != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
Q:
	fl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fl {
		goto aH
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fm
	if fm != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	fn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fn {
		goto aI
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fo
	if fo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aI:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	if aQ == fp {
		goto P
	}
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[233])))
	k0 = m.Env.PyObject_SetItem(m, d, kZ, aQ)
	a = m.M
	if 0 <= k0 {
		goto cA
	}
	bb = c
	aj = aQ
	bc = 3124
	goto f
cy:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < fd {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = fd + 1
cB:
	fe = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fe {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = fe + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b0
	ff = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ff {
		goto aJ
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fg
	if fg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	bm = b0
	fh = b + 144
	aP = c7
	fi = 2
	goto cz
cA:
	fq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fq {
		goto i
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fr
	if fr != 0 {
		goto i
	}
	gG = aQ
	goto aC
ck:
	k4 = m.Env.PyObject_GetAttr(m, D, fs)
	a = m.M
	E = k4
	goto cl
cm:
	fu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fu {
		goto aK
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fv
	if fv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aK:
	k5 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	k6 = m.G12
	if k5 == k6 {
		goto cD
	}
	bn = E
	aR = 0
	fA = b + 148
	fB = -2147483646
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	k7 = m.G61
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k8
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = la
	b1 = Fn8758(m, bn, fA, fB)
	a = m.M
	if aR == 0 {
		goto R
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fC {
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fD
	if fD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
R:
	fE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fE {
		goto aL
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fF
	if fF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aL:
	if b1 != 0 {
		goto cF
	}
	g = d
	f = b
	h = c
	i = e
	j = 3114
	goto a
cD:
	c8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fw {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fw + 1
cG:
	fx = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fx {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fx + 1
cH:
	fy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fy {
		goto aM
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fz
	if fz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aM:
	bn = c8
	aR = c9
	fA = b + 144
	fB = 3
	goto cE
cF:
	fG = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fG {
		goto aN
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fH
	if fH != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aN:
	fI = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[235])))
	da = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[236])))
	lc = *(*int32)(unsafe.Add(a, uint32(da)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lb, da, lc)
	a = m.M
	if bo == 0 {
		goto cI
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fJ {
		n = bo
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fJ + 1
	n = bo
aO:
	b2 = 3121
	fM = 0
	o = m.Env.PyList_New(m, fM)
	a = m.M
	if o != 0 {
		goto cJ
	}
	aZ = n
	a0 = c
	a1 = 0
	a2 = b2
	a3 = fM
	goto h
cI:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto aP
	}
	ld = m.G22
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_GivenExceptionMatches(m, fK, le)
	a = m.M
	if lf != 0 {
		goto cK
	}
	g = d
	f = b
	h = c
	i = e
	j = 3120
	goto a
aP:
	fL = Fn8768(m, da)
	a = m.M
	if fL != 0 {
		n = fL
		goto aO
	}
	g = d
	f = b
	h = c
	i = e
	j = 3120
	goto a
cK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
cJ:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fN
	lg = m.G5
	if c == lg {
		fO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = fO + 23007
		lh = m.G4
		li = *(*int32)(unsafe.Add(a, uint32(lh)))
		lj = m.Env.PyErr_Format(m, li, fO+125025, b+64)
		a = m.M
		lk = m.G5
		aZ = n
		a0 = lk
		a1 = o
		a2 = b2
		a3 = fN
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ll = m.G16
	lm = m.G1
	if db == ll {
		goto cL
	}
	fP = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[240])))
	fQ = m.G35
	ln = base.B2i32(db == fQ)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ln
	if db == fQ {
		goto aQ
	}
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dc
	if fP == dc {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ao = m.Env.PyObject_VectorcallMethod(m, fP, b+144, int32(-2147483647), int32(0))
	a = m.M
	if ao != 0 {
		goto cN
	}
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fR
	aZ = n
	a0 = c
	a1 = o
	a2 = b2
	a3 = fR
	goto h
aR:
	fY = 0
	fZ = fX
	ap = fY
	aT = fY
cO:
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f0
	ls = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lt = Fn8923(m, F, ls, b+188, f0, b+176, fZ)
	a = m.M
	switch lt + 1 {
	case 0:
		dM = ap
		dN = aT
		goto az
	case 1:
		goto cP
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ap == 0 {
		goto S
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f1 {
		goto S
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f2
	if f2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lu = m.G14
	if f3 == lu {
		goto cQ
	}
	lv = m.G13
	if f3 != lv {
		goto cR
	}
cQ:
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f5 {
		df = G
		dg = f4
		b4 = f4
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = f5 + 1
	f6 = 0
	df = G
	dg = f6
	b4 = f6
aS:
	H = df
	aq = dg
	ar = aT
cS:
	if b4 != 0 {
		goto cT
	}
	lx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ly = m.G14
	f8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if lx != ly {
		goto cU
	}
	if f8 <= aq {
		goto x
	}
	lz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(lz+aq<<2)))
	f9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if f9 < 1073741824 {
		dj = dh
		gb = f9
		goto aT
	}
	b5 = dh
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b5
	as = b5
	gf = aq + 1
cV:
	if ar == 0 {
		goto T
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gg {
		goto T
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gh
	if gh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	lE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if lE <= dl {
		goto cW
	}
	gi = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gi {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gi + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dl + 1
	lF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(lF+dl<<2))) = as
cY:
	lH = *(*int32)(unsafe.Add(a, uint32(b)+176))
	H = lH
	aq = gf
	ar = as
	goto cS
aV:
	fX = 0
	F = ao
	goto aR
j:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = W
	if W != 0 {
		fX = aS
		F = W
		goto aR
	}
	aZ = n
	a0 = c
	a1 = o
	a2 = b2
	a3 = 0
	goto h
cM:
	lr = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aS = dc
	W = lr
	goto j
cN:
	fU = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	lp = m.G13
	if fU == lp {
		goto aV
	}
	lq = m.G14
	if fU == lq {
		goto aV
	}
	dd = m.Env.PyObject_GetIter(m, ao)
	a = m.M
	de = 0
	fV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fV {
		aS = de
		W = dd
		goto j
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fW
	if fW != 0 {
		aS = de
		W = dd
		goto j
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aS = de
	W = dd
	goto j
aQ:
	lo = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lo
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fS {
		aS = 1
		W = c
		goto j
	}
	fT = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = fS + fT
	aS = fT
	W = c
	goto j
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 1
	goto aQ
cP:
	gj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gj {
		goto aW
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gk
	if gk != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aW:
	Fn8733(m, aT)
	a = m.M
	Fn8733(m, ap)
	a = m.M
	lI = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[233])))
	lJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if gm == 0 {
		goto cZ
	}
	lK = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, l, gl)
	a = m.M
	at = lK
c0:
	gn = 0
	gp = 3121
	if at != 0 {
		goto c1
	}
	L = n
	N = d
	O = c
	P = e
	Q = o
	R = gp
	S = 0
	T = gn
	goto b
cR:
	b3 = m.Env.PyObject_GetIter(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b3
	if b3 == 0 {
		dL = aT
		goto O
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(lw)+112))
	if f7 == 0 {
		dL = aT
		goto O
	}
	df = b3
	dg = -1
	b4 = f7
	goto aS
x:
	gd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gd {
		goto aX
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ge
	if ge != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aX:
	lD = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fZ = lD
	ap = G
	aT = ar
	goto cO
cT:
	dk = m.T0[b4].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dk
	if dk != 0 {
		as = dk
		gf = aq
		goto cV
	}
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto x
	}
	lA = m.G25
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = Fn8789(m, gc, lB)
	a = m.M
	if lC == 0 {
		dL = ar
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aT:
	*(*int32)(unsafe.Add(a, uint32(dj))) = gb + 1
	b5 = dj
	goto aU
cU:
	if f8 <= aq {
		goto x
	}
	di = *(*int32)(unsafe.Add(a, uint32(H+aq<<2+16)))
	ga = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ga {
		b5 = di
		goto aU
	}
	dj = di
	gb = ga
	goto aT
cW:
	lG = m.Env.PyList_Append(m, o, as)
	a = m.M
	if lG == 0 {
		goto cY
	}
	cf = G
	cg = as
	goto ay
cZ:
	lL = m.Env.PyObject_GetAttr(m, l, gl)
	a = m.M
	at = lL
	goto c0
c1:
	dm = m.Env.PyNumber_Add(m, o, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dm
	if dm == 0 {
		L = n
		N = d
		O = c
		P = e
		Q = o
		R = gp
		S = at
		T = gn
		goto b
	}
	gq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gq {
		goto aY
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gr
	if gr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	gs = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gs {
		goto aZ
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gt
	if gt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aZ:
	lM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lN = m.G12
	if lM == lN {
		goto c2
	}
	bp = n
	dp = 0
	gy = -2147483647
	gz = b + 148
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dp
	aU = Fn8758(m, bp, gz, gy)
	a = m.M
	Fn8733(m, dp)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gA = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gA {
		goto a0
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = gB
	if gB != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gC {
		goto a1
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gD
	if gD != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a1:
	if aU != 0 {
		goto c4
	}
	g = d
	f = b
	h = c
	i = e
	j = 3120
	goto a
c2:
	dn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	do = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < gu {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = gu + 1
c5:
	gv = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gv + 1
c6:
	gw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gw {
		goto a2
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gx
	if gx != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a2:
	bp = dn
	dp = do
	gy = 2
	gz = b + 144
	goto c3
c4:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[233])))
	lQ = m.Env.PyObject_SetItem(m, d, lP, aU)
	a = m.M
	if !(0 <= lQ) {
		bb = c
		aj = aU
		bc = 3120
		goto f
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gE {
		goto i
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gF
	if gF != 0 {
		goto i
	}
	gG = aU
	goto aC
o:
	aZ = k
	a0 = c
	a1 = 0
	a2 = 3127
	a3 = u
	goto h
d:
	iF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iF {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iF + 1
c7:
	dO = d
	dP = d
	dQ = b
	dR = c
	dS = e
	goto bA
cf:
	lW = m.Env.PyObject_GetAttr(m, l, gH)
	a = m.M
	aV = lW
	goto cg
ch:
	lX = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+84))
	gJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a3:
	if lY&33554432 == 0 {
		goto c8
	}
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gL
	gM = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[235])))
	dr = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[236])))
	l4 = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, dr, l4)
	a = m.M
	if bq == gL {
		goto c9
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gN {
		u = bq
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gN + 1
	u = bq
a4:
	mZ = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[233])))
	m0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(m0)+72))
	if hT == 0 {
		goto da
	}
	m1 = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, l, hS)
	a = m.M
	k = m1
db:
	if k != 0 {
		goto dc
	}
	hU = 0
	ab = d
	ac = b
	ad = c
	ae = e
	af = hU
	ag = 3127
	ah = hU
	ai = u
	goto g
a5:
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
	goto d
c8:
	l8 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[233])))
	l9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if gR == 0 {
		goto dd
	}
	ma = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, l, gQ)
	a = m.M
	aW = ma
de:
	if aW != 0 {
		goto df
	}
	g = d
	f = b
	h = c
	i = e
	j = 3128
	goto a
c9:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto a6
	}
	l5 = m.G22
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, gO, l6)
	a = m.M
	if l7 != 0 {
		goto dg
	}
	g = d
	f = b
	h = c
	i = e
	j = 3127
	goto a
a6:
	gP = Fn8768(m, dr)
	a = m.M
	if gP != 0 {
		u = gP
		goto a4
	}
	g = d
	f = b
	h = c
	i = e
	j = 3127
	goto a
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
dd:
	mb = m.Env.PyObject_GetAttr(m, l, gQ)
	a = m.M
	aW = mb
	goto de
df:
	mc = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+84))
	gS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gS {
		goto a7
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gT
	if gT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a7:
	if md&536870912 == 0 {
		goto d
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[237])))
	X = Fn8752(m, mf)
	a = m.M
	if X == 0 {
		g = d
		f = b
		h = c
		i = e
		j = 3129
		goto a
	}
	mg = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[238])))
	mh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if gV == 0 {
		goto dh
	}
	mi = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, X, gU)
	a = m.M
	y = mi
di:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = y
	if y != 0 {
		goto dj
	}
	cx = d
	cy = b
	cz = c
	cA = e
	cB = 3129
	cC = X
	goto ao
dh:
	mj = m.Env.PyObject_GetAttr(m, X, gU)
	a = m.M
	y = mj
	goto di
dj:
	gW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gW {
		goto a8
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gX
	if gX != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a8:
	mk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ml = m.G12
	if mk == ml {
		goto dk
	}
	br = y
	g2 = b + 148
	dt = 0
	g3 = -2147483646
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	mm = m.G61
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mn
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mp
	b7 = Fn8758(m, br, g2, g3)
	a = m.M
	Fn8733(m, dt)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < g4 {
		goto a9
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = g5
	if g5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if b7 != 0 {
		goto dm
	}
	aC = d
	ak = b
	aD = c
	aE = e
	aF = 3129
	goto e
dk:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gY {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gY + 1
dn:
	gZ = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gZ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gZ + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	g0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g0 {
		goto ba
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g1
	if g1 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ba:
	br = b6
	g2 = b + 144
	dt = ds
	g3 = 3
	goto dl
dm:
	g6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < g6 {
		goto bb
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = g7
	if g7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bb:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = g8
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[236])))
	z = Fn8752(m, mr)
	a = m.M
	if z == 0 {
		aC = d
		ak = b
		aD = c
		aE = e
		aF = 3135
		goto e
	}
	bs = 0
	s = m.Env.PyList_New(m, bs)
	a = m.M
	if s == bs {
		ax = bs
		ay = bs
		az = g8
		aA = bs
		goto k
	}
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g9
	ms = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[233])))
	mt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if hb == g9 {
		goto dp
	}
	mu = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, l, ha)
	a = m.M
	Y = mu
dq:
	hc = 0
	if Y != 0 {
		goto dr
	}
	hd = 0
	du = hc
	dv = hd
	dw = hd
bc:
	ax = du
	ay = 0
	az = dv
	aA = dw
k:
	Fn8733(m, aA)
	a = m.M
	Fn8733(m, ay)
	a = m.M
	L = ax
	N = d
	O = c
	P = e
	Q = az
	R = 3136
	S = s
	T = z
	goto b
dp:
	mv = m.Env.PyObject_GetAttr(m, l, ha)
	a = m.M
	Y = mv
	goto dq
ds:
	hg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hg {
		goto bd
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hh
	if hh != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bd:
	au = 0
	I = au
	Z = au
U:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hi
	mD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mF = Fn8923(m, t, mD, b+184, hi, b+172, mE)
	a = m.M
	switch mF + 1 {
	case 0:
		ax = t
		ay = I
		az = au
		aA = Z
		goto k
	case 1:
		goto dt
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if I == 0 {
		goto V
	}
	hj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hj {
		goto V
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hk
	if hk != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	hl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mG = m.G14
	if hl == mG {
		goto du
	}
	mH = m.G13
	if hl != mH {
		goto dv
	}
du:
	hm = 0
	hn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hn {
		dz = r
		dA = hm
		ca = hm
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hn + 1
	ho = 0
	dz = r
	dA = ho
	ca = ho
be:
	J = dz
	av = dA
	K = Z
dw:
	if ca != 0 {
		goto dx
	}
	mP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	mQ = m.G14
	hG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if mP != mQ {
		goto dy
	}
	if hG <= av {
		goto y
	}
	mR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(mR+av<<2)))
	hH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if hH < 1073741824 {
		dD = dB
		hJ = hH
		goto bf
	}
	dE = dB
bg:
	aw = dE
	hO = av + 1
dz:
	if K == 0 {
		goto W
	}
	hP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hP {
		goto W
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hQ
	if hQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
W:
	mV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if mV <= dF {
		goto dA
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hR {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hR + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dF + 1
	mW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(mW+dF<<2))) = aw
dC:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	J = mY
	av = hO
	K = aw
	goto dw
dr:
	mw = m.G5
	if Y == mw {
		he = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = he + 23007
		mx = m.G4
		my = *(*int32)(unsafe.Add(a, uint32(mx)))
		mz = m.Env.PyErr_Format(m, my, he+125025, b)
		a = m.M
		mA = m.G5
		du = hc
		dv = mA
		dw = 0
		goto bc
	}
	hf = 0
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[240])))
	t = Fn8925(m, Y, hf, mC, b+188, b+180)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	if t != 0 {
		goto ds
	}
	du = 0
	dv = Y
	dw = hf
	goto bc
dt:
	hq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hq {
		goto bh
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hr
	if hr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bh:
	Fn8733(m, Z)
	a = m.M
	Fn8733(m, I)
	a = m.M
	bt = m.Env.PyNumber_Add(m, c, s)
	a = m.M
	if bt != 0 {
		goto dD
	}
	a4 = d
	a5 = c
	a6 = e
	a7 = 0
	a8 = 3136
	a9 = s
	ba = z
	goto n
dv:
	b8 = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	if b8 == 0 {
		ax = t
		ay = r
		az = au
		aA = Z
		goto k
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(mI)+112))
	if hp != 0 {
		dz = b8
		dA = -1
		ca = hp
		goto be
	}
	ax = t
	ay = r
	az = au
	aA = Z
	goto k
dD:
	hs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hs {
		goto bi
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ht
	if ht != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bi:
	mJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mK = m.G12
	if mJ == mK {
		goto dE
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hy = -2147483647
	dy = mL
	bu = z
	hz = b + 148
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
	aX = Fn8758(m, bu, hz, hy)
	a = m.M
	Fn8733(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hA {
		goto bj
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hB
	if hB != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bj:
	hC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hC {
		goto bk
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hD
	if hD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bk:
	if aX != 0 {
		goto dG
	}
	g = d
	f = b
	h = c
	i = e
	j = 3135
	goto a
dE:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b9
	dx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < hu {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = hu + 1
dH:
	hv = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hv {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hv + 1
dI:
	hw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hw {
		goto bl
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hx
	if hx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bl:
	hy = 2
	dy = b9
	bu = dx
	hz = b + 144
	goto dF
dG:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[233])))
	mO = m.Env.PyObject_SetItem(m, d, mN, aX)
	a = m.M
	if !(0 <= mO) {
		bb = c
		aj = aX
		bc = 3135
		goto f
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hE {
		goto d
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = hF
	if hF != 0 {
		goto d
	}
	iE = aX
	goto a5
y:
	hM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hM {
		I = r
		Z = K
		goto U
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hN
	if hN != 0 {
		I = r
		Z = K
		goto U
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	I = r
	Z = K
	goto U
dx:
	hK = m.T0[ca].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if hK != 0 {
		aw = hK
		hO = av
		goto dz
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto y
	}
	mS = m.G25
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = Fn8789(m, hL, mT)
	a = m.M
	if mU != 0 {
		goto dJ
	}
	ax = t
	ay = r
	az = au
	aA = K
	goto k
bf:
	*(*int32)(unsafe.Add(a, uint32(dD))) = hJ + 1
	dE = dD
	goto bg
dy:
	if hG <= av {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(J+av<<2+16)))
	hI = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < hI {
		dE = dC
		goto bg
	}
	dD = dC
	hJ = hI
	goto bf
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
dA:
	mX = m.Env.PyList_Append(m, s, aw)
	a = m.M
	if mX == 0 {
		goto dC
	}
	ax = t
	ay = r
	az = au
	aA = aw
	goto k
da:
	m2 = m.Env.PyObject_GetAttr(m, l, hS)
	a = m.M
	k = m2
	goto db
dc:
	hV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m3 = m.G10
	if hV != m3 {
		goto dK
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m4 = m.G10
	if cb != m4 {
		goto dL
	}
	nZ = *(*float64)(unsafe.Add(a, uint32(k)+8))
	n0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m5 = m.Env.PyFloat_FromDouble(m, base.F64_add(nZ, n0))
	a = m.M
	A = m5
c:
	if A == 0 {
		goto o
	}
	bv = A
z:
	nO = *(*int32)(unsafe.Add(a, uint32(k)))
	dJ = nO
	cc = bv
dM:
	if 1073741823 < dJ {
		aa = cc
		goto A
	}
	io = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = io
	if io != 0 {
		aa = cc
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aa = cc
A:
	nP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nQ = m.G12
	if nP == nQ {
		goto dN
	}
	it = 0
	iu = b + 148
	iv = -2147483647
	bw = u
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = it
	aY = Fn8758(m, bw, iu, iv)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ce == 0 {
		goto X
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iw {
		goto X
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ix
	if ix != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iy {
		goto bm
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iz
	if iz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bm:
	iA = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iA {
		goto bn
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iB
	if iB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bn:
	if aY != 0 {
		goto dP
	}
	g = d
	f = b
	h = c
	i = e
	j = 3127
	goto a
bo:
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	dJ = dI
	cc = k
	goto dM
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
	bv = c
	goto z
dK:
	np = m.G26
	if hV != np {
		goto dQ
	}
	dG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nq = m.G26
	if dG != nq {
		goto dR
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(h6) {
		goto dS
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h7 = nr * (1 - h6&3)
	if h7 != 0 {
		goto dT
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if h8 <= 1073741823 {
		goto dU
	}
	aa = k
	goto A
dL:
	m6 = m.G26
	if cb != m6 {
		goto dV
	}
	hW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(hW) {
		goto dW
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hX = m7 * (1 - hW&3)
	if hX != 0 {
		goto dX
	}
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	if hY < 1073741824 {
		dH = hY
		goto Y
	}
	bv = c
	goto z
dV:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+87)))
	if na&1 == 0 {
		goto Z
	}
	nb = m.G10
	hZ = *(*int32)(unsafe.Add(a, uint32(nb)+48))
	if hZ == 0 {
		goto Z
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if h0 == 0 {
		goto Z
	}
	nc = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	A = nc
	goto c
aa:
	n1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	m9 = m.Env.PyFloat_FromDouble(m, base.F64_add(dT, n1))
	a = m.M
	A = m9
	goto c
dX:
	dT = base.F64_convert_i32_s(hX)
	goto aa
dW:
	ji = m.Env.PyLong_AsDouble(m, k)
	a = m.M
	if base.F64_ne(ji, float64(-1)) != 0 {
		dT = ji
		goto aa
	}
	m8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m8 == 0 {
		dT = float64(-1)
		goto aa
	}
	goto o
Z:
	h1 = *(*int32)(unsafe.Add(a, uint32(cb)+48))
	if h1 == 0 {
		goto B
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if h2 == 0 {
		goto B
	}
	nd = m.G33
	h3 = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	if nd != h3 {
		A = h3
		goto c
	}
	ne = m.G33
	h4 = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < h4 {
		goto B
	}
	nf = m.G33
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(nf))) = h5
	if h5 != 0 {
		goto B
	}
	ng = m.G33
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 43
	nh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+12))
	nj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ni
	nl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 144
	nm = m.G15
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_Format(m, nn, nl+125165, b+16)
	a = m.M
	goto o
dQ:
	nN = m.Env.PyNumber_Add(m, c, k)
	a = m.M
	A = nN
	goto c
ab:
	ij = *(*int32)(unsafe.Add(a, uint32(dG)+48))
	if ij == 0 {
		goto C
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik == 0 {
		goto C
	}
	nB = m.G33
	il = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	if nB != il {
		A = il
		goto c
	}
	nC = m.G33
	im = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < im {
		goto C
	}
	nD = m.G33
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = in
	if in != 0 {
		goto C
	}
	nE = m.G33
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 43
	nF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+12))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nG
	nJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 144
	nK = m.G15
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = m.Env.PyErr_Format(m, nL, nJ+125165, b+32)
	a = m.M
	goto o
dR:
	nx = m.G10
	if dG != nx {
		goto ab
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ig) {
		goto dY
	}
	ny = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ih = ny * (1 - ig&3)
	if ih != 0 {
		goto dZ
	}
	ii = *(*int32)(unsafe.Add(a, uint32(k)))
	if ii <= 1073741823 {
		goto d0
	}
	aa = k
	goto A
bp:
	nv = m.G26
	id = *(*int32)(unsafe.Add(a, uint32(nv)+48))
	if id == 0 {
		goto ab
	}
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	if ie == 0 {
		goto ab
	}
	nw = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	A = nw
	goto c
dS:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if nu&1 == 0 {
		goto bp
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)))
	if ic < 1073741824 {
		dH = ic
		goto Y
	}
	bv = c
	goto z
dT:
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(h9) {
		goto bp
	}
	ns = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ia = ns * (1 - h9&3)
	if ia != 0 {
		goto d1
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ib {
		bv = c
		goto z
	}
	dH = ib
	goto Y
dU:
	dI = h8 + 1
	goto bo
d1:
	nt = m.Env.PyLong_FromSsize_t(m, ia+h7)
	a = m.M
	A = nt
	goto c
ac:
	n2 = *(*float64)(unsafe.Add(a, uint32(k)+8))
	nA = m.Env.PyFloat_FromDouble(m, base.F64_add(dU, n2))
	a = m.M
	A = nA
	goto c
dZ:
	dU = base.F64_convert_i32_s(ih)
	goto ac
dY:
	jj = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(jj, float64(-1)) != 0 {
		dU = jj
		goto ac
	}
	nz = m.Env.PyErr_Occurred(m)
	a = m.M
	if nz != 0 {
		goto o
	}
	dU = float64(-1)
	goto ac
d0:
	dI = ii + 1
	goto bo
dN:
	cd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cd
	dK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ip {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ip + 1
d2:
	iq = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iq {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iq + 1
d3:
	ir = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ir {
		goto bq
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = is
	if is != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bq:
	it = cd
	iu = b + 144
	iv = 2
	bw = dK
	goto dO
dP:
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[233])))
	nT = m.Env.PyObject_SetItem(m, d, nS, aY)
	a = m.M
	if !(0 <= nT) {
		bb = c
		aj = aY
		bc = 3127
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iC {
		goto d
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iD
	if iD != 0 {
		goto d
	}
	iE = aY
	goto a5
}
