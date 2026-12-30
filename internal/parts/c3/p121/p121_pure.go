//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p120"
	"unsafe"
)

func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aK, b, e, aL, z, A, F, aM, aN, h, t, aO, aP, aQ, u int32
	var G, f, H, aR, B, aS, o, I, v, aT, aU, aV, J, K, L, aW int32
	var aX, aY, N, c, aZ, O, a0, P, a1, a2, d, Q, R, w, a3, a4 int32
	var i, S, C, T, U, V, a5, W, a6, X, a7, a8, g, a9, Y, ba int32
	var Z, bb, bc, l, aa, ab, bd, be, D, E, ac, ad, ae, af, p, n int32
	var ag, ah, ai, x, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, j, k, aw, ax, ay, az, aA, aB, aC, q, y, aD, aE, aF, aG int32
	var aH, aI, aJ, r int32
	var bf int64
	_, _ = aQ, aV
	s = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == s {
		r = s
		goto c
	}
	aL = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 17828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+102398, b)
	a = m.M
b:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aJ = m.G1
	Fn359(m, aJ+17801, 832, aJ+2146)
	a = m.M
	r = s
c:
	m.G0 = b + 96
	return r
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		r = q
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = q
	goto c
a:
	aC = m.G1
	Fn359(m, aC+17801, 837, aC+2146)
	a = m.M
	q = 0
	goto d
f:
	aZ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[3])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if P == 0 {
		goto x
	}
	a1 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	d = a1
y:
	if d != 0 {
		goto z
	}
	Q = 0
	j = Q
	k = Q
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if k == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
A:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto B
	}
	aW = m.G17
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, L, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	N = Fn362(m, B)
	a = m.M
	if N == 0 {
		goto a
	}
	c = N
	goto f
C:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
i:
	H = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[1])))
	B = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[2])))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aR, B, aS)
	a = m.M
	if o == 0 {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		c = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	c = o
	goto f
l:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	f = u
	goto i
m:
	aM = m.G1
	aN = Fn490(m, l3, l1+l2<<2, b+64, e, b+60, l2, z, aM+17828, 1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < 0 {
		goto C
	}
	if l2 != 0 {
		f = h
		goto i
	}
	if h != 0 {
		f = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 17828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+102398, b+32)
	a = m.M
	goto b
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
x:
	a2 = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	d = a2
	goto y
z:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
F:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	i = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483647), w)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto j
	}
	C = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		U = C
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto j
	}
	U = T
G:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if i == 0 {
		j = 0
		k = w
		goto g
	}
	a5 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5])))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if X == 0 {
		goto H
	}
	a7 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	g = a7
I:
	if g == 0 {
		j = i
		k = w
		goto g
	}
	a9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if Z == 0 {
		goto J
	}
	bb = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, Y)
	a = m.M
	l = bb
K:
	if l != 0 {
		goto L
	}
	j = i
	k = g
	goto g
H:
	a8 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	g = a8
	goto I
J:
	bc = m.Env.PyObject_GetAttr(m, g, Y)
	a = m.M
	l = bc
	goto K
L:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G28
	if bd == be {
		goto M
	}
	p = c
	n = 0
	ag = b + 64 | 4
	ah = -2147483644
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ai = 0
	x = Fn345(m, p, ag, ah, ai)
	a = m.M
	if n == ai {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if x == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		q = at
		goto d
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	q = av
	goto d
M:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
O:
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = D
	n = E
	ag = b + 64
	ah = 5
	goto N
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a3, b, a4, L, N, ab, a5, a6, i, B, a7, a8, a9, C, ac int32
	var j, ad, D, ae, E, ba, bb, bc, af, ag, ah, bd, be, ai, aj, F int32
	var bf, ak, al, am, d, O, e, f, c, bg, bh, an, bi, P, ao, Q int32
	var ap, R, aq, S, ar, as, bj, bk, bl, at, au, av, aw, n, G, ax int32
	var ay, az, bm, T, bn, v, aA, aB, bo, bp, bq, aC, g, br, bs, U int32
	var V, aD, aE, aF, aG, aH, w, o, aI, p, aJ, aK, aL, aM, aN, H int32
	var aO, aP, aQ, aR, W, X, q, r, s, x, t, aS, aT, aU, aV, y int32
	var u, z, aW, bt, Y, I, Z, J, aX, k, l, aY, aZ, h, K, a0 int32
	var a1, a2, A int32
	var bu int64
	_, _ = a9, bc
	aa = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	a4 = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == aa {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 16832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 102944
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, E+102398, b)
	a = m.M
a:
	a2 = m.G1
	Fn956(m, a2+16813, 416, a2+2608)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		A = h
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		A = h
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		A = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = h
	goto c
z:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = m.G12
	if ah == bd {
		goto A
	}
	be = m.G29
	if ah != be {
		goto B
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		aj = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
	aj = 0
C:
	am = 0
	d = j
	O = aj
D:
	e = 0
	f = am
	c = D
f:
	if O != 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg != bh {
		goto F
	}
	if an <= f {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bi+f<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if ao < 1073741824 {
		R = P
		aq = ao
		goto m
	}
	S = P
n:
	n = S
	G = f + 1
G:
	if e == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	az = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[8])))
	T = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[9])))
	bn = *(*int32)(unsafe.Add(a, uint32(T)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bm, T, bn)
	a = m.M
	if v == 0 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		g = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aA + 1
	g = v
o:
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bs = m.G28
	if br == bs {
		goto I
	}
	aH = -2147483647
	w = g
	o = 0
	aI = b + 60
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	p = Fn966(m, w, aI, aH)
	a = m.M
	if o == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	aN = 424
	if p != 0 {
		goto K
	}
	W = 0
	X = aN
q:
	q = W
	r = n
	s = c
	x = d
	t = X
r:
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	if q == 0 {
		y = r
		u = s
		z = t
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		y = r
		u = s
		z = t
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		y = r
		u = s
		z = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	y = r
	u = s
	z = t
e:
	aW = m.G1
	Fn956(m, aW+16813, z, aW+2608)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = bt
	I = y
	Z = u
	J = 0
L:
	if 1073741823 < Y {
		k = I
		l = J
		goto i
	}
	aX = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aX
	if aX != 0 {
		k = I
		l = J
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	k = I
	l = J
i:
	if k == 0 {
		h = l
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		h = l
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto b
M:
	if i == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	ad = 0
	D = m.Env.PySet_New(m, ad)
	a = m.M
	if D != 0 {
		goto z
	}
	ae = m.G1
	Fn956(m, ae+16813, 422, ae+2608)
	a = m.M
	h = ad
	goto b
k:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	j = C
	goto j
l:
	a5 = m.G1
	a6 = Fn1096(m, l3, l1+l2<<2, b+56, b+52, l2, L, a5+16832)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto M
	}
	if l2 != 0 {
		j = i
		goto j
	}
	if i != 0 {
		j = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 16832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 102944
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+102398, b+32)
	a = m.M
	goto a
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto l
B:
	F = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if F == 0 {
		y = 0
		u = D
		z = 423
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+112))
	if ak != 0 {
		am = -1
		d = F
		O = ak
		goto D
	}
	al = 0
	q = al
	r = al
	s = D
	x = F
	t = 423
	goto r
P:
	W = 0
	X = 424
	goto q
d:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		k = e
		l = c
		goto i
	}
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	Y = aw
	I = e
	Z = c
	J = c
	goto L
E:
	ar = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ar != 0 {
		n = ar
		G = f
		goto G
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto d
	}
	bj = m.G30
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn981(m, as, bk)
	a = m.M
	if bl != 0 {
		goto Q
	}
	q = 0
	r = e
	s = c
	x = d
	t = 423
	goto r
m:
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
	S = R
	goto n
F:
	if an <= f {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		S = Q
		goto n
	}
	R = Q
	aq = ap
	goto m
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
u:
	goto P
H:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto R
	}
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aB, bp)
	a = m.M
	if bq == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aC = Fn959(m, T)
	a = m.M
	if aC == 0 {
		goto u
	}
	g = aC
	goto o
I:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
S:
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aE + 1
T:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aH = 2
	w = U
	o = V
	aI = b + 56
	goto J
K:
	H = Fn1118(m, c, p)
	a = m.M
	if H == 0 {
		W = p
		X = aN
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		e = n
		f = G
		c = H
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = n
		f = G
		c = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = n
	f = G
	c = H
	goto f
}
func Fn1691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, v, aJ, w, H, aK, aL, f, aM, I, aN, J, x, K, aO int32
	var L, aP, N, y, O, aQ, P, aR, Q, z, R, aS, S, aT, T, aU int32
	var d, aV, U, aW, V, aX, W, aY, i, l, aZ, a0, a1, X, Y, n int32
	var Z, aa, o, ab, ac, p, ad, ae, af, A, B, C, D, c, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ag, be, E, bf, j, ah int32
	var ai, bg, bh, bi, aj, g, h, ak, bj, al, bk, bl, F, bm, bn, am int32
	var bo, an, bp, bq, br, bs, G, ao, ap, aq, ar, as, at, au, av, q int32
	var aw, ax, ay, e, r, az, aA, s, aB, aC, t, aD, aE, u, aF, aG int32
	var k int32
	var aH, bt, bu int64
	_ = a1
	aI = m.G0
	b = aI - 80
	m.G0 = b
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	v = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	bt = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w <= -1 {
		goto a
	}
	if w == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	H = 0
	aK = m.G1
	aL = Fn1520(m, l3, l1+l2<<2, b+32, b+64, H, w, aK+50828)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL < H {
		goto t
	}
	if f != 0 {
		x = f
		goto u
	}
	aM = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < I {
		goto v
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	x = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K != 0 {
		y = K
		goto w
	}
	aO = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < L {
		goto x
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = L + 1
x:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	y = N
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O != 0 {
		z = O
		goto y
	}
	aQ = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < P {
		goto z
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = P + 1
z:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	z = Q
y:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		A = y
		B = x
		C = R
		D = z
		goto n
	}
	aS = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < S {
		goto A
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = S + 1
A:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	A = y
	B = x
	C = T
	D = z
n:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto B
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[13])))
	a4 = m.Env.PyDict_SetItem(m, c, a3, B)
	a = m.M
	if a4 < 0 {
		goto c
	}
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[14])))
	a7 = m.Env.PyDict_SetItem(m, c, a6, A)
	a = m.M
	if a7 < 0 {
		goto c
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[15])))
	ba = m.Env.PyDict_SetItem(m, c, a9, D)
	a = m.M
	if ba < 0 {
		goto c
	}
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
	bd = m.Env.PyDict_SetItem(m, c, bc, C)
	a = m.M
	if bd < 0 {
		goto c
	}
	ag = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[17])))
	E = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, be, E, bf)
	a = m.M
	if j == 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		g = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	g = j
o:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ak = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	al = b + 32 | 4
	bk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[20])))
	bl = m.G8
	F = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if bk != F {
		goto E
	}
	am = 24
F:
	bo = m.G8
	an = *(*int32)(unsafe.Add(a, uint32(bo+am)))
	if an == 0 {
		goto p
	}
	bp = m.G8
	bq = m.T0[an].(func(*base.Module, int32, int32, int32, int32) int32)(m, bp, al, -2147483645, 0)
	a = m.M
	G = bq
G:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if G == 0 {
		goto b
	}
	q = G
H:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		e = q
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = e
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		k = e
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		k = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
e:
	m.G0 = b + 80
	return k
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if n == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	af = m.G1
	Fn1309(m, af+50810, 1204, af+1774)
	a = m.M
	k = 0
	goto e
t:
	if f == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 50828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, l+102398, b)
	a = m.M
	goto a
l:
	if l2 != 0 {
		goto m
	}
	aU = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	if d < 1073741824 {
		goto I
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
J:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
K:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
r:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	A = i
	B = i
	C = i
	D = i
	goto n
L:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	if d == 1073741821 {
		goto r
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = d + 4
	goto r
M:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	if d < 1073741822 {
		goto L
	}
	goto K
I:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	if d != 1073741823 {
		goto M
	}
	goto J
B:
	ay = m.G1
	Fn1309(m, ay+50810, 1212, ay+1774)
	a = m.M
	e = 0
	goto d
b:
	av = m.G1
	Fn1309(m, av+50810, 1213, av+1774)
	a = m.M
	q = 0
	goto H
D:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
c:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	as = m.G1
	Fn1309(m, as+50810, 1212, as+1774)
	a = m.M
	e = 0
	goto d
C:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto N
	}
	bg = m.G17
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ai, bh)
	a = m.M
	if bi == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aj = Fn1312(m, E)
	a = m.M
	if aj == 0 {
		goto b
	}
	g = aj
	goto o
p:
	br = m.G8
	bs = m.Env.PyObject_VectorcallDict(m, br, al, int32(-2147483645), int32(0))
	a = m.M
	G = bs
	goto G
E:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if bm&8 == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)+28))
	am = bn
	goto F
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aQ, b, K, x, y, L, z, N, A, O, aR, aS, P, aT, Q int32
	var aU, R, B, S, aV, T, aW, U, C, aX, l, aY, aZ, a0, n, V int32
	var W, o, X, Y, p, Z, D, E, F, aa, a1, ab, a2, ac, G, a3 int32
	var ad, a4, ae, q, r, af, a5, a6, H, a7, h, ag, g, a8, ah, ai int32
	var aj, a9, ba, bb, s, ak, al, t, am, an, ao, ap, bc, bd, be, aq int32
	var d, bf, bg, I, J, ar, as, at, au, c, e, av, aw, bh, bi, f int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, i, u, aK int32
	var aL, v, aM, aN, w, aO, aP, j int32
	var bj, bk int64
	_, _, _ = a0, a8, bb
	k = 0
	aQ = m.G0
	b = aQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	K = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	if l3 == k {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 12515
	a8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ah = g + 4913
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto A
	}
	ai = 3
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto C
	}
	aj = g + 21592
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, g+102398, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ao = m.G1
	Fn1708(m, ao+12496, 101, ao+2326)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
q:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		j = i
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		j = i
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = i
	goto c
a:
	aJ = m.G1
	Fn1708(m, aJ+12496, 102, aJ+2326)
	a = m.M
	i = 0
	goto q
j:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = m.G28
	if bf == bg {
		goto E
	}
	c = 0
	e = d
	av = b + 80 | 4
	aw = -2147483645
F:
	bh = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bi = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[25])))
	if f == 0 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
H:
	ay = m.Env.PyObject_Vectorcall(m, e, av, aw, f)
	a = m.M
	if c == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if ay == 0 {
		goto a
	}
	i = ay
	goto q
I:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto J
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ap, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	aq = Fn1720(m, H)
	a = m.M
	if aq == 0 {
		goto a
	}
	d = aq
	goto j
d:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[23])))
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[24])))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a6, H, a7)
	a = m.M
	if h == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		d = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
	d = h
	goto j
m:
	switch l2 + -1 {
	case 0:
		D = 0
		E = k
		goto t
	case 1:
		Y = k
		goto u
	case 2:
		goto K
	default:
		goto x
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	aR = m.G1
	aS = Fn1806(m, l3, l1+l2<<2, b+80, b+64, l2, x, aR+12515)
	a = m.M
	if aS < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P != 0 {
		B = P
		goto L
	}
	aT = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Q {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q + 1
M:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	B = R
L:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S != 0 {
		C = S
		goto N
	}
	aV = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < T {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	C = U
N:
	if l2 != 0 {
		q = B
		r = C
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aX != 0 {
		q = B
		r = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 12515
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, l+102398, b+32)
	a = m.M
	goto e
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	goto n
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	goto o
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto p
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	if D != 0 {
		G = D
		goto T
	}
	a1 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ab {
		goto U
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ab + 1
U:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	G = ac
T:
	if E != 0 {
		q = G
		r = E
		goto d
	}
	a3 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ad {
		goto V
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ad + 1
V:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	q = G
	r = ae
	goto d
u:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	D = p
	E = Y
	goto t
K:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	Y = o
	goto u
y:
	ah = g + 5666
	goto z
A:
	ai = 1
	goto B
C:
	aj = g + 102944
	goto D
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
Y:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	c = J
	e = I
	av = b + 80
	aw = 4
	goto F
G:
	if c == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aR, b, aS, C, D, N, aT, aU, i, u, aV, aW, aX, v, O int32
	var l, aY, P, Q, R, w, aZ, a0, a1, S, T, U, a2, E, a3, n int32
	var V, W, a4, a5, a6, X, e, a7, a8, F, G, Y, Z, aa, ab, j int32
	var o, ac, ad, p, ae, af, ag, ah, H, ai, aj, a9, ak, al, am, an int32
	var ba, I, bb, q, ao, ap, bc, bd, be, aq, f, bf, bg, J, K, ar int32
	var as, at, au, r, av, k, aw, c, ax, ay, az, aA, bh, bi, bj, bk int32
	var aB, aC, aD, s, bl, bm, aE, aF, aG, aH, aI, aJ, aK, g, h, aL int32
	var x, y, z, A, aM, aN, d, B, aO, aP, aQ, t int32
	var bn int64
	_, _ = aX, a1
	L = 0
	aR = m.G0
	b = aR - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	aS = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == L {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 14090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 102944
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, w+102398, b)
	a = m.M
c:
	aQ = m.G1
	Fn1708(m, aQ+14071, 598, aQ+2326)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = d
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		t = d
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		t = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = d
	goto d
y:
	U = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a2, E, a3)
	a = m.M
	if n == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
	e = n
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a8 = m.G28
	if a7 == a8 {
		goto A
	}
	j = 0
	o = e
	ac = b + 60
	ad = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	p = Fn1714(m, o, ac, ad)
	a = m.M
	if j == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	H = 0
	if p != 0 {
		goto C
	}
	g = H
	h = 606
b:
	aL = m.G1
	Fn1708(m, aL+14071, h, aL+2326)
	a = m.M
	x = g
	y = 0
m:
	if x == 0 {
		d = y
		goto a
	}
	z = x
	A = y
D:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		d = A
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		d = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	d = A
	goto a
E:
	if i == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	aY = m.G8
	if l != aY {
		goto y
	}
	P = m.G23
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		d = P
		goto a
	}
	R = m.G23
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	d = R
	goto a
i:
	if l2 != 1 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	l = v
	goto f
j:
	aT = m.G1
	aU = Fn1806(m, l3, l1+l2<<2, b+56, b+52, l2, C, aT+14090)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU < 0 {
		goto E
	}
	if l2 != 0 {
		l = i
		goto f
	}
	if i != 0 {
		l = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 14090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 102944
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+102398, b+32)
	a = m.M
	goto c
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto j
n:
	g = 0
	h = 606
	goto b
z:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto H
	}
	a4 = m.G17
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, W, a5)
	a = m.M
	if a6 == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	X = Fn1720(m, E)
	a = m.M
	if X == 0 {
		goto n
	}
	e = X
	goto k
A:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
I:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
J:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	j = G
	o = F
	ac = b + 56
	ad = 2
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	a9 = m.G5
	if p != a9 {
		goto K
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		d = ak
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	d = am
	goto a
K:
	an = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[28])))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, ba, I, bb)
	a = m.M
	if q == 0 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
q:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = m.G28
	if bf == bg {
		goto M
	}
	r = f
	av = b + 60
	k = 0
	aw = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn1714(m, r, av, aw)
	a = m.M
	if k == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if c != 0 {
		goto O
	}
	g = 0
	h = 609
	goto b
L:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto s
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ap, bd)
	a = m.M
	if be != 0 {
		goto P
	}
	g = H
	h = 609
	goto b
s:
	aq = Fn1720(m, I)
	a = m.M
	if aq != 0 {
		f = aq
		goto q
	}
	g = H
	h = 609
	goto b
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
M:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar + 1
Q:
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = as + 1
R:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	r = J
	av = b + 56
	k = K
	aw = 2
	goto N
O:
	bh = m.G23
	if c == bh {
		goto u
	}
	bi = m.G24
	if c == bi {
		goto u
	}
	bj = m.G5
	if c != bj {
		goto S
	}
u:
	bk = m.G23
	aC = base.B2i32(c == bk)
T:
	if aC == 0 {
		goto h
	}
	aD = 0
	s = Fn1816(m, c, aD, aD)
	a = m.M
	if s != 0 {
		goto U
	}
	g = c
	h = 610
	goto b
S:
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aB {
		aC = aB
		goto T
	}
	g = c
	h = 610
	goto b
V:
	aJ = 0
	aK = Fn1816(m, c, aJ, aJ)
	a = m.M
	if aK != 0 {
		z = c
		A = aK
		goto D
	}
	g = c
	h = 613
	goto b
h:
	aG = m.G23
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		x = c
		y = aG
		goto m
	}
	aI = m.G23
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	x = c
	y = aI
	goto m
U:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+84))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if bm < 0 {
		goto V
	}
	goto h
	goto h
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, K, aM, q, L, A, N, B, O, C, aN, aO, D, P, E int32
	var Q, r, aP, aQ, aR, F, aS, aT, R, G, H, S, aU, T, U, I int32
	var i, j, aV, aW, aX, aY, V, e, d, W, X, Y, aZ, a0, c, Z int32
	var aa, ab, s, ac, a1, ad, ae, f, a2, a3, af, ag, ah, ai, g, aj int32
	var a4, k, a5, a6, a7, a8, a9, l, ak, al, am, an, ba, bb, ao, ap int32
	var aq, ar, as, n, at, au, av, aw, ax, ay, az, aA, J, aB, t, u int32
	var aC, aD, h, v, aE, aF, o, w, bc, bd, be, x, aG, aH, y, aI int32
	var aJ, aK, p int32
	var bf, z int64
	_, _, _ = aR, a2, be
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bf = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83513
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+102398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aK = m.G1
	Fn1902(m, aK+83480, 388, aK+1577)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 83513
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21592
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+102398, b+32)
	a = m.M
	goto c
x:
	o = i + 2
	goto a
y:
	o = i + 3
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
A:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		goto g
	}
	ab = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[32])))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[33])))
	if ac < 1 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a1 != 32 {
		goto n
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[33]))) = ae
	f = *(*int32)(unsafe.Add(a, uint32(ad+876036+ae<<2)+2760))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	a2 = m.Env.PyObject_Init(m, f, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
C:
	a4 = m.G2
	k = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	l = Fn2085(m, a5, a4+993, a6, g, a7, a8, a9)
	a = m.M
	if l == 0 {
		n = g
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ao == 0 {
		goto b
	}
	t = ao
	u = e
D:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		h = t
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		h = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = h
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		p = h
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = h
	goto e
s:
	R = (2 - l2) & 3
	if R == 0 {
		I = l2
		goto E
	}
	G = l2
	H = b + 72 + l2<<2
	S = R
F:
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if aU == 0 {
		o = G
		goto a
	}
	T = G + 1
	U = S + -1
	if U != 0 {
		G = T
		H = H + 4
		S = U
		goto F
	}
	I = T
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = I
	j = b + 72 + I<<2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	if aV == 0 {
		o = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aW != 0 {
		goto H
	}
	o = i + 1
	goto a
u:
	F = 0
	aS = m.G1
	aT = Fn2040(m, l3, L, b+56, F, b+72, l2, q, aS+83513, F)
	a = m.M
	if aT < F {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = 0
	aN = m.G1
	aO = Fn2040(m, l3, L, b+56, C, b+72, l2, q, aN+83513, C)
	a = m.M
	if aO < C {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
H:
	aX = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aX == 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aY == 0 {
		goto y
	}
	V = i + 4
	if V != 2 {
		i = V
		j = j + 16
		goto G
	}
	goto f
b:
	aA = m.G1
	Fn1902(m, aA+83480, 389, aA+1577)
	a = m.M
	J = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == J {
		h = J
		goto j
	}
	t = J
	u = aB
	goto D
g:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if c == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
i:
	at = m.G1
	Fn1902(m, at+26028, 389, at+1577)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto g
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+152))
	af = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if af != 0 {
		g = af
		goto B
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		n = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	n = ai
	goto i
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, c, aH, y, z, E, A, F, B, aI, aJ, G, aK, H, aL int32
	var I, d, J, aM, K, aN, L, e, N, aO, O, aP, P, f, Q, aQ int32
	var R, aR, S, g, T, aS, U, aT, V, h, aU, C, aV, D, aW, aX int32
	var aY, aZ, i, a0, a1, a2, W, j, a3, a4, a5, k, X, a6, a7, a8 int32
	var a9, ba, l, Y, Z, n, aa, ab, o, ac, ad, p, ae, af, q, ag int32
	var ah, r, ai, aj, s, ak, al, t, am, an, ao, bb, ap, bc, u, aq int32
	var ar, v, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, bd int32
	var aF, be, bf, w int32
	var x, bg, bh, bi, bj int64
	_, _, _, _ = aZ, a2, a5, ba
	aG = m.G0
	b = aG - 176
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	c = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	bg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bj
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + 70295
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i + 21592
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, i+102398, b+16)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if n == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if o == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if p == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if s == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if t == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ao = m.G1
	Fn2729(m, ao+70269, 1403, ao+2572)
	a = m.M
	w = 0
j:
	m.G0 = b + 176
	return w
y:
	bb = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ap {
		goto z
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = ap + 1
z:
	u = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if u == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if v == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	bd = m.G5
	if 1073741823 < aE {
		w = bd
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	be = m.G5
	if aF != 0 {
		w = be
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bf = m.G5
	w = bf
	goto j
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if l == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
m:
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if k != 0 {
		goto y
	}
	X = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X + 70295
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, X+94253, b+48)
	a = m.M
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j + 70295
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j + 21592
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, j+102398, b+64)
	a = m.M
	goto a
n:
	if l2 != 2 {
		goto x
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 70295
	aW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, D+94253, b)
	a = m.M
	goto a
o:
	B = 0
	aI = m.G1
	aJ = Fn2834(m, l3, l1+l2<<2, b+96, B, b+144, l2, y, aI+70295, B)
	a = m.M
	if aJ < B {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if G != 0 {
		d = G
		goto A
	}
	aK = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < H {
		goto B
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	d = I
A:
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if J != 0 {
		e = J
		goto C
	}
	aM = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < K {
		goto D
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = K + 1
D:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = L
	e = L
C:
	N = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if N != 0 {
		f = N
		goto E
	}
	aO = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < O {
		goto F
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = O + 1
F:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = P
	f = P
E:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Q != 0 {
		g = Q
		goto G
	}
	aQ = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < R {
		goto H
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = R + 1
H:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	g = S
G:
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if T != 0 {
		h = T
		goto I
	}
	aS = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < U {
		goto J
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = U + 1
J:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	h = V
I:
	if 2 <= uint32(l2) {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if aU == 0 {
		W = l2
		goto v
	}
	C = l2 + 1
	if C == 2 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+144+C<<2)))
	if aV != 0 {
		goto m
	}
	W = C
	goto v
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = A
	goto o
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < E {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = E + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	goto p
}
func Fn2969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aK, b, c, J, aL, p, K, y, L, z, N, aM, aN, A, O int32
	var B, P, q, aO, aP, aQ, aR, aS, Q, C, D, R, aT, S, T, E int32
	var f, g, aU, aV, aW, aX, U, V, aY, aZ, a0, F, a1, k, W, X int32
	var a2, a3, a4, Y, d, e, Z, aa, a5, a6, a7, G, a8, a9, ba, bb int32
	var bc, bd, ab, ac, be, bf, H, I, ad, ae, af, ag, ah, l, h, ai int32
	var aj, ak, al, am, an, ao, ap, i, j, aq, ar, as, at, au, av, aw int32
	var r, s, ax, ay, t, az, aA, aB, aC, n, u, bg, bh, bi, v, aD int32
	var aE, w, aF, aG, aH, aI, aJ, o int32
	var bj int64
	_, _ = aQ, bi
	x = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == x {
		o = x
		goto c
	}
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bj = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 38031
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+102398, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aJ = m.G1
	Fn2729(m, aJ+38005, 5063, aJ+2572)
	a = m.M
	o = x
c:
	m.G0 = b + 80
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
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
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 38031
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21592
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, u+102398, b+32)
	a = m.M
	goto d
z:
	n = f + 2
	goto b
A:
	n = f + 3
	goto b
f:
	V = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[48])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[49])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a0, F, a1)
	a = m.M
	if k == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
	d = k
o:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto C
	}
	Z = 0
	i = Z
	j = Z
p:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if j == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	aw = m.G1
	Fn2729(m, aw+38005, 5065, aw+2572)
	a = m.M
	r = 0
D:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aB {
		o = r
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		o = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = r
	goto c
r:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto E
	}
	C = l2
	D = b + 72 + l2<<2
	R = Q
F:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto F
	}
	E = S
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
G:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU == 0 {
		n = f
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aV != 0 {
		goto H
	}
	n = f + 1
	goto b
w:
	aR = m.G1
	aS = Fn2834(m, l3, K, b+56, c, b+72, l2, p, aR+38031, 1)
	a = m.M
	if aS < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aM = m.G1
	aN = Fn2834(m, l3, K, b+56, c, b+72, l2, p, aM+38031, 1)
	a = m.M
	if aN < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto m
H:
	aW = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aW == 0 {
		goto z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aX == 0 {
		goto A
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto G
	}
	goto f
B:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, X, a3)
	a = m.M
	if a4 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn2745(m, F)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto o
C:
	aa = 0
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[50])))
	a7 = m.Env.PyDict_SetItem(m, e, a6, aY)
	a = m.M
	if !(aa <= a7) {
		i = e
		j = aa
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+84))
	a9 = m.G33
	if G == a9 {
		goto s
	}
	if a8&536870912 != 0 {
		goto s
	}
	ba = m.G33
	bb = m.Env.PyType_IsSubtype(m, G, ba)
	a = m.M
	if bb == 0 {
		goto N
	}
s:
	bc = Fn2962(m, e, c)
	a = m.M
	ab = bc
O:
	ac = 0
	if ac <= ab {
		goto P
	}
	i = ac
	j = e
	goto p
N:
	bd = Fn2963(m, e, c)
	a = m.M
	ab = bd
	goto O
P:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = m.G28
	if be == bf {
		goto Q
	}
	ah = b + 60
	l = d
	h = 0
	ai = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = m.Env.PyObject_VectorcallDict(m, l, ah, ai, e)
	a = m.M
	if h == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if aj != 0 {
		r = aj
		goto D
	}
	goto a
Q:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ah = b + 56
	l = H
	h = I
	ai = 2
	goto R
}
func Fn3409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aW, b, aX, A, B, P, aY, aZ, h, s, a0, a1, a2, t, Q int32
	var f, a3, R, a4, S, a5, u, a6, a7, a8, T, U, a9, d, V, W int32
	var ba, C, bb, n, X, Y, bc, bd, be, Z, i, aa, ab, ac, ad, ae int32
	var af, bf, D, ag, bg, bh, o, bi, ah, bj, ai, bk, bl, c, aj, ak int32
	var bm, bn, E, v, al, F, am, an, ao, ap, aq, ar, bo, bp, g, bq int32
	var br, G, H, as, at, au, av, p, I, aw, ax, l, ay, az, aA, aB int32
	var aC, bs, aD, bt, bu, aE, aF, aG, aH, aI, J, aJ, aK, aL, K, L int32
	var aM, N, aN, w, j, k, x, y, aO, aP, aQ, q, aR, aS, e, z int32
	var aT, aU, aV, r int32
	var bv int64
	_, _ = a2, a8
	O = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	aX = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	if l3 == O {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 102944
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+102398, b)
	a = m.M
a:
	aV = m.G1
	Fn3161(m, aV+47117, 1792, aV+811)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	V = 1799
	if d != 0 {
		goto v
	}
	N = 0
l:
	aN = 0
	w = N
	j = aN
	k = aN
	x = V
	y = 0
d:
	Fn3129(m, w)
	a = m.M
	Fn3129(m, y)
	a = m.M
	aO = m.G1
	Fn3161(m, aO+47117, x, aO+811)
	a = m.M
	if j == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	q = 0
	if k == q {
		e = q
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		e = q
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		e = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		r = e
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		r = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = e
	goto c
w:
	a9 = m.Env.PyObject_GetAttr(m, f, R)
	a = m.M
	d = a9
	goto k
x:
	if h == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	a3 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[52])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if S == 0 {
		goto w
	}
	a5 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, f, R)
	a = m.M
	d = a5
	goto k
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	f = t
	goto f
j:
	aY = m.G1
	aZ = Fn3268(m, l3, l1+l2<<2, b+56, b+52, l2, A, aY+47552)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < 0 {
		goto x
	}
	if l2 != 0 {
		f = h
		goto f
	}
	if h != 0 {
		f = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 47552
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 102944
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, s+102398, b+32)
	a = m.M
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
v:
	W = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[53])))
	C = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[54])))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, ba, C, bb)
	a = m.M
	if n == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		i = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
	i = n
m:
	aa = 0
	ab = Fn3343(m, d, i)
	a = m.M
	if aa <= ab {
		goto B
	}
	w = d
	j = 0
	k = aa
	x = V
	y = i
	goto d
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto C
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, Y, bd)
	a = m.M
	if be == 0 {
		N = d
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	Z = Fn3164(m, C)
	a = m.M
	if Z == 0 {
		N = d
		goto l
	}
	i = Z
	goto m
B:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if ab == 0 {
		goto D
	}
	bf = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[55])))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		o = D
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[55])))
	o = bh
E:
	bi = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[56])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ai == 0 {
		goto F
	}
	bk = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, f, ah)
	a = m.M
	c = bk
G:
	aj = 1801
	if c == 0 {
		aL = aj
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = 0
	v = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), E)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto g
	}
	F = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		an = F
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto g
	}
	an = am
I:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if v == 0 {
		K = E
		L = aj
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	ar = 1802
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[58])))
	g = Fn3143(m, bp)
	a = m.M
	if g == 0 {
		K = E
		L = ar
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	br = m.G28
	if bq == br {
		goto J
	}
	p = g
	I = 0
	aw = b + 60
	ax = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	l = Fn3151(m, p, aw, ax, 0)
	a = m.M
	Fn3129(m, I)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if l == 0 {
		aL = ar
		goto p
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[59])))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[60])))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if aD == 0 {
		goto L
	}
	bt = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, l, aC, aB)
	a = m.M
	aE = bt
M:
	aF = 0
	if aF <= aE {
		goto N
	}
	aJ = aF
	aK = 1803
O:
	w = aJ
	j = o
	k = l
	x = aK
	y = 0
	goto d
h:
	aM = 0
	w = K
	j = o
	k = aM
	x = L
	y = aM
	goto d
p:
	K = 0
	L = aL
	goto h
N:
	J = 0
	Fn3198(m, l, J, J)
	a = m.M
	aJ = J
	aK = 1804
	goto O
D:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		e = aG
		goto b
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	e = aI
	goto b
F:
	bl = m.Env.PyObject_GetAttr(m, f, ah)
	a = m.M
	c = bl
	goto G
J:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
Q:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	p = G
	I = H
	aw = b + 56
	ax = 2
	goto K
L:
	bu = m.Env.PyObject_SetAttr(m, l, aC, aB)
	a = m.M
	aE = bu
	goto M
}
func Fn3884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aJ, b, L, o, N, x, O, y, P, z, Q, aK, R, aL, A int32
	var S, B, T, C, U, p, aM, aN, aO, aP, V, aQ, W, X, D, E int32
	var aR, F, G, d, e, aS, aT, aU, aV, Y, Z, aW, aX, f, aY, H int32
	var aZ, h, aa, ab, a0, a1, a2, ac, c, ad, a3, a4, i, ae, af, a5 int32
	var a6, I, J, ag, ah, ai, aj, j, ak, g, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, k, q, aw, ax, r, ay, az, s, aA, aB, l int32
	var t, a7, a8, a9, u, aC, aD, v, aE, aF, w, aG, aH, aI, n int32
	var ba, bb int64
	_, _ = aO, a9
	K = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == K {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 50468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+102398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aI = m.G1
	Fn3701(m, aI+50454, 595, aI+2189)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 50468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, t+102398, b+32)
	a = m.M
	goto c
x:
	l = e + 2
	goto b
y:
	l = e + 3
	goto b
z:
	l = l2 + E
	goto b
f:
	Z = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[63])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aY, H, aZ)
	a = m.M
	if h == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		c = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	c = h
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	i = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483645), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if i == 0 {
		goto C
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G28
	if a5 == a6 {
		goto D
	}
	j = c
	ak = b + 68
	g = 0
	al = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	am = Fn3687(m, j, ak, al)
	a = m.M
	if g == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if am == 0 {
		goto a
	}
	k = am
F:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		n = k
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		n = k
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = k
	goto e
s:
	W = 3
	X = l2 & W
	if X == W {
		G = l2
		goto G
	}
	D = b + 80 + l2<<2
	E = 0
H:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR == 0 {
		goto z
	}
	F = E + 1
	if X^F != 3 {
		D = D + 4
		E = F
		goto H
	}
	G = l2 + F
G:
	if uint32(l2) < 3 {
		goto f
	}
	d = b + 80 + G<<2
	e = G
I:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS == 0 {
		l = e
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aT != 0 {
		goto J
	}
	l = e + 1
	goto b
u:
	aP = m.G1
	V = 0
	aQ = Fn3786(m, l3, N, b+64, b+80, l2, o, aP+50468, V)
	a = m.M
	if aQ < V {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aK = m.G1
	R = 0
	aL = Fn3786(m, l3, N, b+64, b+80, l2, o, aK+50468, R)
	a = m.M
	if aL < R {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
J:
	aU = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aU == 0 {
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aV == 0 {
		goto y
	}
	Y = e + 4
	if Y != 3 {
		d = d + 16
		e = Y
		goto I
	}
	goto f
a:
	av = m.G1
	Fn3701(m, av+50454, 603, av+2189)
	a = m.M
	k = 0
	goto F
A:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto Q
	}
	a0 = m.G17
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ab, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ac = Fn3704(m, H)
	a = m.M
	if ac == 0 {
		goto a
	}
	c = ac
	goto o
C:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	j = I
	ak = b + 64
	g = J
	al = 2
	goto E
}
func Fn4187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aG, b, G, w, x, H, y, I, z, J, aH, aI, K, aJ, L int32
	var aK, N, l, aL, A, aM, n, O, B, C, P, D, Q, aN, R, aO int32
	var S, i, aP, T, U, aQ, aR, aS, g, aT, V, j, f, aU, W, aV int32
	var aW, c, X, aX, aY, k, Y, E, Z, aa, ab, aZ, ac, a0, ad, a1 int32
	var a2, e, a3, ae, a4, af, a5, a6, d, o, ag, ah, a7, a8, ai, aj int32
	var F, ak, al, am, an, ao, p, ap, aq, ar, h, as, at, au, av, aw int32
	var ax, ay, q, a9, ba, bb, r, az, aA, s, aB, aC, t, aD, aE, aF int32
	var u int32
	var bc, bd int64
	_, _, _ = aP, aS, bb
	v = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == v {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 9858
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21592
	aP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	T = i + 4913
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 2 {
		goto y
	}
	U = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, i+102398, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aF = m.G1
	Fn4131(m, aF+9790, 69, aF+1148)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 9858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, q+102398, b+32)
	a = m.M
	goto d
a:
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if W == 0 {
		goto A
	}
	aV = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	c = aV
B:
	if c == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto h
	}
	E = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		aa = E
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
D:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if k == 0 {
		goto q
	}
	aZ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[68])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ad == 0 {
		goto E
	}
	a1 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	e = a1
F:
	if e == 0 {
		goto b
	}
	a3 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[70])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if af == 0 {
		goto G
	}
	a5 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	d = a5
H:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto I
	}
	if 1073741823 < o {
		goto r
	}
	ag = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ai = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	F = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		al = F
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
K:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if ai == 0 {
		goto b
	}
	p = ai
L:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		h = p
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		h = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = p
j:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if j == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		u = h
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		u = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = h
	goto g
l:
	switch l2 + -2 {
	case 0:
		B = v
		goto t
	case 1:
		goto M
	default:
		goto v
	}
m:
	aH = m.G1
	aI = Fn4171(m, l3, l1+l2<<2, b+64, b+80, l2, w, aH+9858)
	a = m.M
	if aI < 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K != 0 {
		l = K
		goto N
	}
	aJ = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < L {
		goto O
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = L + 1
O:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	l = N
N:
	if 1 < uint32(l2) {
		g = l
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aL == 0 {
		ay = l2
		goto p
	}
	A = l2 + 1
	if A == 2 {
		g = l
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+A<<2)))
	if aM == 0 {
		ay = A
		goto p
	}
	g = l
	goto a
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto m
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto n
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto o
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		g = B
		goto a
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto U
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
U:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	g = S
	goto a
M:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	B = n
	goto t
w:
	T = i + 5666
	goto x
y:
	U = 2
	goto z
A:
	aW = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	c = aW
	goto B
q:
	ar = m.G1
	Fn4131(m, ar+9790, 70, ar+1148)
	a = m.M
	h = 0
	goto j
E:
	a2 = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	e = a2
	goto F
b:
	ao = m.G1
	Fn4131(m, ao+9790, 71, ao+1148)
	a = m.M
	p = 0
	goto L
G:
	a6 = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	d = a6
	goto H
I:
	if 1073741823 < o {
		goto b
	}
	an = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn4977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, p, J, y, K, z, L, aM, aN, A, N, B, O int32
	var q, aO, aP, aQ, aR, aS, P, C, D, Q, aT, R, S, E, e, f int32
	var aU, aV, aW, aX, T, U, aY, g, aZ, F, a0, j, V, W, a1, a2 int32
	var a3, X, d, a4, Y, a5, Z, a6, a7, c, r, aa, ab, ac, a8, a9 int32
	var k, ad, ae, ba, bb, G, H, af, ag, ah, ai, h, aj, l, ak, s int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var i, t, aB, aC, u, aD, aE, n, v, bc, bd, be, w, aF, aG, x int32
	var aH, aI, aJ, o int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 59774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+102398, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aJ = m.G1
	Fn4841(m, aJ+59760, 547, aJ+890)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 59774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+102398, b+32)
	a = m.M
	goto c
y:
	n = e + 2
	goto b
z:
	n = e + 3
	goto b
f:
	U = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, F, a0)
	a = m.M
	if j == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	d = j
l:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[76])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto B
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = a6
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto D
	}
	if 1073741823 < r {
		goto m
	}
	aa = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483647), ac)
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
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if k == 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G28
	if ba == bb {
		goto G
	}
	h = 0
	aj = b + 68
	l = c
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	s = Fn4847(m, l, aj, ak)
	a = m.M
	if h == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		goto r
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		o = i
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		o = i
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		o = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = i
	goto e
s:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto I
	}
	C = l2
	D = b + 56 + l2<<2
	Q = P
J:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto J
	}
	E = R
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
K:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		n = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto L
	}
	n = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn4920(m, l3, J, b+64, b+56, l2, p, aR+59774)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aM = m.G1
	aN = Fn4920(m, l3, J, b+64, b+56, l2, p, aM+59774)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
L:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto K
	}
	goto f
a:
	aA = m.G1
	Fn4841(m, aA+59760, 548, aA+890)
	a = m.M
	i = 0
	goto r
A:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto Q
	}
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, W, a2)
	a = m.M
	if a3 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	X = Fn4865(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	d = X
	goto l
B:
	a7 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = a7
	goto C
t:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	az = c
	goto t
D:
	if 1073741823 < r {
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		az = d
		goto t
	}
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	h = H
	aj = b + 64
	l = G
	ak = 3
	goto H
}
func Fn4979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, p, J, y, K, z, L, aM, aN, A, N, B, O int32
	var q, aO, aP, aQ, aR, aS, P, C, D, Q, aT, R, S, E, e, f int32
	var aU, aV, aW, aX, T, U, aY, g, aZ, F, a0, j, V, W, a1, a2 int32
	var a3, X, d, a4, Y, a5, Z, a6, a7, c, r, aa, ab, ac, a8, a9 int32
	var k, ad, ae, ba, bb, G, H, af, ag, ah, ai, h, aj, l, ak, s int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var i, t, aB, aC, u, aD, aE, n, v, bc, bd, be, w, aF, aG, x int32
	var aH, aI, aJ, o int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 59774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21592
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, q+102398, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aJ = m.G1
	Fn4841(m, aJ+59760, 552, aJ+890)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 59774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21592
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+102398, b+32)
	a = m.M
	goto c
y:
	n = e + 2
	goto b
z:
	n = e + 3
	goto b
f:
	U = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[74])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[75])))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, F, a0)
	a = m.M
	if j == 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	d = j
l:
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[78])))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Z == 0 {
		goto B
	}
	a6 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	c = a6
C:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto D
	}
	if 1073741823 < r {
		goto m
	}
	aa = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
E:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	k = m.Env.PyObject_VectorcallMethod(m, a9, b+64, int32(-2147483647), ac)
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
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if k == 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G28
	if ba == bb {
		goto G
	}
	h = 0
	aj = b + 68
	l = c
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	s = Fn4847(m, l, aj, ak)
	a = m.M
	if h == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if s == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		i = at
		goto r
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	i = av
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		o = i
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		o = i
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		o = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = i
	goto e
s:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto I
	}
	C = l2
	D = b + 56 + l2<<2
	Q = P
J:
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if aT == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto J
	}
	E = R
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
K:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		n = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto L
	}
	n = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn4920(m, l3, J, b+64, b+56, l2, p, aR+59774)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto s
j:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aM = m.G1
	aN = Fn4920(m, l3, J, b+64, b+56, l2, p, aM+59774)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto k
L:
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aW == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aX == 0 {
		goto z
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto K
	}
	goto f
a:
	aA = m.G1
	Fn4841(m, aA+59760, 553, aA+890)
	a = m.M
	i = 0
	goto r
A:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto Q
	}
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, W, a2)
	a = m.M
	if a3 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	X = Fn4865(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	d = X
	goto l
B:
	a7 = m.Env.PyObject_GetAttr(m, d, Y)
	a = m.M
	c = a7
	goto C
t:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	az = c
	goto t
D:
	if 1073741823 < r {
		goto a
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		az = d
		goto t
	}
	goto a
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
S:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto u
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	h = H
	aj = b + 64
	l = G
	ak = 3
	goto H
}
func Fn5007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, aI, b, aJ, u, v, B, aK, aL, k, o, aM, aN, aO, p, C int32
	var c, aP, D, aQ, E, aR, q, aS, aT, aU, F, G, aV, d, H, aW int32
	var aX, aY, aZ, I, J, K, L, N, O, P, Q, a0, w, a1, l, R int32
	var S, a2, a3, a4, T, U, V, W, h, a5, X, a6, Y, a7, a8, e int32
	var r, Z, aa, a9, ba, s, ab, x, ac, ad, ae, af, ag, bb, ah, bc int32
	var ai, bd, be, f, aj, ak, al, bf, bg, t, am, y, an, ao, ap, aq int32
	var ar, bh, as, bi, at, bj, bk, bl, bm, au, av, aw, ax, ay, az, g int32
	var aA, aB, aC, aD, aE, z, i, j, aF, aG, aH, n int32
	var bn int64
	_, _ = aO, aU
	A = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	aJ = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == A {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 102944
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+102398, b)
	a = m.M
b:
	aH = m.G1
	Fn4841(m, aH+53150, 801, aH+890)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
k:
	H = 805
	if d == 0 {
		g = H
		goto a
	}
	aW = m.G23
	if d == aW {
		goto l
	}
	aX = m.G24
	if d == aX {
		goto l
	}
	aY = m.G5
	if d != aY {
		goto u
	}
l:
	aZ = m.G23
	J = base.B2i32(d == aZ)
v:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if J == 0 {
		goto w
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		i = c
		j = N
		goto c
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	i = c
	j = P
c:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		n = j
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		n = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = j
	goto d
x:
	aV = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = aV
	goto k
y:
	if k == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	aP = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[80])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if E == 0 {
		goto x
	}
	aR = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = aR
	goto k
i:
	if l2 != 1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto e
j:
	aK = m.G1
	aL = Fn4920(m, l3, l1+l2<<2, b+56, b+52, l2, u, aK+53166)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < 0 {
		goto y
	}
	if l2 != 0 {
		c = k
		goto e
	}
	if k != 0 {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 53166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, o+102398, b+32)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
n:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4841(m, aD+53150, aC, aD+890)
	a = m.M
	z = 0
	if aE == z {
		n = z
		goto d
	}
	i = aE
	j = z
	goto c
a:
	aA = m.G1
	Fn4841(m, aA+53150, g, aA+890)
	a = m.M
	i = c
	j = 0
	goto c
f:
	a5 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[82])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if Y == 0 {
		goto B
	}
	a7 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	e = a7
C:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto D
	}
	if 1073741823 < r {
		goto o
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto g
	}
	x = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		ad = x
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac
F:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if s != 0 {
		goto G
	}
	g = 807
	goto a
H:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		g = H
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	W = 805
	if V != 0 {
		g = W
		goto a
	}
	aB = d
	aC = W
	goto n
u:
	I = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if I < 0 {
		goto H
	}
	J = I
	goto v
w:
	Q = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[74])))
	w = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[81])))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a0, w, a1)
	a = m.M
	if l == 0 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		h = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	h = l
	goto f
I:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto p
	}
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, S, a3)
	a = m.M
	if a4 != 0 {
		goto J
	}
	g = 807
	goto a
p:
	T = Fn4865(m, w)
	a = m.M
	if T != 0 {
		h = T
		goto f
	}
	g = 807
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
B:
	a8 = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	e = a8
	goto C
D:
	if r <= 1073741823 {
		goto K
	}
	g = 807
	goto a
G:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[84])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ai == 0 {
		goto L
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	f = bd
M:
	aj = 808
	if f == 0 {
		g = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
N:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483647), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto h
	}
	y = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		ao = y
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto h
	}
	ao = an
O:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if t == 0 {
		g = aj
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bh = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[84])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bi)+76))
	if at == 0 {
		goto P
	}
	bj = m.G5
	bk = m.T0[at].(func(*base.Module, int32, int32, int32) int32)(m, c, as, bj)
	a = m.M
	au = bk
Q:
	if 0 <= au {
		goto R
	}
	g = 809
	goto a
L:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	f = be
	goto M
P:
	bl = m.G5
	bm = m.Env.PyObject_SetAttr(m, c, as, bl)
	a = m.M
	au = bm
	goto Q
R:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		i = c
		j = av
		goto c
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	i = c
	j = ax
	goto c
K:
	ay = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	az = 807
	if ay == 0 {
		aB = h
		aC = az
		goto n
	}
	g = az
	goto a
}
func Fn5554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, b, g, l, H, n, o, h, p, q, r, i, s, t, I int32
	var j, e, c, u, J, v, w, x, y, k, z, A, d, B, C, D int32
	var E, f int32
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, H)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	f = E
	goto a
b:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		f = d
		goto a
	}
	D = e
	E = d
	goto d
f:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		D = b
		E = i
		goto d
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, J, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
e:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, G, e, c, int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		d = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto c
}
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, a4, b, g, a5, a6, Y, a7, a8, a9, ba, Z, J, bb, aa, bc int32
	var bd, c, K, ab, o, ac, be, bf, l, ad, ae, af, ag, ah, ai, aj int32
	var bg, bh, ak, al, am, an, e, p, i, L, ao, bi, ap, bj, aq, bk int32
	var bl, f, ar, as, q, N, at, au, bm, O, av, y, aw, ax, n, ay int32
	var az, bn, bo, j, aA, aB, bp, P, bq, Q, aC, aD, z, aE, aF, k int32
	var aG, h, aH, aI, br, bs, bt, bu, bv, bw, bx, by, bz, r, aJ, aK int32
	var aL, aM, aN, aO, R, aP, aQ, aR, S, aS, aT, bA, A, B, C, s int32
	var D, E, F, aU, aV, t, u, v, aW, aX, T, U, V, aY, w, x int32
	var G, H, aZ, a0, d, bB, a1, I, W, bC, a2, a3 int32
	X = 0
	a4 = m.G0
	b = a4 - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a5 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		a2 = b
		a3 = X
	}
z:
	m.G0 = a2 + 16
	return a3
k:
	bC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	a2 = W
	a3 = bC
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7481(m, l0)
	a = m.M
	W = I
	goto k
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bB == 0 {
		I = b
		goto c
	}
	Fn7673(m, 0)
	a = m.M
	a1 = m.G1
	Fn7453(m, a1+12479, d, a1+996)
	a = m.M
	I = b
	goto c
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		d = G
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		d = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = G
	goto a
d:
	if x == 0 {
		d = w
		goto a
	}
	G = w
	H = x
	goto l
m:
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = aY
	if aY != 0 {
		w = U
		x = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	w = U
	x = V
	goto d
e:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		w = u
		x = v
		goto d
	}
	aX = aW
	T = t
	U = u
	V = v
	goto m
g:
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
	if D == 0 {
		w = E
		x = F
		goto d
	}
	t = D
	u = E
	v = F
	goto e
f:
	s = A
	D = 0
	E = B
	F = C
	goto g
b:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		I = b
		goto c
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aT + 1
	I = b
	goto c
A:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		d = K
		goto a
	}
	S = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S == 0 {
		goto B
	}
	aX = S
	T = c
	U = 357
	V = 0
	goto m
y:
	if l2 != 0 {
		goto b
	}
	d = 359
	goto a
x:
	a6 = m.G5
	if l2 == a6 {
		goto C
	}
	Y = 356
	if l2 == 0 {
		d = Y
		goto a
	}
	a7 = m.G1
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+56199)
	a = m.M
	d = Y
	goto a
C:
	ba = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[87])))
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if aa == 0 {
		goto D
	}
	bc = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, J, Z)
	a = m.M
	c = bc
E:
	K = 357
	if c == 0 {
		d = K
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
F:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	ac = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	l = m.Env.PyObject_VectorcallMethod(m, bf, b, int32(-2147483645), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if l == 0 {
		d = K
		goto a
	}
	aj = 0
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[90])))
	ak = m.Env.PySequence_Contains(m, l, bh)
	a = m.M
	if aj <= ak {
		goto G
	}
	A = l
	B = 357
	C = aj
	goto f
D:
	bd = m.Env.PyObject_GetAttr(m, J, Z)
	a = m.M
	c = bd
	goto E
G:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if ak != 1 {
		goto b
	}
	an = 0
	e = m.Env.PyList_New(m, an)
	a = m.M
	if e == 0 {
		d = 358
		goto a
	}
	p = 358
	i = m.Env.PyList_New(m, int32(1))
	a = m.M
	if i == 0 {
		A = e
		B = p
		C = an
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		ap = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
	bi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = bi
H:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ap
	aq = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = m.Env.PyList_Extend(m, i, bk)
	a = m.M
	if bl < aq {
		s = e
		D = i
		E = p
		F = aq
		goto g
	}
	f = m.Env.PyList_AsTuple(m, i)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if f == 0 {
		A = e
		B = p
		C = 0
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	N = f + 16
	at = -1
I:
	au = at + 1
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm <= au {
		goto J
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
K:
	y = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = O
	if y == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ay + 1
L:
	az = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	j = m.Env.PyObject_VectorcallMethod(m, bo, b, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if j == 0 {
		A = e
		B = p
		C = f
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bp <= P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P + 1
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bq+P<<2))) = j
	z = 0
j:
	if z != 0 {
		s = e
		D = j
		E = p
		F = f
		goto g
	}
	N = N + 4
	at = au
	goto I
J:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
N:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto O
	}
	G = 359
	H = k
	goto l
M:
	Q = m.Env.PyList_Append(m, e, j)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		z = Q
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		z = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = Q
	goto j
O:
	aH = 359
	aI = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[93])))
	bs = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[90])))
	bt = m.Env.PyDict_SetItem(m, h, br, bs)
	a = m.M
	if bt < 0 {
		t = h
		u = aH
		v = k
		goto e
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[94])))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bx = m.Env.PyDict_SetItem(m, h, bv, bw)
	a = m.M
	if bx < 0 {
		t = h
		u = aH
		v = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	r = m.Env.PyObject_VectorcallMethod(m, bz, b, int32(-2147483646), int32(0))
	a = m.M
	Fn7430(m, k)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aL = 359
	if r == 0 {
		d = aL
		goto a
	}
	aM = Fn7681(m, l0, r, b+12)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if aM == 1 {
		goto P
	}
	if aM != 0 {
		d = aL
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto b
P:
	Fn7492(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = b
	goto k
B:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = c
	u = 357
	v = 0
	goto e
}
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aL, b, e, aM, aN, H, aO, aP, aQ, I, aR, u, aS, k, J int32
	var K, aT, aU, aV, L, f, aW, aX, v, w, N, O, P, Q, i, l int32
	var R, S, aY, aZ, a0, T, U, V, W, X, Y, t, d, Z, a1, a2 int32
	var a3, aa, a4, a5, a6, ab, a7, a8, a9, ac, ba, bb, bc, n, bd, be int32
	var bf, bg, x, o, ad, bh, y, bi, p, ae, af, bj, bk, bl, ag, ah int32
	var ai, g, bm, bn, z, A, aj, ak, al, am, an, q, j, ao, bo, bp int32
	var ap, h, aq, ar, as, at, B, bq, br, C, D, au, av, aw, ax, r int32
	var ay, E, az, bs, bt, bu, s, aA, aB, aC, aD, aE, F, aF, aG, aH int32
	var aI, bv, c, bw, aJ, bx, aK int32
	G = 0
	aL = m.G0
	b = aL - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aK = G
	}
v:
	m.G0 = b + 32
	return aK
i:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = bx
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8126(m, l0)
	a = m.M
	goto i
a:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bw == 0 {
		goto c
	}
	aJ = m.G1
	Fn8322(m)
	a = m.M
	Fn8113(m, aJ+34498, c, aJ+2298)
	a = m.M
	goto c
w:
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		goto c
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = aI + 1
	goto c
e:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = m.G28
	if aW == aX {
		goto x
	}
	i = 0
	l = f
	R = b | 4
	S = -2147483645
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	T = 0
	U = Fn8111(m, l, R, S, T)
	a = m.M
	if i == T {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if U != 0 {
		goto z
	}
	c = 59
	goto a
u:
	if l2 != 0 {
		goto d
	}
	c = 65
	goto a
t:
	aN = m.G5
	if l2 == aN {
		goto A
	}
	H = 58
	if l2 == 0 {
		c = H
		goto a
	}
	aO = m.G1
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+56199)
	a = m.M
	c = H
	goto a
A:
	I = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, u, aS)
	a = m.M
	if k == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		f = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	f = k
	goto e
B:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto k
	}
	aT = m.G17
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, K, aU)
	a = m.M
	if aV != 0 {
		goto C
	}
	c = 59
	goto a
k:
	L = Fn8120(m, u)
	a = m.M
	if L != 0 {
		f = L
		goto e
	}
	c = 59
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
x:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	i = w
	l = v
	R = b
	S = 4
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	t = 61
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = t
		goto a
	}
	Z = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[98])))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	aa = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[100])))
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[101])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ab = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[104])))
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[105])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	x = Fn8107(m, n+801696, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ad = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[96])))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[109])))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bh, y, bi)
	a = m.M
	if p == 0 {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		g = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
	g = p
m:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = m.G28
	if bm == bn {
		goto G
	}
	an = b + 4
	q = g
	j = 0
	ao = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	ap = 0
	h = Fn8111(m, q, an, ao, ap)
	a = m.M
	if j == ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	B = 65
	if h == 0 {
		c = B
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = m.G28
	if bq == br {
		goto I
	}
	r = h
	ay = b | 4
	E = 0
	az = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bu
	s = Fn8111(m, r, ay, az, 0)
	a = m.M
	Fn8074(m, E)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if s == 0 {
		c = B
		goto a
	}
	aC = Fn8321(m, l0, s, b+28)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if aC == 1 {
		goto w
	}
	if aC != 0 {
		c = B
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
b:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		c = t
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = t
	goto a
F:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, af, bk)
	a = m.M
	if bl != 0 {
		goto K
	}
	c = 65
	goto a
q:
	ag = Fn8120(m, y)
	a = m.M
	if ag != 0 {
		g = ag
		goto m
	}
	c = 65
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
G:
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aj {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aj + 1
L:
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	an = b
	q = z
	j = A
	ao = 3
	goto H
I:
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = au + 1
N:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
O:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	r = C
	ay = b
	E = D
	az = 4
	goto J
}
func Fn8329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aK, b, e, aL, aM, H, aN, aO, aP, I, aQ, u, aR, l, J int32
	var K, aS, aT, aU, L, g, aV, aW, v, w, N, O, P, Q, h, f int32
	var R, S, aX, aY, aZ, a0, k, T, U, V, W, X, Y, Z, aa, s int32
	var d, ab, a1, a2, a3, ac, a4, a5, a6, ad, a7, a8, a9, ae, ba, bb int32
	var bc, n, bd, be, bf, bg, x, o, t, bh, bi, i, bj, bk, y, z int32
	var af, ag, ah, ai, aj, p, A, ak, bl, bm, j, al, am, bn, bo, B int32
	var C, an, ao, ap, aq, q, D, ar, as, bp, bq, br, r, at, au, av int32
	var aw, ax, E, ay, az, aA, aB, bs, aC, aD, aE, aF, F, aG, aH, c int32
	var bt, aI, bu, aJ int32
	G = 0
	aK = m.G0
	b = aK - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto s
	case 1:
		goto t
	default:
		aJ = G
	}
u:
	m.G0 = b + 32
	return aJ
i:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = bu
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8126(m, l0)
	a = m.M
	goto i
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto c
	}
	aI = m.G1
	Fn8322(m)
	a = m.M
	Fn8113(m, aI+34498, c, aI+2298)
	a = m.M
	goto c
v:
	if f == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	F = 79
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		c = F
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = F
	goto a
b:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		c = s
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = s
	goto a
w:
	Fn8136(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		goto c
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aB + 1
	goto c
f:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = m.G28
	if aV == aW {
		goto x
	}
	h = g
	f = 0
	R = b | 4
	S = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[111])))
	if k == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
z:
	U = m.Env.PyObject_Vectorcall(m, h, R, S, k)
	a = m.M
	if f == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if U != 0 {
		goto A
	}
	c = 79
	goto a
t:
	if l2 != 0 {
		goto d
	}
	c = 84
	goto a
s:
	aM = m.G5
	if l2 == aM {
		goto B
	}
	H = 78
	if l2 == 0 {
		c = H
		goto a
	}
	aN = m.G1
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+56199)
	a = m.M
	c = H
	goto a
B:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[110])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, u, aR)
	a = m.M
	if l == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		g = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	g = l
	goto f
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto l
	}
	aS = m.G17
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto D
	}
	c = 79
	goto a
l:
	L = Fn8120(m, u)
	a = m.M
	if L != 0 {
		g = L
		goto f
	}
	c = 79
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
x:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = v
	f = w
	R = b
	S = 2
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	s = 81
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = s
		goto a
	}
	ab = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[98])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[99])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[100])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ad = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[102])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ae = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[104])))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[105])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	x = Fn8107(m, n+801736, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	t = 84
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[109])))
	i = Fn8110(m, bi)
	a = m.M
	if i == 0 {
		c = t
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G28
	if bj == bk {
		goto G
	}
	aj = b + 4
	p = i
	A = 0
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	j = Fn8111(m, p, aj, ak, 0)
	a = m.M
	Fn8074(m, A)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if j == 0 {
		c = t
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = m.G28
	if bn == bo {
		goto I
	}
	q = j
	D = 0
	ar = b | 4
	as = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	r = Fn8111(m, q, ar, as, 0)
	a = m.M
	Fn8074(m, D)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		c = t
		goto a
	}
	av = Fn8321(m, l0, r, b+28)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if av == 1 {
		goto w
	}
	if av != 0 {
		c = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
G:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aj = b
	p = y
	A = z
	ak = 3
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
N:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	q = B
	D = C
	ar = b
	as = 4
	goto J
}
func Fn9460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aP, b, aQ, F, G, Q, aR, aS, o, w, aT, aU, aV, x, R int32
	var p, aW, S, aX, T, aY, y, aZ, a0, a1, U, V, a2, k, W, H int32
	var X, a3, a4, Y, a5, a6, a7, e, Z, aa, ab, a8, ac, I, a9, ad int32
	var ba, bb, d, n, ae, J, bc, af, ag, bd, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, z, bo, K, A, ah, c, bp, B, bq, br, bs, ai int32
	var f, C, bt, bu, bv, aj, bw, bx, ak, al, am, an, ao, ap, aq, ar int32
	var L, by, l, D, as, at, bz, au, av, aw, q, N, r, s, O, ax int32
	var bA, ay, az, aA, bB, aB, aC, aD, aE, aF, aG, bC, bD, bE, aH, aI int32
	var g, h, i, j, aJ, t, u, aK, aL, E, aM, aN, aO, v int32
	var bF int64
	_, _ = aV, a1
	P = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aQ = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == P {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 102944
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+102398, b)
	a = m.M
b:
	aO = m.G1
	Fn9284(m, aO+85172, 560, aO+2460)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
j:
	W = 561
	if k != 0 {
		goto u
	}
	H = 0
	g = H
	h = W
	i = H
	j = H
a:
	Fn9259(m, g)
	a = m.M
	Fn9259(m, i)
	a = m.M
	aJ = m.G1
	Fn9284(m, aJ+85172, h, aJ+2460)
	a = m.M
	t = 0
	u = j
v:
	if u == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		v = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		v = t
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	if aN != 0 {
		v = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = t
	goto c
w:
	a2 = m.Env.PyObject_GetAttr(m, p, S)
	a = m.M
	k = a2
	goto j
x:
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
e:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[115])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto w
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, p, S)
	a = m.M
	k = aY
	goto j
h:
	if l2 != 1 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	p = x
	goto e
i:
	aR = m.G1
	aS = Fn9409(m, l3, l1+l2<<2, b+64, b+60, l2, F, aR+86199)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < 0 {
		goto x
	}
	if l2 != 0 {
		p = o
		goto e
	}
	if o != 0 {
		p = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 102944
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+102398, b+32)
	a = m.M
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto i
u:
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = m.G9
	a4 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[116])))
	if X == a3 {
		goto A
	}
	a5 = m.G33
	if X != a5 {
		goto B
	}
A:
	a6 = Fn9461(m, k, Y)
	a = m.M
	e = a6
C:
	if e != 0 {
		goto D
	}
	Z = 0
	g = k
	h = W
	i = Z
	j = Z
	goto a
B:
	a7 = m.Env.PyObject_GetItem(m, k, Y)
	a = m.M
	e = a7
	goto C
D:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[117])))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ad == 0 {
		goto E
	}
	ba = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, I, ac)
	a = m.M
	d = ba
F:
	n = 562
	if d != 0 {
		goto G
	}
	ae = 0
	g = ae
	h = n
	i = ae
	j = e
	goto a
E:
	bb = m.Env.PyObject_GetAttr(m, I, ac)
	a = m.M
	d = bb
	goto F
G:
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G11
	if J != bc {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto I
	}
	c = d
f:
	bp = m.G1
	B = m.Env.PyObject_Repr(m, e)
	a = m.M
	if B != 0 {
		goto J
	}
	g = c
	h = n
	i = 0
	j = e
	goto a
l:
	if 1073741823 < K {
		c = A
		goto f
	}
	ah = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		c = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = A
	goto f
H:
	bd = m.G25
	if J != bd {
		goto K
	}
	be = m.G25
	bf = *(*int32)(unsafe.Add(a, uint32(be)+44))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = bg
m:
	if z != 0 {
		goto L
	}
	g = 0
	h = n
	i = d
	j = e
	goto a
I:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	K = ag
	A = d
	goto l
K:
	bh = m.G22
	if J == bh {
		bi = m.G22
		bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
		bk = m.T0[bj].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bk
		goto m
	}
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[118])))
	bn = m.Env.PyObject_Format(m, d, bm)
	a = m.M
	z = bn
	goto m
L:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	K = bo
	A = z
	goto l
J:
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[118])))
	br = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bs = m.G11
	if br == bs {
		f = B
		goto n
	}
	ai = Fn9459(m, B, bq)
	a = m.M
	if ai != 0 {
		f = ai
		goto n
	}
	g = c
	h = n
	i = 0
	j = e
	goto a
n:
	C = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = bw + bx + 8
	al = 25
	am = 31
	an = 2
	ao = 7
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = aj<<(uint(al)%32)>>(uint(am)%32) + int32(uint32(aj)>>(uint(an)%32))&ao | (ap<<(uint(al)%32)>>(uint(am)%32) + int32(uint32(ap)>>(uint(an)%32))&ao)
	ar = 4
	if aq < ar {
		goto M
	}
	L = ar
N:
	by = *(*int32)(unsafe.Add(a, uint32(C+517728+L<<2)))
	l = m.Env.PyUnicode_New(m, ak, by)
	a = m.M
	if l == 0 {
		g = c
		h = n
		i = f
		j = e
		goto a
	}
	D = L >> 1
	as = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if as&32 == 0 {
		goto O
	}
	if as&64 != 0 {
		goto P
	}
	at = 28
Q:
	au = l + at
R:
	av = int32(base.Ui32(int32(2147483647)) >> (uint(D) % 32))
	if av < ak {
		goto o
	}
	aw = 0
	q = aw
	N = aw
S:
	r = *(*int32)(unsafe.Add(a, uint32(b+64+N)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if s == 0 {
		aB = q
		goto T
	}
	if av-s < q {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if O&32 == 0 {
		goto U
	}
	if O&64 != 0 {
		goto V
	}
	ax = 28
W:
	ay = r + ax
X:
	if int32(uint32(O)>>2)&7 != int32(1)<<(uint(D)%32) {
		goto Y
	}
	az = s << (uint(D) % 32)
	if az == 0 {
		goto g
	}
	base.MemoryCopy(m, int32(int64(au)+int64(q<<(uint(D)%32))), ay, az)
g:
	aB = s + q
T:
	aC = N + 4
	if aC != 20 {
		q = aB
		N = aC
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto p
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	t = l
	u = e
	goto v
M:
	L = aq
	goto N
O:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+28))
	au = bz
	goto R
P:
	at = 20
	goto Q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		g = c
		h = n
		i = f
		j = e
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		g = c
		h = n
		i = f
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = c
	h = n
	i = f
	j = e
	goto a
o:
	bC = m.G1
	bD = m.G32
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+45944)
	a = m.M
	goto r
U:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ay = bA
	goto X
V:
	ax = 20
	goto W
Y:
	aA = 0
	bB = m.Env.PyUnicode_CopyCharacters(m, l, q, r, aA, s)
	a = m.M
	if bB < aA {
		goto r
	}
	goto g
	goto g
}
func Fn9899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aC, b, aD, w, x, D, y, aE, aF, g, r, aG, aH, aI, s int32
	var E, d, aJ, F, aK, G, aL, aM, c, aN, H, I, aO, aP, aQ, aR int32
	var aS, J, z, aT, K, L, aU, aV, aW, aX, N, aY, j, O, P, aZ int32
	var Q, a0, R, a1, S, T, a2, U, a3, V, a4, a5, f, W, X, Y int32
	var a6, a7, t, Z, A, aa, ab, ac, ad, ae, a8, h, a9, ba, af, ag int32
	var ah, u, bb, bc, k, ai, aj, bd, be, bf, ak, bg, al, bh, bi, i int32
	var bj, bk, am, an, ao, ap, bl, bm, aq, ar, as, l, n, at, au, e int32
	var av, B, aw, o, p, ax, ay, az, aA, v, bn, bo, bp, aB, q int32
	var bq int64
	var br, bs float64
	_, _ = aI, bp
	C = 0
	aC = m.G0
	b = aC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aD = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	if l3 == C {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 31307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, v+102398, b)
	a = m.M
b:
	aB = m.G1
	Fn9710(m, aB+31289, 744, aB+2355)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
v:
	if g == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
c:
	aJ = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[123])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if G == 0 {
		goto w
	}
	aL = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	c = aL
x:
	if c != 0 {
		goto y
	}
	e = 745
a:
	av = m.G1
	Fn9710(m, av+31289, e, av+2355)
	a = m.M
	B = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw == B {
		q = B
		goto d
	}
	o = aw
	p = B
k:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		q = p
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		q = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = p
	goto d
i:
	if l2 != 1 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	d = s
	goto c
j:
	y = 0
	aE = m.G1
	aF = Fn9802(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, aE+31307, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aF < y {
		goto v
	}
	if l2 != 0 {
		d = g
		goto c
	}
	if g != 0 {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 31307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+102398, b+32)
	a = m.M
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto j
g:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		e = n
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
l:
	if h != 0 {
		goto B
	}
	e = 749
	goto a
C:
	a8 = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	h = a8
	goto l
w:
	aM = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	c = aM
	goto x
y:
	aN = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[124])))
	if c == H {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = m.G25
	if I != aO {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP&-6 != 10 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = base.B2i32(aQ == 1)
n:
	if z != 0 {
		goto m
	}
E:
	aT = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[125])))
	if c != K {
		goto F
	}
	j = 1
e:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto o
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if j != 0 {
		goto f
	}
	aZ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[123])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if R == 0 {
		goto C
	}
	a1 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	h = a1
	goto l
f:
	a2 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[126])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if V == 0 {
		goto G
	}
	a4 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, d, U)
	a = m.M
	f = a4
H:
	W = 747
	if f == 0 {
		e = W
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
I:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	t = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto h
	}
	A = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		ab = A
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
J:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if t == 0 {
		e = W
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
K:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = base.B2i32(aY == 1)
	goto e
p:
	l = c
	n = 745
	goto g
D:
	aR = m.G22
	if I == aR {
		br = *(*float64)(unsafe.Add(a, uint32(c)+8))
		z = base.F64_eq(br, float64(-1))
		goto n
	}
	aS = m.Env.PyObject_RichCompare(m, c, H, int32(2))
	a = m.M
	J = Fn9833(m, aS)
	a = m.M
	if J < 0 {
		goto p
	}
	z = J
	goto n
F:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G25
	if L != aU {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV&-6 == 8 {
		goto K
	}
	j = 0
	goto e
L:
	aW = m.G22
	if L == aW {
		bs = *(*float64)(unsafe.Add(a, uint32(c)+8))
		j = base.F64_eq(bs, float64(1))
		goto e
	}
	aX = m.Env.PyObject_RichCompare(m, c, K, int32(2))
	a = m.M
	N = Fn9833(m, aX)
	a = m.M
	if 0 <= N {
		j = N
		goto e
	}
	goto p
G:
	a5 = m.Env.PyObject_GetAttr(m, d, U)
	a = m.M
	f = a5
	goto H
B:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[128])))
	af = Fn9874(m, h, ba)
	a = m.M
	if !(0 <= af) {
		l = h
		n = 749
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if af == 0 {
		goto M
	}
	u = 750
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[129])))
	k = Fn9714(m, bc)
	a = m.M
	if k == 0 {
		e = u
		goto a
	}
	Fn9836(m, k, 0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		e = u
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		e = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = u
	goto a
M:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[130])))
	if be == 0 {
		goto r
	}
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if al == 0 {
		goto N
	}
	bh = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	i = bh
O:
	if i != 0 {
		goto P
	}
	e = 751
	goto a
r:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		o = d
		p = aq
		goto k
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	o = d
	p = as
	goto k
N:
	bi = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	i = bi
	goto O
P:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[128])))
	am = 0
	an = Fn9847(m, i, bk, am)
	a = m.M
	if !(am <= an) {
		l = i
		n = 751
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if an != 0 {
		goto r
	}
	bl = m.G44
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	Fn9836(m, bm, 0)
	a = m.M
	e = 751
	goto a
}
func Fn10595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 18856
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+18843, 1203, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+18843, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1206
	goto a
d:
	h = 1204
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[138])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+18856, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 18856
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1204
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1204
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1206
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1206
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn10598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 54658
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+54645, 1236, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+54645, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1240
	goto a
d:
	h = 1237
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[140])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+54658, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 54658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1237
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1237
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1240
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1240
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn10600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 4958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+4945, 1257, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+4945, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1261
	goto a
d:
	h = 1258
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[142])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+4958, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 4958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1258
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1258
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1261
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1261
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn10602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 31583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+31570, 1280, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+31570, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1284
	goto a
d:
	h = 1281
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[145])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+31583, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 31583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1281
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1281
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1284
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1284
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn10604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 62390
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+62377, 1293, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+62377, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1297
	goto a
d:
	h = 1294
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[148])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+62390, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 62390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1294
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1294
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1297
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1297
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn10606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+5699, 1306, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+5699, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1310
	goto a
d:
	h = 1307
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[150])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+5712, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 5712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1307
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1307
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1310
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1310
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn10610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 452
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+439, 1353, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+439, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1357
	goto a
d:
	h = 1354
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[152])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+452, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 452
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1354
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1354
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1357
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1357
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn10612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 46581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+46568, 1368, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+46568, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1372
	goto a
d:
	h = 1369
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[154])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+46581, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 46581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1369
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1369
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1372
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1372
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn10614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 21657
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+21644, 1383, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+21644, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1387
	goto a
d:
	h = 1384
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[156])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+21657, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 21657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1384
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1384
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1387
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1387
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn10616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aN, b, aO, B, C, O, D, aP, aQ, i, t, aR, aS, aT, u int32
	var P, E, Q, aU, F, aV, l, R, v, aW, aX, aY, S, T, U, aZ int32
	var a0, a1, V, d, a2, W, a3, X, a4, a5, f, w, Y, a6, a7, n int32
	var o, Z, aa, G, H, ab, ac, c, e, x, y, a8, a9, I, ba, bb int32
	var j, ad, z, ae, af, ag, ah, ai, aj, ak, al, am, bc, J, bd, p int32
	var an, ao, be, bf, bg, ap, aq, ar, as, at, au, av, aw, ax, g, bh int32
	var bi, K, L, ay, az, aA, aB, aC, k, q, aD, aE, aF, aG, aH, aI int32
	var h, aJ, r, A, aK, aL, aM, s int32
	var bj int64
	_, _ = aT, aY
	N = 0
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aO = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 48250
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, v+102398, b)
	a = m.M
b:
	aM = m.G1
	Fn10340(m, aM+48237, 1397, aM+2409)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		s = r
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = r
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = r
	goto c
a:
	aJ = m.G1
	Fn10340(m, aJ+48237, h, aJ+2409)
	a = m.M
	r = 0
	goto n
e:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G28
	if bh == bi {
		goto y
	}
	aC = b + 68
	k = 0
	q = g
	aD = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aE = Fn10330(m, q, aC, aD)
	a = m.M
	if k == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if aE != 0 {
		r = aE
		goto n
	}
	h = 1401
	goto a
d:
	h = 1398
	goto a
g:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[134])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto A
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, d, W)
	a = m.M
	f = a4
B:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto C
	}
	if 1073741823 < w {
		goto p
	}
	Y = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G28
	if a6 == a7 {
		goto D
	}
	c = 0
	e = f
	x = b + 64 | 4
	y = -2147483646
h:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G45
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	I = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	if j == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
F:
	z = m.Env.PyObject_Vectorcall(m, e, x, y, j)
	a = m.M
	if c == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if z == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	am = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[132])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[159])))
	bd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, J, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		g = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
	g = p
	goto e
H:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn10347(m, F)
	a = m.M
	if V == 0 {
		goto d
	}
	d = V
	goto g
J:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
j:
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aU, F, aV)
	a = m.M
	if l == 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto g
l:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	E = u
	goto j
m:
	D = 0
	aP = m.G1
	aQ = Fn10470(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aP+48250, D)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ < D {
		goto J
	}
	if l2 != 0 {
		E = i
		goto j
	}
	if i != 0 {
		E = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 48250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+102398, b+32)
	a = m.M
	goto b
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto m
A:
	a5 = m.Env.PyObject_GetAttr(m, d, W)
	a = m.M
	f = a5
	goto B
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto d
C:
	av = 1398
	if 1073741823 < w {
		h = av
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		h = av
		goto a
	}
	ax = d
	goto t
D:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
N:
	G = 3
	H = b + 64
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		c = o
		e = n
		x = H
		y = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	e = n
	x = H
	y = G
	goto h
E:
	if c == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	as = 1398
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		h = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au == 0 {
		ax = e
		goto t
	}
	h = as
	goto a
G:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ao, bf)
	a = m.M
	if bg != 0 {
		goto O
	}
	h = 1401
	goto a
u:
	ap = Fn10347(m, J)
	a = m.M
	if ap != 0 {
		g = ap
		goto e
	}
	h = 1401
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
y:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ay + 1
P:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aC = b + 64
	k = L
	q = K
	aD = 2
	goto z
}
func Fn11169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, a1, b, c, a2, a3, Q, a4, a5, a6, R, a7, S, B, a8, T int32
	var a9, ba, e, o, U, V, bb, bc, d, W, C, X, Y, Z, aa, bd int32
	var ab, be, bf, bg, ac, bh, bi, ad, bj, ae, af, ag, ah, i, ai, bk int32
	var bl, D, E, aj, ak, bm, r, s, p, F, G, al, am, bn, bo, bp int32
	var an, ao, ap, aq, ar, as, g, H, I, bq, t, br, at, au, u, bs int32
	var av, aw, ax, J, ay, bt, h, bu, bv, v, K, az, aA, aB, aC, j int32
	var q, aD, aE, L, k, aF, aG, aH, aI, aJ, aK, bw, N, aL, bx, aM int32
	var by, w, aN, aO, aP, aQ, aR, aS, aT, l, n, aU, aV, f, x, aW int32
	var aX, y, aY, aZ, O, bz, a0, z, P int32
	_ = bg
	A = 0
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		P = A
	}
m:
	m.G0 = b + 32
	return P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11002(m, l0)
	a = m.M
	P = z
	goto m
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	O = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bz == O {
		z = O
		goto b
	}
	a0 = m.G1
	Fn11167(m)
	a = m.M
	Fn10991(m, a0+11753, f, a0+2375)
	a = m.M
	z = O
	goto b
f:
	if n == 0 {
		f = l
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		f = l
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
	goto a
g:
	bq = Fn11157(m, g, I, b+28, b+20, b+24, H)
	a = m.M
	switch bq + 1 {
	case 0:
		l = 180
		n = g
		goto f
	case 1:
		goto y
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = br
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bs
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		h = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = bt
z:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = m.G28
	if bu == bv {
		goto A
	}
	j = 0
	q = h
	aD = -2147483648
	aE = b + 16
B:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = Fn10989(m, q, aE, aD, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if j == L {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if k != 0 {
		goto C
	}
	l = 181
	n = g
	goto f
o:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	g = an
	H = ao
	I = ap
	goto g
q:
	an = i
	ao = ah
	ap = 0
	goto o
x:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	if l2 == am {
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = al
	H = bo
	I = bp
	goto g
w:
	a3 = m.G5
	if l2 == a3 {
		goto E
	}
	Q = 179
	if l2 == 0 {
		f = Q
		goto a
	}
	a4 = m.G1
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+26685)
	a = m.M
	f = Q
	goto a
E:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	a7 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[160])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if T == R {
		goto F
	}
	a9 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	e = a9
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = 180
	if e == 0 {
		f = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
H:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bc, b+12, int32(-2147483647), V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		Y = C
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto k
	}
	Y = X
I:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if d == aa {
		f = o
		goto a
	}
	bd = m.G5
	if d != bd {
		goto J
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 16104
	be = m.G4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ab+102649, b)
	a = m.M
	f = o
	goto a
F:
	ba = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	e = ba
	goto G
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G9
	bi = m.G1
	if ac == bh {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[162])))
	bj = m.G33
	if ac != bj {
		goto L
	}
K:
	ae = m.Env.PyDict_Size(m, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto M
	}
	p = d
	F = 1
	G = ae
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		f = o
		goto a
	}
	an = p
	ao = F
	ap = G
	goto o
L:
	if ad == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ah = 0
	i = m.Env.PyObject_VectorcallMethod(m, ad, b+12, int32(-2147483647), ah)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = o
	goto a
M:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af + ag
	p = d
	F = ag
	G = ae
	goto r
c:
	p = r
	F = 0
	G = s
	goto r
N:
	bm = m.Env.PyObject_GetIter(m, d)
	a = m.M
	r = bm
	s = 0
	goto c
O:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G29
	if ai == bk {
		goto q
	}
	bl = m.G12
	if ai == bl {
		goto q
	}
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	E = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		r = D
		s = E
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		r = D
		s = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = D
	s = E
	goto c
D:
	l = 182
	n = al
	goto f
y:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		z = aR
		goto b
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	z = aT
	goto b
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		aM = N
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = bx
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = aM
	goto m
A:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
R:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	j = v
	q = K
	aD = 1
	aE = b + 12
	goto B
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bw = m.G5
	if k == bw {
		goto g
	}
	goto t
	goto t
}
func Fn11187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, N, aR, O, z, A, P, B, Q, C, aS, aT, R, q, S int32
	var D, aU, r, aV, aW, aX, s, T, U, t, V, E, F, W, u, X int32
	var c, aY, Y, aZ, a0, j, a1, Z, aa, ab, a2, a3, a4, v, ac, ad int32
	var ae, G, H, af, ag, ah, ai, aj, ak, k, o, I, d, al, am, an int32
	var ao, a5, l, a6, J, e, a7, ap, K, aq, L, ar, a8, f, g, h int32
	var a9, as, ba, at, bb, bc, i, bd, au, av, aw, ax, ay, az, aA, aB int32
	var be, bf, bg, w, aC, aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, x int32
	var aM, aN, y, aO, aP, p int32
	var bh int64
	_, _, _ = aX, a1, a4
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bh = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 47640
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	Z = j + 4913
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	if l2 < 1 {
		goto A
	}
	aa = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	if l2 < 1 {
		goto C
	}
	ab = j + 21592
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, j+102398, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ae = m.G1
	Fn10991(m, ae+47561, 311, ae+2375)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
p:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn10989(m, o, ak, aj, I)
	a = m.M
	if k == I {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if d != 0 {
		goto E
	}
	aI = 312
F:
	aJ = m.G1
	Fn10991(m, aJ+47561, aI, aJ+2375)
	a = m.M
	n = 0
r:
	if d == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		p = n
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		p = n
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		p = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = n
	goto c
G:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
H:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
I:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aj = 1
	ak = b + 56
	k = H
	o = G
	goto p
d:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G28
	if aZ == a0 {
		goto G
	}
	aj = -2147483648
	ak = b + 60
	k = 0
	o = c
	goto p
m:
	switch l2 + -1 {
	case 0:
		E = 0
		goto t
	case 1:
		goto K
	default:
		goto x
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
n:
	C = 0
	aS = m.G1
	aT = Fn11118(m, l3, l1+l2<<2, b+56, C, b+72, l2, z, aS+47640, C)
	a = m.M
	if aT < C {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		D = R
		goto L
	}
	q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	D = q
L:
	if l2 != 0 {
		c = D
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU != 0 {
		c = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 47640
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+102398, b+32)
	a = m.M
	goto e
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto n
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto o
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	if E != 0 {
		c = E
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(O)+8))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto d
K:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	E = t
	goto t
y:
	Z = j + 5666
	goto z
A:
	aa = 1
	goto B
C:
	ab = j + 102944
	goto D
E:
	a5 = m.G5
	if d == a5 {
		goto a
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	J = a6
S:
	e = *(*int32)(unsafe.Add(a, uint32(J)))
	if e == 0 {
		goto T
	}
	a7 = m.G5
	if e != a7 {
		goto U
	}
T:
	ap = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ap != 0 {
		J = ap
		goto S
	}
	K = 0
	f = K
	g = K
	h = K
V:
	a9 = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[160])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if at == 0 {
		goto W
	}
	bb = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	i = bb
X:
	if i == 0 {
		goto u
	}
	bd = m.Env.PyObject_DelItem(m, i, aY)
	a = m.M
	if bd < 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if f == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		n = aF
		goto r
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	n = aH
	goto r
Y:
	Fn11121(m, l, f, g, h)
	a = m.M
	aI = 315
	goto F
U:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
Z:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
aa:
	a8 = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	f = L
	g = e
	h = a8
	goto V
W:
	bc = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	i = bc
	goto X
u:
	Fn10961(m, i)
	a = m.M
	be = m.G31
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = Fn11119(m, l, bf)
	a = m.M
	if bg == 0 {
		goto Y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = aC
	if w == aC {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	Fn11121(m, l, f, g, h)
	a = m.M
	goto a
}
func Fn11202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, a1, b, c, a2, a3, Q, a4, a5, a6, R, a7, S, B, a8, T int32
	var a9, ba, e, o, U, V, bb, bc, d, W, C, X, Y, Z, aa, bd int32
	var ab, be, bf, bg, ac, bh, bi, ad, bj, ae, af, ag, ah, i, ai, bk int32
	var bl, D, E, aj, ak, bm, r, s, p, F, G, al, am, bn, bo, bp int32
	var an, ao, ap, aq, ar, as, g, H, I, bq, t, br, at, au, u, bs int32
	var av, aw, ax, J, ay, bt, h, bu, bv, v, K, az, aA, aB, aC, j int32
	var q, aD, aE, L, k, aF, aG, aH, aI, aJ, aK, bw, N, aL, bx, aM int32
	var by, w, aN, aO, aP, aQ, aR, aS, aT, l, n, aU, aV, f, x, aW int32
	var aX, y, aY, aZ, O, bz, a0, z, P int32
	_ = bg
	A = 0
	a1 = m.G0
	b = a1 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a2 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		P = A
	}
m:
	m.G0 = b + 32
	return P
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11002(m, l0)
	a = m.M
	P = z
	goto m
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if x == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	O = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bz == O {
		z = O
		goto b
	}
	a0 = m.G1
	Fn11167(m)
	a = m.M
	Fn10991(m, a0+18574, f, a0+2375)
	a = m.M
	z = O
	goto b
f:
	if n == 0 {
		f = l
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		f = l
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = l
	goto a
g:
	bq = Fn11157(m, g, I, b+28, b+20, b+24, H)
	a = m.M
	switch bq + 1 {
	case 0:
		l = 381
		n = g
		goto f
	case 1:
		goto y
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = br
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		h = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = bt
z:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bv = m.G28
	if bu == bv {
		goto A
	}
	j = 0
	q = h
	aD = -2147483648
	aE = b + 16
B:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = Fn10989(m, q, aE, aD, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if j == L {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if k != 0 {
		goto C
	}
	l = 382
	n = g
	goto f
o:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	g = an
	H = ao
	I = ap
	goto g
q:
	an = i
	ao = ah
	ap = 0
	goto o
x:
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	if l2 == am {
		goto D
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g = al
	H = bo
	I = bp
	goto g
w:
	a3 = m.G5
	if l2 == a3 {
		goto E
	}
	Q = 380
	if l2 == 0 {
		f = Q
		goto a
	}
	a4 = m.G1
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+26685)
	a = m.M
	f = Q
	goto a
E:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	a7 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[160])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if T == R {
		goto F
	}
	a9 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	e = a9
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	o = 381
	if e == 0 {
		f = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
H:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = m.Env.PyObject_VectorcallMethod(m, bc, b+12, int32(-2147483647), V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	C = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		Y = C
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto k
	}
	Y = X
I:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	if d == aa {
		f = o
		goto a
	}
	bd = m.G5
	if d != bd {
		goto J
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 16104
	be = m.G4
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, ab+102649, b)
	a = m.M
	f = o
	goto a
F:
	ba = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	e = ba
	goto G
J:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G9
	bi = m.G1
	if ac == bh {
		goto K
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[162])))
	bj = m.G33
	if ac != bj {
		goto L
	}
K:
	ae = m.Env.PyDict_Size(m, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto M
	}
	p = d
	F = 1
	G = ae
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	if p == 0 {
		f = o
		goto a
	}
	an = p
	ao = F
	ap = G
	goto o
L:
	if ad == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	ah = 0
	i = m.Env.PyObject_VectorcallMethod(m, ad, b+12, int32(-2147483647), ah)
	a = m.M
	if i != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	f = o
	goto a
M:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af + ag
	p = d
	F = ag
	G = ae
	goto r
c:
	p = r
	F = 0
	G = s
	goto r
N:
	bm = m.Env.PyObject_GetIter(m, d)
	a = m.M
	r = bm
	s = 0
	goto c
O:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G29
	if ai == bk {
		goto q
	}
	bl = m.G12
	if ai == bl {
		goto q
	}
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	E = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		r = D
		s = E
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		r = D
		s = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = D
	s = E
	goto c
D:
	l = 383
	n = al
	goto f
y:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		z = aR
		goto b
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	z = aT
	goto b
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aL {
		aM = N
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aL + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = bx
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = I
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = aM
	goto m
A:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
R:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	j = v
	q = K
	aD = 1
	aE = b + 12
	goto B
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bw = m.G5
	if k == bw {
		goto g
	}
	goto t
	goto t
}
func Fn11773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, W, aY, y, X, H, Y, I, Z, J, aZ, a0, K, aa, L int32
	var ab, z, a1, a2, a3, N, a4, a5, ac, O, P, ad, a6, ae, af, Q int32
	var j, k, a7, a8, a9, ba, ag, bb, ah, e, c, bc, ai, bd, be, g int32
	var aj, R, bf, ak, bg, al, bh, bi, l, am, an, ao, ap, bj, A, aq int32
	var bk, ar, bl, as, bm, bn, p, h, bo, at, bp, au, bq, br, B, S int32
	var d, av, bs, aw, bt, ax, bu, bv, q, bw, ay, bx, az, by, bz, C int32
	var aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, T, U, V, aL int32
	var r, s, t, u, v, aM, aN, n, o, aO, aP, i, D, aQ, aR, w int32
	var E, bA, bB, bC, F, aS, aT, G, aU, aV, aW, x int32
	var bD int64
	_, _ = a3, bC
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	W = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	bD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21592
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, z+102398, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	aW = m.G1
	Fn11657(m, aW+88165, 325, aW+2701)
	a = m.M
	x = 0
d:
	m.G0 = b + 80
	return x
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21592
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+102398, b+32)
	a = m.M
	goto b
v:
	w = j + 2
	goto a
w:
	w = j + 3
	goto a
e:
	bb = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[167])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ai == 0 {
		goto x
	}
	bd = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	g = bd
y:
	aj = 330
	R = 0
	if g == R {
		aJ = aj
		goto m
	}
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[167])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if al == 0 {
		goto z
	}
	bh = m.T0[al].(func(*base.Module, int32, int32) int32)(m, e, ak)
	a = m.M
	l = bh
A:
	if l != 0 {
		goto B
	}
	aA = g
	aB = 0
	aC = aj
C:
	aD = 0
	r = aD
	s = aA
	t = aD
	u = aB
	v = aC
f:
	Fn11636(m, s)
	a = m.M
	Fn11636(m, t)
	a = m.M
	Fn11636(m, u)
	a = m.M
	Fn11636(m, r)
	a = m.M
	aM = m.G1
	Fn11657(m, aM+88165, v, aM+2701)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN == 0 {
		i = R
		goto h
	}
	n = aN
	o = R
i:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		i = o
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		i = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		x = i
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		x = i
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		x = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = i
	goto d
n:
	ac = (2 - l2) & 3
	if ac == 0 {
		Q = l2
		goto D
	}
	O = l2
	P = b + 72 + l2<<2
	ad = ac
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if a6 == 0 {
		w = O
		goto a
	}
	ae = O + 1
	af = ad + -1
	if af != 0 {
		O = ae
		P = P + 4
		ad = af
		goto E
	}
	Q = ae
D:
	if uint32(l2+1) < 3 {
		goto e
	}
	j = Q
	k = b + 72 + Q<<2
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a7 == 0 {
		w = j
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a8 != 0 {
		goto G
	}
	w = j + 1
	goto a
s:
	N = 0
	a4 = m.G1
	a5 = Fn11740(m, l3, X, b+56, N, b+72, l2, y, a4+88411, N)
	a = m.M
	if a5 < N {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto e
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	aZ = m.G1
	a0 = Fn11740(m, l3, X, b+56, J, b+72, l2, y, aZ+88411, J)
	a = m.M
	if a0 < J {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto l
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a9 == 0 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ba == 0 {
		goto w
	}
	ag = j + 4
	if ag != 2 {
		j = ag
		k = k + 16
		goto F
	}
	goto e
x:
	be = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	g = be
	goto y
j:
	aL = 0
	r = T
	s = aL
	t = aL
	u = U
	v = V
	goto f
m:
	aK = 0
	T = aK
	U = aK
	V = aJ
	goto j
z:
	bi = m.Env.PyObject_GetAttr(m, e, ak)
	a = m.M
	l = bi
	goto A
L:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto M
	}
	r = 0
	s = q
	t = C
	u = d
	v = h
	goto f
B:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == l {
		goto N
	}
	bj = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[168])))
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		n = c
		o = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aq + 1
	n = c
	o = A
	goto i
N:
	bk = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[169])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if as == 0 {
		goto O
	}
	bm = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	p = bm
P:
	h = 332
	if p == 0 {
		aJ = h
		goto m
	}
	bo = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[170])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if au == 0 {
		goto Q
	}
	bq = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	B = bq
R:
	if B != 0 {
		goto S
	}
	S = 0
	r = S
	s = S
	t = p
	u = S
	v = h
	goto f
O:
	bn = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	p = bn
	goto P
Q:
	br = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	B = br
	goto R
S:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		av = 0
		r = av
		s = B
		t = p
		u = av
		v = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	bs = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[169])))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ax == 0 {
		goto T
	}
	bu = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, aw)
	a = m.M
	q = bu
U:
	if q != 0 {
		goto V
	}
	T = 0
	U = d
	V = h
	goto j
T:
	bv = m.Env.PyObject_GetAttr(m, e, aw)
	a = m.M
	q = bv
	goto U
V:
	bw = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[170])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if az == 0 {
		goto W
	}
	by = m.T0[az].(func(*base.Module, int32, int32) int32)(m, e, ay)
	a = m.M
	C = by
X:
	if C != 0 {
		goto L
	}
	aA = q
	aB = d
	aC = h
	goto C
W:
	bz = m.Env.PyObject_GetAttr(m, e, ay)
	a = m.M
	C = bz
	goto X
M:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	aE = m.Env.PyObject_RichCompare(m, d, f, int32(2))
	a = m.M
	if aE == 0 {
		T = f
		U = d
		V = h
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = c
	o = aE
	goto i
}
