//go:build !arm64 && !amd64

package p113

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p112"
	"unsafe"
)

func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, n, b, as, at, w, au, av, aw, h, K, ax, ay, az, L, o int32
	var aA, aB, N, O, x, p, aC, P, q, y, Q, R, aD, i, z, d int32
	var aE, S, aF, A, T, B, U, C, V, D, W, j, E, X, Y, aG int32
	var aH, aI, Z, r, l, aa, s, ab, ac, aJ, c, aK, aL, F, ad, aM int32
	var aN, aO, aP, ae, aQ, e, G, af, ag, ah, ai, H, t, aj, ak, k int32
	var al, am, an, ao, ap, I, f, g, u, aR, aq, v, J int32
	_ = az
	ar = m.G0
	n = ar - 16
	m.G0 = n
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto q
	case 1:
		goto r
	default:
		J = 0
	}
g:
	m.G0 = n + 16
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	J = v
	goto g
a:
	Fn236(m, g)
	a = m.M
	u = 0
	Fn236(m, u)
	a = m.M
	Fn236(m, f)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aR == u {
		v = u
		goto b
	}
	aq = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, aq+37302, 901, aq+2009)
	a = m.M
	v = u
	goto b
d:
	f = I
	g = 0
	goto a
c:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		v = an
		goto b
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	v = ap
	goto b
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if s == 0 {
		c = r
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		c = r
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = aJ
j:
	aK = m.G5
	if c != aK {
		goto u
	}
	aL = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		H = F
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[0])))
	H = aN
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = H
	goto g
l:
	X = m.T0[E].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if X != 0 {
		Z = W
		r = X
		l = j
		aa = E
		goto i
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		k = j
		goto c
	}
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = Fn276(m, Y, aH)
	a = m.M
	if aI != 0 {
		goto s
	}
	f = 0
	g = j
	goto a
f:
	aE = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != aE {
		goto v
	}
	if S <= i {
		k = d
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aF+i<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if T < 1073741824 {
		C = A
		V = T
		goto m
	}
	D = A
n:
	Z = i + 1
	r = D
	l = d
	aa = 0
	goto i
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if l2 == y {
		f = y
		g = q
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R != 0 {
		W = Q
		j = q
		E = R
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = Q
	z = aD
	d = q
	goto f
q:
	at = m.G5
	if l2 == at {
		goto w
	}
	w = 0
	if l2 == w {
		I = w
		goto d
	}
	au = m.G1
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+38944)
	a = m.M
	I = w
	goto d
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(n))) = K + 99019
		ax = m.G43
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, K+10711, n)
		a = m.M
		L = 0
		f = L
		g = L
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = m.G11
	if o == aA {
		goto x
	}
	aB = m.G13
	if o != aB {
		goto y
	}
x:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		i = N
		z = o
		d = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	i = N
	z = o
	d = h
	goto f
y:
	x = 0
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == x {
		I = x
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	if P == 0 {
		f = x
		g = p
		goto a
	}
	W = -1
	j = p
	E = P
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
	D = C
	goto n
v:
	if S <= i {
		k = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+i<<2+16)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		D = B
		goto n
	}
	C = B
	V = U
	goto m
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G33
	if aO != aP {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		e = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	e = c
o:
	G = 0
	if e == G {
		f = G
		g = l
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if af != -1 {
		goto A
	}
	f = e
	g = l
	goto a
z:
	aQ = m.Env.PyObject_Str(m, c)
	a = m.M
	e = aQ
	goto o
A:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ai = m.Env.PyLong_FromSsize_t(m, af)
	a = m.M
	if ai == 0 {
		f = G
		g = l
		goto a
	}
	H = ai
	goto k
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bX, e, b, bY, bZ, au, b0, b1, b2, b3, av, b4, b5, o, aw, ax int32
	var b6, b7, g, ay, az, aA, b8, b9, aB, aC, aD, I, ca, aE, cb, J int32
	var K, L, ab, aF, aG, ac, cc, cd, z, c, j, k, ce, cf, aH, cg int32
	var ad, aI, ae, aJ, af, aK, ag, aL, aM, ch, ci, cj, aN, aO, aP, aQ int32
	var aR, ah, d, aS, ck, cl, aT, aU, N, aV, cm, ai, O, aW, cn, aX int32
	var aj, aY, aZ, A, co, cp, cq, cr, a0, a1, cs, ct, cu, P, a2, Q int32
	var a3, ak, a4, a5, a6, a7, al, B, C, D, a8, a9, f, ba, bb, cv int32
	var cw, R, l, bc, cx, p, cy, E, cz, cA, bd, be, bf, bg, bh, bi int32
	var F, G, H, S, bj, bk, T, bl, bm, U, bn, bo, V, bp, bq, cB int32
	var cC, br, W, bs, bt, X, am, bu, cD, bv, an, bw, cE, bx, Y, by int32
	var bz, ao, ap, Z, bA, bB, bC, bD, cF, cG, cH, cI, cJ, h, i, aq int32
	var ar, bE, bF, q, r, s, bG, bH, bI, bJ, bK, bL, t, u, v, w int32
	var x, y, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, n, as, cK, bW int32
	var aa, at int32
	_, _, _ = cr, cu, cJ
	bX = m.G0
	e = bX - 48
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bY {
	case 0:
		goto F
	case 1:
		goto G
	default:
		at = 0
	}
r:
	m.G0 = e + 48
	return at
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn294(m, l0)
	a = m.M
	at = aa
	goto r
a:
	as = 0
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cK == as {
		aa = as
		goto e
	}
	bW = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, bW+16072, n, bW+2009)
	a = m.M
	aa = as
	goto e
h:
	if u == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bO {
		goto j
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bP
	if bP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto k
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto l
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if y == 0 {
		n = t
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bU {
		n = t
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bV
	if bV != 0 {
		n = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = t
	goto a
s:
	t = bH
	u = bI
	v = bJ
	w = bK
	x = bL
	y = 0
	goto h
b:
	bG = 0
	bH = q
	bI = r
	bJ = s
	bK = bG
	bL = bG
	goto s
c:
	aq = 1001
	ar = 0
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		q = aq
		r = i
		s = ar
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bF
	if bF != 0 {
		q = aq
		r = i
		s = ar
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	q = aq
	r = i
	s = ar
	goto b
d:
	k = z
H:
	if j != 0 {
		goto I
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = m.G11
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ce != cf {
		goto J
	}
	if aH <= k {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(cg+k<<2)))
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aI < 1073741824 {
		af = ad
		aK = aI
		goto t
	}
	ag = ad
u:
	ah = k + 1
	d = ag
K:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = m.G13
	if aS == ck {
		goto L
	}
	cl = m.G11
	if aS != cl {
		goto M
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT != 3 {
		A = aT
		goto v
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aV {
		ai = aU
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aV + 1
	cm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = cm
N:
	O = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aW {
		aX = ai
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aW + 1
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = cn
O:
	aj = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aY <= 1073741823 {
		a5 = aY
		a6 = N
		a7 = O
		al = aj
		goto w
	}
	B = N
	C = O
	D = aj
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		F = B
		G = C
		H = D
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 == 0 {
		bf = d
		bg = B
		bh = C
		bi = D
		goto y
	}
	F = B
	G = C
	H = D
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	if S == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if T == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	if U == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == bp {
		k = ah
		goto H
	}
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bq {
		br = V
		W = bp
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bq + 1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = cB
	W = cC
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bs {
		goto z
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bt
	if bt != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	X = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if X != 0 {
		goto Q
	}
	q = 1004
	r = c
	s = 0
	goto b
G:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	if l2 == ac {
		goto R
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = cd
	c = aG
	j = cc
	goto d
F:
	bZ = m.G5
	if l2 == bZ {
		goto S
	}
	au = 993
	if l2 == 0 {
		n = au
		goto a
	}
	b0 = m.G1
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+38944)
	a = m.M
	n = au
	goto a
S:
	b3 = m.G14
	av = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < av {
		goto T
	}
	b4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b4))) = av + 1
T:
	b5 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ax
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	g = m.Env.PyObject_VectorcallMethod(m, b7, e+40, int32(-2147483647), ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if g == 0 {
		n = 1001
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b8 = m.G11
	if aA == b8 {
		goto V
	}
	b9 = m.G13
	if aA != b9 {
		goto W
	}
V:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if aB <= 1073741823 {
		goto X
	}
	z = 0
	c = g
	j = 0
	goto d
B:
	if 1073741823 < ab {
		z = J
		c = K
		j = L
		goto d
	}
	aF = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		z = J
		c = K
		j = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = J
	c = K
	j = L
	goto d
W:
	I = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if I != 0 {
		goto Y
	}
	h = g
	i = 0
	goto c
X:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	aD = 0
	J = aD
	K = g
	L = aD
	ab = aC
	goto B
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ca)+112))
	if aE == 0 {
		h = g
		i = I
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	J = -1
	K = I
	L = aE
	ab = cb
	goto B
R:
	q = 1004
	r = aG
	s = ac
	goto b
p:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto C
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bC = 1001
	bD = 0
	cF = Fn281(m)
	a = m.M
	if cF != 0 {
		bH = bC
		bI = c
		bJ = l
		bK = Z
		bL = bD
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ap
	cG = m.G1
	cH = m.G34
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, cG+56032, e+32)
	a = m.M
	t = bC
	u = c
	v = l
	w = Z
	x = bD
	y = 0
	goto h
f:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto D
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		aa = aP
		goto e
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	aa = aR
	goto e
I:
	aL = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aL != 0 {
		ah = k
		d = aL
		goto K
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto f
	}
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = Fn276(m, aM, ci)
	a = m.M
	if cj != 0 {
		goto Z
	}
	q = 1001
	r = c
	s = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
	ag = af
	goto u
J:
	if aH <= k {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+16+k<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aJ {
		ag = ae
		goto u
	}
	af = ae
	aK = aJ
	goto t
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
y:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	F = bg
	G = bh
	H = bi
	goto g
M:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f == 0 {
		h = d
		i = c
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(cw)+112))
	l = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if l != 0 {
		goto aa
	}
	bc = 0
	ao = bc
	ap = cv + 29282
	Z = bc
	goto p
w:
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 + 1
	B = a6
	C = a7
	D = al
	goto x
ab:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a2 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a2 + 1
ac:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a3 + 1
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= a4 {
		B = P
		C = Q
		D = ak
		goto x
	}
	a5 = a4
	a6 = P
	a7 = Q
	al = ak
	goto w
v:
	if A < 4 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	co = m.G1
	cp = m.G34
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, co+107293, e)
	a = m.M
	h = d
	i = c
	goto c
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ == 3 {
		goto ab
	}
	A = aZ
	goto v
ae:
	if A < 0 {
		h = d
		i = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	a0 = m.G1
	if A == 1 {
		goto af
	}
	a1 = 29282
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a0 + a1
	cs = m.G34
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, a0+56032, e+16)
	a = m.M
	h = d
	i = c
	goto c
af:
	a1 = 107829
	goto ag
aa:
	cx = m.G1
	p = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if p == 0 {
		ao = 1
		ap = cx + 107829
		Z = 0
		goto p
	}
	cy = m.G1
	E = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		ao = 2
		ap = cy + 29282
		Z = p
		goto p
	}
	cz = m.T0[R].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cA = Fn409(m, cz, 3)
	a = m.M
	if !(0 <= cA) {
		t = 1001
		u = c
		v = l
		w = p
		x = E
		y = f
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		F = l
		G = p
		H = E
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		F = l
		G = p
		H = E
		goto g
	}
	bf = f
	bg = l
	bh = p
	bi = E
	goto y
Q:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bu {
		bv = am
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bu + 1
	cD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bv = cD
ah:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = bv
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bw {
		bx = an
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bw + 1
	cE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bx = cE
ai:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	at = X
	goto r
}
func Fn1432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, cj, k, b, ck, cl, cm, cn, co, v, aA, cp, cq, cr, aB, cs int32
	var ct, aC, aD, I, cu, aE, aF, aG, J, aH, cv, cw, cx, cy, aI, aJ int32
	var aK, aL, c, K, aM, aN, aO, aP, Y, d, p, L, w, cz, cA, aQ int32
	var cB, Z, aR, aa, aS, aT, ab, ac, aU, ad, aV, N, aW, aX, x, aY int32
	var ae, cC, cD, e, aZ, a0, a1, cE, cF, cG, a2, cH, cI, a3, a4, a5 int32
	var O, cJ, a6, cK, af, a7, a8, a9, ba, q, P, r, cL, cM, bb, cN int32
	var ag, bc, ah, bd, ai, be, aj, bf, bg, cO, cP, cQ, Q, s, R, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, S, bt, bu, ak, bv int32
	var cR, bw, T, bx, by, bz, y, z, A, U, V, W, bA, bB, t, u int32
	var bC, bD, bE, bF, cS, D, al, cT, f, cU, g, cV, cW, cX, cY, bG int32
	var cZ, bH, am, bI, an, ao, bJ, bK, ap, bL, c0, E, bM, aq, ar, bN int32
	var c1, bO, as, B, c2, c3, c4, X, at, bP, au, bQ, c5, bR, av, bS int32
	var c6, bT, F, aw, c7, ax, c8, h, bU, bV, c9, bW, i, bX, j, bY int32
	var bZ, b0, b1, G, b2, b3, b4, b5, l, n, o, b6, b7, b8, b9, ca int32
	var cb, cc, da, db, C, cd, ce, dc, dd, cf, cg, ch, ci, ay, az int32
	_ = cr
	H = 0
	cj = m.G0
	k = cj - 32
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ck {
	case 0:
		goto O
	case 1:
		goto P
	default:
		az = H
	}
u:
	m.G0 = k + 32
	return az
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1342(m, l0)
	a = m.M
	az = ay
	goto u
a:
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == 0 {
		goto Q
	}
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if al != 0 {
		goto R
	}
	f = 0
S:
	cU = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(cU)))
	if f == g {
		h = al
		goto T
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+84))
	if -1 < cW {
		goto k
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if cX&64 == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(cY)+84))
	if -1 < bG {
		goto v
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if cZ&64 == 0 {
		goto v
	}
	bH = 1
	if f == g {
		E = bH
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if am == 0 {
		goto U
	}
	bI = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if 1 <= bI {
		goto V
	}
	bM = 0
W:
	ax = bM
w:
	if ax == 0 {
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+88))
	h = c8
T:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = bU
	if h != 0 {
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(D)+92))
	c9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	l = c9
	n = bW
	o = bU
d:
	if l == 0 {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b6 {
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b7
	if b7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc + 49487
	da = m.G6
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	C = m.Env.PyObject_CallFunction(m, db, cc+29282, k)
	a = m.M
	if C != 0 {
		goto Y
	}
	if h == 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ce
	if ce == 0 {
		ch = h
		goto x
	}
b:
	ci = m.G1
	Fn1332(m, ci+37302, 113, ci+2799)
	a = m.M
Q:
	ay = 0
	goto j
h:
	if t == 0 {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if u == 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bE {
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bF
	if bF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
y:
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		t = U
		u = W
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		t = U
		u = W
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	t = U
	u = W
	goto h
e:
	if z == 0 {
		t = y
		u = A
		goto h
	}
	U = y
	V = z
	W = A
	goto y
z:
	Y = aL
	d = aM
	p = aN
	L = aO
	w = aP
A:
	switch Y {
	case 0:
		goto Z
	default:
	}
	if L != 0 {
		goto aa
	}
	q = p
	P = d
	r = w
ab:
	cL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cM = m.G11
	bb = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cL != cM {
		goto ac
	}
	if r < bb {
		goto ad
	}
	Q = P
	s = q
	R = r
p:
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	Y = 0
	d = Q
	p = s
	w = R
	goto A
C:
	aL = 0
	c = aI
	K = aJ
	aM = aK
	aN = H
	aO = H
	aP = H
	goto z
P:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	if l2 == J {
		y = J
		z = aG
		A = aH
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aL = 1
	c = aG
	K = cx
	aM = cy
	aN = aH
	aO = cv
	aP = cw
	goto z
O:
	cl = m.G5
	if l2 == cl {
		goto ae
	}
	if l2 == 0 {
		goto a
	}
	cm = m.G1
	cn = m.G16
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+38944)
	a = m.M
	goto a
ae:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		aA = m.G1
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = aA + 99019
		cp = m.G43
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, aA+10711, k+16)
		a = m.M
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cs = m.G11
	if aB == cs {
		goto af
	}
	ct = m.G13
	if aB != ct {
		goto ag
	}
af:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		aD = 0
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	aD = 0
ah:
	aI = v
	aJ = aD
	aK = 0
	goto C
ag:
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if I == 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	if aE != 0 {
		aI = I
		aJ = aE
		aK = -1
		goto C
	}
	aF = 0
	U = aF
	V = I
	W = aF
	goto y
D:
	y = 0
	z = c
	A = bz
	goto e
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bp
	if S == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bt {
		goto q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bu
	if bu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bv {
		bw = ak
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bv + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = cR
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		goto r
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = by
	if by != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	az = bw
	goto u
i:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto F
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		ay = bl
		goto j
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	ay = bn
	goto j
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aa:
	bf = m.T0[L].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if bf == 0 {
		goto ak
	}
	bo = p
	bp = bf
	bq = d
	br = L
	bs = w
	goto E
Z:
	if K != 0 {
		goto al
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cz != cA {
		goto am
	}
	if aQ <= d {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(cB+d<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aR < 1073741824 {
		aT = aR
		ab = Z
		goto G
	}
	ac = Z
H:
	ad = d + 1
	aV = ac
an:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	if N == 0 {
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto s
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aX
	if aX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
ao:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ae
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = x
	e = m.Env.PyObject_VectorcallMethod(m, cD, k+24, int32(-2147483647), ae)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if e == 0 {
		y = ae
		z = c
		A = 0
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G11
	if a2 == cH {
		goto ap
	}
	cI = m.G13
	if a2 != cI {
		goto aq
	}
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		q = e
		P = ad
		r = 0
		goto ab
	}
	a4 = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	a5 = 0
	af = a4
	a7 = e
	a8 = a5
	a9 = a5
ar:
	if 1073741823 < af {
		goto J
	}
	ba = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	Y = 1
	d = ad
	p = a7
	L = a8
	w = a9
	goto A
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto i
	}
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = Fn1353(m, a1, cF)
	a = m.M
	if cG != 0 {
		goto aj
	}
	bz = 0
	goto D
al:
	aU = m.T0[K].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aU == 0 {
		goto as
	}
	ad = d
	aV = aU
	goto an
G:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
	ac = ab
	goto H
am:
	if aQ <= d {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+d<<2+16)))
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aS {
		ac = aa
		goto H
	}
	aT = aS
	ab = aa
	goto G
aq:
	O = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if O == 0 {
		y = e
		z = c
		A = 0
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+112))
	if a6 == 0 {
		y = e
		z = c
		A = O
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)))
	af = cK
	a7 = O
	a8 = a6
	a9 = -1
	goto ar
t:
	bo = q
	bp = aj
	bq = P
	br = 0
	bs = r + 1
	goto E
K:
	*(*int32)(unsafe.Add(a, uint32(ai))) = be + 1
	aj = ai
	goto t
ac:
	if r < bb {
		goto at
	}
	Q = P
	s = q
	R = r
	goto p
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cN+r<<2)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bc < 1073741824 {
		ai = ag
		be = bc
		goto K
	}
	aj = ag
	goto t
at:
	ah = *(*int32)(unsafe.Add(a, uint32(q+r<<2+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		aj = ah
		goto t
	}
	ai = ah
	be = bd
	goto K
ak:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		Q = d
		s = p
		R = w
		goto p
	}
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = Fn1353(m, bg, cP)
	a = m.M
	if cQ == 0 {
		bz = p
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	Q = d
	s = p
	R = w
	goto p
R:
	cT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	f = cT
	goto S
k:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	ax = c7
	goto w
v:
	if bG&67108864 == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= aq {
		goto au
	}
	aw = 0
L:
	ax = aw
	goto w
c:
	bM = E
	goto W
U:
	ap = f
av:
	if ap == 0 {
		goto aw
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ap)+128))
	if bL != g {
		ap = bL
		goto av
	}
	E = bH
	goto c
V:
	an = am + 16
	ao = bI + -1
ax:
	bJ = *(*int32)(unsafe.Add(a, uint32(an)))
	bK = base.B2i32(bJ == g)
	if bJ == g {
		E = bK
		goto c
	}
	if ao != 0 {
		an = an + 4
		ao = ao + -1
		goto ax
	}
	E = bK
	goto c
aw:
	c0 = m.G23
	E = base.B2i32(g == c0)
	goto c
au:
	ar = g + 16
	bN = aq
ay:
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if f == c1 {
		goto az
	}
	bO = bN + -1
	if bO != 0 {
		ar = ar + 4
		bN = bO
		goto ay
	}
	as = 0
aA:
	B = *(*int32)(unsafe.Add(a, uint32(g+16+as<<2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < c3 {
		goto f
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if c4&64 == 0 {
		goto f
	}
	X = 1
	if f == B {
		F = X
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if at == 0 {
		goto aB
	}
	bP = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bP < 1 {
		goto f
	}
	au = at + 16
	bQ = bP
aC:
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if c5 == B {
		F = X
		goto g
	}
	bR = bQ + -1
	if bR == 0 {
		goto f
	}
	au = au + 4
	bQ = bR
	goto aC
az:
	aw = 1
	goto L
g:
	aw = F
	goto L
aD:
	F = 0
	goto g
f:
	bT = as + 1
	if bT != aq {
		as = bT
		goto aA
	}
	goto aD
aB:
	av = f
aE:
	if av == 0 {
		goto aF
	}
	bS = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bS != B {
		av = bS
		goto aE
	}
	F = X
	goto g
aF:
	c6 = m.G23
	if B == c6 {
		F = X
		goto g
	}
	goto f
X:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bX + 1
aG:
	j = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	if j == 0 {
		goto M
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bY + 1
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ + 1
aH:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b0 + 1
aI:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	G = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = h
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	if j == 0 {
		l = G
		n = 0
		o = i
		goto d
	}
aJ:
	b4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b4 {
		l = G
		n = j
		o = i
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b5
	if b5 != 0 {
		l = G
		n = j
		o = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = G
	n = j
	o = i
	goto d
N:
	if j != 0 {
		goto aJ
	}
	l = G
	n = 0
	o = i
	goto d
x:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto b
Y:
	m.Env.PyException_SetCause(m, C, h)
	a = m.M
	dc = m.G6
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetObject(m, dd, C)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cf {
		goto b
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cg
	if cg != 0 {
		goto b
	}
	ch = C
	goto x
}
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b0, c, b1, s, t, ah, b2, b3, b4, ai, b5, b6, aj, ak, I, b7 int32
	var al, am, b, L, o, b8, b9, an, ca, N, ao, O, ap, P, aq, Q int32
	var ar, as, cb, cc, cd, at, au, av, aw, ax, ay, az, J, aA, aB, aC int32
	var ce, R, cf, C, aD, aE, cg, ch, ci, aF, i, cj, ck, aG, cl, cm int32
	var cn, aH, co, cp, S, T, aI, aJ, aK, aL, u, aM, p, aN, cq, cr int32
	var cs, ct, q, aO, j, aP, aQ, aR, aS, aT, aU, aV, aW, aX, cu, cv int32
	var cw, cx, aY, aZ, a0, a1, a2, cy, a3, cz, a4, cA, a5, cB, cC, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, v, w, x, D, y, be, bf, bg, bh int32
	var bi, bj, bk, bl, r, cD, E, U, cE, d, cF, e, cG, cH, cI, cJ int32
	var bm, cK, bn, V, bo, W, X, bp, bq, Y, br, cL, F, bs, Z, aa int32
	var bt, cM, bu, ab, z, cN, cO, cP, K, ac, bv, ad, bw, cQ, bx, ae int32
	var by, cR, bz, G, af, cS, ag, cT, f, bA, bB, cU, bC, g, bD, h int32
	var bE, bF, bG, bH, H, bI, bJ, bK, bL, k, l, n, bM, bN, bO, bP int32
	var bQ, bR, bS, cV, cW, A, bT, bU, cX, cY, bV, bW, bX, bY, B, bZ int32
	_, _ = b4, cn
	b0 = m.G0
	c = b0 - 48
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b1 != 0 {
		bZ = 0
		goto L
	}
	if l2 != 0 {
		goto M
	}
	r = 121
a:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cD == 0 {
		goto N
	}
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if U != 0 {
		goto O
	}
	d = 0
P:
	cF = m.G15
	e = *(*int32)(unsafe.Add(a, uint32(cF)))
	if d == e {
		f = U
		goto Q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+84))
	if -1 < cH {
		goto i
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if cI&64 == 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cJ)+84))
	if -1 < bm {
		goto q
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if cK&64 == 0 {
		goto q
	}
	bn = 1
	if d == e {
		F = bn
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if V == 0 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if 1 <= bo {
		goto S
	}
	bs = 0
T:
	ag = bs
r:
	if ag == 0 {
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E)+88))
	f = cT
Q:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = bA
	if f != 0 {
		goto U
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+92))
	cU = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	k = bA
	l = cU
	n = bC
d:
	if l == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto k
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if n == 0 {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bQ {
		goto l
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bR
	if bR != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 49487
	cV = m.G6
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	A = m.Env.PyObject_CallFunction(m, cW, bS+29282, c)
	a = m.M
	if A != 0 {
		goto V
	}
	if f == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bT {
		goto b
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bU
	if bU == 0 {
		bX = f
		goto s
	}
b:
	bY = m.G1
	Fn4497(m, bY+37302, r, bY+1938)
	a = m.M
N:
	B = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4510(m, l0)
	a = m.M
	bZ = B
L:
	m.G0 = c + 48
	return bZ
M:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t == 0 {
		ah = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah + 99019
		b2 = m.G43
		b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
		b4 = m.Env.PyErr_Format(m, b3, ah+10711, c+16)
		a = m.M
		r = 122
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b5 = m.G11
	if ai == b5 {
		goto W
	}
	b6 = m.G13
	if ai != b6 {
		goto X
	}
W:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		ak = 0
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	ak = 0
Y:
	am = 0
	b = t
	L = ak
Z:
	o = am
aa:
	if L != 0 {
		goto ab
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b9 = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b8 != b9 {
		goto ac
	}
	if an <= o {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(ca+o<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if ao < 1073741824 {
		P = N
		aq = ao
		goto t
	}
	Q = N
u:
	ay = Q
	az = o + 1
ad:
	J = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ay
	if J == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	aC = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[3])))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[4])))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ce, R, cf)
	a = m.M
	if C == 0 {
		goto ae
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aD {
		i = C
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aD + 1
	i = C
v:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if ck != 0 {
		goto af
	}
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG + 72633
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aG+68169, c+32)
	a = m.M
	aH = 0
	v = i
	w = aH
	x = 121
	D = b
	y = aH
w:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if w == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if v == 0 {
		r = x
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		r = x
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		r = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = x
	goto a
y:
	v = 0
	w = ba
	x = bb
	D = bc
	y = bd
	goto w
z:
	a9 = 0
	ba = a9
	bb = a7
	bc = a8
	bd = a9
	goto y
A:
	a7 = 122
	a8 = a6
	goto z
X:
	I = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if I == 0 {
		r = 122
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	if al == 0 {
		a6 = I
		goto A
	}
	am = -1
	b = I
	L = al
	goto Z
B:
	a7 = 121
	a8 = b
	goto z
ag:
	cy = m.G26
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < a3 {
		goto ah
	}
	cz = m.G26
	*(*int32)(unsafe.Add(a, uint32(cz))) = a3 + 1
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	cA = m.G26
	if 1073741823 < a4 {
		B = cA
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	cB = m.G26
	if a5 != 0 {
		B = cB
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	cC = m.G26
	B = cC
	goto e
h:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto C
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
C:
	av = m.G14
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		B = av
		goto e
	}
	ax = m.G14
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	B = ax
	goto e
ab:
	ar = m.T0[L].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ar != 0 {
		ay = ar
		az = o
		goto ad
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto h
	}
	cb = m.G15
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn4521(m, as, cc)
	a = m.M
	if cd == 0 {
		a6 = b
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
	Q = P
	goto u
ac:
	if an <= o {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+16+o<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		Q = O
		goto u
	}
	P = O
	aq = ap
	goto t
ae:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ai
	}
	cg = m.G20
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aE, ch)
	a = m.M
	if ci == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aF = Fn4500(m, R)
	a = m.M
	if aF == 0 {
		goto B
	}
	i = aF
	goto v
af:
	co = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = m.G32
	if co == cp {
		goto aj
	}
	u = i
	aM = -2147483648
	p = 0
	aN = c + 40
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	cq = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cs
	ct = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[5])))
	if q == 0 {
		aW = u
		aX = p
		goto al
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aO + 1
am:
	j = m.Env.PyObject_Vectorcall(m, u, aN, aM, q)
	a = m.M
	if p == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aT {
		goto E
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aU
	if aU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if j != 0 {
		goto an
	}
	aV = 0
	aW = aV
	aX = aV
al:
	v = aW
	w = 0
	x = 121
	D = b
	y = aX
	goto w
aj:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aI {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ + 1
ap:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto F
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	u = S
	aM = 1
	p = T
	aN = c + 36
	goto ak
an:
	cu = m.G26
	if j == cu {
		goto G
	}
	cv = m.G14
	if j == cv {
		goto G
	}
	cw = m.G5
	if j != cw {
		goto aq
	}
G:
	cx = m.G26
	a0 = base.B2i32(j == cx)
ar:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if a0 == 0 {
		o = az
		goto aa
	}
	goto ag
aq:
	aY = 0
	aZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if aY <= aZ {
		a0 = aZ
		goto ar
	}
	ba = j
	bb = 121
	bc = b
	bd = aY
	goto y
O:
	cE = *(*int32)(unsafe.Add(a, uint32(U)+4))
	d = cE
	goto P
i:
	cS = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ag = cS
	goto r
q:
	if bm&67108864 == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= Z {
		goto as
	}
	af = 0
I:
	ag = af
	goto r
c:
	bs = F
	goto T
R:
	Y = d
at:
	if Y == 0 {
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y)+128))
	if br != e {
		Y = br
		goto at
	}
	F = bn
	goto c
S:
	W = V + 16
	X = bo + -1
av:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	bq = base.B2i32(bp == e)
	if bp == e {
		F = bq
		goto c
	}
	if X != 0 {
		W = W + 4
		X = X + -1
		goto av
	}
	F = bq
	goto c
au:
	cL = m.G23
	F = base.B2i32(e == cL)
	goto c
as:
	aa = e + 16
	bt = Z
aw:
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if d == cM {
		goto ax
	}
	bu = bt + -1
	if bu != 0 {
		aa = aa + 4
		bt = bu
		goto aw
	}
	ab = 0
ay:
	z = *(*int32)(unsafe.Add(a, uint32(e+16+ab<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+84))
	if -1 < cO {
		goto f
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if cP&64 == 0 {
		goto f
	}
	K = 1
	if d == z {
		G = K
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if ac == 0 {
		goto az
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if bv < 1 {
		goto f
	}
	ad = ac + 16
	bw = bv
aA:
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cQ == z {
		G = K
		goto g
	}
	bx = bw + -1
	if bx == 0 {
		goto f
	}
	ad = ad + 4
	bw = bx
	goto aA
ax:
	af = 1
	goto I
g:
	af = G
	goto I
aB:
	G = 0
	goto g
f:
	bz = ab + 1
	if bz != Z {
		ab = bz
		goto ay
	}
	goto aB
az:
	ae = d
aC:
	if ae == 0 {
		goto aD
	}
	by = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if by != z {
		ae = by
		goto aC
	}
	G = K
	goto g
aD:
	cR = m.G23
	if z == cR {
		G = K
		goto g
	}
	goto f
U:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bD + 1
aE:
	h = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	if h == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bE + 1
J:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bF {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bF + 1
aF:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bG + 1
aG:
	bH = *(*int32)(unsafe.Add(a, uint32(E)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = f
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bI {
		goto K
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bJ
	if bJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if h == 0 {
		k = g
		l = H
		n = 0
		goto d
	}
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		k = g
		l = H
		n = h
		goto d
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		k = g
		l = H
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	l = H
	n = h
	goto d
K:
	if h != 0 {
		goto aH
	}
	k = g
	l = H
	n = 0
	goto d
s:
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto b
V:
	m.Env.PyException_SetCause(m, A, f)
	a = m.M
	cX = m.G6
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	m.Env.PyErr_SetObject(m, cY, A)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto b
	}
	bX = A
	goto s
}
func Fn5011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b1, b, d, b2, b3, aC, b4, b5, b6, l, aD, b7, b8, b9, I, ca int32
	var cb, aE, aF, J, cc, aG, K, L, aH, aI, aJ, cd, am, h, n, ce int32
	var aK, cf, an, aL, ao, aM, aN, ap, aq, u, aO, ar, aP, aQ, cg, ch int32
	var ci, v, aR, aS, aT, aU, aV, f, aW, aX, c, aY, cj, ck, aZ, a0 int32
	var N, a1, cl, a2, as, a3, a4, w, cm, cn, co, cp, at, a5, a6, a7 int32
	var cq, cr, cs, O, a8, au, a9, ba, av, bb, x, y, bc, bd, P, e int32
	var be, bf, ct, aw, i, z, bg, cu, cv, bh, bi, bj, bk, bl, A, B int32
	var Q, bm, bn, R, bo, bp, cw, g, bq, cx, cy, cz, br, bs, cA, ax int32
	var cB, C, bt, bu, cC, cD, cE, bv, o, bw, bx, by, bz, bA, bB, j int32
	var S, ay, cF, cG, bC, bD, bE, T, U, V, bF, cH, az, W, bG, bH int32
	var bI, bJ, bK, bL, aA, cI, bM, bN, cJ, cK, cL, D, E, F, G, H int32
	var X, Y, bO, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, bP int32
	var bQ, p, q, r, s, t, bR, bS, bT, bU, bV, bW, bX, bY, k, cM int32
	var bZ, b0, al, aB int32
	_, _, _, _, _ = b9, cp, cs, cz, cL
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b2 {
	case 0:
		goto K
	case 1:
		goto L
	default:
		aB = 0
	}
r:
	m.G0 = b + 80
	return aB
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	aB = al
	goto r
a:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cM != 0 {
		goto M
	}
	al = 0
	goto c
d:
	if s == 0 {
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto k
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if t == 0 {
		k = r
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		k = r
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = r
	goto a
s:
	bP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bP {
		p = af
		q = ag
		r = ah
		s = aj
		t = ak
		goto d
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	if bQ != 0 {
		p = af
		q = ag
		r = ah
		s = aj
		t = ak
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	p = af
	q = ag
	r = ah
	s = aj
	t = ak
	goto d
l:
	if ac == 0 {
		p = Z
		q = aa
		r = ab
		s = ad
		t = ae
		goto d
	}
	af = Z
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	goto s
e:
	bO = 0
	Z = bO
	aa = bO
	ab = X
	ac = f
	ad = c
	ae = Y
	goto l
b:
	Z = D
	aa = E
	ab = F
	ac = G
	ad = 0
	ae = H
	goto l
t:
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aA = 0
	cI = Fn4931(m)
	a = m.M
	if cI == aA {
		goto N
	}
	D = i
	E = 0
	F = P
	G = f
	H = aA
	goto b
v:
	bI = 0
	D = bI
	E = g
	F = 1025
	G = f
	H = bI
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aW
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aB = az
	goto r
O:
	if S <= 1073741823 {
		goto P
	}
	az = j
	goto m
f:
	bF = 0
	D = bF
	E = bF
	F = T
	G = U
	H = V
	goto b
w:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G13
	if aY == cj {
		goto Q
	}
	ck = m.G11
	if aY != ck {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != 2 {
		w = aZ
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		a2 = a0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a1 + 1
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = cl
S:
	as = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if a3 <= 1073741823 {
		ba = N
		av = as
		bb = a3
		goto y
	}
	x = N
	y = as
z:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		A = x
		B = y
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd == 0 {
		bj = x
		bk = y
		bl = c
		goto A
	}
	A = x
	B = y
g:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	if Q == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	if R == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if g != 0 {
		goto T
	}
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq + 21577
	cx = m.G17
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, bq+68169, b+16)
	a = m.M
	T = 1025
	U = f
	V = 0
	goto f
h:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	aT = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < aU {
		al = aT
		goto c
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	al = aV
	goto c
C:
	aP = m.T0[ar].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if aP != 0 {
		f = u
		aW = aO
		aX = ar
		c = aP
		goto w
	}
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		v = u
		goto h
	}
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = Fn4694(m, aQ, ch)
	a = m.M
	if ci != 0 {
		goto U
	}
	T = 1026
	U = u
	V = 0
	goto f
q:
	ce = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if am != ce {
		goto V
	}
	if aK <= n {
		v = h
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	an = *(*int32)(unsafe.Add(a, uint32(cf+n<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(an)))
	if aL < 1073741824 {
		aN = aL
		ap = an
		goto D
	}
	aq = an
E:
	f = h
	aW = n + 1
	aX = 0
	c = aq
	goto w
L:
	L = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aH
	if l2 != 0 {
		goto W
	}
	T = 1025
	U = L
	V = aH
	goto f
K:
	b3 = m.G5
	if l2 == b3 {
		goto X
	}
	aC = 1025
	if l2 == 0 {
		k = aC
		goto a
	}
	b4 = m.G1
	b5 = m.G16
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+38944)
	a = m.M
	k = aC
	goto a
X:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		aD = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = aD + 99019
		b7 = m.G43
		b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
		b9 = m.Env.PyErr_Format(m, b8, aD+10711, b)
		a = m.M
		k = 1026
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = m.G11
	if I == ca {
		goto Y
	}
	cb = m.G13
	if I != cb {
		goto Z
	}
Y:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		am = I
		h = l
		n = aE
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	am = I
	h = l
	n = aE
	goto q
Z:
	J = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if J == 0 {
		k = 1026
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cc)+112))
	if aG != 0 {
		u = J
		aO = -1
		ar = aG
		goto C
	}
	K = 0
	af = K
	ag = K
	ah = 1026
	ai = J
	aj = K
	ak = K
	goto s
W:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aJ != 0 {
		u = L
		aO = aI
		ar = aJ
		goto C
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	am = cd
	h = L
	n = aI
	goto q
D:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aN + 1
	aq = ap
	goto E
V:
	if aK <= n {
		v = h
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h+n<<2+16)))
	aM = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aM {
		aq = ao
		goto E
	}
	aN = aM
	ap = ao
	goto D
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	v = u
	goto h
A:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	A = bj
	B = bk
	goto g
R:
	P = 1026
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e != 0 {
		goto aa
	}
	X = P
	Y = 0
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(av))) = bb + 1
	x = ba
	y = av
	goto z
ab:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a8 + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741824 <= a9 {
		x = O
		y = au
		goto z
	}
	ba = O
	av = au
	bb = a9
	goto y
x:
	if w < 3 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cm = m.G1
	cn = m.G34
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, cm+107293, b+32)
	a = m.M
	X = 1026
	Y = 0
	goto e
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a4 == 2 {
		goto ab
	}
	w = a4
	goto x
ad:
	at = 0
	a5 = 1026
	if w < at {
		X = a5
		Y = at
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	a6 = m.G1
	if w == 1 {
		goto ae
	}
	a7 = 29282
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cq = m.G34
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, a6+56032, b+48)
	a = m.M
	X = a5
	Y = at
	goto e
ae:
	a7 = 107829
	goto af
aa:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ct)+112))
	i = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i == 0 {
		bJ = 0
		goto t
	}
	z = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if z == 0 {
		bJ = 1
		goto t
	}
	bg = 0
	cu = m.T0[aw].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cv = Fn4934(m, cu, 2)
	a = m.M
	if cv < bg {
		Z = i
		aa = z
		ab = P
		ac = f
		ad = bg
		ae = e
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		A = i
		B = z
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		A = i
		B = z
		goto g
	}
	bj = i
	bk = z
	bl = e
	goto A
T:
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < br {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
ag:
	bs = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[7])))
	cB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ax, cB)
	a = m.M
	if C == 0 {
		goto ah
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		o = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bt + 1
	o = C
G:
	bw = 1025
	bx = m.Env.PyObject_IsInstance(m, g, o)
	a = m.M
	if bx != -1 {
		goto ai
	}
	D = o
	E = g
	F = bw
	G = f
	H = 0
	goto b
ah:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aj
	}
	cC = m.G20
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bu, cD)
	a = m.M
	if cE == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	bv = Fn4666(m, ax)
	a = m.M
	if bv == 0 {
		goto v
	}
	o = bv
	goto G
ai:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto H
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto I
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if bx == 0 {
		goto O
	}
	if 1073741823 < S {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
ak:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	bC = m.Env.PyObject_VectorcallMethod(m, cG, b+72, int32(-2147483647), ay)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	if bC != 0 {
		az = bC
		goto m
	}
	T = bw
	U = f
	V = ay
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	cH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = cH
	goto m
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	bM = m.G1
	if i != 0 {
		goto al
	}
	bN = 29282
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM + bN
	cJ = m.G34
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bM+56032, b+64)
	a = m.M
	D = i
	E = 0
	F = P
	G = f
	H = aA
	goto b
al:
	bN = 107829
	goto am
M:
	bZ = 0
	Fn4949(m, bZ)
	a = m.M
	b0 = m.G1
	Fn4659(m, b0+37302, k, b0+1823)
	a = m.M
	al = bZ
	goto c
}
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, be, b, c, bf, bg, bh, W, bi, X, I, bj, Y, bk, bl, d int32
	var bm, Z, aa, ab, bn, bo, ac, ad, J, ae, af, ag, bp, i, ah, ai int32
	var bq, br, o, aj, ak, al, am, an, bs, z, ao, ap, aq, A, j, ar int32
	var bt, bu, bv, p, as, at, bw, au, q, av, e, K, bx, aw, ax, L int32
	var ay, r, az, N, by, bz, aA, bA, aB, aC, bB, bC, aD, aE, aF, bD int32
	var B, aG, aH, bE, bF, O, aI, aJ, aK, aL, bG, bH, aM, s, t, u int32
	var k, aN, bI, bJ, bK, v, aO, aP, aQ, aR, aS, P, aT, aU, bL, bM int32
	var bN, bO, bP, C, aV, aW, w, x, aX, aY, y, aZ, a0, D, a1, a2 int32
	var a3, a4, a5, a6, l, E, F, bQ, bR, G, a7, a8, a9, ba, bb, bc int32
	var Q, H, R, S, T, bS, U, bT, bU, bV, f, g, h, bW, bX, bY int32
	var bd int32
	var V int64
	_ = bR
	n = 0
	be = m.G0
	b = be - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bf {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
		bd = n
	}
I:
	m.G0 = b + 32
	return bd
b:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bd = bY
	goto I
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4670(m, l0)
	a = m.M
	goto b
a:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if bW == 0 {
		goto d
	}
	Fn4949(m, 0)
	a = m.M
	bX = m.G1
	Fn4659(m, bX+24531, g, h)
	a = m.M
	goto d
e:
	Fn4924(m, H, S, T, R)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4616(m, bS)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn4616(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4616(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	bV = m.G1
	f = H
	g = 1240
	h = bV + 1823
	goto a
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	D = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ
	if D == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	if y == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	if x == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F == 0 {
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bQ == l {
		goto s
	}
	bR = m.Env.PyException_SetTraceback(m, F, l)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = F
	if G == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	f = w
	g = aX
	h = aY
	goto a
t:
	Fn4920(m, q, b+24, b+20, b+16)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aN + 1
J:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	v = m.Env.PyObject_VectorcallMethod(m, bK, b+8, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if v == 0 {
		H = q
		R = s
		S = t
		T = u
		goto e
	}
	aQ = Fn4994(m, l0, v, b+28)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if aQ == 1 {
		goto K
	}
	if aQ != 0 {
		H = q
		R = s
		S = t
		T = u
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bL = m.G1
	w = q
	x = s
	aX = 1238
	aY = bL + 1823
	y = t
	aZ = u
	goto r
c:
	aM = 0
	s = aM
	t = aM
	u = K
	goto t
L:
	aL = m.G1
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, aL+68759)
	a = m.M
	f = l1
	g = W
	h = aL + 1823
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	goto d
M:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	aK = A
	goto x
H:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	bF = m.G1
	if l2 != 0 {
		aK = bE
		goto x
	}
	f = l1
	g = 1240
	h = bF + 1823
	goto a
N:
	aD = Fn4994(m, l0, p, b+28)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	bD = m.G1
	if aD == 1 {
		goto O
	}
	if aD == 0 {
		goto M
	}
	f = l1
	g = au
	h = bD + 1823
	goto a
G:
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	V = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = V
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = V
	aB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bA
	if l2 == 0 {
		H = l1
		R = aB
		S = aA
		T = aC
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = l1
	x = aB
	aX = bC
	aY = bB
	y = aA
	aZ = aC
	goto r
l:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(q)+92))
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = K
	if e == K {
		goto P
	}
	bx = m.G5
	if e != bx {
		goto Q
	}
P:
	if e == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + 1
R:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	p = m.Env.PyObject_VectorcallMethod(m, bv, b+8, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bw = m.G1
	au = 1240
	if p != 0 {
		goto N
	}
	f = l1
	g = au
	h = bw + 1823
	goto a
F:
	if l2 == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aq {
		A = l2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq + 1
	A = l2
	goto m
E:
	bg = m.G5
	if l2 == bg {
		goto S
	}
	bh = m.G1
	W = 1234
	if l2 != 0 {
		goto L
	}
	f = l1
	g = W
	h = bh + 1823
	goto a
S:
	bi = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if Y == 0 {
		goto T
	}
	bk = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, I, X)
	a = m.M
	d = bk
U:
	bm = m.G1
	Z = 1236
	if d != 0 {
		goto V
	}
	f = l1
	g = Z
	h = bm + 1823
	goto a
T:
	bl = m.Env.PyObject_GetAttr(m, I, X)
	a = m.M
	d = bl
	goto U
V:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
W:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, bo, b+8, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto n
	}
	J = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		af = J
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae
X:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bp = m.G1
	if ac == 0 {
		f = l1
		g = Z
		h = bp + 1823
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ah + 1
Y:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	o = m.Env.PyObject_VectorcallMethod(m, br, b+8, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if o == 0 {
		goto l
	}
	al = Fn4994(m, l0, o, b+28)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto C
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if al == 1 {
		goto Z
	}
	if al != 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = bs
	goto m
Z:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto b
Q:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
aa:
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r != 0 {
		goto ab
	}
	N = 0
D:
	s = N
	t = L
	u = e
	goto t
ab:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		N = r
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	N = r
	goto D
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bM
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1238
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bO
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bP + 1823
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto b
}
func Fn6821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, ac, bj, B, ad, N, ae, O, af, P, bk, bl, Q, ag, R int32
	var ah, C, bm, bn, bo, S, bp, bq, ai, T, U, aj, br, ak, al, V int32
	var n, o, bs, bt, bu, bv, am, bw, an, e, g, bx, ao, by, bz, c int32
	var bA, bB, bC, bD, ap, aq, ar, as, at, au, bE, W, bF, v, av, aw int32
	var bG, bH, bI, ax, bJ, ay, bK, az, bL, bM, i, bN, aA, bO, aB, bP int32
	var bQ, p, D, aC, bR, aD, bS, aE, bT, bU, d, aF, X, bV, bW, Y int32
	var aG, Z, aH, aI, aJ, w, q, j, r, s, aK, aL, f, aM, bX, bY int32
	var aN, x, aO, aP, bZ, b0, aa, ab, aQ, aR, aS, aT, y, t, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, E, F, G, a4, a5, k, l, a6 int32
	var a7, h, a8, u, H, a9, ba, I, bb, bc, z, J, b1, b2, b3, K int32
	var bd, be, L, bf, bg, bh, A int32
	var b4 int64
	_, _ = bo, b3
	bi = m.G0
	b = bi - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ac = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	b4 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto m
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 40035
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29282
	bm = m.G16
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, C+107209, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bh = m.G1
	Fn6255(m, bh+39997, 1533, bh+2714)
	a = m.M
	A = 0
f:
	m.G0 = b + 80
	return A
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto e
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = be
	if be != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 40035
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 29282
	b1 = m.G16
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, J+107209, b+32)
	a = m.M
	goto d
C:
	z = n + 2
	goto b
D:
	z = n + 3
	goto b
g:
	bw = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[15])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ao == 0 {
		goto E
	}
	by = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, g, an)
	a = m.M
	c = by
F:
	if c != 0 {
		goto G
	}
	h = 1534
a:
	a8 = m.G1
	Fn6255(m, a8+39997, h, a8+2714)
	a = m.M
	u = 0
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		A = u
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		A = u
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		A = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	A = u
	goto f
p:
	ai = (2 - l2) & 3
	if ai == 0 {
		V = l2
		goto H
	}
	T = l2
	U = b + 72 + l2<<2
	aj = ai
I:
	br = *(*int32)(unsafe.Add(a, uint32(U)))
	if br == 0 {
		z = T
		goto b
	}
	ak = T + 1
	al = aj + -1
	if al != 0 {
		T = ak
		U = U + 4
		aj = al
		goto I
	}
	V = ak
H:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = V
	o = b + 72 + V<<2
J:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if bs == 0 {
		z = n
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bt != 0 {
		goto K
	}
	z = n + 1
	goto b
z:
	S = 0
	bp = m.G1
	bq = Fn6687(m, l3, ad, b+56, S, b+72, l2, B, bp+40035, S)
	a = m.M
	if bq < S {
		goto d
	}
	goto p
m:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bk = m.G1
	bl = Fn6687(m, l3, ad, b+56, P, b+72, l2, B, bk+40035, P)
	a = m.M
	if bl < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto n
K:
	bu = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bu == 0 {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bv == 0 {
		goto D
	}
	am = n + 4
	if am != 2 {
		n = am
		o = o + 16
		goto J
	}
	goto g
E:
	bz = m.Env.PyObject_GetAttr(m, g, an)
	a = m.M
	c = bz
	goto F
G:
	bA = m.G26
	if c == bA {
		goto q
	}
	bB = m.G14
	if c == bB {
		goto q
	}
	bC = m.G5
	if c != bC {
		goto P
	}
q:
	bD = m.G26
	ar = base.B2i32(c == bD)
Q:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if ar == 0 {
		goto R
	}
	au = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[16])))
	W = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[17])))
	bF = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bE, W, bF)
	a = m.M
	if v == 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		f = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	f = v
s:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aM + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aN = 0
	x = m.Env.PyObject_VectorcallMethod(m, bY, b+56, int32(-2147483646), aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if x != 0 {
		goto U
	}
	E = f
	F = aN
	G = 1535
V:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		k = F
		l = G
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		k = F
		l = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = F
	l = G
j:
	if k == 0 {
		h = l
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		h = l
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		h = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = i
	u = w
	goto o
c:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if q == 0 {
		k = r
		l = s
		goto j
	}
	E = q
	F = r
	G = s
	goto V
P:
	ap = 0
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ap <= aq {
		ar = aq
		goto Q
	}
	q = ap
	j = c
	r = 0
	s = 1534
	goto c
R:
	bJ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[19])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if az == 0 {
		goto X
	}
	bL = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	i = bL
Y:
	if i != 0 {
		goto Z
	}
	h = 1536
	goto a
S:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto v
	}
	bG = m.G20
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aw, bH)
	a = m.M
	if bI != 0 {
		goto aa
	}
	h = 1535
	goto a
v:
	ax = Fn6258(m, W)
	a = m.M
	if ax != 0 {
		f = ax
		goto s
	}
	h = 1535
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
X:
	bM = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	i = bM
	goto Y
Z:
	bN = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[20])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aB == 0 {
		goto ab
	}
	bP = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	p = bP
ac:
	D = 1536
	aC = 0
	if p != 0 {
		goto ad
	}
	q = 0
	j = i
	r = aC
	s = D
	goto c
ab:
	bQ = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	p = bQ
	goto ac
ad:
	bR = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[21])))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aE == 0 {
		goto ae
	}
	bT = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	d = bT
af:
	if d == 0 {
		q = p
		j = i
		r = aC
		s = D
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ag:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	Y = m.Env.PyObject_VectorcallMethod(m, bW, b+56, int32(-2147483647), X)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto k
	}
	Z = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		aI = Z
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH
ah:
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if Y == 0 {
		q = p
		j = i
		r = X
		s = D
		goto c
	}
	w = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if w != 0 {
		goto W
	}
	q = p
	j = i
	r = Y
	s = D
	goto c
ae:
	bU = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	d = bU
	goto af
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G32
	if bZ == b0 {
		goto ai
	}
	y = f
	t = 0
	aU = b + 60
	aV = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aW = 0
	aX = Fn6235(m, y, aU, aV, aW)
	a = m.M
	if t == aW {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if aX != 0 {
		u = aX
		goto o
	}
	h = 1535
	goto a
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aQ + 1
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aR {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aR + 1
al:
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	y = aa
	t = ab
	aU = b + 56
	aV = 2
	goto aj
}
func Fn6915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a3, b, S, t, T, B, U, C, V, D, W, E, a4, a5, F int32
	var X, G, Y, H, Z, u, a6, a7, a8, I, a9, ba, aa, ab, J, K int32
	var bb, L, N, g, h, bc, bd, be, bf, ac, bg, c, d, ad, bh, bi int32
	var bj, bk, l, O, ae, af, bl, ag, bm, bn, bo, bp, bq, ah, br, ai int32
	var bs, n, bt, aj, ak, al, bu, bv, am, an, ao, ap, bw, P, aq, bx int32
	var by, bz, bA, i, ar, bB, bC, e, as, at, bD, bE, bF, bG, au, av int32
	var aw, ax, o, ay, az, Q, bH, p, aA, q, aB, aC, bI, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, bJ, bK, bL, bM, bN, j, aM, k, aN, aO int32
	var v, aP, f, w, aQ, aR, aS, aT, aU, aV, r, x, bO, bP, bQ, y int32
	var aW, aX, z, aY, aZ, A, a0, a1, a2, s int32
	var bR, bS int64
	_, _, _ = a8, bN, bQ
	R = 0
	a3 = m.G0
	b = a3 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	S = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	if l3 == R {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto p
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 57387
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 29282
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+107209, b+16)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	a2 = m.G1
	Fn6255(m, a2+57356, 2461, a2+2714)
	a = m.M
	s = 0
f:
	m.G0 = b + 112
	return s
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x + 57387
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x + 29282
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, x+107209, b+48)
	a = m.M
	goto d
F:
	r = h + 2
	goto b
G:
	r = h + 3
	goto b
H:
	r = l2 + K
	goto b
g:
	bg = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ad = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[25])))
	if d == ad {
		goto s
	}
	bh = m.G5
	if d == bh {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G33
	if bi != bj {
		goto I
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = l & 32
	ae = int32(uint32(l)>>2) & 7
	if ae == 1 {
		goto J
	}
	if ae != 2 {
		goto K
	}
	if O == 0 {
		goto L
	}
	if l&64 != 0 {
		goto M
	}
	af = 28
N:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(d+af))))
	n = bl
i:
	if n != 47 {
		goto h
	}
s:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
O:
	al = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	am = m.Env.PyObject_VectorcallMethod(m, bv, b+80, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if am != 0 {
		f = am
		goto a
	}
	v = 2463
l:
	aP = m.G1
	Fn6255(m, aP+57356, v, aP+2714)
	a = m.M
	f = 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		s = f
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		s = f
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		s = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = f
	goto f
u:
	aa = 3
	ab = l2 & aa
	if ab == aa {
		N = l2
		goto P
	}
	J = b + 96 + l2<<2
	K = 0
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		goto H
	}
	L = K + 1
	if ab^L != 3 {
		J = J + 4
		K = L
		goto Q
	}
	N = l2 + L
P:
	if uint32(l2) < 3 {
		goto g
	}
	g = b + 96 + N<<2
	h = N
R:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		r = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto S
	}
	r = h + 1
	goto b
C:
	I = 0
	a9 = m.G1
	ba = Fn6687(m, l3, T, b+80, I, b+96, l2, t, a9+57387, I)
	a = m.M
	if ba < I {
		goto d
	}
	goto u
p:
	if l2 != 3 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	E = 0
	a4 = m.G1
	a5 = Fn6687(m, l3, T, b+80, E, b+96, l2, t, a4+57387, E)
	a = m.M
	if a5 < E {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto q
D:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto r
S:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto G
	}
	ac = h + 4
	if ac != 3 {
		g = g + 16
		h = ac
		goto R
	}
	goto g
h:
	ap = Fn6847(m, c, d)
	a = m.M
	if 0 <= ap {
		goto Z
	}
	v = 2464
	goto l
I:
	bt = m.Env.PyObject_RichCompare(m, d, ad, int32(2))
	a = m.M
	aj = Fn6765(m, bt)
	a = m.M
	if 0 <= aj {
		goto aa
	}
	v = 2462
	goto l
K:
	if O == 0 {
		goto ab
	}
	if l&64 != 0 {
		goto ac
	}
	ah = 28
ad:
	ai = d + ah
ae:
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	n = bs
	goto i
L:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	n = bq
	goto i
J:
	if O == 0 {
		goto af
	}
	if l&64 != 0 {
		goto ag
	}
	ag = 28
ah:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d+ag))))
	n = bm
	goto i
M:
	af = 20
	goto N
af:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	n = bo
	goto i
ag:
	ag = 20
	goto ah
ab:
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ai = br
	goto ae
ac:
	ah = 20
	goto ad
aa:
	if aj == 0 {
		goto h
	}
	goto s
Z:
	if ap == 0 {
		goto ai
	}
	bw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[27])))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		f = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[27])))
	f = by
	goto a
ai:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[25])))
	i = m.Env.PyNumber_Add(m, d, bA)
	a = m.M
	if i == 0 {
		v = 2466
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bC, b+80, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if e != 0 {
		goto ak
	}
	j = 2467
c:
	aM = m.G1
	Fn6255(m, aM+57356, j, aM+2714)
	a = m.M
al:
	k = 0
o:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		f = k
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = k
	goto a
ak:
	bD = m.G26
	if e == bD {
		goto w
	}
	bE = m.G14
	if e == bE {
		goto w
	}
	bF = m.G5
	if e != bF {
		goto am
	}
w:
	bG = m.G26
	av = base.B2i32(e == bG)
an:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if av == 0 {
		goto ao
	}
	o = 2468
	ay = m.Env.PyObject_Size(m, i)
	a = m.M
	if ay == -1 {
		j = o
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if Q == 0 {
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bH == 0 {
		goto y
	}
	p = m.Env.PyLong_FromSsize_t(m, ay)
	a = m.M
	if p == 0 {
		j = o
		goto c
	}
	aA = m.G5
	q = m.Env.PySlice_New(m, p, aA, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if q == 0 {
		j = o
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aD = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if aD == 0 {
		j = o
		goto c
	}
	k = aD
	goto o
y:
	bJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	bK = m.G1
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, bK+72129, b)
	a = m.M
	j = o
	goto c
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aL = m.G1
	Fn6255(m, aL+57356, 2467, aL+2714)
	a = m.M
	goto al
am:
	au = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if au < 0 {
		goto ap
	}
	av = au
	goto an
ao:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		k = aG
		goto o
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	k = aI
	goto o
}
func Fn6928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, be, b, j, k, ab, J, ac, K, ad, L, ae, N, af, O, bf int32
	var bg, P, bh, bi, bj, bk, l, bl, bm, bn, Q, bo, bp, ag, ah, ai int32
	var R, S, bq, aj, ak, T, e, f, br, bs, bt, bu, al, am, n, g int32
	var o, bv, bw, bx, p, q, an, r, U, V, W, X, ao, by, ap, aq int32
	var s, bz, bA, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, bB int32
	var t, bC, bD, bE, bF, u, aC, aD, h, aE, aF, aG, aH, aI, aJ, d int32
	var v, aK, aL, w, aM, aN, x, aO, aP, y, aQ, aR, z, aS, aT, A int32
	var aU, aV, B, aW, aX, Y, aY, bG, bH, bI, bJ, bK, C, aZ, a0, D int32
	var a1, a2, E, a3, a4, F, a5, a6, G, a7, a8, H, a9, ba, I, bb int32
	var bc, bd, i int32
	var Z, bL, bM, bN, bO int64
	_, _, _, _, _ = bk, bn, bx, bz, bK
	aa = 0
	be = m.G0
	b = be - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	j = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	if l3 == aa {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto u
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 27097
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 29282
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, l+107209, b+16)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if H == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	bd = m.G1
	Fn6255(m, bd+27061, 2595, bd+2714)
	a = m.M
	i = 0
d:
	m.G0 = b + 160
	return i
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
l:
	aY = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 27097
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aY+97321, b+48)
	a = m.M
	goto a
E:
	p = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if p != 0 {
		goto F
	}
	Y = b + 116
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o + 27097
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o + 29282
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, o+107209, b+64)
	a = m.M
	goto a
G:
	g = e + 3
	goto b
H:
	g = e + 2
	goto b
I:
	g = e + 1
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if n != 0 {
		goto E
	}
	Y = b + 112
	goto l
y:
	ag = 0
	ah = (ag - l2) & 3
	if ah == ag {
		T = l2
		goto J
	}
	ai = ah
	R = l2
	S = b + 128 + l2<<2
K:
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if bq == 0 {
		g = R
		goto b
	}
	aj = R + 1
	ak = ai + -1
	if ak != 0 {
		ai = ak
		R = aj
		S = S + 4
		goto K
	}
	T = aj
J:
	if uint32(l2+-1) < 3 {
		goto m
	}
	e = T
	f = b + 128 + T<<2
L:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br == 0 {
		g = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bs == 0 {
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bu == 0 {
		goto G
	}
	al = 4
	am = e + al
	if am != al {
		e = am
		f = f + 16
		goto L
	}
	goto m
B:
	Q = 0
	bo = m.G1
	bp = Fn6687(m, l3, ab, b+96, Q, b+128, l2, k, bo+27097, Q)
	a = m.M
	if bp < Q {
		goto a
	}
	goto y
u:
	if l2 != 4 {
		goto D
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 27097
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, P+97321, b)
	a = m.M
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	O = 0
	bf = m.G1
	bg = Fn6687(m, l3, ab, b+96, O, b+128, l2, k, bf+27097, O)
	a = m.M
	if bg < O {
		goto a
	}
	if 3 < uint32(l2) {
		goto m
	}
	goto y
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	goto w
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	goto x
F:
	q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if q == 0 {
		Y = b + 120
		goto l
	}
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[34])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[35])))
	if ao < 1 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if by != 108 {
		goto z
	}
	ap = m.G1
	aq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[35]))) = aq
	s = *(*int32)(unsafe.Add(a, uint32(ap+963572+aq<<2)+uint32(_consts[36])))
	base.MemoryFill(m, s, int32(0), int32(108))
	bz = m.Env.PyObject_Init(m, s, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
X:
	bB = m.G2
	t = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[39])))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	u = Fn6723(m, bB+3544, bC, c, bD, bE, bF)
	a = m.M
	if u == 0 {
		h = c
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = u
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = u
		aJ = c
		goto A
	}
	d = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if A == 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if B == 0 {
		i = d
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		i = d
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = d
	goto d
A:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = aI
	goto e
n:
	aE = m.G1
	Fn6255(m, aE+27061, 2595, aE+2714)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		d = 0
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	aH = 0
	if aG != 0 {
		d = aH
		goto e
	}
	aI = aH
	aJ = h
	goto A
z:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ar = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto Q
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		h = as
		goto n
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	h = au
	goto n
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bw, c, d, bx, by, ae, bz, bA, bB, bC, af, L, bD, ag, bE int32
	var bF, g, ah, bG, bH, ai, aj, ak, al, D, bI, am, bJ, N, E, F int32
	var G, an, ao, ap, bK, bL, t, n, b, O, h, bM, bN, aq, bO, P int32
	var ar, Q, as, R, at, S, au, av, bP, bQ, bR, aw, ax, ay, az, bS int32
	var aA, p, H, aB, aC, aD, bT, T, bU, u, aE, aF, bV, bW, bX, aG int32
	var j, bY, bZ, U, V, aH, aI, aJ, aK, v, aL, aM, q, b0, aN, i int32
	var aO, aP, aQ, aR, b1, b2, b3, b4, aS, aT, aU, aV, w, I, b5, k int32
	var b6, b7, W, X, aW, aX, aY, aZ, a0, x, a1, r, Y, y, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, Z, ba, bb, J, bc, bd, b8, l, b9, ca int32
	var aa, ab, be, bf, bg, bh, s, z, bi, bj, ac, K, bk, bl, bm, bn int32
	var bo, bp, A, B, C, bq, br, e, f, bs, bt, o, cb, bu, cc, bv int32
	ad = 0
	bw = m.G0
	c = bw - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bv = ad
	}
F:
	m.G0 = c + 16
	return bv
m:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = cc
	goto F
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cb == 0 {
		goto d
	}
	Fn6696(m, 0)
	a = m.M
	bu = m.G1
	Fn6255(m, bu+45236, o, bu+2714)
	a = m.M
	goto d
a:
	if f == 0 {
		o = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		o = e
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = e
	goto b
g:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		e = B
		f = C
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		e = B
		f = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = B
	f = C
	goto a
c:
	O = c + 8
	h = t
e:
	if n != 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM != bN {
		goto H
	}
	if aq <= h {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bO+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar < 1073741824 {
		R = P
		at = ar
		goto n
	}
	S = P
o:
	aA = S
	p = h + 1
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	if H == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16])))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[41])))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bT, T, bU)
	a = m.M
	if u == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		j = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	j = u
p:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = m.G32
	if bY == bZ {
		goto K
	}
	v = j
	aL = -2147483647
	aM = O
	q = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	aN = 0
	i = Fn6235(m, v, aM, aL, aN)
	a = m.M
	if q == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if i != 0 {
		goto M
	}
	e = 7176
	f = b
	goto a
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if l2 == ap {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = bL
	n = bK
	b = ao
	goto c
D:
	by = m.G5
	if l2 == by {
		goto O
	}
	ae = 7166
	if l2 == 0 {
		o = ae
		goto b
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+68759)
	a = m.M
	o = ae
	goto b
O:
	bC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[42])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ag == 0 {
		goto P
	}
	bE = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, L, af)
	a = m.M
	g = bE
Q:
	if g != 0 {
		goto R
	}
	o = 7175
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, L, af)
	a = m.M
	g = bF
	goto Q
R:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G11
	if ah == bG {
		goto S
	}
	bH = m.G13
	if ah != bH {
		goto T
	}
S:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai <= 1073741823 {
		goto U
	}
	t = 0
	n = 0
	b = g
	goto c
r:
	if 1073741823 < N {
		t = E
		n = F
		b = G
		goto c
	}
	an = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		t = E
		n = F
		b = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = E
	n = F
	b = G
	goto c
T:
	al = 7175
	D = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if D != 0 {
		goto V
	}
	A = g
	B = al
	C = 0
	goto g
U:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = 0
	N = aj
	E = ak
	F = ak
	G = g
	goto r
V:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if am == 0 {
		A = g
		B = al
		C = D
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	N = bJ
	E = -1
	F = am
	G = D
	goto r
N:
	e = 7177
	f = ao
	goto a
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		goto d
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = az + 1
	goto d
G:
	au = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if au != 0 {
		aA = au
		p = h
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn6292(m, av, bQ)
	a = m.M
	if bR != 0 {
		goto W
	}
	e = 7175
	f = b
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	S = R
	goto o
H:
	if aq <= h {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		S = Q
		goto o
	}
	R = Q
	at = as
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
J:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto t
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aF, bW)
	a = m.M
	if bX != 0 {
		goto X
	}
	e = 7176
	f = b
	goto a
t:
	aG = Fn6258(m, T)
	a = m.M
	if aG != 0 {
		j = aG
		goto p
	}
	e = 7176
	f = b
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	v = U
	aL = 2
	aM = c + 4
	q = V
	goto L
M:
	b1 = m.G26
	if i == b1 {
		goto v
	}
	b2 = m.G14
	if i == b2 {
		goto v
	}
	b3 = m.G5
	if i != b3 {
		goto aa
	}
v:
	b4 = m.G26
	aT = base.B2i32(i == b4)
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if aT == 0 {
		goto ac
	}
	if 1073741823 < I {
		k = w
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = b5
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = m.G32
	if b6 == b7 {
		goto ae
	}
	a0 = -2147483648
	x = k
	a1 = O
	r = 0
af:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	y = Fn6235(m, x, a1, a0, Y)
	a = m.M
	if r == Y {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	a6 = 7177
	if y == 0 {
		e = a6
		f = b
		goto a
	}
	a7 = Fn6701(m, l0, y, c+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if a7 == 1 {
		goto ag
	}
	if a7 != 0 {
		e = a6
		f = b
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = p
	goto e
aa:
	aS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ab
	}
	A = i
	B = 7176
	C = b
	goto g
ac:
	if 1073741823 < I {
		l = w
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = b8
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = m.G32
	if b9 == ca {
		goto ai
	}
	s = 0
	z = l
	bi = O
	bj = -2147483648
aj:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	K = Fn6235(m, z, bi, bj, ac)
	a = m.M
	if s == ac {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if K != 0 {
		goto ak
	}
	e = 7179
	f = b
	goto a
ae:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a0 = 1
	x = W
	a1 = c + 4
	r = X
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	s = ab
	z = aa
	bi = c + 4
	bj = 1
	goto aj
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		h = p
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		h = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = p
	goto e
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bw, c, d, bx, by, ae, bz, bA, bB, bC, af, L, bD, ag, bE int32
	var bF, g, ah, bG, bH, ai, aj, ak, al, D, bI, am, bJ, N, E, F int32
	var G, an, ao, ap, bK, bL, t, n, b, O, h, bM, bN, aq, bO, P int32
	var ar, Q, as, R, at, S, au, av, bP, bQ, bR, aw, ax, ay, az, bS int32
	var aA, p, H, aB, aC, aD, bT, T, bU, u, aE, aF, bV, bW, bX, aG int32
	var j, bY, bZ, U, V, aH, aI, aJ, aK, v, aL, aM, q, b0, aN, i int32
	var aO, aP, aQ, aR, b1, b2, b3, b4, aS, aT, aU, aV, w, I, b5, k int32
	var b6, b7, W, X, aW, aX, aY, aZ, a0, x, a1, r, Y, y, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, Z, ba, bb, J, bc, bd, b8, l, b9, ca int32
	var aa, ab, be, bf, bg, bh, s, z, bi, bj, ac, K, bk, bl, bm, bn int32
	var bo, bp, A, B, C, bq, br, e, f, bs, bt, o, cb, bu, cc, bv int32
	ad = 0
	bw = m.G0
	c = bw - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bv = ad
	}
F:
	m.G0 = c + 16
	return bv
m:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = cc
	goto F
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cb == 0 {
		goto d
	}
	Fn6696(m, 0)
	a = m.M
	bu = m.G1
	Fn6255(m, bu+47708, o, bu+2714)
	a = m.M
	goto d
a:
	if f == 0 {
		o = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		o = e
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = e
	goto b
g:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		e = B
		f = C
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		e = B
		f = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = B
	f = C
	goto a
c:
	O = c + 8
	h = t
e:
	if n != 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM != bN {
		goto H
	}
	if aq <= h {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bO+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar < 1073741824 {
		R = P
		at = ar
		goto n
	}
	S = P
o:
	aA = S
	p = h + 1
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	if H == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[16])))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[41])))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bT, T, bU)
	a = m.M
	if u == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		j = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	j = u
p:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = m.G32
	if bY == bZ {
		goto K
	}
	v = j
	aL = -2147483647
	aM = O
	q = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	aN = 0
	i = Fn6235(m, v, aM, aL, aN)
	a = m.M
	if q == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if i != 0 {
		goto M
	}
	e = 7192
	f = b
	goto a
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if l2 == ap {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = bL
	n = bK
	b = ao
	goto c
D:
	by = m.G5
	if l2 == by {
		goto O
	}
	ae = 7182
	if l2 == 0 {
		o = ae
		goto b
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+68759)
	a = m.M
	o = ae
	goto b
O:
	bC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[43])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ag == 0 {
		goto P
	}
	bE = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, L, af)
	a = m.M
	g = bE
Q:
	if g != 0 {
		goto R
	}
	o = 7191
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, L, af)
	a = m.M
	g = bF
	goto Q
R:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G11
	if ah == bG {
		goto S
	}
	bH = m.G13
	if ah != bH {
		goto T
	}
S:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai <= 1073741823 {
		goto U
	}
	t = 0
	n = 0
	b = g
	goto c
r:
	if 1073741823 < N {
		t = E
		n = F
		b = G
		goto c
	}
	an = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		t = E
		n = F
		b = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = E
	n = F
	b = G
	goto c
T:
	al = 7191
	D = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if D != 0 {
		goto V
	}
	A = g
	B = al
	C = 0
	goto g
U:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = 0
	N = aj
	E = ak
	F = ak
	G = g
	goto r
V:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if am == 0 {
		A = g
		B = al
		C = D
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	N = bJ
	E = -1
	F = am
	G = D
	goto r
N:
	e = 7193
	f = ao
	goto a
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		goto d
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = az + 1
	goto d
G:
	au = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if au != 0 {
		aA = au
		p = h
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn6292(m, av, bQ)
	a = m.M
	if bR != 0 {
		goto W
	}
	e = 7191
	f = b
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	S = R
	goto o
H:
	if aq <= h {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		S = Q
		goto o
	}
	R = Q
	at = as
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
J:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto t
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aF, bW)
	a = m.M
	if bX != 0 {
		goto X
	}
	e = 7192
	f = b
	goto a
t:
	aG = Fn6258(m, T)
	a = m.M
	if aG != 0 {
		j = aG
		goto p
	}
	e = 7192
	f = b
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	v = U
	aL = 2
	aM = c + 4
	q = V
	goto L
M:
	b1 = m.G26
	if i == b1 {
		goto v
	}
	b2 = m.G14
	if i == b2 {
		goto v
	}
	b3 = m.G5
	if i != b3 {
		goto aa
	}
v:
	b4 = m.G26
	aT = base.B2i32(i == b4)
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if aT == 0 {
		goto ac
	}
	if 1073741823 < I {
		k = w
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = b5
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = m.G32
	if b6 == b7 {
		goto ae
	}
	a0 = -2147483648
	x = k
	a1 = O
	r = 0
af:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	y = Fn6235(m, x, a1, a0, Y)
	a = m.M
	if r == Y {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	a6 = 7193
	if y == 0 {
		e = a6
		f = b
		goto a
	}
	a7 = Fn6701(m, l0, y, c+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if a7 == 1 {
		goto ag
	}
	if a7 != 0 {
		e = a6
		f = b
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = p
	goto e
aa:
	aS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ab
	}
	A = i
	B = 7192
	C = b
	goto g
ac:
	if 1073741823 < I {
		l = w
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = b8
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = m.G32
	if b9 == ca {
		goto ai
	}
	s = 0
	z = l
	bi = O
	bj = -2147483648
aj:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	K = Fn6235(m, z, bi, bj, ac)
	a = m.M
	if s == ac {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if K != 0 {
		goto ak
	}
	e = 7195
	f = b
	goto a
ae:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a0 = 1
	x = W
	a1 = c + 4
	r = X
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	s = ab
	z = aa
	bi = c + 4
	bj = 1
	goto aj
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		h = p
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		h = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = p
	goto e
}
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a5, b, Y, r, Z, F, aa, G, ab, H, ac, I, a6, a7, J int32
	var ad, K, ae, L, af, s, a8, a9, ba, N, bb, bc, ag, ah, O, P int32
	var bd, Q, R, j, k, be, bf, bg, bh, ai, bi, h, c, l, bj, aj int32
	var S, bk, bl, ak, bm, bn, al, am, an, t, bo, bp, ao, ap, bq, o int32
	var br, bs, T, bt, bu, bv, bw, aq, i, bx, by, bz, bA, bB, U, ar int32
	var as, at, au, bC, av, bD, aw, bE, bF, d, V, bG, bH, ax, u, ay int32
	var bI, bJ, bK, bL, az, v, aA, aB, aC, aD, bM, aE, bN, aF, bO, bP int32
	var e, W, bQ, bR, aG, w, aH, bS, bT, bU, bV, aI, x, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, f, g, aR, n, y, aS, aT, z, aU, aV, A int32
	var aW, aX, p, B, bW, bX, bY, C, aY, aZ, D, a0, a1, E, a2, a3 int32
	var a4, q int32
	var bZ, b0 int64
	_, _ = ba, bY
	X = 0
	a5 = m.G0
	b = a5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == X {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto f
	}
	if r == 0 {
		goto q
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 42366
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29282
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+107209, b)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	a4 = m.G1
	Fn6255(m, a4+42340, 7198, a4+2714)
	a = m.M
	q = 0
h:
	m.G0 = b + 96
	return q
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 42366
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 29282
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, B+107209, b+32)
	a = m.M
	goto f
F:
	p = k + 2
	goto b
G:
	p = k + 3
	goto b
H:
	p = l2 + P
	goto b
i:
	bi = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[46])))
	if bj == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
I:
	S = 7211
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[47])))
	ak = Fn6751(m, c, bl)
	a = m.M
	if ak < 0 {
		f = c
		g = S
		goto a
	}
	if ak != 0 {
		goto J
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[48])))
	al = Fn6751(m, c, bn)
	a = m.M
	if al < 0 {
		f = c
		g = S
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if al != 0 {
		goto c
	}
	t = 0
	bo = m.G12
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	Fn6291(m, bp, t, t, t)
	a = m.M
	f = t
	g = S
a:
	Fn6160(m, f)
	a = m.M
	aR = m.G1
	Fn6255(m, aR+42340, g, aR+2714)
	a = m.M
	n = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		q = n
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		q = n
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		q = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = n
	goto h
v:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		R = l2
		goto K
	}
	O = b + 80 + l2<<2
	P = 0
L:
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if bd == 0 {
		goto H
	}
	Q = P + 1
	if ah^Q != 3 {
		O = O + 4
		P = Q
		goto L
	}
	R = l2 + Q
K:
	if uint32(l2) < 3 {
		goto i
	}
	j = b + 80 + R<<2
	k = R
M:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if be == 0 {
		p = k
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bf != 0 {
		goto N
	}
	p = k + 1
	goto b
C:
	N = 0
	bb = m.G1
	bc = Fn6687(m, l3, Z, b+64, N, b+80, l2, r, bb+42366, N)
	a = m.M
	if bc < N {
		goto f
	}
	goto v
q:
	if l2 != 3 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto i
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = 0
	a6 = m.G1
	a7 = Fn6687(m, l3, Z, b+64, I, b+80, l2, r, a6+42366, I)
	a = m.M
	if a7 < I {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto v
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto r
D:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto s
N:
	bg = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bg == 0 {
		goto F
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bh == 0 {
		goto G
	}
	ai = k + 4
	if ai != 3 {
		j = j + 16
		k = ai
		goto M
	}
	goto i
c:
	bq = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[47])))
	br = m.G5
	if o != br {
		goto U
	}
	bs = m.G5
	if c != bs {
		goto j
	}
p:
	bC = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[42])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aw == 0 {
		goto V
	}
	bE = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, l, av)
	a = m.M
	d = bE
W:
	V = 7213
	if d != 0 {
		goto X
	}
	f = 0
	g = V
	goto a
J:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
d:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		n = aO
		goto u
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	n = aQ
	goto u
w:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto d
Y:
	bM = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[43])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aF == 0 {
		goto Z
	}
	bO = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l, aE)
	a = m.M
	e = bO
aa:
	W = 7215
	if e != 0 {
		goto ab
	}
	f = 0
	g = W
	goto a
x:
	if au == 0 {
		goto Y
	}
	goto p
j:
	aq = 7212
	i = m.Env.PyObject_RichCompare(m, c, o, int32(2))
	a = m.M
	if i != 0 {
		goto ac
	}
	f = 0
	g = aq
	goto a
U:
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G25
	if T == bt {
		goto j
	}
	bu = m.G27
	if T != bu {
		goto ad
	}
	if c == o {
		goto p
	}
	goto j
ad:
	bv = m.G33
	if T != bv {
		goto j
	}
	if c == o {
		goto p
	}
	bw = m.Env.PyUnicode_Equal(m, c, o)
	a = m.M
	au = base.B2i32(bw != 0)
	goto x
ac:
	bx = m.G26
	if i == bx {
		goto y
	}
	by = m.G14
	if i == by {
		goto y
	}
	bz = m.G5
	if i != bz {
		goto ae
	}
y:
	bA = m.G26
	U = base.B2i32(i == bA)
af:
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto z
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	at = 0
	if U < at {
		f = at
		g = aq
		goto a
	}
	au = U
	goto x
ae:
	bB = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	U = bB
	goto af
V:
	bF = m.Env.PyObject_GetAttr(m, l, av)
	a = m.M
	d = bF
	goto W
X:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G11
	if bG != bH {
		goto ag
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax <= u {
		goto A
	}
	if u <= ax>>1 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u + 1
	bI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bI+u<<2))) = h
k:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD == 0 {
		aN = d
		goto w
	}
	goto d
ag:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	az = 0
	v = m.Env.PyObject_VectorcallMethod(m, bL, b+64, int32(-2147483646), az)
	a = m.M
	if v == az {
		f = d
		g = V
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto k
A:
	bJ = m.Env.PyList_Append(m, d, h)
	a = m.M
	if bJ < 0 {
		f = d
		g = V
		goto a
	}
	goto k
Z:
	bP = m.Env.PyObject_GetAttr(m, l, aE)
	a = m.M
	e = bP
	goto aa
ab:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G11
	if bQ != bR {
		goto ai
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aG <= w {
		goto B
	}
	if w <= aG>>1 {
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w + 1
	bS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bS+w<<2))) = h
e:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto d
	}
	aN = e
	goto w
ai:
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aI = 0
	x = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483646), aI)
	a = m.M
	if x == aI {
		f = e
		g = W
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
B:
	bT = m.Env.PyList_Append(m, e, h)
	a = m.M
	if bT < 0 {
		f = e
		g = W
		goto a
	}
	goto e
	goto e
}
func Fn7811(m *base.Module) int32 {
	a := m.M
	var ab, b, y, d, r, ac, ad, ae, af, ag, z, g, ah, ai, aj, ak int32
	var al, am, an, ao, ap, A, s, aq, ar, as, at, au, B, c, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, C, D, E int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, t, ba, bb, bc, bd int32
	var be, G, u, bf, bg, bh, bi, bj, H, h, bk, bl, bm, bn, bo, bp int32
	var bq, br, I, i, bs, bt, bu, bv, bw, bx, by, bz, J, l, bA, bB int32
	var bC, bD, bE, bF, K, n, bG, bH, bI, bJ, bK, bL, L, e, bM, bN int32
	var bO, bP, bQ, N, bR, bS, bT, bU, O, f, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, P, o, b5, b6, b7, b8, b9, ca, Q, j, cb, cc int32
	var cd, R, ce, cf, cg, ch, S, p, ci, cj, ck, cl, cm, cn, T, k int32
	var co, cp, cq, cr, cs, ct, cu, U, q, cv, cw, cx, cy, cz, cA, V int32
	var W, X, w, Y, x, Z, aa, v int32
	ab = m.G0
	b = ab - 256
	m.G0 = b
	y = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		v = y
		goto b
	}
	r = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54])))
	z = Fn7831(m, b+76, b+80, ae, af, ag, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55]))) = z
	if z == 0 {
		goto a
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	A = Fn7831(m, b+72, b+80, an, ao, ap, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = A
	if A == 0 {
		goto a
	}
	s = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	au = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	B = Fn7831(m, b+68, b+80, as, at, au, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67]))) = B
	if B == 0 {
		goto a
	}
	c = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = E
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	F = Fn7831(m, b+64, b+80, a8, a7, a6, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = F
	if F == 0 {
		goto a
	}
	t = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	be = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	G = Fn7831(m, b+60, b+80, bc, bd, be, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[108]))) = G
	if G == 0 {
		goto a
	}
	u = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[96])))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	H = Fn7831(m, b+56, b+80, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[117])))
	I = Fn7831(m, b+52, b+80, bp, bq, br, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	by = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	J = Fn7831(m, b+48, b+80, bx, by, bz, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124]))) = J
	if J == 0 {
		goto a
	}
	l = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	K = Fn7831(m, b+44, b+80, bD, bE, bF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128]))) = K
	if K == 0 {
		goto a
	}
	n = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	L = Fn7831(m, b+40, b+80, bJ, bK, bL, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134]))) = L
	if L == 0 {
		goto a
	}
	e = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	O = Fn7831(m, b+36, b+80, bS, bT, bU, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))) = O
	if O == 0 {
		goto a
	}
	f = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	P = Fn7831(m, b+32, b+80, b2, b3, b4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146]))) = P
	if P == 0 {
		goto a
	}
	o = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	Q = Fn7831(m, b+28, b+80, b8, b9, ca, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	ce = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	cg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	ch = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	S = Fn7831(m, b+24, b+80, cf, cg, ch, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154]))) = S
	if S == 0 {
		goto a
	}
	p = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	T = Fn7831(m, b+20, b+80, cl, cm, cn, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[158]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	U = Fn7831(m, b+16, b+80, cs, ct, cu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163]))) = U
	if U == 0 {
		goto a
	}
	q = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[165])))
	cA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[166])))
	V = Fn7831(m, b+12, b+80, cy, cz, cA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[167]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		v = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	w = 0
	if X == w {
		aa = w
		goto c
	}
	v = w
b:
	m.G0 = b + 256
	return v
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		v = y
		goto b
	}
	x = -1
	Z = Y + x
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		v = x
		goto b
	}
	aa = x
	goto c
}
func Fn8411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, a3, b, k, a4, a5, N, a6, a7, a8, z, a9, t, O, ba, bb int32
	var bc, bd, P, be, Q, bf, bg, e, R, S, T, bh, bi, i, U, A int32
	var V, W, X, bj, bk, bl, bm, Y, Z, aa, ab, ac, ad, u, ae, bn int32
	var bo, bp, bq, af, br, ag, bs, bt, f, B, ah, ai, bu, bv, n, aj int32
	var C, ak, al, am, an, ao, ap, D, aq, ar, v, w, as, at, au, bw int32
	var bx, by, av, x, aw, bz, bA, bB, bC, ax, bD, ay, bE, bF, g, E int32
	var az, aA, bG, bH, o, aB, F, aC, aD, aE, aF, aG, aH, bI, y, aI int32
	var aJ, l, aK, bJ, bK, aL, bL, bM, bN, d, aM, bO, p, bP, bQ, G int32
	var bR, bS, bT, j, bU, bV, bW, bX, bY, H, aN, aO, bZ, q, aP, aQ int32
	var I, aR, b0, b1, aS, b2, b3, b4, h, b5, b6, b7, b8, aT, J, r int32
	var s, aU, aV, c, b9, aW, aX, aY, aZ, ca, K, a0, cb, a1, cc, a2 int32
	_, _, _ = bc, bp, bB
	L = 0
	a3 = m.G0
	b = a3 - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		a2 = L
	}
F:
	m.G0 = b + 48
	return a2
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = cc
	goto F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8177(m, l0)
	a = m.M
	goto e
f:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		a1 = K
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a0 + 1
	cb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a1 = cb
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	goto b
o:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if aX != 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = 1
	goto f
a:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b9 == 0 {
		goto b
	}
	aW = m.G1
	Fn8396(m)
	a = m.M
	Fn8166(m, aW+60929, c, aW+1010)
	a = m.M
	goto b
g:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		c = s
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = m.G9
	bK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[170])))
	if aK == bJ {
		goto H
	}
	bL = m.G10
	if aK != bL {
		goto I
	}
H:
	bM = Fn8403(m, l, aL)
	a = m.M
	d = bM
J:
	aM = 160
	if d == 0 {
		c = aM
		goto a
	}
	bO = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[171])))
	bP = m.G5
	if p != bP {
		goto K
	}
	bQ = m.G5
	if d != bQ {
		goto c
	}
	q = 1
d:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if q == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	b0 = m.G9
	b1 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[172])))
	if aR == b0 {
		goto L
	}
	b2 = m.G10
	if aR != b2 {
		goto M
	}
L:
	b3 = Fn8403(m, I, aS)
	a = m.M
	h = b3
N:
	if h == 0 {
		c = aM
		goto a
	}
	b5 = m.G26
	if h == b5 {
		goto r
	}
	b6 = m.G14
	if h == b6 {
		goto r
	}
	b7 = m.G5
	if h != b7 {
		goto O
	}
r:
	b8 = m.G26
	aX = base.B2i32(h == b8)
	goto o
s:
	x = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if x != 0 {
		goto P
	}
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 45072
	bz = m.G17
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, aw+68169, b)
	a = m.M
	c = 159
	goto a
Q:
	au = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[170])))
	bx = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[173])))
	by = m.Env.PyDict_SetItem(m, v, bw, bx)
	a = m.M
	if 0 <= by {
		goto R
	}
	r = v
	s = 158
	goto g
S:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
t:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto Q
	}
	c = 158
	goto a
u:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto v
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aa == 0 {
		av = ad
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if u != 0 {
		goto T
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 45072
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ae+68169, b+32)
	a = m.M
	c = 157
	goto a
E:
	if l2 != 0 {
		goto U
	}
	c = 159
	goto a
D:
	if l2 != 0 {
		goto t
	}
	c = 157
	goto a
C:
	a5 = m.G5
	if l2 == a5 {
		goto V
	}
	N = 154
	if l2 == 0 {
		c = N
		goto a
	}
	a6 = m.G1
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+68759)
	a = m.M
	c = N
	goto a
V:
	z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if a9 == 0 {
		av = z
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if t == 0 {
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 45072
		ba = m.G17
		bb = *(*int32)(unsafe.Add(a, uint32(ba)))
		bc = m.Env.PyErr_Format(m, bb, O+68169, b+16)
		a = m.M
		c = 156
		goto a
	}
	bd = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[168])))
	be = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if Q == 0 {
		goto W
	}
	bf = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, t, P)
	a = m.M
	e = bf
X:
	R = 156
	if e == 0 {
		c = R
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
Y:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	i = m.Env.PyObject_VectorcallMethod(m, bi, b+36, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto j
	}
	A = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		W = A
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto j
	}
	W = V
Z:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if i == 0 {
		c = R
		goto a
	}
	bj = m.G26
	if i == bj {
		goto w
	}
	bk = m.G14
	if i == bk {
		goto w
	}
	bl = m.G5
	if i != bl {
		goto aa
	}
w:
	bm = m.G26
	aa = base.B2i32(i == bm)
	goto u
W:
	bg = m.Env.PyObject_GetAttr(m, t, P)
	a = m.M
	e = bg
	goto X
aa:
	Y = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= Y {
		aa = Y
		goto u
	}
	r = i
	s = 156
	goto g
U:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Z {
		l = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
	l = l2
	goto h
T:
	bq = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[175])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if ag == 0 {
		goto ab
	}
	bs = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, u, af)
	a = m.M
	f = bs
ac:
	B = 157
	if f == 0 {
		c = B
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
ad:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ai
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	n = m.Env.PyObject_VectorcallMethod(m, bv, b+36, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto k
	}
	C = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		al = C
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto k
	}
	al = ak
ae:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if n == 0 {
		c = B
		goto a
	}
	an = Fn8395(m, l0, n, b+44)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if an == 1 {
		goto S
	}
	if an != 0 {
		c = B
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aq {
		goto y
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ar
	if ar != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto t
ab:
	bt = m.Env.PyObject_GetAttr(m, u, af)
	a = m.M
	f = bt
	goto ac
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	goto b
P:
	bC = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[168])))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ay == 0 {
		goto af
	}
	bE = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, x, ax)
	a = m.M
	g = bE
ag:
	E = 159
	if g == 0 {
		c = E
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
ah:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	o = m.Env.PyObject_VectorcallMethod(m, bH, b+36, int32(-2147483647), aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto l
	}
	F = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		aD = F
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC
ai:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if o == 0 {
		c = E
		goto a
	}
	aF = Fn8395(m, l0, o, b+44)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
z:
	if aF == 1 {
		goto aj
	}
	if aF != 0 {
		c = E
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	l = bI
	goto h
af:
	bF = m.Env.PyObject_GetAttr(m, x, ax)
	a = m.M
	g = bF
	goto ag
aj:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
I:
	bN = m.Env.PyObject_GetItem(m, l, aL)
	a = m.M
	d = bN
	goto J
n:
	r = J
	s = 160
	goto g
ak:
	bZ = m.Env.PyUnicode_Equal(m, d, p)
	a = m.M
	q = base.B2i32(bZ != 0)
	goto d
c:
	j = m.Env.PyObject_RichCompare(m, d, p, int32(2))
	a = m.M
	if j == 0 {
		J = d
		goto n
	}
	bU = m.G26
	if j == bU {
		goto A
	}
	bV = m.G14
	if j == bV {
		goto A
	}
	bW = m.G5
	if j != bW {
		goto al
	}
A:
	bX = m.G26
	H = base.B2i32(j == bX)
am:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if 0 <= H {
		q = H
		goto d
	}
	J = d
	goto n
K:
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G25
	if G == bR {
		goto c
	}
	bS = m.G27
	if G != bS {
		goto an
	}
	if d != p {
		goto c
	}
	q = 1
	goto d
an:
	bT = m.G33
	if G != bT {
		goto c
	}
	if d != p {
		goto ak
	}
	q = 1
	goto d
al:
	bY = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	H = bY
	goto am
M:
	b4 = m.Env.PyObject_GetItem(m, I, aS)
	a = m.M
	h = b4
	goto N
O:
	aT = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aT {
		aX = aT
		goto o
	}
	J = h
	goto n
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, V, bi, z, W, J, X, K, Y, bj, bk, L, Z, N, aa int32
	var A, bl, bm, bn, bo, bp, ab, O, P, ac, bq, ad, ae, Q, j, k int32
	var br, bs, bt, bu, af, bv, ag, l, n, bw, ah, bx, by, d, bz, ai int32
	var bA, aj, bB, bC, f, ak, bD, R, bE, u, al, am, bF, bG, bH, an int32
	var c, bI, ao, bJ, ap, bK, bL, g, aq, ar, e, as, at, bM, au, bN int32
	var av, bO, bP, h, aw, o, ax, ay, p, az, aA, aB, aC, S, v, bQ int32
	var bR, T, U, aD, aE, aF, aG, w, q, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, B, C, r, s, t, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, D, a4, a5, a6, a7, i, E, a8, a9, F, ba int32
	var bb, x, G, bS, bT, bU, H, bc, bd, I, be, bf, bg, y int32
	var bV int64
	_, _ = bn, bU
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bV = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto o
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto p
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 75330
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 29282
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, A+107209, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bg = m.G1
	Fn8638(m, bg+75311, 878, bg+1614)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 75330
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29282
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, G+107209, b+32)
	a = m.M
	goto c
G:
	x = j + 2
	goto b
H:
	x = j + 3
	goto b
f:
	bv = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[179])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ah == 0 {
		goto I
	}
	bx = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, n, ag)
	a = m.M
	d = bx
J:
	if d == 0 {
		goto g
	}
	bz = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[179])))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aj == 0 {
		goto K
	}
	bB = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	f = bB
L:
	if f == 0 {
		goto M
	}
	ak = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[180])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[181])))
	bE = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bD, R, bE)
	a = m.M
	if u == 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		c = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	c = u
q:
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[182])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ap == 0 {
		goto O
	}
	bK = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, n, ao)
	a = m.M
	g = bK
P:
	if g != 0 {
		goto Q
	}
	aq = 0
	B = aq
	C = aq
i:
	r = B
	s = 0
	t = C
r:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if r == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if s == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a:
	a3 = m.G1
	Fn8638(m, a3+75311, 881, a3+1614)
	a = m.M
	D = 0
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		i = D
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		i = D
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = D
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		y = i
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		y = i
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	y = i
	goto e
u:
	ab = (2 - l2) & 3
	if ab == 0 {
		Q = l2
		goto S
	}
	O = l2
	P = b + 56 + l2<<2
	ac = ab
T:
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if bq == 0 {
		x = O
		goto b
	}
	ad = O + 1
	ae = ac + -1
	if ae != 0 {
		O = ad
		P = P + 4
		ac = ae
		goto T
	}
	Q = ad
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = Q
	k = b + 56 + Q<<2
U:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if br == 0 {
		x = j
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bs != 0 {
		goto V
	}
	x = j + 1
	goto b
D:
	bo = m.G1
	bp = Fn8739(m, l3, W, b+64, b+56, l2, z, bo+75330)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto u
o:
	if l2 != 2 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto f
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bj = m.G1
	bk = Fn8739(m, l3, W, b+64, b+56, l2, z, bj+75330)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto p
V:
	bt = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bt == 0 {
		goto G
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bu == 0 {
		goto H
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto U
	}
	goto f
I:
	by = m.Env.PyObject_GetAttr(m, n, ag)
	a = m.M
	d = by
	goto J
g:
	aU = m.G1
	Fn8638(m, aU+75311, 880, aU+1614)
	a = m.M
	i = 0
	goto l
K:
	bC = m.Env.PyObject_GetAttr(m, l, ai)
	a = m.M
	f = bC
	goto L
M:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
N:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto aa
	}
	bF = m.G20
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, am, bG)
	a = m.M
	if bH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	an = Fn8634(m, R)
	a = m.M
	if an == 0 {
		goto a
	}
	c = an
	goto q
O:
	bL = m.Env.PyObject_GetAttr(m, n, ao)
	a = m.M
	g = bL
	goto P
Q:
	ar = 0
	e = Fn8755(m, g, f, ar)
	a = m.M
	if e == 0 {
		r = g
		s = ar
		t = 0
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	bM = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[182])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if av == 0 {
		goto ab
	}
	bO = m.T0[av].(func(*base.Module, int32, int32) int32)(m, l, au)
	a = m.M
	h = bO
ac:
	if h != 0 {
		goto ad
	}
	B = 0
	C = e
	goto i
ab:
	bP = m.Env.PyObject_GetAttr(m, l, au)
	a = m.M
	h = bP
	goto ac
ad:
	aw = 0
	o = Fn8755(m, h, d, aw)
	a = m.M
	if o == aw {
		B = h
		C = e
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	p = m.Env.PyNumber_Remainder(m, e, o)
	a = m.M
	if p == 0 {
		r = 0
		s = o
		t = e
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	S = 0
	v = Fn8755(m, d, f, S)
	a = m.M
	if v == S {
		B = p
		C = S
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G32
	if bQ == bR {
		goto ae
	}
	w = c
	q = 0
	aH = b + 68
	aI = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aJ = Fn8624(m, w, aH, aI)
	a = m.M
	if q == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if aJ != 0 {
		D = aJ
		goto R
	}
	goto a
ae:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto C
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	w = T
	q = U
	aH = b + 64
	aI = 3
	goto af
}
func Fn9220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bk, b, ae, u, af, L, ag, N, ah, O, ai, P, bl, bm, Q int32
	var aj, R, ak, S, al, v, bn, bo, bp, T, bq, br, am, an, U, V int32
	var bs, W, X, j, k, bt, bu, bv, bw, ao, bx, ap, w, d, by, aq int32
	var bz, bA, l, ar, as, bB, bC, x, at, au, bD, bE, av, aw, bF, bG int32
	var f, ax, ay, y, az, bH, aA, bI, aB, bJ, bK, g, bL, aC, z, bM int32
	var bN, bO, aD, e, aE, aF, bP, aG, A, bQ, bR, bS, aH, h, Y, bT int32
	var bU, bV, aI, bW, bX, aJ, aK, aL, aM, aN, n, o, B, C, aO, aP int32
	var p, q, aQ, aR, aS, aT, aU, aV, bY, bZ, r, aW, aX, aY, Z, aZ int32
	var a0, a1, b0, a2, b1, b2, a3, a4, aa, ab, c, a5, ac, a6, D, E int32
	var a7, a8, i, F, a9, ba, G, bb, bc, s, H, b3, b4, b5, I, bd int32
	var be, J, bf, bg, K, bh, bi, bj, t int32
	var b6, b7 int64
	_, _ = bp, b5
	ad = 0
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ad {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 96127
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, v+107209, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bj = m.G1
	Fn8914(m, bj+96101, 1144, bj+1770)
	a = m.M
	t = 0
e:
	m.G0 = b + 112
	return t
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 96127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29282
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+107209, b+32)
	a = m.M
	goto c
D:
	s = k + 2
	goto b
E:
	s = k + 3
	goto b
F:
	s = l2 + V
	goto b
f:
	bx = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[185])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aq == 0 {
		goto G
	}
	bz = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	l = bz
H:
	if l != 0 {
		goto I
	}
	c = 1145
a:
	a5 = m.G1
	Fn8914(m, a5+96101, c, a5+1770)
	a = m.M
	ac = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a6 == ac {
		i = ac
		goto i
	}
	D = a6
	E = ac
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		i = E
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		i = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = E
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		t = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		t = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = i
	goto e
o:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto K
	}
	U = b + 56 + l2<<2
	V = 0
L:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs == 0 {
		goto F
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto L
	}
	X = l2 + W
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 56 + X<<2
	k = X
M:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if bt == 0 {
		s = k
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bu != 0 {
		goto N
	}
	s = k + 1
	goto b
A:
	T = 0
	bq = m.G1
	br = Fn9075(m, l3, af, b+80, T, b+56, l2, u, bq+96127, T)
	a = m.M
	if br < T {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto f
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bl = m.G1
	bm = Fn9075(m, l3, af, b+80, P, b+56, l2, u, bl+96127, P)
	a = m.M
	if bm < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto n
N:
	bv = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bv == 0 {
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bw == 0 {
		goto E
	}
	ao = k + 4
	if ao != 3 {
		j = j + 16
		k = ao
		goto M
	}
	goto f
G:
	bA = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	l = bA
	goto H
I:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bB = m.G5
	bC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[185])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != bB {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+76))
	if au == 0 {
		goto V
	}
	bD = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, d, x, w)
	a = m.M
	av = bD
W:
	if 0 <= av {
		goto q
	}
	c = 1146
	goto a
k:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	c = ab
	goto a
X:
	if 1073741823 < y {
		c = ax
		goto a
	}
	a3 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	a4 = 1147
	if a3 != 0 {
		c = a4
		goto a
	}
	aa = f
	ab = a4
	goto k
q:
	b0 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < a2 {
		goto Y
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = a2 + 1
Y:
	b2 = m.G5
	D = d
	E = b2
	goto J
U:
	aw = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if aw == 0 {
		goto Z
	}
	bF = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	f = bF
aa:
	ax = 1147
	if f == 0 {
		c = ax
		goto a
	}
	ay = Fn9188(m, w, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay < 0 {
		goto X
	}
	if 1073741823 < y {
		goto r
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if ay == 0 {
		goto q
	}
	bH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[185])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aB == 0 {
		goto ab
	}
	bJ = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	g = bJ
ac:
	if g != 0 {
		goto ad
	}
	c = 1150
	goto a
V:
	bE = m.Env.PyObject_SetAttr(m, d, x, w)
	a = m.M
	av = bE
	goto W
Z:
	bG = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	f = bG
	goto aa
ab:
	bK = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	g = bK
	goto ac
ad:
	bL = m.G1
	aC = 1150
	z = m.Env.PyObject_Repr(m, g)
	a = m.M
	if z != 0 {
		goto ae
	}
	o = g
	B = 0
	C = aC
s:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if B == 0 {
		c = C
		goto a
	}
	p = B
	q = C
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		c = q
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR == 0 {
		aa = p
		ab = q
		goto k
	}
	c = q
	goto a
af:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	r = Fn8902(m, bZ, b+76, -2147483647)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aY = 1148
	if r == 0 {
		c = aY
		goto a
	}
	Z = 0
	Fn8947(m, r, Z, Z, Z)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		c = aY
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	a1 = 1148
	if a0 == 0 {
		aa = r
		ab = a1
		goto k
	}
	c = a1
	goto a
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[186])))
	bN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bO = m.G33
	if bN == bO {
		e = z
		goto y
	}
	aD = Fn9137(m, z, bM)
	a = m.M
	if aD != 0 {
		e = aD
		goto y
	}
	o = g
	B = 0
	C = aC
	goto s
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	bP = m.G1
	aG = 1150
	A = m.Env.PyObject_Repr(m, w)
	a = m.M
	if A == 0 {
		p = e
		q = aG
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[186])))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bS = m.G33
	if bR == bS {
		h = A
		goto ag
	}
	aH = Fn9137(m, A, bQ)
	a = m.M
	if aH == 0 {
		p = e
		q = aG
		goto u
	}
	h = aH
ag:
	Y = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = 25
	aL = 31
	aM = 2
	aN = 7
	n = Fn9129(m, b+80, 5, bW+bX+70, aJ<<(uint(aK)%32)>>(uint(aL)%32)+int32(uint32(aJ)>>(uint(aM)%32))&aN|(aI<<(uint(aK)%32)>>(uint(aL)%32)+int32(uint32(aI)>>(uint(aM)%32))&aN))
	a = m.M
	if n != 0 {
		goto af
	}
	o = h
	B = e
	C = 1149
	goto s
}
func Fn9419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, k, bi, E, F, ac, G, ad, H, ae, I, af, J, ag, K int32
	var ah, bj, bk, ai, bl, aj, bm, ak, f, bn, L, bo, N, bp, O, bq int32
	var P, br, l, al, Q, R, am, S, an, T, ao, U, ap, V, aq, bs int32
	var ar, bt, as, g, bu, at, au, bv, bw, bx, d, av, n, W, X, Y int32
	var Z, aa, aw, by, ax, ay, o, bz, bA, az, aA, aB, aC, c, aD, aE int32
	var aF, aG, aH, aI, bB, p, bC, bD, aJ, bE, q, aK, aL, h, aM, aN int32
	var aO, aP, aQ, aR, e, r, aS, aT, s, aU, aV, t, aW, aX, u, aY int32
	var aZ, v, a0, a1, w, a2, a3, i, x, bF, bG, bH, y, a4, a5, z int32
	var a6, a7, A, a8, a9, B, ba, bb, C, bc, bd, D, be, bf, bg, j int32
	var ab, bI, bJ, bK int64
	_, _, _, _ = bu, bx, bz, bH
	bh = m.G0
	b = bh - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	k = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	bI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 80846
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	bu = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto D
	}
	at = g + 7868
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 5 {
		goto F
	}
	au = 6
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, g+107209, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	bg = m.G1
	Fn9258(m, bg+80841, 90, bg+3054)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 80846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29282
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, x+107209, b+32)
	a = m.M
	goto f
a:
	av = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[194])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[195])))
	if aw < 1 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if by != 76 {
		goto y
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[195]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+991300+ay<<2)+1520))
	base.MemoryFill(m, o, int32(0), int32(76))
	bz = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aa
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
N:
	bB = m.G2
	p = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[198])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	q = Fn9421(m, bC, bB+5318, bD, c, aJ, aJ, bE)
	a = m.M
	if q == 0 {
		h = c
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		e = q
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL == 0 {
		aQ = c
		aR = q
		goto z
	}
	e = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		j = e
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		j = e
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = e
	goto d
r:
	switch l2 + -5 {
	case 0:
		Q = 0
		goto A
	case 1:
		goto O
	default:
		goto C
	}
s:
	bj = m.G1
	bk = Fn9409(m, l3, l1+l2<<2, b+64, b+96, l2, E, bj+80846)
	a = m.M
	if bk < 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai != 0 {
		f = ai
		goto P
	}
	bl = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aj {
		goto Q
	}
	bm = m.G14
	*(*int32)(unsafe.Add(a, uint32(bm))) = aj + 1
Q:
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	f = ak
P:
	if 4 < uint32(l2) {
		d = f
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn != 0 {
		goto R
	}
	i = l2
	goto b
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto s
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto u
w:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto v
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto w
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	goto x
R:
	L = l2 + 1
	if L == 5 {
		d = f
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bo == 0 {
		i = L
		goto b
	}
	N = l2 + 2
	if N == 5 {
		d = f
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bp == 0 {
		i = N
		goto b
	}
	O = l2 + 3
	if O == 5 {
		d = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bq == 0 {
		i = O
		goto b
	}
	P = l2 + 4
	if P == 5 {
		d = f
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if br == 0 {
		i = P
		goto b
	}
	d = f
	goto a
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if Q != 0 {
		d = Q
		goto a
	}
	bs = m.G14
	ar = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ar {
		goto ad
	}
	bt = m.G14
	*(*int32)(unsafe.Add(a, uint32(bt))) = ar + 1
ad:
	as = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	d = as
	goto a
O:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	Q = l
	goto A
D:
	at = g + 8549
	goto E
F:
	au = 5
	goto G
z:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	e = aR
	goto e
l:
	aM = m.G1
	Fn9258(m, aM+80841, 90, aM+3054)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		e = 0
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = 0
	if aO != 0 {
		e = aP
		goto e
	}
	aQ = h
	aR = aP
	goto z
y:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+152))
	az = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if az != 0 {
		c = az
		goto H
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		h = aA
		goto l
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	h = aC
	goto l
}
func Fn9745(m *base.Module) int32 {
	a := m.M
	var ag, b, D, c, v, ah, ai, aj, ak, al, E, w, am, an, ao, ap int32
	var aq, F, o, ar, as, at, au, av, aw, G, x, ax, ay, az, aA, aB int32
	var H, k, aC, aD, aE, aF, aG, aH, aI, I, p, aJ, A, aK, aL, aM int32
	var aN, J, f, aO, aP, aQ, aR, aS, aT, aU, aV, aW, K, g, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, L, h, a5, a6, a7, a8, a9, ba, bb, bc int32
	var N, i, bd, be, bf, bg, bh, bi, bj, bk, O, j, bl, bm, bn, bo int32
	var bp, bq, br, bs, P, d, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var Q, y, bD, bE, bF, bG, bH, R, l, bI, bJ, bK, bL, bM, bN, bO int32
	var S, q, bP, bQ, bR, bS, bT, bU, T, r, bV, bW, bX, bY, bZ, b0 int32
	var U, s, b1, b2, b3, b4, b5, b6, V, t, b7, b8, b9, ca, cb, cc int32
	var W, n, cd, ce, cf, cg, ch, ci, cj, X, u, ck, cl, Y, cm, cn int32
	var co, Z, e, cp, cq, cr, cs, ct, cu, cv, cw, cx, aa, ab, ac, B int32
	var ad, C, ae, af, z int32
	var cy int64
	ag = m.G0
	b = ag - 128
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = D
		goto b
	}
	v = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202])))
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	al = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	E = Fn9764(m, b+92, b+96, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[205]))) = E
	if E == 0 {
		goto a
	}
	w = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[202])))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203])))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	F = Fn9764(m, b+88, b+96, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[207]))) = F
	if F == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	at = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[202])))
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	G = Fn9764(m, b+84, b+96, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213]))) = G
	if G == 0 {
		goto a
	}
	x = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[211])))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	H = Fn9764(m, b+80, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216]))) = H
	if H == 0 {
		goto a
	}
	k = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	I = Fn9764(m, b+76, b+96, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223]))) = I
	if I == 0 {
		goto a
	}
	p = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	A = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	J = Fn9764(m, b+72, b+96, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[227]))) = J
	if J == 0 {
		goto a
	}
	f = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[235])))
	K = Fn9764(m, b+68, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236]))) = K
	if K == 0 {
		goto a
	}
	g = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	L = Fn9764(m, b+64, b+96, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244]))) = L
	if L == 0 {
		goto a
	}
	h = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	N = Fn9764(m, b+60, b+96, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	O = Fn9764(m, b+56, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	P = Fn9764(m, b+52, b+96, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	Q = Fn9764(m, b+48, b+96, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261]))) = Q
	if Q == 0 {
		goto a
	}
	y = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[218])))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[263])))
	R = Fn9764(m, b+44, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[264]))) = R
	if R == 0 {
		goto a
	}
	l = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	S = Fn9764(m, b+40, b+96, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269]))) = S
	if S == 0 {
		goto a
	}
	q = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[272])))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[273])))
	T = Fn9764(m, b+36, b+96, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[274]))) = T
	if T == 0 {
		goto a
	}
	r = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[202])))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[276])))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	U = Fn9764(m, b+32, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278]))) = U
	if U == 0 {
		goto a
	}
	s = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202])))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[280])))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281])))
	V = Fn9764(m, b+28, b+96, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[282]))) = V
	if V == 0 {
		goto a
	}
	t = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[202])))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	W = Fn9764(m, b+24, b+96, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286]))) = W
	if W == 0 {
		goto a
	}
	n = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[288])))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	X = Fn9764(m, b+20, b+96, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290]))) = X
	if X == 0 {
		goto a
	}
	u = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cl
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[202])))
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[292])))
	Z = Fn9764(m, b+16, b+96, cn, Y, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[293]))) = Z
	if Z == 0 {
		goto a
	}
	e = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cq
	cy = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	cr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	aa = Fn9764(m, b+12, b+96, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		z = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	B = 0
	if ac == B {
		af = B
		goto c
	}
	z = B
b:
	m.G0 = b + 128
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		z = D
		goto b
	}
	C = -1
	ae = ad + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		z = C
		goto b
	}
	af = C
	goto c
}
func Fn9867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, J, bn, K, L, aa, N, ab, O, ac, P, ad, bo, bp, ae int32
	var bq, af, br, ag, p, ah, bs, q, ai, r, bt, Q, bu, R, s, aj int32
	var ak, t, al, S, T, U, am, V, an, bv, ao, bw, ap, W, bx, u int32
	var aq, i, by, ar, as, bz, bA, bB, j, d, g, X, Y, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, at, Z, bL, au, bM, bN, e, av, bO, v int32
	var bP, bQ, bR, aw, f, ax, ay, bS, bT, k, w, az, bU, bV, l, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, bW, bX int32
	var aP, bY, bZ, n, aQ, aR, aS, aT, aU, b0, b1, x, aV, aW, aX, aY int32
	var aZ, a0, a1, y, z, c, a2, h, A, a3, a4, B, a5, a6, C, a7 int32
	var a8, D, a9, ba, bb, E, b2, b3, b4, F, bc, bd, G, be, bf, H int32
	var bg, bh, I, bi, bj, bk, o int32
	var bl, b5, b6 int64
	_, _, _ = by, bB, b4
	bm = m.G0
	b = bm - 112
	m.G0 = b
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	J = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	b5 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto f
	}
	if K == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 29282
	by = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ar = i + 7868
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if l2 < 2 {
		goto H
	}
	as = 4
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	bz = m.G16
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, i+107209, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bk = m.G1
	Fn9754(m, bk+87636, 87, bk+3039)
	a = m.M
	o = 0
d:
	m.G0 = b + 112
	return o
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bc {
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bd
	if bd != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 87686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 29282
	b2 = m.G16
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, E+107209, b+32)
	a = m.M
	goto f
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	bD = m.G38
	if Y == bD {
		goto s
	}
	if bC&134217728 != 0 {
		goto s
	}
	bE = m.G38
	bF = m.Env.PyType_IsSubtype(m, Y, bE)
	a = m.M
	if bF == 0 {
		goto J
	}
s:
	bG = m.G26
	if d == bG {
		goto t
	}
	bH = m.G14
	if d == bH {
		goto t
	}
	bI = m.G5
	if d != bI {
		goto K
	}
t:
	bJ = m.G26
	aN = base.B2i32(d == bJ)
L:
	if aN != 0 {
		goto M
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	aP = 106
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	n = Fn9759(m, bZ, b+68, -2147483647)
	a = m.M
	if n == aO {
		c = aP
		goto a
	}
	aQ = 0
	Fn9800(m, n, aQ, aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		c = aP
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	aT = 106
	if aS == 0 {
		y = n
		z = aT
		goto e
	}
	c = aT
a:
	a2 = m.G1
	Fn9754(m, a2+87636, c, a2+3039)
	a = m.M
	h = 0
u:
	A = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if A == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if B == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		o = h
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		o = h
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = h
	goto d
m:
	R = 0
	switch l2 + -2 {
	case 0:
		S = R
		T = R
		goto v
	case 1:
		ak = R
		goto w
	case 2:
		goto N
	default:
		goto E
	}
n:
	bo = m.G1
	bp = Fn9856(m, l3, l1+l2<<2, b+64, b+96, l2, K, bo+87686)
	a = m.M
	if bp < 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ae != 0 {
		p = ae
		goto O
	}
	bq = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < af {
		goto P
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = af + 1
P:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	p = ag
O:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ah != 0 {
		r = ah
		goto Q
	}
	bs = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[303])))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
Q:
	if 1 < uint32(l2) {
		j = p
		d = r
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bt == 0 {
		bb = l2
		goto r
	}
	Q = l2 + 1
	if Q == 2 {
		j = p
		d = r
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bu == 0 {
		bb = Q
		goto r
	}
	j = p
	d = r
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	goto n
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	goto o
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	goto p
D:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto q
v:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if S != 0 {
		W = S
		goto Y
	}
	bv = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ao {
		goto Z
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ao + 1
Z:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	W = ap
Y:
	if T != 0 {
		j = W
		d = T
		goto b
	}
	bx = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[303])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	j = W
	d = u
	goto b
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	S = t
	T = ak
	goto v
N:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	ak = s
	goto w
F:
	ar = i + 8549
	goto G
H:
	as = 2
	goto I
e:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
	goto a
ad:
	if w <= 1073741823 {
		goto ae
	}
	c = 102
	goto a
x:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		c = av
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	aK = 103
	if aJ == 0 {
		y = e
		z = aK
		goto e
	}
	c = aK
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aH {
		aN = aH
		goto L
	}
	c = 105
	goto a
J:
	bK = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[306])))
	Z = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if au == 0 {
		goto af
	}
	bM = m.T0[au].(func(*base.Module, int32, int32) int32)(m, Z, at)
	a = m.M
	e = bM
ag:
	av = 103
	if e == 0 {
		c = av
		goto a
	}
	bO = m.G1
	v = m.Env.PyObject_Repr(m, e)
	a = m.M
	if v == 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[307])))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bR = m.G33
	if bQ == bR {
		f = v
		goto ah
	}
	aw = Fn9868(m, v, bP)
	a = m.M
	if aw == 0 {
		goto x
	}
	f = aw
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[308])))
	k = m.Env.PyUnicode_Concat(m, bT, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto ad
	}
	if 1073741823 < w {
		goto z
	}
	az = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	l = Fn9759(m, bV, b+68, -2147483647)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aC = 102
	if l == 0 {
		c = aC
		goto a
	}
	aD = 0
	Fn9800(m, l, aD, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		c = aC
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	aG = 102
	if aF == 0 {
		y = l
		z = aG
		goto e
	}
	c = aG
	goto a
af:
	bN = m.Env.PyObject_GetAttr(m, Z, at)
	a = m.M
	e = bN
	goto ag
ae:
	aL = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	aM = 102
	if aL != 0 {
		c = aM
		goto a
	}
	y = f
	z = aM
	goto e
M:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	x = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483644), int32(0))
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if x == 0 {
		c = 108
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		h = aZ
		goto u
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	h = a1
	goto u
}
func Fn10328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a4, b, a5, A, B, L, C, a6, a7, i, s, a8, a9, ba, t int32
	var N, c, j, bb, bc, bd, u, be, bf, bg, O, P, Q, R, S, v int32
	var D, bh, bi, bj, T, U, bk, bl, e, V, W, X, Y, Z, bm, bn int32
	var w, aa, E, ab, ac, ad, ae, af, bo, ag, bp, ah, bq, br, f, bs int32
	var bt, bu, bv, ai, aj, ak, al, am, bw, x, bx, an, by, bz, F, bA int32
	var ao, bB, bC, G, n, bD, ap, bE, aq, bF, bG, d, ar, as, bH, at int32
	var bI, au, bJ, bK, g, bL, k, av, bM, bN, l, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, bO, aF, bP, aG, bQ, bR, aH, aI, aJ, aK, aL, aM int32
	var aN, H, aO, aP, aQ, aR, aS, aT, I, y, aU, aV, aW, aX, J, o int32
	var p, aY, aZ, a0, q, a1, h, z, a2, a3, r int32
	var bS int64
	_, _ = ba, bg
	K = 0
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	a5 = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == K {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 13977
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107829
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+107209, b)
	a = m.M
a:
	a0 = m.G1
	Fn10082(m, a0+13914, 1533, a0+1036)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		r = h
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		r = h
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		r = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto d
b:
	a1 = m.G1
	Fn10082(m, a1+13914, q, a1+1036)
	a = m.M
	h = 0
	goto c
C:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	R = b + 68
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[310])))
	D = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[311])))
	if D != bh {
		goto E
	}
	T = 24
F:
	U = *(*int32)(unsafe.Add(a, uint32(v+T)))
	if U == 0 {
		goto l
	}
	bk = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, R, -2147483646, 0)
	a = m.M
	e = bk
G:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	X = 1536
	if e == 0 {
		q = X
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
H:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	w = m.Env.PyObject_VectorcallMethod(m, bn, b+64, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto f
	}
	E = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ac = E
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab
I:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if w == 0 {
		q = X
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	bo = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[313])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ah == 0 {
		goto J
	}
	bq = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	f = bq
K:
	if f != 0 {
		goto L
	}
	q = 1538
	goto b
M:
	if i == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto C
	}
	bb = m.G1
	bc = m.G6
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.Env.PyErr_SetString(m, bd, bb+53309)
	a = m.M
	q = 1536
	goto b
j:
	if l2 != 1 {
		goto B
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	c = t
	goto g
k:
	C = 0
	a6 = m.G1
	a7 = Fn10183(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, a6+13977, C)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 < C {
		goto M
	}
	if l2 != 0 {
		c = i
		goto g
	}
	if i != 0 {
		c = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 13977
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107829
	a8 = m.G16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+107209, b+32)
	a = m.M
	goto a
A:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto k
l:
	bl = m.Env.PyObject_VectorcallDict(m, v, R, int32(-2147483646), int32(0))
	a = m.M
	e = bl
	goto G
E:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if bi&8 == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)+28))
	T = bj
	goto F
J:
	br = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	f = br
	goto K
L:
	bs = m.G26
	if f == bs {
		goto o
	}
	bt = m.G14
	if f == bt {
		goto o
	}
	bu = m.G5
	if f != bu {
		goto P
	}
o:
	bv = m.G26
	ak = base.B2i32(f == bv)
Q:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ak == 0 {
		goto R
	}
	bx = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[313])))
	if x == 0 {
		goto S
	}
	by = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	F = by
T:
	if F != 0 {
		n = F
		goto q
	}
	q = 1539
	goto b
e:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		h = p
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		h = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = p
	goto c
r:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto s
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	aX = m.G1
	Fn10082(m, aX+13914, aU, aX+1036)
	a = m.M
	J = 0
	if I == J {
		h = J
		goto c
	}
	o = I
	p = J
	goto e
P:
	ai = 0
	aj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ai <= aj {
		ak = aj
		goto Q
	}
	I = ai
	y = f
	aU = 1538
	goto r
q:
	bD = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[314])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aq == 0 {
		goto U
	}
	bF = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	d = bF
V:
	if d != 0 {
		goto W
	}
	ar = m.G1
	Fn10082(m, ar+13914, 1543, ar+1036)
	a = m.M
t:
	o = n
	p = 0
	goto e
R:
	bA = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[315])))
	if x == 0 {
		goto X
	}
	bB = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	G = bB
Y:
	if G != 0 {
		n = G
		goto q
	}
	q = 1541
	goto b
S:
	bz = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	F = bz
	goto T
X:
	bC = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	G = bC
	goto Y
U:
	bG = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	d = bG
	goto V
W:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
Z:
	bH = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[316])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if au == 0 {
		goto aa
	}
	bJ = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	g = bJ
ab:
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bL = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[317])))
	if k == 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = av + 1
ac:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[318])))
	l = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), k)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if l != 0 {
		goto ad
	}
	aE = m.G1
	Fn10082(m, aE+13914, 1543, aE+1036)
	a = m.M
	goto t
aa:
	bK = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	g = bK
	goto ab
u:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto h
	}
	H = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		aP = H
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
ae:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aT = m.G1
	Fn10082(m, aT+13914, 1543, aT+1036)
	a = m.M
	goto t
ad:
	bO = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[316])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if aG == 0 {
		goto af
	}
	bQ = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, l)
	a = m.M
	aH = bQ
ag:
	if 0 <= aH {
		goto ah
	}
	I = n
	y = l
	aU = 1543
	goto r
af:
	bR = m.Env.PyObject_SetAttr(m, c, aF, l)
	a = m.M
	aH = bR
	goto ag
ah:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		o = n
		p = aK
		goto e
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	o = n
	p = aM
	goto e
}
func Fn11014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, b, R, aX, u, S, z, T, A, U, B, aY, aZ, C, V, D int32
	var W, v, a0, a1, a2, E, a3, a4, X, F, G, Y, a5, Z, aa, H int32
	var i, j, a6, a7, a8, a9, ab, g, ac, f, ad, ba, bb, d, ae, af int32
	var ag, ah, bc, bd, c, ai, aj, o, be, ak, bf, bg, bh, I, bi, bj int32
	var bk, al, bl, bm, bn, am, bo, p, J, bp, an, K, ao, ap, aq, ar int32
	var q, as, L, N, O, bq, br, P, at, bs, Q, bt, bu, bv, au, bw int32
	var bx, by, bz, bA, av, bB, bC, bD, aw, bE, ax, bF, bG, bH, bI, bJ int32
	var ay, bK, bL, bM, bN, bO, bP, az, aA, bQ, r, aB, aC, bR, bS, k int32
	var aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ int32
	var s, w, bT, bU, bV, x, aR, aS, y, aT, aU, aV, t int32
	var bW int64
	var bX, bY, l, n float64
	_, _ = a2, bV
	aW = m.G0
	b = aW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	R = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	bW = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
	}
	if u == 0 {
		goto p
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 82848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	a0 = m.G16
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, v+107209, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aV = m.G1
	Fn10794(m, aV+82597, 298, aV+3421)
	a = m.M
	t = 0
h:
	m.G0 = b + 80
	return t
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 82848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29282
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, w+107209, b+32)
	a = m.M
	goto f
B:
	s = i + 2
	goto d
C:
	s = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ac + 1
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
E:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G25
	if o != be {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G25
	if ak != bf {
		goto G
	}
	bX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bg = m.G26
	if base.F64_lt(bY, bX) == 0 {
		goto b
	}
	e = bg
a:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		h = e
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		h = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
m:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		t = h
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		t = h
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		t = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = h
	goto h
v:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto H
	}
	F = l2
	G = b + 72 + l2<<2
	Y = X
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a5 == 0 {
		s = F
		goto d
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto I
	}
	H = Z
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = H
	j = b + 72 + H<<2
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a6 == 0 {
		s = i
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a7 != 0 {
		goto K
	}
	s = i + 1
	goto d
y:
	E = 0
	a3 = m.G1
	a4 = Fn10983(m, l3, S, b+56, E, b+72, l2, u, a3+82848, E)
	a = m.M
	if a4 < E {
		goto f
	}
	goto v
p:
	if l2 != 2 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aY = m.G1
	aZ = Fn10983(m, l3, S, b+56, B, b+72, l2, u, aY+82848, B)
	a = m.M
	if aZ < B {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto q
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a8 == 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a9 == 0 {
		goto C
	}
	ab = i + 4
	if ab != 2 {
		i = ab
		j = j + 16
		goto J
	}
	goto i
e:
	aM = m.G1
	Fn10794(m, aM+82597, 299, aM+3421)
	a = m.M
	h = 0
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
	e = k
	goto a
j:
	bS = m.G14
	k = bS
	goto n
x:
	bR = m.G26
	if aC < 0 {
		k = bR
		goto n
	}
	goto j
o:
	if r == 0 {
		goto j
	}
	if p&2 != 0 {
		goto P
	}
	aB = r
Q:
	aC = aB
	goto x
b:
	bQ = m.G14
	e = bQ
	goto a
c:
	az = 0
	aA = m.Env.PyObject_RichCompare(m, d, c, az)
	a = m.M
	if aA == az {
		goto l
	}
	e = aA
	goto a
F:
	bn = m.G27
	if o != bn {
		goto R
	}
	if d == c {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G27
	if am != bo {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != J {
		goto T
	}
	q = int32(uint32(p) >> 3)
U:
	if q == 0 {
		goto j
	}
	if q == 1 {
		goto V
	}
	as = q<<2 + 8
	L = q
	N = d + as
	O = c + as
W:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bq - br
	if uint32(L) < 2 {
		r = P
		goto o
	}
	at = -4
	if P == 0 {
		L = L + -1
		N = N + at
		O = O + at
		goto W
	}
	r = P
	goto o
G:
	bh = m.G27
	if ak != bh {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto X
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bj = m.G26
	if base.F64_lt(l, base.F64_convert_i32_s(bi*(1-I&3))) == 0 {
		goto b
	}
	e = bj
	goto a
X:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Y
	}
	bk = m.G26
	if base.F64_lt(l, float64(0)) == 0 {
		goto b
	}
	e = bk
	goto a
Y:
	al = I & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(al) {
		goto b
	}
	bl = m.G26
	if base.F64_lt(l, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bl
	goto a
Z:
	bm = m.G26
	if al == 0 {
		e = bm
		goto a
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
V:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bO - bP
	goto o
R:
	by = m.G33
	if o != by {
		goto aa
	}
	if d == c {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G33
	if bz != bA {
		goto c
	}
	av = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if av != -1 {
		goto ab
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB != 0 {
		goto l
	}
ab:
	bC = m.G14
	bD = m.G26
	if av < 0 {
		goto ac
	}
	aw = bC
ad:
	e = aw
	goto a
S:
	bs = m.G25
	if am != bs {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bu = m.G26
	if base.F64_gt(n, base.F64_convert_i32_s(bt*(1-Q&3))) != 0 {
		e = bu
		goto a
	}
	goto b
T:
	bp = m.G26
	an = 3
	K = p & an
	ao = J & an
	if uint32(ao) < uint32(K) {
		k = bp
		goto n
	}
	if uint32(K) < uint32(ao) {
		goto j
	}
	ap = 3
	aq = int32(uint32(p) >> (uint(ap) % 32))
	ar = (aq - int32(uint32(J)>>(uint(ap)%32))) * (1 - K)
	if ar != 0 {
		aC = ar
		goto x
	}
	q = aq
	goto U
ae:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto af
	}
	bv = m.G26
	if base.F64_gt(n, float64(0)) == 0 {
		goto b
	}
	e = bv
	goto a
af:
	au = Q & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	bw = m.G26
	if 1 < uint32(au) {
		e = bw
		goto a
	}
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if au == 0 {
		goto b
	}
	bx = m.G26
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bx
	goto a
aa:
	bE = m.G42
	if o != bE {
		goto ah
	}
	if d == c {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G42
	if ax != bF {
		goto ai
	}
	bG = Fn11015(m, d, c)
	a = m.M
	e = bG
	goto a
ac:
	aw = bD
	goto ad
ah:
	bJ = m.G38
	if o != bJ {
		goto c
	}
	if d == c {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G38
	if ay != bK {
		goto aj
	}
	bL = Fn11017(m, d, c)
	a = m.M
	e = bL
	goto a
ai:
	bH = m.G38
	if ax != bH {
		goto c
	}
	bI = Fn11016(m, d, c)
	a = m.M
	e = bI
	goto a
aj:
	bM = m.G42
	if ay != bM {
		goto c
	}
	bN = Fn11018(m, d, c)
	a = m.M
	e = bN
	goto a
P:
	aB = 0 - r
	goto Q
}
func Fn11397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bk, b, ab, ac, L, N, ad, O, ae, bl, bm, af, y, ag, z int32
	var bn, P, bo, Q, ah, R, ai, A, aj, B, bp, bq, br, l, ak, C int32
	var S, T, al, bs, am, an, n, bt, bu, ao, ap, aq, ar, as, c, at int32
	var au, av, aw, bv, U, bw, q, ax, ay, bx, by, bz, az, g, bA, aA int32
	var bB, aB, bC, bD, h, D, aC, bE, bF, V, W, aD, aE, aF, aG, o int32
	var r, aH, aI, bG, f, aJ, aK, aL, aM, s, t, bH, bI, bJ, bK, u int32
	var bL, bM, X, Y, aN, aO, aP, aQ, p, aR, v, aS, i, aT, aU, aV int32
	var aW, aX, aY, w, aZ, a0, Z, a1, d, e, a2, j, k, a3, a4, E int32
	var a5, a6, F, a7, a8, G, a9, ba, bb, H, bN, bO, bP, I, bc, bd int32
	var J, be, bf, K, bg, bh, bi, x int32
	var bQ, bR, bj int64
	_, _, _ = br, bt, bP
	aa = 0
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == aa {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 25499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 29282
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+107209, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bi = m.G1
	Fn11327(m, bi+25457, 72, bi+896)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 25499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29282
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, H+107209, b+32)
	a = m.M
	goto f
d:
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[324])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[325])))
	if al < 1 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bs != 20 {
		goto q
	}
	am = m.G1
	an = al + -1
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[325]))) = an
	n = *(*int32)(unsafe.Add(a, uint32(am+1027012+an<<2)+448))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bj
	*(*int64)(unsafe.Add(a, uint32(n))) = bj
	bt = m.Env.PyObject_Init(m, n, C)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = av + 1
F:
	aw = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[326])))
	U = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[327])))
	bw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bv, U, bw)
	a = m.M
	if q == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		g = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	g = q
r:
	bA = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[328])))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aB == 0 {
		goto H
	}
	bC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	h = bC
I:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	aC = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bF = m.G32
	if bE == bF {
		goto K
	}
	o = 0
	r = h
	aH = b + 68
	aI = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	f = Fn11324(m, r, aH, aI)
	a = m.M
	if o == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	s = 91
	if f == 0 {
		d = c
		e = s
		goto a
	}
	t = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[329])))
	bI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[330])))
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[326])))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[331])))
	u = Fn11322(m, t+891536, bH, c, bI, bJ, bK)
	a = m.M
	if u == 0 {
		goto M
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bM = m.G32
	if bL == bM {
		goto N
	}
	p = 0
	aR = b + 68
	v = f
	aS = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	i = Fn11324(m, v, aR, aS)
	a = m.M
	if p == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	if i == 0 {
		d = c
		e = s
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= w {
		j = i
		k = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	if w == 1073741823 {
		j = i
		k = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		j = i
		k = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = i
	k = c
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		x = j
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		x = j
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		x = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = j
	goto c
m:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	A = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	l = A
	goto d
n:
	bl = m.G1
	bm = Fn11382(m, l3, l1+l2<<2, b+64, b+80, l2, L, bl+25499)
	a = m.M
	if bm < 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af != 0 {
		z = af
		goto S
	}
	y = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	z = y
S:
	if 1 < uint32(l2) {
		l = z
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bn == 0 {
		bb = l2
		goto p
	}
	P = l2 + 1
	if P == 2 {
		l = z
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+80+P<<2)))
	if bo == 0 {
		bb = P
		goto p
	}
	l = z
	goto d
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	goto n
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto o
a:
	a2 = m.G1
	Fn11327(m, a2+25457, e, a2+896)
	a = m.M
	j = 0
	k = d
	goto e
q:
	bu = *(*int32)(unsafe.Add(a, uint32(C)+152))
	ao = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	if ao != 0 {
		c = ao
		goto C
	}
	ap = 72
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		d = aq
		e = ap
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	d = as
	e = ap
	goto a
G:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto x
	}
	bx = m.G20
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ay, by)
	a = m.M
	if bz != 0 {
		goto W
	}
	d = c
	e = 91
	goto a
x:
	az = Fn11336(m, U)
	a = m.M
	if az != 0 {
		g = az
		goto r
	}
	d = c
	e = 91
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
H:
	bD = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	h = bD
	goto I
J:
	Z = 91
	if 1073741823 < D {
		d = c
		e = Z
		goto a
	}
	a1 = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		d = c
		e = Z
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = Z
	goto a
K:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
X:
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aE + 1
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	o = W
	r = V
	aH = b + 64
	aI = 2
	goto L
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		d = c
		e = s
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		d = c
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = s
	goto a
N:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
Z:
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aO {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aO + 1
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	p = Y
	aR = b + 64
	v = X
	aS = 2
	goto O
}
func Fn11768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, P, aV, u, Q, z, R, A, S, aW, aX, B, T, C, U int32
	var v, aY, aZ, a0, a1, a2, V, D, E, W, a3, X, Y, F, i, j int32
	var a4, a5, a6, a7, Z, g, aa, f, ab, a8, a9, d, ac, ad, ae, af int32
	var ba, bb, c, ag, ah, o, bc, ai, bd, be, bf, G, bg, bh, bi, aj int32
	var bj, bk, bl, ak, bm, p, H, bn, al, I, am, an, ao, ap, q, aq int32
	var J, K, L, bo, bp, N, ar, bq, O, br, bs, bt, as, bu, bv, bw int32
	var bx, by, at, bz, bA, bB, au, bC, av, bD, bE, bF, bG, bH, aw, bI int32
	var bJ, bK, bL, bM, bN, ax, ay, bO, r, az, aA, bP, bQ, k, aB, e int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, aN, aO, s, w int32
	var bR, bS, bT, x, aP, aQ, y, aR, aS, aT, t int32
	var bU int64
	var bV, bW, l, n float64
	_, _ = a0, bT
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bU = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bU
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
	}
	if u == 0 {
		goto p
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 82848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+107209, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aT = m.G1
	Fn11729(m, aT+82720, 67, aT+934)
	a = m.M
	t = 0
h:
	m.G0 = b + 80
	return t
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 82848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29282
	bR = m.G16
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, w+107209, b+32)
	a = m.M
	goto f
B:
	s = i + 2
	goto d
C:
	s = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
E:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G25
	if o != bc {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G25
	if ai != bd {
		goto G
	}
	bV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	be = m.G26
	if base.F64_lt(bW, bV) == 0 {
		goto b
	}
	e = be
a:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		h = e
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		h = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
m:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		t = h
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		t = h
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		t = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = h
	goto h
v:
	V = (2 - l2) & 3
	if V == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	W = V
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 == 0 {
		s = D
		goto d
	}
	X = D + 1
	Y = W + -1
	if Y != 0 {
		D = X
		E = E + 4
		W = Y
		goto I
	}
	F = X
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = F
	j = b + 72 + F<<2
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 == 0 {
		s = i
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a5 != 0 {
		goto K
	}
	s = i + 1
	goto d
y:
	a1 = m.G1
	a2 = Fn11769(m, l3, Q, b+56, b+72, l2, u, a1+82848)
	a = m.M
	if a2 < 0 {
		goto f
	}
	goto v
p:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aW = m.G1
	aX = Fn11769(m, l3, Q, b+56, b+72, l2, u, aW+82848)
	a = m.M
	if aX < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto q
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a6 == 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a7 == 0 {
		goto C
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto J
	}
	goto i
e:
	aK = m.G1
	Fn11729(m, aK+82720, 68, aK+934)
	a = m.M
	h = 0
	goto m
l:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB + 1
	e = k
	goto a
j:
	bQ = m.G14
	k = bQ
	goto n
x:
	bP = m.G26
	if aA < 0 {
		k = bP
		goto n
	}
	goto j
o:
	if r == 0 {
		goto j
	}
	if p&2 != 0 {
		goto P
	}
	az = r
Q:
	aA = az
	goto x
b:
	bO = m.G14
	e = bO
	goto a
c:
	ax = 0
	ay = m.Env.PyObject_RichCompare(m, d, c, ax)
	a = m.M
	if ay == ax {
		goto l
	}
	e = ay
	goto a
F:
	bl = m.G27
	if o != bl {
		goto R
	}
	if d == c {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = m.G27
	if ak != bm {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != H {
		goto T
	}
	q = int32(uint32(p) >> 3)
U:
	if q == 0 {
		goto j
	}
	if q == 1 {
		goto V
	}
	aq = q<<2 + 8
	J = q
	K = d + aq
	L = c + aq
W:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bo - bp
	if uint32(J) < 2 {
		r = N
		goto o
	}
	ar = -4
	if N == 0 {
		J = J + -1
		K = K + ar
		L = L + ar
		goto W
	}
	r = N
	goto o
G:
	bf = m.G27
	if ai != bf {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(G) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = m.G26
	if base.F64_lt(l, base.F64_convert_i32_s(bg*(1-G&3))) == 0 {
		goto b
	}
	e = bh
	goto a
X:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Y
	}
	bi = m.G26
	if base.F64_lt(l, float64(0)) == 0 {
		goto b
	}
	e = bi
	goto a
Y:
	aj = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(aj) {
		goto b
	}
	bj = m.G26
	if base.F64_lt(l, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = bj
	goto a
Z:
	bk = m.G26
	if aj == 0 {
		e = bk
		goto a
	}
	if base.F64_gt(l, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto c
V:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bM - bN
	goto o
R:
	bw = m.G33
	if o != bw {
		goto aa
	}
	if d == c {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G33
	if bx != by {
		goto c
	}
	at = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if at != -1 {
		goto ab
	}
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz != 0 {
		goto l
	}
ab:
	bA = m.G14
	bB = m.G26
	if at < 0 {
		goto ac
	}
	au = bA
ad:
	e = au
	goto a
S:
	bq = m.G25
	if ak != bq {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(O) {
		goto ae
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = m.G26
	if base.F64_gt(n, base.F64_convert_i32_s(br*(1-O&3))) != 0 {
		e = bs
		goto a
	}
	goto b
T:
	bn = m.G26
	al = 3
	I = p & al
	am = H & al
	if uint32(am) < uint32(I) {
		k = bn
		goto n
	}
	if uint32(I) < uint32(am) {
		goto j
	}
	an = 3
	ao = int32(uint32(p) >> (uint(an) % 32))
	ap = (ao - int32(uint32(H)>>(uint(an)%32))) * (1 - I)
	if ap != 0 {
		aA = ap
		goto x
	}
	q = ao
	goto U
ae:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto af
	}
	bt = m.G26
	if base.F64_gt(n, float64(0)) == 0 {
		goto b
	}
	e = bt
	goto a
af:
	as = O & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	bu = m.G26
	if 1 < uint32(as) {
		e = bu
		goto a
	}
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if as == 0 {
		goto b
	}
	bv = m.G26
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bv
	goto a
aa:
	bC = m.G42
	if o != bC {
		goto ah
	}
	if d == c {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G42
	if av != bD {
		goto ai
	}
	bE = Fn11770(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	au = bB
	goto ad
ah:
	bH = m.G38
	if o != bH {
		goto c
	}
	if d == c {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = m.G38
	if aw != bI {
		goto aj
	}
	bJ = Fn11772(m, d, c)
	a = m.M
	e = bJ
	goto a
ai:
	bF = m.G38
	if av != bF {
		goto c
	}
	bG = Fn11771(m, d, c)
	a = m.M
	e = bG
	goto a
aj:
	bK = m.G42
	if aw != bK {
		goto c
	}
	bL = Fn11773(m, d, c)
	a = m.M
	e = bL
	goto a
P:
	az = 0 - r
	goto Q
}
func Fn11778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, P, aU, u, Q, z, R, A, S, aV, aW, B, T, C, U int32
	var v, aX, aY, aZ, a0, a1, V, D, E, W, a2, X, Y, F, i, j int32
	var a3, a4, a5, a6, Z, g, aa, f, ab, a7, a8, d, ac, ad, ae, af int32
	var a9, ba, c, ag, ah, o, bb, ai, bc, bd, be, G, bf, bg, bh, aj int32
	var bi, bj, bk, ak, bl, p, H, al, I, am, bm, an, ao, ap, q, aq int32
	var J, K, L, bn, bo, N, ar, bp, O, bq, br, bs, as, bt, bu, bv int32
	var bw, bx, at, by, bz, bA, au, bB, av, bC, bD, bE, bF, bG, aw, bH int32
	var bI, bJ, bK, bL, bM, bN, ax, r, ay, az, bO, bP, k, aA, e, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, s, w, bQ int32
	var bR, bS, x, aO, aP, y, aQ, aR, aS, t int32
	var bT int64
	var bU, bV, l, n float64
	_, _ = aZ, bS
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bT = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto f
	}
	if u == 0 {
		goto p
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto q
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 87797
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29282
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+107209, b)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto k
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aS = m.G1
	Fn11729(m, aS+87731, 70, aS+934)
	a = m.M
	t = 0
h:
	m.G0 = b + 80
	return t
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 87797
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 29282
	bQ = m.G16
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, w+107209, b+32)
	a = m.M
	goto f
B:
	s = i + 2
	goto d
C:
	s = i + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
D:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483647), ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
E:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483647), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G25
	if o != bb {
		goto F
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G25
	if ai != bc {
		goto G
	}
	bU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bV = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bd = m.G26
	if base.F64_gt(bV, bU) == 0 {
		goto b
	}
	e = bd
a:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		h = e
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		h = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
m:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		t = h
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		t = h
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		t = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = h
	goto h
v:
	V = (2 - l2) & 3
	if V == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 72 + l2<<2
	W = V
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a2 == 0 {
		s = D
		goto d
	}
	X = D + 1
	Y = W + -1
	if Y != 0 {
		D = X
		E = E + 4
		W = Y
		goto I
	}
	F = X
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	i = F
	j = b + 72 + F<<2
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		s = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto K
	}
	s = i + 1
	goto d
y:
	a0 = m.G1
	a1 = Fn11769(m, l3, Q, b+56, b+72, l2, u, a0+87797)
	a = m.M
	if a1 < 0 {
		goto f
	}
	goto v
p:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aV = m.G1
	aW = Fn11769(m, l3, Q, b+56, b+72, l2, u, aV+87797)
	a = m.M
	if aW < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto q
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto B
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto C
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto J
	}
	goto i
e:
	aJ = m.G1
	Fn11729(m, aJ+87731, 71, aJ+934)
	a = m.M
	h = 0
	goto m
l:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
	e = k
	goto a
j:
	bP = m.G14
	k = bP
	goto n
x:
	bO = m.G26
	if 0 < az {
		k = bO
		goto n
	}
	goto j
o:
	if r == 0 {
		goto j
	}
	if p&2 != 0 {
		goto P
	}
	ay = r
Q:
	az = ay
	goto x
c:
	ax = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if ax == 0 {
		goto l
	}
	e = ax
	goto a
b:
	bN = m.G14
	e = bN
	goto a
F:
	bk = m.G27
	if o != bk {
		goto R
	}
	if d == c {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = m.G27
	if ak != bl {
		goto S
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != H {
		goto T
	}
	q = int32(uint32(p) >> 3)
U:
	if q == 0 {
		goto j
	}
	if q == 1 {
		goto V
	}
	aq = q<<2 + 8
	J = q
	K = d + aq
	L = c + aq
W:
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bn - bo
	if uint32(J) < 2 {
		r = N
		goto o
	}
	ar = -4
	if N == 0 {
		J = J + -1
		K = K + ar
		L = L + ar
		goto W
	}
	r = N
	goto o
G:
	be = m.G27
	if ai != be {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(G) {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = m.G26
	if base.F64_gt(l, base.F64_convert_i32_s(bf*(1-G&3))) == 0 {
		goto b
	}
	e = bg
	goto a
X:
	if uint64(base.I64_reinterpret_f64(l)<<1) < 18437736874454810624 {
		goto Y
	}
	bh = m.G26
	if base.F64_gt(l, float64(0)) == 0 {
		goto b
	}
	e = bh
	goto a
Y:
	aj = G & 3
	if base.F64_ge(l, float64(0)) == 0 {
		goto Z
	}
	bi = m.G26
	if 1 < uint32(aj) {
		e = bi
		goto a
	}
	if base.F64_lt(l, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Z:
	if aj == 0 {
		goto b
	}
	bj = m.G26
	if base.F64_gt(l, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bj
	goto a
V:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = bL - bM
	goto o
R:
	bv = m.G33
	if o != bv {
		goto aa
	}
	if d == c {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G33
	if bw != bx {
		goto c
	}
	at = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if at != -1 {
		goto ab
	}
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by != 0 {
		goto l
	}
ab:
	bz = m.G14
	bA = m.G26
	if 0 < at {
		goto ac
	}
	au = bz
ad:
	e = au
	goto a
S:
	bp = m.G25
	if ak != bp {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(O) {
		goto ae
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	br = m.G26
	if base.F64_lt(n, base.F64_convert_i32_s(bq*(1-O&3))) == 0 {
		goto b
	}
	e = br
	goto a
T:
	al = 3
	I = p & al
	am = H & al
	if uint32(am) < uint32(I) {
		goto j
	}
	bm = m.G26
	if uint32(I) < uint32(am) {
		k = bm
		goto n
	}
	an = 3
	ao = int32(uint32(p) >> (uint(an) % 32))
	ap = (ao - int32(uint32(H)>>(uint(an)%32))) * (1 - I)
	if ap != 0 {
		az = ap
		goto x
	}
	q = ao
	goto U
ae:
	if uint64(base.I64_reinterpret_f64(n)<<1) < 18437736874454810624 {
		goto af
	}
	bs = m.G26
	if base.F64_lt(n, float64(0)) == 0 {
		goto b
	}
	e = bs
	goto a
af:
	as = O & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(as) {
		goto b
	}
	bt = m.G26
	if base.F64_lt(n, float64(1.073741824e+09)) != 0 {
		e = bt
		goto a
	}
	goto c
ag:
	bu = m.G26
	if as == 0 {
		e = bu
		goto a
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aa:
	bB = m.G42
	if o != bB {
		goto ah
	}
	if d == c {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G42
	if av != bC {
		goto ai
	}
	bD = Fn11779(m, d, c)
	a = m.M
	e = bD
	goto a
ac:
	au = bA
	goto ad
ah:
	bG = m.G38
	if o != bG {
		goto c
	}
	if d == c {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G38
	if aw != bH {
		goto aj
	}
	bI = Fn11781(m, d, c)
	a = m.M
	e = bI
	goto a
ai:
	bE = m.G38
	if av != bE {
		goto c
	}
	bF = Fn11780(m, d, c)
	a = m.M
	e = bF
	goto a
aj:
	bJ = m.G42
	if aw != bJ {
		goto c
	}
	bK = Fn11782(m, d, c)
	a = m.M
	e = bK
	goto a
P:
	ay = 0 - r
	goto Q
}
func Fn12138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, ag, bf, B, ah, L, ai, N, aj, bg, bh, O, ak, P, al int32
	var C, bi, bj, bk, bl, bm, am, Q, R, an, bn, ao, ap, S, t, u int32
	var bo, bp, bq, br, aq, v, w, T, x, bs, U, j, bt, ar, V, as int32
	var W, at, bu, D, k, l, bv, au, bw, av, bx, by, g, E, X, aw int32
	var bz, ax, bA, ay, bB, bC, n, c, az, aA, aB, aC, bD, bE, bF, bG int32
	var aD, aE, aF, o, aG, bH, aH, bI, aI, bJ, bK, h, Y, Z, aJ, bL int32
	var aK, bM, aL, bN, bO, p, e, aM, aN, aO, aP, y, aa, d, aQ, F int32
	var aR, aS, aT, aU, aV, aW, q, r, s, i, bP, bQ, bR, ab, ac, aX int32
	var ad, aY, aZ, ae, a0, a1, af, a2, a3, a4, f, G, a5, a6, H, a7 int32
	var a8, z, I, bS, bT, bU, J, a9, ba, K, bb, bc, bd, A int32
	var bV int64
	_, _ = bk, bU
	be = m.G0
	b = be - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bf
	bV = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
		goto m
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 92473
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 29282
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, C+107209, b)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	bd = m.G1
	Fn11851(m, bd+92057, 569, bd+1278)
	a = m.M
	A = 0
g:
	m.G0 = b + 96
	return A
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 92473
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 29282
	bS = m.G16
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, I+107209, b+32)
	a = m.M
	goto e
C:
	z = t + 2
	goto c
D:
	z = t + 3
	goto c
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(x)+92))
	U = bs
E:
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	if j == 0 {
		goto F
	}
	bt = m.G5
	if j != bt {
		goto G
	}
F:
	ar = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ar != 0 {
		U = ar
		goto E
	}
	V = 0
	D = V
	k = V
	l = V
H:
	bv = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[337])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if av == 0 {
		goto I
	}
	bx = m.T0[av].(func(*base.Module, int32, int32) int32)(m, w, au)
	a = m.M
	g = bx
J:
	E = 571
	X = 0
	if g != 0 {
		goto K
	}
	aw = 0
	q = aw
	r = aw
	s = X
	i = E
b:
	Fn11810(m, q)
	a = m.M
	Fn11810(m, r)
	a = m.M
	Fn11810(m, s)
	a = m.M
	bP = m.G4
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn12051(m, x, bQ)
	a = m.M
	if bR == 0 {
		goto L
	}
	ab = m.G1
	Fn11851(m, ab+92057, i, ab+1278)
	a = m.M
	Fn12050(m, x, b+64, b+92, b+88)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[338])))
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aX + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
q:
	Fn12045(m, x, k, D, l)
	a = m.M
	f = ac
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		A = f
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		A = f
		goto g
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		A = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	A = f
	goto g
r:
	am = (2 - l2) & 3
	if am == 0 {
		S = l2
		goto N
	}
	Q = l2
	R = b + 80 + l2<<2
	an = am
O:
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	if bn == 0 {
		z = Q
		goto c
	}
	ao = Q + 1
	ap = an + -1
	if ap != 0 {
		Q = ao
		R = R + 4
		an = ap
		goto O
	}
	S = ao
N:
	if uint32(l2+1) < 3 {
		goto h
	}
	t = S
	u = b + 80 + S<<2
P:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if bo == 0 {
		z = t
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bp != 0 {
		goto Q
	}
	z = t + 1
	goto c
z:
	bl = m.G1
	bm = Fn12037(m, l3, ah, b+64, b+80, l2, B, bl+92473)
	a = m.M
	if bm < 0 {
		goto e
	}
	goto r
m:
	if l2 != 2 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto h
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bg = m.G1
	bh = Fn12037(m, l3, ah, b+64, b+80, l2, B, bg+92473)
	a = m.M
	if bh < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
A:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto n
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if bq == 0 {
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if br == 0 {
		goto D
	}
	aq = t + 4
	if aq != 2 {
		t = aq
		u = u + 16
		goto P
	}
	goto h
G:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
V:
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
W:
	bu = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	D = j
	k = W
	l = bu
	goto H
I:
	by = m.Env.PyObject_GetAttr(m, w, au)
	a = m.M
	g = by
	goto J
K:
	bz = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[337])))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ay == 0 {
		goto X
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, v, ax)
	a = m.M
	n = bB
Y:
	if n != 0 {
		goto Z
	}
	q = g
	r = 0
	s = X
	i = E
	goto b
X:
	bC = m.Env.PyObject_GetAttr(m, v, ax)
	a = m.M
	n = bC
	goto Y
Z:
	c = Fn12139(m, g, n)
	a = m.M
	if c == 0 {
		q = g
		r = n
		s = X
		i = E
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bD = m.G26
	if c == bD {
		goto u
	}
	bE = m.G14
	if c == bE {
		goto u
	}
	bF = m.G5
	if c != bF {
		goto aa
	}
u:
	bG = m.G26
	aF = base.B2i32(c == bG)
ab:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF == 0 {
		goto ac
	}
	if 1073741823 < o {
		goto v
	}
	aG = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bH = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[339])))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aI == 0 {
		goto ad
	}
	bJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, w, aH)
	a = m.M
	h = bJ
ae:
	Y = 572
	Z = 0
	if h != 0 {
		goto af
	}
	aJ = 0
	q = Z
	r = aJ
	s = aJ
	i = Y
	goto b
aa:
	aD = 0
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aD <= aE {
		aF = aE
		goto ab
	}
	q = 0
	r = aD
	s = c
	i = E
	goto b
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+92))
	F = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D
	if F == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	if k == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if l == 0 {
		f = d
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		f = d
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	if aW != 0 {
		f = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = d
	goto d
w:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = aa
	goto a
af:
	bL = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[339])))
	bM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aL == 0 {
		goto ag
	}
	bN = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, v, aK)
	a = m.M
	p = bN
ah:
	if p != 0 {
		goto ai
	}
	q = Z
	r = 0
	s = h
	i = Y
	goto b
ac:
	if 1073741823 < o {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		aa = c
		goto w
	}
	d = c
	goto a
ad:
	bK = m.Env.PyObject_GetAttr(m, w, aH)
	a = m.M
	h = bK
	goto ae
ag:
	bO = m.Env.PyObject_GetAttr(m, v, aK)
	a = m.M
	p = bO
	goto ah
ai:
	e = Fn12139(m, h, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if e == 0 {
		q = Z
		r = p
		s = h
		i = Y
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	if y == 1073741823 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		d = e
		goto a
	}
	aa = e
	goto w
L:
	Fn12045(m, x, k, D, l)
	a = m.M
	a4 = m.G1
	Fn11851(m, a4+92057, i, a4+1278)
	a = m.M
	f = 0
	goto d
}
func Fn12503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, j, br, o, Q, R, an, S, ao, T, ap, U, aq, V, ar int32
	var W, as, X, at, Y, au, bs, bt, av, bu, aw, bv, ax, f, ay, p int32
	var az, g, aA, q, aB, h, bw, Z, bx, aa, by, ab, bz, ac, bA, i int32
	var r, aC, aD, s, aE, aF, aG, t, aH, ad, ae, af, ag, aI, ah, aJ int32
	var ai, aK, aj, aL, ak, aM, bB, aN, bC, aO, al, u, aP, am, v, aQ int32
	var k, bD, aR, aS, bE, bF, bG, c, d, e, bH, bI, bJ, bK, bL, w int32
	var x, aT, aU, y, aV, aW, z, aX, aY, A, aZ, a0, B, a1, a2, C int32
	var a3, a4, D, a5, a6, E, a7, a8, l, F, bM, bN, bO, G, a9, ba int32
	var H, bb, bc, I, bd, be, J, bf, bg, K, bh, bi, L, bj, bk, N int32
	var bl, bm, O, bn, bo, bp, n int32
	var P, bP, bQ, bR, bS int64
	_, _, _ = bD, bG, bO
	bq = m.G0
	b = bq - 144
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	j = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	bP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	case 8:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 14478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29282
	bD = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto H
	}
	aR = k + 7868
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 5 {
		goto J
	}
	aS = 8
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, k+107209, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	bp = m.G1
	Fn12399(m, bp+14465, 137, bp+2383)
	a = m.M
	n = 0
d:
	m.G0 = b + 144
	return n
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto c
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 14478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 29282
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, F+107209, b+32)
	a = m.M
	goto e
a:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	w = Fn12504(m, bH, bI, bJ, bK, bL, e, d, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if y == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if z == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		n = w
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		n = w
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		n = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = w
	goto d
t:
	i = 0
	switch l2 + -5 {
	case 0:
		ad = i
		ae = i
		af = i
		goto C
	case 1:
		aF = i
		aG = i
		goto D
	case 2:
		aD = i
		goto E
	case 3:
		goto L
	default:
		goto G
	}
u:
	bs = m.G1
	bt = Fn12477(m, l3, l1+l2<<2, b+64, b+112, l2, Q, bs+14478)
	a = m.M
	if bt < 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if av != 0 {
		f = av
		goto M
	}
	bu = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < aw {
		goto N
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aw + 1
N:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	f = ax
M:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		g = ay
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = az + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	g = p
O:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aA != 0 {
		h = aA
		goto Q
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	h = q
Q:
	if 4 < uint32(l2) {
		c = h
		d = g
		e = f
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bw != 0 {
		goto S
	}
	l = l2
	goto b
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto v
x:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	goto w
y:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	goto x
z:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	goto y
A:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = T
	goto z
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	goto A
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = R
	goto B
S:
	Z = l2 + 1
	if Z == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+112+Z<<2)))
	if bx == 0 {
		l = Z
		goto b
	}
	aa = l2 + 2
	if aa == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+112+aa<<2)))
	if by == 0 {
		l = aa
		goto b
	}
	ab = l2 + 3
	if ab == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+112+ab<<2)))
	if bz == 0 {
		l = ab
		goto b
	}
	ac = l2 + 4
	if ac == 5 {
		c = h
		d = g
		e = f
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+112+ac<<2)))
	if bA == 0 {
		l = ac
		goto b
	}
	c = h
	d = g
	e = f
	goto a
C:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aJ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aK {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	if af != 0 {
		al = af
		goto ag
	}
	bB = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < aN {
		goto ah
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = aN + 1
ah:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	al = aO
ag:
	if ae != 0 {
		am = ae
		goto ai
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = u
	am = u
ai:
	if ad != 0 {
		c = ad
		d = am
		e = al
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	c = v
	d = am
	e = al
	goto a
D:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	ad = aF
	ae = aG
	af = t
	goto C
E:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aE + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = s
	aF = aD
	aG = s
	goto D
L:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aC + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	aD = r
	goto E
H:
	aR = k + 8549
	goto I
J:
	aS = 5
	goto K
}
