//go:build !arm64 && !amd64

package p54

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p53"
	"unsafe"
)

func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b5, b, b6, aj, ak, at, b7, b8, p, S, b9, ca, cb, T, au int32
	var d, av, aw, cc, cd, A, ax, U, ce, cf, cg, ay, az, aA, ch, ci int32
	var e, G, aB, aC, aD, cj, ck, V, q, aE, aF, aG, aH, aI, cl, aJ int32
	var al, aK, cm, aL, aM, H, r, I, aN, aO, c, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, cn, aX, co, aY, cp, cq, h, am, j, aZ, cr, cs, ct int32
	var a0, cu, cv, cw, cx, a1, cy, a2, an, cz, cA, a3, cB, cC, cD, cE int32
	var J, a4, W, a5, a6, a7, a8, a9, ba, cF, bb, cG, bc, cH, cI, f int32
	var g, bd, be, cJ, cK, cL, bf, cM, cN, cO, cP, bg, cQ, bh, ao, cR int32
	var cS, bi, cT, cU, cV, cW, bj, X, bk, bl, bm, bn, bo, bp, bq, Y int32
	var cX, cY, cZ, s, br, c0, c1, Z, bs, bt, bu, bv, bw, bx, by, bz int32
	var c2, c3, t, bA, bB, bC, bD, bE, bF, c4, c5, ap, bG, bH, aa, bI int32
	var bJ, bK, bL, aq, bM, bN, bO, u, v, w, x, y, bP, bQ, K, L int32
	var N, O, k, i, l, n, o, bR, bS, ab, ac, ad, ae, bT, bU, B int32
	var C, P, bV, ar, D, E, F, bW, bX, z, af, ag, bY, bZ, ah, Q int32
	var b0, b1, ai, b2, b3, b4, R int32
	var c6 int64
	_, _ = cb, cg
	as = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	b6 = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	if l3 == as {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto b
	}
	if aj == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 21948
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 125320
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, U+124861, b)
	a = m.M
b:
	b4 = m.G1
	Fn435(m, b4+21938, 719, b4+2336)
	a = m.M
	R = 0
c:
	m.G0 = b + 80
	return R
r:
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < b0 {
		goto s
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b1
	if b1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		R = Q
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		R = Q
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b3
	if b3 != 0 {
		R = Q
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	R = Q
	goto c
Q:
	aA = 0
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[1])))
	e = Fn433(m, A, ci)
	a = m.M
	if e != 0 {
		goto R
	}
	u = 0
	v = A
	w = d
	x = aA
	y = 720
d:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		K = u
		L = w
		N = x
		O = y
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		K = u
		L = w
		N = x
		O = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	K = u
	L = w
	N = x
	O = y
g:
	if N != 0 {
		goto S
	}
	B = K
	C = L
	P = O
e:
	bV = m.G1
	Fn435(m, bV+21938, P, bV+2336)
	a = m.M
	ar = 0
	if e == ar {
		z = B
		af = ar
		ag = C
		goto h
	}
	D = B
	E = ar
	F = C
i:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		z = D
		af = E
		ag = F
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		z = D
		af = E
		ag = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	z = D
	af = E
	ag = F
h:
	if z == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bY {
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bZ
	if bZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	ah = ag
	Q = af
	goto r
T:
	if p == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
U:
	aw = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	A = Fn431(m, cd, b+64, 1)
	a = m.M
	if A != 0 {
		goto Q
	}
	ax = m.G1
	Fn435(m, ax+21938, 720, ax+2336)
	a = m.M
	ah = d
	Q = 0
	goto r
p:
	if l2 != 1 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	d = T
	goto k
q:
	b7 = m.G1
	b8 = Fn540(m, l3, l1+l2<<2, b+64, b+60, l2, aj, b7+21948)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b8 < 0 {
		goto T
	}
	if l2 != 0 {
		d = p
		goto k
	}
	if p != 0 {
		d = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 21948
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 125320
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, S+124861, b+32)
	a = m.M
	goto b
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = at + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto q
t:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bT {
		B = ab
		C = ad
		P = ae
		goto e
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bU
	if bU != 0 {
		B = ab
		C = ad
		P = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	B = ab
	C = ad
	P = ae
	goto e
a:
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto u
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if l == 0 {
		B = k
		C = n
		P = o
		goto e
	}
	ab = k
	ac = l
	ad = n
	ae = o
	goto t
R:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	if G == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
X:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ck = m.G12
	if cj != ck {
		goto Y
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
Z:
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aI = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	if aJ == 0 {
		goto ab
	}
	aM = b + 64
	H = V
	r = aJ
	I = q
	aN = 1
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aO + 1
ad:
	c = m.Env.PyObject_Vectorcall(m, H, aM, aN, r)
	a = m.M
	if I == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	if c != 0 {
		goto ae
	}
	aV = m.G1
	Fn435(m, aV+21938, 722, aV+2336)
	a = m.M
	aW = 0
	D = aW
	E = aW
	F = d
	goto i
z:
	bO = m.G1
	Fn435(m, bO+21938, bM, bO+2336)
	a = m.M
	D = c
	E = 0
	F = bN
	goto i
n:
	bM = aq
	bN = d
	goto z
o:
	k = 0
	i = V
	l = 0
	n = d
	o = 722
	goto a
af:
	bL = 0
	k = bL
	i = e
	l = bL
	n = d
	o = 722
	goto a
ab:
	bJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bJ {
		goto o
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto o
Y:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aK = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	if aL == al {
		goto af
	}
	aM = b + 68
	H = e
	r = aL
	I = al
	aN = -2147483648
	goto ac
ae:
	cn = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[5])))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aY == 0 {
		goto ag
	}
	cp = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, c, aX)
	a = m.M
	h = cp
ah:
	if h != 0 {
		goto ai
	}
	aq = 725
	goto n
ag:
	cq = m.Env.PyObject_GetAttr(m, c, aX)
	a = m.M
	h = cq
	goto ah
ai:
	am = 727
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		u = c
		v = h
		w = d
		x = aA
		y = am
		goto d
	}
	aZ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[6])))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	ct = m.Env.PyDict_SetItem(m, j, cr, cs)
	a = m.M
	if ct < 0 {
		J = am
		goto f
	}
	a0 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[8])))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[9])))
	cw = m.Env.PyDict_SetItem(m, j, cu, cv)
	a = m.M
	if cw < 0 {
		J = am
		goto f
	}
	cx = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[10])))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	if a2 == 0 {
		goto aj
	}
	an = 725
	cz = m.G1
	cA = m.Env.Py_EnterRecursiveCall(m, cz+12782)
	a = m.M
	if cA != 0 {
		J = an
		goto f
	}
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, h, a1, j)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a3 != 0 {
		W = a3
		goto A
	}
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB != 0 {
		J = an
		goto f
	}
	cC = m.G1
	cD = m.G20
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+51519)
	a = m.M
	J = an
f:
	u = c
	v = h
	w = d
	x = j
	y = J
	goto d
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cF = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[5])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bc == 0 {
		goto ak
	}
	cH = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	f = cH
al:
	if f != 0 {
		goto am
	}
	aq = 730
	goto n
aj:
	a4 = m.Env.PyObject_Call(m, h, a1, j)
	a = m.M
	if a4 != 0 {
		W = a4
		goto A
	}
	u = c
	v = h
	w = d
	x = j
	y = 725
	goto d
ak:
	cI = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	f = cI
	goto al
am:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		ab = c
		ac = f
		ad = d
		ae = 732
		goto t
	}
	bd = 732
	be = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[6])))
	cK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	cL = m.Env.PyDict_SetItem(m, g, cJ, cK)
	a = m.M
	if !(0 <= cL) {
		k = c
		i = g
		l = f
		n = d
		o = bd
		goto a
	}
	bf = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[8])))
	cN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[11])))
	cO = m.Env.PyDict_SetItem(m, g, cM, cN)
	a = m.M
	if !(0 <= cO) {
		k = c
		i = g
		l = f
		n = d
		o = bd
		goto a
	}
	cP = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[12])))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	if bh == 0 {
		goto an
	}
	ao = 730
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12782)
	a = m.M
	if cS == 0 {
		goto ao
	}
	k = c
	i = g
	l = f
	n = d
	o = ao
	goto a
E:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Y = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cZ
	s = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[16])))
	if s == 0 {
		bw = c
		goto aq
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = br + 1
ar:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[5])))
	Z = m.Env.PyObject_VectorcallMethod(m, c1, b+64, int32(-2147483646), s)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if Z != 0 {
		goto as
	}
	bw = 0
aq:
	K = c
	L = d
	N = bw
	O = 735
	goto g
an:
	bj = m.Env.PyObject_Call(m, f, bg, g)
	a = m.M
	if bj != 0 {
		X = bj
		goto E
	}
	k = c
	i = g
	l = f
	n = d
	o = 730
	goto a
ao:
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, f, bg, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bi != 0 {
		X = bi
		goto E
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		k = c
		i = g
		l = f
		n = d
		o = ao
		goto a
	}
	cU = m.G1
	cV = m.G20
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+51519)
	a = m.M
	k = c
	i = g
	l = f
	n = d
	o = ao
	goto a
as:
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
K:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto L
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if t == 0 {
		aq = 736
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto M
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bE + 1
au:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ap = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483647), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto N
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if ap == 0 {
		bM = 737
		bN = t
		goto z
	}
	aa = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aa == 0 {
		u = c
		v = ap
		w = t
		x = 0
		y = 737
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bI {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bI + 1
av:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = t
	D = c
	E = aa
	F = t
	goto i
S:
	k = K
	i = N
	l = 0
	n = L
	o = O
	goto a
}
func Fn5576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hs, b, bM, ht, a6, cq, bN, cr, hu, hv, bO, hw, hx, hy, hz, a7 int32
	var hA, hB, hC, hD, hE, hF, a8, hG, hH, hI, cs, p, ct, a9, aD, cu int32
	var hJ, bP, hK, aE, cv, cw, hL, hM, hN, cx, bQ, J, hO, hP, ba, bR int32
	var cy, cz, cA, cB, aF, al, cC, cD, cE, d, cF, cG, cH, cI, bS, bT int32
	var am, l, aG, cJ, hQ, hR, cK, G, cL, cM, cN, an, hS, cO, cP, V int32
	var hT, cQ, cR, hU, hV, cS, f, hW, cT, cU, W, cV, cW, cX, bb, hX int32
	var X, cY, hY, bc, bU, cZ, c0, c1, c2, aH, ao, c3, c4, c5, aI, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, bd, hZ, bV, Y, h0, df, bW, dg int32
	var bX, dh, h1, be, x, y, di, h2, dj, h3, dk, h4, h5, i, bf, dl int32
	var h6, dm, h7, h8, h9, dn, ia, ib, do, ic, dp, dq, dr, ds, Z, dt int32
	var du, id, ie, bY, bZ, dv, dw, ig, bg, bh, aJ, b0, b1, ih, ii, dx int32
	var dy, b2, dz, dA, dB, dC, g, c, z, A, e, n, aK, ij, aL, dD int32
	var dE, dF, j, dG, dH, ik, dI, il, dJ, im, in, q, io, ip, iq, ir int32
	var dK, dL, dM, dN, is, dO, it, dP, iu, iv, iw, dQ, ix, iy, iz, iA int32
	var aa, dR, dS, dT, dU, dV, dW, dX, dY, iB, dZ, iC, d0, iD, d1, iE int32
	var iF, h, d2, d3, d4, iG, b3, iH, aM, d5, d6, iI, iJ, iK, d7, b4 int32
	var ab, iL, d8, iM, d9, iN, iO, H, ea, eb, iP, ec, iQ, ed, iR, iS int32
	var bi, ac, iT, ee, iU, ef, iV, iW, o, iX, iY, b5, eg, eh, b6, iZ int32
	var aN, b7, ei, ej, ad, ek, el, em, en, i0, eo, i1, i2, ep, b8, i3 int32
	var i4, i5, i6, eq, b9, ap, er, es, et, eu, ev, ew, ex, ca, ey, i7 int32
	var cb, i8, aO, ez, eA, i9, ja, jb, eB, cc, ae, jc, eC, jd, eD, je int32
	var jf, I, eE, eF, eG, jg, jh, aq, aP, eH, eI, cd, ce, eJ, eK, af int32
	var bj, bk, bl, ji, bm, eL, eM, eN, eO, ar, eP, eQ, eR, jj, eS, jk int32
	var eT, jl, jm, ag, eU, jn, cf, jo, aQ, eV, eW, jp, jq, jr, cg, ah int32
	var js, eX, jt, eY, ju, jv, ai, eZ, e0, jw, K, e1, jx, jy, k, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, jz, ff, jA, fg int32
	var jB, jC, aj, fh, fi, jD, jE, fj, jF, fk, jG, jH, aR, fl, as, jI int32
	var fm, jJ, fn, jK, jL, fo, fp, fq, ch, fr, jM, ci, jN, aS, fs, ft int32
	var jO, jP, jQ, fu, cj, L, jR, jS, bn, bo, fv, fw, fx, fy, aT, at int32
	var fz, fA, aU, fB, fC, fD, fE, fF, fG, fH, fI, jT, fJ, fK, fL, jU int32
	var ck, fM, fN, cl, bp, fO, aV, r, s, t, u, v, bq, aW, B, C int32
	var D, E, F, au, cm, br, fP, fQ, fR, bs, fS, fT, fU, bt, fV, fW int32
	var fX, fY, fZ, bu, f0, f1, f2, bv, f3, f4, f5, av, aw, ax, ak, jV int32
	var f6, jW, jX, jY, f7, jZ, j0, j1, j2, w, f8, f9, ga, gb, gc, j3 int32
	var j4, j5, j6, j7, cn, gd, ge, j8, co, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, bw, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var ay, az, aA, aB, aC, gC, gD, bx, gE, gF, gG, gH, gI, gJ, by, N int32
	var O, P, Q, R, S, T, U, bz, gK, gL, bA, gM, gN, bB, gO, gP int32
	var bC, gQ, gR, bD, gS, gT, gU, aX, aY, aZ, a0, a1, a2, a3, a4, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, bE, g9, ha int32
	var bF, hb, hc, bG, hd, he, bH, hf, hg, cp, hh, j9, ka, kb, kc, kd int32
	var bI, hi, hj, bJ, hk, hl, bK, hm, hn, bL, ho, hp, hq, a5 int32
	var hr, ke, kf int64
	_, _, _, _, _ = hz, hC, hI, h9, kd
	hs = m.G0
	b = hs - 192
	m.G0 = b
	hr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hr
	bM = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ht
	ke = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kf
	if l3 == 0 {
		goto ah
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto c
	}
	if a6 == 0 {
		goto ah
	}
	cq = l1 + l2<<2
	switch l2 {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7 + 26154
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7 + 125320
	hA = m.G15
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, a7+124861, b+16)
	a = m.M
g:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bJ == 0 {
		goto k
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hk {
		goto k
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hl
	if hl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bK == 0 {
		goto l
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hm {
		goto l
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hn
	if hn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
l:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bL == 0 {
		goto m
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ho {
		goto m
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hp
	if hp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
m:
	hq = m.G1
	Fn5410(m, hq+26127, 817, hq+2478)
	a = m.M
	a5 = 0
h:
	m.G0 = b + 192
	return a5
c:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bI == 0 {
		goto g
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hi {
		goto g
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hj
	if hj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	goto g
ai:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cs != 0 {
		goto bi
	}
	cp = b + 112 | 4
aj:
	hh = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(cp)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hh + 26154
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ka
	kb = m.G15
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, hh+109862, b+48)
	a = m.M
	goto c
bf:
	hD = m.G1
	hE = Fn5520(m, l3, cq, b+112, b+144, l2, a6, hD+26154)
	a = m.M
	if hE < 0 {
		goto c
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if hF != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8 + 26154
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8 + 125320
	hG = m.G15
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_Format(m, hH, a8+124861, b+80)
	a = m.M
	goto c
ah:
	if l2 != 1 {
		goto bh
	}
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bO + 26154
	hw = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hw
	hx = m.G15
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, bO+109862, b)
	a = m.M
	goto c
bg:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cr {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cr + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
	hu = m.G1
	hv = Fn5520(m, l3, cq, b+112, b+144, l2, a6, hu+26154)
	a = m.M
	if hv < 0 {
		goto c
	}
	goto ai
bi:
	p = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if p == 0 {
		cp = b + 112 | 8
		goto aj
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ct == 0 {
		cp = b + 112 | 12
		goto aj
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	cu = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[23])))
	bP = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[24])))
	hK = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, hJ, bP, hK)
	a = m.M
	if aE == aD {
		goto bk
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cv {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cv + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aE
	J = aE
bm:
	hO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hP = m.G12
	if hO == hP {
		goto bn
	}
	aF = J
	al = 0
	cC = b + 116
	cD = -2147483648
bo:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	d = Fn5407(m, aF, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if al == cE {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	cH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cH {
		goto ak
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cI
	if cI != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ak:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bS
	if d != 0 {
		goto bp
	}
	bT = bS
al:
	am = 0
	N = am
	O = am
	P = bT
	Q = am
	R = am
	S = 835
	T = am
	U = am
b:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bz == 0 {
		goto o
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gK {
		goto o
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gL
	if gL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
o:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bA == 0 {
		goto p
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gM {
		goto p
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gN
	if gN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
p:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bB == 0 {
		goto q
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gO {
		goto q
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gP
	if gP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bC == 0 {
		goto r
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gQ {
		goto r
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gR
	if gR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
r:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bD == 0 {
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gS {
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gT
	if gT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
s:
	gU = m.G1
	Fn5410(m, gU+26127, S, gU+2478)
	a = m.M
	aX = 0
	aY = N
	aZ = O
	a0 = P
	a1 = Q
	a2 = R
	a3 = T
	a4 = U
bq:
	if aY == 0 {
		goto t
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gV {
		goto t
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gW
	if gW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	if aZ == 0 {
		goto u
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gX {
		goto u
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gY
	if gY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
u:
	if a2 == 0 {
		goto v
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gZ {
		goto v
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = g0
	if g0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
v:
	if a1 == 0 {
		goto w
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g1 {
		goto w
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = g2
	if g2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
w:
	if a4 == 0 {
		goto x
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g3 {
		goto x
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = g4
	if g4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	if a3 == 0 {
		goto y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g5 {
		goto y
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = g6
	if g6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
y:
	if a0 == 0 {
		goto z
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g7 {
		goto z
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g8
	if g8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
z:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bE == 0 {
		goto A
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g9 {
		goto A
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ha
	if ha != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bF == 0 {
		goto B
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hb {
		goto B
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hc
	if hc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
B:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bG == 0 {
		goto C
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hd {
		goto C
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = he
	if he != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
C:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bH == 0 {
		a5 = aX
		goto h
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hf {
		a5 = aX
		goto h
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hg
	if hg != 0 {
		a5 = aX
		goto h
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	a5 = aX
	goto h
bp:
	l = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	if l != 0 {
		goto br
	}
	aG = 0
	N = d
	O = aG
	P = bS
	Q = aG
	R = aG
	S = 837
	T = aG
	U = aG
	goto b
bk:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto am
	}
	hL = m.G22
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_GivenExceptionMatches(m, cw, hM)
	a = m.M
	if hN != 0 {
		goto bs
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cx
	bT = cx
	goto al
am:
	bQ = Fn5413(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bQ
	if bQ != 0 {
		J = bQ
		goto bm
	}
	bT = 0
	goto al
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bn:
	ba = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cy {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cy + 1
bt:
	cz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cz + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ba
	cA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cA {
		goto an
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cB
	if cB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	aF = ba
	al = bR
	cC = b + 112
	cD = 1
	goto bo
br:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cJ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	cK = 0
	G = m.Env.PyObject_VectorcallMethod(m, hR, b+112, int32(-2147483646), cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
	cL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cL {
		goto ao
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cM
	if cM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	an = 838
	if G == cN {
		goto d
	}
	hS = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[26])))
	V = m.Env.X_PyType_Lookup(m, cO, cP)
	a = m.M
	if V == 0 {
		goto bw
	}
	hT = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hT)+136))
	if cQ != 0 {
		goto bx
	}
	cR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cR {
		f = V
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cR + 1
	f = V
ap:
	hW = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[27])))
	W = m.Env.X_PyType_Lookup(m, cT, cU)
	a = m.M
	if W == 0 {
		goto by
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+136))
	if cW != 0 {
		goto bz
	}
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cX + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = W
	X = W
	cY = cV
bB:
	hY = m.G12
	if cY == hY {
		goto bC
	}
	aH = X
	ao = 0
	c3 = b + 116
	c4 = -2147483648
bD:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	aI = Fn5407(m, aH, c3, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	if ao == c5 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c6 {
		goto D
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	c8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c8 {
		goto aq
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = c9
	if c9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aq:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = da
	if aI == da {
		goto E
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto ar
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dc
	if dc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ar:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto as
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bV = hZ
bE:
	Y = *(*int32)(unsafe.Add(a, uint32(bV)))
	if Y == 0 {
		goto bF
	}
	h0 = m.G5
	if Y != h0 {
		goto bG
	}
bF:
	df = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if df != 0 {
		bV = df
		goto bE
	}
	bW = 0
	be = bW
	x = bW
	y = bW
bH:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = di
	h2 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[28])))
	h3 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dk == di {
		goto bI
	}
	h4 = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, a9, dj)
	a = m.M
	i = h4
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	bf = 0
	dl = 839
	if i == bf {
		bq = bf
		goto F
	}
	h6 = m.G5
	if i != h6 {
		goto bK
	}
	dm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm + 20102
	h7 = m.G4
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, dm+125025, b+64)
	a = m.M
	bq = bf
F:
	aW = 0
	B = aW
	C = aW
	D = aW
	E = aW
	F = aW
	au = bq
	cm = dl
at:
	br = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if br == 0 {
		goto G
	}
	fP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fP {
		goto G
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fQ
	if fQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
G:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fR
	bs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bs == fR {
		goto H
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fS {
		goto H
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fT
	if fT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fU
	bt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bt == fU {
		goto I
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fV {
		goto I
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fW
	if fW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
I:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fX
	if au == fX {
		goto J
	}
	fY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fY {
		goto J
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fZ
	if fZ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
J:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bu == 0 {
		goto K
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f0 {
		goto K
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f1
	if f1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
K:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f2
	bv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bv == f2 {
		goto L
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f3 {
		goto L
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f4
	if f4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
L:
	f5 = m.G1
	Fn5410(m, f5+26127, cm, f5+2478)
	a = m.M
	Fn5554(m, bd, b+188, b+172, b+168)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ak = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ak
	if ak == 0 {
		goto M
	}
	jV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(jV)+64))
	if f6 != 0 {
		goto bL
	}
	jW = m.Env.PyObject_Call(m, f, ak, int32(0))
	a = m.M
	w = jW
au:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	ga = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ga {
		goto aw
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gb
	if gb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gc
	if w == gc {
		goto M
	}
	j3 = m.G18
	if w == j3 {
		goto ax
	}
	j4 = m.G17
	if w == j4 {
		goto ax
	}
	j5 = m.G5
	if w != j5 {
		goto bM
	}
ax:
	j6 = m.G18
	cn = base.B2i32(w == j6)
bN:
	gd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gd {
		goto ay
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ge
	if ge != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	if cn < 0 {
		goto M
	}
	if cn != 0 {
		goto bO
	}
	j8 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5433(m, j8, av, aw, ax)
	a = m.M
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
M:
	gD = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bx = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = be
	if bx == 0 {
		goto N
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gE {
		goto N
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gF
	if gF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
N:
	if y == 0 {
		goto O
	}
	gG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gG {
		goto O
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gH
	if gH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if x == 0 {
		N = d
		O = l
		P = B
		Q = C
		R = D
		S = an
		T = E
		U = F
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gI {
		N = d
		O = l
		P = B
		Q = C
		R = D
		S = an
		T = E
		U = F
		goto b
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gJ
	if gJ != 0 {
		N = d
		O = l
		P = B
		Q = C
		R = D
		S = an
		T = E
		U = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	N = d
	O = l
	P = B
	Q = C
	R = D
	S = an
	T = E
	U = F
	goto b
d:
	by = 0
	N = d
	O = l
	P = cK
	Q = by
	R = by
	S = an
	T = by
	U = by
	goto b
bx:
	cS = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, V, G, cO)
	a = m.M
	if cS == 0 {
		goto d
	}
	f = cS
	goto ap
bw:
	hU = m.G4
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	m.Env.PyErr_SetObject(m, hV, cP)
	a = m.M
	goto d
e:
	gC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gC {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gC + 1
bP:
	aX = l
	aY = d
	aZ = l
	a0 = ay
	a1 = az
	a2 = aA
	a3 = aB
	a4 = aC
	goto bq
az:
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	ay = gw
	az = gx
	aA = gy
	aB = gz
	aC = gA
	goto e
aA:
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto aB
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dC
	if dC != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b2
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	c = g
	z = g
	A = g
	e = g
	n = g
	aK = b2
bQ:
	ij = Fn5530(m, aK, dz, b+176, b+180, b+184, dA)
	a = m.M
	switch ij + 1 {
	case 0:
		B = c
		C = z
		D = A
		E = e
		F = n
		au = g
		cm = dl
		goto at
	case 1:
		goto bR
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if A == 0 {
		goto P
	}
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto P
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dF
	j = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if z == dF {
		goto Q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	ik = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[29])))
	il = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if dJ == 0 {
		goto bS
	}
	im = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, j, dI)
	a = m.M
	q = im
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q
	if q != 0 {
		goto bU
	}
	r = c
	s = e
	t = n
	u = g
	v = 840
a:
	B = r
	C = j
	D = aL
	E = s
	F = t
	au = u
	cm = v
	goto at
aC:
	b2 = Z
	dz = 0
	dA = ds
	goto aA
E:
	dx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dx {
		goto d
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dy
	if dy != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
by:
	ih = m.G4
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	m.Env.PyErr_SetObject(m, ii, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	goto E
bz:
	bb = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, W, G, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bb
	if bb == 0 {
		goto E
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	X = bb
	cY = hX
	goto bB
bC:
	bc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cZ {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cZ + 1
bV:
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < c0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = c0 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bc
	c1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c1 {
		goto aD
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c2
	if c2 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	aH = bc
	ao = bU
	c3 = b + 112
	c4 = 1
	goto bD
bG:
	dg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dg {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dg + 1
bX:
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dh {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dh + 1
bY:
	h1 = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	be = Y
	x = h1
	y = bX
	goto bH
bI:
	h5 = m.Env.PyObject_GetAttr(m, a9, dj)
	a = m.M
	i = h5
	goto bJ
bK:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ia = m.G16
	ib = m.G1
	if dn == ia {
		goto bZ
	}
	do = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[30])))
	ic = m.G35
	if dn != ic {
		goto b0
	}
bZ:
	dp = m.Env.PyDict_Size(m, i)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if dq <= 1073741823 {
		goto b1
	}
	aJ = i
	b0 = dp
	b1 = 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aJ
	if aJ == 0 {
		bq = bf
		goto F
	}
	b2 = aJ
	dz = b0
	dA = b1
	goto aA
b0:
	if do == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	ds = 0
	Z = m.Env.PyObject_VectorcallMethod(m, do, b+112, int32(-2147483647), ds)
	a = m.M
	if Z != 0 {
		goto b3
	}
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dt
	bq = dt
	goto F
b1:
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq + dr
	aJ = i
	b0 = dp
	b1 = dr
	goto aE
i:
	aJ = bg
	b0 = bh
	b1 = 0
	goto aE
b2:
	ig = m.Env.PyObject_GetIter(m, i)
	a = m.M
	bg = ig
	bh = 0
	goto i
b3:
	du = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	id = m.G13
	if du == id {
		goto aC
	}
	ie = m.G14
	if du == ie {
		goto aC
	}
	bY = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	bZ = 0
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dv {
		bg = bY
		bh = bZ
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dw
	if dw != 0 {
		bg = bY
		bh = bZ
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	bg = bY
	bh = bZ
	goto i
f:
	r = c
	s = e
	t = h
	u = aV
	v = 844
	goto a
aF:
	r = c
	s = e
	t = h
	u = ac
	v = fO
	goto a
aG:
	fO = 844
	goto aF
j:
	r = c
	s = ap
	t = h
	u = bp
	v = 848
	goto a
R:
	r = c
	s = ar
	t = h
	u = d
	v = cl
	goto a
aH:
	cl = 852
	goto R
aI:
	r = k
	s = ar
	t = h
	u = fM
	v = fN
	goto a
S:
	fM = 0
	fN = ck
	goto aI
T:
	ck = 856
	goto S
aJ:
	ck = 857
	goto S
b4:
	ck = 858
	goto S
aK:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	c = fJ
	z = j
	A = aL
	e = fK
	n = fL
	aK = jU
	goto bQ
b5:
	iC = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[31])))
	iD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if d1 == 0 {
		goto b6
	}
	iE = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, j, d0)
	a = m.M
	h = iE
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h
	if h != 0 {
		goto b8
	}
	r = c
	s = e
	t = n
	u = g
	v = 843
	goto a
aL:
	r = c
	s = e
	t = n
	u = 0
	v = dZ
	goto a
aM:
	dW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dW {
		goto aN
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dX
	if dX != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aN:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dY
	if dV == dY {
		goto b5
	}
	iB = m.Env.PyDict_SetItem(m, l, aL, j)
	a = m.M
	if 0 <= iB {
		fJ = c
		fK = e
		fL = n
		goto aK
	}
	dZ = 841
	goto aL
bR:
	dL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dL {
		goto aO
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dM
	if dM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aO:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dN
	Fn5387(m, y)
	a = m.M
	Fn5387(m, be)
	a = m.M
	Fn5387(m, x)
	a = m.M
	is = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[32])))
	it = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(it)+64))
	if dP != 0 {
		goto b9
	}
	iu = m.Env.PyObject_Call(m, f, dO, int32(0))
	a = m.M
	aa = iu
U:
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto aP
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aP:
	if aa == 0 {
		N = d
		O = l
		P = c
		Q = z
		R = A
		S = an
		T = e
		U = n
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dT {
		ay = c
		az = z
		aA = A
		aB = e
		aC = n
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dU
	if dU != 0 {
		ay = c
		az = z
		aA = A
		aB = e
		aC = n
		goto e
	}
	gw = c
	gx = z
	gy = A
	gz = e
	gA = n
	gB = aa
	goto az
bS:
	in = m.Env.PyObject_GetAttr(m, j, dI)
	a = m.M
	q = in
	goto bT
bU:
	io = m.G18
	if q == io {
		goto aQ
	}
	ip = m.G17
	if q == ip {
		goto aQ
	}
	iq = m.G5
	if q != iq {
		goto ca
	}
aQ:
	ir = m.G18
	dV = base.B2i32(q == ir)
	goto aM
ca:
	dK = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= dK {
		dV = dK
		goto aM
	}
	dZ = 840
	goto aL
b9:
	iv = m.G1
	iw = m.Env.Py_EnterRecursiveCall(m, iv+12782)
	a = m.M
	if iw != 0 {
		aa = dN
		goto U
	}
	dQ = m.T0[dP].(func(*base.Module, int32, int32, int32) int32)(m, f, dO, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dQ != 0 {
		aa = dQ
		goto U
	}
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto cb
	}
	iy = m.G1
	iz = m.G20
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetString(m, iA, iy+51519)
	a = m.M
cb:
	aa = 0
	goto U
b6:
	iF = m.Env.PyObject_GetAttr(m, j, d0)
	a = m.M
	h = iF
	goto b7
b8:
	if n == 0 {
		goto V
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d2 {
		goto V
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d3
	if d3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	d4 = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[23])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[33])))
	iH = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, iG, b3, iH)
	a = m.M
	if aM == 0 {
		goto cc
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d5 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = d5 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aM
	ab = aM
ce:
	iL = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[34])))
	iM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(iM)+72))
	if d9 == 0 {
		goto cf
	}
	iN = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, ab, d8)
	a = m.M
	H = iN
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	if H == 0 {
		aV = g
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ea {
		goto aR
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eb
	if eb != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aR:
	iP = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[35])))
	iQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if ed == 0 {
		goto ch
	}
	iR = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, j, ec)
	a = m.M
	bi = iR
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bi
	if bi != 0 {
		goto cj
	}
	r = c
	s = e
	t = h
	u = g
	v = 845
	goto a
cc:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto aS
	}
	iI = m.G22
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_GivenExceptionMatches(m, d6, iJ)
	a = m.M
	if iK != 0 {
		goto ck
	}
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d7
	aV = d7
	goto f
aS:
	b4 = Fn5413(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b4
	if b4 == 0 {
		aV = g
		goto f
	}
	ab = b4
	goto ce
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cf:
	iO = m.Env.PyObject_GetAttr(m, ab, d8)
	a = m.M
	H = iO
	goto cg
ch:
	iS = m.Env.PyObject_GetAttr(m, j, ec)
	a = m.M
	bi = iS
	goto ci
cj:
	ac = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ac == 0 {
		aV = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bi
	iT = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[36])))
	iU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if ef == 0 {
		goto cl
	}
	iV = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, p, ee)
	a = m.M
	o = iV
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	if o != 0 {
		goto cn
	}
	fO = 846
	goto aF
cl:
	iW = m.Env.PyObject_GetAttr(m, p, ee)
	a = m.M
	o = iW
	goto cm
cn:
	iX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iY = m.G13
	if iX != iY {
		goto co
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		eh = b5
		goto cp
	}
	eg = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = eg
	eh = eg
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	aN = o
	b7 = eh
cq:
	if 1073741823 < b7 {
		goto aT
	}
	ei = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ei
	if ei != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aT:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ej
	ad = m.Env.PyNumber_Add(m, ac, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ad
	if ad == ej {
		goto aG
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ek {
		goto aU
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = el
	if el != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aU:
	em = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < em {
		goto aV
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = en
	if en != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aV:
	i0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(i0)+64))
	if eo == 0 {
		goto cr
	}
	i1 = m.G1
	i2 = m.Env.Py_EnterRecursiveCall(m, i1+12782)
	a = m.M
	if i2 != 0 {
		goto W
	}
	ep = 0
	b8 = m.T0[eo].(func(*base.Module, int32, int32, int32) int32)(m, H, ad, ep)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b8 == ep {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	ap = b8
ct:
	er = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < er {
		goto aW
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = es
	if es != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < et {
		goto aX
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eu
	if eu != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aX:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ev
	if e == ev {
		goto X
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto X
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ca
	ey = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[23])))
	cb = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[37])))
	i8 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, i7, cb, i8)
	a = m.M
	if aO == ca {
		goto cu
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ez {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ez + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	ae = aO
cw:
	jc = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[38])))
	jd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if eD == 0 {
		goto cx
	}
	je = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, ae, eC)
	a = m.M
	I = je
cy:
	if I == 0 {
		bp = g
		goto j
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto aY
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eF
	if eF != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aY:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eG
	jg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jh = m.G12
	if jg == jh {
		goto cz
	}
	af = I
	bj = eG
	bk = -2147483646
	bl = b + 116
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	ji = Fn5407(m, af, bl, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ji
	bm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bm == 0 {
		goto Z
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eL {
		goto Z
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eM
	if eM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eN {
		goto aZ
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eO
	if eO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aZ:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ar != 0 {
		goto cA
	}
	bp = 0
	goto j
co:
	b6 = m.Env.PySequence_Tuple(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	if b6 == 0 {
		goto aG
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = b6
	b7 = iZ
	goto cq
cr:
	b9 = m.Env.PyObject_Call(m, H, ad, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	if b9 != 0 {
		ap = b9
		goto ct
	}
	r = c
	s = e
	t = h
	u = 0
	v = 844
	goto a
W:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	aV = eq
	goto f
cs:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 != 0 {
		goto W
	}
	i4 = m.G1
	i5 = m.G20
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	m.Env.PyErr_SetString(m, i6, i4+51519)
	a = m.M
	goto W
cu:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto a0
	}
	i9 = m.G22
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, eA, ja)
	a = m.M
	if jb != 0 {
		goto cB
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	bp = eB
	goto j
a0:
	cc = Fn5413(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cc
	if cc == 0 {
		bp = g
		goto j
	}
	ae = cc
	goto cw
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cx:
	jf = m.Env.PyObject_GetAttr(m, ae, eC)
	a = m.M
	I = jf
	goto cy
cz:
	aq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aq
	aP = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eH {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eH + 1
cC:
	eI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eI {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eI + 1
cD:
	cd = 3
	ce = b + 112
	eJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eJ {
		af = aP
		bj = aq
		bk = cd
		bl = ce
		goto Y
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eK
	if eK != 0 {
		af = aP
		bj = aq
		bk = cd
		bl = ce
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	af = aP
	bj = aq
	bk = cd
	bl = ce
	goto Y
cA:
	eP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eP {
		goto a1
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eQ
	if eQ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eR + 1
cE:
	jj = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[39])))
	jk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(jk)+72))
	if eT == 0 {
		goto cF
	}
	jl = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, j, eS)
	a = m.M
	ag = jl
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ag
	if ag != 0 {
		goto cH
	}
	cl = 851
	goto R
cF:
	jm = m.Env.PyObject_GetAttr(m, j, eS)
	a = m.M
	ag = jm
	goto cG
cH:
	eU = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[23])))
	cf = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[40])))
	jo = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, jn, cf, jo)
	a = m.M
	if aQ == 0 {
		goto cI
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eV {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eV + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aQ
	ah = aQ
cK:
	js = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[41])))
	jt = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if eY == 0 {
		goto cL
	}
	ju = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, ah, eX)
	a = m.M
	ai = ju
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	if ai == 0 {
		goto aH
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eZ {
		goto a2
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e0
	if e0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	jw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = K
	if K != 0 {
		goto cN
	}
	fb = d
cO:
	r = c
	s = ar
	t = h
	u = fb
	v = 849
	goto a
cI:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto a3
	}
	jp = m.G22
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, eW, jq)
	a = m.M
	if jr != 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	cl = 852
	goto R
a3:
	cg = Fn5413(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cg
	if cg == 0 {
		goto aH
	}
	ah = cg
	goto cK
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
cL:
	jv = m.Env.PyObject_GetAttr(m, ah, eX)
	a = m.M
	ai = jv
	goto cM
cQ:
	if c == 0 {
		goto aa
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto aa
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aa:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fe
	jz = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[31])))
	jA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if fg == fe {
		goto cR
	}
	jB = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, k, ff)
	a = m.M
	aj = jB
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	if aj == 0 {
		goto T
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fh {
		goto a4
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fi
	if fi != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	jD = m.G5
	if aj == jD {
		goto cT
	}
	jE = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[31])))
	jF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if fk == 0 {
		goto cU
	}
	jG = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, k, fj)
	a = m.M
	aR = jG
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	if aR == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	as = aR
cW:
	jI = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[31])))
	jJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(jJ)+76))
	if fn == 0 {
		goto cX
	}
	jK = m.T0[fn].(func(*base.Module, int32, int32, int32) int32)(m, k, fm, as)
	a = m.M
	fo = jK
cY:
	if fo < 0 {
		goto T
	}
	fp = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fp {
		goto a5
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fq
	if fq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a5:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	fr = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[23])))
	ci = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[43])))
	jN = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, jM, ci, jN)
	a = m.M
	if aS == ch {
		goto cZ
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fs {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = fs + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	L = aS
c1:
	jR = *(*int32)(unsafe.Add(a, uint32(L)+4))
	jS = m.G12
	if jR == jS {
		goto c2
	}
	aT = L
	at = 0
	fz = -2147483645
	fA = b + 112 | 4
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	aU = Fn5407(m, aT, fA, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aU
	if at == 0 {
		goto ab
	}
	fB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fB {
		goto ab
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fC
	if fC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fD {
		goto a6
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fE
	if fE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a6:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fF
	if aU == fF {
		goto aJ
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fG {
		goto a7
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fH
	if fH != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a7:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fI
	jT = m.Env.PyDict_SetItem(m, l, aL, k)
	a = m.M
	if jT < fI {
		goto b4
	}
	fJ = k
	fK = ar
	fL = h
	goto aK
cN:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = e1 + 1
c4:
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[44])))
	k = m.Env.PyObject_VectorcallMethod(m, jy, b+112, int32(-2147483645), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = k
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e2 {
		goto a8
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e3
	if e3 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a8:
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e4 {
		goto a9
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e5
	if e5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e6 {
		goto ba
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e7
	if e7 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e8 {
		goto bb
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e9
	if e9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fa
	if k != 0 {
		goto cQ
	}
	fb = fa
	goto cO
cR:
	jC = m.Env.PyObject_GetAttr(m, k, ff)
	a = m.M
	aj = jC
	goto cS
cT:
	fl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fl {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fl + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	as = h
	goto cW
cU:
	jH = m.Env.PyObject_GetAttr(m, k, fj)
	a = m.M
	aR = jH
	goto cV
cX:
	jL = m.Env.PyObject_SetAttr(m, k, fm, as)
	a = m.M
	fo = jL
	goto cY
cZ:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bc
	}
	jO = m.G22
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, ft, jP)
	a = m.M
	if jQ != 0 {
		goto c6
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fu
	fM = fu
	fN = 857
	goto aI
bc:
	cj = Fn5413(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cj
	if cj == 0 {
		goto aJ
	}
	L = cj
	goto c1
c6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
c2:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fv {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fv + 1
c7:
	fw = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fw {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fw + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fx {
		goto bd
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fy
	if fy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bd:
	aT = bo
	at = bn
	fz = 4
	fA = b + 112
	goto c3
bL:
	jX = m.G1
	jY = m.Env.Py_EnterRecursiveCall(m, jX+12782)
	a = m.M
	if jY != 0 {
		goto be
	}
	f7 = m.T0[f6].(func(*base.Module, int32, int32, int32) int32)(m, f, ak, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if f7 != 0 {
		w = f7
		goto au
	}
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ != 0 {
		goto be
	}
	j0 = m.G1
	j1 = m.G20
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	m.Env.PyErr_SetString(m, j2, j0+51519)
	a = m.M
be:
	w = 0
	goto au
bM:
	j7 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	cn = j7
	goto bN
bO:
	if av == 0 {
		goto ac
	}
	gf = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gf {
		goto ac
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gg
	if gg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ac:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gh
	if aw == gh {
		goto ad
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gi {
		goto ad
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gj
	if gj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ad:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gk
	if ax == gk {
		goto ae
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gl {
		goto ae
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gm
	if gm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	gn = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bw = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = be
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gp
	if bw == gp {
		goto af
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gq {
		goto af
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gr
	if gr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
af:
	if y == 0 {
		goto ag
	}
	gs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gs {
		goto ag
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gt
	if gt != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	if x == 0 {
		ay = B
		az = C
		aA = D
		aB = E
		aC = F
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gu {
		ay = B
		az = C
		aA = D
		aB = E
		aC = F
		goto e
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gv
	if gv != 0 {
		ay = B
		az = C
		aA = D
		aB = E
		aC = F
		goto e
	}
	gw = B
	gx = C
	gy = D
	gz = E
	gA = F
	gB = x
	goto az
}
func Fn6074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hM, b, bp, hN, ct, bq, br, cu, bs, cv, bt, cw, bu, cx, hO, hP int32
	var cy, aO, cz, am, hQ, bv, hR, bw, hS, aP, cA, bx, by, cB, bz, cC int32
	var bA, cD, aQ, cE, an, hT, cF, cG, hU, hV, hW, H, cH, bB, h, bC int32
	var cI, hX, bD, hY, ao, cJ, cK, hZ, h0, h1, cL, bE, z, h2, h3, aR int32
	var bF, cM, cN, cO, cP, cQ, cR, ap, X, cS, d, cT, cU, cV, cW, aS int32
	var bG, aq, cX, h4, bH, h5, ar, cY, cZ, h6, h7, h8, c0, bI, I, h9 int32
	var c1, ia, c2, ib, ic, J, c3, c4, c5, c6, c7, c8, id, bJ, ie, as int32
	var c9, da, ig, ih, ii, db, s, ij, dc, ik, dd, il, im, K, de, df int32
	var dg, in, L, dh, io, ip, bK, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var iq, bL, ir, at, dr, ds, is, it, iu, dt, t, iv, du, iw, dv, ix int32
	var iy, N, bM, dw, dx, iz, O, dy, iA, iB, bN, dz, dA, dB, dC, dD int32
	var dE, dF, c, dG, iC, iD, iE, dH, iF, dI, iG, iH, P, dJ, dK, dL int32
	var dM, iI, iJ, iK, iL, iM, dN, dO, iN, bO, iO, au, dP, dQ, iP, iQ int32
	var iR, dR, bP, A, iS, dS, iT, dT, iU, iV, Y, dU, iW, iX, aT, bQ int32
	var dV, dW, dX, dY, Z, av, dZ, d0, aw, d1, d2, d3, d4, d5, d6, bR int32
	var d7, d8, d9, iY, ea, iZ, eb, i0, i1, k, i, ec, i2, i3, aa, ed int32
	var bS, ee, ef, eg, aU, i4, eh, ei, Q, i5, ej, ek, i6, i7, el, e int32
	var em, i8, en, eo, R, bT, ep, eq, bU, i9, bV, B, ja, aV, bW, er int32
	var es, et, eu, ax, ev, ew, ex, ey, aW, aX, ez, eA, eB, eC, eD, eE int32
	var bX, eF, eG, eH, aY, jb, bY, S, jc, eI, bZ, eJ, b0, eK, jd, T int32
	var n, o, eL, je, eM, jf, eN, jg, jh, C, ji, D, eO, jj, jk, jl int32
	var E, eP, jm, jn, ab, eQ, eR, eS, eT, eU, eV, eW, eX, eY, b1, eZ int32
	var e0, e1, ay, az, aA, aB, e2, e3, aC, F, G, e4, aZ, e5, e6, e7 int32
	var e8, e9, a0, fa, fb, fc, fd, fe, ff, b2, b3, b4, ac, jo, fg, jp int32
	var fh, fi, fj, fk, fl, fm, fn, jq, fo, jr, fp, js, jt, ju, fq, jv int32
	var jw, jx, jy, l, fr, fs, ft, fu, jz, jA, jB, jC, jD, b5, fv, fw int32
	var jE, b6, fx, a1, fy, fz, fA, fB, aD, fC, fD, jF, jG, fE, jH, jI int32
	var jJ, jK, ad, fF, fG, fH, fI, jL, jM, b7, fJ, fK, fL, p, fM, b8 int32
	var jN, jO, q, fN, fO, fP, fQ, jP, jQ, jR, jS, fR, fS, fT, fU, fV int32
	var b9, fW, jT, jU, u, ca, fX, jV, jW, jX, jY, jZ, ae, aE, fY, fZ int32
	var cb, cc, f0, f1, aF, U, a2, a3, cd, f2, f3, f4, f5, f6, v, f7 int32
	var f8, j0, ce, j1, aG, f9, ga, j2, j3, j4, gb, cf, gc, V, j5, gd int32
	var j6, ge, j7, j8, j, gf, gg, gh, gi, gj, j9, ka, kb, gk, kc, cg int32
	var kd, aH, gl, gm, ke, kf, kg, gn, r, kh, gp, ki, gq, kj, kk, af int32
	var kl, km, ch, ci, gr, gs, gt, gu, aI, ag, gv, gw, cj, gx, gy, gz int32
	var gA, gB, gC, kn, ko, a4, ck, gD, gE, gF, gG, gH, ah, gI, gJ, kp int32
	var W, gK, kq, kr, cl, gL, gM, gN, gO, gP, gQ, gR, gS, cm, cn, gT int32
	var gU, gV, gW, gX, gY, a5, a6, a7, a8, co, f, g, gZ, g0, g1, g2 int32
	var g3, cp, cq, g4, cr, g5, g6, g7, g8, g9, a9, ba, bb, bc, ha, w int32
	var ai, x, y, aj, ak, al, bd, hb, hc, hd, he, be, hf, hg, hh, hi int32
	var bf, hj, hk, hl, hm, hn, aJ, aK, aL, aM, ho, hp, hq, hr, hs, ht int32
	var bg, hu, hv, bh, hw, hx, bi, hy, hz, bj, hA, hB, cs, bk, ks, kt int32
	var ku, bl, hC, hD, bm, hE, hF, bn, hG, hH, bo, hI, hJ, hK, aN int32
	var hL, kv, kw int64
	_, _, _, _, _ = hT, hW, jX, kb, ku
	hM = m.G0
	b = hM - 160
	m.G0 = b
	hL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hL
	bp = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hN
	kv = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kw
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto X
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto i
	}
	if bq == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	case 4:
		goto be
	default:
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 84693
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an + 27635
	hT = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bg
	}
	cF = an + 6745
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	if l2 < 3 {
		goto bi
	}
	cG = 4
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cG
	hU = m.G15
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_Format(m, hV, an+124861, b)
	a = m.M
d:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bm == 0 {
		goto j
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hE {
		goto j
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hF
	if hF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
j:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bn == 0 {
		goto k
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hG {
		goto k
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hH
	if hH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
k:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bo == 0 {
		goto l
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hI {
		goto l
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hJ
	if hJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
l:
	hK = m.G1
	Fn5700(m, hK+84642, 1675, hK+3818)
	a = m.M
	aN = 0
e:
	m.G0 = b + 160
	return aN
i:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bl == 0 {
		goto d
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hC {
		goto d
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hD
	if hD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk + 84693
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk + 27635
	ks = m.G15
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_Format(m, kt, bk+124861, b+64)
	a = m.M
	goto i
b:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	h = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	cI = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48])))
	bD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[49])))
	hY = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hX, bD, hY)
	a = m.M
	if ao == bC {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cJ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cJ + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	z = ao
bm:
	h2 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h3 = m.G12
	if h2 == h3 {
		goto bn
	}
	cQ = -2147483648
	cR = b + 100
	ap = z
	X = 0
bo:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	d = Fn5687(m, ap, cR, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	if X == cS {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cT {
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cU
	if cU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cV {
		goto ac
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cW
	if cW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ac:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	if d != 0 {
		goto bp
	}
	bG = aS
ad:
	aq = 0
	w = bG
	ai = aq
	x = aq
	y = aq
	aj = aq
	ak = aq
	al = 1682
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bd == 0 {
		goto o
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hb {
		goto o
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hc
	if hc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	if y == 0 {
		goto p
	}
	hd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hd {
		goto p
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = he
	if he != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	be = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if be == 0 {
		goto q
	}
	hf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hf {
		goto q
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hg
	if hg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
q:
	if x == 0 {
		goto r
	}
	hh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hh {
		goto r
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hi
	if hi != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bf == 0 {
		goto s
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hj {
		goto s
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hk
	if hk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
s:
	if w == 0 {
		goto t
	}
	hl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hl {
		goto t
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hm
	if hm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	hn = m.G1
	Fn5700(m, hn+84642, al, hn+3818)
	a = m.M
	aJ = ai
	aK = 0
	aL = aj
	aM = ak
bq:
	if aJ == 0 {
		goto u
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ho {
		goto u
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hp
	if hp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
u:
	if aL == 0 {
		goto v
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hq {
		goto v
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hr
	if hr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	if aM == 0 {
		goto w
	}
	hs = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hs {
		goto w
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ht
	if ht != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
w:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bg == 0 {
		goto x
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hu {
		goto x
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = hv
	if hv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
x:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bh == 0 {
		goto y
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hw {
		goto y
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hx
	if hx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
y:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bi == 0 {
		goto z
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hy {
		goto z
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hz
	if hz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bj == 0 {
		aN = aK
		goto e
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hA {
		aN = aK
		goto e
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hB
	if hB != 0 {
		aN = aK
		goto e
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aN = aK
	goto e
X:
	switch l2 + -3 {
	case 0:
		bx = 0
		goto ae
	case 1:
		goto br
	default:
		goto bf
	}
Y:
	hO = m.G1
	hP = Fn5903(m, l3, l1+l2<<2, b+96, b+128, l2, bq, hO+84693)
	a = m.M
	if hP < 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cy != 0 {
		am = cy
		goto bs
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cz {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cz + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	am = aO
bs:
	if 2 < uint32(l2) {
		H = am
		goto b
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if hQ != 0 {
		goto bu
	}
	cs = l2
	goto m
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cx {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cx + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	goto Y
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cw {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cw + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	goto Z
ab:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cv {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cv + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	goto aa
be:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = br
	goto ab
bu:
	bv = l2 + 1
	if bv == 3 {
		H = am
		goto b
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b+128+bv<<2)))
	if hR == 0 {
		cs = bv
		goto m
	}
	bw = l2 + 2
	if bw == 3 {
		H = am
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b+128+bw<<2)))
	if hS == 0 {
		cs = bw
		goto m
	}
	H = am
	goto b
ae:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cB {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cB + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cC {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cC + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cD {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cD + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	if bx != 0 {
		H = bx
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cE {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cE + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	H = aQ
	goto b
br:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cA {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cA + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	bx = aP
	goto ae
bg:
	cF = an + 7219
	goto bh
bi:
	cG = 3
	goto bj
bp:
	cX = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[48])))
	bH = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[50])))
	h5 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, h4, bH, h5)
	a = m.M
	if ar == 0 {
		goto bE
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cY {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cY + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	I = ar
bG:
	h9 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[51])))
	ia = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if c2 == 0 {
		goto bH
	}
	ib = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, I, c1)
	a = m.M
	J = ib
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	if J == 0 {
		cr = aS
		goto A
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto af
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c4
	if c4 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if H != J {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c7 + 1
bK:
	c8 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[48])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[52])))
	ie = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, id, bJ, ie)
	a = m.M
	if as == 0 {
		goto bL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c9 {
		s = as
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c9 + 1
	s = as
ah:
	ij = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[53])))
	ik = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ik)+72))
	if dd == 0 {
		goto bM
	}
	il = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, s, dc)
	a = m.M
	K = il
bN:
	de = 1685
	if K == 0 {
		cp = s
		cq = de
		goto B
	}
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto ai
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	in = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[54])))
	if L == 0 {
		do = K
		goto bO
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dh + 1
bP:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[55])))
	bK = m.Env.PyObject_VectorcallMethod(m, ip, b+96, int32(-2147483646), L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bK
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto ak
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if bK != 0 {
		c = bK
		goto am
	}
	do = 0
bO:
	g7 = 0
	g8 = do
	g9 = de
bQ:
	a9 = g7
	ba = g8
	bb = 0
	bc = g9
C:
	ha = 0
	w = a9
	ai = d
	x = ba
	y = bb
	aj = ha
	ak = ha
	al = bc
	goto c
bk:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto an
	}
	hZ = m.G22
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_GivenExceptionMatches(m, cK, h0)
	a = m.M
	if h1 != 0 {
		goto bR
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cL
	bG = cL
	goto ad
an:
	bE = Fn5703(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	if bE != 0 {
		z = bE
		goto bm
	}
	bG = 0
	goto ad
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bn:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cM {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cM + 1
bS:
	cN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cN {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cN + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aR
	cO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cO {
		goto ao
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cP
	if cP != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	cQ = 1
	cR = b + 96
	ap = aR
	X = bF
	goto bo
ap:
	g7 = g5
	g8 = 0
	g9 = g6
	goto bQ
A:
	g5 = cr
	g6 = 1684
	goto ap
bE:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto aq
	}
	h6 = m.G22
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_GivenExceptionMatches(m, cZ, h7)
	a = m.M
	if h8 != 0 {
		goto bU
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	cr = c0
	goto A
aq:
	bI = Fn5703(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI
	if bI == 0 {
		cr = aS
		goto A
	}
	I = bI
	goto bG
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bH:
	ic = m.Env.PyObject_GetAttr(m, I, c1)
	a = m.M
	J = ic
	goto bI
ar:
	g5 = 0
	g6 = 1685
	goto ap
B:
	g4 = 0
	a9 = g4
	ba = g4
	bb = cp
	bc = cq
	goto C
as:
	g3 = 0
	a9 = g3
	ba = g3
	bb = d
	bc = 1687
	goto C
am:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dG
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[56])))
	if iD == dG {
		goto at
	}
	iE = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[57])))
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if dI == 0 {
		goto bV
	}
	iG = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	P = iG
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	dJ = 1689
	if P == 0 {
		co = dJ
		goto D
	}
	dK = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
au:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dM
	iI = m.G5
	if P != iI {
		goto at
	}
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[58])))
	iL = m.G57
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	dN = 0
	Fn5735(m, iM, iK, dN, dN)
	a = m.M
	f = dM
	g = dJ
a:
	gZ = f
	g0 = 0
	g1 = g
bX:
	g2 = 0
	w = gZ
	ai = d
	x = g0
	y = g2
	aj = c
	ak = g2
	al = g1
	goto c
bJ:
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dp + 1
bY:
	dq = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[48])))
	bL = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[52])))
	ir = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bL, ir)
	a = m.M
	if at == 0 {
		goto bZ
	}
	dr = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dr {
		t = at
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dr + 1
	t = at
av:
	iv = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[53])))
	iw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(iw)+72))
	if dv == 0 {
		goto b0
	}
	ix = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, t, du)
	a = m.M
	N = ix
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	bM = 1687
	if N != 0 {
		goto b2
	}
	a9 = 0
	ba = t
	bb = d
	bc = bM
	goto C
bL:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto b3
	}
	ig = m.G22
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_GivenExceptionMatches(m, da, ih)
	a = m.M
	if ii == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	db = Fn5703(m, bJ)
	a = m.M
	if db == 0 {
		goto ar
	}
	s = db
	goto ah
bM:
	im = m.Env.PyObject_GetAttr(m, s, dc)
	a = m.M
	K = im
	goto bN
bZ:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto b4
	}
	is = m.G22
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, ds, it)
	a = m.M
	if iu == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b4:
	dt = Fn5703(m, bL)
	a = m.M
	if dt == 0 {
		goto as
	}
	t = dt
	goto av
b0:
	iy = m.Env.PyObject_GetAttr(m, t, du)
	a = m.M
	N = iy
	goto b1
b2:
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		goto aw
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	iz = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[54])))
	if O == 0 {
		cp = d
		cq = bM
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dy {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dy + 1
b5:
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[59])))
	bN = m.Env.PyObject_VectorcallMethod(m, iB, b+96, int32(-2147483645), O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		goto ax
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dA
	if dA != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	dB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dB {
		goto ay
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dC
	if dC != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dE {
		goto az
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dF
	if dF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
az:
	if bN == 0 {
		cp = dD
		cq = bM
		goto B
	}
	c = bN
	goto am
D:
	f = 0
	g = co
	goto a
at:
	dO = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[48])))
	bO = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[60])))
	iO = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, iN, bO, iO)
	a = m.M
	if au == 0 {
		goto b6
	}
	dP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dP {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dP + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = au
	A = au
b8:
	iS = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[61])))
	iT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(iT)+72))
	if dT == 0 {
		goto b9
	}
	iU = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, h, dS)
	a = m.M
	Y = iU
ca:
	dU = 1690
	if Y == 0 {
		co = dU
		goto D
	}
	iW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	iX = m.G12
	if iW == iX {
		goto cb
	}
	Z = 0
	av = A
	dZ = b + 96 | 4
	d0 = -2147483645
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	aw = Fn5687(m, av, dZ, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	if Z == 0 {
		goto E
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d1 {
		goto E
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d2
	if d2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	d3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d3 {
		goto aA
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d4
	if d4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aA:
	d5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d5 {
		goto aB
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d6
	if d6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aB:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bR
	if aw == bR {
		f = bR
		g = dU
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto aC
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d9
	iY = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[62])))
	iZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if eb == d9 {
		goto cd
	}
	i0 = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, h, ea)
	a = m.M
	k = i0
ce:
	i = 1692
	if k == 0 {
		co = i
		goto D
	}
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ec + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	aa = m.Env.PyObject_VectorcallMethod(m, i3, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if ed < 1073741824 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
F:
	aU = 0
	if aa == aU {
		f = aU
		g = i
		goto a
	}
	i4 = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[64])))
	Q = m.Env.X_PyType_Lookup(m, eh, ei)
	a = m.M
	if Q == 0 {
		goto ch
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(i5)+136))
	if ej != 0 {
		goto ci
	}
	ek = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ek {
		e = Q
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ek + 1
	e = Q
aD:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = em
	i8 = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[65])))
	R = m.Env.X_PyType_Lookup(m, en, eo)
	a = m.M
	if R == em {
		goto cj
	}
	bT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(bT)+136))
	if ep != 0 {
		goto ck
	}
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		bV = bT
		B = R
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eq + 1
	bV = bT
	B = R
aE:
	ja = m.G12
	if bV == ja {
		goto cl
	}
	ax = B
	ev = 0
	ew = b + 100
	ex = -2147483648
cm:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ev
	aW = Fn5687(m, ax, ew, ex)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aX == ey {
		goto G
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ez {
		goto G
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eA
	if eA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eB {
		goto aF
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eC
	if eC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	if aW == 0 {
		goto H
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eD {
		goto aG
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eE
	if eE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aG:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	eF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eF {
		goto aH
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eG
	if eG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aH:
	eH = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	aY = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	bY = jb
cn:
	S = *(*int32)(unsafe.Add(a, uint32(bY)))
	if S == 0 {
		goto co
	}
	jc = m.G5
	if S != jc {
		goto cp
	}
co:
	eI = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eI != 0 {
		bY = eI
		goto cn
	}
	bZ = 0
	T = bZ
	n = bZ
	o = bZ
cq:
	eL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eL {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eL + 1
cr:
	je = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[57])))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(jf)+72))
	if eN == 0 {
		goto cs
	}
	jg = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, c, eM)
	a = m.M
	C = jg
ct:
	if C != 0 {
		goto cu
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ay = 1694
	az = ji
	aA = h
	aB = 0
cv:
	if az == 0 {
		aC = ay
		F = aA
		G = aB
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e2 {
		aC = ay
		F = aA
		G = aB
		goto f
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e3
	if e3 != 0 {
		aC = ay
		F = aA
		G = aB
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aC = ay
	F = aA
	G = aB
f:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e4
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aZ == e4 {
		goto I
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e5 {
		goto I
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e6
	if e6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e7
	if F == e7 {
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a0 == 0 {
		goto K
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fa {
		goto K
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fb
	if fb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
K:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fc
	if G == fc {
		goto L
	}
	fd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fd {
		goto L
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fe
	if fe != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	ff = m.G1
	Fn5700(m, ff+84642, aC, ff+3818)
	a = m.M
	Fn6011(m, aY, b+152, b+148, b+156)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	ac = m.Env.PyTuple_FromArray(m, b+96, int32(3))
	a = m.M
	if ac == 0 {
		goto M
	}
	jo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+64))
	if fg != 0 {
		goto cw
	}
	jp = m.Env.PyObject_Call(m, e, ac, int32(0))
	a = m.M
	l = jp
aI:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fr {
		goto aJ
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fs
	if fs != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	ft = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ft {
		goto aK
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fu
	if fu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	if l == 0 {
		goto M
	}
	jz = m.G18
	if l == jz {
		goto aL
	}
	jA = m.G17
	if l == jA {
		goto aL
	}
	jB = m.G5
	if l != jB {
		goto cx
	}
aL:
	jC = m.G18
	b5 = base.B2i32(l == jC)
cy:
	fv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fv {
		goto aM
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fw
	if fw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aM:
	if b5 < 0 {
		goto M
	}
	if b5 != 0 {
		goto cz
	}
	jE = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5725(m, jE, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b6
M:
	fx = *(*int32)(unsafe.Add(a, uint32(aY)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = T
	if a1 == 0 {
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto N
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
N:
	if n == 0 {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	aD = 0
	if o == aD {
		f = aD
		g = i
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fC {
		f = aD
		g = i
		goto a
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fD
	if fD != 0 {
		f = aD
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = aD
	g = i
	goto a
bV:
	iH = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	P = iH
	goto bW
b6:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto aN
	}
	iP = m.G22
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, dQ, iQ)
	a = m.M
	if iR != 0 {
		goto cA
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dR
	f = dR
	g = 1690
	goto a
aN:
	bP = Fn5703(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	if bP != 0 {
		A = bP
		goto b8
	}
	f = 0
	g = 1690
	goto a
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
b9:
	iV = m.Env.PyObject_GetAttr(m, h, dS)
	a = m.M
	Y = iV
	goto ca
cb:
	aT = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dV {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dV + 1
cB:
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dW + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aT
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dX {
		goto aO
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	if dY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	Z = bQ
	av = aT
	dZ = b + 96
	d0 = 4
	goto cc
cd:
	i1 = m.Env.PyObject_GetAttr(m, h, ea)
	a = m.M
	k = i1
	goto ce
cg:
	bS = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bS
	if bS == 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ef = bS
cE:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eg
	if eg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto F
cD:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ee {
		goto F
	}
	ef = ee
	goto cE
ci:
	el = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, Q, aa, eh)
	a = m.M
	if el == 0 {
		f = aU
		g = i
		goto a
	}
	e = el
	goto aD
ch:
	i6 = m.G4
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	m.Env.PyErr_SetObject(m, i7, ei)
	a = m.M
	f = aU
	g = i
	goto a
g:
	w = a5
	ai = d
	x = a6
	y = 0
	aj = c
	ak = a7
	al = a8
	goto c
aP:
	gY = 0
	a5 = gY
	a6 = gY
	a7 = gW
	a8 = gX
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	fM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fM {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fM + 1
cF:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	q = m.Env.PyObject_VectorcallMethod(m, jO, b+96, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto aQ
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aQ:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fP
	fQ = 1702
	if q == fP {
		cm = b8
		cn = fQ
		goto P
	}
	jP = m.G18
	if q == jP {
		goto aR
	}
	jQ = m.G17
	if q == jQ {
		goto aR
	}
	jR = m.G5
	if q != jR {
		goto cG
	}
aR:
	jS = m.G18
	fT = base.B2i32(q == jS)
cH:
	fU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fV
	if fV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	if fT == b9 {
		goto cI
	}
	v = p
cJ:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f7
	f8 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[48])))
	ce = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[67])))
	j1 = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, j0, ce, j1)
	a = m.M
	if aG == f7 {
		goto cK
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f9 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f9 + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	V = aG
cM:
	j5 = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[68])))
	j6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(j6)+72))
	if ge == 0 {
		goto cN
	}
	j7 = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, V, gd)
	a = m.M
	j = j7
cO:
	gf = 1705
	if j == 0 {
		gW = v
		gX = gf
		goto aP
	}
	gg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aT:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gi
	if v != 0 {
		goto cP
	}
	gj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gj + 85598
	j9 = m.G41
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, gj+9038, b+48)
	a = m.M
	gZ = gi
	g0 = j
	g1 = 1707
	goto bX
cz:
	Fn5650(m, b2)
	a = m.M
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fL
	Fn5650(m, b3)
	a = m.M
	Fn5650(m, b4)
	a = m.M
	Fn6015(m, aY, n, T, o)
	a = m.M
	p = fL
	goto h
H:
	b7 = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fJ {
		f = b7
		g = i
		goto a
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fK
	if fK != 0 {
		f = b7
		g = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = b7
	g = i
	goto a
cj:
	jL = m.G4
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.Env.PyErr_SetObject(m, jM, eo)
	a = m.M
	goto H
ck:
	bU = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, R, aa, en)
	a = m.M
	if bU == 0 {
		goto H
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	bV = i9
	B = bU
	goto aE
cl:
	aV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	bW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < er {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = er + 1
cQ:
	es = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < es {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = es + 1
cR:
	et = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < et {
		goto aU
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eu
	if eu != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aU:
	ax = bW
	ev = aV
	ew = b + 96
	ex = 1
	goto cm
cp:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eJ + 1
cS:
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eK {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eK + 1
cT:
	jd = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	T = S
	n = b0
	o = jd
	goto cq
cs:
	jh = m.Env.PyObject_GetAttr(m, c, eM)
	a = m.M
	C = jh
	goto ct
Q:
	fF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fF {
		goto aV
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fG
	if fG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aV:
	if ad == 0 {
		gW = ab
		gX = i
		goto aP
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if fH <= 1073741823 {
		goto cU
	}
	p = ab
	goto h
cV:
	jF = m.G1
	jG = m.Env.Py_EnterRecursiveCall(m, jF+12782)
	a = m.M
	if jG != 0 {
		goto aW
	}
	fE = m.T0[fp].(func(*base.Module, int32, int32, int32) int32)(m, e, fo, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fE != 0 {
		ad = fE
		goto Q
	}
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH != 0 {
		goto aW
	}
	jI = m.G1
	jJ = m.G20
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	m.Env.PyErr_SetString(m, jK, jI+51519)
	a = m.M
aW:
	ad = 0
	goto Q
cw:
	jt = m.G1
	ju = m.Env.Py_EnterRecursiveCall(m, jt+12782)
	a = m.M
	if ju != 0 {
		goto aX
	}
	fq = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if fq != 0 {
		l = fq
		goto aI
	}
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv != 0 {
		goto aX
	}
	jw = m.G1
	jx = m.G20
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	m.Env.PyErr_SetString(m, jy, jw+51519)
	a = m.M
aX:
	l = 0
	goto aI
cW:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fh
	if n == fh {
		goto R
	}
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fi {
		goto R
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fj
	if fj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if T == 0 {
		goto S
	}
	fk = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fk {
		goto S
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fl
	if fl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
S:
	if o == 0 {
		goto T
	}
	fm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fm {
		goto T
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fn
	if fn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	jq = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[69])))
	jr = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(jr)+64))
	if fp != 0 {
		goto cV
	}
	js = m.Env.PyObject_Call(m, e, fo, int32(0))
	a = m.M
	ad = js
	goto Q
cu:
	D = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = D
	if D == 0 {
		aC = 1695
		F = h
		G = C
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eO + 1
cX:
	jj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(jj))) = c
	jk = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	jl = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	if E == 0 {
		eZ = D
		e0 = h
		e1 = C
		goto cY
	}
	eP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eP {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = eP + 1
cZ:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[71])))
	ab = m.Env.PyObject_VectorcallMethod(m, jn, b+96, int32(-2147483645), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto aY
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eR
	if eR != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aY:
	eS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eS {
		goto aZ
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eT
	if eT != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aZ:
	eU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eU {
		goto a0
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eV
	if eV != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a0:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eX {
		goto a1
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eY
	if eY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a1:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b1
	if ab != 0 {
		goto cW
	}
	eZ = eW
	e0 = b1
	e1 = b1
cY:
	ay = 1693
	az = eZ
	aA = e0
	aB = e1
	goto cv
cx:
	jD = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	b5 = jD
	goto cy
cU:
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	if fI != 0 {
		p = ab
		goto h
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	p = ab
	goto h
a2:
	w = gT
	ai = d
	x = gU
	y = 0
	aj = c
	ak = p
	al = gV
	goto c
P:
	gT = cm
	gU = 0
	gV = cn
	goto a2
cG:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fS < fR {
		cm = fR
		cn = fQ
		goto P
	}
	fT = fS
	goto cH
cI:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fW
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[72])))
	u = Fn5681(m, jU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	ca = 1703
	if u == fW {
		cm = b9
		cn = ca
		goto P
	}
	if p == 0 {
		fX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fX + 85598
		jV = m.G41
		jW = *(*int32)(unsafe.Add(a, uint32(jV)))
		jX = m.Env.PyErr_Format(m, jW, fX+9038, b+32)
		a = m.M
		f = 0
		g = ca
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jZ = m.G12
	if jY == jZ {
		goto c0
	}
	aF = 0
	U = u
	a2 = -2147483646
	a3 = eH
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	cd = Fn5687(m, U, a3, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cd
	Fn5650(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < f2 {
		goto a3
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = f3
	if f3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f4
	if cd != 0 {
		goto c1
	}
	gT = 0
	gU = f4
	gV = ca
	goto a2
c0:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fY {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fY + 1
c2:
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fZ {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fZ + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	cb = 3
	cc = b + 96
	f0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f0 {
		aF = aE
		U = ae
		a2 = cb
		a3 = cc
		goto U
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f1
	if f1 != 0 {
		aF = aE
		U = ae
		a2 = cb
		a3 = cc
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aF = aE
	U = ae
	a2 = cb
	a3 = cc
	goto U
c1:
	f5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f5 {
		goto a4
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f6
	if f6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	v = cd
	goto cJ
cK:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto a5
	}
	j2 = m.G22
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_GivenExceptionMatches(m, ga, j3)
	a = m.M
	if j4 != 0 {
		goto c4
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gb
	gc = gb
c5:
	a5 = gc
	a6 = 0
	a7 = v
	a8 = 1705
	goto g
a5:
	cf = Fn5703(m, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cf
	if cf != 0 {
		V = cf
		goto cM
	}
	gc = 0
	goto c5
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cN:
	j8 = m.Env.PyObject_GetAttr(m, V, gd)
	a = m.M
	j = j8
	goto cO
cP:
	gk = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[48])))
	cg = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[73])))
	kd = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, kc, cg, kd)
	a = m.M
	if aH == 0 {
		goto c6
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gl {
		r = aH
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gl + 1
	r = aH
a6:
	kh = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[74])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if gq == 0 {
		goto c7
	}
	kj = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	af = kj
c8:
	if af != 0 {
		goto c9
	}
	w = r
	ai = d
	x = j
	y = 0
	aj = c
	ak = v
	al = 1708
	goto c
V:
	a5 = 0
	a6 = j
	a7 = v
	a8 = 1708
	goto g
c6:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto da
	}
	ke = m.G22
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, gm, kf)
	a = m.M
	if kg == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
da:
	gn = Fn5703(m, cg)
	a = m.M
	if gn == 0 {
		goto V
	}
	r = gn
	goto a6
c7:
	kk = m.Env.PyObject_GetAttr(m, c, gp)
	a = m.M
	af = kk
	goto c8
c9:
	kl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	km = m.G12
	if kl == km {
		goto db
	}
	aI = r
	ag = 0
	gv = -2147483647
	gw = eH
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ag
	cj = Fn5687(m, aI, gw, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	if ag == 0 {
		goto W
	}
	gx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gx {
		goto W
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gy
	if gy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
W:
	gz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gz {
		goto a7
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gA
	if gA != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	gB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gB {
		goto a8
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gC
	if gC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a8:
	if cj == 0 {
		goto V
	}
	kn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ko = m.G12
	if kn == ko {
		goto dd
	}
	gH = -2147483646
	ah = j
	gI = 0
	gJ = b + 96 | 4
de:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gI
	kp = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[75])))
	if W == 0 {
		gS = ah
		goto df
	}
	gK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gK {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = gK + 1
dg:
	kq = m.Env.PyObject_Vectorcall(m, ah, gJ, gH, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn5650(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gL {
		goto a9
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gM
	if gM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gN {
		goto ba
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gO
	if gO != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gP {
		goto bb
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gQ
	if gQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bb:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gR != 0 {
		goto dh
	}
	gS = 0
df:
	a5 = 0
	a6 = gS
	a7 = v
	a8 = gf
	goto g
db:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gr {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gr + 1
di:
	gs = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gs {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gs + 1
dj:
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gt {
		goto bc
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bc:
	aI = ch
	ag = ci
	gv = 2
	gw = b + 96
	goto dc
dd:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	ck = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gD {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gD + 1
dk:
	gE = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gE {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = gE + 1
dl:
	gF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gF {
		goto bd
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gG
	if gG != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bd:
	gH = 3
	ah = ck
	gI = a4
	gJ = b + 96
	goto de
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	aJ = d
	aK = gR
	aL = c
	aM = v
	goto bq
}
func Fn7015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ci, hn, b, ho, br, bs, cj, hp, ck, hq, Q, aV, hr, hs, ht, aW int32
	var cl, c, av, cm, cn, hu, bt, hv, aw, co, aX, hw, hx, hy, cp, cq int32
	var cr, hz, hA, hB, cs, bu, ct, R, hC, cu, hD, cv, hE, hF, n, aY int32
	var aZ, cw, cx, cy, hG, bv, hH, ax, cz, cA, hI, hJ, hK, cB, bw, S int32
	var hL, cC, hM, cD, hN, hO, u, cE, cF, hP, hQ, cG, cH, cI, cJ, hR int32
	var hS, bx, cK, hT, hU, hV, hW, cL, cM, cN, cO, hX, cP, hY, cQ, hZ int32
	var h0, a0, cR, h1, by, h2, ay, cS, cT, h3, h4, h5, cU, bz, az, a1 int32
	var cV, cW, cX, bA, cY, cZ, h6, bB, h7, aA, c0, c1, h8, h9, ia, c2 int32
	var bC, aB, aC, c3, c4, c5, bD, ib, ic, B, id, c6, ie, c7, ig, ih int32
	var o, c8, c9, da, ii, ij, a2, bE, db, dc, dd, de, df, aD, bF, dg int32
	var p, dh, di, T, ik, il, im, in, dj, dk, dl, dm, dn, io, ip, C int32
	var a3, iq, do, ir, dp, is, it, iu, dq, iv, aE, iw, q, dr, ds, ix int32
	var iy, D, iz, dt, iA, du, iB, iC, v, dv, dw, iD, iE, iF, iG, dx int32
	var dy, dz, dA, dB, iH, dC, iI, dD, iJ, iK, af, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, aF, d, iL, iM, dM, a4, ag, iN, iO, E, iP, dN, iQ int32
	var dO, iR, iS, w, dP, dQ, iT, iU, bG, bH, dR, dS, dT, dU, dV, aG int32
	var bI, dW, dX, dY, dZ, iV, ah, U, iW, iX, a5, bJ, d0, d1, d2, d3 int32
	var d4, aH, bK, d5, r, d6, d7, d8, d9, ea, eb, iY, iZ, i0, i1, ec int32
	var ed, ee, ef, eg, V, eh, i2, i3, ei, ai, i4, i5, F, i6, ej, i7 int32
	var ek, i8, i9, x, el, em, ja, jb, bL, bM, en, eo, ep, eq, er, aI int32
	var bN, es, aJ, et, eu, ev, a6, jc, jd, aj, ew, ex, ey, ez, a7, je int32
	var jf, aK, eA, eB, jg, jh, ji, s, eC, eD, jj, jk, jl, eE, eF, bO int32
	var eG, eH, jm, jn, G, bP, jo, eI, jp, eJ, jq, jr, W, eK, eL, eM int32
	var eN, eO, eP, a8, js, jt, H, X, ju, eQ, jv, eR, jw, jx, bQ, eS int32
	var eT, bR, jy, jz, I, jA, eU, jB, eV, jC, jD, y, eW, eX, jE, jF int32
	var bS, bT, eY, eZ, e0, e1, e2, aL, bU, e3, e4, e5, e6, jG, ak, Y int32
	var jH, jI, jJ, a9, ba, e7, e8, e9, fa, aM, bV, fb, fc, t, fd, fe int32
	var ff, fg, al, jK, jL, jM, jN, fh, fi, fj, jO, jP, fk, fl, jQ, jR int32
	var bb, fm, Z, aN, bc, jS, fn, jT, jU, jV, fo, jW, jX, am, fp, fq int32
	var fr, jY, jZ, bW, fs, ft, fu, fv, fw, fx, aO, j0, j1, fy, an, j2 int32
	var j3, J, j4, fz, j5, fA, j6, j7, z, fB, fC, j8, j9, bX, bY, fD int32
	var fE, fF, fG, fH, aP, bZ, fI, fJ, fK, fL, ka, ao, fM, bd, kb, kc int32
	var ap, fN, fO, fP, fQ, be, kd, ke, aQ, b0, fR, fS, kf, kg, fT, aq int32
	var kh, ki, K, kj, fU, kk, fV, kl, km, A, fW, fX, kn, ko, b1, b2 int32
	var fY, fZ, f0, f1, f2, aR, b3, f3, f4, f5, f6, kp, ar, bf, kq, kr int32
	var as, f7, f8, f9, ga, bg, ks, kt, b4, gb, gc, bh, L, gd, at, ku int32
	var ge, kv, gf, kw, kx, i, bi, b5, ky, b6, gg, gh, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, aS, kK, b7, gi, gj, kL, kM, kN, l int32
	var gk, kO, aa, gl, kP, kQ, gm, kR, kS, b8, gn, gp, gq, gr, gs, gt int32
	var gu, gv, gw, gx, kT, kU, kV, kW, b9, kX, ca, kY, kZ, k0, k1, gy int32
	var gz, k2, k3, gA, gB, ab, gC, gD, k4, k5, au, gE, gF, gG, k6, k7 int32
	var gH, gI, gJ, cb, gK, gL, cc, gM, gN, cd, gO, gP, k8, k9, la, gQ int32
	var ce, cf, cg, lb, lc, ld, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, aT, g7, e, f, N, O, P, g8, g9, ha int32
	var hb, hc, g, h, hd, he, hf, ch, bj, bk, bl, bm, bn, bo, bp, le int32
	var lf, lg, hg, ac, ad, ae, hh, hi, k, j, hj, hk, bq, hl, hm, aU int32
	var lh int64
	_, _, _ = ht, hy, jV
	ci = 0
	hn = m.G0
	b = hn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	ho = m.G1
	lh = *(*int64)(unsafe.Add(a, uint32(ho)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lh
	if l3 == ci {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto e
	}
	if br == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX + 61630
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX + 125320
	hw = m.G15
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, aX+124861, b+16)
	a = m.M
e:
	ct = m.G1
	Fn6885(m, ct+61605, 90, ct+2570)
	a = m.M
	aU = 0
h:
	m.G0 = b + 128
	return aU
c:
	hj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hj {
		goto q
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hk
	if hk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bq == 0 {
		aU = j
		goto h
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hl {
		aU = j
		goto h
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hm
	if hm != 0 {
		aU = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aU = j
	goto h
i:
	if ae == 0 {
		k = ac
		j = ad
		goto c
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hh {
		k = ac
		j = ad
		goto c
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hi
	if hi != 0 {
		k = ac
		j = ad
		goto c
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	k = ac
	j = ad
	goto c
j:
	le = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn6864(m, le)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn6864(m, lf)
	a = m.M
	Fn6864(m, bp)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6864(m, lg)
	a = m.M
	Fn6864(m, bk)
	a = m.M
	Fn6864(m, bl)
	a = m.M
	Fn6864(m, bn)
	a = m.M
	hg = m.G1
	Fn6885(m, hg+61605, bo, hg+2570)
	a = m.M
	ac = bj
	ad = 0
	ae = bm
	goto i
r:
	ch = 0
	bj = c
	bk = ch
	bl = hd
	bm = ch
	bn = he
	bo = hf
	bp = ch
	goto j
b:
	hd = 0
	he = g
	hf = h
	goto r
s:
	hC = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[79])))
	hD = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if cv == 0 {
		goto aU
	}
	hE = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, R, cu)
	a = m.M
	n = hE
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	aY = 0
	aZ = 95
	if n == aY {
		g = aY
		h = aZ
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
t:
	cy = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[77])))
	bv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[78])))
	hH = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hG, bv, hH)
	a = m.M
	if ax == 0 {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cz + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	S = ax
aY:
	hL = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[80])))
	hM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if cD == 0 {
		goto aZ
	}
	hN = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, S, cC)
	a = m.M
	u = hN
a0:
	if u == 0 {
		g = aY
		h = aZ
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cE {
		goto u
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cF
	if cF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hP = m.Env.PyObject_IsInstance(m, c, n)
	a = m.M
	if hP != 0 {
		goto a1
	}
	hQ = m.Env.PyObject_IsInstance(m, c, u)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto v
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cI {
		goto w
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cJ
	if cJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if hQ != 0 {
		goto k
	}
	hR = m.G52
	if c != hR {
		goto a2
	}
	hS = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[81])))
	cK = *(*int32)(unsafe.Add(a, uint32(bx)))
	hT = m.G52
	if 1073741823 < cK {
		k = hT
		j = bx
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cK + 1
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[81])))
	hW = m.G52
	k = hW
	j = hV
	goto c
a3:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto x
	}
	hz = m.G22
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_GivenExceptionMatches(m, cr, hA)
	a = m.M
	if hB != 0 {
		goto a4
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cs
	g = cs
	h = 95
	goto b
a5:
	if Q == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cq
	if cq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto e
l:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + 1
a6:
	cn = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[77])))
	bt = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[78])))
	hv = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bt, hv)
	a = m.M
	if aw == 0 {
		goto a3
	}
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = co + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	R = aw
	goto s
o:
	if l2 != 1 {
		goto aT
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cl {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cl + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	c = aW
	goto l
p:
	hp = m.G1
	ck = 0
	hq = Fn6991(m, l3, l1+l2<<2, b+80, b+76, l2, br, hp+61630, ck)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if hq < ck {
		goto a5
	}
	if l2 != 0 {
		c = Q
		goto l
	}
	if Q != 0 {
		c = Q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV + 61630
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV + 125320
	hr = m.G15
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, aV+124861, b+48)
	a = m.M
	goto e
aS:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cj {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cj + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
	goto p
x:
	bu = Fn6888(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bu
	if bu != 0 {
		R = bu
		goto s
	}
	g = 0
	h = 95
	goto b
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
aU:
	hF = m.Env.PyObject_GetAttr(m, R, cu)
	a = m.M
	n = hF
	goto aV
aW:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto y
	}
	hI = m.G22
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_GivenExceptionMatches(m, cA, hJ)
	a = m.M
	if hK != 0 {
		goto ba
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cB
	g = cB
	h = aZ
	goto b
y:
	bw = Fn6888(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	if bw == 0 {
		g = aY
		h = aZ
		goto b
	}
	S = bw
	goto aY
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aZ:
	hO = m.Env.PyObject_GetAttr(m, S, cC)
	a = m.M
	u = hO
	goto a0
a2:
	cR = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[77])))
	by = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[82])))
	h2 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, h1, by, h2)
	a = m.M
	if ay == 0 {
		goto bb
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cS {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	az = ay
bd:
	a1 = 0
	cV = m.Env.PyObject_IsInstance(m, c, az)
	a = m.M
	if cV == -1 {
		cY = a1
		goto z
	}
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cW {
		goto A
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cX
	if cX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
A:
	if cV == 0 {
		goto be
	}
	bA = m.Env.PyObject_Repr(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	if bA != 0 {
		goto bf
	}
	g = a1
	h = 100
	goto b
k:
	hX = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[83])))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(hY)+72))
	if cQ == 0 {
		goto bg
	}
	hZ = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, cP)
	a = m.M
	a0 = hZ
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	if a0 != 0 {
		goto bi
	}
	g = 0
	h = 96
	goto b
a1:
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto B
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cN {
		goto k
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cO
	if cO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto k
bg:
	h0 = m.Env.PyObject_GetAttr(m, c, cP)
	a = m.M
	a0 = h0
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = c
	j = a0
	goto c
be:
	cZ = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[77])))
	bB = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[84])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bB, h7)
	a = m.M
	if aA == 0 {
		goto bj
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = c0 + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	aB = aA
bl:
	aC = 101
	c3 = m.Env.PyObject_IsInstance(m, c, aB)
	a = m.M
	if c3 == -1 {
		g = a1
		h = aC
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c4 {
		goto C
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c5
	if c5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bD
	if c3 != 0 {
		goto D
	}
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[85])))
	B = Fn6877(m, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	if B == 0 {
		g = bD
		h = aC
		goto b
	}
	id = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[86])))
	ie = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if c7 == 0 {
		goto bm
	}
	ig = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, B, c6)
	a = m.M
	o = ig
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	if o == 0 {
		g = bD
		h = aC
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto E
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	ii = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ij = m.G12
	if ii == ij {
		goto bo
	}
	df = b + 84
	aD = o
	bF = da
	dg = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bF
	p = Fn6891(m, aD, df, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	Fn6864(m, bF)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dh {
		goto F
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	if p == T {
		g = T
		h = aC
		goto b
	}
	ik = m.G18
	if p == ik {
		goto G
	}
	il = m.G17
	if p == il {
		goto G
	}
	im = m.G5
	if p != im {
		goto bq
	}
G:
	in = m.G18
	dl = base.B2i32(p == in)
br:
	dm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dm {
		goto H
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dn
	if dn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	if dl != 0 {
		goto D
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[87])))
	C = Fn6877(m, ip)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	a3 = 104
	if C == 0 {
		g = T
		h = a3
		goto b
	}
	iq = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[88])))
	ir = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if dp == 0 {
		goto bs
	}
	is = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, C, do)
	a = m.M
	q = is
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q == 0 {
		g = T
		h = a3
		goto b
	}
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto I
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[87])))
	D = Fn6877(m, iy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if D == 0 {
		g = T
		h = a3
		goto b
	}
	iz = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[89])))
	iA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	du = *(*int32)(unsafe.Add(a, uint32(iA)+72))
	if du == 0 {
		goto bu
	}
	iB = m.T0[du].(func(*base.Module, int32, int32) int32)(m, D, dt)
	a = m.M
	v = iB
bv:
	if v == 0 {
		g = T
		h = a3
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dv {
		goto J
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dw
	if dw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	iD = m.Env.PyObject_IsInstance(m, c, q)
	a = m.M
	if iD != 0 {
		goto K
	}
	iE = m.Env.PyObject_IsInstance(m, c, v)
	a = m.M
	if iE != 0 {
		goto K
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+84))
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dB
	if dB <= iG {
		goto bw
	}
	d = c
bx:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[90])))
	dM = Fn6877(m, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	a4 = 0
	ag = 107
	if dM == a4 {
		e = a4
		f = ag
		goto a
	}
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[91])))
	E = Fn6877(m, iO)
	a = m.M
	if E == 0 {
		e = a4
		f = ag
		goto a
	}
	iP = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[92])))
	iQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if dO == 0 {
		goto by
	}
	iR = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, E, dN)
	a = m.M
	w = iR
bz:
	if w == 0 {
		N = E
		O = a4
		P = ag
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto N
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dQ
	if dQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	iT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iU = m.G12
	if iT == iU {
		goto bA
	}
	dV = b + 84
	aG = w
	bI = 0
	dW = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	dX = Fn6891(m, aG, dV, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dX
	Fn6864(m, bI)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dY {
		ah = dX
		goto bC
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	if dZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bD:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ah = iV
bC:
	if ah == 0 {
		aT = ag
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	iX = m.G12
	if iW == iX {
		goto bE
	}
	d4 = b + 84
	aH = U
	bK = 0
	d5 = -2147483647
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	r = Fn6891(m, aH, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	Fn6864(m, bK)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7
	if d7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
O:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d9 {
		goto P
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ea
	if ea != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	if r == eb {
		e = d8
		f = ag
		goto a
	}
	iY = m.G18
	if r == iY {
		goto Q
	}
	iZ = m.G17
	if r == iZ {
		goto Q
	}
	i0 = m.G5
	if r != i0 {
		goto bG
	}
Q:
	i1 = m.G18
	ee = base.B2i32(r == i1)
bH:
	ef = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ef {
		goto R
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eg
	if eg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	if ee == V {
		goto bI
	}
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eh
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[93])))
	ei = Fn6877(m, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ei
	ai = 108
	if ei == eh {
		e = V
		f = ai
		goto a
	}
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[91])))
	F = Fn6877(m, i5)
	a = m.M
	if F == 0 {
		e = V
		f = ai
		goto a
	}
	i6 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[94])))
	i7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if ek == 0 {
		goto bJ
	}
	i8 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, F, ej)
	a = m.M
	x = i8
bK:
	if x == 0 {
		g4 = F
		g5 = V
		g6 = ai
		goto S
	}
	el = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	ja = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jb = m.G12
	if ja == jb {
		goto bL
	}
	er = b + 84
	aI = x
	bN = 0
	es = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bN
	aJ = Fn6891(m, aI, er, es)
	a = m.M
	Fn6864(m, bN)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		goto U
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eu
	if eu != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	if aJ == 0 {
		aT = ai
		goto f
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	jc = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[95])))
	aj = Fn6891(m, jd, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	Fn6864(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ew {
		goto V
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ex
	if ex != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto W
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	a7 = 0
	if aj == a7 {
		e = a7
		f = ai
		goto a
	}
	je = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[96])))
	aK = m.Env.PyUnicode_Join(m, jf, aj)
	a = m.M
	if aK == 0 {
		e = a7
		f = ai
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eA {
		goto X
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eB
	if eB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
X:
	jg = m.G5
	if aK != jg {
		s = aK
		goto bN
	}
	jh = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[97])))
	s = ji
bN:
	eC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eC + 1
bO:
	eD = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jk
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	jl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	eE = 7
	eF = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bO = Fn7005(m, b+80, 3, jl+eE, eF<<25>>31+int32(uint32(eF)>>2)&eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bO
	if bO != 0 {
		goto bP
	}
	gR = 0
	gS = aK
	gT = a7
	gU = 109
	gV = s
bQ:
	bj = d
	bk = 0
	bl = gR
	bm = gS
	bn = gT
	bo = gU
	bp = gV
	goto j
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = c
	j = bA
	goto c
z:
	g = cY
	h = 99
	goto b
bb:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto Y
	}
	h3 = m.G22
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, cT, h4)
	a = m.M
	if h5 != 0 {
		goto bR
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	g = cU
	h = 99
	goto b
Y:
	bz = Fn6888(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
	if bz != 0 {
		az = bz
		goto bd
	}
	cY = 0
	goto z
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bj:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto Z
	}
	h8 = m.G22
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, c1, h9)
	a = m.M
	if ia != 0 {
		goto bS
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c2
	g = c2
	h = 101
	goto b
Z:
	bC = Fn6888(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	if bC != 0 {
		aB = bC
		goto bl
	}
	g = a1
	h = 101
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bs:
	iw = m.Env.PyObject_GetAttr(m, C, do)
	a = m.M
	q = iw
	goto bt
D:
	it = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iu = m.G27
	if it != iu {
		goto bT
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		aE = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dq + 1
	aE = c
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aE
	if aE != 0 {
		goto bU
	}
	g = 0
	h = 102
	goto b
bm:
	ih = m.Env.PyObject_GetAttr(m, B, c6)
	a = m.M
	o = ih
	goto bn
bo:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < db {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = db + 1
bV:
	dc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dc {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dc + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	dd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dd {
		goto ab
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = de
	if de != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	df = b + 80
	aD = a2
	bF = bE
	dg = 2
	goto bp
bq:
	dj = 0
	dk = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if dj <= dk {
		dl = dk
		goto br
	}
	hd = dj
	he = 0
	hf = aC
	goto r
bT:
	iv = m.Env.PyObject_Str(m, c)
	a = m.M
	aE = iv
	goto aa
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = c
	j = aE
	goto c
bu:
	iC = m.Env.PyObject_GetAttr(m, D, dt)
	a = m.M
	v = iC
	goto bv
g:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	d = aF
	goto bx
ac:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	aF = dK
	goto g
K:
	dG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dG {
		goto ad
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dH
	if dH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if dI <= 1073741823 {
		goto bX
	}
	aF = c
	goto g
bw:
	iH = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[100])))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if dD == 0 {
		goto bY
	}
	iJ = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, c, dC)
	a = m.M
	af = iJ
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	if af != 0 {
		goto b0
	}
	g = 0
	h = 105
	goto b
bY:
	iK = m.Env.PyObject_GetAttr(m, c, dC)
	a = m.M
	af = iK
	goto bZ
b0:
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		aF = af
		goto g
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dF
	if dF == 0 {
		dK = af
		dL = c
		goto ac
	}
	aF = af
	goto g
bX:
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		aF = c
		goto g
	}
	dK = c
	dL = q
	goto ac
ae:
	hc = 0
	bj = d
	bk = g8
	bl = g9
	bm = hc
	bn = ha
	bo = hb
	bp = hc
	goto j
d:
	g8 = 0
	g9 = N
	ha = O
	hb = P
	goto ae
a:
	N = 0
	O = e
	P = f
	goto d
by:
	iS = m.Env.PyObject_GetAttr(m, E, dN)
	a = m.M
	w = iS
	goto bz
bA:
	bG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dR {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dR + 1
b1:
	dS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dS {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dS + 1
b2:
	dT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
af:
	dV = b + 80
	aG = bG
	bI = bH
	dW = 2
	goto bB
f:
	g7 = 0
	N = g7
	O = g7
	P = aT
	goto d
bE:
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < d0 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = d0 + 1
b3:
	d1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = d1 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	d2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d2 {
		goto ag
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d3
	if d3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	d4 = b + 80
	aH = a5
	bK = bJ
	d5 = 2
	goto bF
bG:
	ec = 0
	ed = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ed < ec {
		e = ec
		f = ag
		goto a
	}
	ee = ed
	goto bH
S:
	g8 = g4
	g9 = 0
	ha = g5
	hb = g6
	goto ae
ah:
	g3 = 0
	bj = d
	bk = g3
	bl = gZ
	bm = g3
	bn = g0
	bo = g1
	bp = g2
	goto j
ai:
	gZ = 0
	g0 = gW
	g1 = gX
	g2 = gY
	goto ah
bI:
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[87])))
	G = Fn6877(m, jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	bP = 110
	if G == 0 {
		e = V
		f = bP
		goto a
	}
	jo = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[89])))
	jp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if eJ == 0 {
		goto b5
	}
	jq = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, G, eI)
	a = m.M
	W = jq
b6:
	if W == 0 {
		e = V
		f = bP
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eK {
		goto aj
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eL
	if eL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eM
	eN = m.Env.PyObject_IsInstance(m, d, W)
	a = m.M
	if eN == -1 {
		gW = eM
		gX = bP
		gY = W
		goto ai
	}
	eO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eO {
		goto ak
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eP
	if eP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if eN == 0 {
		goto b7
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	js = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[85])))
	H = Fn6877(m, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = H
	X = 111
	if H == a8 {
		e = a8
		f = X
		goto a
	}
	ju = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[101])))
	jv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(jv)+72))
	if eR == 0 {
		goto b8
	}
	jw = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, H, eQ)
	a = m.M
	bQ = jw
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bQ
	if bQ == 0 {
		e = a8
		f = X
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto al
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eT
	if eT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[91])))
	I = Fn6877(m, jz)
	a = m.M
	if I != 0 {
		goto ca
	}
	N = bR
	O = 0
	P = X
	goto d
bJ:
	i9 = m.Env.PyObject_GetAttr(m, F, ej)
	a = m.M
	x = i9
	goto bK
bL:
	bL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	en = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < en {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = en + 1
cb:
	eo = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eo {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eo + 1
cc:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ep {
		goto am
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eq
	if eq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	er = b + 80
	aI = bL
	bN = bM
	es = 2
	goto bM
bP:
	eG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eG {
		goto an
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eH
	if eH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ac = d
	ad = bO
	ae = aK
	goto i
b5:
	jr = m.Env.PyObject_GetAttr(m, G, eI)
	a = m.M
	W = jr
	goto b6
ao:
	fw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	if fv == 0 {
		goto cd
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[102])))
	fy = Fn6888(m, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fy
	an = 112
	if fy == aO {
		e = aO
		f = an
		goto a
	}
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[91])))
	J = Fn6877(m, j3)
	a = m.M
	if J == 0 {
		e = aO
		f = an
		goto a
	}
	j4 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[94])))
	j5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if fA == 0 {
		goto ce
	}
	j6 = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, J, fz)
	a = m.M
	z = j6
cf:
	if z == 0 {
		N = J
		O = aO
		P = an
		goto d
	}
	fB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fB {
		goto aq
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fC
	if fC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	j8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	j9 = m.G12
	if j8 == j9 {
		goto cg
	}
	fH = b + 84
	aP = z
	bZ = 0
	fI = -2147483647
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	fJ = Fn6891(m, aP, fH, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fJ
	Fn6864(m, bZ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		ao = fJ
		goto ci
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fL
	if fL != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
cj:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ao = ka
ci:
	if ao == 0 {
		aT = an
		goto f
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bd
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[95])))
	ap = Fn6891(m, kc, b+84, -2147483646)
	a = m.M
	Fn6864(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fN {
		goto ar
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fO
	if fO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fP {
		goto as
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fQ
	if fQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
as:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	if ap == be {
		e = be
		f = an
		goto a
	}
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[96])))
	aQ = m.Env.PyUnicode_Join(m, ke, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	if aQ == 0 {
		gW = be
		gX = an
		gY = ap
		goto ai
	}
	b0 = b + 116
	fR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fR {
		bh = b0
		L = aQ
		goto m
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fS
	if fS != 0 {
		bh = b0
		L = aQ
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bh = b0
	L = aQ
m:
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(bh))) = gd
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7016(m, at, b+112, b+108, b+104)
	a = m.M
	ku = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[103])))
	kv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if gf == gd {
		goto ck
	}
	kw = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, d, ge)
	a = m.M
	i = kw
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	bi = 0
	if i == bi {
		b9 = bi
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ky = m.G27
	if b5 != ky {
		goto cm
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b6 {
		gh = b6
		goto cn
	}
	gg = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = gg
	gh = gg
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	b7 = gh
	gi = i
co:
	if 1073741823 < b7 {
		goto at
	}
	gj = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gj
	if gj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kL = m.G5
	if L != kL {
		l = L
		goto cp
	}
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[97])))
	l = kN
cp:
	gk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gk {
		aa = gi
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gk + 1
	kO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aa = kO
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	gl = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kQ
	gm = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	kR = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b8 = 2
	gn = 25
	gp = 31
	gq = 7
	gr = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gs = Fn7005(m, b+80, 4, kR+kS+b8, gm<<(uint(gn)%32)>>(uint(gp)%32)+int32(uint32(gm)>>(uint(b8)%32))&gq|(gr<<(uint(gn)%32)>>(uint(gp)%32)+int32(uint32(gr)>>(uint(b8)%32))&gq))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gs
	if gs == 0 {
		b9 = l
		goto n
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gt {
		goto au
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gu
	if gu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gv {
		goto av
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gw
	if gw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gx
	kT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	kU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7017(m, at, kU, kV, kW)
	a = m.M
	ac = d
	ad = kT
	ae = L
	goto i
b7:
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(fj)+84))
	if -1 < jO {
		goto cr
	}
	jP = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[103])))
	fl = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if fl == 0 {
		goto cs
	}
	jQ = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, d, fk)
	a = m.M
	bb = jQ
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	if bb != 0 {
		goto cu
	}
	fm = 0
	N = fm
	O = fm
	P = 120
	goto d
b8:
	jx = m.Env.PyObject_GetAttr(m, H, eQ)
	a = m.M
	bQ = jx
	goto b9
ca:
	jA = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[92])))
	jB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jB)+72))
	if eV == 0 {
		goto cv
	}
	jC = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, I, eU)
	a = m.M
	y = jC
cw:
	if y == 0 {
		N = bR
		O = I
		P = X
		goto d
	}
	eW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	jE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jF = m.G12
	if jE == jF {
		goto cx
	}
	e2 = b + 84
	aL = y
	bU = 0
	e3 = -2147483647
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	e4 = Fn6891(m, aL, e2, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e4
	Fn6864(m, bU)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e5 {
		ak = e4
		goto cz
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e6
	if e6 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cA:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ak = jG
cz:
	if ak == 0 {
		aT = X
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	jI = m.G12
	if jH == jI {
		goto cB
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aM = Y
	bV = jJ
	fb = b + 84
	fc = -2147483647
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	t = Fn6891(m, aM, fb, fc)
	a = m.M
	Fn6864(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fd {
		goto ax
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fe
	if fe != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ay:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	if t == al {
		e = al
		f = X
		goto a
	}
	jK = m.G18
	if t == jK {
		goto az
	}
	jL = m.G17
	if t == jL {
		goto az
	}
	jM = m.G5
	if t != jM {
		goto cD
	}
az:
	jN = m.G18
	fv = base.B2i32(t == jN)
	goto ao
cv:
	jD = m.Env.PyObject_GetAttr(m, I, eU)
	a = m.M
	y = jD
	goto cw
cx:
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eY {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eY + 1
cE:
	eZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eZ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eZ + 1
cF:
	e0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < e0 {
		goto aA
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = e1
	if e1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	e2 = b + 80
	aL = bS
	bU = bT
	e3 = 2
	goto cy
cB:
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < e7 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = e7 + 1
cG:
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e8 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = e8 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ba
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e9 {
		goto aB
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fa
	if fa != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aB:
	aM = ba
	bV = a9
	fb = b + 80
	fc = 2
	goto cC
cD:
	fh = 0
	fi = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if fh <= fi {
		fv = fi
		goto ao
	}
	gZ = fh
	g0 = 0
	g1 = X
	g2 = t
	goto ah
cr:
	Z = m.Env.PyObject_Repr(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	aN = 0
	bc = 122
	if Z == aN {
		e = aN
		f = bc
		goto a
	}
	jS = m.G5
	if Z != jS {
		goto cI
	}
	fn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fn + 68758
	jT = m.G4
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, fn+125025, b)
	a = m.M
	N = 0
	O = aN
	P = bc
	goto d
cs:
	jR = m.Env.PyObject_GetAttr(m, d, fk)
	a = m.M
	bb = jR
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k = d
	j = bb
	goto c
cI:
	fo = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[105])))
	jX = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[106])))
	am = m.Env.PyUnicode_Replace(m, Z, jW, jX, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	if am == 0 {
		e = aN
		f = bc
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto aC
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aC:
	fr = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[107])))
	jZ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[106])))
	bW = m.Env.PyUnicode_Replace(m, am, jY, jZ, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	if bW == 0 {
		e = aN
		f = bc
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fs {
		goto aD
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ft
	if ft != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aD:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fu
	k = d
	j = bW
	goto c
cd:
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[93])))
	fT = Fn6877(m, kg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fT
	aq = 114
	if fT == 0 {
		e = al
		f = aq
		goto a
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[91])))
	K = Fn6877(m, ki)
	a = m.M
	if K == 0 {
		e = al
		f = aq
		goto a
	}
	kj = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[94])))
	kk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fV == 0 {
		goto cJ
	}
	kl = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, K, fU)
	a = m.M
	A = kl
cK:
	if A == 0 {
		g4 = K
		g5 = al
		g6 = aq
		goto S
	}
	fW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fW {
		goto aE
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fX
	if fX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aE:
	kn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ko = m.G12
	if kn == ko {
		goto cL
	}
	f2 = b + 84
	aR = A
	b3 = 0
	f3 = -2147483647
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b3
	f4 = Fn6891(m, aR, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f4
	Fn6864(m, b3)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f5 {
		ar = f4
		goto cN
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = f6
	if f6 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cO:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ar = kp
cN:
	if ar == 0 {
		aT = aq
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	bf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[95])))
	as = Fn6891(m, kr, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	f7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < f7 {
		goto aF
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = f8
	if f8 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < f9 {
		goto aG
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ga
	if ga != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aG:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	if as == bg {
		e = bg
		f = aq
		goto a
	}
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[96])))
	b4 = m.Env.PyUnicode_Join(m, kt, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	if b4 == 0 {
		e = bg
		f = aq
		goto a
	}
	gb = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gb {
		goto aH
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gc
	if gc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	bh = b + 120
	L = b4
	goto m
ce:
	j7 = m.Env.PyObject_GetAttr(m, J, fz)
	a = m.M
	z = j7
	goto cf
cg:
	bX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fD {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fD + 1
cP:
	fE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < fE {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = fE + 1
cQ:
	fF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fF {
		goto aI
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fG
	if fG != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	fH = b + 80
	aP = bX
	bZ = bY
	fI = 2
	goto ch
cJ:
	km = m.Env.PyObject_GetAttr(m, K, fU)
	a = m.M
	A = km
	goto cK
cL:
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fY {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fY + 1
cR:
	fZ = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fZ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fZ + 1
cS:
	f0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	f2 = b + 80
	aR = b1
	b3 = b2
	f3 = 2
	goto cM
ck:
	kx = m.Env.PyObject_GetAttr(m, d, ge)
	a = m.M
	i = kx
	goto cl
n:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn6864(m, kX)
	a = m.M
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ca
	Fn6864(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	kY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn6864(m, kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	kZ = m.G4
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = Fn7018(m, at, k0)
	a = m.M
	if k1 != 0 {
		goto cT
	}
	gQ = 116
cU:
	ce = 0
	cf = gQ
	cg = bi
aK:
	lb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7017(m, at, lb, lc, ld)
	a = m.M
	gR = ce
	gS = L
	gT = 0
	gU = cf
	gV = cg
	goto bQ
cm:
	kz = m.G26
	if b5 != kz {
		goto cV
	}
	kA = m.G26
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+44))
	kC = m.T0[kB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aS = kC
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	if aS != 0 {
		goto cW
	}
	b9 = i
	goto n
cV:
	kD = m.G10
	if b5 == kD {
		kE = m.G10
		kF = *(*int32)(unsafe.Add(a, uint32(kE)+44))
		kG = m.T0[kF].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aS = kG
		goto aL
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[108])))
	kJ = m.Env.PyObject_Format(m, i, kI)
	a = m.M
	aS = kJ
	goto aL
cW:
	kK = *(*int32)(unsafe.Add(a, uint32(i)))
	b7 = kK
	gi = aS
	goto co
cT:
	gy = m.G1
	gz = 116
	Fn6885(m, gy+61605, gz, gy+2570)
	a = m.M
	Fn7002(m, at, b+124, b+120, b+gz)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k3 = m.G27
	if k2 != k3 {
		goto cX
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gA {
		ab = d
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gA + 1
	ab = d
aM:
	gC = 118
	gD = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[105])))
	k5 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[106])))
	au = m.Env.PyUnicode_Replace(m, ab, k4, k5, int32(-1))
	a = m.M
	if au != 0 {
		goto cY
	}
	ce = 0
	cf = gC
	cg = ab
	goto aK
cX:
	gB = m.Env.PyObject_Str(m, d)
	a = m.M
	if gB != 0 {
		ab = gB
		goto aM
	}
	gQ = 118
	goto cU
cY:
	gE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gE {
		goto aN
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gF
	if gF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aN:
	gG = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[107])))
	k7 = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[106])))
	gH = m.Env.PyUnicode_Replace(m, au, k6, k7, int32(-1))
	a = m.M
	if gH == 0 {
		ce = au
		cf = gC
		cg = bi
		goto aK
	}
	gI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gI {
		goto aO
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gJ
	if gJ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gK {
		goto aP
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gL
	if gL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gM = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gM {
		goto aQ
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = gN
	if gN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gO = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gO {
		goto aR
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gP
	if gP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	la = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn7017(m, at, k8, k9, la)
	a = m.M
	ac = d
	ad = gH
	ae = L
	goto i
}
func Fn7891(m *base.Module) int32 {
	a := m.M
	var fh, b, aL, fi, fj, bL, aM, fk, fl, bM, bN, fm, bO, bP, bQ, fn int32
	var bR, bS, fo, bT, bU, fp, bV, aN, fq, fr, bW, aO, fs, ft, bX, aP int32
	var fu, fv, bY, bZ, fw, b0, b1, aQ, fx, fy, b2, aR, fz, fA, b3, c int32
	var fB, fC, fD, fE, fF, b4, aS, fG, fH, b5, b6, fI, b7, fJ, fK, b8 int32
	var b9, fL, ca, d, fM, fN, fO, cb, e, fP, fQ, fR, cc, aT, fS, cd int32
	var ce, f, fT, fU, fV, cf, aU, fW, cg, ch, aV, ci, fX, cj, g, fY int32
	var fZ, f0, ck, cl, aW, cm, h, f1, f2, f3, cn, aX, co, f4, cp, i int32
	var f5, f6, f7, cq, aY, f8, cr, cs, j, f9, ga, gb, ct, aZ, gc, cu int32
	var k, gd, ge, gf, cv, l, gg, gh, gi, cw, n, gj, gk, gl, cx, o int32
	var gm, gn, gp, cy, p, gq, gr, gs, cz, q, gt, gu, gv, cA, a0, cB int32
	var gw, cC, a1, gx, cD, cE, r, gy, gz, gA, cF, cG, a2, cH, a3, cI int32
	var gB, cJ, s, gC, gD, gE, cK, a4, cL, gF, cM, t, gG, gH, gI, cN int32
	var u, gJ, gK, gL, cO, v, gM, gN, gO, cP, a5, gP, cQ, cR, w, gQ int32
	var gR, gS, cS, a6, cT, gT, cU, x, gU, gV, gW, cV, a7, gX, cW, cX int32
	var y, gY, gZ, g0, cY, z, g1, g2, g3, cZ, A, g4, g5, g6, c0, B int32
	var g7, g8, g9, c1, c2, a8, c3, C, ha, hb, hc, c4, a9, hd, c5, c6 int32
	var D, he, hf, hg, c7, ba, c8, hh, c9, bb, da, hi, db, dc, bc, dd int32
	var bd, de, hj, df, E, hk, hl, hm, dg, F, hn, ho, hp, dh, di, be int32
	var dj, bf, dk, hq, dl, G, hr, hs, ht, dm, bg, dn, hu, do, H, hv int32
	var hw, hx, dp, bh, hy, dq, dr, I, hz, hA, hB, ds, bi, dt, hC, du int32
	var J, hD, hE, hF, dv, bj, dw, hG, dx, K, hH, hI, hJ, dy, L, hK int32
	var hL, hM, dz, N, hN, hO, hP, dA, O, hQ, hR, hS, dB, bk, hT, dC int32
	var dD, bl, hU, dE, dF, bm, dG, hV, dH, dI, bn, dJ, bo, dK, hW, dL int32
	var P, hX, hY, hZ, dM, Q, h0, h1, h2, dN, R, h3, h4, h5, dO, S int32
	var h6, h7, h8, dP, T, h9, ia, ib, dQ, U, ic, id, ie, dR, bp, dS int32
	var ig, dT, bq, dU, ih, dV, br, dW, ii, dX, V, ij, ik, il, dY, bs int32
	var im, dZ, d0, W, in, io, ip, d1, bt, d2, iq, d3, X, ir, is, it int32
	var d4, Y, iu, iv, iw, d5, Z, ix, iy, iz, d6, aa, iA, iB, iC, d7 int32
	var ab, iD, iE, iF, d8, ac, iG, iH, iI, d9, ad, iJ, iK, iL, ea, bu int32
	var eb, iM, ec, ae, iN, iO, iP, ed, af, iQ, iR, iS, ee, ag, iT, iU int32
	var iV, ef, ah, iW, iX, iY, eg, bv, eh, iZ, ei, ai, i0, i1, i2, ej int32
	var bw, ek, i3, el, aj, i4, i5, i6, em, ak, i7, i8, i9, en, al, ja int32
	var jb, jc, eo, am, jd, je, jf, ep, an, jg, jh, ji, eq, bx, er, jj int32
	var es, by, jk, et, eu, ao, jl, jm, jn, ev, ap, jo, jp, jq, ew, aq int32
	var jr, js, jt, ex, ar, ju, jv, jw, ey, as, jx, jy, jz, ez, bz, eA int32
	var jA, eB, at, jB, jC, jD, eC, bA, eD, jE, eE, bB, jF, eF, eG, bC int32
	var jG, eH, eI, au, jH, jI, jJ, eJ, av, jK, jL, jM, eK, aw, jN, jO int32
	var jP, eL, ax, jQ, jR, jS, eM, ay, jT, jU, jV, eN, az, jW, jX, jY int32
	var eO, aA, jZ, j0, j1, eP, eQ, bD, eR, aB, j2, j3, j4, eS, aC, j5 int32
	var j6, j7, eT, aD, j8, j9, ka, eU, bE, kb, eV, eW, aE, kc, kd, ke int32
	var eX, aF, kf, kg, kh, eY, aG, ki, kj, kk, eZ, bF, kl, e0, e1, bG int32
	var e2, km, e3, aH, kn, ko, kp, e4, aI, kq, kr, ks, e5, bH, e6, kt int32
	var e7, aJ, ku, kv, kw, e8, e9, bI, fa, fb, bJ, fc, bK, fd, kx, fe int32
	var aK, ky, kz, kA, ff, fg int32
	var kB int64
	fh = m.G0
	b = fh - 32
	m.G0 = b
	aL = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fj
	bL = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[111]))) = bL
	if bL == 0 {
		goto a
	}
	aM = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	bM = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[114]))) = bM
	if bM == 0 {
		goto a
	}
	bN = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[115])))
	bO = m.G5
	bP = m.Env.PySlice_New(m, bO, fm, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[116]))) = bP
	if bP == 0 {
		goto a
	}
	bQ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fn
	bR = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[118]))) = bR
	if bR == 0 {
		goto a
	}
	bS = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fo
	bT = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[120]))) = bT
	if bT == 0 {
		goto a
	}
	bU = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fp
	bV = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[122]))) = bV
	if bV == 0 {
		goto a
	}
	aN = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fr
	bW = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[124]))) = bW
	if bW == 0 {
		goto a
	}
	aO = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ft
	bX = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[126]))) = bX
	if bX == 0 {
		goto a
	}
	aP = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fv
	bY = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[128]))) = bY
	if bY == 0 {
		goto a
	}
	bZ = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[129])))
	b0 = m.G5
	b1 = m.Env.PySlice_New(m, b0, fw, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[130]))) = b1
	if b1 == 0 {
		goto a
	}
	aQ = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fy
	b2 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[132]))) = b2
	if b2 == 0 {
		goto a
	}
	aR = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fA
	b3 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[134]))) = b3
	if b3 == 0 {
		goto a
	}
	c = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fF
	b4 = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = b4
	if b4 == 0 {
		goto a
	}
	aS = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fH
	b5 = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[142]))) = b5
	if b5 == 0 {
		goto a
	}
	b6 = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fI
	b7 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[144]))) = b7
	if b7 == 0 {
		goto a
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	fK = m.G1
	b8 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[145]))) = b8
	if b8 == 0 {
		goto a
	}
	b9 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fL
	ca = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[147]))) = ca
	if ca == 0 {
		goto a
	}
	d = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fO
	cb = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))) = cb
	if cb == 0 {
		goto a
	}
	e = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fR
	cc = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154]))) = cc
	if cc == 0 {
		goto a
	}
	aT = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fS
	cd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[156]))) = ce
	if ce == 0 {
		goto a
	}
	f = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fV
	cf = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))) = cf
	if cf == 0 {
		goto a
	}
	aU = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fW
	cg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[160]))) = ch
	if ch == 0 {
		goto a
	}
	aV = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(b))) = ci
	fX = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fX
	cj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[163]))) = cj
	if cj == 0 {
		goto a
	}
	g = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f0
	ck = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166]))) = ck
	if ck == 0 {
		goto a
	}
	cl = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	cm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[167]))) = cm
	if cm == 0 {
		goto a
	}
	h = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f3
	cn = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169]))) = cn
	if cn == 0 {
		goto a
	}
	aX = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(b))) = co
	f4 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f4
	cp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[170]))) = cp
	if cp == 0 {
		goto a
	}
	i = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f7
	cq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[174]))) = cq
	if cq == 0 {
		goto a
	}
	aY = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f8
	cr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	cs = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[177]))) = cs
	if cs == 0 {
		goto a
	}
	j = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gb
	ct = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181]))) = ct
	if ct == 0 {
		goto a
	}
	aZ = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gc
	kB = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = kB
	cu = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[184]))) = cu
	if cu == 0 {
		goto a
	}
	k = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gf
	cv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185]))) = cv
	if cv == 0 {
		goto a
	}
	l = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gi
	cw = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189]))) = cw
	if cw == 0 {
		goto a
	}
	n = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gl
	cx = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[191]))) = cx
	if cx == 0 {
		goto a
	}
	o = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gp
	cy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195]))) = cy
	if cy == 0 {
		goto a
	}
	p = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gs
	cz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196]))) = cz
	if cz == 0 {
		goto a
	}
	q = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gv
	cA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[199]))) = cA
	if cA == 0 {
		goto a
	}
	a0 = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(b))) = cB
	gw = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gw
	cC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[201]))) = cC
	if cC == 0 {
		goto a
	}
	a1 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	cD = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	cE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[202]))) = cE
	if cE == 0 {
		goto a
	}
	r = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gA
	cF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[205]))) = cF
	if cF == 0 {
		goto a
	}
	cG = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	cH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[207]))) = cH
	if cH == 0 {
		goto a
	}
	a3 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cI
	gB = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gB
	cJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[208]))) = cJ
	if cJ == 0 {
		goto a
	}
	s = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gE
	cK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212]))) = cK
	if cK == 0 {
		goto a
	}
	a4 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	gF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gF
	cM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[213]))) = cM
	if cM == 0 {
		goto a
	}
	t = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gI
	cN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216]))) = cN
	if cN == 0 {
		goto a
	}
	u = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gL
	cO = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[218]))) = cO
	if cO == 0 {
		goto a
	}
	v = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gO
	cP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[222]))) = cP
	if cP == 0 {
		goto a
	}
	a5 = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gP
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	cR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[223]))) = cR
	if cR == 0 {
		goto a
	}
	w = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gS
	cS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[227]))) = cS
	if cS == 0 {
		goto a
	}
	a6 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cT
	gT = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gT
	cU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[230]))) = cU
	if cU == 0 {
		goto a
	}
	x = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gW
	cV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[233]))) = cV
	if cV == 0 {
		goto a
	}
	a7 = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gX
	cW = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	cX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[235]))) = cX
	if cX == 0 {
		goto a
	}
	y = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g0
	cY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[238]))) = cY
	if cY == 0 {
		goto a
	}
	z = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g3
	cZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[241]))) = cZ
	if cZ == 0 {
		goto a
	}
	A = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g6
	c0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[243]))) = c0
	if c0 == 0 {
		goto a
	}
	B = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g9
	c1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[245]))) = c1
	if c1 == 0 {
		goto a
	}
	c2 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	c3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[246]))) = c3
	if c3 == 0 {
		goto a
	}
	C = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hc
	c4 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[248]))) = c4
	if c4 == 0 {
		goto a
	}
	a9 = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hd
	c5 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c5
	c6 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[251]))) = c6
	if c6 == 0 {
		goto a
	}
	D = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = he
	hf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hg
	c7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[252]))) = c7
	if c7 == 0 {
		goto a
	}
	ba = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c8
	hh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hh
	c9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[253]))) = c9
	if c9 == 0 {
		goto a
	}
	bb = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = da
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = da
	hi = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hi
	db = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[254]))) = db
	if db == 0 {
		goto a
	}
	dc = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	dd = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[255]))) = dd
	if dd == 0 {
		goto a
	}
	bd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(b))) = de
	hj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hj
	df = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[256]))) = df
	if df == 0 {
		goto a
	}
	E = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hm
	dg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[257]))) = dg
	if dg == 0 {
		goto a
	}
	F = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hp
	dh = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[260]))) = dh
	if dh == 0 {
		goto a
	}
	di = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	dj = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[262]))) = dj
	if dj == 0 {
		goto a
	}
	bf = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	hq = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hq
	dl = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[263]))) = dl
	if dl == 0 {
		goto a
	}
	G = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ht
	dm = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[265]))) = dm
	if dm == 0 {
		goto a
	}
	bg = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dn
	hu = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hu
	do = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[266]))) = do
	if do == 0 {
		goto a
	}
	H = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hx
	dp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[268]))) = dp
	if dp == 0 {
		goto a
	}
	bh = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	dq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	dr = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[270]))) = dr
	if dr == 0 {
		goto a
	}
	I = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hB
	ds = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[273]))) = ds
	if ds == 0 {
		goto a
	}
	bi = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	hC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hC
	du = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[274]))) = du
	if du == 0 {
		goto a
	}
	J = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hF
	dv = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[276]))) = dv
	if dv == 0 {
		goto a
	}
	bj = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	hG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hG
	dx = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[277]))) = dx
	if dx == 0 {
		goto a
	}
	K = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hJ
	dy = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[278]))) = dy
	if dy == 0 {
		goto a
	}
	L = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hM
	dz = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[281]))) = dz
	if dz == 0 {
		goto a
	}
	N = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hP
	dA = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[282]))) = dA
	if dA == 0 {
		goto a
	}
	O = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hS
	dB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[284]))) = dB
	if dB == 0 {
		goto a
	}
	bk = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hT
	dC = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	dD = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[285]))) = dD
	if dD == 0 {
		goto a
	}
	bl = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hU
	dE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	dF = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[287]))) = dF
	if dF == 0 {
		goto a
	}
	bm = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(b))) = dG
	hV = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hV
	dH = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[288]))) = dH
	if dH == 0 {
		goto a
	}
	dI = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	dJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[289]))) = dJ
	if dJ == 0 {
		goto a
	}
	bo = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	hW = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hW
	dL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[291]))) = dL
	if dL == 0 {
		goto a
	}
	P = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hZ
	dM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[294]))) = dM
	if dM == 0 {
		goto a
	}
	Q = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h2
	dN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[296]))) = dN
	if dN == 0 {
		goto a
	}
	R = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h5
	dO = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[298]))) = dO
	if dO == 0 {
		goto a
	}
	S = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h8
	dP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[299]))) = dP
	if dP == 0 {
		goto a
	}
	T = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ib
	dQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[302]))) = dQ
	if dQ == 0 {
		goto a
	}
	U = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ic
	id = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ie
	dR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[304]))) = dR
	if dR == 0 {
		goto a
	}
	bp = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dS
	*(*int32)(unsafe.Add(a, uint32(b))) = dS
	ig = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ig
	dT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[305]))) = dT
	if dT == 0 {
		goto a
	}
	bq = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dU
	ih = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ih
	dV = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[306]))) = dV
	if dV == 0 {
		goto a
	}
	br = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dW
	ii = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ii
	dX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[307]))) = dX
	if dX == 0 {
		goto a
	}
	V = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = il
	dY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[308]))) = dY
	if dY == 0 {
		goto a
	}
	bs = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = im
	dZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dZ
	d0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[309]))) = d0
	if d0 == 0 {
		goto a
	}
	W = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b))) = in
	io = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ip
	d1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[311]))) = d1
	if d1 == 0 {
		goto a
	}
	bt = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(b))) = d2
	iq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iq
	d3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[312]))) = d3
	if d3 == 0 {
		goto a
	}
	X = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ir
	is = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = is
	it = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = it
	d4 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[314]))) = d4
	if d4 == 0 {
		goto a
	}
	Y = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iw
	d5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[317]))) = d5
	if d5 == 0 {
		goto a
	}
	Z = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iy
	iz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iz
	d6 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[320]))) = d6
	if d6 == 0 {
		goto a
	}
	aa = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iC
	d7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[323]))) = d7
	if d7 == 0 {
		goto a
	}
	ab = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iF
	d8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[325]))) = d8
	if d8 == 0 {
		goto a
	}
	ac = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iI
	d9 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[326]))) = d9
	if d9 == 0 {
		goto a
	}
	ad = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iL
	ea = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[330]))) = ea
	if ea == 0 {
		goto a
	}
	bu = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	iM = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iM
	ec = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[332]))) = ec
	if ec == 0 {
		goto a
	}
	ae = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iP
	ed = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[333]))) = ed
	if ed == 0 {
		goto a
	}
	af = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iS
	ee = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[335]))) = ee
	if ee == 0 {
		goto a
	}
	ag = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iV
	ef = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[337]))) = ef
	if ef == 0 {
		goto a
	}
	ah = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iY
	eg = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[338]))) = eg
	if eg == 0 {
		goto a
	}
	bv = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eh
	*(*int32)(unsafe.Add(a, uint32(b))) = eh
	iZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iZ
	ei = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[339]))) = ei
	if ei == 0 {
		goto a
	}
	ai = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i2
	ej = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[341]))) = ej
	if ej == 0 {
		goto a
	}
	bw = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	i3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i3
	el = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[342]))) = el
	if el == 0 {
		goto a
	}
	aj = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i6
	em = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[345]))) = em
	if em == 0 {
		goto a
	}
	ak = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i9
	en = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[346]))) = en
	if en == 0 {
		goto a
	}
	al = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jc
	eo = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[348]))) = eo
	if eo == 0 {
		goto a
	}
	am = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jd
	je = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jf
	ep = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[350]))) = ep
	if ep == 0 {
		goto a
	}
	an = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ji
	eq = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[352]))) = eq
	if eq == 0 {
		goto a
	}
	bx = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b))) = er
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = er
	jj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jj
	es = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[355]))) = es
	if es == 0 {
		goto a
	}
	by = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jk
	et = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	eu = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[357]))) = eu
	if eu == 0 {
		goto a
	}
	ao = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jn
	ev = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[358]))) = ev
	if ev == 0 {
		goto a
	}
	ap = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jq
	ew = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[361]))) = ew
	if ew == 0 {
		goto a
	}
	aq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jr
	js = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jt
	ex = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[363]))) = ex
	if ex == 0 {
		goto a
	}
	ar = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jw
	ey = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[365]))) = ey
	if ey == 0 {
		goto a
	}
	as = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jz
	ez = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[368]))) = ez
	if ez == 0 {
		goto a
	}
	bz = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eA
	jA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jA
	eB = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[370]))) = eB
	if eB == 0 {
		goto a
	}
	at = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jD
	eC = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[371]))) = eC
	if eC == 0 {
		goto a
	}
	bA = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eD
	jE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jE
	eE = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[372]))) = eE
	if eE == 0 {
		goto a
	}
	bB = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jF
	eF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eF
	eG = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[373]))) = eG
	if eG == 0 {
		goto a
	}
	bC = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jG
	eH = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eH
	eI = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[374]))) = eI
	if eI == 0 {
		goto a
	}
	au = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jJ
	eJ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[376]))) = eJ
	if eJ == 0 {
		goto a
	}
	av = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jM
	eK = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[378]))) = eK
	if eK == 0 {
		goto a
	}
	aw = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jP
	eL = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[380]))) = eL
	if eL == 0 {
		goto a
	}
	ax = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jS
	eM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[384]))) = eM
	if eM == 0 {
		goto a
	}
	ay = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jV
	eN = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[387]))) = eN
	if eN == 0 {
		goto a
	}
	az = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jY
	eO = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[388]))) = eO
	if eO == 0 {
		goto a
	}
	aA = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b))) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j1
	eP = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[391]))) = eP
	if eP == 0 {
		goto a
	}
	eQ = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	eR = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[392]))) = eR
	if eR == 0 {
		goto a
	}
	aB = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j4
	eS = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[393]))) = eS
	if eS == 0 {
		goto a
	}
	aC = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j7
	eT = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[396]))) = eT
	if eT == 0 {
		goto a
	}
	aD = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ka
	eU = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[397]))) = eU
	if eU == 0 {
		goto a
	}
	bE = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kb
	eV = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eV
	eW = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[398]))) = eW
	if eW == 0 {
		goto a
	}
	aE = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ke
	eX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[399]))) = eX
	if eX == 0 {
		goto a
	}
	aF = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kh
	eY = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[401]))) = eY
	if eY == 0 {
		goto a
	}
	aG = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kk
	eZ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[402]))) = eZ
	if eZ == 0 {
		goto a
	}
	bF = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kl
	e0 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0
	e1 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[403]))) = e1
	if e1 == 0 {
		goto a
	}
	bG = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e2
	km = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = km
	e3 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[404]))) = e3
	if e3 == 0 {
		goto a
	}
	aH = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kp
	e4 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[407]))) = e4
	if e4 == 0 {
		goto a
	}
	aI = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b))) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ks
	e5 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[410]))) = e5
	if e5 == 0 {
		goto a
	}
	bH = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e6
	kt = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kt
	e7 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[411]))) = e7
	if e7 == 0 {
		goto a
	}
	aJ = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kw
	e8 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[412]))) = e8
	if e8 == 0 {
		goto a
	}
	e9 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(b))) = bI
	fa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[413]))) = fa
	if fa == 0 {
		goto a
	}
	fb = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	fc = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[414]))) = fc
	if fc == 0 {
		goto a
	}
	bK = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fd
	*(*int32)(unsafe.Add(a, uint32(b))) = fd
	kx = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kx
	fe = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[415]))) = fe
	if fe == 0 {
		goto a
	}
	aK = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = kA
	ff = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[416]))) = ff
	if ff != 0 {
		fg = 0
		goto b
	}
a:
	fg = -1
b:
	m.G0 = b + 32
	return fg
}
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g8, b, cw, g9, aX, cx, bD, cy, bE, cz, ha, hb, bF, cA, bG, cB int32
	var aY, hc, hd, he, hf, hg, cC, bH, bI, cD, hh, cE, cF, bJ, ag, ah int32
	var hi, hj, hk, hl, cG, c, d, J, hm, cH, hn, cI, ho, hp, E, cJ int32
	var ai, hq, cK, hr, cL, hs, ht, cM, hu, hv, hw, hx, cN, cO, bK, cP int32
	var g, cQ, cR, cS, cT, as, cU, hy, hz, cV, hA, hB, hC, s, aZ, a0 int32
	var hD, cW, hE, hF, hG, at, cX, hH, hI, cY, hJ, cZ, c0, c1, c2, P int32
	var Q, c3, hK, hL, bL, bM, c4, c5, hM, a1, a2, au, bN, bO, aj, c6 int32
	var c7, c8, c9, bP, a3, K, L, hN, R, da, db, F, dc, dd, de, hO int32
	var hP, B, df, dg, dh, di, hQ, hR, hS, hT, dj, dk, dl, dm, dn, do int32
	var hU, hV, bQ, dp, dq, dr, ds, C, dt, du, av, hW, bR, hX, hY, dv int32
	var dw, dx, dy, hZ, dz, h, h0, dA, h1, h2, S, dB, dC, h3, h4, dD int32
	var dE, dF, dG, dH, dI, bS, ak, dJ, h5, h6, al, dK, dL, dM, dN, bT int32
	var h7, h8, am, dO, dP, dQ, dR, a4, dS, h9, dT, dU, dV, dW, ia, ib int32
	var dX, f, dY, dZ, a5, a6, d0, ic, id, N, ie, ig, aw, ax, d1, d2 int32
	var bU, bV, d3, d4, T, a7, ay, a8, e, d5, d6, a9, ba, bb, d7, ih int32
	var d8, ii, d9, ij, ik, w, az, ea, eb, bW, ec, il, im, bX, U, ed int32
	var bY, ee, ef, eg, eh, in, io, x, ip, iq, G, ir, is, bc, bZ, ei int32
	var ej, ek, el, aA, em, b0, en, aB, eo, ep, eq, er, es, et, eu, bd int32
	var ev, it, iu, i, ew, ex, iv, b1, ey, b2, b3, b4, aC, H, ez, eA int32
	var eB, eC, iw, ix, iy, iz, iA, b5, eD, eE, iB, b6, iC, iD, iE, eF int32
	var be, iF, iG, iH, iI, iJ, aD, eG, eH, eI, eJ, eK, eL, eM, b7, iK int32
	var iL, iM, b8, b9, iN, iO, eN, eO, iP, iQ, eP, iR, iS, iT, V, ca int32
	var iU, iV, O, iW, eQ, iX, eR, iY, iZ, D, eS, eT, i0, i1, an, ao int32
	var eU, eV, cb, cc, eW, eX, W, aE, bf, bg, eY, ap, eZ, e0, cd, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, i2, i3, fb, i4, i5, i6, X int32
	var fc, i7, i8, ce, fd, fe, ff, fg, cf, fh, fi, fj, y, fk, fl, i9 int32
	var ja, fm, aq, fn, fo, fp, fq, fr, jb, jc, fs, ft, fu, fv, fw, jd int32
	var je, jf, fx, fy, jg, jh, ji, jj, fz, fA, jk, jl, fB, ar, fC, fD int32
	var fE, fF, fG, jm, jn, fH, fI, fJ, fK, fL, jo, jp, jq, fM, fN, jr int32
	var js, jt, ju, fO, fP, jv, jw, jx, fQ, jy, jz, jA, jB, fR, fS, fT int32
	var jC, jD, jE, fU, jF, fV, jG, jH, fW, jI, fX, cg, jJ, aF, fY, jK int32
	var jL, z, fZ, f0, f1, f2, jM, f3, f4, jN, jO, A, f5, ch, f6, f7 int32
	var f8, jP, jQ, jR, f9, ga, jS, jT, jU, jV, jW, jX, jY, jZ, gb, j0 int32
	var j1, j2, j3, j4, gc, gd, I, aG, aH, j5, j6, aI, ge, gf, gg, gh int32
	var ci, gi, gj, gk, aJ, gl, gm, t, u, v, aK, aL, gn, gp, gq, cj int32
	var ck, aM, bh, cl, cm, cn, bi, bj, bk, gr, gs, Y, bl, gt, gu, gv int32
	var gw, gx, gy, gz, co, aN, cp, cq, cr, cs, ct, cu, gA, gB, aO, aP int32
	var aQ, aR, aS, aT, aU, j, k, r, l, n, o, p, q, bm, gC, gD int32
	var bn, gE, gF, bo, gG, gH, bp, gI, gJ, gK, cv, bq, br, bs, bt, bu int32
	var bv, bw, bx, gL, gM, Z, aa, ab, ac, ad, ae, af, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, gW, gX, gY, by, gZ, g0, bz, g1, g2, aV, bA int32
	var j7, j8, j9, bB, g3, g4, bC, g5, g6, g7, aW int32
	var ka int64
	_, _, _, _, _, _, _ = he, hG, jf, jq, jx, jE, j9
	g8 = m.G0
	b = g8 - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	cw = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g9
	ka = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ka
	if l3 == 0 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto f
	}
	if aX == 0 {
		goto P
	}
	cx = l1 + l2<<2
	switch l2 {
	case 0:
		goto aY
	case 1:
		goto Q
	case 2:
		goto aZ
	default:
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY + 76640
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aY + 27635
	hc = m.G15
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, aY+124861, b+80)
	a = m.M
g:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bC == 0 {
		goto p
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g5 {
		goto p
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = g6
	if g6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
p:
	g7 = m.G1
	Fn8765(m, g7+76600, 1604, g7+3787)
	a = m.M
	aW = 0
h:
	m.G0 = b + 192
	return aW
f:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bB == 0 {
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < g3 {
		goto g
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = g4
	if g4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA + 76640
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA + 27635
	j7 = m.G15
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_Format(m, j8, bA+124861, b+112)
	a = m.M
	goto f
a1:
	aV = ag + 2
	goto c
a2:
	aV = ag + 3
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+140))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = J
	hm = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[419])))
	hn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if cI == J {
		goto a3
	}
	ho = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, d, cH)
	a = m.M
	E = ho
a4:
	cJ = 0
	if E != 0 {
		goto a5
	}
	ai = 0
	j = ai
	k = ai
	r = 1613
	l = ai
	n = ai
	o = cJ
	p = ai
	q = ai
a:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bm == 0 {
		goto q
	}
	gC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gC {
		goto q
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gD
	if gD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bn == 0 {
		goto r
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gE {
		goto r
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gF
	if gF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bo == 0 {
		goto s
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gG {
		goto s
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gH
	if gH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bp == 0 {
		goto t
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gI {
		goto t
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gJ
	if gJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
t:
	gK = m.G1
	Fn8765(m, gK+76600, r, gK+3787)
	a = m.M
	cv = 0
	if l == cv {
		Z = j
		aa = k
		ab = n
		ac = o
		ad = p
		ae = q
		af = cv
		goto u
	}
	bq = j
	br = k
	bs = l
	bt = n
	bu = o
	bv = p
	bw = q
	bx = cv
a6:
	gL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gL {
		Z = bq
		aa = br
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		goto u
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gM
	if gM != 0 {
		Z = bq
		aa = br
		ab = bt
		ac = bu
		ad = bv
		ae = bw
		af = bx
		goto u
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	Z = bq
	aa = br
	ab = bt
	ac = bu
	ad = bv
	ae = bw
	af = bx
u:
	if ab == 0 {
		goto v
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gN {
		goto v
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gO
	if gO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if aa == 0 {
		goto w
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gP {
		goto w
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gQ
	if gQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gR {
		goto x
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gS
	if gS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if Z == 0 {
		goto y
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gT {
		goto y
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gU
	if gU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	if ac == 0 {
		goto z
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gV {
		goto z
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gW
	if gW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	if ae == 0 {
		goto A
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gX {
		goto A
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gY
	if gY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if by == 0 {
		goto B
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gZ {
		goto B
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = g0
	if g0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
B:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bz == 0 {
		aW = af
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g1 {
		aW = af
		goto h
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g2
	if g2 != 0 {
		aW = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aW = af
	goto h
R:
	cC = (2 - l2) & 3
	if cC == 0 {
		bJ = l2
		goto a7
	}
	bH = l2
	bI = b + 136 + l2<<2
	cD = cC
a8:
	hh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if hh == 0 {
		aV = bH
		goto c
	}
	cE = bH + 1
	cF = cD + -1
	if cF != 0 {
		bH = cE
		bI = bI + 4
		cD = cF
		goto a8
	}
	bJ = cE
a7:
	if uint32(l2+1) < 3 {
		goto i
	}
	ag = bJ
	ah = b + 136 + bJ<<2
a9:
	hi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if hi == 0 {
		aV = ag
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if hj != 0 {
		goto ba
	}
	aV = ag + 1
	goto c
aY:
	hf = m.G1
	hg = Fn8903(m, l3, cx, b+144, b+136, l2, aX, hf+76640)
	a = m.M
	if hg < 0 {
		goto f
	}
	goto R
P:
	if l2 != 2 {
		goto a0
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cA + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cB + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bG
	goto i
Q:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cz {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cz + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bE
	ha = m.G1
	hb = Fn8903(m, l3, cx, b+144, b+136, l2, aX, ha+76640)
	a = m.M
	if hb < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto R
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cy {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cy + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	goto Q
ba:
	hk = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if hk == 0 {
		goto a1
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if hl == 0 {
		goto a2
	}
	cG = ag + 4
	if cG != 2 {
		ag = cG
		ah = ah + 16
		goto a9
	}
	goto i
a3:
	hp = m.Env.PyObject_GetAttr(m, d, cH)
	a = m.M
	E = hp
	goto a4
a5:
	hq = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[420])))
	hr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(hr)+64))
	if cL == 0 {
		goto bf
	}
	hs = m.G1
	ht = m.Env.Py_EnterRecursiveCall(m, hs+12782)
	a = m.M
	if ht != 0 {
		goto S
	}
	cM = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, E, cK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cM != 0 {
		g = cM
		goto T
	}
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu != 0 {
		goto S
	}
	hv = m.G1
	hw = m.G20
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	m.Env.PyErr_SetString(m, hx, hv+51519)
	a = m.M
S:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cN
	cP = cN
bg:
	gw = E
	gx = 1613
	gy = 0
	gz = cP
bh:
	co = 0
	aN = gw
	cp = co
	cq = gx
	cr = gy
	cs = co
	ct = gz
	cu = co
U:
	gA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gA {
		goto V
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gB
	if gB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
V:
	aO = cp
	aP = cq
	aQ = ct
	aR = cr
	aS = cJ
	aT = cs
	aU = cu
j:
	j = aU
	k = aO
	r = aP
	l = aQ
	n = aR
	o = aS
	p = aT
	q = 0
	goto a
T:
	cQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cQ {
		goto W
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cR
	if cR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	cS = 0
	cT = m.Env.PyList_New(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cT
	if cT != 0 {
		goto bi
	}
	as = 0
	j = as
	k = as
	r = 1614
	l = g
	n = cS
	o = as
	p = as
	q = as
	goto a
bf:
	cO = 0
	bK = m.Env.PyObject_Call(m, E, cK, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bK
	if bK != 0 {
		g = bK
		goto T
	}
	cP = cO
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hy = m.G16
	hz = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[421])))
	if cU == hy {
		goto bj
	}
	hA = m.G35
	if cU != hA {
		goto bk
	}
bj:
	hB = Fn8924(m, d, cV)
	a = m.M
	s = hB
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	aZ = 1616
	a0 = 0
	if s == a0 {
		cj = aZ
		ck = a0
		goto C
	}
	hD = m.G5
	if s != hD {
		goto bm
	}
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cW + 20102
	hE = m.G4
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, cW+125025, b)
	a = m.M
	at = 0
	j = at
	k = at
	r = aZ
	l = g
	n = a0
	o = at
	p = at
	q = at
	goto a
bk:
	hC = m.Env.PyObject_GetItem(m, d, cV)
	a = m.M
	s = hC
	goto bl
k:
	gt = 0
	if Y == gt {
		goto D
	}
	gu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gu {
		goto D
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gv
	if gv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	gw = aj
	gx = bl
	gy = gt
	gz = g
	goto bh
X:
	gr = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gr {
		Y = bi
		bl = bj
		goto k
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gs
	if gs != 0 {
		Y = bi
		bl = bj
		goto k
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	Y = bi
	bl = bj
	goto k
Y:
	if cn == 0 {
		Y = cl
		bl = cm
		goto k
	}
	bi = cl
	bj = cm
	bk = cn
	goto X
l:
	cl = R
	cm = bh
	cn = F
	goto Y
C:
	aM = 0
	j = aM
	k = aM
	r = cj
	l = g
	n = ck
	o = aM
	p = aM
	q = aM
	goto a
bm:
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hH = m.G16
	hI = m.G1
	if cX == hH {
		goto bn
	}
	cY = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[422])))
	hJ = m.G35
	if cX != hJ {
		goto bo
	}
bn:
	cZ = m.Env.PyDict_Size(m, s)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c0 <= 1073741823 {
		goto bp
	}
	au = s
	bN = 1
	bO = cZ
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = au
	if au == 0 {
		cj = aZ
		ck = a0
		goto C
	}
	aj = au
	c6 = bN
	c7 = bO
bq:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto aa
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	bP = b + 148
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a3
	K = a3
	L = a3
ab:
	hN = Fn8923(m, aj, c7, b+184, b+176, b+180, c6)
	a = m.M
	switch hN + 1 {
	case 0:
		cl = K
		cm = 1616
		cn = L
		goto Y
	case 1:
		goto br
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if K == 0 {
		goto E
	}
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < da {
		goto E
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = db
	if db != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	F = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if L == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < de {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = de + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	B = m.Env.PyObject_VectorcallMethod(m, hP, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dh
	di = 1617
	if B == dh {
		bh = di
		goto l
	}
	hQ = m.G18
	if B == hQ {
		goto ad
	}
	hR = m.G17
	if B == hR {
		goto ad
	}
	hS = m.G5
	if B != hS {
		goto bt
	}
ad:
	hT = m.G18
	dk = base.B2i32(B == hT)
bu:
	dl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dl {
		goto ae
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dm
	if dm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dn
	if dk == dn {
		K = R
		L = F
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < do {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = do + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	bQ = m.Env.PyObject_VectorcallMethod(m, hV, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bQ
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		goto af
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dq
	if dq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = 1615
	if bQ == dr {
		bh = ds
		goto l
	}
	C = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = C
	if C == 0 {
		bh = ds
		goto l
	}
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dt + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = R
	du = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < du {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = du + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hW = *(*int32)(unsafe.Add(a, uint32(av)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if hW <= bR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bR + 1
	hX = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(hX+bR<<2))) = C
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	K = R
	L = F
	goto ab
ag:
	aj = P
	c6 = c2
	c7 = 0
	goto bq
bo:
	if cY == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = s
	c2 = 0
	P = m.Env.PyObject_VectorcallMethod(m, cY, b+144, int32(-2147483647), c2)
	a = m.M
	if P != 0 {
		goto bB
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Q
	j = Q
	k = Q
	r = aZ
	l = g
	n = Q
	o = Q
	p = Q
	q = Q
	goto a
bp:
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + c1
	au = s
	bN = c1
	bO = cZ
	goto Z
m:
	au = a1
	bN = 0
	bO = a2
	goto Z
bA:
	hM = m.Env.PyObject_GetIter(m, s)
	a = m.M
	a1 = hM
	a2 = 0
	goto m
bB:
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hK = m.G13
	if c3 == hK {
		goto ag
	}
	hL = m.G14
	if c3 == hL {
		goto ag
	}
	bL = m.Env.PyObject_GetIter(m, P)
	a = m.M
	bM = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c4 {
		a1 = bL
		a2 = bM
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c5
	if c5 != 0 {
		a1 = bL
		a2 = bM
		goto m
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	a1 = bL
	a2 = bM
	goto m
br:
	dx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dx {
		goto ah
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dy
	if dy != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	Fn8733(m, L)
	a = m.M
	Fn8733(m, K)
	a = m.M
	hZ = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[425])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+188))
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dA == 0 {
		goto bC
	}
	h1 = m.T0[dA].(func(*base.Module, int32, int32) int32)(m, c, dz)
	a = m.M
	S = h1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = S
	dB = 1619
	if S == 0 {
		cj = dB
		ck = h
		goto C
	}
	dC = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[426])))
	dD = Fn8929(m, S, h4)
	a = m.M
	if dD < dC {
		a9 = dC
		ba = dB
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dE {
		goto ai
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dF
	if dF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dG
	if dD == dG {
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dH {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dI + 1
bF:
	bS = 0
	ak = m.Env.PyList_New(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	if ak == bS {
		gp = bS
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	dJ = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	al = m.Env.PyObject_VectorcallMethod(m, h6, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = al
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dK {
		goto ak
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dL
	if dL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
al:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	if al == bT {
		gp = bT
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = al
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	am = m.Env.PyObject_VectorcallMethod(m, h8, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = am
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto am
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dQ {
		goto an
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dR
	if dR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a4
	dS = 1620
	if am == a4 {
		a9 = a4
		ba = dS
		goto n
	}
	h9 = m.Env.PyList_Extend(m, h, am)
	a = m.M
	if h9 == -1 {
		a9 = a4
		ba = dS
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dV + 1
bG:
	dW = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	dX = 0
	f = m.Env.PyObject_VectorcallMethod(m, ib, b+144, int32(-2147483646), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		goto ao
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if f != 0 {
		goto bH
	}
	a5 = 0
	j = a5
	k = a5
	r = 1621
	l = g
	n = h
	o = a5
	p = dX
	q = a5
	goto a
bt:
	dj = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dj < 0 {
		bh = di
		goto l
	}
	dk = dj
	goto bu
by:
	hY = m.Env.PyList_Append(m, av, C)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dv {
		goto ap
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dw
	if dw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	if hY == 0 {
		goto bz
	}
	bi = R
	bj = 1614
	bk = F
	goto X
bC:
	h2 = m.Env.PyObject_GetAttr(m, c, dz)
	a = m.M
	S = h2
	goto bD
aj:
	gq = 0
	aN = c
	cp = gp
	cq = 1620
	cr = h
	cs = gq
	ct = g
	cu = gq
	goto U
bI:
	ec = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ec {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ec + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	bX = 0
	U = m.Env.PyObject_VectorcallMethod(m, im, b+144, int32(-2147483646), bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = U
	ed = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ed {
		goto H
	}
	bY = ed + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bY
	if bY != 0 {
		ef = bY
		goto bK
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ee {
		goto H
	}
	ef = ee
bK:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eg
	if eg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eh
	if U == eh {
		goto o
	}
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[431])))
	x = Fn9034(m, U, io)
	a = m.M
	if x == 0 {
		goto o
	}
	ip = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[432])))
	G = Fn9034(m, U, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = G
	if G == 0 {
		goto aq
	}
	ir = *(*int32)(unsafe.Add(a, uint32(G)+4))
	is = m.G12
	if ir == is {
		goto bL
	}
	aA = G
	em = bP
	b0 = 0
	en = -2147483648
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	aB = Fn8758(m, aA, em, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aB
	Fn8733(m, b0)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eo {
		goto ar
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ep
	if ep != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ar:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eq
	if aB == eq {
		goto aq
	}
	er = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < er {
		goto as
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = es
	if es != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
as:
	et = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < et {
		goto at
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eu
	if eu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
at:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn8941(m, bd, b+168, b+164, b+160)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	i = m.Env.PyObject_VectorcallMethod(m, iu, b+144, int32(-2147483646), int32(0))
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto au
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	if ex != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	if i != 0 {
		goto bO
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn8733(m, iv)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b1
	ey = m.G1
	Fn8765(m, ey+76600, 1624, ey+3787)
	a = m.M
	Fn8918(m, bd, b+188, b+176, b+172)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b4
	aC = m.Env.PyTuple_FromArray(m, b+144, int32(3))
	a = m.M
	if aC == b1 {
		goto I
	}
	H = Fn8801(m, x, aC)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ez {
		goto av
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eA
	if eA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	eB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eB {
		goto aw
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eC
	if eC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aw:
	if H == 0 {
		goto I
	}
	iw = m.G18
	if H == iw {
		goto ax
	}
	ix = m.G17
	if H == ix {
		goto ax
	}
	iy = m.G5
	if H != iy {
		goto bP
	}
ax:
	iz = m.G18
	b5 = base.B2i32(H == iz)
bQ:
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eD {
		goto ay
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eE
	if eE != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ay:
	if b5 < 0 {
		goto I
	}
	if b5 != 0 {
		goto bR
	}
	iB = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8790(m, iB, b2, b3, b4)
	a = m.M
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
I:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn8939(m, bd, iC, iD, iE)
	a = m.M
	eF = 0
	j = b1
	k = f
	r = az
	l = g
	n = h
	o = eF
	p = e
	q = eF
	goto a
az:
	bW = 0
	j = bW
	k = f
	r = ea
	l = g
	n = h
	o = bW
	p = eb
	q = bW
	goto a
bS:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d7
	ih = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[434])))
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(ii)+72))
	if d9 == d7 {
		goto bT
	}
	ij = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	w = ij
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = w
	az = 1623
	if w != 0 {
		goto bI
	}
	ea = az
	eb = e
	goto az
n:
	bb = 0
	j = bb
	k = a9
	r = ba
	l = g
	n = h
	o = bb
	p = bb
	q = bb
	goto a
bH:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	d0 = 1622
	ic = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[435])))
	N = Fn8752(m, id)
	a = m.M
	if N == a6 {
		ea = d0
		eb = a6
		goto az
	}
	ie = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ig = m.G12
	if ie == ig {
		goto bV
	}
	T = N
	a7 = -2147483647
	ay = 0
	a8 = bP
J:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	e = Fn8758(m, T, a8, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	Fn8733(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d5 {
		goto aA
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d6
	if d6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	if e != 0 {
		goto bS
	}
	a9 = f
	ba = d0
	goto n
bV:
	aw = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d1 + 1
bW:
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2 + 1
bX:
	bU = 2
	bV = b + 144
	d3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d3 {
		T = aw
		a7 = bU
		ay = ax
		a8 = bV
		goto J
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d4
	if d4 != 0 {
		T = aw
		a7 = bU
		ay = ax
		a8 = bV
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	T = aw
	a7 = bU
	ay = ax
	a8 = bV
	goto J
bT:
	ik = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	w = ik
	goto bU
o:
	gn = 0
	j = bX
	k = f
	r = az
	l = g
	n = h
	o = gn
	p = e
	q = gn
	goto a
d:
	j = i
	k = f
	r = aK
	l = g
	n = h
	o = 0
	p = e
	q = aL
	goto a
aB:
	b8 = 0
	b9 = 1632
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[436])))
	eN = m.Env.PySequence_Contains(m, d, iO)
	a = m.M
	if eN < b8 {
		aK = b9
		aL = b8
		goto d
	}
	if eN != 1 {
		goto aC
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iP = m.G16
	iQ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[436])))
	if eO == iP {
		goto bY
	}
	iR = m.G35
	if eO != iR {
		goto bZ
	}
bY:
	iS = Fn8924(m, d, eP)
	a = m.M
	V = iS
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	if V == 0 {
		aK = b9
		aL = b8
		goto d
	}
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[437])))
	O = Fn8752(m, iV)
	a = m.M
	if O == ca {
		aK = b9
		aL = ca
		goto d
	}
	iW = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[438])))
	iX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iX)+72))
	if eR == 0 {
		goto b1
	}
	iY = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, O, eQ)
	a = m.M
	D = iY
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if D != 0 {
		goto b3
	}
	aN = O
	cp = f
	cq = 1632
	cr = h
	cs = e
	ct = g
	cu = i
	goto U
bR:
	Fn8733(m, b2)
	a = m.M
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b7
	Fn8733(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = b7
	Fn8733(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	iK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	iM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn8939(m, bd, iK, iL, iM)
	a = m.M
	goto aB
aq:
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eK {
		goto o
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	if eL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	eM = 0
	j = bX
	k = f
	r = az
	l = g
	n = h
	o = eM
	p = e
	q = eM
	goto a
bL:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ei {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ei + 1
b4:
	ej = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ej {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ej + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bc
	ek = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ek {
		goto aD
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = el
	if el != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	aA = bc
	em = b + 144
	b0 = bZ
	en = 1
	goto bM
bO:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = be
	iF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn8733(m, iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = be
	iG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn8733(m, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = be
	iH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn8733(m, iH)
	a = m.M
	iI = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[439])))
	aD = Fn8801(m, x, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	eG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eG {
		goto aE
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eH
	if eH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	if aD == 0 {
		aK = az
		aL = be
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto aF
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	goto aB
bP:
	iA = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	b5 = iA
	goto bQ
K:
	fk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fk {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fk + 1
b6:
	fl = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	fm = 0
	aq = m.Env.PyObject_VectorcallMethod(m, ja, b+144, int32(-2147483646), fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aq
	fn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fn {
		goto aG
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fo
	if fo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fp
	fq = 1637
	if aq == fp {
		t = f
		u = fq
		v = fm
		goto b
	}
	fr = 0
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[441])))
	fs = Fn8929(m, aq, jc)
	a = m.M
	if fs < fr {
		t = f
		u = fq
		v = fr
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ft {
		goto aH
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fu
	if fu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aH:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fv
	if fs == fv {
		goto b7
	}
	if i != 0 {
		goto b8
	}
	fw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fw + 79878
	jd = m.G41
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, fw+9038, b+64)
	a = m.M
	fx = 0
	j = fx
	k = f
	r = 1638
	l = g
	n = h
	o = y
	p = e
	q = fx
	goto a
aC:
	fh = m.G18
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < fi {
		y = fh
		goto K
	}
	fj = m.G18
	*(*int32)(unsafe.Add(a, uint32(fj))) = fi + 1
	y = fj
	goto K
bZ:
	iT = m.Env.PyObject_GetItem(m, d, eP)
	a = m.M
	V = iT
	goto b0
b1:
	iZ = m.Env.PyObject_GetAttr(m, O, eQ)
	a = m.M
	D = iZ
	goto b2
b3:
	eS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eS {
		goto aI
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eT
	if eT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aI:
	i0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i1 = m.G12
	if i0 == i1 {
		goto b9
	}
	W = D
	aE = 0
	bf = -2147483648
	bg = bP
L:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	ap = Fn8758(m, W, bg, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ap
	Fn8733(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eZ {
		goto aJ
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e0
	if e0 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aJ:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cd
	e1 = 1632
	if ap == cd {
		aO = f
		aP = e1
		aQ = g
		aR = h
		aS = cd
		aT = e
		aU = i
		goto j
	}
	e2 = 0
	e3 = Fn8953(m, V, ap)
	a = m.M
	if e3 < e2 {
		aO = f
		aP = e1
		aQ = g
		aR = h
		aS = e2
		aT = e
		aU = i
		goto j
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e4 {
		goto aK
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e5
	if e5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e6 {
		goto aL
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e7
	if e7 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aL:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	if e3 == e8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e9 + 1
ca:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i2 = m.G16
	i3 = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[436])))
	if fa == i2 {
		goto cb
	}
	i4 = m.G35
	if fa != i4 {
		goto cc
	}
cb:
	i5 = Fn8924(m, d, fb)
	a = m.M
	X = i5
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = X
	fc = 1633
	if X != 0 {
		goto ce
	}
	aO = f
	aP = fc
	aQ = g
	aR = h
	aS = 0
	aT = e
	aU = i
	goto j
b9:
	an = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eU {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = eU + 1
cf:
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eV {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eV + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ao
	cb = 1
	cc = b + 144
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		W = ao
		aE = an
		bf = cb
		bg = cc
		goto L
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		W = ao
		aE = an
		bf = cb
		bg = cc
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	W = ao
	aE = an
	bf = cb
	bg = cc
	goto L
cc:
	i6 = m.Env.PyObject_GetItem(m, d, fb)
	a = m.M
	X = i6
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	ce = m.Env.PyObject_VectorcallMethod(m, i8, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ce
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto aM
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fe
	if fe != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ff {
		goto aN
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fg
	if fg != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cf
	if ce == cf {
		aK = fc
		aL = cf
		goto d
	}
	y = ce
	goto K
b:
	j = i
	k = t
	r = u
	l = g
	n = h
	o = y
	p = e
	q = v
	goto a
M:
	ju = m.G5
	if f == ju {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fO {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fO + 1
ci:
	if i != 0 {
		goto cj
	}
	fP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fP + 79878
	jv = m.G41
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_Format(m, jw, fP+9038, b+32)
	a = m.M
	fQ = 0
	j = fQ
	k = f
	r = 1645
	l = g
	n = h
	o = y
	p = e
	q = fQ
	goto a
b7:
	fz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fz {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fz + 1
ck:
	fA = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	fB = 0
	ar = m.Env.PyObject_VectorcallMethod(m, jl, b+144, int32(-2147483646), fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ar
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fC {
		goto aO
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fD
	if fD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aO:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fE
	fF = 1639
	if ar == fE {
		t = f
		u = fF
		v = fB
		goto b
	}
	fG = 0
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[443])))
	fH = Fn8929(m, ar, jn)
	a = m.M
	if fH < fG {
		t = f
		u = fF
		v = fG
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fI {
		goto aP
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fJ
	if fJ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aP:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fK
	if fH == fK {
		goto M
	}
	if i != 0 {
		goto cl
	}
	fL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fL + 79878
	jo = m.G41
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_Format(m, jp, fL+9038, b+48)
	a = m.M
	fM = 0
	j = fM
	k = f
	r = 1640
	l = g
	n = h
	o = y
	p = e
	q = fM
	goto a
b8:
	fy = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[444])))
	ji = m.G17
	jj = m.Env.PyObject_SetItem(m, i, jh, ji)
	a = m.M
	if fy <= jj {
		goto M
	}
	t = f
	u = 1638
	v = fy
	goto b
cl:
	fN = 0
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[444])))
	jt = m.Env.PyObject_SetItem(m, i, js, y)
	a = m.M
	if fN <= jt {
		goto M
	}
	t = f
	u = 1640
	v = fN
	goto b
aQ:
	t = f
	u = 1645
	v = gm
	goto b
e:
	gl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gl {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gl + 1
cm:
	bq = i
	br = f
	bs = g
	bt = h
	bu = y
	bv = e
	bw = aJ
	bx = i
	goto a6
aR:
	if gc == 0 {
		goto cn
	}
	gd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gd {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gd + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	aH = e
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, j6, b+144, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aI
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		goto aS
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gg {
		goto aT
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gh
	if gh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ci
	if aI == ci {
		gm = ci
		goto aQ
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gi {
		goto aU
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gj
	if gj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aU:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gk
	aJ = gk
	goto e
ch:
	if i != 0 {
		goto cq
	}
	fT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fT + 79878
	jC = m.G41
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_Format(m, jD, fT+9038, b+16)
	a = m.M
	fU = 0
	jF = m.G5
	j = fU
	k = jF
	r = 1646
	l = g
	n = h
	o = y
	p = e
	q = fU
	goto a
cj:
	jy = m.G18
	if e == jy {
		goto aV
	}
	jz = m.G17
	if e == jz {
		goto aV
	}
	jA = m.G5
	if e != jA {
		goto cr
	}
aV:
	jB = m.G18
	gc = base.B2i32(e == jB)
	goto aR
cr:
	fR = 0
	fS = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if fR <= fS {
		gc = fS
		goto aR
	}
	gm = fR
	goto aQ
cq:
	fV = 0
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[444])))
	fW = m.Env.PySequence_Contains(m, i, jH)
	a = m.M
	jI = m.G5
	if !(fV <= fW) {
		t = jI
		u = 1646
		v = fV
		goto b
	}
	if fW != 0 {
		aJ = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fX {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fX + 1
cs:
	cg = 1647
	jJ = m.G5
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		t = jJ
		u = cg
		v = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	fY = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	z = m.Env.PyObject_VectorcallMethod(m, jL, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	fZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fZ {
		goto aW
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f0
	if f0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aX:
	jM = m.G5
	if z == 0 {
		t = jM
		u = cg
		v = 0
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f3 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = f3 + 1
ct:
	f4 = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	A = m.Env.PyObject_VectorcallMethod(m, jO, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	f5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if f5 < 1073741824 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	jP = m.G5
	if A != 0 {
		goto cv
	}
	aO = jP
	aP = cg
	aQ = g
	aR = h
	aS = y
	aT = e
	aU = i
	goto j
cu:
	ch = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch == 0 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f7 = ch
cx:
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f8
	if f8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto N
cw:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto N
	}
	f7 = f6
	goto cx
cv:
	jQ = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[441])))
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = f9
	ga = Fn8929(m, A, jR)
	a = m.M
	jS = m.G5
	if !(f9 <= ga) {
		t = jS
		u = 1648
		v = A
		goto b
	}
	if ga == 0 {
		goto cy
	}
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[444])))
	jV = m.G17
	jW = m.Env.PyObject_SetItem(m, i, jU, jV)
	a = m.M
	jX = m.G5
	if 0 <= jW {
		aJ = A
		goto e
	}
	t = jX
	u = 1649
	v = A
	goto b
cy:
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[443])))
	gb = Fn8929(m, A, jZ)
	a = m.M
	j0 = m.G5
	if !(0 <= gb) {
		t = j0
		u = 1650
		v = A
		goto b
	}
	if gb == 0 {
		aJ = A
		goto e
	}
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[444])))
	j3 = m.Env.PyObject_SetItem(m, i, j2, y)
	a = m.M
	j4 = m.G5
	if 0 <= j3 {
		aJ = A
		goto e
	}
	t = j4
	u = 1651
	v = A
	goto b
cn:
	I = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = I
	if I == 0 {
		t = f
		u = 1645
		v = 0
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG < 1073741824 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
O:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aH = I
	goto cp
cz:
	*(*int32)(unsafe.Add(a, uint32(I))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = I
	if aG == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aG
	if aG != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto O
}
func Fn11163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jq, b, bL, jr, cT, cU, ee, cV, ef, cW, eg, cX, eh, cY, ei, cZ int32
	var ej, c0, js, jt, ek, ju, el, jv, em, bM, en, jw, eo, jx, ep, bN int32
	var eq, jy, er, jz, es, bO, et, jA, eu, jB, ev, bP, jC, c1, jD, z int32
	var bQ, ew, ex, bR, ey, ez, eA, bS, eB, eC, eD, eE, bT, eF, c2, c3 int32
	var c4, c5, c6, eG, c7, eH, jE, eI, jF, eJ, c8, jG, eK, jH, eL, c9 int32
	var jI, eM, jJ, eN, da, jK, eO, jL, eP, bf, jM, eQ, eR, jN, jO, jP int32
	var D, l, d, E, eS, jQ, g, jR, db, jS, bg, eT, eU, jT, jU, jV int32
	var eV, F, jW, jX, dc, dd, eW, eX, eY, eZ, aF, e0, e1, aa, jY, ab int32
	var e2, h, e3, e4, e5, e6, e7, e8, e9, fa, fb, bh, fc, jZ, de, j0 int32
	var bi, fd, fe, j1, j2, j3, ff, n, fg, j4, df, j5, bj, fh, fi, j6 int32
	var j7, j8, fj, c, bk, j9, fk, ka, kb, dg, fl, kc, dh, fm, di, G int32
	var kd, ke, kf, kg, kh, bU, fn, fo, ki, fp, kj, bV, dj, fq, fr, fs int32
	var ft, fu, bl, fv, dk, dl, dm, kk, kl, dn, fw, km, do, fx, kn, dp int32
	var fy, dq, H, ko, kp, kq, kr, ks, bW, fz, fA, kt, ku, kv, kw, kx int32
	var fB, ky, kz, kA, kB, kC, fC, kD, kE, kF, kG, I, kH, kI, kJ, kK int32
	var kL, bX, fD, fE, dr, ds, Q, fF, kM, kN, fG, dt, e, fH, fI, fJ int32
	var kO, fK, kP, fL, kQ, kR, J, fM, du, kS, fN, kT, fO, kU, kV, bm int32
	var fP, fQ, r, kW, fR, kX, fS, kY, fT, kZ, k0, K, k1, fU, k2, fV int32
	var k3, k4, bn, fW, fX, fY, o, k5, fZ, k6, f0, k7, f1, k8, k9, L int32
	var f2, f3, la, f4, lb, f5, lc, ld, bo, f6, f7, u, le, f8, lf, f9 int32
	var lg, lh, N, ga, dv, li, gb, lj, gc, lk, ll, ac, gd, ge, gf, gg int32
	var gh, aG, lm, ln, dw, dx, gi, gj, gk, gl, ad, aH, gm, gn, lo, ae int32
	var gp, i, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var aI, gE, gF, gG, gH, gI, gJ, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var gK, lp, dH, lq, bp, gL, gM, lr, ls, lt, gN, v, lu, lv, lw, lx int32
	var gO, gP, gQ, gR, ly, gS, lz, gT, lA, lB, O, lC, gU, lD, gV, lE int32
	var lF, A, gW, gX, gY, bq, B, lG, lH, dI, dJ, gZ, g0, g1, g2, aJ int32
	var g3, af, g4, lI, ag, g5, j, g6, g7, g8, g9, ha, hb, hc, hd, dK int32
	var he, hf, hg, bY, lJ, hh, lK, hi, lL, lM, s, hj, lN, ah, hk, lO int32
	var lP, f, hl, hm, hn, ho, hp, hq, dL, hr, lQ, lR, lS, lT, hs, ht int32
	var hu, lU, dM, lV, br, hv, hw, lW, lX, lY, hx, hy, w, P, p, hz int32
	var lZ, l4, hA, hB, hC, bZ, l5, hD, hE, dN, t, b0, x, ai, l6, l7 int32
	var hF, l8, dO, hG, dP, hH, dQ, hI, dR, hJ, hK, l9, ma, mb, hL, hM int32
	var hN, hO, dS, mc, md, y, hP, hQ, hR, me, mf, hS, hT, hU, hV, mg int32
	var b1, dT, hW, C, mh, hX, mi, mj, dU, hY, mk, ml, mm, mn, dV, hZ int32
	var b2, h0, h1, h2, h3, dW, q, h4, h5, h6, h7, mo, mp, bs, bt, h8 int32
	var h9, dX, dY, ia, ib, R, aj, b3, b4, ak, ic, id, ie, ig, mq, dZ int32
	var mr, d0, ih, ii, b5, bu, d1, ij, ik, b6, b7, b8, aK, aL, aM, aN int32
	var d2, il, im, in, io, ip, d3, d4, d5, d6, iq, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, ir, is, b9, al, ca, cb, cc, cd, ce, cf, it, iu int32
	var iv, iw, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, d7, d8, d9, ix int32
	var iy, iz, ea, iA, iB, iC, iD, iE, eb, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, iF, iG, am, an, ao, ap, aq, ar, as, at, au, av, iH int32
	var iI, a7, S, a8, a9, ba, bb, bc, bd, be, iJ, iK, cq, cr, cs, ct int32
	var cu, cv, cw, cx, iL, iM, bv, bw, bx, by, bz, bA, bB, cy, cz, cA int32
	var cB, cC, cD, cE, iN, iO, bC, bD, bE, cF, bF, bG, iP, iQ, ec, aw int32
	var ax, ay, az, iR, T, U, V, W, X, Y, iS, iT, aA, aB, aC, aD int32
	var aE, iU, iV, iW, iX, iY, iZ, Z, k, cG, i0, i1, cH, i2, i3, cI int32
	var i4, i5, cJ, i6, i7, cK, i8, i9, cL, ja, jb, jc, cM, ms, mt, mu int32
	var cN, jd, je, cO, jf, jg, cP, jh, ji, cQ, jj, jk, cR, jl, jm, cS int32
	var jn, jo, jp, bH, bI int32
	var ed, mv, mw, mx int64
	var my, mz, bJ, bK float64
	_, _, _ = jM, jP, mu
	jq = m.G0
	b = jq - 128
	m.G0 = b
	ed = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ed
	bL = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jr
	mv = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[450])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mx
	if l3 == 0 {
		goto ad
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cT < 0 {
		goto t
	}
	if cT == 0 {
		goto ad
	}
	switch l2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	case 5:
		goto aj
	case 6:
		goto bg
	default:
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bf + 22904
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 27635
	jM = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bi
	}
	eQ = bf + 6745
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eQ
	if l2 < 2 {
		goto bk
	}
	eR = 6
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eR
	jN = m.G15
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	jP = m.Env.PyErr_Format(m, jO, bf+124861, b)
	a = m.M
i:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cO == 0 {
		goto u
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jf {
		goto u
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jg
	if jg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
u:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cP == 0 {
		goto v
	}
	jh = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jh {
		goto v
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ji
	if ji != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
v:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cQ == 0 {
		goto w
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < jj {
		goto w
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = jk
	if jk != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
w:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cR == 0 {
		goto x
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jl {
		goto x
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jm
	if jm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
x:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cS == 0 {
		goto y
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jn {
		goto y
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = jo
	if jo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
y:
	jp = m.G1
	Fn11051(m, jp+22866, 50, jp+2158)
	a = m.M
	bH = 0
	bI = b
j:
	m.G0 = bI + 128
	return bH
t:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cN == 0 {
		goto i
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jd {
		goto i
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = je
	if je != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	goto i
ak:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cM + 22904
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cM + 27635
	ms = m.G15
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, cM+124861, b+32)
	a = m.M
	goto t
g:
	eS = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	jR = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[452])))
	db = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[453])))
	jS = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, jR, db, jS)
	a = m.M
	if bg == 0 {
		goto bm
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eT {
		F = bg
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eT + 1
	F = bg
al:
	jW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jX = m.G12
	if jW == jX {
		goto bn
	}
	aF = F
	e0 = b + 68
	e1 = -2147483648
	aa = 0
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	jY = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[454])))
	if ab == 0 {
		fa = aF
		fb = aa
		goto bp
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e2 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = e2 + 1
bq:
	h = m.Env.PyObject_Vectorcall(m, aF, e0, e1, ab)
	a = m.M
	if aa == 0 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e3 {
		goto z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e4
	if e4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e5 {
		goto am
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e6
	if e6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		goto an
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
an:
	if h != 0 {
		goto br
	}
	e9 = 0
	fa = e9
	fb = e9
bp:
	bh = 0
	dy = fa
	dz = bh
	dA = bh
	dB = bh
	dC = bh
	dD = fb
	dE = bh
	dF = 59
bs:
	dG = 0
	if dD == dG {
		b9 = dG
		al = dy
		ca = dz
		cb = dA
		cc = dB
		cd = dC
		ce = dE
		cf = dF
		goto A
	}
	aO = dG
	aP = dy
	aQ = dz
	aR = dA
	aS = dB
	aT = dC
	aU = dD
	aV = dE
	aW = dF
B:
	ir = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ir {
		b9 = aO
		al = aP
		ca = aQ
		cb = aR
		cc = aS
		cd = aT
		ce = aV
		cf = aW
		goto A
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = is
	if is != 0 {
		b9 = aO
		al = aP
		ca = aQ
		cb = aR
		cc = aS
		cd = aT
		ce = aV
		cf = aW
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	b9 = aO
	al = aP
	ca = aQ
	cb = aR
	cc = aS
	cd = aT
	ce = aV
	cf = aW
A:
	it = 0
	if al == it {
		goto C
	}
	iu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iu {
		goto C
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iv
	if iv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	iw = 0
	aX = b9
	aY = ca
	aZ = cb
	a0 = cc
	a1 = cd
	a2 = iw
	a3 = ce
	a4 = cf
	a5 = it
	a6 = iw
k:
	if aZ == 0 {
		am = aX
		an = aY
		ao = b
		ap = a0
		aq = a1
		ar = a2
		as = a3
		at = a4
		au = a5
		av = a6
		goto D
	}
	cg = aX
	ch = aY
	ci = aZ
	cj = a0
	ck = a1
	cl = a2
	cm = a3
	cn = a4
	co = a5
	cp = a6
bt:
	iF = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iF {
		am = cg
		an = ch
		ao = b
		ap = cj
		aq = ck
		ar = cl
		as = cm
		at = cn
		au = co
		av = cp
		goto D
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iG
	if iG != 0 {
		am = cg
		an = ch
		ao = b
		ap = cj
		aq = ck
		ar = cl
		as = cm
		at = cn
		au = co
		av = cp
		goto D
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	am = cg
	an = ch
	ao = b
	ap = cj
	aq = ck
	ar = cl
	as = cm
	at = cn
	au = co
	av = cp
D:
	if aq == 0 {
		a7 = am
		S = an
		a8 = ao
		a9 = ap
		ba = ar
		bb = as
		bc = at
		bd = au
		be = av
		goto l
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iH {
		a7 = am
		S = an
		a8 = ao
		a9 = ap
		ba = ar
		bb = as
		bc = at
		bd = au
		be = av
		goto l
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iI
	if iI != 0 {
		a7 = am
		S = an
		a8 = ao
		a9 = ap
		ba = ar
		bb = as
		bc = at
		bd = au
		be = av
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	a7 = am
	S = an
	a8 = ao
	a9 = ap
	ba = ar
	bb = as
	bc = at
	bd = au
	be = av
l:
	if S == 0 {
		goto E
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iJ {
		goto E
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iK
	if iK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
E:
	if a9 == 0 {
		bv = a7
		bw = a8
		bx = ba
		by = bb
		bz = bc
		bA = bd
		bB = be
		goto F
	}
	cq = a7
	cr = a8
	cs = a9
	ct = ba
	cu = bb
	cv = bc
	cw = bd
	cx = be
bu:
	iL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iL {
		bv = cq
		bw = cr
		bx = ct
		by = cu
		bz = cv
		bA = cw
		bB = cx
		goto F
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iM
	if iM != 0 {
		bv = cq
		bw = cr
		bx = ct
		by = cu
		bz = cv
		bA = cw
		bB = cx
		goto F
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bv = cq
	bw = cr
	bx = ct
	by = cu
	bz = cv
	bA = cw
	bB = cx
F:
	if bv == 0 {
		bC = bw
		bD = bx
		bE = by
		cF = bz
		bF = bA
		bG = bB
		goto G
	}
	cy = bv
	cz = bw
	cA = bx
	cB = by
	cC = bz
	cD = bA
	cE = bB
bv:
	iN = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < iN {
		bC = cz
		bD = cA
		bE = cB
		cF = cC
		bF = cD
		bG = cE
		goto G
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = iO
	if iO != 0 {
		bC = cz
		bD = cA
		bE = cB
		cF = cC
		bF = cD
		bG = cE
		goto G
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	bC = cz
	bD = cA
	bE = cB
	cF = cC
	bF = cD
	bG = cE
G:
	iP = m.G1
	Fn11051(m, iP+22866, cF, iP+2158)
	a = m.M
	iQ = 0
	if bE != 0 {
		T = iQ
		U = bC
		V = bD
		W = bE
		X = bF
		Y = bG
		goto e
	}
	aA = iQ
	aB = bC
	aC = bD
	aD = bF
	aE = bG
H:
	if aD == 0 {
		goto I
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iU {
		goto I
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iV
	if iV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
I:
	if aE == 0 {
		goto J
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iW {
		goto J
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iX
	if iX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
J:
	if aC == 0 {
		Z = aA
		k = aB
		goto m
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iY {
		Z = aA
		k = aB
		goto m
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iZ
	if iZ != 0 {
		Z = aA
		k = aB
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	Z = aA
	k = aB
m:
	cG = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if cG == 0 {
		goto K
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < i0 {
		goto K
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = i1
	if i1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
K:
	cH = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if cH == 0 {
		goto L
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i2 {
		goto L
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = i3
	if i3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
L:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+104))
	if cI == 0 {
		goto M
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < i4 {
		goto M
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = i5
	if i5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
M:
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if cJ == 0 {
		goto N
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < i6 {
		goto N
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = i7
	if i7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
N:
	cK = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if cK == 0 {
		goto O
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < i8 {
		goto O
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = i9
	if i9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
O:
	cL = *(*int32)(unsafe.Add(a, uint32(k)+116))
	if cL == 0 {
		bH = Z
		bI = k
		goto j
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ja {
		bH = Z
		bI = k
		goto j
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jb
	if jb != 0 {
		bH = Z
		bI = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bH = Z
	bI = k
	goto j
ad:
	z = 0
	switch l2 + -2 {
	case 0:
		c2 = z
		c3 = z
		c4 = z
		c5 = z
		goto ao
	case 1:
		eC = z
		eD = z
		eE = z
		goto ap
	case 2:
		ez = z
		eA = z
		goto aq
	case 3:
		ex = z
		goto ar
	case 4:
		goto bw
	default:
		goto bh
	}
ae:
	c0 = 0
	js = m.G1
	jt = Fn11157(m, l3, l1+l2<<2, b+64, c0, b+96, l2, cT, js+22904, c0)
	a = m.M
	if jt < c0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ek != 0 {
		bM = ek
		goto bx
	}
	ju = m.G5
	el = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < el {
		goto by
	}
	jv = m.G5
	*(*int32)(unsafe.Add(a, uint32(jv))) = el + 1
by:
	em = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = em
	bM = em
bx:
	en = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if en != 0 {
		bN = en
		goto bz
	}
	jw = m.G5
	eo = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < eo {
		goto bA
	}
	jx = m.G5
	*(*int32)(unsafe.Add(a, uint32(jx))) = eo + 1
bA:
	ep = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ep
	bN = ep
bz:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if eq != 0 {
		bO = eq
		goto bB
	}
	jy = m.G5
	er = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < er {
		goto bC
	}
	jz = m.G5
	*(*int32)(unsafe.Add(a, uint32(jz))) = er + 1
bC:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	bO = es
bB:
	et = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if et != 0 {
		bP = et
		goto bD
	}
	jA = m.G5
	eu = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < eu {
		goto bE
	}
	jB = m.G5
	*(*int32)(unsafe.Add(a, uint32(jB))) = eu + 1
bE:
	ev = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ev
	bP = ev
bD:
	if 1 < uint32(l2) {
		D = bN
		l = bP
		d = bM
		E = bO
		goto g
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if jC == 0 {
		jc = l2
		goto ak
	}
	c1 = l2 + 1
	if c1 == 2 {
		D = bN
		l = bP
		d = bM
		E = bO
		goto g
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b+96+c1<<2)))
	if jD == 0 {
		jc = c1
		goto ak
	}
	D = bN
	l = bP
	d = bM
	E = bO
	goto g
af:
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ej = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ej {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ej + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cZ
	goto ae
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ei {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ei + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cY
	goto af
ah:
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < eh {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = eh + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	goto ag
ai:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eg {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eg + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	goto ah
aj:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ef {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ef + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cV
	goto ai
bg:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ee = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ee {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = ee + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cU
	goto aj
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < eG {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = eG + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < eH {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = eH + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c7
	if c4 != 0 {
		c8 = c4
		goto bN
	}
	jE = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < eI {
		goto bO
	}
	jF = m.G5
	*(*int32)(unsafe.Add(a, uint32(jF))) = eI + 1
bO:
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eJ
	c8 = eJ
bN:
	if c2 != 0 {
		c9 = c2
		goto bP
	}
	jG = m.G5
	eK = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < eK {
		goto bQ
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = eK + 1
bQ:
	eL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eL
	c9 = eL
bP:
	if c5 != 0 {
		da = c5
		goto bR
	}
	jI = m.G5
	eM = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < eM {
		goto bS
	}
	jJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eM + 1
bS:
	eN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eN
	da = eN
bR:
	if c3 != 0 {
		D = c9
		l = c3
		d = c8
		E = da
		goto g
	}
	jK = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < eO {
		goto bT
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = eO + 1
bT:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eP
	D = c9
	l = eP
	d = c8
	E = da
	goto g
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eF {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eF + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	c2 = eC
	c3 = eD
	c4 = bT
	c5 = eE
	goto ao
aq:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eB {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eB + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	eC = bS
	eD = ez
	eE = eA
	goto ap
ar:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ey {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ey + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	ez = ex
	eA = bR
	goto aq
bw:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ew {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ew + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bQ
	ex = bQ
	goto ar
bi:
	eQ = bf + 7219
	goto bj
bk:
	eR = 2
	goto bl
e:
	iS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iS {
		aA = T
		aB = U
		aC = V
		aD = X
		aE = Y
		goto H
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iT
	if iT != 0 {
		aA = T
		aB = U
		aC = V
		aD = X
		aE = Y
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aA = T
	aB = U
	aC = V
	aD = X
	aE = Y
	goto H
b:
	iR = m.G1
	Fn11051(m, iR+22866, aw, iR+2158)
	a = m.M
	T = 0
	U = b
	V = ax
	W = h
	X = ay
	Y = az
	goto e
as:
	ec = 0
	aw = 60
	ax = ec
	ay = ec
	az = ec
	goto b
at:
	eb = 0
	cg = iA
	ch = iB
	ci = n
	cj = iC
	ck = iD
	cl = eb
	cm = h
	cn = iE
	co = eb
	cp = eb
	goto bt
au:
	ea = 0
	iA = ea
	iB = ea
	iC = iy
	iD = ea
	iE = iz
	goto at
av:
	iy = 0
	iz = 61
	goto au
P:
	ix = 0
	iA = ix
	iB = ix
	iC = d7
	iD = d8
	iE = d9
	goto at
Q:
	d7 = 0
	d8 = c
	d9 = 61
	goto P
R:
	iq = 0
	aO = iq
	aP = d3
	aQ = d4
	aR = n
	aS = iq
	aT = d5
	aU = r
	aV = h
	aW = d6
	goto B
aw:
	aO = 0
	aP = dv
	aQ = o
	aR = n
	aS = u
	aT = ip
	aU = r
	aV = h
	aW = ga
	goto B
ax:
	ip = 0
	goto aw
bY:
	gK = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[452])))
	dH = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[455])))
	lq = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lp, dH, lq)
	a = m.M
	if bp == 0 {
		goto bZ
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gL {
		v = bp
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gL + 1
	v = bp
ay:
	lu = m.G18
	if l == lu {
		goto az
	}
	lv = m.G17
	if l == lv {
		goto az
	}
	lw = m.G5
	if l != lw {
		goto b0
	}
az:
	lx = m.G18
	gQ = base.B2i32(l == lx)
b1:
	if gQ == 0 {
		goto b2
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gR {
		B = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gR + 1
	B = l
h:
	lG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lH = m.G12
	if lG == lH {
		goto b3
	}
	aJ = v
	g3 = b + 68
	af = 0
	g4 = -2147483648
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	lI = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[456])))
	if ag != 0 {
		goto b5
	}
	he = aJ
	hf = af
	hg = B
b6:
	bY = 0
	aX = he
	aY = bY
	aZ = hf
	a0 = bY
	a1 = hg
	a2 = bY
	a3 = h
	a4 = 70
	a5 = i
	a6 = bY
	goto k
a:
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		goto aA
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fI
	if fI != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if e == 0 {
		goto b7
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		r = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ + 1
	r = d
n:
	kW = m.G5
	if D == kW {
		goto b8
	}
	fR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fR {
		o = D
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fR + 1
	o = D
o:
	k5 = m.G5
	if E == k5 {
		goto b9
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fZ {
		u = E
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fZ + 1
	u = E
p:
	le = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[457])))
	lf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if f9 == 0 {
		goto ca
	}
	lg = m.T0[f9].(func(*base.Module, int32, int32) int32)(m, g, f8)
	a = m.M
	N = lg
cb:
	ga = 68
	dv = 0
	if N == dv {
		goto ax
	}
	li = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[458])))
	lj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if gc == 0 {
		goto cc
	}
	lk = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, N, gb)
	a = m.M
	ac = lk
cd:
	if ac != 0 {
		goto ce
	}
	aO = N
	aP = dv
	aQ = o
	aR = n
	aS = u
	aT = 0
	aU = r
	aV = h
	aW = ga
	goto B
S:
	e = base.B2i32(dt != 0)
	goto a
c:
	e = 0
	goto a
aB:
	fG = m.G1
	Fn11051(m, fG+22866, 59, fG+2158)
	a = m.M
	Z = 0
	k = b
	goto m
bm:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cf
	}
	jT = m.G22
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_GivenExceptionMatches(m, eU, jU)
	a = m.M
	if jV == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	eV = Fn11054(m, db)
	a = m.M
	if eV == 0 {
		goto aB
	}
	F = eV
	goto al
bn:
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < eW {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = eW + 1
cg:
	eX = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < eX {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eX + 1
ch:
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto aC
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	if eZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aC:
	aF = dc
	e0 = b + 64
	e1 = 1
	aa = dd
	goto bo
br:
	fc = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[452])))
	de = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[459])))
	j0 = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, de, j0)
	a = m.M
	if bi == 0 {
		goto ci
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fd {
		n = bi
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fd + 1
	n = bi
aD:
	fg = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[452])))
	df = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[460])))
	j5 = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, j4, df, j5)
	a = m.M
	if bj == 0 {
		goto cj
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fh {
		c = bj
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fh + 1
	c = bj
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j9 = m.G10
	if bk != j9 {
		goto ck
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ka = m.G10
	if fk != ka {
		goto cl
	}
	my = *(*float64)(unsafe.Add(a, uint32(d)+8))
	mz = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(my, mz) != 0 {
		goto c
	}
	e = 1
	goto a
ci:
	fe = m.Env.PyErr_Occurred(m)
	a = m.M
	if fe == 0 {
		goto cm
	}
	j1 = m.G22
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, fe, j2)
	a = m.M
	if j3 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	ff = Fn11054(m, de)
	a = m.M
	if ff == 0 {
		goto as
	}
	n = ff
	goto aD
cj:
	fi = m.Env.PyErr_Occurred(m)
	a = m.M
	if fi == 0 {
		goto cn
	}
	j6 = m.G22
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, fi, j7)
	a = m.M
	if j8 == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fj = Fn11054(m, df)
	a = m.M
	if fj == 0 {
		goto av
	}
	c = fj
	goto aE
co:
	kM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = kM - kN
	goto S
d:
	fF = 0
	if fF <= Q {
		e = Q
		goto a
	}
	d7 = fF
	d8 = c
	d9 = 61
	goto P
T:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	Q = ds
	goto d
f:
	I = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if I == 0 {
		goto Q
	}
	kH = m.G18
	if I == kH {
		goto aF
	}
	kI = m.G17
	if I == kI {
		goto aF
	}
	kJ = m.G5
	if I != kJ {
		goto cp
	}
aF:
	kK = m.G18
	bX = base.B2i32(I == kK)
cq:
	fD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fD {
		Q = bX
		goto d
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fE
	if fE != 0 {
		Q = bX
		goto d
	}
	dr = I
	ds = bX
	goto T
ck:
	ki = m.G26
	if bk != ki {
		goto cr
	}
	if d == c {
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kj = m.G26
	if fp != kj {
		goto cs
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bV != dj {
		goto ct
	}
	bl = int32(uint32(bV) >> 3)
cu:
	if bl != 0 {
		goto cv
	}
	e = 0
	goto a
cl:
	kb = m.G26
	if fk != kb {
		goto f
	}
	bJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dg) {
		goto cw
	}
	fl = 1
	kc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_eq(bJ, base.F64_convert_i32_s(kc*(fl-dg&3))) != 0 {
		goto c
	}
	e = fl
	goto a
cw:
	dh = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bJ)<<1) {
		e = dh
		goto a
	}
	fm = dg & 3
	if base.F64_ge(bJ, float64(0)) == 0 {
		goto cx
	}
	di = 1
	if uint32(di) < uint32(fm) {
		e = di
		goto a
	}
	if base.F64_lt(bJ, float64(1.073741824e+09)) != 0 {
		e = di
		goto a
	}
cy:
	G = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if G == 0 {
		goto Q
	}
	kd = m.G18
	if G == kd {
		goto aG
	}
	ke = m.G17
	if G == ke {
		goto aG
	}
	kf = m.G5
	if G != kf {
		goto cz
	}
aG:
	kg = m.G18
	bU = base.B2i32(G == kg)
cA:
	fn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fn {
		Q = bU
		goto d
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fo
	if fo == 0 {
		dr = G
		ds = bU
		goto T
	}
	Q = bU
	goto d
cx:
	if fm == 0 {
		e = dh
		goto a
	}
	if base.F64_gt(bJ, float64(-1.073741824e+09)) != 0 {
		e = dh
		goto a
	}
	goto cy
cz:
	kh = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	bU = kh
	goto cA
cr:
	kt = m.G27
	if bk != kt {
		goto cB
	}
	if d == c {
		goto c
	}
	ku = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kv = m.G27
	if ku != kv {
		goto f
	}
	kw = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(kw == 0)
	goto a
cs:
	km = m.G10
	if fp != km {
		goto f
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(do) {
		goto cC
	}
	fx = 1
	kn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bK, base.F64_convert_i32_s(kn*(fx-do&3))) != 0 {
		e = fx
		goto a
	}
	goto c
ct:
	fq = 3
	fr = bV & fq
	if fr != dj&fq {
		e = 1
		goto a
	}
	fs = 1
	ft = 3
	fu = int32(uint32(bV) >> (uint(ft) % 32))
	if base.B2i32(fu-int32(uint32(dj)>>(uint(ft)%32)) != 0)&base.B2i32(fr != fs) != 0 {
		e = fs
		goto a
	}
	bl = fu
	goto cu
cv:
	if bl == 1 {
		goto co
	}
	fv = bl<<2 + 8
	dk = bl
	dl = d + fv
	dm = c + fv
cD:
	kk = *(*int32)(unsafe.Add(a, uint32(dl)))
	kl = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = kk - kl
	if uint32(dk) < 2 {
		dt = dn
		goto S
	}
	fw = -4
	if dn == 0 {
		dk = dk + -1
		dl = dl + fw
		dm = dm + fw
		goto cD
	}
	dt = dn
	goto S
cC:
	dp = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bK)<<1) {
		e = dp
		goto a
	}
	fy = do & 3
	if base.F64_ge(bK, float64(0)) == 0 {
		goto cE
	}
	dq = 1
	if uint32(dq) < uint32(fy) {
		e = dq
		goto a
	}
	if base.F64_lt(bK, float64(1.073741824e+09)) != 0 {
		e = dq
		goto a
	}
cF:
	H = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if H == 0 {
		goto Q
	}
	ko = m.G18
	if H == ko {
		goto aH
	}
	kp = m.G17
	if H == kp {
		goto aH
	}
	kq = m.G5
	if H != kq {
		goto cG
	}
aH:
	kr = m.G18
	bW = base.B2i32(H == kr)
cH:
	fz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fz {
		Q = bW
		goto d
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fA
	if fA == 0 {
		dr = H
		ds = bW
		goto T
	}
	Q = bW
	goto d
cE:
	if fy == 0 {
		e = dp
		goto a
	}
	if base.F64_gt(bK, float64(-1.073741824e+09)) != 0 {
		e = dp
		goto a
	}
	goto cF
cG:
	ks = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	bW = ks
	goto cH
cB:
	kx = m.G31
	if bk != kx {
		goto cI
	}
	if d == c {
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ky = m.G31
	if fB != ky {
		goto cJ
	}
	kz = Fn11164(m, d, c)
	a = m.M
	e = kz
	goto a
cI:
	kC = m.G32
	if bk != kC {
		goto f
	}
	if d == c {
		goto c
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kD = m.G32
	if fC != kD {
		goto cK
	}
	kE = Fn11166(m, d, c)
	a = m.M
	e = kE
	goto a
cJ:
	kA = m.G32
	if fB != kA {
		goto f
	}
	kB = Fn11165(m, d, c)
	a = m.M
	e = kB
	goto a
cK:
	kF = m.G31
	if fC != kF {
		goto f
	}
	kG = Fn11167(m, d, c)
	a = m.M
	e = kG
	goto a
cp:
	kL = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	bX = kL
	goto cq
b7:
	kO = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[457])))
	kP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(kP)+72))
	if fL == 0 {
		goto cL
	}
	kQ = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, g, fK)
	a = m.M
	J = kQ
cM:
	fM = 61
	du = 0
	if J == du {
		iy = du
		iz = fM
		goto au
	}
	kS = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[461])))
	kT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if fO == 0 {
		goto cN
	}
	kU = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, J, fN)
	a = m.M
	bm = kU
cO:
	if bm == 0 {
		d7 = du
		d8 = J
		d9 = fM
		goto P
	}
	fP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fP {
		r = bm
		goto n
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fQ
	if fQ != 0 {
		r = bm
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	r = bm
	goto n
cL:
	kR = m.Env.PyObject_GetAttr(m, g, fK)
	a = m.M
	J = kR
	goto cM
cN:
	kV = m.Env.PyObject_GetAttr(m, J, fN)
	a = m.M
	bm = kV
	goto cO
b8:
	kX = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[457])))
	kY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if fT == 0 {
		goto cP
	}
	kZ = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, g, fS)
	a = m.M
	K = kZ
cQ:
	if K != 0 {
		goto cR
	}
	fW = 0
cS:
	d3 = 0
	d4 = 0
	d5 = fW
	d6 = 63
	goto R
cP:
	k0 = m.Env.PyObject_GetAttr(m, g, fS)
	a = m.M
	K = k0
	goto cQ
cT:
	fX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fX {
		o = bn
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fY
	if fY != 0 {
		o = bn
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	o = bn
	goto o
cR:
	k1 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[462])))
	k2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if fV == 0 {
		goto cU
	}
	k3 = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, K, fU)
	a = m.M
	bn = k3
cV:
	if bn != 0 {
		goto cT
	}
	fW = K
	goto cS
cU:
	k4 = m.Env.PyObject_GetAttr(m, K, fU)
	a = m.M
	bn = k4
	goto cV
b9:
	k6 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[457])))
	k7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if f1 == 0 {
		goto cW
	}
	k8 = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, g, f0)
	a = m.M
	L = k8
cX:
	f2 = 66
	f3 = 0
	if L != 0 {
		goto cY
	}
	d3 = f3
	d4 = o
	d5 = 0
	d6 = f2
	goto R
cW:
	k9 = m.Env.PyObject_GetAttr(m, g, f0)
	a = m.M
	L = k9
	goto cX
cY:
	la = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[463])))
	lb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if f5 == 0 {
		goto cZ
	}
	lc = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, L, f4)
	a = m.M
	bo = lc
c0:
	if bo != 0 {
		goto c1
	}
	d3 = f3
	d4 = o
	d5 = L
	d6 = f2
	goto R
cZ:
	ld = m.Env.PyObject_GetAttr(m, L, f4)
	a = m.M
	bo = ld
	goto c0
c1:
	f6 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < f6 {
		u = bo
		goto p
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = f7
	if f7 != 0 {
		u = bo
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	u = bo
	goto p
ca:
	lh = m.Env.PyObject_GetAttr(m, g, f8)
	a = m.M
	N = lh
	goto cb
cc:
	ll = m.Env.PyObject_GetAttr(m, N, gb)
	a = m.M
	ac = ll
	goto cd
ce:
	gd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gd {
		goto aI
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ge
	if ge != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aI:
	gf = m.Env.PyObject_Size(m, ac)
	a = m.M
	if gf == -1 {
		ip = ac
		goto aw
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gg {
		goto aJ
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gh
	if gh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	aG = m.Env.PyLong_FromSsize_t(m, gf)
	a = m.M
	if aG == 0 {
		goto ax
	}
	lm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ln = m.G12
	if lm == ln {
		goto c2
	}
	ad = 0
	aH = n
	gm = b + 64 | 4
	gn = -2147483648
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	lo = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[464])))
	if ae != 0 {
		goto c4
	}
	gE = ad
	gF = o
	gG = aH
	gH = u
	gI = aG
	gJ = r
c5:
	dy = gE
	dz = gF
	dA = gG
	dB = gH
	dC = gI
	dD = gJ
	dE = h
	dF = 60
	goto bs
c2:
	dw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < gi {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = gi + 1
c6:
	gj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gj {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = gj + 1
c7:
	gk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gk {
		goto aK
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gl
	if gl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aK:
	ad = dx
	aH = dw
	gm = b + 64
	gn = 1
	goto c3
c4:
	gp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gp {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = gp + 1
c8:
	i = m.Env.PyObject_Vectorcall(m, aH, gm, gn, ae)
	a = m.M
	if ad == 0 {
		goto U
	}
	gq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gq {
		goto U
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gr
	if gr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	gs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gs {
		goto aL
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gt
	if gt != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	gu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gu {
		goto aM
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gv
	if gv != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	gw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gw {
		goto aN
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gx
	if gx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	gy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gy {
		goto aO
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gz
	if gz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aO:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gA {
		goto aP
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gB
	if gB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aP:
	gC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gC {
		goto aQ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gD
	if gD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aQ:
	if i != 0 {
		goto bY
	}
	aI = 0
	gE = aI
	gF = aI
	gG = aI
	gH = aI
	gI = aI
	gJ = aI
	goto c5
aR:
	io = 0
	aw = 70
	ax = io
	ay = i
	az = io
	goto b
bZ:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto c9
	}
	lr = m.G22
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = m.Env.PyErr_GivenExceptionMatches(m, gM, ls)
	a = m.M
	if lt == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c9:
	gN = Fn11054(m, dH)
	a = m.M
	if gN == 0 {
		goto aR
	}
	v = gN
	goto ay
aS:
	cy = v
	cz = b
	cA = in
	cB = h
	cC = 70
	cD = i
	cE = 0
	goto bv
b0:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if gP < gO {
		in = gO
		goto aS
	}
	gQ = gP
	goto b1
b2:
	ly = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[457])))
	lz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gT == 0 {
		goto da
	}
	lA = m.T0[gT].(func(*base.Module, int32, int32) int32)(m, g, gS)
	a = m.M
	O = lA
db:
	if O != 0 {
		goto dc
	}
	in = 0
	goto aS
da:
	lB = m.Env.PyObject_GetAttr(m, g, gS)
	a = m.M
	O = lB
	goto db
dc:
	lC = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[465])))
	lD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if gV == 0 {
		goto dd
	}
	lE = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, O, gU)
	a = m.M
	A = lE
de:
	if A != 0 {
		goto df
	}
	gW = 0
	cq = v
	cr = b
	cs = O
	ct = gW
	cu = h
	cv = 70
	cw = i
	cx = gW
	goto bu
dd:
	lF = m.Env.PyObject_GetAttr(m, O, gU)
	a = m.M
	A = lF
	goto de
df:
	gX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gX {
		goto aT
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gY
	if gY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		B = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + 1
	if bq == 1073741823 {
		B = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		B = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = A
	goto h
b3:
	dI = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gZ {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gZ + 1
dg:
	g0 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < g0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = g0 + 1
dh:
	g1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g1 {
		goto aU
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g2
	if g2 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aU:
	aJ = dI
	g3 = b + 64
	af = dJ
	g4 = 1
	goto b4
di:
	lJ = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[457])))
	lK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if hi == 0 {
		goto dj
	}
	lL = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, g, hh)
	a = m.M
	s = lL
dk:
	if s != 0 {
		goto dl
	}
	aw = 72
	ax = 0
	ay = i
	az = j
	goto b
b5:
	g5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < g5 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = g5 + 1
dm:
	j = m.Env.PyObject_Vectorcall(m, aJ, g3, g4, ag)
	a = m.M
	if af == 0 {
		goto V
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < g6 {
		goto V
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = g7
	if g7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
V:
	g8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g8 {
		goto aV
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g9
	if g9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aV:
	ha = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ha {
		goto aW
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hb
	if hb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aW:
	hc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hc {
		goto aX
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hd
	if hd != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aX:
	if j != 0 {
		goto di
	}
	dK = 0
	he = dK
	hf = dK
	hg = dK
	goto b6
dj:
	lM = m.Env.PyObject_GetAttr(m, g, hh)
	a = m.M
	s = lM
	goto dk
dl:
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hj + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	lN = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[466])))
	if ah == 0 {
		dL = s
		goto do
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hk {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = hk + 1
dp:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[467])))
	f = m.Env.PyObject_VectorcallMethod(m, lP, b+64, int32(-2147483647), ah)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hl {
		goto aY
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hm
	if hm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	hn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hn {
		goto aZ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ho
	if ho != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aZ:
	hp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hp {
		goto a0
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hq
	if hq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	if f != 0 {
		goto dq
	}
	dL = 0
do:
	hr = 0
	a7 = dL
	S = dL
	a8 = b
	a9 = hr
	ba = hr
	bb = h
	bc = 72
	bd = i
	be = j
	goto l
dq:
	lQ = m.G18
	if f == lQ {
		goto a1
	}
	lR = m.G17
	if f == lR {
		goto a1
	}
	lS = m.G5
	if f != lS {
		goto dr
	}
a1:
	lT = m.G18
	ht = base.B2i32(f == lT)
ds:
	if ht == 0 {
		goto dt
	}
	hu = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[452])))
	dM = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[468])))
	lV = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lU, dM, lV)
	a = m.M
	if br == 0 {
		goto du
	}
	hv = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hv {
		w = br
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hv + 1
	w = br
a2:
	P = 0
	p = m.Env.PyList_New(m, P)
	a = m.M
	if p == P {
		aK = P
		aL = P
		aM = P
		aN = P
		goto W
	}
	hz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lZ = m.G14
	if hz == lZ {
		goto dv
	}
	l4 = m.G13
	if hz != l4 {
		goto dw
	}
dv:
	hA = 0
	hB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hB {
		dN = hA
		t = f
		b0 = hA
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hB + 1
	hC = 0
	dN = hC
	t = f
	b0 = hC
a3:
	x = 0
	ai = dN
dx:
	if b0 != 0 {
		goto dy
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	l7 = m.G14
	hF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if l6 != l7 {
		goto dz
	}
	if hF <= ai {
		goto q
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(l8+ai<<2)))
	hG = *(*int32)(unsafe.Add(a, uint32(dO)))
	if hG < 1073741824 {
		dQ = dO
		hI = hG
		goto a4
	}
	dR = dO
a5:
	q = dR
	h4 = ai + 1
dA:
	if x == 0 {
		goto X
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < h5 {
		goto X
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h6
	if h6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	h7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h7 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h7 + 1
dB:
	mo = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mp = m.G12
	if mo == mp {
		goto dC
	}
	R = 0
	aj = q
	b3 = b + 68
	b4 = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	ak = Fn11039(m, aj, b3, b4)
	a = m.M
	if R == 0 {
		goto Z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ic {
		goto Z
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = id
	if id != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Z:
	ie = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ie {
		goto a6
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ig
	if ig != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	if ak != 0 {
		goto dD
	}
	bu = q
	d1 = 0
a7:
	ij = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ij {
		goto a8
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ik
	if ik != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a8:
	aK = p
	aL = 0
	aM = t
	aN = d1
W:
	d2 = 76
	il = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < il {
		aX = aK
		aY = aL
		aZ = aM
		a0 = aN
		a1 = P
		a2 = f
		a3 = h
		a4 = d2
		a5 = i
		a6 = j
		goto k
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = im
	if im != 0 {
		aX = aK
		aY = aL
		aZ = aM
		a0 = aN
		a1 = P
		a2 = f
		a3 = h
		a4 = d2
		a5 = i
		a6 = j
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	aX = aK
	aY = aL
	aZ = aM
	a0 = aN
	a1 = P
	a2 = f
	a3 = h
	a4 = d2
	a5 = i
	a6 = j
	goto k
dr:
	hs = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= hs {
		ht = hs
		goto ds
	}
	aw = 75
	ax = f
	ay = i
	az = j
	goto b
dt:
	hy = m.Env.PyDict_New(m)
	a = m.M
	if hy != 0 {
		T = hy
		U = b
		V = f
		W = h
		X = i
		Y = j
		goto e
	}
	aw = 80
	ax = f
	ay = i
	az = j
	goto b
du:
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw == 0 {
		goto a9
	}
	lW = m.G22
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, hw, lX)
	a = m.M
	if lY != 0 {
		goto dE
	}
	aw = 76
	ax = f
	ay = i
	az = j
	goto b
a9:
	hx = Fn11054(m, dM)
	a = m.M
	if hx != 0 {
		w = hx
		goto a2
	}
	aw = 76
	ax = f
	ay = i
	az = j
	goto b
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a9
r:
	aK = b6
	aL = b7
	aM = b8
	aN = 0
	goto W
dw:
	bZ = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if bZ != 0 {
		goto dF
	}
	hE = 0
dG:
	b6 = p
	b7 = 0
	b8 = hE
	goto r
dF:
	l5 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	if hD != 0 {
		dN = -1
		t = bZ
		b0 = hD
		goto a3
	}
	hE = bZ
	goto dG
dH:
	bu = q
	d1 = ak
	goto a7
s:
	mh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(mh)+64))
	if hX == 0 {
		goto dI
	}
	mi = m.G1
	mj = m.Env.Py_EnterRecursiveCall(m, mi+12782)
	a = m.M
	if mj != 0 {
		dW = dS
		goto aa
	}
	dU = 0
	hY = m.T0[hX].(func(*base.Module, int32, int32, int32) int32)(m, w, C, dU)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hY != 0 {
		b2 = hY
		goto ba
	}
	mk = m.Env.PyErr_Occurred(m)
	a = m.M
	if mk != 0 {
		dW = dU
		goto aa
	}
	ml = m.G1
	mm = m.G20
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	m.Env.PyErr_SetString(m, mn, ml+51519)
	a = m.M
	b6 = C
	b7 = 0
	b8 = dU
	goto r
bb:
	if 1073741823 < dT {
		C = b1
		goto s
	}
	hW = dT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hW
	if hW != 0 {
		C = b1
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	C = b1
	goto s
dJ:
	mg = *(*int32)(unsafe.Add(a, uint32(y)))
	b1 = hU
	dT = mg
	goto bb
bc:
	b6 = 0
	b7 = hV
	b8 = dS
	goto r
dK:
	me = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mf = m.G13
	if me != mf {
		goto dL
	}
	hS = *(*int32)(unsafe.Add(a, uint32(y)))
	if hS <= 1073741823 {
		goto dM
	}
	C = y
	goto s
dN:
	hR = 0
	if x != 0 {
		bu = x
		d1 = hR
		goto a7
	}
	aK = p
	aL = 0
	aM = t
	aN = hR
	goto W
q:
	hL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hL {
		goto bd
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hM
	if hM != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bd:
	if x == 0 {
		goto ab
	}
	hN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hN {
		goto ab
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hO
	if hO != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dS
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	y = Fn11039(m, md, b+68, -2147483647)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hP {
		goto be
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hQ
	if hQ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
be:
	if y != 0 {
		goto dK
	}
	hV = 0
	goto bc
dy:
	hJ = m.T0[b0].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if hJ != 0 {
		q = hJ
		h4 = ai
		goto dA
	}
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto q
	}
	l9 = m.G25
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = Fn11075(m, hK, ma)
	a = m.M
	if mb == 0 {
		goto dN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
a4:
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hI + 1
	dR = dQ
	goto a5
dz:
	if hF <= ai {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(t+16+ai<<2)))
	hH = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < hH {
		dR = dP
		goto a5
	}
	dQ = dP
	hI = hH
	goto a4
dL:
	hU = m.Env.PySequence_Tuple(m, y)
	a = m.M
	if hU != 0 {
		goto dJ
	}
	hV = y
	goto bc
dM:
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = hT
	b1 = y
	dT = hT
	goto bb
aa:
	b6 = C
	b7 = 0
	b8 = dW
	goto r
ba:
	h0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < h0 {
		goto bf
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = h1
	if h1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bf:
	h2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < h2 {
		T = b2
		U = b
		V = f
		W = h
		X = i
		Y = j
		goto e
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h3
	if h3 != 0 {
		T = b2
		U = b
		V = f
		W = h
		X = i
		Y = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	T = b2
	U = b
	V = f
	W = h
	X = i
	Y = j
	goto e
dI:
	dV = 0
	hZ = m.Env.PyObject_Call(m, w, C, dV)
	a = m.M
	if hZ == dV {
		dW = dV
		goto aa
	}
	b2 = hZ
	goto ba
dC:
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < h8 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = h8 + 1
dO:
	h9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < h9 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = h9 + 1
dP:
	dX = 2
	dY = b + 64
	ia = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ia {
		R = bt
		aj = bs
		b3 = dY
		b4 = dX
		goto Y
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ib
	if ib != 0 {
		R = bt
		aj = bs
		b3 = dY
		b4 = dX
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	R = bt
	aj = bs
	b3 = dY
	b4 = dX
	goto Y
dD:
	mq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if mq <= dZ {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dZ + 1
	mr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(mr+dZ<<2))) = ak
	b5 = 0
ac:
	if b5 == 0 {
		x = q
		ai = h4
		goto dx
	}
	goto dH
dQ:
	d0 = m.Env.PyList_Append(m, p, ak)
	a = m.M
	ih = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ih {
		b5 = d0
		goto ac
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ii
	if ii != 0 {
		b5 = d0
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	b5 = d0
	goto ac
}
