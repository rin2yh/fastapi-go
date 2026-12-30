//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p106"
	"unsafe"
)

func Fn605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, aI, aJ, N, v, aK, aL, aM, aN, O, w, aO, P, aP, aQ, d int32
	var e, f, aR, aS, aT, aU, Q, x, R, aV, y, aW, g, S, T, aX int32
	var aY, aZ, U, z, V, a0, A, a1, h, W, X, a2, a3, a4, Y, B int32
	var Z, a5, C, a6, i, aa, ab, a7, a8, a9, ac, D, ad, ba, E, bb int32
	var j, ae, af, bc, bd, be, ag, ah, ai, aj, F, l, ak, al, G, n int32
	var am, an, H, o, ao, ap, I, p, aq, ar, as, at, au, bf, av, bg int32
	var J, bh, q, aw, ax, bi, bj, bk, ay, bl, K, bm, r, az, aA, bn int32
	var bo, bp, aB, L, aC, k, s, aD, aE, b, c, t, bq, aF, u, aG int32
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aH {
	case 0:
		goto t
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
	default:
		aG = 0
	}
z:
	return aG
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn382(m, l0)
	a = m.M
	aG = u
	goto z
a:
	t = 0
	Fn315(m, t)
	a = m.M
	Fn315(m, c)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bq == t {
		u = t
		goto b
	}
	aF = m.G1
	Fn586(m)
	a = m.M
	Fn363(m, aF+71249, b, aF+1587)
	a = m.M
	u = t
	goto b
m:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bf = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[1])))
	if as == 0 {
		goto A
	}
	bg = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, av, J, bh)
	a = m.M
	if q == 0 {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= aw {
		k = q
		goto c
	}
	L = q
	aC = aw
C:
	*(*int32)(unsafe.Add(a, uint32(L))) = aC + 1
	k = L
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return k
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return I
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return H
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	return G
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	return F
y:
	if l2 != 0 {
		goto D
	}
	b = 370
	c = 0
	goto a
x:
	D = 0
	if l2 != 0 {
		goto E
	}
	b = 369
	c = D
	goto a
w:
	B = 0
	if l2 != 0 {
		goto F
	}
	b = 368
	c = B
	goto a
v:
	z = 0
	if l2 != 0 {
		goto G
	}
	b = 367
	c = z
	goto a
u:
	x = 0
	if l2 != 0 {
		goto H
	}
	b = 366
	c = x
	goto a
t:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = m.G5
	if l2 == aJ {
		goto I
	}
	N = 364
	v = 0
	if l2 == v {
		b = N
		c = v
		goto a
	}
	aK = m.G1
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+22475)
	a = m.M
	b = N
	c = v
	goto a
I:
	aN = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	w = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if P == 0 {
		goto J
	}
	aP = m.T0[P].(func(*base.Module, int32, int32) int32)(m, w, O)
	a = m.M
	d = aP
K:
	e = 366
	f = 0
	if d == f {
		b = e
		c = f
		goto a
	}
	aR = m.G11
	if d == aR {
		goto o
	}
	aS = m.G12
	if d == aS {
		goto o
	}
	aT = m.G5
	if d != aT {
		goto L
	}
o:
	aU = m.G11
	as = base.B2i32(d == aU)
	goto m
J:
	aQ = m.Env.PyObject_GetAttr(m, w, O)
	a = m.M
	d = aQ
	goto K
L:
	Q = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= Q {
		as = Q
		goto m
	}
	b = e
	c = d
	goto a
H:
	R = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aV, y, aW)
	a = m.M
	if g == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		I = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	I = g
	goto e
M:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto p
	}
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, T, aY)
	a = m.M
	if aZ != 0 {
		goto N
	}
	b = 367
	c = x
	goto a
p:
	U = Fn366(m, y)
	a = m.M
	if U != 0 {
		I = U
		goto e
	}
	b = 367
	c = x
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
G:
	V = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[1])))
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, a0, A, a1)
	a = m.M
	if h == 0 {
		goto O
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		H = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	H = h
	goto g
O:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, X, a3)
	a = m.M
	if a4 != 0 {
		goto P
	}
	b = 368
	c = z
	goto a
q:
	Y = Fn366(m, A)
	a = m.M
	if Y != 0 {
		H = Y
		goto g
	}
	b = 368
	c = z
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
F:
	Z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a5, C, a6)
	a = m.M
	if i == 0 {
		goto Q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		G = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aa + 1
	G = i
	goto i
Q:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ab, a8)
	a = m.M
	if a9 != 0 {
		goto R
	}
	b = 369
	c = B
	goto a
r:
	ac = Fn366(m, C)
	a = m.M
	if ac != 0 {
		G = ac
		goto i
	}
	b = 369
	c = B
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
E:
	ad = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[1])))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ba, E, bb)
	a = m.M
	if j == 0 {
		goto S
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		F = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	F = j
	goto k
S:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto s
	}
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, af, bd)
	a = m.M
	if be != 0 {
		goto T
	}
	b = 370
	c = D
	goto a
s:
	ag = Fn366(m, E)
	a = m.M
	if ag != 0 {
		F = ag
		goto k
	}
	b = 370
	c = D
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
D:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		u = ah
		goto b
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	u = aj
	goto b
A:
	bl = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, av, K, bm)
	a = m.M
	if r == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az < 1073741824 {
		L = r
		aC = az
		goto C
	}
	k = r
	goto c
B:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto V
	}
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ax, bj)
	a = m.M
	if bk == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ay = Fn366(m, J)
	a = m.M
	if ay == 0 {
		b = e
		c = f
		goto a
	}
	k = ay
	goto c
U:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto W
	}
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, aA, bo)
	a = m.M
	if bp == 0 {
		b = e
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aB = Fn366(m, K)
	a = m.M
	if aB == 0 {
		b = e
		c = f
		goto a
	}
	k = aB
	goto c
}
func Fn901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, az, b, aA, v, w, G, aB, aC, f, r, aD, aE, aF, s, H int32
	var x, I, aG, y, aH, i, J, aI, t, aJ, aK, aL, K, L, N, O int32
	var aM, aN, aO, z, aP, A, j, P, aQ, aR, Q, R, S, T, U, aS int32
	var B, aT, k, V, W, aU, aV, aW, X, c, aX, aY, C, D, Y, Z int32
	var aa, ab, h, l, ac, ad, d, ae, af, ag, ah, ai, aZ, E, a0, n int32
	var aj, ak, a1, a2, a3, al, g, am, an, ao, ap, aq, a4, a5, o, ar int32
	var p, as, at, au, av, aw, e, u, ax, ay, q int32
	var a6 int64
	_, _ = aF, aL
	F = 0
	az = m.G0
	b = az - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	aA = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == F {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 47719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+88888, b)
	a = m.M
b:
	T = m.G1
	Fn762(m, T+47700, 436, T+2085)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		q = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		q = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = e
	goto d
a:
	aw = m.G1
	Fn762(m, aw+47700, 437, aw+2085)
	a = m.M
	e = 0
	goto c
e:
	U = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[9])))
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[11])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if k == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	c = k
k:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G28
	if aX == aY {
		goto x
	}
	h = 0
	l = c
	ac = b + 60
	ad = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	d = Fn768(m, l, ac, ad)
	a = m.M
	if h == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if d == 0 {
		goto a
	}
	ai = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[9])))
	E = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if n == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		g = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	g = n
m:
	am = m.Env.PySequence_Contains(m, g, d)
	a = m.M
	if am < 0 {
		p = g
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a4 = m.G12
	a5 = m.G11
	if am == 1 {
		goto A
	}
	o = a4
B:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		e = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
	e = o
	goto c
g:
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		e = Q
		goto c
	}
	S = m.G12
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	e = S
	goto c
q:
	if 1073741823 < A {
		goto r
	}
	P = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aQ = m.G5
	if j != aQ {
		goto e
	}
	goto g
C:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto D
	}
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, O, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	z = Fn774(m, y)
	a = m.M
	if z == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aP
	j = z
	goto q
E:
	N = J + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	A = N
	j = i
	goto q
F:
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	I = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	aH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aG, y, aH)
	a = m.M
	if i == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if J < 1073741824 {
		goto E
	}
	aI = m.G5
	if i == aI {
		goto g
	}
	goto e
i:
	if l2 != 1 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	x = s
	goto h
j:
	aB = m.G1
	aC = Fn860(m, l3, l1+l2<<2, b+56, b+52, l2, v, aB+47719)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aC < 0 {
		goto F
	}
	if l2 != 0 {
		x = f
		goto h
	}
	if f != 0 {
		x = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 47719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+88888, b+32)
	a = m.M
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
r:
	aR = m.G5
	if j != aR {
		goto e
	}
	goto g
w:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto I
	}
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, W, aV)
	a = m.M
	if aW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	X = Fn774(m, B)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto k
x:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
J:
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
K:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	h = D
	l = C
	ac = b + 56
	ad = 2
	goto y
n:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if p == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
z:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto L
	}
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ak, a2)
	a = m.M
	if a3 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	al = Fn774(m, E)
	a = m.M
	if al != 0 {
		g = al
		goto m
	}
M:
	p = 0
	goto n
A:
	o = a5
	goto B
}
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, y, aw, ax, i, q, ay, az, aA, r int32
	var E, g, F, G, aB, aC, c, H, I, aD, aE, aF, aG, s, aH, aI int32
	var aJ, J, K, L, N, j, O, P, aK, z, aL, l, Q, R, aM, aN int32
	var aO, S, d, aP, T, aQ, U, aR, aS, h, t, V, aT, aU, A, B int32
	var W, X, Y, Z, n, aa, k, ab, ac, e, ad, ae, af, ag, aV, aW int32
	var aX, aY, ah, ai, aj, ak, aZ, a0, o, al, u, am, an, ao, ap, aq int32
	var f, v, ar, as, at, p int32
	var a1 int64
	_, _ = aA, aJ
	C = 0
	au = m.G0
	b = au - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	av = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == C {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 28071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 89434
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+88888, b)
	a = m.M
c:
	at = m.G1
	Fn956(m, at+28053, 202, at+1451)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = f
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		p = f
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
a:
	aq = m.G1
	Fn956(m, aq+28053, 208, aq+1451)
	a = m.M
	f = 0
	goto b
i:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
w:
	if 1073741823 < t {
		goto a
	}
	ao = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto a
	}
	ap = d
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an == 0 {
		ap = u
		goto i
	}
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto x
	}
	if 1073741823 < j {
		goto l
	}
	O = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aK, z, aL)
	a = m.M
	if l == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		d = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	d = l
m:
	aP = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[17])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if U == 0 {
		goto z
	}
	aR = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	h = aR
A:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto w
	}
	if 1073741823 < t {
		goto n
	}
	V = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = m.G28
	if aT == aU {
		goto B
	}
	n = h
	aa = b + 60
	k = 0
	ab = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ac = 0
	e = Fn949(m, n, aa, ab, ac)
	a = m.M
	if k == ac {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e == 0 {
		goto a
	}
	aV = m.G11
	if e == aV {
		goto p
	}
	aW = m.G12
	if e == aW {
		goto p
	}
	aX = m.G5
	if e != aX {
		goto D
	}
p:
	aY = m.G11
	ai = base.B2i32(e == aY)
E:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aZ = m.G11
	a0 = m.G12
	if ai != 0 {
		goto F
	}
	o = aZ
G:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al + 1
	f = o
	goto b
H:
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if L < 0 {
		u = c
		goto j
	}
	N = L
	goto k
I:
	if i == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
J:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto r
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if c == 0 {
		goto a
	}
	aD = m.G11
	if c == aD {
		goto s
	}
	aE = m.G12
	if c == aE {
		goto s
	}
	aF = m.G5
	if c != aF {
		goto H
	}
s:
	aG = m.G11
	N = base.B2i32(c == aG)
	goto k
g:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	g = r
	goto f
h:
	y = 0
	aw = m.G1
	ax = Fn1094(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, aw+28071, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax < y {
		goto I
	}
	if l2 != 0 {
		g = i
		goto f
	}
	if i != 0 {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 28071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 89434
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+88888, b+32)
	a = m.M
	goto c
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
x:
	if 1073741823 < j {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto b
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto M
	}
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, R, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	S = Fn959(m, z)
	a = m.M
	if S != 0 {
		d = S
		goto m
	}
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	h = aS
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
N:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
O:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	n = A
	aa = b + 56
	k = B
	ab = 2
	goto C
D:
	ah = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ah < 0 {
		u = e
		goto j
	}
	ai = ah
	goto E
F:
	o = a0
	goto G
}
func Fn1120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	if e == p {
		goto b
	}
	h = m.G22
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G21
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G20
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn1430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aD, b, aE, y, z, F, aF, aG, h, r, aH, aI, aJ, s, G int32
	var c, H, I, aK, aL, d, J, K, L, aM, aN, aO, aP, t, aQ, aR int32
	var aS, N, O, P, Q, R, S, o, aT, aU, g, aV, T, aW, U, aX int32
	var aY, f, u, V, aZ, a0, k, i, W, X, Y, Z, a1, aa, A, a2 int32
	var ab, ac, j, p, ad, ae, af, q, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, l, ax, ay, az, v, w, e int32
	var aA, B, a3, C, D, x, aB, aC, n int32
	var a4 int64
	_, _ = aJ, aS
	E = 0
	aD = m.G0
	b = aD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aE = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == E {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 23245
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, t+88888, b)
	a = m.M
b:
	aC = m.G1
	Fn1227(m, aC+23222, 448, aC+1069)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
i:
	if 1073741823 < D {
		n = x
		goto c
	}
	aB = D + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	if aB != 0 {
		n = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = x
	goto c
a:
	aA = m.G1
	Fn1227(m, aA+23222, e, aA+1069)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B != 0 {
		goto t
	}
	n = 0
	goto c
d:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = v
	goto a
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		e = o
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	az = 450
	if ay != 0 {
		e = az
		goto a
	}
	v = az
	w = l
	goto d
u:
	l = f
	goto e
v:
	if 1073741823 < u {
		e = o
		goto a
	}
	av = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	aw = 450
	if av == 0 {
		v = aw
		w = g
		goto d
	}
	e = aw
	goto a
w:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if at <= 1073741823 {
		goto x
	}
	l = k
	goto e
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		e = L
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	as = 449
	if ar == 0 {
		v = as
		w = d
		goto d
	}
	e = as
	goto a
j:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if Q != 0 {
		goto z
	}
	o = 450
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[20])))
	g = Fn1220(m, aU)
	a = m.M
	if g == 0 {
		e = o
		goto a
	}
	aV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[21])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if U == 0 {
		goto A
	}
	aX = m.T0[U].(func(*base.Module, int32, int32) int32)(m, g, T)
	a = m.M
	f = aX
B:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if f == 0 {
		goto v
	}
	if 1073741823 < u {
		goto l
	}
	V = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a0 = m.G28
	if aZ != a0 {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+8))
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
D:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
E:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[22])))
	if aa == 0 {
		goto w
	}
	ac = b + 56
	j = aa
	p = k
	ad = i
	ae = 1
F:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
G:
	q = m.Env.PyObject_Vectorcall(m, p, ac, ae, j)
	a = m.M
	Fn1203(m, ad)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if q == 0 {
		e = o
		goto a
	}
	ak = 0
	Fn1264(m, q, ak, ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		e = o
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	an = 450
	if am == 0 {
		v = an
		w = q
		goto d
	}
	e = an
	goto a
H:
	P = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P < 0 {
		goto y
	}
	Q = P
	goto j
I:
	if h == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
J:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	L = 449
	if d == 0 {
		e = L
		goto a
	}
	aM = m.G11
	if d == aM {
		goto q
	}
	aN = m.G12
	if d == aN {
		goto q
	}
	aO = m.G5
	if d != aO {
		goto H
	}
q:
	aP = m.G11
	Q = base.B2i32(d == aP)
	goto j
g:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
h:
	aF = m.G1
	aG = Fn1354(m, l3, l1+l2<<2, b+56, b+52, l2, y, aF+23245)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aG < 0 {
		goto I
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 23245
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+88888, b+32)
	a = m.M
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		n = c
		goto c
	}
	ap = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	C = c
	D = ap
	x = c
	goto i
A:
	aY = m.Env.PyObject_GetAttr(m, g, T)
	a = m.M
	f = aY
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	a2 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[22])))
	if ab == A {
		goto u
	}
	ac = b + 60
	j = ab
	p = f
	ad = A
	ae = -2147483648
	goto F
x:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		l = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = k
	goto e
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	C = B
	D = a3
	x = 0
	goto i
}
func Fn1452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aE, b, E, F, c, G, v, w, H, x, I, J, K, aF, aG int32
	var L, aH, N, aI, O, k, P, y, z, Q, aJ, R, S, A, e, f int32
	var aK, aL, aM, aN, T, B, U, C, V, aO, W, aP, X, g, aQ, Y int32
	var Z, d, aR, aa, aS, l, aT, aU, aV, aW, ab, ac, aX, ad, aY, ae int32
	var aZ, a0, af, a1, ag, a2, ah, a3, a4, ai, aj, ak, al, D, am, h int32
	var n, an, ao, o, ap, aq, p, ar, as, at, au, i, q, a5, a6, a7 int32
	var r, av, aw, s, ax, ay, t, az, aA, aB, aC, aD, j int32
	var a8, a9 int64
	_, _ = aV, a7
	u = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = 2
	if E < l2 {
		goto p
	}
	F = E
q:
	c = m.Env.PyTuple_FromArray(m, l1+8, F+-2)
	a = m.M
	if c == 0 {
		j = u
		goto a
	}
	G = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto k
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
r:
	J = 2
	if l2 < J {
		goto v
	}
	K = J
w:
	aF = m.G1
	aG = Fn1354(m, l3, l1+l2<<2, b+64, b+80, K, v, aF+68419)
	a = m.M
	if aG < 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		k = L
		goto x
	}
	aH = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < N {
		goto y
	}
	aI = m.G12
	*(*int32)(unsafe.Add(a, uint32(aI))) = N + 1
y:
	O = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	k = O
x:
	if 1 < l2 {
		g = k
		goto b
	}
	P = (2 - l2) & 3
	if P == 0 {
		A = l2
		goto z
	}
	y = b + 80 + l2<<2
	z = l2
	Q = P
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if aJ == 0 {
		i = z
		goto c
	}
	R = z + 1
	S = Q + -1
	if S != 0 {
		y = y + 4
		z = R
		Q = S
		goto A
	}
	A = R
z:
	if uint32(l2+1) < 3 {
		g = k
		goto b
	}
	e = b + 80 + A<<2
	f = A
B:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK == 0 {
		i = f
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aL != 0 {
		goto C
	}
	i = f + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 18628
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, q+88888, b+32)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aD = m.G1
	Fn1227(m, aD+66288, 639, aD+1069)
	a = m.M
	j = u
a:
	m.G0 = b + 96
	return j
p:
	F = l2
	goto q
D:
	i = f + 2
	goto c
E:
	i = f + 3
	goto c
m:
	ac = 0
	if ac <= ab {
		goto F
	}
	D = 640
n:
	am = m.G1
	Fn1227(m, am+66288, D, am+1069)
	a = m.M
	h = ac
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= at {
		j = h
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		j = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = h
	goto a
G:
	aW = m.Env.PyObject_SetAttr(m, d, Y, Z)
	a = m.M
	ab = aW
	goto m
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, l+88888, b)
	a = m.M
	goto d
b:
	aQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[25])))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if aa == 0 {
		goto G
	}
	aS = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, d, Y, Z)
	a = m.M
	ab = aS
	goto m
j:
	if l2 < 2 {
		goto H
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	aO = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto K
	}
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
K:
	X = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	g = X
	goto b
v:
	K = l2
	goto w
C:
	aM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aM == 0 {
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aN == 0 {
		goto E
	}
	T = f + 4
	if T != 2 {
		e = e + 16
		f = T
		goto B
	}
	g = k
	goto b
F:
	aX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[26])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ae == 0 {
		goto L
	}
	aZ = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, d, ad, c)
	a = m.M
	af = aZ
M:
	if 0 <= af {
		goto N
	}
	D = 641
	goto n
L:
	a0 = m.Env.PyObject_SetAttr(m, d, ad, c)
	a = m.M
	af = a0
	goto M
N:
	a1 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[27])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if ah == 0 {
		goto O
	}
	a3 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, d, ag, g)
	a = m.M
	ai = a3
P:
	if 0 <= ai {
		goto Q
	}
	D = 642
	goto n
O:
	a4 = m.Env.PyObject_SetAttr(m, d, ag, g)
	a = m.M
	ai = a4
	goto P
Q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		h = aj
		goto o
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	h = al
	goto o
}
func Fn1921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, n, H, u, I, v, J, w, aB, aC, x, K, y int32
	var L, o, aD, aE, aF, z, aG, aH, N, A, B, O, aI, P, Q, C int32
	var g, h, aJ, aK, aL, aM, R, S, aN, aO, aP, D, aQ, i, T, U int32
	var aR, aS, aT, V, d, aU, aV, E, F, W, X, Y, Z, e, c, aa int32
	var ab, ac, aW, f, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, j, p, aq, ar, q, as, at, k, r, aX, aY, aZ, s, au, av int32
	var t, aw, ax, ay, l int32
	var a0 int64
	_, _ = aF, aZ
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+88888, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ay = m.G1
	Fn1783(m, ay+60645, 475, ay+2303)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 60671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+88888, b+32)
	a = m.M
	goto c
u:
	k = g + 2
	goto b
v:
	k = g + 3
	goto b
f:
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[30])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if i == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	d = i
m:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G28
	if aU == aV {
		goto x
	}
	e = d
	c = 0
	aa = b + 64 | 4
	ab = -2147483648
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	ac = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	f = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	if f == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
A:
	ae = m.Env.PyObject_Vectorcall(m, e, aa, ab, f)
	a = m.M
	if c == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = j
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		l = j
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = j
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
D:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI == 0 {
		k = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 56 + C<<2
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		k = g
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto F
	}
	k = g + 1
	goto b
r:
	z = 0
	aG = m.G1
	aH = Fn1888(m, l3, H, b+64, z, b+56, l2, n, aG+60671, z)
	a = m.M
	if aH < z {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	aB = m.G1
	aC = Fn1888(m, l3, H, b+64, w, b+56, l2, n, aB+60671, w)
	a = m.M
	if aC < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto l
F:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aL == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM == 0 {
		goto v
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto E
	}
	goto f
a:
	ap = m.G1
	Fn1783(m, ap+60645, 486, ap+2303)
	a = m.M
	j = 0
	goto B
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn1799(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	d = V
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	e = E
	c = F
	aa = b + 64
	ab = 1
	goto y
z:
	if c == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2187(m *base.Module) int32 {
	a := m.M
	var am, b, g, an, ao, ap, q, h, aq, ar, r, i, as, at, s, j int32
	var au, av, aw, t, u, ax, v, w, x, ay, y, z, az, A, aA, B int32
	var aB, C, aC, D, aD, E, aE, F, d, aF, aG, aH, G, H, aI, I int32
	var J, aJ, K, aK, aL, L, N, aM, O, P, k, aN, aO, Q, R, aP int32
	var S, T, aQ, U, aR, V, e, aS, aT, aU, W, aV, X, aW, Y, Z int32
	var aX, aa, ab, aY, ac, l, aZ, a0, ad, n, a1, a2, ae, f, a3, a4 int32
	var af, o, a5, a6, ag, c, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, ah, p, bi, ai, aj, bj, ak, al int32
	var bk, bl, bm, bn int64
	am = m.G0
	b = am - 64
	m.G0 = b
	g = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	ap = m.G5
	q = m.Env.PySlice_New(m, an, ao, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42]))) = s
	if s == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	aw = m.G5
	t = m.Env.PySlice_New(m, au, av, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	v = m.G5
	w = m.Env.PySlice_New(m, v, ax, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[46]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	y = m.G5
	z = m.Env.PySlice_New(m, y, ay, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48]))) = z
	if z == 0 {
		goto a
	}
	az = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	A = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50]))) = B
	if B == 0 {
		goto a
	}
	aB = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52]))) = D
	if D == 0 {
		goto a
	}
	aD = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[54]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	G = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[61]))) = K
	if K == 0 {
		goto a
	}
	aK = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = m.G1
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[62]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	O = m.G5
	P = m.Env.PySlice_New(m, aM, O, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63]))) = P
	if P == 0 {
		goto a
	}
	k = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
	S = m.G5
	T = m.Env.PySlice_New(m, S, aP, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[67]))) = T
	if T == 0 {
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	U = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69]))) = V
	if V == 0 {
		goto a
	}
	e = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	W = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = W
	if W == 0 {
		goto a
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	X = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[76]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[78]))) = ac
	if ac == 0 {
		goto a
	}
	l = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))) = ad
	if ad == 0 {
		goto a
	}
	n = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	bk = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bk
	af = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))) = af
	if af == 0 {
		goto a
	}
	o = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86]))) = ag
	if ag == 0 {
		goto a
	}
	c = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	bl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bm
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	ah = m.Env.PyTuple_FromArray(m, b, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = ah
	if ah == 0 {
		goto a
	}
	p = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	bn = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	ai = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[104]))) = ak
	if ak != 0 {
		al = 0
		goto b
	}
a:
	al = -1
b:
	m.G0 = b + 64
	return al
}
func Fn2353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, au, b, av, x, y, E, aw, ax, f, o, ay, az, aA, p, F int32
	var c, aB, G, aC, H, aD, q, aE, aF, aG, I, J, aH, g, K, aI int32
	var z, aJ, l, L, N, aK, aL, aM, O, i, P, Q, R, S, aN, T int32
	var aO, U, aP, aQ, e, r, aR, aS, h, s, V, aT, W, aU, X, aV int32
	var aW, Y, Z, aa, aX, aY, aZ, ab, a0, ac, a1, a2, j, A, a3, a4 int32
	var ad, ae, a5, af, a6, ag, a7, a8, k, ah, ai, a9, ba, bb, aj, bc int32
	var ak, bd, al, be, bf, B, am, t, u, an, ao, d, ap, C, aq, v int32
	var w, ar, as, at, n int32
	var bg int64
	_, _ = aA, aG
	D = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	av = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == D {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 42242
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 89434
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+88888, b)
	a = m.M
b:
	at = m.G1
	Fn2215(m, at+42160, 364, at+741)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
i:
	if g != 0 {
		goto r
	}
	d = 367
a:
	ap = m.G1
	Fn2215(m, ap+42160, d, ap+741)
	a = m.M
	C = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == C {
		n = C
		goto c
	}
	v = C
	w = aq
s:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		n = v
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		n = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = v
	goto c
t:
	aH = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	g = aH
	goto i
u:
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	aB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[106])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if H == 0 {
		goto t
	}
	aD = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	g = aD
	goto i
g:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto e
h:
	aw = m.G1
	ax = Fn2322(m, l3, l1+l2<<2, b+64, b+76, l2, x, aw+42242)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < 0 {
		goto u
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 42242
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+88888, b+32)
	a = m.M
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto h
r:
	K = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[107])))
	z = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[108])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aI, z, aJ)
	a = m.M
	if l == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		i = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	i = l
j:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if g != i {
		goto d
	}
	aN = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[110])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if U == 0 {
		goto y
	}
	aP = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aP
z:
	r = 368
	if e == 0 {
		d = r
		goto a
	}
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[111])))
	h = m.Env.PyBytes_Join(m, aS, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto A
	}
	if 1073741823 < s {
		goto m
	}
	V = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aT = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[106])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	if X == 0 {
		goto B
	}
	aV = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, h)
	a = m.M
	Y = aV
C:
	if 0 <= Y {
		goto D
	}
	t = h
	u = 368
E:
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		d = u
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		d = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = u
	goto a
x:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto F
	}
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, N, aL)
	a = m.M
	if aM == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	O = Fn2218(m, z)
	a = m.M
	if O != 0 {
		i = O
		goto j
	}
G:
	t = g
	u = 367
	goto E
A:
	if 1073741823 < s {
		d = r
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = r
	goto a
d:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[109])))
	if aY == 0 {
		goto f
	}
	aZ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[106])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ac == 0 {
		goto H
	}
	a1 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	j = a1
I:
	A = 370
	if j == 0 {
		d = A
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if a4&134217728 != 0 {
		goto f
	}
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[106])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto J
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	k = a7
K:
	if k == 0 {
		d = A
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a9 = m.G5
	if k == a9 {
		goto f
	}
	ba = m.G50
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	aj = 0
	Fn2252(m, bb, aj, aj)
	a = m.M
	d = A
	goto a
y:
	aQ = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = aQ
	goto z
B:
	aW = m.Env.PyObject_SetAttr(m, c, W, h)
	a = m.M
	Y = aW
	goto C
D:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
f:
	bc = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[106])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if al == 0 {
		goto L
	}
	be = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	B = be
M:
	if B != 0 {
		v = B
		w = c
		goto s
	}
	d = 371
	goto a
H:
	a2 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	j = a2
	goto I
J:
	a8 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	k = a8
	goto K
L:
	bf = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	B = bf
	goto M
}
func Fn2470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, b, ar, f, e, as, v, at, au, av, aw, ax, ay, w, x, az int32
	var aA, aB, y, z, aC, aD, l, A, B, C, D, h, E, aE, aF, aG int32
	var aH, aI, aJ, aK, F, G, n, H, aL, aM, aN, I, aO, d, aP, aQ int32
	var aR, s, t, J, K, L, N, k, i, O, P, aS, Q, o, R, S int32
	var T, U, V, W, p, X, aT, aU, aV, aW, Y, aX, Z, aY, aZ, j int32
	var aa, ab, a0, g, ac, a1, a2, a3, ad, ae, a4, a5, q, af, ag, ah int32
	var ai, aj, ak, al, am, a6, a7, a8, r, an, ao, c, ap, u int32
	_, _, _, _, _, _, _ = av, aB, aG, aN, aV, a3, a8
	aq = m.G0
	b = aq - 112
	m.G0 = b
	ar = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[109])))
	if as == 0 {
		goto e
	}
	if e != 0 {
		goto n
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v + 51120
	at = m.G19
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+48262, b+96)
	a = m.M
	c = 1900
a:
	ap = m.G1
	Fn2215(m, ap+55633, c, ap+741)
	a = m.M
	u = 0
f:
	m.G0 = b + 112
	return u
e:
	if e != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 51120
	az = m.G19
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, x+48262, b)
	a = m.M
	c = 1902
	goto a
n:
	aw = m.G5
	if e != aw {
		goto e
	}
	ax = m.G50
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = 0
	Fn2252(m, ay, w, w)
	a = m.M
	c = 1900
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
p:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	l = m.Env.PyObject_VectorcallMethod(m, aD, b+104, int32(-2147483647), z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if l == 0 {
		c = 1902
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	h = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if h == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 51005
		aE = m.G19
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, E+48262, b+16)
		a = m.M
		c = 1905
		goto a
	}
	aH = m.G11
	if h == aH {
		goto i
	}
	aI = m.G12
	if h == aI {
		goto i
	}
	aJ = m.G5
	if h != aJ {
		goto q
	}
i:
	aK = m.G11
	G = base.B2i32(h == aK)
r:
	if G == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if n != 0 {
		goto s
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H + 51005
	aL = m.G19
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, H+48262, b+64)
	a = m.M
	c = 1906
	goto a
q:
	F = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= F {
		G = F
		goto r
	}
	c = 1905
	goto a
t:
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am + 51120
	a6 = m.G19
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, am+48262, b+80)
	a = m.M
	r = 1906
	if d == 0 {
		c = r
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		c = r
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = r
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if p != 0 {
		goto u
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 40323
	aT = m.G19
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, X+48262, b+32)
	a = m.M
	c = 1909
	goto a
s:
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		d = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	aO = *(*int32)(unsafe.Add(a, uint32(f)+64))
	d = aO
v:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aP == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G28
	if aQ == aR {
		goto w
	}
	k = d
	i = 0
	O = b + 108
	P = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	aS = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	Q = 0
	o = Fn2205(m, k, O, P, Q)
	a = m.M
	if i == Q {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if o != 0 {
		goto y
	}
	c = 1906
	goto a
w:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
z:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
A:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	k = s
	i = t
	O = b + 104
	P = 2
	goto x
y:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[113])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto B
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, p, Y)
	a = m.M
	j = aY
C:
	if j != 0 {
		goto D
	}
	c = 1909
	goto a
B:
	aZ = m.Env.PyObject_GetAttr(m, p, Y)
	a = m.M
	j = aZ
	goto C
D:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	a0 = m.G5
	if j == a0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if g != 0 {
		goto E
	}
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 40323
	a1 = m.G19
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, ac+48262, b+48)
	a = m.M
	c = 1910
	goto a
c:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		u = aj
		goto f
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	u = al
	goto f
E:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
F:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	q = m.Env.PyObject_VectorcallMethod(m, a5, b+104, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if q == 0 {
		c = 1910
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn2590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, n, H, v, I, w, J, aB, aC, x, K, y, L int32
	var o, aD, aE, aF, aG, aH, N, z, A, O, aI, P, Q, B, e, f int32
	var aJ, aK, aL, aM, R, S, C, aN, D, aO, i, T, U, aP, aQ, aR int32
	var V, c, aS, aT, E, F, W, X, Y, Z, g, j, aa, ab, ac, d int32
	var ad, ae, af, ag, aU, ah, aV, ai, aW, aX, aj, p, ak, al, am, an int32
	var ao, ap, h, q, aq, ar, r, as, at, k, s, aY, aZ, a0, t, au int32
	var av, u, aw, ax, ay, l int32
	var a1 int64
	_, _ = aF, a0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7402
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+88888, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ay = m.G1
	Fn2503(m, ay+7390, 263, ay+2152)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 7402
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 18628
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+88888, b+32)
	a = m.M
	goto c
u:
	k = e + 2
	goto b
v:
	k = e + 3
	goto b
f:
	S = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[116])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[117])))
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aN, D, aO)
	a = m.M
	if i == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = m.G28
	if aS == aT {
		goto x
	}
	g = 0
	j = c
	aa = b + 60
	ab = -2147483648
y:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = Fn2517(m, j, aa, ab)
	a = m.M
	if g == ac {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d == 0 {
		goto a
	}
	aU = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[118])))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if ai == 0 {
		goto z
	}
	aW = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, C, ah, d)
	a = m.M
	aj = aW
A:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj < 0 {
		goto B
	}
	if 1073741823 < p {
		goto n
	}
	ak = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto o
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = h
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	O = N
D:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if aI == 0 {
		k = z
		goto b
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto D
	}
	B = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 72 + B<<2
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ == 0 {
		k = e
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aK != 0 {
		goto F
	}
	k = e + 1
	goto b
r:
	aG = m.G1
	aH = Fn2558(m, l3, H, b+56, b+72, l2, n, aG+7402)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aB = m.G1
	aC = Fn2558(m, l3, H, b+56, b+72, l2, n, aB+7402)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
F:
	aL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aL == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aM == 0 {
		goto v
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto E
	}
	goto f
a:
	ap = m.G1
	Fn2503(m, ap+7390, 264, ap+2152)
	a = m.M
	h = 0
	goto o
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, U, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn2522(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
x:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	g = F
	j = E
	aa = b + 56
	ab = 1
	goto y
z:
	aX = m.Env.PyObject_SetAttr(m, C, ah, d)
	a = m.M
	aj = aX
	goto A
B:
	if 1073741823 < p {
		goto a
	}
	ao = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, F, ay, q, G, x, H, y, I, az, J, aA, z, K, A int32
	var L, r, aB, aC, aD, aE, N, aF, O, B, C, P, aG, Q, R, D int32
	var h, i, aH, aI, aJ, aK, S, c, d, aL, T, aM, aN, s, aO, aP int32
	var k, E, U, V, l, W, X, Y, Z, n, aQ, aR, e, aa, ab, ac int32
	var ad, ae, af, ag, ah, aS, aT, aU, aV, j, t, ai, aj, ak, al, am int32
	var an, f, ao, ap, g, aq, ar, o, u, aW, aX, aY, v, as, at, w int32
	var au, av, aw, p int32
	var aZ int64
	_, _ = aD, aY
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aZ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 53767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+88888, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aw = m.G1
	Fn2755(m, aw+53753, 347, aw+1948)
	a = m.M
	p = 0
f:
	m.G0 = b + 80
	return p
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 53767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+88888, b+32)
	a = m.M
	goto d
w:
	o = h + 2
	goto b
x:
	o = h + 3
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = m.Env.PyObject_Size(m, d)
	a = m.M
	switch aL + 1 {
	case 0:
		l = 352
		goto c
	case 1:
		goto y
	default:
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
z:
	Z = m.Env.PyObject_Size(m, d)
	a = m.M
	if Z == -1 {
		goto m
	}
	n = m.Env.PyLong_FromSsize_t(m, Z)
	a = m.M
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if ag == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto p
	}
	aS = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	j = aS
q:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto A
	}
	if 1073741823 < t {
		f = j
		goto h
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		f = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
h:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		g = f
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		g = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
j:
	if d == 0 {
		p = g
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		p = g
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		p = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = g
	goto f
r:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto B
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
C:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG == 0 {
		o = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto C
	}
	D = Q
B:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = D
	i = b + 72 + D<<2
D:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if aH == 0 {
		o = h
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aI != 0 {
		goto E
	}
	o = h + 1
	goto b
t:
	aE = m.G1
	N = 0
	aF = Fn2840(m, l3, G, b+56, b+72, l2, q, aE+53767, N)
	a = m.M
	if aF < N {
		goto d
	}
	goto r
k:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto g
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	az = m.G1
	J = 0
	aA = Fn2840(m, l3, G, b+56, b+72, l2, q, az+53767, J)
	a = m.M
	if aA < J {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aJ == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aK == 0 {
		goto x
	}
	S = h + 4
	if S != 2 {
		h = S
		i = i + 16
		goto D
	}
	goto g
c:
	W = m.G1
	Fn2755(m, W+53753, l, W+1948)
	a = m.M
	X = 0
	if c != 0 {
		f = X
		goto h
	}
	g = X
	goto j
y:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	s = 353
	aO = m.G24
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = Fn2741(m, aP, b+60, -2147483647)
	a = m.M
	if k == T {
		l = s
		goto c
	}
	E = 0
	Fn2788(m, k, E, E, E)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		l = s
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		l = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = s
	goto c
a:
	an = m.G1
	Fn2755(m, an+53753, 354, an+1948)
	a = m.M
	f = 0
	goto h
s:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	am = c
	goto s
p:
	if af == 0 {
		goto J
	}
	aT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aT != 0 {
		aU = Fn2902(m, d, e)
		a = m.M
		j = aU
		goto q
	}
J:
	aV = Fn2903(m, d, e)
	a = m.M
	j = aV
	goto q
A:
	if 1073741823 < t {
		goto a
	}
	aj = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj == 0 {
		am = e
		goto s
	}
	goto a
	goto a
}
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, aX, b, c, X, Y, Z, aY, H, aZ, r, aa, ab, a0, a1, a2 int32
	var ac, I, d, a3, ad, a4, a5, a6, ae, a7, a8, af, a9, ag, ah, ai int32
	var aj, k, ak, al, ba, bb, J, K, am, an, bc, v, w, s, L, N int32
	var g, ao, ap, aq, ar, O, e, f, bd, p, as, at, au, x, av, aw int32
	var ax, P, h, ay, be, Q, bf, R, az, aA, y, aB, aC, aD, aE, aF int32
	var aG, bg, aH, aI, S, T, U, z, A, B, aJ, aK, l, n, aL, aM int32
	var C, i, j, aN, aO, t, aP, aQ, o, u, D, aR, aS, E, aT, aU int32
	var aV, bh, F, V, W, aW, q int32
	_ = a6
	G = 0
	aX = m.G0
	b = aX - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	c = m.Env.PyList_New(m, G)
	a = m.M
	if c != 0 {
		goto x
	}
	X = m.G1
	Fn3477(m, X+11878, 1166, X+1979)
	a = m.M
	q = G
a:
	m.G0 = b + 32
	return q
x:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[123])))
	H = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[124])))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aY, H, aZ)
	a = m.M
	if r == Y {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	d = r
A:
	a3 = m.G5
	if d != a3 {
		goto B
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 13808
	a4 = m.G4
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, ad+89139, b)
	a = m.M
	C = 0
e:
	i = C
	j = 1167
b:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	t = 0
	if i == t {
		o = t
		u = j
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		o = t
		u = j
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		o = t
		u = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = t
	u = j
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if D == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	aV = m.G1
	Fn3477(m, aV+11878, u, aV+1979)
	a = m.M
	if o != 0 {
		goto C
	}
	q = 0
	goto a
o:
	if 1073741823 < W {
		q = F
		goto a
	}
	aW = W + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aW
	if aW != 0 {
		q = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	q = F
	goto a
p:
	C = 0
	goto e
y:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto q
	}
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ab, a1)
	a = m.M
	if a2 != 0 {
		goto D
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	C = ac
	goto e
q:
	I = Fn3501(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	if I == 0 {
		goto p
	}
	d = I
	goto A
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
B:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = m.G9
	a8 = m.G1
	if ae == a7 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[125])))
	a9 = m.G22
	if ae != a9 {
		goto F
	}
E:
	ag = m.Env.PyDict_Size(m, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto G
	}
	s = d
	L = ag
	N = 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	if s == 0 {
		goto p
	}
	g = s
	ao = L
	ap = N
H:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	e = O
	f = O
I:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	bd = Fn3722(m, g, ao, b+24, b+16, b+20, ap)
	a = m.M
	switch bd + 1 {
	case 0:
		S = f
		T = e
		U = 1167
		goto t
	case 1:
		goto J
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f == au {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ax = 0
	P = Fn3680(m, x, 2, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	if P == ax {
		goto u
	}
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	if h == 0 {
		goto u
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ay + 1
K:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if be <= Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bf+Q<<2))) = h
	y = 0
j:
	if y == 0 {
		e = p
		f = x
		goto I
	}
	z = x
	A = p
	B = 1166
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		l = z
		n = B
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		l = z
		n = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = z
	n = B
k:
	if l == 0 {
		i = g
		j = n
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		i = g
		j = n
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		i = g
		j = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = g
	j = n
	goto b
v:
	g = k
	ao = 0
	ap = aj
	goto H
F:
	if af == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	aj = 0
	k = m.Env.PyObject_VectorcallMethod(m, af, b+28, int32(-2147483647), aj)
	a = m.M
	if k != 0 {
		goto O
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	C = ak
	goto e
G:
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + ai
	s = d
	L = ag
	N = ai
	goto r
d:
	s = v
	L = w
	N = 0
	goto r
N:
	bc = m.Env.PyObject_GetIter(m, d)
	a = m.M
	v = bc
	w = 0
	goto d
O:
	al = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = m.G21
	if al == ba {
		goto v
	}
	bb = m.G20
	if al == bb {
		goto v
	}
	J = m.Env.PyObject_GetIter(m, k)
	a = m.M
	K = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		v = J
		w = K
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		v = J
		w = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = J
	w = K
	goto d
t:
	if T == 0 {
		l = S
		n = U
		goto k
	}
	z = S
	A = T
	B = U
	goto M
u:
	S = x
	T = p
	U = 1166
	goto t
J:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if e == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	bg = m.Env.PyList_Sort(m, c)
	a = m.M
	if bg != -1 {
		goto P
	}
	o = c
	u = 1168
	goto c
L:
	R = m.Env.PyList_Append(m, c, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		y = R
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		y = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = R
	goto j
P:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aH <= 1073741823) {
		q = c
		goto a
	}
	aI = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	F = c
	V = c
	W = aI
	goto o
C:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	F = 0
	V = o
	W = bh
	goto o
}
func Fn3858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, t, u, y, ao, ap, i, o, aq, ar, as, p, z int32
	var c, A, B, at, au, d, C, D, q, av, aw, ax, E, F, ay, az int32
	var aA, aB, G, H, I, J, v, K, aC, aD, e, L, N, O, aE, aF int32
	var aG, aH, P, Q, R, S, w, T, aI, aJ, f, U, V, aK, aL, aM int32
	var aN, W, k, l, X, Y, Z, aa, ab, aO, r, ac, aP, aQ, g, ad int32
	var ae, j, af, ag, ah, ai, n, h, aj, ak, al, s int32
	var aR int64
	_, _ = as, ax
	x = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	an = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == x {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 62335
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 89434
	av = m.G13
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+88888, b)
	a = m.M
c:
	al = m.G1
	Fn3775(m, al+62328, 9, al+1996)
	a = m.M
	s = 0
e:
	m.G0 = b + 64
	return s
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		s = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = h
	goto e
v:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 1
	if n == 1073741823 {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		h = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = g
	goto a
w:
	ag = m.G11
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		h = ag
		goto a
	}
	ai = m.G11
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	h = ai
	goto a
b:
	af = m.G1
	Fn3775(m, af+62328, j, af+1996)
	a = m.M
	h = 0
	goto a
x:
	ay = m.G11
	if d == ay {
		goto i
	}
	az = m.G12
	if d == az {
		goto i
	}
	aA = m.G5
	if d != aA {
		goto y
	}
i:
	aB = m.G11
	H = base.B2i32(d == aB)
z:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto j
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if H == 0 {
		r = v
		goto k
	}
	if 1073741823 < v {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
A:
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aD, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	O = 11
	if e == 0 {
		j = O
		goto b
	}
	aE = m.G11
	if e == aE {
		goto m
	}
	aF = m.G12
	if e == aF {
		goto m
	}
	aG = m.G5
	if e != aG {
		goto B
	}
m:
	aH = m.G11
	Q = base.B2i32(e == aH)
C:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == 0 {
		r = w
		goto k
	}
	if 1073741823 < w {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w + 1
D:
	T = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483646), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto o
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f == 0 {
		j = O
		goto b
	}
	aK = m.G11
	if f == aK {
		goto p
	}
	aL = m.G12
	if f == aL {
		goto p
	}
	aM = m.G5
	if f != aM {
		goto E
	}
p:
	aN = m.G11
	Z = base.B2i32(f == aN)
F:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if Z == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	r = aO
k:
	if 1073741823 < r {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
G:
	ac = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, aQ, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g != 0 {
		goto v
	}
	j = 12
	goto b
H:
	if i == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto c
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
I:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483647), B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto s
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if d != 0 {
		goto x
	}
	j = 10
	goto b
g:
	if l2 != 1 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
	c = p
	goto d
h:
	ao = m.G1
	ap = Fn3859(m, l3, l1+l2<<2, b+56, b+52, l2, t, ao+62335)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < 0 {
		goto H
	}
	if l2 != 0 {
		c = i
		goto d
	}
	if i != 0 {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 62335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	aq = m.G13
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+88888, b+32)
	a = m.M
	goto c
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = y + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		j = k
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		j = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	j = k
	goto b
y:
	G = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= G {
		H = G
		goto z
	}
	k = 10
	l = d
	goto f
B:
	P = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= P {
		Q = P
		goto C
	}
	k = 11
	l = e
	goto f
E:
	W = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= W {
		Z = W
		goto F
	}
	k = 11
	l = f
	goto f
}
func Fn4619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, C, aK, h, S, T, aL, aM, aN int32
	var U, c, aO, V, aP, W, aQ, aR, d, p, X, aS, aT, D, E, Y int32
	var Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j, q int32
	var al, am, r, an, ao, k, s, aU, aV, aW, t, ap, aq, u, ar, as int32
	var at, l int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+88888, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	at = m.G1
	Fn4549(m, at+5442, 72, at+1018)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 5591
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 18628
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+88888, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[134])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[135])))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, C, aK)
	a = m.M
	if h == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	c = h
l:
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[136])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto w
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aQ
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G28
	if aS == aT {
		goto z
	}
	i = d
	g = 0
	ac = b + 60
	ad = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ae = Fn4542(m, i, ac, ad)
	a = m.M
	if g == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
D:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		k = z
		goto b
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto D
	}
	B = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 72 + B<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		k = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	aB = m.G1
	aC = Fn4594(m, l3, G, b+56, b+72, l2, n, aB+5591)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	ax = Fn4594(m, l3, G, b+56, b+72, l2, n, aw+5591)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn4549(m, ak+5442, 73, ak+1018)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, T, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4551(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aR = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aR
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	i = D
	g = E
	ac = b + 56
	ad = 2
	goto A
}
func Fn4883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, aC, c, j, aD, aE, z, aF, aG, aH, aI, A, r, aJ, B, aK int32
	var aL, d, o, aM, aN, aO, aP, C, D, E, F, aQ, G, s, aR, H int32
	var aS, aT, g, I, J, aU, aV, aW, K, L, t, N, O, P, Q, aX int32
	var u, aY, k, R, S, aZ, a0, a1, T, U, V, W, e, a2, X, v int32
	var a3, Y, a4, a5, f, a6, Z, a7, aa, a8, a9, h, ab, ac, ba, bb int32
	var w, x, ad, ae, af, ag, i, l, ah, ai, bc, aj, n, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, p, au, av, aw, ax, q, ay, az, b int32
	var bd, aA, be, aB int32
	y = 0
	aC = m.G0
	c = aC - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aD {
	case 0:
		goto r
	case 1:
		goto s
	default:
		aB = y
	}
t:
	m.G0 = c + 16
	return aB
g:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = be
	goto t
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4662(m, l0)
	a = m.M
	goto g
a:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bd == 0 {
		goto b
	}
	aA = m.G1
	Fn4831(m)
	a = m.M
	Fn4649(m, aA+58093, b, aA+1526)
	a = m.M
	goto b
c:
	a2 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[140])))
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if Y == 0 {
		goto u
	}
	a4 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, v, X)
	a = m.M
	f = a4
v:
	if f == 0 {
		goto h
	}
	a6 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[141])))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if aa == 0 {
		goto w
	}
	a8 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, f, Z)
	a = m.M
	h = a8
x:
	if h == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G28
	if ba == bb {
		goto y
	}
	i = 0
	l = e
	ah = c + 4
	ai = -2147483646
z:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	aj = 0
	n = Fn4644(m, l, ah, ai, aj)
	a = m.M
	if i == aj {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aq = 488
	if n == 0 {
		b = aq
		goto a
	}
	ar = Fn4880(m, l0, n, c+12)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if ar == 1 {
		goto A
	}
	if ar != 0 {
		b = aq
		goto a
	}
	goto b
B:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = o
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = o
	goto a
s:
	if l2 != 0 {
		goto C
	}
	b = 488
	goto a
r:
	aE = m.G5
	if l2 == aE {
		goto D
	}
	z = 485
	if l2 == 0 {
		b = z
		goto a
	}
	aF = m.G1
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+48817)
	a = m.M
	b = z
	goto a
D:
	aI = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[137])))
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if B == 0 {
		goto E
	}
	aK = m.T0[B].(func(*base.Module, int32, int32) int32)(m, r, A)
	a = m.M
	d = aK
F:
	o = 486
	if d == 0 {
		b = o
		goto a
	}
	aM = m.G11
	if d == aM {
		goto m
	}
	aN = m.G12
	if d == aN {
		goto m
	}
	aO = m.G5
	if d != aO {
		goto G
	}
m:
	aP = m.G11
	D = base.B2i32(d == aP)
H:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto n
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if D == 0 {
		goto I
	}
	aQ = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[140])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if H == 0 {
		goto J
	}
	aS = m.T0[H].(func(*base.Module, int32, int32) int32)(m, s, G)
	a = m.M
	g = aS
K:
	I = 487
	if g == 0 {
		b = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
L:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	K = m.Env.PyObject_VectorcallMethod(m, aW, c, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto e
	}
	t = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		O = t
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto e
	}
	O = N
M:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if K == 0 {
		b = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	goto b
E:
	aL = m.Env.PyObject_GetAttr(m, r, A)
	a = m.M
	d = aL
	goto F
G:
	C = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if C < 0 {
		goto B
	}
	D = C
	goto H
I:
	Q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[138])))
	u = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[139])))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aX, u, aY)
	a = m.M
	if k == 0 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		e = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
	e = k
	goto c
J:
	aT = m.Env.PyObject_GetAttr(m, s, G)
	a = m.M
	g = aT
	goto K
N:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto o
	}
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, S, a0)
	a = m.M
	if a1 != 0 {
		goto O
	}
	b = 488
	goto a
o:
	T = Fn4652(m, u)
	a = m.M
	if T != 0 {
		e = T
		goto c
	}
	b = 488
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	goto b
u:
	a5 = m.Env.PyObject_GetAttr(m, v, X)
	a = m.M
	f = a5
	goto v
h:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	q = 488
	if f == 0 {
		b = q
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		b = q
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = q
	goto a
w:
	a9 = m.Env.PyObject_GetAttr(m, f, Z)
	a = m.M
	h = a9
	goto x
y:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ae + 1
R:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	i = x
	l = w
	ah = c
	ai = 3
	goto z
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn4898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, az, b, aA, x, y, E, z, aB, aC, e, s, aD, aE, aF, t int32
	var F, l, G, aG, A, aH, n, H, u, aI, aJ, aK, I, J, K, aL int32
	var aM, aN, L, c, aO, N, aP, O, aQ, aR, d, B, P, Q, R, aS int32
	var aT, aU, aV, aW, aX, aY, f, S, T, aZ, a0, v, g, U, V, W int32
	var X, a1, Y, C, a2, Z, h, o, p, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, k, i, j, ap, aq, ar, as, at int32
	var au, av, q, w, aw, ax, ay, r int32
	var a3 int64
	_, _, _ = aF, aK, aW
	D = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	aA = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	if l3 == D {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 568
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 89434
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+88888, b+16)
	a = m.M
b:
	ay = m.G1
	Fn4649(m, ay+535, 565, ay+1526)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		r = q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		r = q
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto c
a:
	av = m.G1
	Fn4649(m, av+535, 566, av+1526)
	a = m.M
	q = 0
	goto k
d:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[144])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto v
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l, N)
	a = m.M
	d = aQ
w:
	B = 0
	if d != 0 {
		goto x
	}
	k = c
	i = 0
	j = B
e:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if i == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if j == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
y:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto z
	}
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, K, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	L = Fn4652(m, A)
	a = m.M
	if L == 0 {
		goto a
	}
	c = L
	goto d
A:
	if e == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	G = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	A = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[143])))
	aH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aG, A, aH)
	a = m.M
	if n == 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	c = n
	goto d
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	l = t
	goto g
j:
	z = 0
	aB = m.G1
	aC = Fn4767(m, l3, l1+l2<<2, b+72, z, b+68, l2, x, aB+568, z)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC < z {
		goto A
	}
	if l2 != 0 {
		l = e
		goto g
	}
	if e != 0 {
		l = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 568
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 89434
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+88888, b+48)
	a = m.M
	goto b
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto j
v:
	aR = m.Env.PyObject_GetAttr(m, l, N)
	a = m.M
	d = aR
	goto w
x:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+56))
	if Q == 0 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 0 {
		goto E
	}
D:
	aS = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = m.G1
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, aT+52105, b)
	a = m.M
	k = c
	i = d
	j = B
	goto e
E:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[145])))
	f = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, aY)
	a = m.M
	if f == 0 {
		k = c
		i = d
		j = B
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G28
	if aZ != a0 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
G:
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = V + 1
H:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	a1 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[146])))
	if Y == 0 {
		goto I
	}
	h = Y
	o = v
	p = g
	aa = b + 72
	ab = 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
K:
	ad = m.Env.PyObject_Vectorcall(m, o, aa, ab, h)
	a = m.M
	if p == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if ad == 0 {
		goto a
	}
	q = ad
	goto k
r:
	k = ao
	i = 0
	j = f
	goto e
I:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ao = v
	goto r
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	a2 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[146])))
	if Z == C {
		ao = c
		goto r
	}
	h = Z
	o = c
	p = C
	aa = b + 76
	ab = -2147483648
	goto J
}
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aB, b, E, v, w, F, x, G, y, H, aC, aD, I, aE, J int32
	var aF, K, j, aG, z, aH, k, L, A, B, N, C, O, aI, P, aJ int32
	var Q, h, aK, R, S, aL, aM, aN, c, aO, T, U, e, aP, V, aQ int32
	var aR, W, X, aS, aT, aU, aV, Y, Z, aa, aW, D, ab, aX, aY, d int32
	var aZ, ac, a0, ad, a1, a2, ae, af, ag, ah, ai, aj, l, ak, al, f int32
	var am, g, n, an, ao, o, ap, aq, p, ar, as, at, q, a3, a4, a5 int32
	var r, au, av, s, aw, ax, t, ay, az, aA, i int32
	var a6, a7 int64
	_, _, _ = aK, aN, a5
	u = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == u {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 18628
	aK = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	R = h + 4318
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto x
	}
	S = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, h+88888, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aA = m.G1
	Fn4941(m, aA+65788, 24, aA+1282)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 18628
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, q+88888, b+32)
	a = m.M
	goto e
a:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[149])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if V == 0 {
		goto z
	}
	aQ = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, e, T, U)
	a = m.M
	W = aQ
A:
	X = 0
	if X <= W {
		goto B
	}
	f = 25
b:
	am = m.G1
	Fn4941(m, am+65788, f, am+1282)
	a = m.M
	g = X
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		i = g
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		i = g
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = g
	goto d
k:
	switch l2 + -2 {
	case 0:
		A = u
		goto q
	case 1:
		goto C
	default:
		goto u
	}
l:
	aC = m.G1
	aD = Fn4981(m, l3, l1+l2<<2, b+64, b+80, l2, v, aC+68419)
	a = m.M
	if aD < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		j = I
		goto D
	}
	aE = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < J {
		goto E
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = J + 1
E:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	j = K
D:
	if 1 < uint32(l2) {
		c = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aG == 0 {
		at = l2
		goto o
	}
	z = l2 + 1
	if z == 2 {
		c = j
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+80+z<<2)))
	if aH == 0 {
		at = z
		goto o
	}
	c = j
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if A != 0 {
		c = A
		goto a
	}
	aI = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < P {
		goto K
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = P + 1
K:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	c = Q
	goto a
C:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	A = k
	goto q
v:
	R = h + 5029
	goto w
x:
	S = 2
	goto y
z:
	aR = m.Env.PyObject_SetAttr(m, e, T, U)
	a = m.M
	W = aR
	goto A
B:
	aS = m.G11
	if c == aS {
		goto r
	}
	aT = m.G12
	if c == aT {
		goto r
	}
	aU = m.G5
	if c != aU {
		goto M
	}
r:
	aV = m.G11
	Z = base.B2i32(c == aV)
N:
	if Z == 0 {
		goto O
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
	d = c
j:
	aZ = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[151])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ad == 0 {
		goto P
	}
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, d)
	a = m.M
	ae = a1
Q:
	if ae < 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		g = ah
		goto p
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	g = aj
	goto p
M:
	Y = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto N
	}
	f = 26
	goto b
O:
	aW = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[150])))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		d = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[150])))
	d = aY
	goto j
P:
	a2 = m.Env.PyObject_SetAttr(m, e, ac, d)
	a = m.M
	ae = a2
	goto Q
R:
	l = 26
	if d == 0 {
		f = l
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		f = l
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = l
	goto b
}
func Fn6040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, az, b, H, l, I, y, J, z, K, aA, aB, A, aC, aD, aE int32
	var aF, n, aG, aH, aI, aJ, aK, L, B, C, N, aL, O, P, D, e int32
	var f, aM, aN, aO, aP, Q, o, R, aQ, aR, aS, aT, aU, S, p, E int32
	var F, T, aV, U, V, g, aW, aX, W, X, Y, Z, c, aa, ab, ac int32
	var aY, h, aZ, a0, a1, a2, a3, q, ad, ae, i, af, ag, ah, ai, aj int32
	var ak, d, r, al, am, s, an, ao, t, ap, aq, j, u, a4, a5, a6 int32
	var v, ar, as, w, at, au, x, av, aw, ax, k int32
	var a7, a8, ay int64
	_, _, _, _, _ = aF, aI, aU, aW, a6
	G = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	H = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	if l3 == G {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 18628
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+88888, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ax = m.G1
	Fn5875(m, ax+33791, 179, ax+1686)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+88888, b+64)
	a = m.M
	goto a
t:
	j = e + 2
	goto b
u:
	j = e + 3
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o != 0 {
		goto v
	}
	R = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, R+81565, b+48)
	a = m.M
	goto a
n:
	L = (2 - l2) & 3
	if L == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 112 + l2<<2
	N = L
x:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL == 0 {
		j = B
		goto b
	}
	O = B + 1
	P = N + -1
	if P != 0 {
		B = O
		C = C + 4
		N = P
		goto x
	}
	D = O
w:
	if uint32(l2+1) < 3 {
		goto h
	}
	e = D
	f = b + 112 + D<<2
y:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 0 {
		j = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aN != 0 {
		goto z
	}
	j = e + 1
	goto b
q:
	aJ = m.G1
	aK = Fn6007(m, l3, I, b+96, b+112, l2, l, aJ+33893)
	a = m.M
	if aK < 0 {
		goto a
	}
	goto n
l:
	if l2 != 2 {
		goto s
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 33893
	aC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, A+81565, b)
	a = m.M
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	aA = m.G1
	aB = Fn6007(m, l3, I, b+96, b+112, l2, l, aA+33893)
	a = m.M
	if aB < 0 {
		goto a
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	goto m
z:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aO == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aP == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto y
	}
	goto h
v:
	S = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[155])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[156])))
	if T < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aV != 20 {
		goto o
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[156]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+803732+V<<2)+1144))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(g))) = ay
	aW = m.Env.PyObject_Init(m, g, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
F:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	q = Fn6014(m, aZ, aY+3172, a0, c, a1, a2, a3)
	a = m.M
	if q == 0 {
		i = c
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = q
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = q
		ak = c
		goto p
	}
	d = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		k = d
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		k = d
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
p:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto e
i:
	af = m.G1
	Fn5875(m, af+33791, 179, af+1686)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto e
	}
	aj = ai
	ak = i
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+152))
	W = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if W != 0 {
		c = W
		goto C
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto i
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto i
}
func Fn6044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, az, b, I, l, J, y, K, z, L, aA, aB, A, aC, aD, aE int32
	var aF, n, aG, aH, aI, aJ, aK, N, B, C, O, aL, P, Q, D, e int32
	var f, aM, aN, aO, aP, R, o, S, aQ, aR, aS, aT, aU, T, p, E int32
	var F, U, aV, V, W, g, aW, aX, X, Y, Z, aa, c, ab, ac, ad int32
	var aY, h, aZ, a0, a1, a2, a3, q, ae, af, i, ag, ah, ai, aj, ak int32
	var al, d, r, am, an, s, ao, ap, t, aq, ar, j, u, a4, a5, a6 int32
	var v, as, at, w, au, av, x, aw, ax, ay, k int32
	var a7, a8, G int64
	_, _, _, _, _ = aF, aI, aU, aW, a6
	H = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	I = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	if l3 == H {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto l
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 18628
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+88888, b+16)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if x == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ay = m.G1
	Fn5875(m, ay+33853, 212, ay+1686)
	a = m.M
	k = 0
d:
	m.G0 = b + 128
	return k
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+88888, b+64)
	a = m.M
	goto a
t:
	j = e + 2
	goto b
u:
	j = e + 3
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o != 0 {
		goto v
	}
	S = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 33893
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, S+81565, b+48)
	a = m.M
	goto a
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 112 + l2<<2
	O = N
x:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL == 0 {
		j = B
		goto b
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto x
	}
	D = P
w:
	if uint32(l2+1) < 3 {
		goto h
	}
	e = D
	f = b + 112 + D<<2
y:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 0 {
		j = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aN != 0 {
		goto z
	}
	j = e + 1
	goto b
q:
	aJ = m.G1
	aK = Fn6007(m, l3, J, b+96, b+112, l2, l, aJ+33893)
	a = m.M
	if aK < 0 {
		goto a
	}
	goto n
l:
	if l2 != 2 {
		goto s
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 33893
	aC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, A+81565, b)
	a = m.M
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	aA = m.G1
	aB = Fn6007(m, l3, J, b+96, b+112, l2, l, aA+33893)
	a = m.M
	if aB < 0 {
		goto a
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	goto m
z:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aO == 0 {
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aP == 0 {
		goto u
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto h
v:
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[162])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[163])))
	if U < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aV != 24 {
		goto o
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[163]))) = W
	g = *(*int32)(unsafe.Add(a, uint32(V+803732+W<<2)+1180))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	aW = m.Env.PyObject_Init(m, g, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
F:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[164])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	q = Fn6014(m, aZ, aY+3173, a0, c, a1, a2, a3)
	a = m.M
	if q == 0 {
		i = c
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		d = q
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af == 0 {
		ak = q
		al = c
		goto p
	}
	d = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if s == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if t == 0 {
		k = d
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		k = d
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = d
	goto d
p:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	d = ak
	goto e
i:
	ag = m.G1
	Fn5875(m, ag+33853, 212, ag+1686)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		d = 0
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	aj = 0
	if ai != 0 {
		d = aj
		goto e
	}
	ak = aj
	al = i
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+152))
	X = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if X != 0 {
		c = X
		goto C
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto i
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto i
}
func Fn6650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, N, aE, r, O, A, P, B, Q, C, aF, aG, D, R, E int32
	var S, s, aH, aI, aJ, F, aK, aL, T, G, H, U, aM, V, W, I int32
	var k, l, aN, aO, aP, aQ, X, Y, t, c, aR, J, aS, n, Z, aa int32
	var aT, aU, aV, ab, i, ac, ad, ae, af, ag, ah, K, aW, ai, aX, aj int32
	var aY, aZ, e, ak, a0, al, a1, am, a2, a3, j, d, an, ao, ap, aq int32
	var o, ar, u, v, as, L, at, f, g, au, av, h, w, aw, ax, p int32
	var x, a4, a5, a6, y, ay, az, z, aA, aB, aC, q int32
	var a7 int64
	_, _ = aJ, a6
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	a7 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto j
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+88888, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aC = m.G1
	Fn6328(m, aC+76295, 751, aC+2057)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 18628
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+88888, b+32)
	a = m.M
	goto c
v:
	p = k + 2
	goto b
w:
	p = k + 3
	goto b
f:
	Y = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[168])))
	J = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[169])))
	aS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aR, J, aS)
	a = m.M
	if n == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		i = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	i = n
l:
	ac = m.Env.PyObject_IsInstance(m, t, i)
	a = m.M
	if ac == -1 {
		ar = i
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ac != 0 {
		goto y
	}
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		K = af
		goto z
	}
	ah = m.G12
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	K = ah
z:
	if c != 0 {
		f = c
		g = K
		goto a
	}
	h = K
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = h
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		q = h
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = h
	goto e
o:
	T = (2 - l2) & 3
	if T == 0 {
		I = l2
		goto A
	}
	G = l2
	H = b + 72 + l2<<2
	U = T
B:
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if aM == 0 {
		p = G
		goto b
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		G = V
		H = H + 4
		U = W
		goto B
	}
	I = V
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = I
	l = b + 72 + I<<2
C:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN == 0 {
		p = k
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aO != 0 {
		goto D
	}
	p = k + 1
	goto b
s:
	F = 0
	aK = m.G1
	aL = Fn6525(m, l3, O, b+56, F, b+72, l2, r, aK+76573, F)
	a = m.M
	if aL < F {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = 0
	aF = m.G1
	aG = Fn6525(m, l3, O, b+56, C, b+72, l2, r, aF+76573, C)
	a = m.M
	if aG < C {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto k
D:
	aP = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aQ == 0 {
		goto w
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto C
	}
	goto f
a:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		h = g
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		h = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
	goto g
h:
	Fn6289(m, u)
	a = m.M
	Fn6289(m, v)
	a = m.M
	as = m.G1
	Fn6328(m, as+76295, 752, as+2057)
	a = m.M
	L = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == L {
		h = L
		goto g
	}
	f = at
	g = L
	goto a
m:
	u = ar
	v = 0
	goto h
p:
	ar = 0
	goto m
x:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto I
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, aa, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ab = Fn6335(m, J)
	a = m.M
	if ab == 0 {
		goto p
	}
	i = ab
	goto l
y:
	aW = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[170])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aj == 0 {
		goto J
	}
	aY = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	e = aY
K:
	ak = 0
	if e != 0 {
		goto L
	}
	u = 0
	v = ak
	goto h
J:
	aZ = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	e = aZ
	goto K
L:
	a0 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[170])))
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if am == 0 {
		goto M
	}
	a2 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, t, al)
	a = m.M
	j = a2
N:
	if j == 0 {
		u = e
		v = ak
		goto h
	}
	d = Fn6588(m, e, j)
	a = m.M
	if d != 0 {
		goto O
	}
	u = e
	v = j
	goto h
M:
	a3 = m.Env.PyObject_GetAttr(m, t, al)
	a = m.M
	j = a3
	goto N
O:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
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
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		f = c
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		f = c
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = d
	goto a
}
func Fn7178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aE, b, K, z, A, L, B, N, C, O, aF, aG, P, aH, k int32
	var Q, l, aI, D, aJ, n, R, E, F, S, G, T, aK, o, U, g int32
	var aL, V, W, aM, aN, aO, e, X, p, H, I, Y, aP, Z, aa, f int32
	var aQ, aR, ab, ac, ad, ae, c, af, ag, ah, aS, h, aT, aU, aV, aW int32
	var aX, q, ai, aj, i, ak, al, am, an, ao, ap, d, r, aq, ar, s int32
	var as, at, t, au, av, aw, u, aY, aZ, a0, v, ax, ay, w, az, aA int32
	var x, aB, aC, aD, j int32
	var a1, a2, J int64
	_, _, _, _ = aL, aO, aQ, a0
	y = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == y {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 31437
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 18628
	aL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 4318
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+88888, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aD = m.G1
	Fn6933(m, aD+31406, 177, aD+944)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 31437
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+88888, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[174])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[175])))
	if Y < 1 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aP != 24 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[175]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+811844+aa<<2)+1444))
	J = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	aQ = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
B:
	aS = m.G2
	h = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	q = Fn7137(m, aT, aS+3807, aU, c, aV, aW, aX)
	a = m.M
	if q == 0 {
		i = c
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = q
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = q
		goto q
	}
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		j = d
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		j = d
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = d
	goto c
k:
	switch l2 + -2 {
	case 0:
		E = y
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aF = m.G1
	aG = Fn7124(m, l3, l1+l2<<2, b+64, b+80, l2, z, aF+31437)
	a = m.M
	if aG < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P != 0 {
		l = P
		goto D
	}
	aH = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[173])))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = k
D:
	if 1 < uint32(l2) {
		e = l
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aI == 0 {
		aw = l2
		goto o
	}
	D = l2 + 1
	if D == 2 {
		e = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+80+D<<2)))
	if aJ == 0 {
		aw = D
		goto o
	}
	e = l
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto m
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto n
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		e = E
		goto a
	}
	aK = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[173])))
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	e = o
	goto a
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	E = n
	goto r
u:
	V = g + 5029
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto d
h:
	ak = m.G1
	Fn6933(m, ak+31406, 177, ak+944)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto d
	}
	ao = i
	ap = an
	goto q
p:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ab = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto h
}
func Fn7312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, v, aD, k, J, w, K, x, L, y, N, z, O, A, aE int32
	var aF, B, P, C, Q, D, R, E, S, l, aG, aH, aI, F, aJ, aK int32
	var T, U, G, V, H, aL, W, X, I, f, g, aM, aN, aO, aP, Y int32
	var Z, d, e, c, aQ, aR, aa, ab, ac, ad, aS, aT, aU, aV, n, ae int32
	var af, ag, ah, aW, aX, aY, aZ, o, ai, aj, h, p, ak, al, am, an int32
	var ao, ap, aq, ar, i, q, a0, a1, a2, r, as, at, s, au, av, t int32
	var aw, ax, u, ay, az, aA, j int32
	var aB, a3, a4 int64
	_, _ = aI, a2
	aC = m.G0
	b = aC - 112
	m.G0 = b
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aB
	v = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	a3 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 41902
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, l+88888, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aA = m.G1
	Fn7211(m, aA+41885, 272, aA+2436)
	a = m.M
	j = 0
d:
	m.G0 = b + 112
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 41902
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+88888, b+32)
	a = m.M
	goto b
y:
	i = g + 2
	goto a
z:
	i = g + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+87)))
	if aR&1 == 0 {
		goto A
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if ac == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto o
	}
	aS = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	n = aS
p:
	if n != 0 {
		h = n
		goto q
	}
	ai = 274
B:
	aj = m.G1
	Fn7211(m, aj+41885, ai, aj+2436)
	a = m.M
	h = 0
q:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if e == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if d == 0 {
		j = h
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		j = h
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto d
s:
	T = 0
	U = (T - l2) & 3
	if U == T {
		I = l2
		goto C
	}
	G = b + 96 + l2<<2
	V = U
	H = l2
D:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if aL == 0 {
		i = H
		goto a
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		G = G + 4
		V = X
		H = W
		goto D
	}
	I = W
C:
	if uint32(l2+-1) < 3 {
		goto e
	}
	f = b + 96 + I<<2
	g = I
E:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 0 {
		i = g
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aN != 0 {
		goto F
	}
	i = g + 1
	goto a
v:
	F = 0
	aJ = m.G1
	aK = Fn7273(m, l3, J, b+64, F, b+96, l2, k, aJ+41902, F)
	a = m.M
	if aK < F {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = 0
	aE = m.G1
	aF = Fn7273(m, l3, J, b+64, A, b+96, l2, k, aE+41902, A)
	a = m.M
	if aF < A {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto m
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto n
F:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aO == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aP == 0 {
		goto z
	}
	Y = 4
	Z = g + Y
	if Z != Y {
		f = f + 16
		g = Z
		goto E
	}
	goto e
A:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	if ag == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto t
	}
	aW = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	o = aW
u:
	if o != 0 {
		h = o
		goto q
	}
	ai = 276
	goto B
o:
	if ab == 0 {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if aT != 0 {
		aU = Fn7290(m, e, c)
		a = m.M
		n = aU
		goto p
	}
O:
	aV = Fn7291(m, e, c)
	a = m.M
	n = aV
	goto p
t:
	if af == 0 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if aX != 0 {
		aY = Fn7290(m, d, c)
		a = m.M
		o = aY
		goto u
	}
P:
	aZ = Fn7291(m, d, c)
	a = m.M
	o = aZ
	goto u
}
func Fn7316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, H, ax, n, I, v, J, w, K, x, ay, az, y, L, z int32
	var N, o, aA, aB, aC, A, aD, aE, O, B, C, P, aF, Q, R, D int32
	var e, f, aG, aH, aI, aJ, S, T, aK, aL, E, aM, h, U, V, aN int32
	var aO, aP, W, c, aQ, X, aR, Y, aS, aT, d, p, Z, aU, aV, F int32
	var G, aa, ab, ac, ad, i, g, ae, af, ag, ah, ai, aj, ak, al, am int32
	var j, q, an, ao, r, ap, aq, k, s, aW, aX, aY, t, ar, as, u int32
	var at, au, av, l int32
	var aZ int64
	_, _ = aC, aY
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 44978
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+88888, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	av = m.G1
	Fn7211(m, av+44860, 296, av+2436)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 44978
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+88888, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[186])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[187])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aL, E, aM)
	a = m.M
	if h == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	c = h
l:
	aQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[188])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if Y == 0 {
		goto w
	}
	aS = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = aS
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	Z = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G28
	if aU == aV {
		goto z
	}
	i = d
	g = 0
	ae = b + 60
	af = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ag = Fn7206(m, i, ae, af)
	a = m.M
	if g == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ag == 0 {
		goto a
	}
	j = ag
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = j
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		l = j
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto C
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
D:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == 0 {
		k = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto D
	}
	D = Q
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
E:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		k = e
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	A = 0
	aD = m.G1
	aE = Fn7273(m, l3, I, b+56, A, b+72, l2, n, aD+44978, A)
	a = m.M
	if aE < A {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	ay = m.G1
	az = Fn7273(m, l3, I, b+56, x, b+72, l2, n, ay+44978, x)
	a = m.M
	if az < x {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
F:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto u
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto E
	}
	goto f
a:
	am = m.G1
	Fn7211(m, am+44860, 305, am+2436)
	a = m.M
	j = 0
	goto B
v:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn7214(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto l
w:
	aT = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = aT
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	al = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
L:
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
M:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	i = F
	g = G
	ae = b + 56
	af = 2
	goto A
}
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, u, aC, i, I, v, J, w, K, x, L, y, N, z, aD int32
	var aE, A, O, B, P, C, Q, D, R, j, aF, aG, aH, E, aI, aJ int32
	var S, T, F, U, G, aK, V, W, H, d, e, aL, aM, aN, aO, X int32
	var Y, c, Z, aa, aP, aQ, k, ab, ac, ad, ae, af, ag, ah, ai, f int32
	var aj, ak, l, al, am, n, an, ao, o, ap, aq, g, p, aR, aS, aT int32
	var q, ar, as, r, at, au, s, av, aw, t, ax, ay, az, h int32
	var aA, aU, aV int64
	_, _ = aH, aT
	aB = m.G0
	b = aB - 112
	m.G0 = b
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	u = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, j+88888, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	az = m.G1
	Fn7925(m, az+63368, 236, az+2114)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 18628
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+88888, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
y:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aQ, b+64, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		f = af
		goto q
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	f = ah
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		h = f
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	S = 0
	T = (S - l2) & 3
	if T == S {
		H = l2
		goto A
	}
	F = b + 96 + l2<<2
	U = T
	G = l2
B:
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if aK == 0 {
		g = G
		goto a
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		F = F + 4
		U = W
		G = V
		goto B
	}
	H = V
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + H<<2
	e = H
C:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL == 0 {
		g = e
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aM != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	E = 0
	aI = m.G1
	aJ = Fn8017(m, l3, I, b+64, E, b+96, l2, i, aI+63478, E)
	a = m.M
	if aJ < E {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = 0
	aD = m.G1
	aE = Fn8017(m, l3, I, b+64, z, b+96, l2, i, aD+63478, z)
	a = m.M
	if aE < z {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aN == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aO == 0 {
		goto x
	}
	X = 4
	Y = e + X
	if Y != X {
		d = d + 16
		e = Y
		goto C
	}
	goto e
z:
	ai = m.G1
	Fn7925(m, ai+63368, 237, ai+2114)
	a = m.M
	f = 0
	goto q
}
func Fn8073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aI, b, aJ, F, G, T, H, aK, aL, g, q, aM, aN, aO, r int32
	var U, e, aP, V, aQ, W, aR, s, aS, aT, aU, X, Y, aV, h, n int32
	var aW, t, aX, aY, aZ, Z, c, aa, ab, a0, ac, a1, ad, a2, a3, i int32
	var I, ae, af, u, o, a4, ag, ah, ai, aj, v, a5, ak, al, a6, J int32
	var am, K, a7, d, w, L, x, j, y, an, ao, a8, z, ap, A, B int32
	var C, a9, aq, ba, ar, bb, as, bc, N, O, P, Q, at, bd, au, av int32
	var be, aw, f, R, bf, bg, bh, ax, bi, bj, ay, az, aA, aB, aC, k int32
	var l, aD, aE, D, E, aF, aG, aH, p int32
	var bk int64
	_, _, _ = aO, aU, a6
	S = 0
	aI = m.G0
	b = aI - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	aJ = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == S {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 89434
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+88888, b)
	a = m.M
a:
	aH = m.G1
	Fn7925(m, aH+74024, 313, aH+2114)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
h:
	n = 0
	if h == n {
		k = n
		l = n
		goto b
	}
	aW = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[195])))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = m.G10
	if aY == aZ {
		c = t
		goto r
	}
	Z = Fn8033(m, t, aX)
	a = m.M
	if Z == 0 {
		goto i
	}
	c = Z
r:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	a0 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[196])))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ad == 0 {
		goto s
	}
	a2 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	i = a2
t:
	if i == 0 {
		goto k
	}
	I = m.Env.PyObject_Size(m, i)
	a = m.M
	if I == -1 {
		k = i
		l = c
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	u = I
	o = b + 113
u:
	a4 = m.G1
	ag = 100
	ah = base.I32_div_s(u, ag)
	ai = u - ah*ag
	aj = ai >> 31
	v = ai ^ aj - aj
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+468592+v<<1))))
	*(*uint16)(unsafe.Add(a, uint32(o+-3))) = uint16(a5)
	ak = o + -2
	if 198 < uint32(u+99) {
		u = ah
		o = ak
		goto u
	}
	al = o + -3
	a6 = base.B2i32(uint32(v) < 10)
	if uint32(v) < 10 {
		goto v
	}
	J = al
w:
	am = b + 112 - J
	if -1 < I {
		d = am
		w = J
		goto x
	}
	if uint32(v) < 10 {
		goto y
	}
	K = o + -4
z:
	a7 = 45
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(a7)
	d = am + 1
	w = K
x:
	if d == 1 {
		goto A
	}
	L = 0
	if L < d {
		goto B
	}
	x = L
C:
	j = m.Env.PyUnicode_New(m, x, int32(127))
	a = m.M
	if j == 0 {
		k = L
		l = c
		goto b
	}
	y = x - d
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if an&32 == 0 {
		goto D
	}
	if an&64 != 0 {
		goto E
	}
	ao = 28
F:
	z = j + ao
G:
	if y < 1 {
		goto m
	}
	if y == 0 {
		goto m
	}
	base.MemoryFill(m, z, int32(32), y)
m:
	if d < 1 {
		f = j
		goto d
	}
	ap = d & 3
	if uint32(d) < 4 {
		O = 0
		goto H
	}
	A = 0
I:
	B = z + y + A
	C = w + A
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(a9)
	aq = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(C+aq))))
	*(*uint8)(unsafe.Add(a, uint32(B+aq))) = uint8(ba)
	ar = 2
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C+ar))))
	*(*uint8)(unsafe.Add(a, uint32(B+ar))) = uint8(bb)
	as = 3
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(C+as))))
	*(*uint8)(unsafe.Add(a, uint32(B+as))) = uint8(bc)
	N = A + 4
	if d&2147483644 != N {
		A = N
		goto I
	}
	if ap == 0 {
		f = j
		goto d
	}
	O = N
H:
	P = z + (O + x - d)
	Q = w + O
	at = ap
J:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bd)
	au = 1
	av = at + -1
	if av != 0 {
		P = P + au
		Q = Q + au
		at = av
		goto J
	}
	f = j
d:
	R = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = Fn8035(m, b+64, 5, bi+bj+15, ax<<25>>31+int32(uint32(ax)>>2)&7)
	a = m.M
	if ay != 0 {
		goto K
	}
	k = f
	l = c
b:
	Fn7909(m, k)
	a = m.M
	Fn7909(m, l)
	a = m.M
	aD = m.G1
	Fn7925(m, aD+74024, 314, aD+2114)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		p = n
		goto c
	}
	D = aE
	E = n
L:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aF {
		p = E
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aG
	if aG != 0 {
		p = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	p = E
	goto c
M:
	aV = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	h = aV
	goto h
N:
	if g == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[194])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto M
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	h = aR
	goto h
f:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	e = r
	goto e
g:
	H = 0
	aK = m.G1
	aL = Fn8017(m, l3, l1+l2<<2, b+64, H, b+60, l2, F, aK+74669, H)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aL < H {
		goto N
	}
	if l2 != 0 {
		e = g
		goto e
	}
	if g != 0 {
		e = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 89434
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+88888, b+32)
	a = m.M
	goto a
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto g
i:
	k = h
	l = 0
	goto b
s:
	a3 = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	i = a3
	goto t
k:
	k = 0
	l = c
	goto b
v:
	J = ak
	goto w
y:
	K = al
	goto z
A:
	be = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	aw = m.Env.PyUnicode_FromOrdinal(m, be)
	a = m.M
	if aw == 0 {
		goto k
	}
	f = aw
	goto d
B:
	x = d
	goto C
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	z = a8
	goto G
E:
	ao = 20
	goto F
K:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	D = e
	E = ay
	goto L
}
func Fn8094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, u, aC, i, I, v, J, w, K, x, L, y, N, z, aD int32
	var aE, A, O, B, P, C, Q, D, R, j, aF, aG, aH, E, aI, aJ int32
	var S, T, F, U, G, aK, V, W, H, d, e, aL, aM, aN, aO, X int32
	var Y, c, Z, aa, aP, aQ, k, ab, ac, ad, ae, af, ag, ah, ai, f int32
	var aj, ak, l, al, am, n, an, ao, o, ap, aq, g, p, aR, aS, aT int32
	var q, ar, as, r, at, au, s, av, aw, t, ax, ay, az, h int32
	var aA, aU, aV int64
	_, _ = aH, aT
	aB = m.G0
	b = aB - 112
	m.G0 = b
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	u = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, j+88888, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	az = m.G1
	Fn7925(m, az+63394, 537, az+2114)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 18628
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+88888, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
y:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aQ, b+64, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		f = af
		goto q
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	f = ah
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		h = f
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	S = 0
	T = (S - l2) & 3
	if T == S {
		H = l2
		goto A
	}
	F = b + 96 + l2<<2
	U = T
	G = l2
B:
	aK = *(*int32)(unsafe.Add(a, uint32(F)))
	if aK == 0 {
		g = G
		goto a
	}
	V = G + 1
	W = U + -1
	if W != 0 {
		F = F + 4
		U = W
		G = V
		goto B
	}
	H = V
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + H<<2
	e = H
C:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL == 0 {
		g = e
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aM != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	E = 0
	aI = m.G1
	aJ = Fn8017(m, l3, I, b+64, E, b+96, l2, i, aI+63478, E)
	a = m.M
	if aJ < E {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = 0
	aD = m.G1
	aE = Fn8017(m, l3, I, b+64, z, b+96, l2, i, aD+63478, z)
	a = m.M
	if aE < z {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aN == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aO == 0 {
		goto x
	}
	X = 4
	Y = e + X
	if Y != X {
		d = d + 16
		e = Y
		goto C
	}
	goto e
z:
	ai = m.G1
	Fn7925(m, ai+63394, 538, ai+2114)
	a = m.M
	f = 0
	goto q
}
func Fn8163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, G, ax, n, H, t, I, u, J, v, ay, az, w, K, x int32
	var L, o, aA, aB, aC, y, aD, aE, N, z, A, O, aF, P, Q, B int32
	var g, h, aG, aH, aI, aJ, R, aK, i, d, C, aL, c, S, D, T int32
	var E, aM, aN, F, aO, aP, e, U, aQ, aR, p, V, W, X, Y, Z int32
	var aa, aS, ab, aT, ac, aU, aV, ad, ae, af, ag, ah, ai, aj, ak, j int32
	var al, am, f, an, ao, ap, aq, k, q, aW, aX, aY, r, ar, as, s int32
	var at, au, av, l int32
	var aZ int64
	_, _ = aC, aY
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto l
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 31510
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+88888, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	av = m.G1
	Fn7925(m, av+31493, 1361, av+2114)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 31510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+88888, b+32)
	a = m.M
	goto b
t:
	k = g + 2
	goto a
u:
	k = g + 3
	goto a
e:
	aK = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = 0
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[202])))
	c = Fn7921(m, aL, C, C)
	a = m.M
	if c != 0 {
		goto v
	}
	S = m.G1
	Fn7925(m, S+31493, 1367, S+2114)
	a = m.M
	f = C
h:
	if d == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if i == 0 {
		l = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		l = f
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = f
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	O = N
x:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if aF == 0 {
		k = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 56 + B<<2
y:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if aG == 0 {
		k = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aH != 0 {
		goto z
	}
	k = g + 1
	goto a
q:
	y = 0
	aD = m.G1
	aE = Fn8017(m, l3, H, b+64, y, b+56, l2, n, aD+31510, y)
	a = m.M
	if aE < y {
		goto b
	}
	goto m
k:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	ay = m.G1
	az = Fn8017(m, l3, H, b+64, v, b+56, l2, n, ay+31510, v)
	a = m.M
	if az < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto l
z:
	aI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aJ == 0 {
		goto u
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto y
	}
	goto e
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		E = D
		goto E
	}
	T = D + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	E = T
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aM = m.G44
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	F = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	e = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[205])))
	if e == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
G:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[206])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+64, int32(-2147483645), e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[207])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if ac == 0 {
		goto H
	}
	aU = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, d, ab, i)
	a = m.M
	ad = aU
I:
	ae = 0
	if ad < ae {
		goto J
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		j = af
		goto j
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	j = ah
j:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		f = j
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		f = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = j
	goto h
J:
	ak = m.G1
	Fn7925(m, ak+31493, 1370, ak+2114)
	a = m.M
	j = ae
	goto j
f:
	aj = m.G1
	Fn7925(m, aj+31493, 1368, aj+2114)
	a = m.M
	j = 0
	goto j
F:
	if 1073741823 < E {
		goto f
	}
	ai = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
H:
	aV = m.Env.PyObject_SetAttr(m, d, ab, i)
	a = m.M
	ad = aV
	goto I
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, G, ax, n, H, t, I, u, J, v, ay, az, w, K, x int32
	var L, o, aA, aB, aC, y, aD, aE, N, z, A, O, aF, P, Q, B int32
	var g, h, aG, aH, aI, aJ, R, aK, i, d, C, aL, c, S, D, T int32
	var E, aM, aN, F, aO, aP, e, U, aQ, aR, p, V, W, X, Y, Z int32
	var aa, aS, ab, aT, ac, aU, aV, ad, ae, af, ag, ah, ai, aj, ak, j int32
	var al, am, f, an, ao, ap, aq, k, q, aW, aX, aY, r, ar, as, s int32
	var at, au, av, l int32
	var aZ int64
	_, _ = aC, aY
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto l
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 50400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+88888, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	av = m.G1
	Fn7925(m, av+50383, 1383, av+2114)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 50400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+88888, b+32)
	a = m.M
	goto b
t:
	k = g + 2
	goto a
u:
	k = g + 3
	goto a
e:
	aK = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = 0
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[202])))
	c = Fn7921(m, aL, C, C)
	a = m.M
	if c != 0 {
		goto v
	}
	S = m.G1
	Fn7925(m, S+50383, 1389, S+2114)
	a = m.M
	f = C
h:
	if d == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if i == 0 {
		l = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		l = f
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = f
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 56 + l2<<2
	O = N
x:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if aF == 0 {
		k = z
		goto a
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto x
	}
	B = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 56 + B<<2
y:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if aG == 0 {
		k = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aH != 0 {
		goto z
	}
	k = g + 1
	goto a
q:
	y = 0
	aD = m.G1
	aE = Fn8017(m, l3, H, b+64, y, b+56, l2, n, aD+50400, y)
	a = m.M
	if aE < y {
		goto b
	}
	goto m
k:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto e
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = 0
	ay = m.G1
	az = Fn8017(m, l3, H, b+64, v, b+56, l2, n, ay+50400, v)
	a = m.M
	if az < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto l
z:
	aI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aJ == 0 {
		goto u
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto y
	}
	goto e
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		E = D
		goto E
	}
	T = D + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	E = T
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aM = m.G44
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	F = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	e = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[205])))
	if e == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
G:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[206])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+64, int32(-2147483645), e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[211])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if ac == 0 {
		goto H
	}
	aU = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, d, ab, i)
	a = m.M
	ad = aU
I:
	ae = 0
	if ad < ae {
		goto J
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		j = af
		goto j
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	j = ah
j:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		f = j
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		f = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = j
	goto h
J:
	ak = m.G1
	Fn7925(m, ak+50383, 1392, ak+2114)
	a = m.M
	j = ae
	goto j
f:
	aj = m.G1
	Fn7925(m, aj+50383, 1390, aj+2114)
	a = m.M
	j = 0
	goto j
F:
	if 1073741823 < E {
		goto f
	}
	ai = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
H:
	aV = m.Env.PyObject_SetAttr(m, d, ab, i)
	a = m.M
	ad = aV
	goto I
}
func Fn8168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, f, T, A, U, aK, V, W, j, aL, G, aM, X, Y, Z, aa int32
	var ab, b, ac, aN, H, aO, q, ad, ae, aP, aQ, aR, af, I, ag, aS int32
	var J, aT, r, ah, ai, aU, aV, aW, aj, c, aX, ak, aY, al, aZ, a0 int32
	var B, am, an, a1, a2, K, a3, a4, C, a5, a6, s, D, ao, ap, a7 int32
	var L, a8, a9, E, ba, bb, t, F, aq, ar, as, bc, N, bd, u, at int32
	var au, be, bf, bg, av, d, bh, aw, bi, ax, bj, bk, O, ay, az, bl int32
	var P, aA, aB, bm, Q, bn, v, aC, aD, bo, bp, bq, aE, R, w, br int32
	var bs, bt, bu, e, x, y, aF, g, h, i, l, n, o, p, aG, k int32
	var z, aH, aI int32
	var S int64
	_ = aL
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	T = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[212])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[213])))
	if U < 1 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aK != 28 {
		goto e
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[213]))) = W
	j = *(*int32)(unsafe.Add(a, uint32(V+820964+W<<2)+3224))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(j))) = S
	aL = m.Env.PyObject_Init(m, j, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	b = j
q:
	ac = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[214])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[215])))
	aO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aN, H, aO)
	a = m.M
	if q == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		I = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	I = q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[214])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[216])))
	aT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aS, J, aT)
	a = m.M
	if r == 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		c = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
	c = r
g:
	aX = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[215])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if al == 0 {
		goto t
	}
	aZ = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	B = aZ
u:
	if B != 0 {
		goto v
	}
	l = b
	n = 0
	o = c
	p = 1451
b:
	Fn7909(m, o)
	a = m.M
	Fn7909(m, n)
	a = m.M
	aG = m.G1
	Fn7925(m, aG+37260, p, aG+2114)
	a = m.M
	k = l
	z = 0
d:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	m.G0 = f + 16
	return z
a:
	l = g
	n = 0
	o = h
	p = i
	goto b
e:
	G = 0
	aM = *(*int32)(unsafe.Add(a, uint32(A)+152))
	X = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, A, G)
	a = m.M
	if X != 0 {
		b = X
		goto q
	}
	Y = 1445
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		g = Z
		h = G
		i = Y
		goto a
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	g = ab
	h = G
	i = Y
	goto a
c:
	aF = 0
	l = b
	n = aF
	o = aF
	p = y
	goto b
i:
	y = 1450
	goto c
r:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto w
	}
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, ae, aQ)
	a = m.M
	if aR == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	af = Fn7944(m, H)
	a = m.M
	if af == 0 {
		goto i
	}
	I = af
	goto f
j:
	y = 1451
	goto c
s:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto x
	}
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	aj = Fn7944(m, J)
	a = m.M
	if aj == 0 {
		goto j
	}
	c = aj
	goto g
t:
	a0 = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	B = a0
	goto u
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = m.G5
	if a1 != a2 {
		goto y
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4
	C = 1453
	a5 = m.G6
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	s = Fn7937(m, a6, f+12, -2147483647)
	a = m.M
	if s == K {
		g = b
		h = K
		i = C
		goto a
	}
	D = 0
	Fn8051(m, s, D)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		g = b
		h = D
		i = C
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		g = b
		h = D
		i = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = b
	n = 0
	o = D
	p = C
	goto b
y:
	a7 = m.G5
	if B != a7 {
		goto z
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a9
	E = 1455
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	t = Fn7937(m, bb, f+12, -2147483647)
	a = m.M
	if t == L {
		g = b
		h = L
		i = E
		goto a
	}
	F = 0
	Fn8051(m, t, F)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		g = b
		h = F
		i = E
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		g = b
		h = F
		i = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = b
	n = 0
	o = F
	p = E
	goto b
z:
	as = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[214])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[216])))
	bd = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bc, N, bd)
	a = m.M
	if u == 0 {
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		d = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	d = u
l:
	bh = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[219])))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ax == 0 {
		goto B
	}
	bj = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	O = bj
C:
	if O != 0 {
		goto D
	}
	l = b
	n = d
	o = 0
	p = 1457
	goto b
m:
	y = 1457
	goto c
A:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto E
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, au, bf)
	a = m.M
	if bg == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	av = Fn7944(m, N)
	a = m.M
	if av == 0 {
		goto m
	}
	d = av
	goto l
B:
	bk = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	O = bk
	goto C
D:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	bl = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[220])))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	aB = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[214])))
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[216])))
	bn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bm, Q, bn)
	a = m.M
	if v == 0 {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		R = v
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	R = v
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	w = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[221])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[222])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[214])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[223])))
	e = Fn7931(m, w+718568, br, b, bs, bt, bu)
	a = m.M
	if e != 0 {
		goto H
	}
	y = 1461
	goto c
p:
	y = 1459
	goto c
G:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto I
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aD, bp)
	a = m.M
	if bq == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aE = Fn7944(m, Q)
	a = m.M
	if aE == 0 {
		goto p
	}
	R = aE
	goto o
H:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= x {
		k = b
		z = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	if x == 1073741823 {
		k = b
		z = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		k = b
		z = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = b
	z = e
	goto d
}
func Fn8184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aV, e, L, aW, D, aX, o, N, O, aY, aZ, a0, P, f, a1, Q int32
	var a2, R, a3, a4, g, S, T, a5, a6, E, F, U, V, W, X, Y int32
	var p, k, Z, aa, c, ab, ac, ad, ae, a7, a8, a9, af, ag, ah, ba int32
	var G, t, ai, b, aj, bb, H, bc, q, ak, al, bd, be, bf, am, h int32
	var bg, an, bh, ao, bi, bj, i, ap, aq, bk, bl, I, J, ar, as, at int32
	var au, av, r, l, aw, ax, d, ay, az, aA, aB, bm, bn, bo, aC, aD int32
	var aE, bp, u, K, aF, j, v, aG, aH, aI, aJ, w, x, aK, aL, y int32
	var z, aM, aN, aO, aP, n, A, s, B, aQ, aR, aS, aT, aU, C int32
	aV = m.G0
	e = aV - 16
	m.G0 = e
	L = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[214])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[224])))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aW, D, aX)
	a = m.M
	if o == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		f = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
	f = o
i:
	a1 = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[225])))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if R == 0 {
		goto y
	}
	a3 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	g = a3
z:
	if g != 0 {
		goto A
	}
	y = f
	z = 0
B:
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		n = z
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		n = z
		goto b
	}
	aO = y
	aP = z
C:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	n = aP
b:
	if n == 0 {
		goto a
	}
	A = n
c:
	s = 0
	B = A
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto j
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	if s == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a:
	aU = m.G1
	Fn7925(m, aU+43609, 1655, aU+2114)
	a = m.M
	C = 0
d:
	m.G0 = e + 16
	return C
x:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto E
	}
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, O, aZ)
	a = m.M
	if a0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	P = Fn7944(m, D)
	a = m.M
	if P == 0 {
		goto a
	}
	f = P
	goto i
y:
	a4 = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	g = a4
	goto z
A:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = m.G28
	if a5 == a6 {
		goto F
	}
	Y = e + 12
	p = g
	k = 0
	Z = -2147483648
G:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	c = Fn7937(m, p, Y, Z)
	a = m.M
	if k == aa {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if c == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = m.G20
	if a7 != a8 {
		goto m
	}
	a9 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if a9 == 0 {
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af <= 1073741823 {
		goto H
	}
	b = c
f:
	aj = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[214])))
	H = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[226])))
	bc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, H, bc)
	a = m.M
	if q == 0 {
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		h = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	h = q
n:
	bg = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[225])))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ao == 0 {
		goto J
	}
	bi = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, h, an)
	a = m.M
	i = bi
K:
	if i == 0 {
		y = h
		z = b
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = m.G28
	if bk == bl {
		goto L
	}
	av = e + 12
	r = i
	l = 0
	aw = -2147483648
M:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	d = Fn7937(m, r, av, aw)
	a = m.M
	if l == ax {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if d == 0 {
		A = b
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G20
	if bm != bn {
		goto q
	}
	bo = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if bo == 0 {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC <= 1073741823 {
		goto N
	}
	j = d
h:
	v = m.Env.PyNumber_Add(m, b, j)
	a = m.M
	if v == 0 {
		s = j
		B = b
		goto D
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		C = v
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		C = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	C = v
	goto d
F:
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
O:
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
P:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto s
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	Y = e + 8
	p = E
	k = F
	Z = 1
	goto G
t:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		n = x
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		n = x
		goto b
	}
	aO = w
	aP = x
	goto C
u:
	if 1073741823 < G {
		b = t
		goto f
	}
	ai = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		b = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = t
	goto f
m:
	ah = m.Env.PySequence_List(m, c)
	a = m.M
	if ah != 0 {
		goto Q
	}
	w = c
	x = 0
	goto t
H:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	G = ag
	t = c
	goto u
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	G = ba
	t = ah
	goto u
I:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto R
	}
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, al, be)
	a = m.M
	if bf == 0 {
		A = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	am = Fn7944(m, H)
	a = m.M
	if am == 0 {
		A = b
		goto c
	}
	h = am
	goto n
J:
	bj = m.Env.PyObject_GetAttr(m, h, an)
	a = m.M
	i = bj
	goto K
L:
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
S:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
T:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	av = e + 8
	r = I
	l = J
	aw = 1
	goto M
w:
	if 1073741823 < K {
		j = u
		goto h
	}
	aF = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		j = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = u
	goto h
q:
	aE = m.Env.PySequence_List(m, d)
	a = m.M
	if aE == 0 {
		w = d
		x = b
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	u = aE
	K = bp
	goto w
N:
	aD = aC + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	u = d
	K = aD
	goto w
}
func Fn8415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aV, c, d, aW, aX, aY, aZ, a0, o, P, a1, a2, a3, Q, R, E int32
	var F, a4, x, p, f, a5, a6, b, S, T, a7, a8, U, V, y, W int32
	var a9, X, G, Y, Z, q, ba, bb, bc, bd, H, aa, ab, be, bf, bg int32
	var z, ac, I, ad, ae, af, J, r, s, ag, ah, e, ai, aj, bh, K int32
	var g, t, ak, bi, bj, al, am, an, ao, ap, u, v, A, aq, ar, B int32
	var as, at, L, au, bk, av, C, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, bl, aH, aI, bm, bn, bo, h, i, aJ, j, w, k, l, n int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, N, bp, aU, D, O int32
	_, _, _, _ = a3, bd, bg, bo
	aV = m.G0
	c = aV - 64
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aW {
	case 0:
		goto w
	case 1:
		goto x
	default:
		O = 0
	}
m:
	m.G0 = c + 64
	return O
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8306(m, l0)
	a = m.M
	O = D
	goto m
a:
	N = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bp == N {
		D = N
		goto c
	}
	aU = m.G1
	Fn8411(m)
	a = m.M
	Fn8293(m, aU+22065, 227, aU+1768)
	a = m.M
	D = N
	goto c
e:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if j == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aS {
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aT
	if aT != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if a5 <= p {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b = *(*int32)(unsafe.Add(a, uint32(a6+p<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = m.G21
	if T == a7 {
		goto A
	}
	a8 = m.G20
	if T != a8 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if U != 2 {
		q = U
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		X = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = a9
C:
	G = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if Y <= 1073741823 {
		ae = Y
		af = y
		J = G
		goto p
	}
	r = y
	s = G
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		u = r
		v = s
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah == 0 {
		an = b
		ao = r
		ap = s
		goto r
	}
	u = r
	v = s
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	if A == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	if B == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < au {
		av = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = au + 1
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = bk
D:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = av
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	if l2 == F {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	p = a4
	f = E
	goto i
w:
	aX = m.G5
	if l2 == aX {
		goto F
	}
	if l2 == 0 {
		goto a
	}
	aY = m.G1
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.Env.PyErr_SetString(m, a0, aY+22475)
	a = m.M
	goto a
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = P + 82728
		a1 = m.G42
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, P+6390, c)
		a = m.M
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		p = Q
		f = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
	p = Q
	f = o
	goto i
E:
	x = 0
	if E == x {
		goto a
	}
	j = F
	w = E
	k = x
	l = x
	n = x
	goto e
b:
	aJ = 0
	j = h
	w = f
	k = i
	l = aJ
	n = aJ
	goto e
s:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aG = 0
	bl = Fn8417(m)
	a = m.M
	if bl != 0 {
		h = aG
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aD
	aH = m.G1
	if g != 0 {
		goto G
	}
	aI = 18628
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH + aI
	bm = m.G38
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, aH+37992, c+48)
	a = m.M
	h = aG
	i = g
	goto b
y:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		D = aA
		goto c
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	D = aC
	goto c
r:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	u = ao
	v = ap
	goto d
B:
	e = m.Env.PyObject_GetIter(m, b)
	a = m.M
	if e != 0 {
		goto I
	}
	h = b
	i = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
	r = af
	s = J
	goto q
J:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ac + 1
K:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741824 <= ad {
		r = z
		s = I
		goto q
	}
	ae = ad
	af = z
	J = I
	goto p
o:
	if q < 3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	ba = m.G1
	bb = m.G38
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, ba+88972, c+16)
	a = m.M
	h = b
	i = 0
	goto b
A:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Z == 2 {
		goto J
	}
	q = Z
	goto o
L:
	H = 0
	if q < H {
		h = b
		i = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	aa = m.G1
	if q != 0 {
		goto M
	}
	ab = 18628
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa + ab
	be = m.G38
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, aa+37992, c+32)
	a = m.M
	h = b
	i = H
	goto b
M:
	ab = 89434
	goto N
I:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(bh)+112))
	g = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g == 0 {
		aD = 0
		goto s
	}
	t = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if t == 0 {
		aD = 1
		goto s
	}
	ak = 0
	bi = m.T0[K].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bj = Fn8416(m, bi)
	a = m.M
	if bj < ak {
		j = ak
		w = f
		k = g
		l = e
		n = t
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		u = g
		v = t
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		u = g
		v = t
		goto d
	}
	an = e
	ao = g
	ap = t
	goto r
G:
	aI = 89434
	goto H
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aA, b, aB, w, x, J, aC, aD, h, p, aE, aF, aG, q, K int32
	var n, aH, L, aI, N, aJ, r, aK, aL, aM, O, P, aN, c, aO, y int32
	var Q, R, S, T, aP, aQ, aR, aS, d, k, aT, z, U, V, W, X int32
	var aU, aV, aW, aX, e, i, Y, Z, aa, ab, aY, A, ac, ad, ae, af int32
	var aZ, a0, a1, a2, f, ag, g, ah, ai, aj, ak, al, am, an, a3, a4 int32
	var a5, a6, a7, a8, a9, l, ao, ap, aq, ar, as, at, s, t, B, C int32
	var D, E, F, G, H, au, u, av, aw, j, v, ax, ay, az, o int32
	var ba int64
	_, _, _ = aG, aM, a7
	I = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = I
	aB = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	if l3 == I {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 52280
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 89434
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+88888, b+16)
	a = m.M
a:
	az = m.G1
	Fn8860(m, az+52270, 339, az+2241)
	a = m.M
	o = 0
b:
	m.G0 = b + 96
	return o
h:
	if c == 0 {
		goto y
	}
	aO = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[229])))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	S = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	if S == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T == 0 {
		goto i
	}
	aP = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	d = aP
j:
	k = 342
	if d != 0 {
		goto z
	}
	s = 0
	t = k
c:
	B = s
	C = 0
	D = t
k:
	E = B
	F = C
	G = 0
	H = D
l:
	Fn8835(m, E)
	a = m.M
	Fn8835(m, F)
	a = m.M
	Fn8835(m, G)
	a = m.M
	au = m.G1
	Fn8860(m, au+52270, H, au+2241)
	a = m.M
	u = 0
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		j = u
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		j = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		o = j
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		o = j
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		o = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = j
	goto b
B:
	aN = m.Env.PyObject_GetAttr(m, n, L)
	a = m.M
	c = aN
	goto h
C:
	if h == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	aH = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[228])))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if N == 0 {
		goto B
	}
	aJ = m.T0[N].(func(*base.Module, int32, int32) int32)(m, n, L)
	a = m.M
	c = aJ
	goto h
f:
	if l2 != 1 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	n = q
	goto e
g:
	aC = m.G1
	aD = Fn8960(m, l3, l1+l2<<2, b+80, b+92, l2, w, aC+52280)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aD < 0 {
		goto C
	}
	if l2 != 0 {
		n = h
		goto e
	}
	if h != 0 {
		n = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 52280
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 89434
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+88888, b+48)
	a = m.M
	goto a
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	goto g
y:
	at = m.G1
	Fn8860(m, at+52270, 341, at+2241)
	a = m.M
	j = 0
	goto d
i:
	if R == 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aQ != 0 {
		aR = Fn8965(m, c, y)
		a = m.M
		d = aR
		goto j
	}
F:
	aS = Fn8966(m, c, y)
	a = m.M
	d = aS
	goto j
z:
	aT = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[230])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+52))
	W = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if W == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if X == 0 {
		goto m
	}
	aU = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	e = aU
n:
	if e == 0 {
		s = d
		t = k
		goto c
	}
	i = Fn8967(m, d, e)
	a = m.M
	if i == 0 {
		B = d
		C = e
		D = k
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aY = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[231])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if ae == 0 {
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af == 0 {
		goto q
	}
	aZ = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	f = aZ
r:
	if f != 0 {
		goto G
	}
	ag = 0
	E = ag
	F = ag
	G = i
	H = k
	goto l
m:
	if V == 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if aV != 0 {
		aW = Fn8965(m, c, z)
		a = m.M
		e = aW
		goto n
	}
H:
	aX = Fn8966(m, c, z)
	a = m.M
	e = aX
	goto n
q:
	if ad == 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if a0 != 0 {
		a1 = Fn8965(m, c, A)
		a = m.M
		f = a1
		goto r
	}
I:
	a2 = Fn8966(m, c, A)
	a = m.M
	f = a2
	goto r
G:
	g = Fn8967(m, i, f)
	a = m.M
	if g == 0 {
		E = 0
		F = f
		G = i
		H = k
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+56))
	if am == 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an != 0 {
		goto K
	}
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = m.G1
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+52105, b)
	a = m.M
	s = g
	t = 343
	goto c
K:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[232])))
	l = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	if l == 0 {
		s = g
		t = 343
		goto c
	}
	ao = Fn8967(m, g, l)
	a = m.M
	if ao == 0 {
		B = g
		C = l
		D = k
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	u = ao
	goto A
}
func Fn9415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, f, b, aT, aU, Q, aV, aW, aX, aY, R, A, aZ, S, a0, a1 int32
	var e, T, U, V, a2, a3, d, W, B, X, Y, Z, aa, a4, a5, ab int32
	var ac, ad, n, a6, ae, a7, C, s, t, u, af, ag, ah, a8, a9, D int32
	var ai, aj, q, k, c, l, ba, bb, ak, bc, E, al, F, am, an, G int32
	var H, ao, ap, bd, be, bf, aq, ar, as, at, au, av, I, v, aw, ax int32
	var J, ay, bg, i, bh, bi, K, L, az, aA, aB, aC, r, aD, o, aE int32
	var N, w, aF, aG, aH, aI, x, aJ, aK, bj, p, bk, aL, bl, aM, y int32
	var aN, aO, g, h, aP, aQ, j, O, bm, aR, z, P int32
	aS = m.G0
	f = aS - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aT {
	case 0:
		goto t
	case 1:
		goto u
	default:
		P = 0
	}
j:
	m.G0 = f + 16
	return P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9217(m, l0)
	a = m.M
	P = z
	goto j
a:
	O = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == O {
		z = O
		goto d
	}
	aR = m.G1
	Fn9382(m)
	a = m.M
	Fn9206(m, aR+10487, j, aR+2134)
	a = m.M
	z = O
	goto d
b:
	if h == 0 {
		j = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		j = g
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		j = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto a
c:
	l = q
v:
	if k != 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G20
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != bb {
		goto x
	}
	if ak <= l {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(bc+l<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if al < 1073741824 {
		an = al
		G = E
		goto k
	}
	H = E
l:
	av = H
	I = l + 1
y:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = av
	if v == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		i = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = bg
z:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bi = m.G28
	if bh == bi {
		goto A
	}
	r = i
	aD = -2147483648
	o = 0
	aE = f + 12
B:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	w = Fn9204(m, r, aE, aD, N)
	a = m.M
	if o == N {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if w != 0 {
		goto C
	}
	g = 374
	h = c
	goto b
n:
	D = 373
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		g = D
		h = n
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		g = D
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = D
	h = n
	goto b
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	if l2 == ah {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = a9
	k = a8
	c = ag
	goto c
t:
	aU = m.G5
	if l2 == aU {
		goto E
	}
	Q = 372
	if l2 == 0 {
		j = Q
		goto a
	}
	aV = m.G1
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+22475)
	a = m.M
	j = Q
	goto a
E:
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[233])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if S == 0 {
		goto F
	}
	a0 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, A, R)
	a = m.M
	e = a0
G:
	T = 373
	if e == 0 {
		j = T
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
H:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a3, f+8, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto h
	}
	B = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		Y = B
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto h
	}
	Y = X
I:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if d == 0 {
		j = T
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G20
	if aa == a4 {
		goto J
	}
	a5 = m.G21
	if aa != a5 {
		goto K
	}
J:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if ab <= 1073741823 {
		goto L
	}
	q = 0
	k = 0
	c = d
	goto c
F:
	a1 = m.Env.PyObject_GetAttr(m, A, R)
	a = m.M
	e = a1
	goto G
o:
	if 1073741823 < C {
		q = s
		k = t
		c = u
		goto c
	}
	af = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		q = s
		k = t
		c = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = s
	k = t
	c = u
	goto c
K:
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ae == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	C = a7
	s = -1
	t = ae
	u = n
	goto o
L:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	ad = 0
	C = ac
	s = ad
	t = ad
	u = d
	goto o
D:
	g = 376
	h = ag
	goto b
p:
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		aM = p
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aL + 1
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = bl
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = aM
	goto j
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		z = as
		goto d
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	z = au
	goto d
w:
	ao = m.T0[k].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ao != 0 {
		av = ao
		I = l
		goto y
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto e
	}
	bd = m.G37
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn9229(m, ap, be)
	a = m.M
	if bf != 0 {
		goto N
	}
	g = 373
	h = c
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(G))) = an + 1
	H = G
	goto l
x:
	if ak <= l {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		H = F
		goto l
	}
	an = am
	G = F
	goto k
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
A:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
O:
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
P:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	r = K
	aD = 1
	o = L
	aE = f + 8
	goto B
C:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if x == 0 {
		p = w
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		p = w
		goto s
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = bj
s:
	bk = m.G5
	if p == bk {
		l = I
		goto v
	}
	goto p
	goto p
}
func Fn9619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, av, b, E, v, w, F, x, G, y, H, aw, ax, I, ay, J int32
	var az, K, h, aA, z, aB, i, L, A, B, N, j, O, aC, P, aD int32
	var Q, f, aE, R, S, aF, aG, aH, k, aI, d, l, g, e, aJ, aK int32
	var aL, T, U, V, n, C, aM, aN, aO, W, X, aP, aQ, c, Y, Z int32
	var aa, aR, aS, ab, ac, D, ad, ae, af, ag, o, ah, ai, aj, ak, al int32
	var am, an, p, aT, aU, aV, q, ao, ap, r, aq, ar, s, as, at, au int32
	var t int32
	var aW, aX int64
	_, _, _ = aE, aH, aV
	u = 0
	av = m.G0
	b = av - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == u {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 62800
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 18628
	aE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	R = f + 4318
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto x
	}
	S = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+88888, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	au = m.G1
	Fn9467(m, au+62785, 202, au+2593)
	a = m.M
	t = 0
f:
	m.G0 = b + 96
	return t
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 62800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 18628
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+88888, b+32)
	a = m.M
	goto c
o:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	aJ = m.G1
	aK = m.G6
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+36336)
	a = m.M
p:
	ag = m.G1
	Fn9467(m, ag+62785, 203, ag+2593)
	a = m.M
	o = 0
A:
	if d == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		t = o
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		t = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = o
	goto f
b:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = aI
	l = k
	goto o
j:
	switch l2 + -2 {
	case 0:
		A = u
		goto q
	case 1:
		goto B
	default:
		goto u
	}
k:
	aw = m.G1
	ax = Fn9620(m, l3, l1+l2<<2, b+64, b+80, l2, v, aw+62800)
	a = m.M
	if ax < 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		h = I
		goto C
	}
	ay = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < J {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = J + 1
D:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	h = K
C:
	if 1 < uint32(l2) {
		k = h
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aA == 0 {
		an = l2
		goto n
	}
	z = l2 + 1
	if z == 2 {
		k = h
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b+80+z<<2)))
	if aB == 0 {
		an = z
		goto n
	}
	k = h
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto k
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto l
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto m
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	if A != 0 {
		d = j
		l = A
		goto o
	}
	aC = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < P {
		goto J
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = P + 1
J:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	k = Q
	goto b
B:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	A = i
	goto q
v:
	R = f + 5029
	goto w
x:
	S = 2
	goto y
z:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	U = b + 68
	V = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[237])))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[238])))
	if C != aM {
		goto M
	}
	W = 24
N:
	X = *(*int32)(unsafe.Add(a, uint32(n+W)))
	if X == 0 {
		goto r
	}
	aP = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, U, -2147483646, 0)
	a = m.M
	c = aP
O:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if c == 0 {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483645), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto i
	}
	D = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ae = D
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad
Q:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if ab != 0 {
		o = ab
		goto A
	}
	goto p
r:
	aQ = m.Env.PyObject_VectorcallDict(m, n, U, int32(-2147483646), int32(0))
	a = m.M
	c = aQ
	goto O
M:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aN&8 == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)+28))
	W = aO
	goto N
}
func Fn9794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, u, aA, i, G, v, H, w, I, x, J, y, K, aB, aC int32
	var z, L, A, N, B, O, C, P, j, aD, aE, aF, aG, aH, Q, R int32
	var D, S, E, aI, T, U, F, d, e, aJ, aK, aL, aM, V, W, c int32
	var X, Y, aN, aO, k, Z, aa, ab, ac, ad, ae, af, ag, f, ah, ai int32
	var l, aj, ak, n, al, am, o, an, ao, g, p, aP, aQ, aR, q, ap int32
	var aq, r, ar, as, s, at, au, t, av, aw, ax, h int32
	var ay, aS, aT int64
	_, _ = aF, aR
	az = m.G0
	b = az - 112
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 18628
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+88888, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ax = m.G1
	Fn9467(m, ax+63462, 1547, ax+2593)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 63478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 18628
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+88888, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
y:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
q:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = f
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto A
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		g = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto B
	}
	F = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + F<<2
	e = F
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		g = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	aG = m.G1
	aH = Fn9620(m, l3, G, b+64, b+96, l2, i, aG+63478)
	a = m.M
	if aH < 0 {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aB = m.G1
	aC = Fn9620(m, l3, G, b+64, b+96, l2, i, aB+63478)
	a = m.M
	if aC < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aM == 0 {
		goto x
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
z:
	ag = m.G1
	Fn9467(m, ag+63462, 1548, ag+2593)
	a = m.M
	f = 0
	goto q
}
func Fn9800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aD, b, aE, C, D, P, aF, aG, n, t, aH, aI, aJ, u, Q int32
	var o, E, d, aK, R, aL, S, aM, v, aN, aO, aP, T, U, aQ, e int32
	var V, aR, aS, W, X, Y, w, aT, Z, aU, x, y, F, z, aa, A int32
	var c, p, i, f, aV, aW, ab, aX, G, ac, H, ad, I, ae, J, af int32
	var ag, aY, aZ, a0, ah, ai, aj, ak, K, L, j, al, am, a1, an, a2 int32
	var ao, a3, a4, k, a5, N, a6, a7, ap, aq, q, r, ar, as, g, h int32
	var at, au, av, aw, ax, ay, az, l, B, aA, aB, aC, s int32
	var a8 int64
	_, _ = aJ, aP
	O = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aE = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == O {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 4913
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 89434
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+88888, b)
	a = m.M
a:
	aC = m.G1
	Fn9467(m, aC+4897, 1642, aC+2593)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		s = l
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		s = l
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = l
	goto e
d:
	az = m.G1
	Fn9467(m, az+4897, 1644, az+2593)
	a = m.M
	l = E
	goto c
m:
	if e != 0 {
		goto y
	}
	g = 0
	h = 0
b:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if h == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if g == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
z:
	aQ = m.Env.PyObject_GetAttr(m, o, R)
	a = m.M
	e = aQ
	goto m
A:
	if n == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
h:
	E = 0
	d = m.Env.PyList_New(m, E)
	a = m.M
	if d == E {
		goto d
	}
	aK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[245])))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if S == 0 {
		goto z
	}
	aM = m.T0[S].(func(*base.Module, int32, int32) int32)(m, o, R)
	a = m.M
	e = aM
	goto m
k:
	if l2 != 1 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	o = u
	goto h
l:
	aF = m.G1
	aG = Fn9620(m, l3, l1+l2<<2, b+64, b+76, l2, C, aF+4913)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG < 0 {
		goto A
	}
	if l2 != 0 {
		o = n
		goto h
	}
	if n != 0 {
		o = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 4913
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 89434
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+88888, b+32)
	a = m.M
	goto a
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto l
y:
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = m.G20
	if V == aR {
		goto D
	}
	aS = m.G21
	if V != aS {
		goto E
	}
D:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W <= 1073741823 {
		goto F
	}
	A = 0
	c = e
	p = 0
i:
	i = A
	f = 0
o:
	if p != 0 {
		goto G
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G20
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aV != aW {
		goto H
	}
	if ab <= i {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aX+i<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if ac < 1073741824 {
		I = G
		ae = ac
		goto p
	}
	J = G
q:
	L = i + 1
	j = J
I:
	if f == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	a1 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[246])))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ao == 0 {
		goto J
	}
	a3 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, j, an)
	a = m.M
	k = a3
K:
	if k != 0 {
		goto L
	}
	q = j
	r = 0
r:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		g = c
		h = r
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		g = c
		h = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	g = c
	h = r
	goto b
s:
	if 1073741823 < F {
		A = x
		c = y
		p = z
		goto i
	}
	aa = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		A = x
		c = y
		p = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	A = x
	c = y
	p = z
	goto i
E:
	w = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if w != 0 {
		goto M
	}
	g = 0
	h = e
	goto b
F:
	X = W + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	Y = 0
	x = Y
	y = e
	F = X
	z = Y
	goto s
M:
	aT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aT)+112))
	if Z == 0 {
		g = w
		h = e
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	x = -1
	y = w
	F = aU
	z = Z
	goto s
t:
	q = j
	r = k
	goto r
N:
	K = 0
	if f == K {
		g = c
		h = K
		goto b
	}
	q = f
	r = K
	goto r
f:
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
	if f != 0 {
		goto O
	}
	l = d
	goto c
G:
	af = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if af != 0 {
		L = i
		j = af
		goto I
	}
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto f
	}
	aY = m.G37
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn9507(m, ag, aZ)
	a = m.M
	if a0 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
	J = I
	goto q
H:
	if ab <= i {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		J = H
		goto q
	}
	I = H
	ae = ad
	goto p
O:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aj <= 1073741823) {
		l = d
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
	goto c
J:
	a4 = m.Env.PyObject_GetAttr(m, j, an)
	a = m.M
	k = a4
	goto K
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(a5 <= N) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = N + 1
		a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(a6+N<<2))) = k
		i = L
		f = j
		goto o
	}
	a7 = m.Env.PyList_Append(m, d, k)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if a7 == 0 {
		i = L
		f = j
		goto o
	}
	goto t
	goto t
}
func Fn9977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, G, ax, o, H, u, I, v, J, w, ay, az, x, K, y int32
	var L, p, aA, aB, aC, z, aD, aE, N, A, B, O, aF, P, Q, C int32
	var g, h, aG, aH, aI, aJ, R, c, S, d, T, aK, aL, i, U, V int32
	var aM, aN, e, W, X, aO, Y, aP, q, aQ, aR, aS, D, Z, aa, aT int32
	var aU, ab, ac, ad, aV, aW, ae, E, af, ag, j, k, F, ah, ai, aj int32
	var ak, al, am, f, an, ao, ap, aq, l, r, aX, aY, aZ, s, ar, as int32
	var t, at, au, av, n int32
	var a0 int64
	_, _ = aC, aZ
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto k
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 26244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 18628
	aA = m.G13
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+88888, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	av = m.G1
	Fn9872(m, av+26217, 125, av+2403)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 26244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+88888, b+32)
	a = m.M
	goto b
u:
	l = g + 2
	goto a
v:
	l = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
w:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if i == 0 {
		goto x
	}
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[250])))
	e = m.Env.PyNumber_Add(m, d, aN)
	a = m.M
	if e != 0 {
		goto y
	}
	E = 131
m:
	af = m.G1
	Fn9872(m, af+26217, E, af+2403)
	a = m.M
	ag = 0
	j = ag
	k = ag
	F = 1
n:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if e == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if F != 0 {
		f = j
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		f = j
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		f = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = j
f:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		n = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		n = f
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = f
	goto d
q:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
A:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		l = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto A
	}
	C = P
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = C
	h = b + 72 + C<<2
B:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if aG == 0 {
		l = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aH != 0 {
		goto C
	}
	l = g + 1
	goto a
r:
	z = 0
	aD = m.G1
	aE = Fn9955(m, l3, H, b+56, z, b+72, l2, o, aD+26244, z)
	a = m.M
	if aE < z {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	ay = m.G1
	az = Fn9955(m, l3, H, b+56, w, b+72, l2, o, ay+26244, w)
	a = m.M
	if az < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
C:
	aI = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aI == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aJ == 0 {
		goto v
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto B
	}
	goto e
g:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = m.G12
	if 1073741823 < ad {
		ae = aV
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
	aW = m.G12
	ae = aW
H:
	j = d
	k = ae
	F = 0
	goto n
x:
	ac = m.G1
	Fn9872(m, ac+26217, 130, ac+2403)
	a = m.M
	f = 0
	goto f
y:
	W = 132
	X = m.Env.PySequence_Contains(m, i, d)
	a = m.M
	if X < 0 {
		E = W
		goto m
	}
	if X == 0 {
		goto I
	}
	aO = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Y {
		goto g
	}
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(aP))) = Y + 1
	goto g
I:
	q = m.Env.PySequence_Contains(m, i, e)
	a = m.M
	if q < 0 {
		E = W
		goto m
	}
	aQ = m.G12
	aR = m.G11
	aS = base.B2i32(q == 1)
	if q == 1 {
		goto J
	}
	D = aQ
K:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
	if aS == 0 {
		goto g
	}
M:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = m.G11
	if 1073741823 < aa {
		ab = aT
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	aU = m.G11
	ab = aU
N:
	j = e
	k = ab
	F = 0
	goto n
L:
	if q != 1 {
		goto g
	}
	goto M
J:
	D = aR
	goto K
}
func Fn9994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, av, b, aw, t, u, B, v, ax, ay, g, o, az, aA, aB, p int32
	var C, e, aC, D, aD, E, aE, q, aF, aG, aH, F, G, aI, c, aJ int32
	var aK, aL, aM, H, I, J, K, L, aN, w, aO, k, N, O, aP, aQ int32
	var aR, P, f, aS, Q, aT, R, aU, aV, d, r, S, aW, T, aX, U int32
	var aY, aZ, i, a0, a1, x, y, V, W, X, Y, l, Z, j, aa, ab int32
	var ac, ad, ae, af, ag, ah, a2, ai, a3, aj, ak, al, am, an, ao, ap int32
	var aq, z, ar, h, s, as, at, au, n int32
	var a4 int64
	_, _ = aB, aH
	A = 0
	av = m.G0
	b = av - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	aw = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == A {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 46902
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 89434
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+88888, b)
	a = m.M
b:
	au = m.G1
	Fn9872(m, au+46883, 357, au+2403)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
j:
	if c == 0 {
		goto a
	}
	aJ = m.G11
	if c == aJ {
		goto k
	}
	aK = m.G12
	if c == aK {
		goto k
	}
	aL = m.G5
	if c != aL {
		goto t
	}
k:
	aM = m.G11
	I = base.B2i32(c == aM)
u:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if I == 0 {
		goto v
	}
	L = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[254])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[255])))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, w, aO)
	a = m.M
	if k == 0 {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
m:
	aS = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[256])))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if R == 0 {
		goto x
	}
	aU = m.T0[R].(func(*base.Module, int32, int32) int32)(m, f, Q)
	a = m.M
	d = aU
y:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto z
	}
	if 1073741823 < r {
		goto n
	}
	S = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aW = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[252])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if U == 0 {
		goto A
	}
	aY = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	i = aY
B:
	if i == 0 {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G28
	if a0 == a1 {
		goto D
	}
	l = d
	Z = b + 60
	j = 0
	aa = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ab = Fn9866(m, l, Z, aa)
	a = m.M
	if j == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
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
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if ab == 0 {
		goto a
	}
	h = ab
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		n = h
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		n = h
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto c
F:
	aI = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	c = aI
	goto j
G:
	if g == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	aC = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[252])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if E == 0 {
		goto F
	}
	aE = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	c = aE
	goto j
h:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	e = p
	goto f
i:
	v = 0
	ax = m.G1
	ay = Fn9955(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ax+46902, v)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay < v {
		goto G
	}
	if l2 != 0 {
		e = g
		goto f
	}
	if g != 0 {
		e = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 46902
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+88888, b+32)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
a:
	ar = m.G1
	Fn9872(m, ar+46883, 358, ar+2403)
	a = m.M
	h = 0
	goto e
g:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto a
	}
	z = d
	goto g
z:
	if 1073741823 < r {
		goto a
	}
	ao = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao == 0 {
		z = f
		goto g
	}
	goto a
J:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an == 0 {
		z = c
		goto g
	}
	goto a
t:
	H = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if H < 0 {
		goto J
	}
	I = H
	goto u
v:
	a2 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[253])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if aj == 0 {
		goto K
	}
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	if ak == 0 {
		goto a
	}
	h = ak
	goto e
w:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto L
	}
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, O, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	P = Fn9879(m, w)
	a = m.M
	if P == 0 {
		goto a
	}
	f = P
	goto m
x:
	aV = m.Env.PyObject_GetAttr(m, f, Q)
	a = m.M
	d = aV
	goto y
A:
	aZ = m.Env.PyObject_GetAttr(m, e, T)
	a = m.M
	i = aZ
	goto B
D:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
M:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
N:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	l = x
	Z = b + 56
	j = y
	aa = 2
	goto E
K:
	al = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	if al == 0 {
		goto a
	}
	h = al
	goto e
}
