//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p104"
	"unsafe"
)

func Fn772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, j, aa, ab, u, v, w, x, ac, f, o, y, z, e, A, c int32
	var d, ad, B, C, ae, k, D, af, ag, E, F, l, G, ah, ai, aj int32
	var ak, al, g, p, H, I, am, an, ao, ap, h, q, J, K, aq, L int32
	var N, O, i, r, P, Q, n, R, S, T, U, ar, as, at, s, au int32
	var V, W, av, X, Y, aw, ax, t, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, b int32
	_ = aG
	Z = m.G0
	j = Z - 16
	m.G0 = j
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if ab&1 == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = int32(uint32(u) >> 3)
	switch v {
	case 0:
		c = v
		goto e
	case 1:
		goto i
	default:
	}
	ac = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	e = ac
b:
	if e != -1 {
		c = e
		goto e
	}
j:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto k
	}
	c = -1
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = m.G14
	if d != ad {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = c>>31&B + c
	if uint32(B) <= uint32(C) {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae+C<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		b = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	b = k
a:
	m.G0 = j + 16
	return b
k:
	t = 0
	ay = m.G34
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, A, az)
	a = m.M
	if aA == t {
		b = t
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	aD = m.G1
	aE = m.G21
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, aD+43151, j)
	a = m.M
	b = t
	goto a
h:
	f = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if f == 0 {
		goto j
	}
	o = Fn872(m, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		e = o
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		e = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = o
	goto b
i:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u&2 != 0 {
		goto n
	}
	x = w
o:
	e = x
	goto b
n:
	x = 0 - w
	goto o
l:
	ag = m.G13
	if d != ag {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = c>>31&E + c
	if uint32(E) <= uint32(F) {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+F<<2+16)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = G + 1
	b = l
	goto a
m:
	af = Fn873(m, l0, c)
	a = m.M
	b = af
	goto a
p:
	ai = m.G16
	if d != ai {
		goto r
	}
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if g != 0 {
		goto s
	}
	b = 0
	goto a
q:
	ah = Fn873(m, l0, c)
	a = m.M
	b = ah
	goto a
r:
	am = m.G35
	if d != am {
		goto t
	}
	an = m.G35
	ao = *(*int32)(unsafe.Add(a, uint32(an)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if h != 0 {
		goto u
	}
	b = 0
	goto a
s:
	p = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		b = p
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = p
	goto a
t:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+84))
	L = aq & 96
	if L == 32 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O == 0 {
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, c)
	a = m.M
	if i != 0 {
		goto v
	}
	b = 0
	goto a
u:
	q = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		b = q
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = q
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if n == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R == 0 {
		goto f
	}
	if -1 < c {
		V = R
		W = c
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == 0 {
		s = c
		goto g
	}
	T = 0
	U = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if U < T {
		goto x
	}
	s = U + c
g:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = au
	W = s
w:
	av = m.T0[V].(func(*base.Module, int32, int32) int32)(m, l0, W)
	a = m.M
	b = av
	goto a
v:
	r = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		b = r
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = r
	goto a
f:
	if L != 32 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if X == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if Y == 0 {
		goto d
	}
	aw = Fn874(m, l0, Y, c)
	a = m.M
	b = aw
	goto a
x:
	ar = m.G34
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_ExceptionMatches(m, as)
	a = m.M
	if at == 0 {
		b = T
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	s = c
	goto g
d:
	ax = Fn873(m, l0, c)
	a = m.M
	b = ax
	goto a
}
func Fn1448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bG, b, bH, T, U, af, bI, ag, bJ, n, I, bK, bL, bM, J int32
	var ah, c, bN, ai, bO, aj, bP, K, bQ, bR, bS, ak, al, bT, f, bU int32
	var bV, bW, bX, am, an, ao, ap, bY, aq, bZ, ar, b0, b1, V, as, b2 int32
	var W, b3, D, at, au, b4, b5, b6, av, g, b7, b8, b9, ca, aw, ax int32
	var ay, az, aA, cb, X, cc, E, aB, aC, cd, ce, cf, aD, cg, aE, ch int32
	var aF, ci, cj, Y, j, ck, aG, cl, aH, cm, cn, e, aI, L, aJ, aK int32
	var co, aL, cp, aM, cq, cr, h, Z, cs, aN, ct, aO, cu, cv, k, aa int32
	var aP, cw, aQ, cx, aR, cy, cz, l, cA, aS, cB, aT, cC, cD, o, cE int32
	var cF, ab, ac, aU, aV, aW, aX, aY, x, i, aZ, cG, p, a0, q, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, cH, bf, cI int32
	var bg, cJ, cK, bh, bi, bj, cL, bk, cM, bl, cN, cO, ad, bm, bn, r int32
	var y, z, A, B, C, bo, bp, N, O, P, Q, R, bq, br, s, t int32
	var u, v, bs, bt, bu, bv, bw, bx, F, G, by, bz, bA, bB, d, bC int32
	var w, S, bD, bE, bF, H int32
	var cP int64
	_, _ = bM, bS
	ae = 0
	bG = m.G0
	b = bG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	bH = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cP
	if l3 == ae {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 43143
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 125320
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, K+124861, b)
	a = m.M
b:
	bF = m.G1
	Fn1387(m, bF+43102, 291, bF+4222)
	a = m.M
	H = 0
c:
	m.G0 = b + 96
	return H
o:
	if f != 0 {
		goto K
	}
	d = 293
a:
	bC = m.G1
	Fn1387(m, bC+43102, d, bC+4222)
	a = m.M
	w = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		H = w
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bD {
		H = w
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bE
	if bE != 0 {
		H = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	H = w
	goto c
L:
	bT = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	f = bT
	goto o
M:
	if n == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
f:
	bN = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aj == 0 {
		goto L
	}
	bP = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	f = bP
	goto o
m:
	if l2 != 1 {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	c = J
	goto f
n:
	bI = m.G1
	ag = 0
	bJ = Fn1433(m, l3, l1+l2<<2, b+64, b+60, l2, T, bI+43143, ag)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bJ < ag {
		goto M
	}
	if l2 != 0 {
		c = n
		goto f
	}
	if n != 0 {
		c = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 43143
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 125320
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, I+124861, b+32)
	a = m.M
	goto b
I:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto n
K:
	bU = m.G18
	if f == bU {
		goto p
	}
	bV = m.G17
	if f == bV {
		goto p
	}
	bW = m.G5
	if f != bW {
		goto P
	}
p:
	bX = m.G18
	an = base.B2i32(f == bX)
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if an == 0 {
		goto R
	}
	bY = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ar == 0 {
		goto S
	}
	b0 = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	V = b0
T:
	if V != 0 {
		w = V
		goto e
	}
	d = 294
	goto a
r:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	d = bB
	goto a
g:
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		d = G
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		d = G
		goto a
	}
	bA = F
	bB = G
	goto r
P:
	am = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= am {
		an = am
		goto Q
	}
	F = f
	G = 293
	goto g
R:
	as = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	W = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[3])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b2, W, b3)
	a = m.M
	if D == 0 {
		goto U
	}
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < at {
		g = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = at + 1
	g = D
s:
	b7 = m.G18
	if g == b7 {
		goto t
	}
	b8 = m.G17
	if g == b8 {
		goto t
	}
	b9 = m.G5
	if g != b9 {
		goto V
	}
t:
	ca = m.G18
	ax = base.B2i32(g == ca)
W:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if ax == 0 {
		goto X
	}
	aA = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cb, X, cc)
	a = m.M
	if E == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		j = E
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aB + 1
	j = E
v:
	ck = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[5])))
	cl = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aH == 0 {
		goto Z
	}
	cm = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, j, aG)
	a = m.M
	e = cm
aa:
	aI = 297
	if e != 0 {
		goto ab
	}
	L = 0
	r = j
	y = L
	z = L
	A = L
	B = aI
	C = L
d:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if z == 0 {
		s = y
		t = A
		u = B
		v = C
		goto h
	}
	N = y
	O = z
	P = A
	Q = B
	R = C
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bq {
		s = N
		t = P
		u = Q
		v = R
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = br
	if br != 0 {
		s = N
		t = P
		u = Q
		v = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	s = N
	t = P
	u = Q
	v = R
h:
	if t == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if s == 0 {
		d = u
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		d = u
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		d = u
		goto a
	}
	bA = s
	bB = u
	goto r
S:
	b1 = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	V = b1
	goto T
U:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto x
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, au, b5)
	a = m.M
	if b6 != 0 {
		goto ad
	}
	d = 296
	goto a
x:
	av = Fn1389(m, W)
	a = m.M
	if av != 0 {
		g = av
		goto s
	}
	d = 296
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
V:
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto W
	}
	F = g
	G = 296
	goto g
X:
	cg = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[4])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aF == 0 {
		goto ae
	}
	ci = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	Y = ci
af:
	if Y != 0 {
		w = Y
		goto e
	}
	d = 304
	goto a
Y:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto y
	}
	cd = m.G22
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aC, ce)
	a = m.M
	if cf != 0 {
		goto ag
	}
	d = 297
	goto a
y:
	aD = Fn1389(m, X)
	a = m.M
	if aD != 0 {
		j = aD
		goto v
	}
	d = 297
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ae:
	cj = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	Y = cj
	goto af
Z:
	cn = m.Env.PyObject_GetAttr(m, j, aG)
	a = m.M
	e = cn
	goto aa
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	co = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[6])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aM == 0 {
		goto ah
	}
	cq = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	h = cq
ai:
	if h != 0 {
		goto aj
	}
	Z = 0
	N = Z
	O = e
	P = Z
	Q = 298
	R = Z
	goto ac
ah:
	cr = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	h = cr
	goto ai
aj:
	cs = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[7])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aO == 0 {
		goto ak
	}
	cu = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	k = cu
al:
	aa = 0
	if k != 0 {
		goto am
	}
	aP = 0
	r = h
	y = aa
	z = e
	A = aP
	B = 299
	C = aP
	goto d
ak:
	cv = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	k = cv
	goto al
am:
	cw = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[8])))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aR == 0 {
		goto an
	}
	cy = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	l = cy
ao:
	if l != 0 {
		goto ap
	}
	r = h
	y = aa
	z = e
	A = k
	B = 300
	C = 0
	goto d
an:
	cz = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	l = cz
	goto ao
ap:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[9])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+72))
	if aT == 0 {
		goto aq
	}
	cC = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	o = cC
ar:
	if o != 0 {
		goto as
	}
	r = h
	y = aa
	z = e
	A = k
	B = 301
	C = l
	goto d
aq:
	cD = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	o = cD
	goto ar
as:
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cF = m.G12
	if cE == cF {
		goto at
	}
	aY = b + 64 | 4
	x = e
	i = 0
	aZ = -2147483647
au:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cG = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[10])))
	if p == 0 {
		goto av
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = a0 + 1
aw:
	q = m.Env.PyObject_Vectorcall(m, x, aY, aZ, p)
	a = m.M
	if i == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if q != 0 {
		goto ax
	}
	d = 297
	goto a
at:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aU {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + 1
ay:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aV + 1
az:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	aY = b + 64
	x = ab
	i = ac
	aZ = 2
	goto au
av:
	if i == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	r = h
	y = o
	z = x
	A = k
	B = aI
	C = l
	goto d
ax:
	cH = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[1])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if bg == 0 {
		goto aA
	}
	cJ = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, q)
	a = m.M
	bh = cJ
aB:
	if 0 <= bh {
		goto aC
	}
	F = q
	G = 297
	goto g
aA:
	cK = m.Env.PyObject_SetAttr(m, c, bf, q)
	a = m.M
	bh = cK
	goto aB
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	cL = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[1])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bl == 0 {
		goto aD
	}
	cN = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	ad = cN
aE:
	if ad != 0 {
		w = ad
		goto e
	}
	d = 303
	goto a
aD:
	cO = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	ad = cO
	goto aE
}
func Fn1456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bZ, b, an, b0, U, b1, v, ao, b2, ap, aq, b3, b4, b5, V, b6 int32
	var w, W, ar, b7, b8, as, b9, X, ca, x, at, au, cb, cc, cd, av int32
	var j, aw, ce, Y, cf, y, ax, ay, cg, ch, ci, az, k, aA, aB, aC int32
	var aD, aE, aF, cj, aG, ck, Z, cl, z, aH, aI, cm, cn, co, aJ, cp int32
	var aa, cq, A, aK, aL, cr, cs, ct, aM, f, aN, cu, ab, cv, B, aO int32
	var aP, cw, cx, cy, aQ, o, cz, cA, ac, ad, aR, aS, aT, aU, C, aV int32
	var p, aW, cB, cC, e, aX, aY, aZ, a0, a1, a2, a3, cD, ae, cE, D int32
	var a4, a5, cF, cG, cH, a6, g, cI, cJ, O, E, a7, a8, a9, ba, cK int32
	var cL, bb, cM, af, cN, bc, F, l, G, bd, be, bf, P, bg, bh, bi int32
	var bj, bk, bl, bm, bn, h, bo, cO, ag, cP, H, bp, bq, cQ, cR, cS int32
	var br, i, bs, cT, ah, cU, I, bt, bu, cV, cW, cX, bv, q, cY, cZ int32
	var ai, aj, bw, bx, by, bz, J, bA, r, bB, c0, c1, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, Q, ak, al, am, bK, bL, R, S, T, bM, bN, bO int32
	var K, s, t, u, bP, bQ, bR, bS, bT, bU, bV, c, d, bW, L, N int32
	var bX, bY, n int32
	bZ = m.G0
	b = bZ - 16
	m.G0 = b
	an = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b0, U, b1)
	a = m.M
	if v == 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao < 1073741824 {
		goto R
	}
	b2 = m.G5
	if v == b2 {
		goto d
	}
	h = 0
c:
	bo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[2])))
	ag = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[12])))
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ag, cP)
	a = m.M
	if H == 0 {
		goto S
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		i = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bp + 1
	i = H
j:
	bs = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[2])))
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[3])))
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ah, cU)
	a = m.M
	if I == 0 {
		goto T
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bt {
		q = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bt + 1
	q = I
k:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cZ = m.G12
	if cY == cZ {
		goto U
	}
	J = i
	bA = b + 8
	r = 0
	bB = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	bC = Fn1380(m, J, bA, bB)
	a = m.M
	if r == 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto e
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if bC != 0 {
		L = h
		N = bC
		goto W
	}
	c = h
	d = 474
a:
	bW = m.G1
	Fn1387(m, bW+44233, d, bW+4222)
	a = m.M
	L = c
	N = 0
W:
	if L == 0 {
		n = N
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		n = N
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		n = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = N
b:
	m.G0 = b + 16
	return n
n:
	c = 0
	d = 464
	goto a
o:
	c = 0
	d = 465
	goto a
p:
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	c = bU
	d = bV
	goto a
f:
	bP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if s == 0 {
		c = t
		d = u
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		c = t
		d = u
		goto a
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		c = t
		d = u
		goto a
	}
	bT = s
	bU = t
	bV = u
	goto p
r:
	bO = 0
	K = j
	s = bO
	t = bO
	u = 465
	goto f
s:
	c = 0
	d = 466
	goto a
g:
	c = 0
	d = 468
	goto a
t:
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bM {
		c = S
		d = T
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bN
	if bN != 0 {
		c = S
		d = T
		goto a
	}
	bT = R
	bU = S
	bV = T
	goto p
u:
	bK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bK {
		goto v
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bL
	if bL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if ak == 0 {
		c = al
		d = am
		goto a
	}
	R = ak
	S = al
	T = am
	goto t
w:
	bJ = 0
	Q = f
	ak = bJ
	al = bJ
	am = 469
	goto u
X:
	R = g
	S = e
	T = 471
	goto t
Y:
	Q = E
	ak = O
	al = e
	am = 471
	goto u
d:
	as = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[11])))
	ca = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b9, X, ca)
	a = m.M
	if x == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		j = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
	j = x
x:
	aw = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[2])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[14])))
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ce, Y, cf)
	a = m.M
	if y == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		k = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	k = y
y:
	aA = 0
	aB = m.Env.PySequence_Contains(m, k, j)
	a = m.M
	if aA <= aB {
		goto ab
	}
	K = j
	s = k
	t = aA
	u = 465
	goto f
z:
	if 1073741823 < W {
		goto A
	}
	ar = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b7 = m.G5
	if w == b7 {
		goto d
	}
	h = 0
	goto c
Q:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ac
	}
	b3 = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, aq, b4)
	a = m.M
	if b5 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	V = Fn1389(m, U)
	a = m.M
	if V == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	w = V
	W = b6
	goto z
R:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	w = v
	W = ap
	goto z
A:
	b8 = m.G5
	if w == b8 {
		goto d
	}
	h = 0
	goto c
Z:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, au, cc)
	a = m.M
	if cd == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn1389(m, X)
	a = m.M
	if av == 0 {
		goto o
	}
	j = av
	goto x
aa:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ae
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, ay, ch)
	a = m.M
	if ci == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	az = Fn1389(m, Y)
	a = m.M
	if az == 0 {
		goto r
	}
	k = az
	goto y
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cj = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	if aB != 0 {
		goto af
	}
	ck = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[15])))
	cl = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aG, Z, cl)
	a = m.M
	if z == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		n = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aH + 1
	n = z
	goto b
af:
	cp = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[16])))
	cq = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, cq)
	a = m.M
	if A == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		f = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	f = A
D:
	aN = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[2])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[11])))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ab, cv)
	a = m.M
	if B == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		o = B
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	o = B
E:
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = m.G12
	if cz == cA {
		goto aj
	}
	C = f
	aV = b + 8
	p = 0
	aW = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cC
	e = Fn1380(m, C, aV, aW)
	a = m.M
	if p == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if e == 0 {
		goto g
	}
	a3 = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[18])))
	cE = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ae, cE)
	a = m.M
	if D == 0 {
		goto al
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		g = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
	g = D
H:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = m.G12
	if cI != cJ {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 + 1
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a8 + 1
ao:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cK = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	cL = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[19])))
	if bb == 0 {
		goto Y
	}
	F = E
	l = bb
	G = O
	bd = b + 4
	be = 2
ap:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bf + 1
aq:
	P = m.Env.PyObject_Vectorcall(m, G, bd, be, l)
	a = m.M
	if F == 0 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto K
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if P != 0 {
		goto ar
	}
	c = e
	d = 471
	goto a
ag:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aI, cn)
	a = m.M
	if co == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn1389(m, Z)
	a = m.M
	if aJ == 0 {
		goto s
	}
	n = aJ
	goto b
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto at
	}
	cr = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aL, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aM = Fn1389(m, aa)
	a = m.M
	if aM == 0 {
		goto g
	}
	f = aM
	goto D
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto au
	}
	cw = m.G22
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aP, cx)
	a = m.M
	if cy == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aQ = Fn1389(m, ab)
	a = m.M
	if aQ == 0 {
		goto w
	}
	o = aQ
	goto E
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
av:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto L
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	C = ac
	aV = b + 4
	p = ad
	aW = 3
	goto ak
al:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto M
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, a5, cG)
	a = m.M
	if cH != 0 {
		goto ax
	}
	c = e
	d = 471
	goto a
M:
	a6 = Fn1389(m, ae)
	a = m.M
	if a6 != 0 {
		g = a6
		goto H
	}
	c = e
	d = 471
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
am:
	cM = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	cN = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[19])))
	if bc == af {
		goto X
	}
	F = af
	l = bc
	G = g
	bd = b + 8
	be = -2147483647
	goto ap
ar:
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		h = e
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = e
	goto c
S:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto N
	}
	cQ = m.G22
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bq, cR)
	a = m.M
	if cS != 0 {
		goto ay
	}
	c = h
	d = 474
	goto a
N:
	br = Fn1389(m, ag)
	a = m.M
	if br != 0 {
		i = br
		goto j
	}
	c = h
	d = 474
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
O:
	K = i
	s = 0
	t = h
	u = 474
	goto f
T:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto az
	}
	cV = m.G22
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, bu, cW)
	a = m.M
	if cX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bv = Fn1389(m, ah)
	a = m.M
	if bv == 0 {
		goto O
	}
	q = bv
	goto k
U:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bw {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw + 1
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bx {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx + 1
aB:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto P
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = ai
	bA = b + 4
	r = aj
	bB = 3
	goto V
}
func Fn1590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b1, b, an, b2, U, b3, v, ao, b4, ap, aq, b5, b6, b7, V, b8 int32
	var w, W, ar, b9, ca, as, cb, X, cc, x, at, au, cd, ce, cf, av int32
	var j, aw, cg, Y, ch, y, ax, ay, ci, cj, ck, az, k, aA, aB, aC int32
	var aD, aE, aF, cl, aG, cm, Z, cn, z, aH, aI, co, cp, cq, aJ, cr int32
	var aa, cs, A, aK, aL, ct, cu, cv, aM, f, aN, cw, ab, cx, B, aO int32
	var aP, cy, cz, cA, aQ, o, cB, cC, ac, ad, aR, aS, aT, aU, C, aV int32
	var p, aW, cD, cE, aX, e, aY, aZ, a0, a1, a2, a3, a4, cF, ae, cG int32
	var D, a5, a6, cH, cI, cJ, a7, g, cK, cL, O, E, a8, a9, ba, bb int32
	var cM, cN, bc, cO, af, cP, bd, F, l, G, be, bf, bg, P, bh, bi int32
	var bj, bk, bl, bm, bn, bo, h, bp, cQ, ag, cR, H, bq, br, cS, cT int32
	var cU, bs, i, bt, cV, ah, cW, I, bu, bv, cX, cY, cZ, bw, q, c0 int32
	var c1, ai, aj, bx, by, bz, bA, J, bB, r, bC, c2, c3, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, Q, ak, al, am, bM, bN, R, S, T, bO int32
	var bP, bQ, K, s, t, u, bR, bS, bT, bU, bV, bW, bX, c, d, bY int32
	var L, N, bZ, b0, n int32
	b1 = m.G0
	b = b1 - 16
	m.G0 = b
	an = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	U = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, b2, U, b3)
	a = m.M
	if v == 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao < 1073741824 {
		goto R
	}
	b4 = m.G5
	if v == b4 {
		goto d
	}
	h = 0
c:
	bp = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[20])))
	ag = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[23])))
	cR = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ag, cR)
	a = m.M
	if H == 0 {
		goto S
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		i = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bq + 1
	i = H
j:
	bt = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[20])))
	ah = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[21])))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ah, cW)
	a = m.M
	if I == 0 {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		q = I
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bu + 1
	q = I
k:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c1 = m.G12
	if c0 == c1 {
		goto U
	}
	J = i
	bB = b + 8
	r = 0
	bC = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	bD = 0
	bE = Fn1483(m, J, bB, bC, bD)
	a = m.M
	if r == bD {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if bE != 0 {
		L = h
		N = bE
		goto W
	}
	c = h
	d = 1038
a:
	bY = m.G1
	Fn1491(m, bY+44013, d, bY+4270)
	a = m.M
	L = c
	N = 0
W:
	if L == 0 {
		n = N
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		n = N
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		n = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = N
b:
	m.G0 = b + 16
	return n
n:
	c = 0
	d = 1028
	goto a
o:
	c = 0
	d = 1029
	goto a
p:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	c = bW
	d = bX
	goto a
f:
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bR {
		goto q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	if bS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if s == 0 {
		c = t
		d = u
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		c = t
		d = u
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		c = t
		d = u
		goto a
	}
	bV = s
	bW = t
	bX = u
	goto p
r:
	bQ = 0
	K = j
	s = bQ
	t = bQ
	u = 1029
	goto f
s:
	c = 0
	d = 1030
	goto a
g:
	c = 0
	d = 1032
	goto a
t:
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		c = S
		d = T
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		c = S
		d = T
		goto a
	}
	bV = R
	bW = S
	bX = T
	goto p
u:
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bM {
		goto v
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bN
	if bN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
v:
	if ak == 0 {
		c = al
		d = am
		goto a
	}
	R = ak
	S = al
	T = am
	goto t
w:
	bL = 0
	Q = f
	ak = bL
	al = bL
	am = 1033
	goto u
X:
	R = g
	S = e
	T = 1035
	goto t
Y:
	Q = E
	ak = O
	al = e
	am = 1035
	goto u
d:
	as = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[20])))
	X = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[22])))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cb, X, cc)
	a = m.M
	if x == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		j = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
	j = x
x:
	aw = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[20])))
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[25])))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cg, Y, ch)
	a = m.M
	if y == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		k = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
	k = y
y:
	aA = 0
	aB = m.Env.PySequence_Contains(m, k, j)
	a = m.M
	if aA <= aB {
		goto ab
	}
	K = j
	s = k
	t = aA
	u = 1029
	goto f
z:
	if 1073741823 < W {
		goto A
	}
	ar = W + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	b9 = m.G5
	if w == b9 {
		goto d
	}
	h = 0
	goto c
Q:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto ac
	}
	b5 = m.G22
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aq, b6)
	a = m.M
	if b7 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	V = Fn1493(m, U)
	a = m.M
	if V == 0 {
		goto n
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	w = V
	W = b8
	goto z
R:
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	w = v
	W = ap
	goto z
A:
	ca = m.G5
	if w == ca {
		goto d
	}
	h = 0
	goto c
Z:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	cd = m.G22
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, au, ce)
	a = m.M
	if cf == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn1493(m, X)
	a = m.M
	if av == 0 {
		goto o
	}
	j = av
	goto x
aa:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto ae
	}
	ci = m.G22
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, ay, cj)
	a = m.M
	if ck == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	az = Fn1493(m, Y)
	a = m.M
	if az == 0 {
		goto r
	}
	k = az
	goto y
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cl = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[20])))
	if aB != 0 {
		goto af
	}
	cm = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[26])))
	cn = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, aG, Z, cn)
	a = m.M
	if z == 0 {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aH {
		n = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aH + 1
	n = z
	goto b
af:
	cr = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[27])))
	cs = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, aG, aa, cs)
	a = m.M
	if A == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		f = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aK + 1
	f = A
D:
	aN = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[20])))
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[22])))
	cx = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cw, ab, cx)
	a = m.M
	if B == 0 {
		goto ai
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		o = B
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	o = B
E:
	cB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cC = m.G12
	if cB == cC {
		goto aj
	}
	C = f
	aV = b + 8
	p = 0
	aW = -2147483646
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cE
	aX = 0
	e = Fn1483(m, C, aV, aW, aX)
	a = m.M
	if p == aX {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if e == 0 {
		goto g
	}
	a4 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[20])))
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[29])))
	cG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ae, cG)
	a = m.M
	if D == 0 {
		goto al
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		g = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	g = D
H:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = m.G12
	if cK != cL {
		goto am
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a8 + 1
an:
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a9 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a9 + 1
ao:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	cM = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	cN = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[30])))
	if bc == 0 {
		goto Y
	}
	F = E
	l = bc
	G = O
	be = b + 4
	bf = 2
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bg + 1
aq:
	P = m.Env.PyObject_Vectorcall(m, G, be, bf, l)
	a = m.M
	if F == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
K:
	if P != 0 {
		goto ar
	}
	c = e
	d = 1035
	goto a
ag:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto as
	}
	co = m.G22
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aI, cp)
	a = m.M
	if cq == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aJ = Fn1493(m, Z)
	a = m.M
	if aJ == 0 {
		goto s
	}
	n = aJ
	goto b
ah:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto at
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aL, cu)
	a = m.M
	if cv == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aM = Fn1493(m, aa)
	a = m.M
	if aM == 0 {
		goto g
	}
	f = aM
	goto D
ai:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto au
	}
	cy = m.G22
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aP, cz)
	a = m.M
	if cA == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aQ = Fn1493(m, ab)
	a = m.M
	if aQ == 0 {
		goto w
	}
	o = aQ
	goto E
aj:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
av:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS + 1
aw:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto L
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	C = ac
	aV = b + 4
	p = ad
	aW = 3
	goto ak
al:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto M
	}
	cH = m.G22
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, a6, cI)
	a = m.M
	if cJ != 0 {
		goto ax
	}
	c = e
	d = 1035
	goto a
M:
	a7 = Fn1493(m, ae)
	a = m.M
	if a7 != 0 {
		g = a7
		goto H
	}
	c = e
	d = 1035
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
am:
	cO = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	cP = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[30])))
	if bd == af {
		goto X
	}
	F = af
	l = bd
	G = g
	be = b + 8
	bf = -2147483647
	goto ap
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bn {
		h = e
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bo
	if bo != 0 {
		h = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h = e
	goto c
S:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto N
	}
	cS = m.G22
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, br, cT)
	a = m.M
	if cU != 0 {
		goto ay
	}
	c = h
	d = 1038
	goto a
N:
	bs = Fn1493(m, ag)
	a = m.M
	if bs != 0 {
		i = bs
		goto j
	}
	c = h
	d = 1038
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
O:
	K = i
	s = 0
	t = h
	u = 1038
	goto f
T:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto az
	}
	cX = m.G22
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, bv, cY)
	a = m.M
	if cZ == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bw = Fn1493(m, ah)
	a = m.M
	if bw == 0 {
		goto O
	}
	q = bw
	goto k
U:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bx + 1
aA:
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < by {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = by + 1
aB:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = ai
	bB = b + 4
	r = aj
	bC = 3
	goto V
}
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bF, b, bG, P, Q, ad, bH, bI, o, E, bJ, bK, bL, F, ae int32
	var c, bM, af, ag, ah, G, bN, bO, bP, ai, aj, ak, bQ, R, bR, u int32
	var al, am, bS, bT, bU, an, l, ao, H, ap, bV, bW, p, bX, S, q int32
	var bY, aq, T, ar, U, as, bZ, n, f, g, at, I, au, b0, av, aw int32
	var v, b1, b2, ax, ay, az, aA, V, aB, r, aC, b3, w, b4, b5, b6 int32
	var b7, b8, h, aD, aE, b9, ca, W, cb, cc, cd, x, aF, aG, aH, aI int32
	var ce, cf, X, aJ, i, aK, aL, cg, ch, ci, cj, aM, aN, aO, aP, aQ int32
	var ck, cl, aR, aS, aT, aU, aV, aW, aX, aY, aZ, s, a0, J, a1, a2 int32
	var a3, a4, a5, a6, y, z, A, a7, cm, a8, cn, co, cp, cq, cr, K int32
	var a9, ba, bb, bc, cs, Y, ct, B, bd, be, cu, cv, cw, bf, j, cx int32
	var bg, cy, bh, cz, cA, k, L, bi, cB, cC, Z, aa, bj, bk, bl, bm int32
	var C, bn, t, bo, cD, cE, bp, N, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, ab, bz, d, bA, e, O, bB, bC, bD, D int32
	var cF, bE int64
	_, _, _, _ = bL, bP, b1, cf
	ac = 0
	bF = m.G0
	b = bF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bG = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cF
	if l3 == ac {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 125320
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+124861, b)
	a = m.M
c:
	bD = m.G1
	Fn1615(m, bD+769, 42, bD+1428)
	a = m.M
	D = 0
e:
	m.G0 = b + 64
	return D
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		D = e
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		D = e
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		D = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = e
	goto e
I:
	ak = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[32])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[33])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if u == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		l = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	l = u
q:
	ao = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao == -1 {
		goto K
	}
	if 1073741823 < H {
		goto r
	}
	ap = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if bW&16 != 0 {
		goto d
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = bX
L:
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		goto M
	}
	bY = m.G5
	if q != bY {
		goto N
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aq != 0 {
		S = aq
		goto L
	}
	T = 0
	n = T
	f = T
	g = T
O:
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[34])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[35])))
	if au < 1 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if b0 != 16 {
		goto s
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[35]))) = aw
	v = *(*int32)(unsafe.Add(a, uint32(av+964900+aw<<2)+1304))
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(v))) = bE
	b1 = m.Env.PyObject_Init(m, v, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	r = v
P:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
Q:
	b3 = m.G2
	w = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[39])))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	h = Fn1703(m, b4, b3+756, b5, r, b6, b7, b8)
	a = m.M
	if h == 0 {
		x = r
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(ca)
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	if b9 == W {
		goto R
	}
	cb = m.G1
	cc = m.G9
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.Env.PyErr_SetString(m, cd, cb+54900)
	a = m.M
	y = h
	z = 53
	A = W
f:
	Fn1593(m, y)
	a = m.M
	Fn1593(m, A)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if a7 != 0 {
		goto S
	}
	a8 = 0
T:
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.G36
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = Fn1650(m, a8, cq, co)
	a = m.M
	if cr == 0 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = a9
	if K == a9 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	Fn1704(m, p, f, n, g)
	a = m.M
d:
	bc = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[32])))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	ct = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cs, Y, ct)
	a = m.M
	if B == 0 {
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		j = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd + 1
	j = B
u:
	cx = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[42])))
	cy = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if bh == 0 {
		goto W
	}
	cz = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, j, bg)
	a = m.M
	k = cz
X:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto Y
	}
	if 1073741823 < L {
		goto v
	}
	bi = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cC = m.G12
	if cB == cC {
		goto Z
	}
	C = k
	bn = b + 60
	t = 0
	bo = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	bp = 0
	N = Fn1605(m, C, bn, bo, bp)
	a = m.M
	if t == bp {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if N != 0 {
		goto ab
	}
	d = 58
a:
	bA = m.G1
	Fn1615(m, bA+769, d, bA+1428)
	a = m.M
	e = 0
	goto b
ac:
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
j:
	bM = m.G5
	if c != bM {
		goto I
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto b
o:
	if l2 != 1 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	c = F
	goto j
p:
	bH = m.G1
	bI = Fn1701(m, l3, l1+l2<<2, b+56, b+52, l2, P, bH+812)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bI < 0 {
		goto ac
	}
	if l2 != 0 {
		c = o
		goto j
	}
	if o != 0 {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 125320
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, E+124861, b+32)
	a = m.M
	goto c
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto p
J:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto x
	}
	bS = m.G22
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, am, bT)
	a = m.M
	if bU != 0 {
		goto af
	}
	d = 51
	goto a
x:
	an = Fn1618(m, R)
	a = m.M
	if an != 0 {
		l = an
		goto q
	}
	d = 51
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	Fn1704(m, p, f, n, g)
	a = m.M
	d = z
	goto a
R:
	ce = m.G5
	cf = Fn1633(m, h, ce, b+56)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(X)
	aJ = 53
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == X {
		y = h
		z = aJ
		A = X
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cg = m.G18
	if i == cg {
		goto z
	}
	ch = m.G17
	if i == ch {
		goto z
	}
	ci = m.G5
	if i != ci {
		goto ag
	}
z:
	cj = m.G18
	aO = base.B2i32(i == cj)
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aO == 0 {
		goto ai
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G48
	if ck != cl {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		s = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	s = c
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	if J == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = s
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		e = s
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		e = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = s
	goto b
g:
	aF = 53
	aG = m.G1
	Fn1615(m, aG+32428, aF, aG+1428)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	y = 0
	z = aF
	A = 0
	goto f
K:
	V = 51
	if 1073741823 < H {
		d = V
		goto a
	}
	aB = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = V
	goto a
N:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ak:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
al:
	bZ = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	n = q
	f = U
	g = bZ
	goto O
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+152))
	ax = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if ax != 0 {
		r = ax
		goto P
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		x = ay
		goto g
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	x = aA
	goto g
ag:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aM <= aN {
		aO = aN
		goto ah
	}
	y = aM
	z = aJ
	A = i
	goto f
ai:
	if f == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if g == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
aj:
	aS = m.Env.PyFrozenSet_New(m, c)
	a = m.M
	if aS != 0 {
		s = aS
		goto B
	}
	aT = 0
	y = aT
	z = 54
	A = aT
	goto f
S:
	cm = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = cm
	goto T
V:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto D
	}
	cu = m.G22
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, be, cv)
	a = m.M
	if cw != 0 {
		goto am
	}
	d = 58
	goto a
D:
	bf = Fn1618(m, Y)
	a = m.M
	if bf != 0 {
		j = bf
		goto u
	}
	d = 58
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
W:
	cA = m.Env.PyObject_GetAttr(m, j, bg)
	a = m.M
	k = cA
	goto X
Y:
	ab = 58
	if 1073741823 < L {
		d = ab
		goto a
	}
	bz = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = ab
	goto a
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
an:
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	C = Z
	bn = b + 56
	t = aa
	bo = 2
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		e = bw
		goto b
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	e = by
	goto b
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bF, b, bG, P, Q, ad, bH, bI, o, E, bJ, bK, bL, F, ae int32
	var c, bM, af, ag, ah, G, bN, bO, bP, ai, aj, ak, bQ, R, bR, u int32
	var al, am, bS, bT, bU, an, l, ao, H, ap, p, bV, S, q, bW, aq int32
	var T, ar, U, as, bX, n, f, g, at, I, au, bY, av, aw, v, bZ int32
	var b0, ax, ay, az, aA, V, aB, r, aC, b1, w, b2, b3, b4, b5, b6 int32
	var h, aD, aE, b7, b8, W, b9, ca, cb, x, aF, aG, aH, aI, cc, cd int32
	var X, aJ, i, aK, aL, ce, cf, cg, ch, aM, aN, aO, aP, aQ, ci, cj int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, s, a0, J, a1, a2, a3, a4 int32
	var a5, a6, y, z, A, a7, ck, a8, cl, cm, cn, co, cp, K, a9, ba int32
	var bb, bc, cq, Y, cr, B, bd, be, cs, ct, cu, bf, j, cv, bg, cw int32
	var bh, cx, cy, k, L, bi, cz, cA, Z, aa, bj, bk, bl, bm, bn, C int32
	var t, bo, cB, cC, bp, N, bq, br, bs, bt, bu, bv, bw, bx, by, ab int32
	var bz, d, bA, e, O, bB, bC, bD, D int32
	var cD, bE int64
	_, _, _, _ = bL, bP, bZ, cd
	ac = 0
	bF = m.G0
	b = bF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bG = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bG)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == ac {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 885
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 125320
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+124861, b)
	a = m.M
c:
	bD = m.G1
	Fn1615(m, bD+842, 62, bD+1428)
	a = m.M
	D = 0
e:
	m.G0 = b + 64
	return D
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		D = e
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		D = e
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		D = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = e
	goto e
I:
	ak = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[32])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[33])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if u == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		l = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	l = u
q:
	ao = m.Env.PyObject_IsInstance(m, c, l)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao == -1 {
		goto K
	}
	if 1073741823 < H {
		goto r
	}
	ap = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto d
	}
	p = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(p)+92))
	S = bV
L:
	q = *(*int32)(unsafe.Add(a, uint32(S)))
	if q == 0 {
		goto M
	}
	bW = m.G5
	if q != bW {
		goto N
	}
M:
	aq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aq != 0 {
		S = aq
		goto L
	}
	T = 0
	n = T
	f = T
	g = T
O:
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[45])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[46])))
	if au < 1 {
		goto s
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if bY != 16 {
		goto s
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[46]))) = aw
	v = *(*int32)(unsafe.Add(a, uint32(av+964900+aw<<2)+1340))
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(v))) = bE
	bZ = m.Env.PyObject_Init(m, v, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	r = v
P:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
Q:
	b1 = m.G2
	w = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[36])))
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[47])))
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	h = Fn1703(m, b2, b1+757, b3, r, b4, b5, b6)
	a = m.M
	if h == 0 {
		x = r
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+60)))
	b8 = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(b8)
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	if b7 == W {
		goto R
	}
	b9 = m.G1
	ca = m.G9
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+54900)
	a = m.M
	y = h
	z = 73
	A = W
f:
	Fn1593(m, y)
	a = m.M
	Fn1593(m, A)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if a7 != 0 {
		goto S
	}
	a8 = 0
T:
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.G36
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = Fn1650(m, a8, co, cm)
	a = m.M
	if cp == 0 {
		goto U
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+88))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = a9
	if K == a9 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	Fn1704(m, p, f, n, g)
	a = m.M
d:
	bc = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[32])))
	Y = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[41])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if B == 0 {
		goto V
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		j = B
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bd + 1
	j = B
u:
	cv = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[42])))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bh == 0 {
		goto W
	}
	cx = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, j, bg)
	a = m.M
	k = cx
X:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto Y
	}
	if 1073741823 < L {
		goto v
	}
	bi = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cA = m.G12
	if cz == cA {
		goto Z
	}
	bn = b + 60
	C = k
	t = 0
	bo = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cC
	bp = 0
	N = Fn1605(m, C, bn, bo, bp)
	a = m.M
	if t == bp {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto w
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if N != 0 {
		goto ab
	}
	d = 78
a:
	bA = m.G1
	Fn1615(m, bA+842, d, bA+1428)
	a = m.M
	e = 0
	goto b
ac:
	if o == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
j:
	bM = m.G5
	if c != bM {
		goto I
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto b
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto b
o:
	if l2 != 1 {
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	c = F
	goto j
p:
	bH = m.G1
	bI = Fn1701(m, l3, l1+l2<<2, b+56, b+52, l2, P, bH+885)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bI < 0 {
		goto ac
	}
	if l2 != 0 {
		c = o
		goto j
	}
	if o != 0 {
		c = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 885
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 125320
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, E+124861, b+32)
	a = m.M
	goto c
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto p
J:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto x
	}
	bS = m.G22
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, am, bT)
	a = m.M
	if bU != 0 {
		goto af
	}
	d = 71
	goto a
x:
	an = Fn1618(m, R)
	a = m.M
	if an != 0 {
		l = an
		goto q
	}
	d = 71
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	Fn1704(m, p, f, n, g)
	a = m.M
	d = z
	goto a
R:
	cc = m.G5
	cd = Fn1633(m, h, cc, b+56)
	a = m.M
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+60)) = uint8(X)
	aJ = 73
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if i == X {
		y = h
		z = aJ
		A = X
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	ce = m.G18
	if i == ce {
		goto z
	}
	cf = m.G17
	if i == cf {
		goto z
	}
	cg = m.G5
	if i != cg {
		goto ag
	}
z:
	ch = m.G18
	aO = base.B2i32(i == ch)
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if aO == 0 {
		goto ai
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = m.G13
	if ci != cj {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		s = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	s = c
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	if J == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto l
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = s
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		e = s
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		e = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = s
	goto b
g:
	aF = 73
	aG = m.G1
	Fn1615(m, aG+32509, aF, aG+1428)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	y = 0
	z = aF
	A = 0
	goto f
K:
	V = 71
	if 1073741823 < H {
		d = V
		goto a
	}
	aB = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = V
	goto a
N:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ak:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
al:
	bX = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	n = q
	f = U
	g = bX
	goto O
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+152))
	ax = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if ax != 0 {
		r = ax
		goto P
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		x = ay
		goto g
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	x = aA
	goto g
ag:
	aM = 0
	aN = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aM <= aN {
		aO = aN
		goto ah
	}
	y = aM
	z = aJ
	A = i
	goto f
ai:
	if f == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if g == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
aj:
	aS = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if aS != 0 {
		s = aS
		goto B
	}
	aT = 0
	y = aT
	z = 74
	A = aT
	goto f
S:
	ck = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = ck
	goto T
V:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto D
	}
	cs = m.G22
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, be, ct)
	a = m.M
	if cu != 0 {
		goto am
	}
	d = 78
	goto a
D:
	bf = Fn1618(m, Y)
	a = m.M
	if bf != 0 {
		j = bf
		goto u
	}
	d = 78
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
W:
	cy = m.Env.PyObject_GetAttr(m, j, bg)
	a = m.M
	k = cy
	goto X
Y:
	ab = 78
	if 1073741823 < L {
		d = ab
		goto a
	}
	bz = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		d = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = ab
	goto a
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bj {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bj + 1
an:
	bk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bk {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bk + 1
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	bn = b + 56
	C = Z
	t = aa
	bo = 2
	goto aa
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
F:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		e = bw
		goto b
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	e = by
	goto b
}
func Fn3421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b6, b, b7, as, at, aO, au, b8, b9, o, X, ca, cb, cc, Y int32
	var aP, d, cd, aQ, ce, aR, cf, Z, cg, ch, ci, aS, aT, cj, f, ck int32
	var cl, cm, cn, aU, aV, aW, aX, aY, co, aZ, cp, a0, cq, cr, k, cs int32
	var a1, ct, a2, cu, cv, aa, w, x, l, cw, a3, cx, a4, cy, cz, p int32
	var av, a5, a6, a7, a8, ab, ac, a9, cA, cB, v, cC, cD, c, y, z int32
	var ba, bb, bc, cE, bd, cF, be, cG, cH, g, A, B, cI, bf, cJ, bg int32
	var cK, cL, h, cM, bh, cN, bi, cO, cP, e, cQ, cR, cS, cT, cU, cV int32
	var cW, cX, ad, bj, bk, aw, cY, ae, bl, bm, bn, bo, i, cZ, c0, C int32
	var D, bp, bq, ax, ay, br, bs, af, n, q, ag, ah, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, c1, bE, c2, bF, c3, c4, ai, aj, ak int32
	var az, aA, aB, aC, aD, bG, al, am, an, ao, bH, bI, bJ, bK, bL, bM int32
	var E, F, G, H, I, J, K, aE, ap, aF, aG, aH, aI, aJ, aK, bN int32
	var bO, L, N, O, P, Q, R, S, bP, bQ, T, r, s, aq, t, u int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, aL, U, V, b0, b1, aM, b2 int32
	var j, ar, b3, b4, b5, W int32
	var c5 int64
	_, _ = cc, ci
	aN = 0
	b6 = m.G0
	b = b6 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	b7 = m.G1
	c5 = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c5
	if l3 == aN {
		goto s
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto a
	}
	if as == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 125320
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, Z+124861, b)
	a = m.M
a:
	b5 = m.G1
	Fn3199(m, b5+105863, 337, b5+2677)
	a = m.M
	W = 0
e:
	m.G0 = b + 80
	return W
u:
	if f != 0 {
		goto M
	}
	aM = 338
v:
	b2 = m.G1
	Fn3199(m, b2+105863, aM, b2+2677)
	a = m.M
	j = 0
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 0 {
		W = j
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b3 {
		W = j
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = b4
	if b4 != 0 {
		W = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	W = j
	goto e
N:
	cj = m.Env.PyObject_GetAttr(m, d, aQ)
	a = m.M
	f = cj
	goto u
O:
	if o == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
h:
	cd = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[51])))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aR == 0 {
		goto N
	}
	cf = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, d, aQ)
	a = m.M
	f = cf
	goto u
s:
	if l2 != 1 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	d = Y
	goto h
t:
	au = 0
	b8 = m.G1
	b9 = Fn3314(m, l3, l1+l2<<2, b+64, au, b+60, l2, as, b8+106073, au)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b9 < au {
		goto O
	}
	if l2 != 0 {
		d = o
		goto h
	}
	if o != 0 {
		d = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 106073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 125320
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, X+124861, b+32)
	a = m.M
	goto a
K:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aO {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aO + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	goto t
M:
	ck = m.G18
	if f == ck {
		goto w
	}
	cl = m.G17
	if f == cl {
		goto w
	}
	cm = m.G5
	if f != cm {
		goto R
	}
w:
	cn = m.G18
	aW = base.B2i32(f == cn)
S:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if aW != 0 {
		goto T
	}
	co = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[54])))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if a0 == 0 {
		goto U
	}
	cq = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, aZ)
	a = m.M
	k = cq
V:
	if k != 0 {
		goto W
	}
	aM = 339
	goto v
i:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b0 {
		j = U
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b1
	if b1 != 0 {
		j = U
		goto b
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	j = U
	goto b
f:
	if r == 0 {
		goto j
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		goto j
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if t == 0 {
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if u == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	bZ = m.G1
	Fn3199(m, bZ+105863, aq, bZ+2677)
	a = m.M
	aL = 0
	if T == aL {
		j = aL
		goto b
	}
	U = aL
	V = T
	goto i
n:
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		T = N
		r = O
		s = P
		aq = Q
		t = R
		u = S
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bQ
	if bQ != 0 {
		T = N
		r = O
		s = P
		aq = Q
		t = R
		u = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	T = N
	r = O
	s = P
	aq = Q
	t = R
	u = S
	goto f
y:
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bN {
		goto z
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bO
	if bO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	if aE == 0 {
		T = aF
		r = aG
		s = aH
		aq = aI
		t = aJ
		u = aK
		goto f
	}
	L = aE
	N = aF
	O = aG
	P = aH
	Q = aI
	R = aJ
	S = aK
	goto n
c:
	aE = E
	ap = F
	aF = G
	aG = H
	aH = I
	aI = J
	aJ = 0
	aK = K
	goto y
A:
	bM = 0
	E = bH
	F = bI
	G = bJ
	H = bM
	I = bK
	J = bL
	K = bM
	goto c
g:
	bH = al
	bI = am
	bJ = an
	bK = 0
	bL = ao
	goto A
R:
	aU = 0
	aV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aU <= aV {
		aW = aV
		goto S
	}
	al = 0
	am = f
	an = aU
	ao = 338
	goto g
o:
	bG = 0
	E = az
	F = aA
	G = aB
	H = aC
	I = bG
	J = aD
	K = bG
	goto c
T:
	a9 = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[53])))
	v = Fn3189(m, cB, b+64)
	a = m.M
	if v != 0 {
		goto X
	}
	aM = 341
	goto v
U:
	cr = m.Env.PyObject_GetAttr(m, d, aZ)
	a = m.M
	k = cr
	goto V
W:
	cs = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[55])))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a2 == 0 {
		goto Y
	}
	cu = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	aa = cu
Z:
	w = 339
	x = 0
	if aa != 0 {
		goto aa
	}
	al = 0
	am = k
	an = x
	ao = w
	goto g
Y:
	cv = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	aa = cv
	goto Z
aa:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l == 0 {
		al = aa
		am = k
		an = x
		ao = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aa
	cw = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[56])))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if a4 == 0 {
		goto ab
	}
	cy = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, d, a3)
	a = m.M
	p = cy
ac:
	if p != 0 {
		goto ad
	}
	az = 0
	aA = k
	aB = x
	aC = l
	aD = w
	goto o
ab:
	cz = m.Env.PyObject_GetAttr(m, d, a3)
	a = m.M
	p = cz
	goto ac
ad:
	av = m.Env.PyNumber_Add(m, l, p)
	a = m.M
	if av == 0 {
		az = p
		aA = k
		aB = x
		aC = l
		aD = w
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	ab = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ab == 0 {
		ac = 0
		aE = ac
		ap = k
		aF = x
		aG = ac
		aH = ac
		aI = w
		aJ = av
		aK = ac
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = k
	j = ab
	goto b
X:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[52])))
	c = Fn3190(m, v, cD)
	a = m.M
	if c == 0 {
		y = 0
		L = v
		N = y
		O = y
		P = y
		Q = 341
		R = y
		S = y
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	if z == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	cE = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[54])))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if be == 0 {
		goto af
	}
	cG = m.T0[be].(func(*base.Module, int32, int32) int32)(m, d, bd)
	a = m.M
	g = cG
ag:
	A = 342
	B = 0
	if g != 0 {
		goto ah
	}
	al = B
	am = c
	an = c
	ao = A
	goto g
af:
	cH = m.Env.PyObject_GetAttr(m, d, bd)
	a = m.M
	g = cH
	goto ag
ah:
	cI = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[55])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bg == 0 {
		goto ai
	}
	cK = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	h = cK
aj:
	if h != 0 {
		goto ak
	}
	az = B
	aA = c
	aB = c
	aC = g
	aD = A
	goto o
ai:
	cL = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	h = cL
	goto aj
ak:
	cM = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[51])))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if bi == 0 {
		goto al
	}
	cO = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, d, bh)
	a = m.M
	e = cO
am:
	if e != 0 {
		goto an
	}
	E = B
	F = c
	G = c
	H = g
	I = 0
	J = A
	K = h
	goto c
al:
	cP = m.Env.PyObject_GetAttr(m, d, bh)
	a = m.M
	e = cP
	goto am
an:
	cQ = m.G5
	if e == cQ {
		cR = m.G1
		cS = m.G15
		cT = *(*int32)(unsafe.Add(a, uint32(cS)))
		m.Env.PyErr_SetString(m, cT, cR+62604)
		a = m.M
		cU = m.G5
		E = B
		F = c
		G = c
		H = g
		I = cU
		J = A
		K = h
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G16
	if cV != cW {
		goto ao
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if cX != 1 {
		goto ap
	}
	i = e
d:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = m.G12
	if cZ == c0 {
		goto aq
	}
	af = b + 68
	n = 0
	q = c
	ag = -2147483646
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ah = m.Env.PyObject_VectorcallDict(m, q, af, ag, i)
	a = m.M
	if n == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto E
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto G
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	if bA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bB {
		goto H
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bC
	if bC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if ah != 0 {
		goto ar
	}
	bD = m.G1
	Fn3199(m, bD+105863, 342, bD+2677)
	a = m.M
	U = 0
	V = c
	goto i
I:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = bo
	goto d
as:
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bm {
		i = ae
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if bn != 0 {
		i = ae
		goto d
	}
	bo = ae
	goto I
J:
	E = bl
	F = c
	G = c
	H = g
	I = e
	J = A
	K = h
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	cY = m.G16
	ae = Fn3226(m, cY, b+68, -2147483647, aw)
	a = m.M
	if ae != 0 {
		goto as
	}
	bl = aw
	goto J
ap:
	ad = m.Env.PyDict_Copy(m, e)
	a = m.M
	if ad == 0 {
		bl = B
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bj {
		i = ad
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	if bk == 0 {
		bo = ad
		goto I
	}
	i = ad
	goto d
aq:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bp + 1
at:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq + 1
au:
	ax = 3
	ay = b + 64
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		af = ay
		n = D
		q = C
		ag = ax
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		af = ay
		n = D
		q = C
		ag = ax
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = ay
	n = D
	q = C
	ag = ax
	goto q
ar:
	c1 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[56])))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if bF == 0 {
		goto av
	}
	c3 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, d, bE)
	a = m.M
	ai = c3
aw:
	if ai != 0 {
		goto ax
	}
	aj = 0
	L = ah
	N = c
	O = aj
	P = aj
	Q = 342
	R = aj
	S = aj
	goto n
av:
	c4 = m.Env.PyObject_GetAttr(m, d, bE)
	a = m.M
	ai = c4
	goto aw
ax:
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak == 0 {
		bH = ah
		bI = ai
		bJ = c
		bK = 0
		bL = 342
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = ah
	U = ak
	V = c
	goto i
}
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var r, s, bv, bw, bx, by, ar, as, l, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, n, W, aw, ax, ay, bE, az, bF, aA, bG, bH, o int32
	var X, bI, aB, bJ, aC, bK, bL, t, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, b5, aO, b6, y int32
	var Z, b7, aP, aa, aQ, aR, aS, aT, z, b8, aU, ab, ac, ad, b9, ca int32
	var ae, aV, cb, af, cc, cd, ce, aW, cf, cg, ch, ci, cj, ck, aX, cl int32
	var cm, cn, aY, co, cp, cq, cr, cs, ct, aZ, cu, cv, cw, cx, cy, cz int32
	var a0, cA, cB, a1, cC, A, cD, a2, a3, cE, cF, g, a4, e, a5, a6 int32
	var a7, a8, a9, h, i, j, ba, ag, bb, p, q, bc, bd, k, H, be int32
	var bf, B, I, cG, cH, cI, J, bg, bh, K, bi, bj, bk, C int32
	var cJ int64
	var cK, cL, u, v float64
	_, _ = br, cI
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto o
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 105715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124861, b)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn3457(m, bk+105698, 236, bk+4472)
	a = m.M
	C = 0
i:
	m.G0 = b + 80
	return C
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 105715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27635
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, I+124861, b+32)
	a = m.M
	goto g
E:
	B = r + 2
	goto e
F:
	B = r + 3
	goto e
j:
	as = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		n = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	n = w
q:
	W = 237
	aw = m.Env.PyObject_IsInstance(m, l, n)
	a = m.M
	if aw != -1 {
		goto H
	}
	h = n
	i = 0
	j = W
d:
	Fn3438(m, h)
	a = m.M
	Fn3438(m, i)
	a = m.M
	ba = m.G1
	Fn3457(m, ba+105698, j, ba+4472)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		k = ag
		goto k
	}
	p = bb
	q = ag
l:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		k = q
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		k = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = k
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = k
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = k
	goto i
r:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = U
	s = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if bv == 0 {
		B = r
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bw != 0 {
		goto L
	}
	B = r + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn3584(m, l3, ai, b+56, R, b+72, l2, D, bs+105715, R)
	a = m.M
	if bt < R {
		goto g
	}
	goto r
o:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto j
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn3584(m, l3, ai, b+56, O, b+72, l2, D, bn+105715, O)
	a = m.M
	if bo < O {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto r
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
L:
	bx = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if by == 0 {
		goto F
	}
	ar = r + 4
	if ar != 2 {
		r = ar
		s = s + 16
		goto K
	}
	goto j
s:
	a9 = 0
	h = a9
	i = a9
	j = 237
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G22
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn3476(m, V)
	a = m.M
	if av == 0 {
		goto s
	}
	n = av
	goto q
H:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if aw == 0 {
		goto u
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	o = bG
S:
	X = 0
	if o != 0 {
		goto T
	}
	h = X
	i = 0
	j = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[62])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 239
	if d != 0 {
		goto X
	}
	h = X
	i = 0
	j = G
	goto d
u:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[63])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		p = f
		q = F
		goto l
	}
	k = F
	goto k
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	o = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l, aB)
	a = m.M
	t = bK
aa:
	if t != 0 {
		goto ab
	}
	h = o
	i = 0
	j = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, l, aB)
	a = m.M
	t = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if o == t {
		goto U
	}
	goto u
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[62])))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		h = X
		i = d
		j = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G10
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G10
	if aM != bW {
		goto af
	}
	cK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G18
	if base.F64_le(cL, cK) == 0 {
		goto c
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		p = f
		q = e
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		p = f
		q = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = f
	q = e
	goto l
ac:
	bU = m.Env.PyObject_GetAttr(m, l, aK)
	a = m.M
	c = bU
	goto ad
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
	e = g
	goto a
y:
	cF = m.G17
	g = cF
	goto f
z:
	cE = m.G18
	if a3 < 1 {
		g = cE
		goto f
	}
	goto y
n:
	cD = m.G18
	if A == 0 {
		g = cD
		goto f
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
c:
	cC = m.G17
	e = cC
	goto a
b:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	h = c
	i = d
	j = G
	goto d
ae:
	b4 = m.G26
	if x != b4 {
		goto ai
	}
	b5 = m.G18
	if d == c {
		e = b5
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G26
	if aO != b6 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	b8 = m.G18
	if z == 0 {
		g = b8
		goto f
	}
	if z == 1 {
		goto am
	}
	aU = z<<2 + 8
	ab = z
	ac = d + aU
	ad = c + aU
an:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b9 - ca
	if uint32(ab) < 2 {
		A = ae
		goto n
	}
	aV = -4
	if ae == 0 {
		ab = ab + -1
		ac = ac + aV
		ad = ad + aV
		goto an
	}
	A = ae
	goto n
af:
	bY = m.G26
	if aM != bY {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ao
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G18
	if base.F64_le(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto c
	}
	e = b0
	goto a
ao:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto ap
	}
	b1 = m.G18
	if base.F64_le(u, float64(0)) == 0 {
		goto c
	}
	e = b1
	goto a
ap:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aq
	}
	if 1 < uint32(aN) {
		goto c
	}
	b2 = m.G18
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = b2
	goto a
aq:
	b3 = m.G18
	if aN == 0 {
		e = b3
		goto a
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b
am:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cA - cB
	goto n
ai:
	ch = m.G27
	if x != ch {
		goto ar
	}
	ci = m.G18
	if d == c {
		e = ci
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G27
	if cj != ck {
		goto b
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto A
	}
	h = c
	i = d
	j = G
	goto d
aj:
	cb = m.G10
	if aO != cb {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = m.G18
	if base.F64_ge(v, base.F64_convert_i32_s(cc*(1-af&3))) != 0 {
		e = cd
		goto a
	}
	goto c
ak:
	b7 = m.G18
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		g = b7
		goto f
	}
	if uint32(aa) < uint32(aQ) {
		goto y
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto al
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	ce = m.G18
	if base.F64_ge(v, float64(0)) == 0 {
		goto c
	}
	e = ce
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	cf = m.G18
	if 1 < uint32(aW) {
		e = cf
		goto a
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto b
au:
	if aW == 0 {
		goto c
	}
	cg = m.G18
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = cg
	goto a
A:
	cy = m.G17
	cz = m.G18
	if aX < 1 {
		goto av
	}
	a0 = cy
aw:
	e = a0
	goto a
ar:
	cm = m.G31
	if x != cm {
		goto ax
	}
	cn = m.G18
	if d == c {
		e = cn
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G31
	if aY != co {
		goto ay
	}
	cp = Fn3632(m, d, c)
	a = m.M
	e = cp
	goto a
ax:
	cs = m.G32
	if x != cs {
		goto b
	}
	ct = m.G18
	if d == c {
		e = ct
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G32
	if aZ != cu {
		goto az
	}
	cv = Fn3634(m, d, c)
	a = m.M
	e = cv
	goto a
ay:
	cq = m.G32
	if aY != cq {
		goto b
	}
	cr = Fn3633(m, d, c)
	a = m.M
	e = cr
	goto a
az:
	cw = m.G31
	if aZ != cw {
		goto b
	}
	cx = Fn3635(m, d, c)
	a = m.M
	e = cx
	goto a
av:
	a0 = cz
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn3641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var r, s, bv, bw, bx, by, ar, as, l, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, n, W, aw, ax, ay, bE, az, bF, aA, bG, bH, o int32
	var X, bI, aB, bJ, aC, bK, bL, t, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, b5, aO, b6, y int32
	var Z, aP, aa, aQ, b7, aR, aS, aT, z, b8, aU, ab, ac, ad, b9, ca int32
	var ae, aV, cb, af, cc, cd, ce, aW, cf, cg, ch, ci, cj, ck, cl, aX int32
	var cm, cn, co, aY, cp, cq, cr, cs, ct, cu, aZ, cv, cw, cx, cy, cz int32
	var cA, a0, cB, cC, a1, A, cD, a2, a3, cE, cF, g, a4, e, a5, a6 int32
	var a7, a8, a9, h, i, j, ba, ag, bb, p, q, bc, bd, k, H, be int32
	var bf, B, I, cG, cH, cI, J, bg, bh, K, bi, bj, bk, C int32
	var cJ int64
	var cK, cL, u, v float64
	_, _ = br, cI
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto o
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 105785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124861, b)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn3457(m, bk+105768, 246, bk+4472)
	a = m.M
	C = 0
i:
	m.G0 = b + 80
	return C
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 105785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27635
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, I+124861, b+32)
	a = m.M
	goto g
E:
	B = r + 2
	goto e
F:
	B = r + 3
	goto e
j:
	as = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[59])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		n = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	n = w
q:
	W = 247
	aw = m.Env.PyObject_IsInstance(m, l, n)
	a = m.M
	if aw != -1 {
		goto H
	}
	h = n
	i = 0
	j = W
d:
	Fn3438(m, h)
	a = m.M
	Fn3438(m, i)
	a = m.M
	ba = m.G1
	Fn3457(m, ba+105768, j, ba+4472)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		k = ag
		goto k
	}
	p = bb
	q = ag
l:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		k = q
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		k = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = k
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = k
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = k
	goto i
r:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = U
	s = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if bv == 0 {
		B = r
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bw != 0 {
		goto L
	}
	B = r + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn3584(m, l3, ai, b+56, R, b+72, l2, D, bs+105785, R)
	a = m.M
	if bt < R {
		goto g
	}
	goto r
o:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto j
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn3584(m, l3, ai, b+56, O, b+72, l2, D, bn+105785, O)
	a = m.M
	if bo < O {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto r
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
L:
	bx = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if by == 0 {
		goto F
	}
	ar = r + 4
	if ar != 2 {
		r = ar
		s = s + 16
		goto K
	}
	goto j
s:
	a9 = 0
	h = a9
	i = a9
	j = 247
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G22
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn3476(m, V)
	a = m.M
	if av == 0 {
		goto s
	}
	n = av
	goto q
H:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if aw == 0 {
		goto u
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	o = bG
S:
	X = 0
	if o != 0 {
		goto T
	}
	h = X
	i = 0
	j = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[62])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 249
	if d != 0 {
		goto X
	}
	h = X
	i = 0
	j = G
	goto d
u:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[63])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		p = f
		q = F
		goto l
	}
	k = F
	goto k
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	o = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[61])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l, aB)
	a = m.M
	t = bK
aa:
	if t != 0 {
		goto ab
	}
	h = o
	i = 0
	j = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, l, aB)
	a = m.M
	t = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if o == t {
		goto U
	}
	goto u
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[62])))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		h = X
		i = d
		j = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G10
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G10
	if aM != bW {
		goto af
	}
	cK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G18
	if base.F64_ge(cL, cK) == 0 {
		goto c
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		p = f
		q = e
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		p = f
		q = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = f
	q = e
	goto l
ac:
	bU = m.Env.PyObject_GetAttr(m, l, aK)
	a = m.M
	c = bU
	goto ad
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
	e = g
	goto a
y:
	cF = m.G17
	g = cF
	goto f
z:
	cE = m.G18
	if -1 < a3 {
		g = cE
		goto f
	}
	goto y
n:
	cD = m.G18
	if A == 0 {
		g = cD
		goto f
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
b:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	h = c
	i = d
	j = G
	goto d
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cB - cC
	goto n
aj:
	ci = m.G27
	if x != ci {
		goto ak
	}
	cj = m.G18
	if d == c {
		e = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G27
	if ck != cl {
		goto b
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto A
	}
	h = c
	i = d
	j = G
	goto d
c:
	ch = m.G17
	e = ch
	goto a
ae:
	b4 = m.G26
	if x != b4 {
		goto aj
	}
	b5 = m.G18
	if d == c {
		e = b5
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G26
	if aO != b6 {
		goto al
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto am
	}
	z = int32(uint32(y) >> 3)
an:
	b8 = m.G18
	if z == 0 {
		g = b8
		goto f
	}
	if z == 1 {
		goto ai
	}
	aU = z<<2 + 8
	ab = z
	ac = d + aU
	ad = c + aU
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b9 - ca
	if uint32(ab) < 2 {
		A = ae
		goto n
	}
	aV = -4
	if ae == 0 {
		ab = ab + -1
		ac = ac + aV
		ad = ad + aV
		goto ao
	}
	A = ae
	goto n
af:
	bY = m.G26
	if aM != bY {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ap
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G18
	if base.F64_ge(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto c
	}
	e = b0
	goto a
ap:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto aq
	}
	b1 = m.G18
	if base.F64_ge(u, float64(0)) == 0 {
		goto c
	}
	e = b1
	goto a
aq:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ar
	}
	b2 = m.G18
	if 1 < uint32(aN) {
		e = b2
		goto a
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto b
	}
	goto c
ar:
	if aN == 0 {
		goto c
	}
	b3 = m.G18
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = b3
	goto a
al:
	cb = m.G10
	if aO != cb {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = m.G18
	if base.F64_le(v, base.F64_convert_i32_s(cc*(1-af&3))) == 0 {
		goto c
	}
	e = cd
	goto a
am:
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		goto y
	}
	b7 = m.G18
	if uint32(aa) < uint32(aQ) {
		g = b7
		goto f
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto an
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	ce = m.G18
	if base.F64_le(v, float64(0)) == 0 {
		goto c
	}
	e = ce
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	if 1 < uint32(aW) {
		goto c
	}
	cf = m.G18
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		e = cf
		goto a
	}
	goto b
au:
	cg = m.G18
	if aW == 0 {
		e = cg
		goto a
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
A:
	cz = m.G17
	cA = m.G18
	if -1 < aX {
		goto av
	}
	a0 = cz
aw:
	e = a0
	goto a
ak:
	cn = m.G31
	if x != cn {
		goto ax
	}
	co = m.G18
	if d == c {
		e = co
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G31
	if aY != cp {
		goto ay
	}
	cq = Fn3642(m, d, c)
	a = m.M
	e = cq
	goto a
ax:
	ct = m.G32
	if x != ct {
		goto b
	}
	cu = m.G18
	if d == c {
		e = cu
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G32
	if aZ != cv {
		goto az
	}
	cw = Fn3644(m, d, c)
	a = m.M
	e = cw
	goto a
ay:
	cr = m.G32
	if aY != cr {
		goto b
	}
	cs = Fn3643(m, d, c)
	a = m.M
	e = cs
	goto a
az:
	cx = m.G31
	if aZ != cx {
		goto b
	}
	cy = Fn3645(m, d, c)
	a = m.M
	e = cy
	goto a
av:
	a0 = cA
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn3900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, an, bD, A, ao, T, ap, U, aq, bE, bF, V, ar, W, as int32
	var B, bG, bH, bI, bJ, bK, at, X, Y, au, bL, av, aw, Z, n, o int32
	var bM, bN, bO, bP, ax, bQ, aa, ab, ac, ay, bR, d, t, bS, ad, k int32
	var bT, az, ae, aA, af, aB, bU, ag, f, g, bV, aC, bW, aD, bX, bY int32
	var c, ah, bZ, b0, b1, aE, b2, b3, p, q, aF, aG, ai, aj, aH, aI int32
	var l, h, C, D, r, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS int32
	var aT, u, aU, aV, ak, aW, b4, aX, b5, b6, e, al, b7, aY, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, F, v, cj, ck, w, am, aZ int32
	var a0, a1, cl, cm, x, a2, a3, a4, cn, a5, a6, s, G, H, a7, I int32
	var a8, a9, ba, bb, bc, bd, J, be, bf, K, bg, bh, L, bi, bj, N int32
	var bk, bl, bm, i, j, bn, bo, bp, bq, br, bs, O, bt, bu, P, bv int32
	var bw, y, Q, co, cp, cq, R, bx, by, S, bz, bA, bB, z int32
	var cr int64
	_, _ = bI, cq
	bC = m.G0
	b = bC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	an = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto x
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto y
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 40943
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	bB = m.G1
	Fn3790(m, bB+40931, 179, bB+1905)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 40943
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, Q+124861, b+32)
	a = m.M
	goto c
I:
	y = n + 2
	goto a
J:
	y = n + 3
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		d = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d = bR
K:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ad = bS
L:
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	if k == 0 {
		goto M
	}
	bT = m.G5
	if k != bT {
		goto N
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if az != 0 {
		ad = az
		goto L
	}
	ae = 0
	ag = ae
	f = ae
	g = ae
O:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[66])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aD == 0 {
		goto P
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	c = bX
Q:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if c != 0 {
		goto R
	}
	bZ = m.G4
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn3789(m, t, b0)
	a = m.M
	if b1 != 0 {
		goto S
	}
	G = ah
	H = 182
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	I = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ag
	if I == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	bm = m.G1
	Fn3790(m, bm+40931, H, bm+1905)
	a = m.M
	i = G
	j = 0
g:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = j
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		z = j
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = j
	goto e
A:
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto T
	}
	X = l2
	Y = b + 56 + l2<<2
	au = at
U:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bL == 0 {
		y = X
		goto a
	}
	av = X + 1
	aw = au + -1
	if aw != 0 {
		X = av
		Y = Y + 4
		au = aw
		goto U
	}
	Z = av
T:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Z
	o = b + 56 + Z<<2
V:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM == 0 {
		y = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bN != 0 {
		goto W
	}
	y = n + 1
	goto a
F:
	bJ = m.G1
	bK = Fn3872(m, l3, ao, b+64, b+56, l2, A, bJ+40943)
	a = m.M
	if bK < 0 {
		goto c
	}
	goto A
x:
	if l2 != 2 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bE = m.G1
	bF = Fn3872(m, l3, ao, b+64, b+56, l2, A, bE+40943)
	a = m.M
	if bF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto y
W:
	bO = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bP == 0 {
		goto J
	}
	ax = n + 4
	if ax != 2 {
		n = ax
		o = o + 16
		goto V
	}
	goto f
N:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
ab:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ac:
	bU = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	ag = k
	f = af
	g = bU
	goto O
P:
	bY = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	c = bY
	goto Q
S:
	ak = m.G1
	Fn3790(m, ak+40931, 182, ak+1905)
	a = m.M
	Fn3791(m, t, b+92, b+84, b+88)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[67])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aX == 0 {
		goto ad
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	e = b5
ae:
	if e != 0 {
		goto af
	}
	G = ah
	H = 184
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G12
	if b2 == b3 {
		goto ah
	}
	l = c
	h = 0
	C = b + 68
	D = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	r = Fn3820(m, l, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if h == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if r != 0 {
		goto ai
	}
	G = aL
	H = 187
	goto i
ah:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ai = 3
	aj = b + 64
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = q
	h = p
	C = aj
	D = ai
	goto t
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ag
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	if E == aP {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	u = 0
	if g == u {
		i = u
		j = r
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		i = u
		j = r
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		i = u
		j = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = r
	goto g
ad:
	b6 = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	e = b6
	goto ae
af:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G27
	if al != b7 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
an:
	v = 185
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[68])))
	w = Fn3899(m, b+80, ck)
	a = m.M
	if w == 0 {
		s = v
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	x = Fn3820(m, cm, b+68, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if x == 0 {
		s = v
		goto b
	}
	a4 = 0
	cn = m.G5
	Fn3828(m, x, a4, a4, cn)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		s = v
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		s = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = v
b:
	G = e
	H = s
	goto i
al:
	b8 = m.G26
	if al != b8 {
		goto ao
	}
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = cb
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if F != 0 {
		goto an
	}
	s = 185
	goto b
ao:
	cc = m.G10
	if al == cc {
		cd = m.G10
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = cf
		goto E
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[69])))
	ci = m.Env.PyObject_Format(m, e, ch)
	a = m.M
	F = ci
	goto E
}
func Fn3901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, an, bD, A, ao, T, ap, U, aq, bE, bF, V, ar, W, as int32
	var B, bG, bH, bI, bJ, bK, at, X, Y, au, bL, av, aw, Z, n, o int32
	var bM, bN, bO, bP, ax, bQ, aa, ab, ac, ay, bR, d, t, bS, ad, k int32
	var bT, az, ae, aA, af, aB, bU, ag, f, g, bV, aC, bW, aD, bX, bY int32
	var c, ah, bZ, b0, b1, aE, b2, b3, p, q, aF, aG, ai, aj, aH, aI int32
	var l, h, C, D, r, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS int32
	var aT, u, aU, aV, ak, aW, b4, aX, b5, b6, e, al, b7, aY, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, F, v, cj, ck, w, am, aZ int32
	var a0, a1, cl, cm, x, a2, a3, a4, cn, a5, a6, s, G, H, a7, I int32
	var a8, a9, ba, bb, bc, bd, J, be, bf, K, bg, bh, L, bi, bj, N int32
	var bk, bl, bm, i, j, bn, bo, bp, bq, br, bs, O, bt, bu, P, bv int32
	var bw, y, Q, co, cp, cq, R, bx, by, S, bz, bA, bB, z int32
	var cr int64
	_, _ = bI, cq
	bC = m.G0
	b = bC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	an = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto x
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto y
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 41188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	bB = m.G1
	Fn3790(m, bB+41176, 190, bB+1905)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 41188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, Q+124861, b+32)
	a = m.M
	goto c
I:
	y = n + 2
	goto a
J:
	y = n + 3
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		d = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d = bR
K:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ad = bS
L:
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	if k == 0 {
		goto M
	}
	bT = m.G5
	if k != bT {
		goto N
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if az != 0 {
		ad = az
		goto L
	}
	ae = 0
	ag = ae
	f = ae
	g = ae
O:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[70])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aD == 0 {
		goto P
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	c = bX
Q:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if c != 0 {
		goto R
	}
	bZ = m.G4
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn3789(m, t, b0)
	a = m.M
	if b1 != 0 {
		goto S
	}
	G = ah
	H = 193
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	I = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ag
	if I == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	bm = m.G1
	Fn3790(m, bm+41176, H, bm+1905)
	a = m.M
	i = G
	j = 0
g:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = j
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		z = j
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = j
	goto e
A:
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto T
	}
	X = l2
	Y = b + 56 + l2<<2
	au = at
U:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bL == 0 {
		y = X
		goto a
	}
	av = X + 1
	aw = au + -1
	if aw != 0 {
		X = av
		Y = Y + 4
		au = aw
		goto U
	}
	Z = av
T:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Z
	o = b + 56 + Z<<2
V:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM == 0 {
		y = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bN != 0 {
		goto W
	}
	y = n + 1
	goto a
F:
	bJ = m.G1
	bK = Fn3872(m, l3, ao, b+64, b+56, l2, A, bJ+41188)
	a = m.M
	if bK < 0 {
		goto c
	}
	goto A
x:
	if l2 != 2 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bE = m.G1
	bF = Fn3872(m, l3, ao, b+64, b+56, l2, A, bE+41188)
	a = m.M
	if bF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto y
W:
	bO = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bP == 0 {
		goto J
	}
	ax = n + 4
	if ax != 2 {
		n = ax
		o = o + 16
		goto V
	}
	goto f
N:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
ab:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ac:
	bU = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	ag = k
	f = af
	g = bU
	goto O
P:
	bY = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	c = bY
	goto Q
S:
	ak = m.G1
	Fn3790(m, ak+41176, 193, ak+1905)
	a = m.M
	Fn3791(m, t, b+92, b+84, b+88)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[67])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aX == 0 {
		goto ad
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	e = b5
ae:
	if e != 0 {
		goto af
	}
	G = ah
	H = 195
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G12
	if b2 == b3 {
		goto ah
	}
	l = c
	h = 0
	C = b + 68
	D = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	r = Fn3820(m, l, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if h == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if r != 0 {
		goto ai
	}
	G = aL
	H = 198
	goto i
ah:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ai = 3
	aj = b + 64
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = q
	h = p
	C = aj
	D = ai
	goto t
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ag
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	if E == aP {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	u = 0
	if g == u {
		i = u
		j = r
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		i = u
		j = r
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		i = u
		j = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = r
	goto g
ad:
	b6 = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	e = b6
	goto ae
af:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G27
	if al != b7 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
an:
	v = 196
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[71])))
	w = Fn3899(m, b+80, ck)
	a = m.M
	if w == 0 {
		s = v
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	x = Fn3820(m, cm, b+68, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if x == 0 {
		s = v
		goto b
	}
	a4 = 0
	cn = m.G5
	Fn3828(m, x, a4, a4, cn)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		s = v
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		s = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = v
b:
	G = e
	H = s
	goto i
al:
	b8 = m.G26
	if al != b8 {
		goto ao
	}
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = cb
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if F != 0 {
		goto an
	}
	s = 196
	goto b
ao:
	cc = m.G10
	if al == cc {
		cd = m.G10
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = cf
		goto E
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[69])))
	ci = m.Env.PyObject_Format(m, e, ch)
	a = m.M
	F = ci
	goto E
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, bZ, b, b0, ag, ah, az, ai, b1, b2, p, R, b3, b4, b5, S int32
	var aA, f, b6, aB, b7, aC, b8, T, b9, ca, cb, aD, aE, cc, g, aF int32
	var cd, aG, ce, aH, cf, cg, c, aj, aI, aJ, aK, ch, ak, ci, D, aL int32
	var aM, cj, ck, cl, aN, h, cm, cn, al, am, aO, aP, aQ, aR, x, E int32
	var aS, aT, aU, j, aV, aW, aX, aY, aZ, co, cp, F, G, a0, a1, an int32
	var ao, a2, a3, k, q, U, V, a4, r, a5, a6, a7, a8, a9, W, H int32
	var X, ba, bb, e, bc, bd, be, ap, d, aq, l, ar, bf, cq, cr, i int32
	var bg, bh, bi, Y, bj, cs, ct, bk, bl, bm, bn, bo, bp, bq, cu, cv int32
	var I, J, br, bs, as, at, bt, bu, Z, s, n, aa, bv, y, bw, bx int32
	var by, bz, bA, ab, bB, bC, bD, bE, bF, bG, au, av, bH, bI, bJ, z int32
	var A, B, C, bK, K, aw, ac, ad, ae, bL, bM, bN, ax, L, N, O int32
	var P, bO, bP, t, u, v, w, bQ, bR, bS, bT, bU, bV, o, af, bW int32
	var bX, bY, Q int32
	var cw int64
	_, _ = b5, cb
	ay = 0
	bZ = m.G0
	b = bZ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	b0 = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	if l3 == ay {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto a
	}
	if ag == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 14756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 125320
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, T+124861, b)
	a = m.M
a:
	bY = m.G1
	Fn3936(m, bY+14728, 224, bY+2454)
	a = m.M
	Q = 0
c:
	m.G0 = b + 64
	return Q
r:
	if g != 0 {
		goto O
	}
	aF = m.G1
	Fn3936(m, aF+14728, 227, aF+2454)
	a = m.M
	o = 0
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		Q = o
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bW {
		Q = o
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bX
	if bX != 0 {
		Q = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	Q = o
	goto c
P:
	cc = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	g = cc
	goto r
Q:
	if p == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
e:
	b6 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[73])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aC == 0 {
		goto P
	}
	b8 = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	g = b8
	goto r
p:
	if l2 != 1 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	f = S
	goto e
q:
	ai = 0
	b1 = m.G1
	b2 = Fn4020(m, l3, l1+l2<<2, b+56, ai, b+52, l2, ag, b1+14756, ai)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b2 < ai {
		goto Q
	}
	if l2 != 0 {
		f = p
		goto e
	}
	if p != 0 {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 14756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 125320
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, R+124861, b+32)
	a = m.M
	goto a
M:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto q
O:
	cd = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[74])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aH == 0 {
		goto T
	}
	cf = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	c = cf
U:
	if c != 0 {
		goto V
	}
	aj = 0
	K = g
	aw = 227
	ac = aj
	ad = aj
	ae = aj
s:
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	bN = m.G1
	Fn3936(m, bN+14728, aw, bN+2454)
	a = m.M
	ax = 0
	if c == ax {
		t = ax
		u = ac
		v = ad
		w = ae
		goto f
	}
	L = ax
	N = ac
	O = ad
	P = ae
u:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		t = L
		u = N
		v = O
		w = P
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		t = L
		u = N
		v = O
		w = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = L
	u = N
	v = O
	w = P
f:
	if v == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if u == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	if w == 0 {
		o = t
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		o = t
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		o = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = t
	goto d
T:
	cg = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	c = cg
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aK = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[75])))
	ak = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[76])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ak, ci)
	a = m.M
	if D == 0 {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		h = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aL + 1
	h = D
w:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = m.G12
	if cm == cn {
		goto X
	}
	x = 0
	E = h
	aS = b + 60
	aT = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aU = 0
	j = Fn3935(m, E, aS, aT, aU)
	a = m.M
	if x == aU {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if j == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
Z:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co == cp {
		goto aa
	}
	k = 0
	q = c
	U = b + 60
	V = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	a4 = 0
	r = Fn3935(m, q, U, V, a4)
	a = m.M
	if k == a4 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	a9 = 229
	if r == 0 {
		bH = j
		bI = a9
		goto z
	}
	W = 0
	H = Fn4052(m, r, W, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == W {
		goto ab
	}
	if 1073741823 < X {
		goto A
	}
	ba = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bb = 0
	e = m.Env.PyList_New(m, bb)
	a = m.M
	if e != 0 {
		goto ac
	}
	z = H
	A = j
	B = bb
	C = 230
b:
	bK = m.G1
	Fn3936(m, bK+14728, C, bK+2454)
	a = m.M
	L = 0
	N = z
	O = A
	P = B
	goto u
z:
	bJ = 0
	z = bJ
	A = bH
	B = bJ
	C = bI
	goto b
j:
	bH = 0
	bI = 228
	goto z
W:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ad
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aM, ck)
	a = m.M
	if cl == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aN = Fn3943(m, ak)
	a = m.M
	if aN == 0 {
		goto j
	}
	h = aN
	goto w
X:
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	x = am
	E = al
	aS = b + 56
	aT = 2
	goto Y
aa:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a0 + 1
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ah:
	an = 2
	ao = b + 56
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		k = G
		q = F
		U = ao
		V = an
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		k = G
		q = F
		U = ao
		V = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = G
	q = F
	U = ao
	V = an
	goto k
m:
	z = d
	A = au
	B = e
	C = av
	goto b
ab:
	if 1073741823 < X {
		goto C
	}
	bG = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	z = 0
	A = j
	B = W
	C = a9
	goto b
ac:
	bc = 231
	bd = Fn4022(m, j, H)
	a = m.M
	if !(0 <= bd) {
		z = H
		A = j
		B = e
		C = bc
		goto b
	}
	ap = bd
	aq = H
	ar = j
	be = ap
	d = aq
	l = ar
ai:
	if be == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	i = m.Env.PyObject_VectorcallMethod(m, cr, b+56, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if i != 0 {
		goto al
	}
	au = l
	av = 232
	goto m
E:
	z = ab
	A = d
	B = e
	C = bc
	goto b
F:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
am:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
an:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G12
	if cu == cv {
		goto ao
	}
	Z = -2147483647
	s = c
	n = 0
	aa = b + 60
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	bv = 0
	y = Fn3935(m, s, aa, Z, bv)
	a = m.M
	if n == bv {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if y != 0 {
		goto ap
	}
	au = d
	av = 234
	goto m
aj:
	bk = m.Env.PyList_AsTuple(m, e)
	a = m.M
	if bk == 0 {
		goto aq
	}
	L = bk
	N = d
	O = l
	P = e
	goto u
al:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi <= Y {
		goto J
	}
	if Y <= bi>>1 {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y + 1
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cs+Y<<2))) = i
	goto F
J:
	ct = m.Env.PyList_Append(m, e, i)
	a = m.M
	if ct != -1 {
		goto F
	}
	K = i
	aw = 232
	ac = d
	ad = l
	ae = e
	goto s
aq:
	au = l
	av = 235
	goto m
ao:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = br + 1
as:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bs + 1
at:
	as = 2
	at = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		Z = as
		s = I
		n = J
		aa = at
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		Z = as
		s = I
		n = J
		aa = at
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = as
	s = I
	n = J
	aa = at
	goto n
ap:
	bA = 0
	ab = Fn4052(m, y, bA, bA)
	a = m.M
	if ab == 0 {
		K = y
		aw = 234
		ac = d
		ad = d
		ae = e
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bF = Fn4022(m, d, ab)
	a = m.M
	if 0 <= bF {
		ap = bF
		aq = ab
		ar = d
		be = ap
		d = aq
		l = ar
		goto ai
	}
	goto E
	goto E
}
func Fn5128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bx, b, ae, D, af, P, ag, Q, ah, by, bz, R, bA, bB, bC int32
	var bD, E, bE, bF, bG, bH, bI, ai, S, T, aj, bJ, ak, al, U, r int32
	var s, bK, bL, bM, bN, am, F, an, bO, bP, bQ, bR, bS, bT, ao, bU int32
	var c, bV, ap, bW, bX, g, V, bY, bZ, b0, aq, b1, b2, h, G, ar int32
	var b3, b4, W, X, as, at, au, av, t, z, aw, ax, k, ay, az, aA int32
	var aB, b5, aC, b6, aD, b7, b8, aE, aF, aG, aH, b9, aI, ca, aJ, cb int32
	var cc, l, cd, ce, aK, aL, aM, Y, cf, cg, ch, u, Z, ci, cj, d int32
	var A, aN, aO, ck, aP, cl, aQ, cm, cn, n, aR, aS, aT, co, aU, cp int32
	var aV, cq, cr, i, cs, aW, ct, aX, cu, cv, j, aY, cw, aZ, cx, a0 int32
	var cy, cz, a1, a2, a3, a4, a5, v, a6, a7, a8, a9, aa, ab, ac, o int32
	var p, w, q, ba, bb, bc, bd, be, bf, bg, e, f, bh, x, y, bi int32
	var bj, H, bk, bl, I, bm, bn, J, bo, bp, B, K, cA, cB, cC, L int32
	var bq, br, N, bs, bt, O, bu, bv, bw, C int32
	var cD, cE int64
	_, _, _, _ = bD, bG, bS, cC
	ad = 0
	bx = m.G0
	b = bx - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ae = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cE
	if l3 == ad {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto q
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto r
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 27755
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E + 27635
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, E+124861, b+16)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bw = m.G1
	Fn5020(m, bw+27700, 180, bw+1555)
	a = m.M
	C = 0
e:
	m.G0 = b + 128
	return C
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K + 27755
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K + 27635
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, K+124861, b+64)
	a = m.M
	goto b
I:
	B = r + 2
	goto c
J:
	B = r + 3
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if F != 0 {
		goto K
	}
	an = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an + 27755
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, an+109862, b+48)
	a = m.M
	goto b
s:
	ai = (2 - l2) & 3
	if ai == 0 {
		U = l2
		goto L
	}
	S = l2
	T = b + 112 + l2<<2
	aj = ai
M:
	bJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if bJ == 0 {
		B = S
		goto c
	}
	ak = S + 1
	al = aj + -1
	if al != 0 {
		S = ak
		T = T + 4
		aj = al
		goto M
	}
	U = ak
L:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = U
	s = b + 112 + U<<2
N:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if bK == 0 {
		B = r
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bL != 0 {
		goto O
	}
	B = r + 1
	goto c
F:
	bH = m.G1
	bI = Fn5123(m, l3, af, b+96, b+112, l2, D, bH+27755)
	a = m.M
	if bI < 0 {
		goto b
	}
	goto s
q:
	if l2 != 2 {
		goto H
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 27755
	bA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, R+109862, b)
	a = m.M
	goto b
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	by = m.G1
	bz = Fn5123(m, l3, af, b+96, b+112, l2, D, by+27755)
	a = m.M
	if bz < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto s
G:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	goto r
O:
	bM = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bM == 0 {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bN == 0 {
		goto J
	}
	am = r + 4
	if am != 2 {
		r = am
		s = s + 16
		goto N
	}
	goto j
K:
	bT = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[81])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if ap == 0 {
		goto R
	}
	bW = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	g = bW
S:
	V = 181
	if g != 0 {
		goto T
	}
	e = 0
	f = V
a:
	bh = m.G1
	Fn5020(m, bh+27700, f, bh+1555)
	a = m.M
	x = e
	y = 0
t:
	if x == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if J == 0 {
		C = y
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		C = y
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		C = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = y
	goto e
R:
	bX = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	g = bX
	goto S
T:
	bY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+87)))
	if bZ&16 == 0 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aq == 0 {
		goto u
	}
	b1 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, g, F)
	a = m.M
	h = b1
U:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto V
	}
	if 1073741823 < G {
		goto v
	}
	ar = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = m.G12
	if b3 == b4 {
		goto W
	}
	t = 0
	z = h
	aw = b + 100
	ax = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	k = Fn5014(m, z, aw, ax)
	a = m.M
	if t == 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	if k != 0 {
		goto Y
	}
	e = 0
	f = V
	goto a
u:
	b2 = m.Env.PyObject_GetAttr(m, g, F)
	a = m.M
	h = b2
	goto U
x:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	e = bf
	f = bg
	goto a
f:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	if o == 0 {
		e = p
		f = q
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		e = p
		f = q
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		e = p
		f = q
		goto a
	}
	be = o
	bf = p
	bg = q
	goto x
o:
	o = aa
	p = 0
	w = ab
	q = ac
	goto f
V:
	if 1073741823 < G {
		e = 0
		f = V
		goto a
	}
	a7 = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	a8 = 181
	a9 = 0
	if a7 != 0 {
		e = a9
		f = a8
		goto a
	}
	be = g
	bf = a9
	bg = a8
	goto x
W:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	t = X
	z = W
	aw = b + 96
	ax = 2
	goto X
Y:
	b5 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[81])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aD == 0 {
		goto ab
	}
	b7 = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, c, aC, k)
	a = m.M
	aE = b7
ac:
	aF = 0
	if aF <= aE {
		goto ad
	}
	aa = aF
	ab = k
	ac = 181
	goto o
ab:
	b8 = m.Env.PyObject_SetAttr(m, c, aC, k)
	a = m.M
	aE = b8
	goto ac
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[81])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aJ == 0 {
		goto ae
	}
	cb = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	l = cb
af:
	if l != 0 {
		goto ag
	}
	e = 0
	f = 182
	goto a
ae:
	cc = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	l = cc
	goto af
ag:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[82])))
	aK = m.Env.PyObject_IsInstance(m, l, ce)
	a = m.M
	if aK == -1 {
		aa = 0
		ab = l
		ac = 182
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if aK != 0 {
		goto ah
	}
	v = 0
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 <= 1073741823 {
		goto ai
	}
	x = v
	y = c
	goto t
ah:
	Y = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[84])))
	ch = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[85])))
	u = Fn5009(m, cg, b+96, 1, ch, 2)
	a = m.M
	if u == 0 {
		e = 0
		f = 184
		goto a
	}
	Z = 0
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[83])))
	d = Fn5010(m, u, cj)
	a = m.M
	if d == 0 {
		aa = Z
		ab = u
		ac = 184
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	if A == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	ck = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[86])))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aQ == 0 {
		goto aj
	}
	cm = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	n = cm
ak:
	if n != 0 {
		goto al
	}
	e = d
	f = 186
	goto a
aj:
	cn = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	n = cn
	goto ak
al:
	aR = m.Env.PyObject_IsInstance(m, n, d)
	a = m.M
	if aR == -1 {
		o = Z
		p = d
		w = n
		q = 186
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if aR == 0 {
		v = d
		goto g
	}
	co = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[81])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aV == 0 {
		goto am
	}
	cq = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	i = cq
an:
	if i != 0 {
		goto ao
	}
	e = d
	f = 187
	goto a
am:
	cr = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	i = cr
	goto an
ao:
	cs = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[86])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if aX == 0 {
		goto ap
	}
	cu = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, aW)
	a = m.M
	j = cu
aq:
	aY = 187
	if j == 0 {
		o = Z
		p = d
		w = i
		q = aY
		goto f
	}
	cw = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[87])))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cx)+76))
	if a0 == 0 {
		goto ar
	}
	cy = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, j, aZ, i)
	a = m.M
	a1 = cy
as:
	if 0 <= a1 {
		goto at
	}
	o = j
	p = d
	w = i
	q = aY
	goto f
ap:
	cv = m.Env.PyObject_GetAttr(m, c, aW)
	a = m.M
	j = cv
	goto aq
ar:
	cz = m.Env.PyObject_SetAttr(m, j, aZ, i)
	a = m.M
	a1 = cz
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		v = d
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		v = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = d
	goto g
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
	x = v
	y = c
	goto t
}
func Fn7635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, as, bO, A, at, Z, au, aa, av, bP, bQ, ab, aw, ac, ax int32
	var B, bR, bS, bT, bU, bV, ay, ad, ae, az, bW, aA, aB, af, k, l int32
	var bX, bY, bZ, b0, aC, aD, c, ag, t, b1, ah, g, b2, aE, ai, aF int32
	var aj, aG, b3, ak, n, o, aH, aI, aJ, p, aK, aL, aM, aN, al, am int32
	var b4, b5, d, e, aO, aP, b6, b7, b8, C, b9, ca, cb, aQ, q, aR int32
	var cc, cd, ce, aS, aT, cf, cg, D, an, aU, aV, aW, aX, aY, ao, aZ int32
	var u, ch, ci, r, a0, a1, a2, a3, a4, a5, E, a6, a7, a8, a9, F int32
	var ba, bb, bc, bd, be, bf, G, H, I, bg, J, K, L, N, bh, bi int32
	var ap, bj, bk, O, cj, ck, cl, bl, aq, cm, bm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, P, h, v, cy, cz, w, bn, bo, bp, cA int32
	var cB, x, bq, br, s, bs, bt, i, f, Q, bu, bv, R, bw, bx, S int32
	var by, bz, bA, bB, bC, ar, bD, T, U, bE, bF, j, V, bG, bH, y int32
	var W, cC, cD, cE, X, bI, bJ, Y, bK, bL, bM, z int32
	var cF int64
	_, _ = bT, cE
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	as = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	cF = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	if l3 == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto s
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto t
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 38207
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, B+124861, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	bM = m.G1
	Fn7487(m, bM+38176, 323, bM+1676)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 38207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 27635
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, W+124861, b+32)
	a = m.M
	goto c
J:
	y = k + 2
	goto b
K:
	y = k + 3
	goto b
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ah = b1
L:
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	if g == 0 {
		goto M
	}
	b2 = m.G5
	if g != b2 {
		goto N
	}
M:
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aE != 0 {
		ah = aE
		goto L
	}
	ai = 0
	ak = ai
	n = ai
	o = ai
O:
	aH = 325
	aI = 0
	aJ = m.Env.PyObject_Size(m, c)
	a = m.M
	if aJ == -1 {
		goto u
	}
	p = m.Env.PyLong_FromSsize_t(m, aJ)
	a = m.M
	if p == 0 {
		goto u
	}
	aK = 0
	aL = Fn7636(m, p, aD)
	a = m.M
	if aK <= aL {
		goto P
	}
	J = p
	K = aH
	L = aK
	N = 0
j:
	bh = J
	bi = 0
	ap = K
	bj = L
	bk = N
Q:
	Fn7470(m, bi)
	a = m.M
	Fn7470(m, bh)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	Fn7470(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	Fn7470(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = Fn7588(m, t, ck)
	a = m.M
	if cl == O {
		i = ap
		f = aI
		goto a
	}
	bl = m.G1
	Fn7487(m, bl+38176, ap, bl+1676)
	a = m.M
	Fn7586(m, t, b+92, b+88, b+84)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G27
	if aq != cm {
		goto R
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		h = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
	h = c
v:
	v = 332
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[90])))
	w = m.Env.PyUnicode_Concat(m, cz, h)
	a = m.M
	if w != 0 {
		goto S
	}
	i = v
	f = h
a:
	Fn7590(m, t, n, ak, o)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bC = m.G1
	Fn7487(m, bC+38176, i, bC+1676)
	a = m.M
	ar = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD == ar {
		j = ar
		goto o
	}
	T = bD
	U = ar
T:
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		j = U
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bF
	if bF != 0 {
		j = U
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = U
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		z = j
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		z = j
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	z = j
	goto e
w:
	ay = (2 - l2) & 3
	if ay == 0 {
		af = l2
		goto U
	}
	ad = l2
	ae = b + 64 + l2<<2
	az = ay
V:
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bW == 0 {
		y = ad
		goto b
	}
	aA = ad + 1
	aB = az + -1
	if aB != 0 {
		ad = aA
		ae = ae + 4
		az = aB
		goto V
	}
	af = aA
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = af
	l = b + 64 + af<<2
W:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if bX == 0 {
		y = k
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bY != 0 {
		goto X
	}
	y = k + 1
	goto b
G:
	bU = m.G1
	bV = Fn7579(m, l3, at, b+72, b+64, l2, A, bU+38207)
	a = m.M
	if bV < 0 {
		goto c
	}
	goto w
s:
	if l2 != 2 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto f
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	bP = m.G1
	bQ = Fn7579(m, l3, at, b+72, b+64, l2, A, bP+38207)
	a = m.M
	if bQ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
H:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto t
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bZ == 0 {
		goto J
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b0 == 0 {
		goto K
	}
	aC = k + 4
	if aC != 2 {
		k = aC
		l = l + 16
		goto W
	}
	goto f
N:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ad:
	b3 = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	ak = g
	n = aj
	o = b3
	goto O
g:
	bg = 0
	J = bg
	K = H
	L = I
	N = bg
	goto j
u:
	H = aH
	I = 0
	goto g
P:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aL == 0 {
		goto ae
	}
	al = 326
	am = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[91])))
	d = Fn7483(m, b5)
	a = m.M
	if d == am {
		H = al
		I = am
		goto g
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto af
	}
	J = 0
	K = 328
	L = am
	N = d
	goto j
h:
	J = G
	K = 328
	L = e
	N = d
	goto j
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ak
	if F == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	T = c
	U = c
	goto T
af:
	aO = 0
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[92])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[93])))
	b8 = m.Env.PyDict_SetItem(m, e, b6, b7)
	a = m.M
	if b8 < aO {
		G = aO
		goto h
	}
	C = 0
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[94])))
	cb = m.Env.PyDict_SetItem(m, e, ca, aD)
	a = m.M
	if cb < C {
		G = C
		goto h
	}
	aQ = m.Env.PyObject_Size(m, c)
	a = m.M
	if aQ == -1 {
		G = C
		goto h
	}
	q = m.Env.PyLong_FromSsize_t(m, aQ)
	a = m.M
	if q == 0 {
		G = C
		goto h
	}
	aR = 0
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[95])))
	ce = m.Env.PyDict_SetItem(m, e, cd, q)
	a = m.M
	if !(aR <= ce) {
		bh = aR
		bi = q
		ap = 328
		bj = e
		bk = d
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G12
	if cf == cg {
		goto ah
	}
	aY = -2147483646
	ao = 0
	aZ = b + 76
	u = d
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	r = Fn7484(m, u, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	Fn7470(m, ao)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	if r == a5 {
		H = al
		I = a2
		goto g
	}
	E = 0
	Fn7520(m, r, E, E, E)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	H = al
	I = E
	goto g
ah:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aU + 1
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	aY = 3
	ao = an
	aZ = b + 72
	u = D
	goto ai
R:
	cn = m.G26
	if aq != cn {
		goto al
	}
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = cq
D:
	if P == 0 {
		i = 332
		f = aI
		goto a
	}
	h = P
	goto v
al:
	cr = m.G10
	if aq == cr {
		cs = m.G10
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = cu
		goto D
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[97])))
	cx = m.Env.PyObject_Format(m, c, cw)
	a = m.M
	P = cx
	goto D
S:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	x = Fn7484(m, cB, b+76, -2147483647)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if x == 0 {
		i = v
		f = bp
		goto a
	}
	s = 0
	Fn7520(m, x, s, s, s)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bs {
		i = v
		f = s
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	if bt != 0 {
		i = v
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = v
	f = s
	goto a
}
func Fn8078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn7921(m, bM+108531, 234, bM+2740)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+124861, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[100])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[101])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[102])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 238
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn7921(m, bz+108531, p, bz+2740)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn8050(m, l3, ap, b+64, b+80, l2, F, bT+109833)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn8050(m, l3, ap, b+64, b+80, l2, F, bO+109833)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 238
	goto a
v:
	aC = Fn7926(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 238
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[103])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 239
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[100])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[101])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[104])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G12
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn7914(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[105])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 238
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 239
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn7926(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 239
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[105])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bg, b, bh, g, c, l, ak, bi, bj, n, al, o, p, q, am int32
	var an, r, s, ao, bk, ap, aq, bl, bm, t, ar, u, as, bn, at, bo int32
	var bp, bq, v, au, br, w, av, bs, x, aw, bt, y, ax, bu, z, ay int32
	var bv, A, az, bw, B, aA, bx, C, aB, by, D, aC, bz, E, aD, bA int32
	var F, aE, bB, G, aF, bC, H, aG, bD, I, aH, bE, J, aI, bF, K int32
	var aJ, bG, L, aK, bH, N, aL, bI, O, aM, bJ, P, aN, bK, Q, aO int32
	var bL, R, aP, bM, S, aQ, bN, T, aR, bO, U, aS, bP, V, aT, bQ int32
	var W, aU, bR, X, aV, bS, Y, aW, bT, Z, aX, bU, aa, aY, bV, ab int32
	var aZ, bW, ac, a0, a1, a2, ad, ae, bX, a3, a4, af, d, e, bY, bZ int32
	var b0, b1, a5, b2, a6, b3, b4, b5, b6, b7, ag, b8, b9, ca, cb, h int32
	var cc, cd, ce, cf, a7, cg, ah, i, a8, a9, ch, ba, f, j, ci, cj int32
	var ck, ai, k, bb, bc, bd, be, bf int32
	_, _, _, _ = b7, cb, ce, ck
	aj = 0
	bg = m.G0
	b = bg - 384
	m.G0 = b
	base.MemoryFill(m, b+240, aj, int32(140))
	bh = m.G1
	base.MemoryCopy(m, b+96, bh+893024, int32(144))
	if l3 == aj {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto g
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 125320
	cc = m.G15
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, h+124861, b+16)
	a = m.M
a:
	ai = 0
k:
	k = *(*int32)(unsafe.Add(a, uint32(b+240+ai)))
	if k == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	bd = ai + 4
	if bd != 140 {
		ai = bd
		goto k
	}
	be = m.G1
	Fn8325(m, be+70593, 1122, be+2515)
	a = m.M
	bf = 0
l:
	m.G0 = b + 384
	return bf
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j + 125320
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, j+124861, b+64)
	a = m.M
	goto a
m:
	f = d + 2
	goto b
n:
	f = d + 3
	goto b
o:
	cf = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < a7 {
		goto p
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = a7 + 1
p:
	ah = 0
q:
	i = *(*int32)(unsafe.Add(a, uint32(b+240+ah)))
	if i == 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ch = m.G5
	ba = ah + 4
	if ba != 140 {
		ah = ba
		goto q
	}
	bf = ch
	goto l
f:
	if l2 != 1 {
		goto j
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 70634
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, ag+109862, b)
	a = m.M
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+87)))
	if bj&4 == 0 {
		goto r
	}
	n = l2 << 2
	al = l1 + n
	o = b + 96 + n
	p = 0
s:
	q = p << 2
	am = *(*int32)(unsafe.Add(a, uint32(l3+16+q)))
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if an == 0 {
		goto t
	}
	r = b + 240 + n
	s = o + 4
	ao = an
u:
	bk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bk == am {
		goto v
	}
	ap = 4
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if aq != 0 {
		r = r + ap
		s = s + ap
		ao = aq
		goto u
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = 0
	bl = m.G1
	bm = Fn8453(m, am, b+96, o, b+380, bl+70634)
	a = m.M
	switch bm + 1 {
	case 0:
		goto a
	default:
	case 2:
		goto w
	}
h:
	at = p + 1
	if at != g {
		p = at
		goto s
	}
x:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if bq != 0 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = v
y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if br != 0 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = w
A:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if bs != 0 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = x
C:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if bt != 0 {
		goto E
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ax + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = y
E:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if bu != 0 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ay + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = z
G:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bv != 0 {
		goto I
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < az {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = az + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = A
I:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if bw != 0 {
		goto K
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aA + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = B
K:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if bx != 0 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = C
M:
	by = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if by != 0 {
		goto O
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = D
O:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bz != 0 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = E
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if bA != 0 {
		goto S
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = F
S:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bB != 0 {
		goto U
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = G
U:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if bC != 0 {
		goto W
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H
W:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if bD != 0 {
		goto Y
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = I
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bE != 0 {
		goto aa
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aI + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = J
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if bF != 0 {
		goto ac
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = K
ac:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bG != 0 {
		goto ae
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = L
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+316))
	if bH != 0 {
		goto ag
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = N
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if bI != 0 {
		goto ai
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aM + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = O
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+324))
	if bJ != 0 {
		goto ak
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aN + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = P
ak:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if bK != 0 {
		goto am
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = Q
am:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if bL != 0 {
		goto ao
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = R
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if bM != 0 {
		goto aq
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aQ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = S
aq:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+340))
	if bN != 0 {
		goto as
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aR + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = T
as:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if bO != 0 {
		goto au
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+104))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = U
au:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if bP != 0 {
		goto aw
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = V
aw:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if bQ != 0 {
		goto ay
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = W
ay:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if bR != 0 {
		goto aA
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = X
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+360))
	if bS != 0 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = Y
aC:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+364))
	if bT != 0 {
		goto aE
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = Z
aE:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bU != 0 {
		goto aG
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aY = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aY + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = aa
aG:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if bV != 0 {
		goto aI
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aZ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aZ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ab
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if bW != 0 {
		goto aK
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+136))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ac
aK:
	if 0 < l2 {
		goto c
	}
	a1 = (1 - l2) & 3
	if a1 == 0 {
		af = l2
		goto aM
	}
	a2 = a1
	ad = l2
	ae = b + 240 + l2<<2
aN:
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bX == 0 {
		f = ad
		goto b
	}
	a3 = ad + 1
	a4 = a2 + -1
	if a4 != 0 {
		a2 = a4
		ad = a3
		ae = ae + 4
		goto aN
	}
	af = a3
aM:
	if uint32(l2+2) < 3 {
		goto c
	}
	d = af
	e = b + 240 + af<<2
aO:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if bY == 0 {
		f = d
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bZ != 0 {
		goto aP
	}
	f = d + 1
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l
	goto g
r:
	bo = m.G1
	bp = Fn8455(m, l3, b+96, b+240, l2, g, bo+70634, 1)
	a = m.M
	if bp < 0 {
		goto a
	}
	goto x
w:
	u = *(*int32)(unsafe.Add(a, uint32(al+q)))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = as + 1
aR:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b+240+bn<<2))) = u
	goto h
v:
	t = *(*int32)(unsafe.Add(a, uint32(al+q)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ar + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	goto h
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if b2 != 0 {
		goto o
	}
	a6 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 70634
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, a6+109862, b+48)
	a = m.M
	goto a
aP:
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b0 == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if b1 == 0 {
		goto n
	}
	a5 = d + 4
	if a5 != 1 {
		d = a5
		e = e + 16
		goto aO
	}
	goto c
	goto c
}
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bB, b, aj, A, ak, O, al, P, am, Q, an, R, bC, bD, S int32
	var ao, T, ap, U, aq, B, bE, bF, bG, V, bH, bI, ar, as, W, X int32
	var bJ, Y, Z, o, p, bK, bL, bM, bN, at, bO, au, av, h, d, bP int32
	var aw, bQ, bR, e, aa, bS, bT, bU, bV, ax, ay, az, l, aA, bW, aB int32
	var bX, aC, bY, bZ, i, aD, v, ab, c, b0, b1, aE, b2, aF, b3, b4 int32
	var q, aG, aH, b5, aI, b6, b7, w, x, aJ, aK, ac, ad, aL, aM, j int32
	var n, C, D, aN, k, aO, aP, aQ, aR, aS, b8, aT, b9, aU, ca, cb int32
	var aV, E, aW, cc, aX, cd, aY, ce, cf, r, aZ, a0, cg, a1, ch, a2 int32
	var ci, a3, cj, ck, s, cl, cm, F, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, ae, bi, bj, bk, af, ag, ah, f, g, bl int32
	var t, u, bm, bn, G, bo, bp, H, bq, br, I, bs, bt, y, J, cn int32
	var co, cp, K, bu, bv, L, bw, bx, N, by, bz, bA, z int32
	var cq, cr int64
	_, _ = bG, cp
	ai = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aj = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == ai {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto r
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 56273
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, B+124861, b)
	a = m.M
f:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bA = m.G1
	Fn8325(m, bA+56239, 1787, bA+2515)
	a = m.M
	z = 0
g:
	m.G0 = b + 96
	return z
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 56273
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27635
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, J+124861, b+32)
	a = m.M
	goto e
I:
	y = p + 2
	goto c
J:
	y = p + 3
	goto c
K:
	y = l2 + X
	goto c
h:
	bO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[109])))
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aw == 0 {
		goto L
	}
	bQ = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	e = bQ
M:
	aa = 1789
	if e != 0 {
		goto N
	}
	f = 0
	g = aa
a:
	bl = m.G1
	Fn8325(m, bl+56239, g, bl+2515)
	a = m.M
	t = f
	u = 0
u:
	if t == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto m
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		z = u
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		z = u
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		z = u
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = u
	goto g
v:
	ar = 3
	as = l2 & ar
	if as == ar {
		Z = l2
		goto O
	}
	W = b + 80 + l2<<2
	X = 0
P:
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bJ == 0 {
		goto K
	}
	Y = X + 1
	if as^Y != 3 {
		W = W + 4
		X = Y
		goto P
	}
	Z = l2 + Y
O:
	if uint32(l2) < 3 {
		goto h
	}
	o = b + 80 + Z<<2
	p = Z
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		y = p
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto R
	}
	y = p + 1
	goto c
F:
	V = 0
	bH = m.G1
	bI = Fn8451(m, l3, ak, b+64, V, b+80, l2, A, bH+56273, V)
	a = m.M
	if bI < V {
		goto e
	}
	goto v
r:
	if l2 != 3 {
		goto H
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto h
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = 0
	bC = m.G1
	bD = Fn8451(m, l3, ak, b+64, R, b+80, l2, A, bC+56273, R)
	a = m.M
	if bD < R {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto v
t:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto s
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto t
R:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto J
	}
	at = p + 4
	if at != 3 {
		o = o + 16
		p = at
		goto Q
	}
	goto h
L:
	bR = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	e = bR
	goto M
N:
	bS = m.G18
	if e == bS {
		goto w
	}
	bT = m.G17
	if e == bT {
		goto w
	}
	bU = m.G5
	if e != bU {
		goto Y
	}
w:
	bV = m.G18
	az = base.B2i32(e == bV)
Z:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if az != 0 {
		goto aa
	}
	if 1073741823 < l {
		goto x
	}
	aA = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bW = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[109])))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aC == 0 {
		goto ab
	}
	bY = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, h, aB)
	a = m.M
	i = bY
ac:
	aD = 0
	if i == aD {
		f = aD
		g = aa
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	if v == 1073741823 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v == 0 {
		ab = i
		goto y
	}
	c = i
b:
	b0 = m.G5
	if c == b0 {
		goto d
	}
	b1 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[110])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aF == 0 {
		goto ad
	}
	b3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	q = b3
ae:
	if q != 0 {
		goto af
	}
	f = c
	g = 1790
	goto a
z:
	f = c
	g = 1793
	goto a
n:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	f = af
	g = ag
	goto a
ag:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto z
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	bk = 1793
	if bj != 0 {
		f = c
		g = bk
		goto a
	}
	af = c
	ag = bk
	ah = d
	goto n
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		f = ax
		g = aa
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	bh = 1789
	ae = 0
	if bg == ae {
		af = ae
		ag = bh
		ah = e
		goto n
	}
	f = ae
	g = bh
	goto a
Y:
	ax = 0
	ay = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ay < ax {
		goto ah
	}
	az = ay
	goto Z
y:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	c = ab
	goto b
aa:
	if 1073741823 < l {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
	if l == 1073741823 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		c = e
		goto b
	}
	ab = e
	goto y
ab:
	bZ = m.Env.PyObject_GetAttr(m, h, aB)
	a = m.M
	i = bZ
	goto ac
ai:
	if E <= 1073741823 {
		goto aj
	}
	f = c
	g = aS
	goto a
d:
	cc = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[111])))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aY == 0 {
		goto ak
	}
	ce = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, h, aX)
	a = m.M
	r = ce
al:
	if r != 0 {
		goto am
	}
	f = c
	g = 1792
	goto a
ad:
	b4 = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	q = b4
	goto ae
af:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	b5 = m.G5
	if q != b5 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
an:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G12
	if b6 == b7 {
		goto ao
	}
	j = 0
	n = c
	C = b + 68
	D = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aN = 0
	k = Fn8310(m, n, C, D, aN)
	a = m.M
	if j == aN {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto p
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	aS = 1791
	if k != 0 {
		goto ap
	}
	f = c
	g = aS
	goto a
ao:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ + 1
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aK + 1
ar:
	ac = 3
	ad = b + 64
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		j = x
		n = w
		C = ad
		D = ac
		goto o
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		j = x
		n = w
		C = ad
		D = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = x
	n = w
	C = ad
	D = ac
	goto o
ap:
	b8 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[110])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aU == 0 {
		goto as
	}
	ca = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, d, aT, k)
	a = m.M
	aV = ca
at:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if aV < 0 {
		goto ai
	}
	if 1073741823 < E {
		goto d
	}
	aW = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
as:
	cb = m.Env.PyObject_SetAttr(m, d, aT, k)
	a = m.M
	aV = cb
	goto at
ak:
	cf = m.Env.PyObject_GetAttr(m, h, aX)
	a = m.M
	r = cf
	goto al
am:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	cg = m.G5
	if r == cg {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 + 1
au:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[111])))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto av
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, h, a2)
	a = m.M
	s = cj
aw:
	if s == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	F = m.Env.PyObject_VectorcallMethod(m, cm, b+64, int32(-2147483645), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if F == 0 {
		goto z
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb <= 1073741823 {
		goto ax
	}
	t = c
	u = ba
	goto u
av:
	ck = m.Env.PyObject_GetAttr(m, h, a2)
	a = m.M
	s = ck
	goto aw
ax:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	t = c
	u = bc
	goto u
aj:
	bd = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	be = 1791
	if bd == 0 {
		af = c
		ag = be
		ah = k
		goto n
	}
	f = c
	g = be
	goto a
}
func Fn9079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ak, bL, G, al, T, am, U, an, bM, bN, V, ao, W, ap int32
	var H, bO, bP, bQ, bR, bS, aq, X, Y, ar, bT, as, at, Z, r, s int32
	var bU, bV, bW, bX, au, x, aa, c, av, bY, bZ, aw, ax, I, b0, ay int32
	var az, aA, aB, f, ab, e, g, b1, b2, aC, b3, ac, aD, ad, aE, ae int32
	var aF, af, aG, aH, b4, b5, b6, aI, aJ, aK, b7, ag, b8, y, aL, aM int32
	var b9, ca, cb, aN, k, cc, cd, ah, ai, aO, aP, aQ, aR, z, aS, t int32
	var aT, i, aU, aV, aW, aX, aY, aZ, ce, a0, a1, J, cf, cg, ch, a2 int32
	var a3, a4, a5, d, l, a6, a7, a8, ci, aj, cj, ck, a9, ba, bb, cl int32
	var cm, bc, cn, co, cp, u, bd, cq, cr, K, be, bf, bg, bh, bi, bj int32
	var cs, ct, bk, L, bl, cu, bm, cv, cw, cx, bn, N, bo, bp, n, o int32
	var j, h, p, bq, br, bs, bt, bu, bv, A, B, C, bw, v, w, D int32
	var bx, by, bz, bA, q, O, bB, bC, P, bD, bE, E, Q, cy, cz, cA int32
	var R, bF, bG, S, bH, bI, bJ, F int32
	var cB int64
	_, _ = bQ, cA
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ak = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cB = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
	}
	if G == 0 {
		goto r
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 56955
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27635
	bO = m.G15
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, H+124861, b)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bH {
		goto k
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bI
	if bI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bJ = m.G1
	Fn8765(m, bJ+56915, 2617, bJ+3787)
	a = m.M
	F = 0
h:
	m.G0 = b + 80
	return F
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 56955
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, Q+124861, b+32)
	a = m.M
	goto f
L:
	E = r + 2
	goto c
M:
	E = r + 3
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = 0
	c = m.Env.PyList_New(m, aa)
	a = m.M
	if c == aa {
		goto N
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bY = m.G14
	if av == bY {
		goto O
	}
	bZ = m.G13
	if av != bZ {
		goto P
	}
O:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		ax = 0
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aw + 1
	ax = 0
Q:
	aB = 0
	f = x
	ab = ax
R:
	e = 0
	g = aB
a:
	if ab != 0 {
		goto S
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = m.G14
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b1 != b2 {
		goto T
	}
	if aC <= g {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b3+g<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aD < 1073741824 {
		ae = ac
		aF = aD
		goto t
	}
	af = ac
u:
	d = af
	l = g + 1
U:
	if e == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	a8 = 2620
	ci = m.Env.PyObject_Size(m, d)
	a = m.M
	switch ci + 1 {
	case 0:
		n = c
		o = d
		j = f
		h = 0
		p = a8
		goto b
	default:
	case 2:
		goto V
	}
W:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = m.G14
	if cs != ct {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= L {
		goto v
	}
	if L <= bk>>1 {
		goto v
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L + 1
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cu+L<<2))) = d
	e = d
	g = l
	goto a
w:
	aq = (2 - l2) & 3
	if aq == 0 {
		Z = l2
		goto Z
	}
	X = l2
	Y = b + 72 + l2<<2
	ar = aq
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bT == 0 {
		E = X
		goto c
	}
	as = X + 1
	at = ar + -1
	if at != 0 {
		X = as
		Y = Y + 4
		ar = at
		goto aa
	}
	Z = as
Z:
	if uint32(l2+1) < 3 {
		goto i
	}
	r = Z
	s = b + 72 + Z<<2
ab:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if bU == 0 {
		E = r
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bV != 0 {
		goto ac
	}
	E = r + 1
	goto c
I:
	bR = m.G1
	bS = Fn8903(m, l3, al, b+56, b+72, l2, G, bR+56955)
	a = m.M
	if bS < 0 {
		goto f
	}
	goto w
r:
	if l2 != 2 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto i
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	bM = m.G1
	bN = Fn8903(m, l3, al, b+56, b+72, l2, G, bM+56955)
	a = m.M
	if bN < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto w
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto s
ac:
	bW = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bW == 0 {
		goto L
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bX == 0 {
		goto M
	}
	au = r + 4
	if au != 2 {
		r = au
		s = s + 16
		goto ab
	}
	goto i
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto m
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		F = q
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		F = q
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		F = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = q
	goto h
n:
	bx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bx {
		goto x
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = by
	if by != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if v == 0 {
		q = w
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bz {
		q = w
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bA
	if bA != 0 {
		q = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = w
	goto d
e:
	bw = m.G1
	Fn8765(m, bw+56915, C, bw+3787)
	a = m.M
	v = A
	w = 0
	D = B
	goto n
y:
	A = bu
	B = c
	C = bv
	goto e
b:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto o
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto o
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	A = o
	B = n
	C = p
	goto e
N:
	aA = m.G1
	Fn8765(m, aA+56915, 2618, aA+3787)
	a = m.M
	q = aa
	goto d
P:
	I = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if I == 0 {
		bu = 0
		bv = 2619
		goto y
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if ay != 0 {
		aB = -1
		f = I
		ab = ay
		goto R
	}
	az = 0
	n = c
	o = az
	j = I
	h = az
	p = 2619
	goto b
p:
	bu = e
	bv = 2624
	goto y
A:
	n = a2
	o = e
	j = a3
	h = a4
	p = a5
	goto b
j:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aK = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[115])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[116])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, b7, ag, b8)
	a = m.M
	if y == 0 {
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		k = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	k = y
C:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = m.G12
	if cc == cd {
		goto ai
	}
	z = k
	aS = -2147483647
	t = 0
	aT = b + 60
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	i = Fn8758(m, z, aT, aS)
	a = m.M
	if t == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if i == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	ce = m.Env.PyObject_Size(m, i)
	a = m.M
	switch ce + 1 {
	case 0:
		A = e
		B = i
		C = 2625
		goto e
	default:
	case 2:
		goto ak
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J != 0 {
		goto al
	}
	A = e
	B = i
	C = 2627
	goto e
S:
	aG = m.T0[ab].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aG != 0 {
		d = aG
		l = g
		goto U
	}
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto j
	}
	b4 = m.G25
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn8789(m, aH, b5)
	a = m.M
	if b6 != 0 {
		goto am
	}
	a2 = c
	a3 = f
	a4 = 0
	a5 = 2619
	goto A
t:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aF + 1
	af = ae
	goto u
T:
	if aC <= g {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+16+g<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aE {
		af = ad
		goto u
	}
	ae = ad
	aF = aE
	goto t
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ah:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto an
	}
	b9 = m.G22
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aM, ca)
	a = m.M
	if cb == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aN = Fn8768(m, ag)
	a = m.M
	if aN == 0 {
		goto p
	}
	k = aN
	goto C
ai:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aO + 1
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto F
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	z = ah
	aS = 2
	t = ai
	aT = b + 56
	goto aj
ak:
	a0 = 0
	a1 = Fn8897(m, i, a0, a0)
	a = m.M
	if a1 != 0 {
		v = e
		w = a1
		D = i
		goto n
	}
	A = e
	B = i
	C = 2626
	goto e
al:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[117])))
	ch = m.Env.PyDict_SetItem(m, J, cg, i)
	a = m.M
	if !(ch <= -1) {
		v = e
		w = J
		D = i
		goto n
	}
	a2 = i
	a3 = J
	a4 = 0
	a5 = 2627
	goto A
V:
	aj = 0
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[117])))
	a9 = m.Env.PySequence_Contains(m, d, ck)
	a = m.M
	if a9 < aj {
		n = c
		o = d
		j = f
		h = aj
		p = a8
		goto b
	}
	if a9 != 1 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = m.G16
	cm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[117])))
	if bb == cl {
		goto ar
	}
	cn = m.G35
	if bb != cn {
		goto as
	}
ar:
	co = Fn8924(m, d, bc)
	a = m.M
	u = co
at:
	bd = 2621
	if u != 0 {
		goto au
	}
	n = c
	o = d
	j = f
	h = c
	p = bd
	goto b
as:
	cp = m.Env.PyObject_GetItem(m, d, bc)
	a = m.M
	u = cp
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cr, b+56, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if K == 0 {
		n = c
		o = d
		j = f
		h = aj
		p = bd
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		e = d
		g = l
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		e = d
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	e = d
	g = l
	goto a
X:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bn = 0
	N = m.Env.PyObject_VectorcallMethod(m, cx, b+56, int32(-2147483646), bn)
	a = m.M
	if N != 0 {
		goto av
	}
	n = c
	o = d
	j = f
	h = bn
	p = 2623
	goto b
v:
	bm = 0
	cv = m.Env.PyList_Append(m, c, d)
	a = m.M
	if bm <= cv {
		e = d
		g = l
		goto a
	}
	n = c
	o = d
	j = f
	h = bm
	p = 2623
	goto b
av:
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		e = d
		g = l
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		e = d
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	e = d
	g = l
	goto a
}
func Fn9325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn9155(m, bM+107873, 1247, bM+2093)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+124861, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[124])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 1253
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn9155(m, bz+107873, p, bz+2093)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn9212(m, l3, ap, b+64, b+80, l2, F, bT+109833)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn9212(m, l3, ap, b+64, b+80, l2, F, bO+109833)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 1253
	goto a
v:
	aC = Fn9158(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 1253
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[125])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 1254
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[123])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[126])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G12
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn9148(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[127])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 1253
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 1254
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn9158(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 1254
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[127])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn9329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn9155(m, bM+109742, 1286, bM+2093)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+124861, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[124])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 1292
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn9155(m, bz+109742, p, bz+2093)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn9212(m, l3, ap, b+64, b+80, l2, F, bT+109833)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn9212(m, l3, ap, b+64, b+80, l2, F, bO+109833)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 1292
	goto a
v:
	aC = Fn9158(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 1292
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[125])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 1293
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[123])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[126])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G12
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn9148(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[127])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 1292
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 1293
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn9158(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 1293
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[127])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn9333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27635
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn9155(m, bM+109059, 1327, bM+2093)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+124861, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[124])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 1333
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn9155(m, bz+109059, p, bz+2093)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn9212(m, l3, ap, b+64, b+80, l2, F, bT+109833)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn9212(m, l3, ap, b+64, b+80, l2, F, bO+109833)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 1333
	goto a
v:
	aC = Fn9158(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 1333
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[125])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 1334
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[122])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[123])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[126])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G12
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn9148(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[127])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 1333
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 1334
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn9158(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 1334
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[127])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn10980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bL, d, W, F, X, bM, Y, Z, u, bN, bO, aa, ab, ac, ad, ae int32
	var b, H, af, ag, bP, I, bQ, v, ah, ai, bR, bS, bT, aj, f, bU int32
	var bV, bW, bX, J, K, ak, al, am, an, q, w, ao, ap, bY, bZ, aq int32
	var ar, as, at, au, av, aw, b0, L, b1, x, ax, ay, b2, b3, b4, az int32
	var aA, b5, b6, b7, aB, aC, aD, h, b8, b9, N, O, aE, aF, aG, aH int32
	var r, y, aI, aJ, aK, g, aL, aM, aN, aO, aP, e, aQ, ca, cb, cc int32
	var aR, cd, ce, cf, aS, cg, ch, ci, z, cj, ck, cl, cm, s, A, cn int32
	var co, P, Q, aT, aU, aV, aW, B, t, aX, aY, aZ, c, a0, a1, a2 int32
	var a3, a4, a5, cp, a6, a7, cq, a8, cr, cs, a9, ba, ct, bb, R, cu int32
	var bc, cv, cw, k, cx, bd, cy, be, cz, cA, bf, bg, bh, cB, bi, S int32
	var cC, bj, cD, cE, l, cF, bk, cG, bl, cH, cI, bm, bn, bo, cJ, bp int32
	var T, cK, bq, cL, cM, n, cN, br, cO, bs, cP, cQ, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, C, D, bD, bE, o, bF, cR, U, G, bG int32
	var i, j, bH, V, p, E, bI, bJ int32
	var bK int64
	_, _ = bN, b7
	bL = m.G0
	d = bL - 16
	m.G0 = d
	W = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[128])))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[129])))
	if X < 1 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bM != 16 {
		goto l
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[129]))) = Z
	u = *(*int32)(unsafe.Add(a, uint32(Y+1057828+Z<<2)+1108))
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(u))) = bK
	bN = m.Env.PyObject_Init(m, u, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	b = u
D:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
E:
	ag = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[130])))
	I = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[131])))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bP, I, bQ)
	a = m.M
	if v == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		f = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
	f = v
m:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV == 0 {
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G12
	if bW == bX {
		goto H
	}
	q = 0
	w = f
	ao = d + 8
	ap = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bZ
	aq = 0
	ar = Fn10902(m, w, ao, ap, aq)
	a = m.M
	if q == aq {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if ar != 0 {
		goto J
	}
	i = 36
	j = b
a:
	bH = m.G1
	Fn10905(m, bH+60819, i, bH+2645)
	a = m.M
	V = j
o:
	p = V
	E = 0
d:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	m.G0 = d + 16
	return E
l:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+152))
	aa = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if aa != 0 {
		b = aa
		goto D
	}
	ab = 35
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ab
		j = ac
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ab
	j = ae
	goto a
F:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto q
	}
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ai, bS)
	a = m.M
	if bT != 0 {
		goto K
	}
	i = 36
	j = b
	goto a
q:
	aj = Fn10908(m, I)
	a = m.M
	if aj != 0 {
		f = aj
		goto m
	}
	i = 36
	j = b
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G12
	if b8 == b9 {
		goto L
	}
	r = 0
	y = h
	aI = d + 8
	aJ = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	aK = 0
	g = Fn10902(m, y, aI, aJ, aK)
	a = m.M
	if r == aK {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	aP = 38
	if g == 0 {
		i = aP
		j = b
		goto a
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto c
	}
	aQ = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[133])))
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[134])))
	cc = m.Env.PyDict_SetItem(m, e, ca, cb)
	a = m.M
	if cc < 0 {
		goto c
	}
	aR = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[135])))
	ce = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[134])))
	cf = m.Env.PyDict_SetItem(m, e, cd, ce)
	a = m.M
	if cf < 0 {
		goto c
	}
	aS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[136])))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[134])))
	ci = m.Env.PyDict_SetItem(m, e, cg, ch)
	a = m.M
	if ci < 0 {
		goto c
	}
	z = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[137])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[139])))
	s = Fn10901(m, z+931904, cj, b, ck, cl, cm)
	a = m.M
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = e
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G12
	if cn == co {
		goto N
	}
	B = g
	t = 0
	aX = d + 8
	aY = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	aZ = 0
	c = Fn10902(m, B, aX, aY, aZ)
	a = m.M
	if t == aZ {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if c == 0 {
		i = aP
		j = b
		goto a
	}
	cp = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[140])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if a8 == 0 {
		goto P
	}
	cr = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, a7)
	a = m.M
	a9 = cr
Q:
	ba = 0
	if ba <= a9 {
		goto R
	}
	o = 42
b:
	bF = m.G1
	Fn10905(m, bF+60819, o, bF+2645)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cR
	G = ba
S:
	if 1073741823 < U {
		p = b
		E = G
		goto d
	}
	bG = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		p = b
		E = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = b
	E = G
	goto d
G:
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 56856
	b5 = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aA+62705, d)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aD = m.G1
	Fn10905(m, aD+60819, 36, aD+2645)
	a = m.M
	V = b
	goto o
H:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
U:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	q = K
	w = J
	ao = d + 4
	ap = 3
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	aw = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[130])))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[132])))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, L, b1)
	a = m.M
	if x == 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		h = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	h = x
	goto f
V:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto w
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, ay, b3)
	a = m.M
	if b4 != 0 {
		goto W
	}
	i = 38
	j = b
	goto a
w:
	az = Fn10908(m, L)
	a = m.M
	if az != 0 {
		h = az
		goto f
	}
	i = 38
	j = b
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
L:
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	r = O
	y = N
	aI = d + 4
	aJ = 2
	goto M
j:
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		o = D
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		o = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = D
	goto b
c:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if e == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bC = m.G1
	Fn10905(m, bC+60819, 38, bC+2645)
	a = m.M
	V = b
	goto o
N:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT + 1
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	B = P
	t = Q
	aX = d + 4
	aY = 2
	goto O
P:
	cs = m.Env.PyObject_SetAttr(m, c, a6, a7)
	a = m.M
	a9 = cs
	goto Q
R:
	ct = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[141])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if bc == 0 {
		goto ab
	}
	cv = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, R, bb)
	a = m.M
	k = cv
ac:
	if k != 0 {
		goto ad
	}
	o = 43
	goto b
ab:
	cw = m.Env.PyObject_GetAttr(m, R, bb)
	a = m.M
	k = cw
	goto ac
ad:
	cx = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[142])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if be == 0 {
		goto ae
	}
	cz = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, k)
	a = m.M
	bf = cz
af:
	if 0 <= bf {
		goto ag
	}
	C = k
	D = 43
	goto j
ae:
	cA = m.Env.PyObject_SetAttr(m, c, bd, k)
	a = m.M
	bf = cA
	goto af
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[143])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if bj == 0 {
		goto ah
	}
	cD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, S, bi)
	a = m.M
	l = cD
ai:
	if l != 0 {
		goto aj
	}
	o = 44
	goto b
ah:
	cE = m.Env.PyObject_GetAttr(m, S, bi)
	a = m.M
	l = cE
	goto ai
aj:
	cF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[143])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bl == 0 {
		goto ak
	}
	cH = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, l)
	a = m.M
	bm = cH
al:
	if 0 <= bm {
		goto am
	}
	C = l
	D = 44
	goto j
ak:
	cI = m.Env.PyObject_SetAttr(m, c, bk, l)
	a = m.M
	bm = cI
	goto al
am:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	cJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[144])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bq == 0 {
		goto an
	}
	cL = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, T, bp)
	a = m.M
	n = cL
ao:
	if n != 0 {
		goto ap
	}
	o = 45
	goto b
an:
	cM = m.Env.PyObject_GetAttr(m, T, bp)
	a = m.M
	n = cM
	goto ao
ap:
	cN = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[144])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if bs == 0 {
		goto aq
	}
	cP = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, n)
	a = m.M
	bt = cP
ar:
	if 0 <= bt {
		goto as
	}
	C = n
	D = 45
	goto j
aq:
	cQ = m.Env.PyObject_SetAttr(m, c, br, n)
	a = m.M
	bt = cQ
	goto ar
as:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bw <= 1073741823) {
		p = b
		E = c
		goto d
	}
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	U = bx
	G = c
	goto S
}
