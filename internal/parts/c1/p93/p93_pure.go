//go:build !arm64 && !amd64

package p93

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p92"
	"unsafe"
)

func Fn274(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aB, b, G, t, u, H, v, I, w, J, x, aC, aD, aE, aF int32
	var K, aG, aH, aI, y, aJ, z, L, N, A, O, B, P, aK, Q, aL int32
	var aM, f, aN, R, S, aO, aP, aQ, T, aR, aS, aT, C, aU, g, U int32
	var V, aV, aW, aX, W, c, aY, X, aZ, Y, a0, a1, d, k, Z, a2 int32
	var a3, D, E, aa, ab, ac, ad, h, ae, e, af, a4, ag, ah, ai, aj int32
	var ak, al, am, i, l, an, ao, n, ap, aq, o, ar, as, at, p, a5 int32
	var a6, a7, q, au, av, r, aw, ax, s, ay, az, aA, j int32
	var a8, a9 int64
	_, _, _ = aN, aQ, a7
	F = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	G = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	if l3 == F {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 54232
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24961
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	R = f + 7248
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto y
	}
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, f+94797, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aA = m.G1
	Fn262(m, aA+54180, 68, aA+2556)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 54232
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24961
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, p+94797, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if g == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = g
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	c = g
p:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[4])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto B
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = a0
C:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto D
	}
	if 1073741823 < k {
		goto q
	}
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G21
	if a2 == a3 {
		goto E
	}
	h = d
	ae = b + 80 | 4
	e = 0
	af = -2147483645
F:
	a4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ag = Fn269(m, h, ae, af)
	a = m.M
	if e == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ag == 0 {
		goto a
	}
	i = ag
G:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if n == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		j = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto d
k:
	switch l2 + -2 {
	case 0:
		N = 1
		goto s
	case 1:
		goto H
	default:
		goto v
	}
l:
	x = 0
	aC = m.G1
	aD = Fn309(m, l3, l1+l2<<2, b+80, x, b+64, l2, t, aC+54232, x)
	a = m.M
	if aD < x {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE != 0 {
		goto I
	}
	aF = m.G12
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < K {
		goto J
	}
	aG = m.G12
	*(*int32)(unsafe.Add(a, uint32(aG))) = K + 1
J:
	aH = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
I:
	if 1 < uint32(l2) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aI == 0 {
		at = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+64+y<<2)))
	if aJ == 0 {
		at = y
		goto o
	}
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	goto m
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto n
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if N == 0 {
		goto b
	}
	aK = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Q {
		goto P
	}
	aL = m.G12
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q + 1
P:
	aM = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto b
H:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	N = 0
	goto s
w:
	R = f + 7675
	goto x
y:
	S = 2
	goto z
a:
	am = m.G1
	Fn262(m, am+54180, 69, am+2556)
	a = m.M
	i = 0
	goto G
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto R
	}
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	W = Fn268(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto p
B:
	a1 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a1
	goto C
D:
	if 1073741823 < k {
		goto a
	}
	al = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	h = D
	ae = b + 80
	e = E
	af = 4
	goto F
}
func Fn318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aB, b, G, t, u, H, v, I, w, J, x, aC, aD, aE, aF int32
	var K, aG, aH, aI, y, aJ, z, L, N, A, O, B, P, aK, Q, aL int32
	var aM, f, aN, R, S, aO, aP, aQ, T, aR, aS, aT, C, aU, g, U int32
	var V, aV, aW, aX, W, c, aY, X, aZ, Y, a0, a1, d, k, Z, a2 int32
	var a3, D, E, aa, ab, ac, ad, h, ae, e, af, a4, ag, ah, ai, aj int32
	var ak, al, am, i, l, an, ao, n, ap, aq, o, ar, as, at, p, a5 int32
	var a6, a7, q, au, av, r, aw, ax, s, ay, az, aA, j int32
	var a8, a9 int64
	_, _, _ = aN, aQ, a7
	F = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	G = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	if l3 == F {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 25085
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 24961
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	R = f + 7248
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto y
	}
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, f+94797, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aA = m.G1
	Fn262(m, aA+25030, 71, aA+2556)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 25085
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24961
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, p+94797, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[3])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if g == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = g
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	c = g
p:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[7])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto B
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = a0
C:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto D
	}
	if 1073741823 < k {
		goto q
	}
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G21
	if a2 == a3 {
		goto E
	}
	h = d
	ae = b + 80 | 4
	e = 0
	af = -2147483645
F:
	a4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ag = Fn269(m, h, ae, af)
	a = m.M
	if e == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ag == 0 {
		goto a
	}
	i = ag
G:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if n == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		j = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto d
k:
	switch l2 + -2 {
	case 0:
		N = 1
		goto s
	case 1:
		goto H
	default:
		goto v
	}
l:
	x = 0
	aC = m.G1
	aD = Fn309(m, l3, l1+l2<<2, b+80, x, b+64, l2, t, aC+25085, x)
	a = m.M
	if aD < x {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE != 0 {
		goto I
	}
	aF = m.G12
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < K {
		goto J
	}
	aG = m.G12
	*(*int32)(unsafe.Add(a, uint32(aG))) = K + 1
J:
	aH = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
I:
	if 1 < uint32(l2) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aI == 0 {
		at = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+64+y<<2)))
	if aJ == 0 {
		at = y
		goto o
	}
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	goto m
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto n
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if N == 0 {
		goto b
	}
	aK = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Q {
		goto P
	}
	aL = m.G12
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q + 1
P:
	aM = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto b
H:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	N = 0
	goto s
w:
	R = f + 7675
	goto x
y:
	S = 2
	goto z
a:
	am = m.G1
	Fn262(m, am+25030, 72, am+2556)
	a = m.M
	i = 0
	goto G
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto R
	}
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	W = Fn268(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto p
B:
	a1 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a1
	goto C
D:
	if 1073741823 < k {
		goto a
	}
	al = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	h = D
	ae = b + 80
	e = E
	af = 4
	goto F
}
func Fn1465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, p, J, y, K, z, L, aI, aJ, A, N, B, O int32
	var q, aK, aL, aM, aN, aO, P, C, D, Q, aP, R, S, E, f, g int32
	var aQ, aR, aS, aT, T, aU, U, V, h, aV, W, aW, aX, X, Y, Z int32
	var aY, F, aZ, k, aa, ab, a0, a1, a2, ac, c, a3, a4, G, H, ad int32
	var ae, af, ag, i, l, ah, ai, aj, d, ak, al, am, an, r, a5, ao int32
	var a6, ap, a7, a8, aq, s, ar, as, at, au, av, e, aw, j, t, ax int32
	var ay, u, az, aA, n, v, a9, ba, bb, w, aB, aC, x, aD, aE, aF int32
	var o int32
	var bc int64
	_, _ = aM, bb
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+94797, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aF = m.G1
	Fn1317(m, aF+69665, 86, aF+873)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+94797, b+32)
	a = m.M
	goto c
v:
	n = f + 2
	goto b
w:
	n = f + 3
	goto b
f:
	aU = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[10])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if W == 0 {
		goto x
	}
	aW = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, h, U, V)
	a = m.M
	X = aW
y:
	Y = 0
	if Y <= X {
		goto z
	}
	e = 87
a:
	aw = m.G1
	Fn1317(m, aw+69665, e, aw+873)
	a = m.M
	j = Y
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = j
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		o = j
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = j
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
B:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto B
	}
	E = R
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		n = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 0 {
		goto D
	}
	n = f + 1
	goto b
s:
	aN = m.G1
	aO = Fn1445(m, l3, J, b+56, b+72, l2, p, aN+74495)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aI = m.G1
	aJ = Fn1445(m, l3, J, b+56, b+72, l2, p, aI+74495)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
D:
	aS = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aS == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aT == 0 {
		goto w
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto C
	}
	goto f
x:
	aX = m.Env.PyObject_SetAttr(m, h, U, V)
	a = m.M
	X = aX
	goto y
z:
	Z = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[11])))
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[12])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aY, F, aZ)
	a = m.M
	if k == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	c = k
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G21
	if a3 == a4 {
		goto J
	}
	i = 0
	l = c
	ah = b + 60
	ai = -2147483648
K:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	d = Fn1313(m, l, ah, ai)
	a = m.M
	if i == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	r = 88
	if d == 0 {
		e = r
		goto a
	}
	a5 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[13])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ap == 0 {
		goto L
	}
	a7 = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, h, ao, d)
	a = m.M
	aq = a7
M:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq < 0 {
		goto N
	}
	if 1073741823 < s {
		goto p
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		j = as
		goto l
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	j = au
	goto l
I:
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
		goto O
	}
	e = 88
	goto a
q:
	ac = Fn1320(m, F)
	a = m.M
	if ac != 0 {
		c = ac
		goto n
	}
	e = 88
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
J:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	i = H
	l = G
	ah = b + 56
	ai = 1
	goto K
L:
	a8 = m.Env.PyObject_SetAttr(m, h, ao, d)
	a = m.M
	aq = a8
	goto M
N:
	if 1073741823 < s {
		e = r
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	goto a
}
func Fn1730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, b, aF, y, z, H, aG, aH, h, s, aI, aJ, aK, t, I int32
	var u, aL, J, K, L, v, aM, aN, aO, N, O, P, aP, A, aQ, k int32
	var Q, R, aR, aS, aT, S, d, aU, T, aV, U, aW, aX, c, w, V int32
	var W, aY, B, aZ, l, X, Y, a0, a1, a2, Z, f, a3, a4, C, D int32
	var aa, ab, ac, ad, n, i, ae, af, o, ag, ah, ai, aj, a5, a6, E int32
	var F, ak, al, am, an, p, j, ao, ap, g, aq, ar, as, at, au, av int32
	var q, aw, ax, ay, az, aA, e, x, aB, aC, aD, r int32
	var a7 int64
	_, _ = aK, aO
	G = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aF = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == G {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 45722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 95378
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+94797, b)
	a = m.M
c:
	aD = m.G1
	Fn1645(m, aD+45694, 22, aD+2171)
	a = m.M
	r = 0
d:
	m.G0 = b + 64
	return r
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		r = e
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		r = e
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto d
v:
	P = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aP, A, aQ)
	a = m.M
	if k == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		d = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	d = k
k:
	aU = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[17])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if U == 0 {
		goto x
	}
	aW = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	c = aW
y:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto z
	}
	if 1073741823 < w {
		goto l
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	W = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
	B = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aY, B, aZ)
	a = m.M
	if l == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		f = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	f = l
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = m.G21
	if a3 == a4 {
		goto B
	}
	n = f
	i = 0
	ae = b + 60
	af = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	o = Fn1643(m, n, ae, af)
	a = m.M
	if i == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if o == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G21
	if a5 == a6 {
		goto D
	}
	p = c
	j = 0
	ao = b + 60
	ap = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	g = Fn1643(m, p, ao, ap)
	a = m.M
	if j == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= q {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	if q == 1073741823 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	goto b
F:
	if h == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
h:
	aL = m.G5
	if u != aL {
		goto v
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		e = J
		goto b
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	e = L
	goto b
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = t
	goto h
j:
	aG = m.G1
	aH = Fn1731(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+45722)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto F
	}
	if l2 != 0 {
		u = h
		goto h
	}
	if h != 0 {
		u = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 45722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+94797, b+32)
	a = m.M
	goto c
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
a:
	aA = m.G1
	Fn1645(m, aA+45694, 25, aA+2171)
	a = m.M
	e = 0
	goto b
w:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto I
	}
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, R, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	S = Fn1648(m, A)
	a = m.M
	if S == 0 {
		goto a
	}
	d = S
	goto k
x:
	aX = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	c = aX
	goto y
q:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
f:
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
	goto q
z:
	if 1073741823 < w {
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		az = d
		goto q
	}
	goto a
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto J
	}
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, Y, a1)
	a = m.M
	if a2 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	Z = Fn1648(m, B)
	a = m.M
	if Z == 0 {
		goto f
	}
	f = Z
	goto m
B:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
K:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
L:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = C
	i = D
	ae = b + 56
	af = 2
	goto C
D:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = E
	j = F
	ao = b + 56
	ap = 2
	goto E
}
func Fn1751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, az, b, aA, v, C, aB, aC, d, D, aD, aE, aF, aG, aH, w int32
	var aI, aJ, aK, aL, E, F, aM, G, aN, H, aO, aP, g, I, J, aQ int32
	var K, L, N, O, aR, x, aS, j, P, Q, aT, aU, aV, R, r, aW int32
	var aX, aY, c, aZ, S, a0, T, a1, a2, h, a3, a4, y, z, U, V int32
	var W, X, Y, k, i, Z, l, aa, ab, ac, ad, ae, af, ag, a5, A int32
	var a6, n, ah, ai, a7, a8, a9, aj, f, ak, s, al, ba, bb, o, am int32
	var an, ao, ap, aq, ar, as, p, at, au, t, av, e, u, aw, ax, ay int32
	var q int32
	var bc int64
	_, _, _ = aH, aL, aY
	B = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	aA = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	if l3 == B {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	C = 0
	aB = m.G1
	aC = Fn1731(m, l3, l1+l2<<2, b+72, b+68, C, v, aB+56833)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC < C {
		goto u
	}
	if d != 0 {
		goto v
	}
	D = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 56833
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, D+84514, b+48)
	a = m.M
a:
	ay = m.G1
	Fn1645(m, ay+56805, 128, ay+2171)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		q = e
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		q = e
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		q = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	q = e
	goto c
d:
	av = m.G1
	Fn1645(m, av+56805, t, av+2171)
	a = m.M
	e = 0
	goto b
e:
	aZ = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[21])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if T == 0 {
		goto w
	}
	a1 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	h = a1
x:
	if h == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G21
	if a3 == a4 {
		goto z
	}
	Y = b + 76
	k = c
	i = 0
	Z = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	l = Fn1643(m, k, Y, Z)
	a = m.M
	if i == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l != 0 {
		goto B
	}
	t = 131
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 56833
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 24961
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+94797, b+16)
	a = m.M
	goto a
v:
	aM = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[21])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if H == 0 {
		goto C
	}
	aO = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	g = aO
D:
	if g != 0 {
		goto E
	}
	t = 129
	goto d
u:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
h:
	if l2 != 0 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 56833
	aI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, w+84514, b)
	a = m.M
	goto a
C:
	aP = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	g = aP
	goto D
E:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aQ = m.G5
	if g != aQ {
		goto F
	}
	K = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		e = K
		goto b
	}
	N = m.G11
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	e = N
	goto b
F:
	O = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15])))
	x = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22])))
	aS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, x, aS)
	a = m.M
	if j == 0 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	c = j
	goto e
G:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto m
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Q, aU)
	a = m.M
	if aV != 0 {
		goto H
	}
	t = 131
	goto d
m:
	R = Fn1648(m, x)
	a = m.M
	if R != 0 {
		c = R
		goto e
	}
	t = 131
	goto d
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
w:
	a2 = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	h = a2
	goto x
g:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		e = p
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		e = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = p
	goto b
n:
	p = 0
	goto g
o:
	as = m.G1
	Fn1645(m, as+56805, 132, as+2171)
	a = m.M
	goto n
y:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ar = m.G1
	Fn1645(m, ar+56805, 131, ar+2171)
	a = m.M
	e = 0
	goto b
z:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
J:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	Y = b + 72
	k = y
	i = z
	Z = 2
	goto A
B:
	ag = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[15])))
	A = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[23])))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, A, a6)
	a = m.M
	if n == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		f = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	f = n
r:
	ak = m.Env.PyObject_IsInstance(m, l, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak == -1 {
		goto L
	}
	if 1073741823 < s {
		goto s
	}
	al = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	ba = m.G11
	bb = m.G12
	if ak != 0 {
		goto M
	}
	o = ba
N:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		p = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	p = o
	goto g
K:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto O
	}
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ai, a8)
	a = m.M
	if a9 == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aj = Fn1648(m, A)
	a = m.M
	if aj == 0 {
		goto o
	}
	f = aj
	goto r
L:
	if 1073741823 < s {
		goto t
	}
	an = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ao = m.G1
	Fn1645(m, ao+56805, 132, ao+2171)
	a = m.M
	goto n
M:
	o = bb
	goto N
}
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, d, aL, B, aM, G, aN, aO, H, h, I, i, J, aP, K int32
	var aQ, L, j, N, aR, O, aS, P, k, Q, aT, R, aU, S, l, T int32
	var aV, U, aW, V, n, W, aX, X, aY, Y, o, p, q, r, s, Z int32
	var t, aa, aZ, ab, ac, u, a0, C, a1, a2, a3, a4, ad, v, a5, a6 int32
	var a7, a8, ae, af, ag, ah, c, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, a9, w, ba, bb, as, bc, x, at, au, e, av, aw, ax, ay, az int32
	var aA, f, D, y, aB, aC, aD, z, aE, bd, be, bf, bg, bh, E, F int32
	var A, aF, aG, aH, aI, aJ int32
	var g, bi, bj, bk, bl, bm int64
	_, _, _, _ = a0, a4, a7, bh
	aK = m.G0
	b = aK - 160
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	d = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	bi = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = 0
	aN = m.G1
	aO = Fn2072(m, l3, l1+l2<<2, b+64, b+112, G, B, aN+23011)
	a = m.M
	if aO < G {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if H != 0 {
		i = H
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = I + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	i = h
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J != 0 {
		j = J
		goto o
	}
	aP = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < K {
		goto p
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K + 1
p:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	j = L
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N != 0 {
		k = N
		goto q
	}
	aR = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < O {
		goto r
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = O + 1
r:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	k = P
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Q != 0 {
		l = Q
		goto s
	}
	aT = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < R {
		goto t
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = R + 1
t:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	l = S
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if T != 0 {
		n = T
		goto u
	}
	aV = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < U {
		goto v
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = U + 1
v:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	n = V
u:
	W = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if W != 0 {
		o = W
		goto w
	}
	aX = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < X {
		goto x
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = X + 1
x:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
	o = Y
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p != 0 {
		goto y
	}
	z = b + 64
c:
	aE = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE + 23011
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, aE+84514, b+48)
	a = m.M
	E = 0
i:
	F = E
z:
	A = *(*int32)(unsafe.Add(a, uint32(b+112+F)))
	if A == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d:
	aH = F + 4
	if aH != 40 {
		F = aH
		goto z
	}
	aI = m.G1
	Fn1806(m, aI+22984, 742, aI+2056)
	a = m.M
	aJ = 0
A:
	m.G0 = b + 160
	return aJ
a:
	D = 0
B:
	y = *(*int32)(unsafe.Add(a, uint32(b+112+D)))
	if y == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	aD = D + 4
	if aD != 40 {
		D = aD
		goto B
	}
	aJ = f
	goto A
j:
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	f = az
	goto a
f:
	av = m.G1
	Fn1806(m, av+22984, 742, av+2056)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		f = 0
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	ay = 0
	if ax != 0 {
		f = ay
		goto a
	}
	az = ay
	aA = e
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ai + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = q
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = k
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = s
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aq + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ar + 1
L:
	a9 = m.G2
	w = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	bb = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
	as = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[33])))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	x = Fn2089(m, ba, a9+925, bb, c, as, as, bc)
	a = m.M
	if x == 0 {
		e = c
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		f = x
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au == 0 {
		az = x
		aA = c
		goto j
	}
	f = x
	goto a
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	ae = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if ae != 0 {
		c = ae
		goto k
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto f
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 23011
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 24961
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, v+94797, b+16)
	a = m.M
	E = ad
	goto i
b:
	E = 0
	goto i
g:
	if l2 != 0 {
		goto h
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 23011
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, C+84514, b)
	a = m.M
	goto b
y:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		z = b + 64 | 4
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		z = b + 64 | 8
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if s == 0 {
		z = b + 64 | 12
		goto c
	}
	Z = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	if aa < 1 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 196 {
		goto l
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[36]))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(ab+826084+ac<<2)+3644))
	base.MemoryFill(m, u, int32(0), int32(196))
	a0 = m.Env.PyObject_Init(m, u, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
	goto k
}
func Fn2508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, E, t, u, F, v, G, aC, aD, H, aE, I, aF, J int32
	var j, aG, w, aH, x, K, y, L, aI, N, aJ, O, k, aK, aL, aM int32
	var d, g, h, e, aN, aO, aP, P, Q, R, l, z, aQ, aR, aS, S int32
	var T, aT, aU, c, U, V, A, W, B, aV, f, X, aW, aX, n, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, C, aj, ak, al, am, i int32
	var an, ao, ap, aq, ar, as, at, o, aY, aZ, a0, p, au, av, q, aw int32
	var ax, r, ay, az, aA, s int32
	var a1, a2 int64
	_, _ = aM, a0
	D = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == D {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, k+94797, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	aA = m.G1
	Fn2452(m, aA+70811, 225, aA+1773)
	a = m.M
	s = 0
g:
	m.G0 = b + 96
	return s
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+94797, b+32)
	a = m.M
	goto d
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto w
	}
	aN = m.G1
	aO = m.G6
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+45664)
	a = m.M
a:
	am = m.G1
	Fn2452(m, am+70811, 231, am+1773)
	a = m.M
	i = 0
n:
	if h == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if g == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		s = i
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		s = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = i
	goto g
j:
	if l2 != 2 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	aI = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < N {
		goto z
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = N + 1
z:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	d = O
	goto c
k:
	aC = m.G1
	aD = Fn2492(m, l3, l1+l2<<2, b+64, b+80, l2, t, aC+74495)
	a = m.M
	if aD < 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		j = H
		goto A
	}
	aE = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < I {
		goto B
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = I + 1
B:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	j = J
A:
	if 1 < uint32(l2) {
		d = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aG == 0 {
		at = l2
		goto m
	}
	w = l2 + 1
	if w == 2 {
		d = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if aH == 0 {
		at = w
		goto m
	}
	d = j
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto k
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
w:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = b + 68
	R = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	if z != aQ {
		goto F
	}
	S = 24
G:
	T = *(*int32)(unsafe.Add(a, uint32(l+S)))
	if T == 0 {
		goto o
	}
	aT = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, Q, -2147483646, 0)
	a = m.M
	c = aT
H:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if c == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto I
	}
	W = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	B = W
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aV = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[41])))
	if f == 0 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
K:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[42])))
	n = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483646), f)
	a = m.M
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
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if n == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto n
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto n
o:
	aU = m.Env.PyObject_VectorcallDict(m, l, Q, int32(-2147483646), int32(0))
	a = m.M
	c = aU
	goto H
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+85)))
	if aR&8 == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)+28))
	S = aS
	goto G
J:
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		ak = C
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj
L:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aH, b, L, n, N, w, O, x, P, y, Q, aI, aJ, z, R int32
	var A, S, B, T, o, aK, aL, aM, aN, aO, U, V, C, D, aP, E int32
	var F, d, e, aQ, aR, aS, aT, W, X, G, aU, H, aV, h, Y, Z int32
	var aW, aX, aY, aa, c, aZ, ab, a0, ac, a1, a2, f, a3, a4, I, J int32
	var ad, ae, af, ag, i, g, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, j, p, au, av, q, aw, ax, r, ay, az, k, s, a5 int32
	var a6, a7, t, aA, aB, u, aC, aD, v, aE, aF, aG, l int32
	var a8, a9 int64
	_, _ = aM, a7
	K = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == K {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto l
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 84458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, o+94797, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aG = m.G1
	Fn2738(m, aG+84363, 48, aG+2209)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 84458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, s+94797, b+32)
	a = m.M
	goto c
w:
	k = e + 2
	goto b
x:
	k = e + 3
	goto b
y:
	k = l2 + D
	goto b
f:
	X = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[46])))
	aV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aU, H, aV)
	a = m.M
	if h == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		c = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + 1
	c = h
o:
	aZ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[47])))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ac == 0 {
		goto A
	}
	a1 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, G, ab)
	a = m.M
	f = a1
B:
	if f == 0 {
		goto C
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G21
	if a3 == a4 {
		goto D
	}
	i = c
	g = 0
	ah = b + 68
	ai = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aj = 0
	ak = Fn2751(m, i, ah, ai, aj)
	a = m.M
	if g == aj {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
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
	if ak == 0 {
		goto a
	}
	j = ak
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		l = j
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		l = j
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
r:
	U = 3
	V = l2 & U
	if V == U {
		F = l2
		goto G
	}
	C = b + 80 + l2<<2
	D = 0
H:
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if aP == 0 {
		goto y
	}
	E = D + 1
	if V^E != 3 {
		C = C + 4
		D = E
		goto H
	}
	F = l2 + E
G:
	if uint32(l2) < 3 {
		goto f
	}
	d = b + 80 + F<<2
	e = F
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ == 0 {
		k = e
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aR != 0 {
		goto J
	}
	k = e + 1
	goto b
t:
	aN = m.G1
	aO = Fn2828(m, l3, N, b+64, b+80, l2, n, aN+84458)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	aI = m.G1
	aJ = Fn2828(m, l3, N, b+64, b+80, l2, n, aI+84458)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto r
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
J:
	aS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aS == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aT == 0 {
		goto x
	}
	W = e + 4
	if W != 3 {
		d = d + 16
		e = W
		goto I
	}
	goto f
a:
	at = m.G1
	Fn2738(m, at+84363, 52, at+2209)
	a = m.M
	j = 0
	goto F
z:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto Q
	}
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, Z, aX)
	a = m.M
	if aY == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	aa = Fn2759(m, H)
	a = m.M
	if aa == 0 {
		goto a
	}
	c = aa
	goto o
A:
	a2 = m.Env.PyObject_GetAttr(m, G, ab)
	a = m.M
	f = a2
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
R:
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
S:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	i = I
	g = J
	ah = b + 64
	ai = 2
	goto E
}
func Fn4093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aV, b, aW, z, A, Q, aX, aY, h, B, R, C, S, i, aZ int32
	var T, U, a0, a1, a2, V, W, D, X, t, E, l, Y, Z, a3, F int32
	var a4, n, aa, ab, a5, a6, a7, ac, d, a8, ad, a9, ae, ba, bb, e int32
	var u, af, ag, bc, G, bd, o, ah, ai, be, bf, bg, aj, j, bh, bi int32
	var H, I, ak, al, am, an, p, k, ao, ap, aq, c, ar, as, at, au int32
	var av, aw, ax, bj, J, bk, q, ay, az, bl, bm, bn, aA, g, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, K, v, aN, aO, aP, aQ int32
	var L, r, w, bo, N, x, O, aR, f, y, aS, aT, aU, s int32
	var bp int64
	_ = a2
	P = 0
	aV = m.G0
	b = aV - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	aW = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	if l3 == P {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z <= -1 {
		goto b
	}
	if z == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 256
	aZ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	if -1 < l2 {
		goto z
	}
	T = i + 7675
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if -1 < l2 {
		goto B
	}
	U = i + 24961
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, i+94797, b)
	a = m.M
b:
	aU = m.G1
	Fn4018(m, aU+233, 141, aU+2956)
	a = m.M
	s = 0
c:
	m.G0 = b + 48
	return s
k:
	Z = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[49])))
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a3, F, a4)
	a = m.M
	if n == 0 {
		goto D
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		d = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
	d = n
l:
	a8 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[51])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ae == 0 {
		goto E
	}
	ba = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, d, ad)
	a = m.M
	e = ba
F:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto G
	}
	if 1073741823 < u {
		goto m
	}
	af = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ag = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[49])))
	G = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[52])))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bc, G, bd)
	a = m.M
	if o == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		j = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	j = o
n:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G21
	if bh == bi {
		goto I
	}
	p = e
	k = 0
	ao = b + 36
	ap = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	aq = 0
	c = Fn4012(m, p, ao, ap, aq)
	a = m.M
	if k == aq {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if c == 0 {
		goto f
	}
	ax = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[53])))
	bk = *(*int32)(unsafe.Add(a, uint32(J)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bj, J, bk)
	a = m.M
	if q == 0 {
		goto K
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		g = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ay + 1
	g = q
q:
	aB = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if aB != -1 {
		goto L
	}
	K = c
	v = g
	aN = 143
M:
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	aQ = m.G1
	Fn4018(m, aQ+233, aN, aQ+2956)
	a = m.M
	L = 0
	if K == L {
		f = L
		goto a
	}
	r = K
	w = L
g:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	N = r
	x = w
	O = bo
N:
	if 1073741823 < O {
		f = x
		goto a
	}
	aR = O + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aR
	if aR != 0 {
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	f = x
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		s = f
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		s = f
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		s = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = f
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Y = l
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	l = t
	goto d
O:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= X {
		l = D
		goto d
	}
	t = D
	E = X
	goto h
P:
	if h == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto O
	default:
		goto y
	}
j:
	aX = m.G1
	aY = Fn4094(m, l3, l1+l2<<2, b+32, b+28, l2, z, aX+256)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aY < 0 {
		goto P
	}
	if h != 0 {
		Y = h
		goto k
	}
	B = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if R < 1073741824 {
		t = B
		E = R
		goto h
	}
	l = B
	goto d
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	goto j
Q:
	C = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if S < 1073741824 {
		t = C
		E = S
		goto h
	}
	l = C
	goto d
z:
	T = i + 7248
	goto A
B:
	U = i + 95378
	goto C
s:
	K = 0
	v = e
	aN = 142
	goto M
t:
	aM = m.G1
	Fn4018(m, aM+233, 143, aM+2956)
	a = m.M
	r = c
	w = 0
	goto g
f:
	aL = m.G1
	Fn4018(m, aL+233, 142, aL+2956)
	a = m.M
	f = 0
	goto a
D:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto S
	}
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, ab, a6)
	a = m.M
	if a7 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ac = Fn4020(m, F)
	a = m.M
	if ac == 0 {
		goto f
	}
	d = ac
	goto l
E:
	bb = m.Env.PyObject_GetAttr(m, d, ad)
	a = m.M
	e = bb
	goto F
G:
	if 1073741823 < u {
		goto u
	}
	aJ = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aK = m.G1
	Fn4018(m, aK+233, 142, aK+2956)
	a = m.M
	f = 0
	goto a
H:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto T
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, ai, bf)
	a = m.M
	if bg == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	aj = Fn4020(m, G)
	a = m.M
	if aj == 0 {
		goto s
	}
	j = aj
	goto n
I:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	p = H
	k = I
	ao = b + 32
	ap = 3
	goto J
K:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto W
	}
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, az, bm)
	a = m.M
	if bn == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aA = Fn4020(m, J)
	a = m.M
	if aA == 0 {
		goto t
	}
	g = aA
	goto q
L:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if aB == 0 {
		goto X
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE <= 1073741823 {
		goto Y
	}
	f = c
	goto a
X:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		r = c
		w = aG
		goto g
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	r = c
	w = aI
	goto g
Y:
	aF = aE + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	N = c
	x = c
	O = aF
	goto N
}
func Fn5441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aK, b, aL, D, E, O, F, aM, aN, j, y, aO, aP, aQ, z int32
	var P, o, Q, A, R, aR, S, T, p, aS, B, aT, aU, aV, U, V int32
	var aW, W, X, Y, Z, aa, ab, c, ac, ad, aX, G, aY, q, ae, af int32
	var aZ, a0, a1, ag, e, a2, a3, H, I, ah, ai, aj, ak, r, al, l int32
	var am, a4, d, an, ao, ap, aq, s, J, t, a5, a6, a7, a8, u, a9 int32
	var ba, K, L, ar, as, at, au, av, v, n, aw, f, ax, ay, az, aA int32
	var aB, aC, w, aD, aE, g, h, aF, i, k, aG, aH, C, aI, aJ, x int32
	var bb int64
	_, _, _ = aQ, aS, aV
	N = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aL = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == N {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 19704
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 95378
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, B+94797, b)
	a = m.M
b:
	ab = m.G1
	Fn5134(m, ab+19694, 1182, ab+2003)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
c:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		x = i
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		x = i
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		x = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = i
	goto d
a:
	aF = m.G1
	Fn5134(m, aF+19694, h, aF+2003)
	a = m.M
	i = 0
	k = g
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
v:
	ad = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57])))
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aX, G, aY)
	a = m.M
	if q == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		e = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	e = q
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G21
	if a2 == a3 {
		goto x
	}
	r = e
	al = b + 60
	l = 0
	am = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	d = Fn5122(m, r, al, am)
	a = m.M
	if l == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = 1183
	if d == 0 {
		g = c
		h = s
		goto a
	}
	J = 0
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[60])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[61])))
	u = Fn5118(m, t+716904, J, a5, c, a6, a7, a8)
	a = m.M
	if u == J {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G21
	if a9 == ba {
		goto A
	}
	av = b + 60
	v = d
	n = J
	aw = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = Fn5122(m, v, av, aw)
	a = m.M
	if n == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if f == 0 {
		g = c
		h = s
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= w {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	if w == 1073741823 {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		i = f
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = f
	k = c
	goto c
p:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+152))
	W = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if W != 0 {
		c = W
		goto k
	}
	X = 1182
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		h = X
		goto a
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	h = X
	goto a
C:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	Q = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	if R < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aR != 12 {
		goto p
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[56]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+855796+T<<2)+2976))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	aS = m.Env.PyObject_Init(m, p, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto k
h:
	if l2 != 1 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	o = z
	goto g
i:
	F = 0
	aM = m.G1
	aN = Fn5294(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, aM+19704, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < F {
		goto C
	}
	if l2 != 0 {
		o = j
		goto g
	}
	if j != 0 {
		o = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 19704
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 95378
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, y+94797, b+32)
	a = m.M
	goto b
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto i
w:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, af, a0)
	a = m.M
	if a1 != 0 {
		goto F
	}
	g = c
	h = 1183
	goto a
q:
	ag = Fn5132(m, G)
	a = m.M
	if ag != 0 {
		e = ag
		goto l
	}
	g = c
	h = 1183
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
H:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	r = H
	al = b + 56
	l = I
	am = 2
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		g = c
		h = s
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		g = c
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = c
	h = s
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
I:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
J:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	av = b + 56
	v = K
	n = L
	aw = 2
	goto B
}
func Fn5664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, p, I, w, J, x, K, aC, aD, y, L, z, N int32
	var q, aE, aF, aG, aH, aI, O, A, B, P, aJ, Q, R, C, i, j int32
	var aK, aL, aM, aN, S, aO, c, aP, aQ, d, T, aR, U, V, aS, aT int32
	var aU, aV, W, X, aW, Y, Z, aX, D, aY, k, aa, ab, aZ, a0, a1 int32
	var ac, f, a2, ad, a3, ae, a4, a5, e, r, af, ag, a6, a7, ah, ai int32
	var E, aj, ak, al, F, am, g, an, ao, ap, aq, ar, l, a8, G, s int32
	var as, h, at, au, n, t, a9, ba, bb, u, av, aw, v, ax, ay, az int32
	var o int32
	var bc int64
	_, _ = aG, bb
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bc = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	I = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 43331
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+94797, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	az = m.G1
	Fn5477(m, az+43326, 236, az+3391)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 43331
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, t+94797, b+32)
	a = m.M
	goto c
v:
	n = i + 2
	goto b
w:
	n = i + 3
	goto b
f:
	aO = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = m.G11
	aQ = m.G12
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = base.B2i32(c == aQ) | (base.B2i32(c == aP) | base.B2i32(c == aO))
	if T != 1 {
		goto x
	}
	aR = m.G12
	V = base.B2i32(c == aR)
y:
	if V == 0 {
		goto z
	}
	aS = m.G12
	if d == aS {
		goto m
	}
	aT = m.G11
	if d == aT {
		goto m
	}
	aU = m.G5
	if d != aU {
		goto A
	}
m:
	aV = m.G12
	X = base.B2i32(d == aV)
B:
	if X != 0 {
		goto C
	}
z:
	if T == 0 {
		goto D
	}
	aW = m.G12
	ao = base.B2i32(c == aW)
E:
	if ao == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap <= 1073741823 {
		goto G
	}
	h = c
g:
	if d == 0 {
		o = h
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		o = h
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = h
	goto e
n:
	O = (2 - l2) & 3
	if O == 0 {
		C = l2
		goto H
	}
	A = l2
	B = b + 56 + l2<<2
	P = O
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		n = A
		goto b
	}
	Q = A + 1
	R = P + -1
	if R != 0 {
		A = Q
		B = B + 4
		P = R
		goto I
	}
	C = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = C
	j = b + 56 + C<<2
J:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if aK == 0 {
		n = i
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aL != 0 {
		goto K
	}
	n = i + 1
	goto b
s:
	aH = m.G1
	aI = Fn5627(m, l3, I, b+64, b+56, l2, p, aH+43331)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aC = m.G1
	aD = Fn5627(m, l3, I, b+64, b+56, l2, p, aC+43331)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
K:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aN == 0 {
		goto w
	}
	S = i + 4
	if S != 2 {
		i = S
		j = j + 16
		goto J
	}
	goto f
o:
	if 1073741823 < G {
		h = s
		goto g
	}
	as = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		h = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = s
	goto g
h:
	if c == 0 {
		h = l
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	G = a8
	s = l
	goto o
a:
	an = m.G1
	Fn5477(m, an+43326, g, an+3391)
	a = m.M
	l = 0
	goto h
x:
	U = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= U {
		V = U
		goto y
	}
	g = 238
	goto a
C:
	Z = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
	D = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	aY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aX, D, aY)
	a = m.M
	if k == 0 {
		goto P
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		f = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	f = k
p:
	a2 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[66])))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ae == 0 {
		goto Q
	}
	a4 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	e = a4
R:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto S
	}
	if 1073741823 < r {
		goto q
	}
	af = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ah = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto j
	}
	E = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		ak = E
		goto U
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj
U:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if ah != 0 {
		l = ah
		goto h
	}
	g = 240
	goto a
A:
	W = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= W {
		X = W
		goto B
	}
	g = 238
	goto a
D:
	Y = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Y {
		ao = Y
		goto E
	}
	g = 239
	goto a
P:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto r
	}
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, ab, a0)
	a = m.M
	if a1 != 0 {
		goto V
	}
	g = 240
	goto a
r:
	ac = Fn5484(m, D)
	a = m.M
	if ac != 0 {
		f = ac
		goto p
	}
	g = 240
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
Q:
	a5 = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	e = a5
	goto R
S:
	F = 240
	if 1073741823 < r {
		g = F
		goto a
	}
	am = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		g = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = F
	goto a
F:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		l = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
	l = d
	goto h
G:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	G = aq
	s = c
	goto o
}
func Fn5694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, H, aG, y, z, I, A, J, aH, aI, K, aJ, L, aK, N int32
	var B, aL, n, aM, aN, aO, o, O, P, p, Q, C, D, R, aP, S int32
	var aQ, T, q, r, c, U, d, V, aR, aS, aT, f, aU, W, X, Y int32
	var aV, aW, aX, s, Z, aa, ab, ac, ad, aY, aZ, t, ae, af, ag, ah int32
	var u, ai, a0, a1, a2, aj, a3, e, a4, a5, E, F, ak, al, am, an int32
	var g, j, ao, ap, aq, ar, as, at, au, av, a6, a7, a8, G, aw, ax int32
	var h, i, ay, v, k, az, aA, w, aB, aC, x, aD, aE, l int32
	var a9 int64
	_, _, _, _, _, _ = aO, aT, aU, aX, a2, a8
	aF = m.G0
	b = aF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	H = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	if l3 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 46790
	aU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	W = f + 7248
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto x
	}
	X = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto z
	}
	Y = f + 24961
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, f+94797, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ab = m.G1
	Fn5477(m, ab+46755, 409, ab+3391)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
l:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		l = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		l = k
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = k
	goto c
a:
	ay = m.G1
	Fn5477(m, ay+46755, h, ay+3391)
	a = m.M
	v = i
	k = 0
	goto l
B:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
C:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ad == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	t = m.Env.PyObject_VectorcallMethod(m, aZ, b+112, int32(-2147483645), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if t != 0 {
		goto E
	}
	h = 410
	i = c
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
F:
	d = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if d != 0 {
		goto B
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 51033
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, V+55760, b+32)
	a = m.M
	h = 410
	i = c
	goto a
i:
	switch l2 + -1 {
	case 0:
		C = 0
		goto o
	case 1:
		goto G
	default:
		goto u
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	aH = m.G1
	aI = Fn5627(m, l3, l1+l2<<2, b+112, b+104, l2, y, aH+46790)
	a = m.M
	if aI < 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K != 0 {
		B = K
		goto H
	}
	aJ = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < L {
		goto I
	}
	aK = m.G11
	*(*int32)(unsafe.Add(a, uint32(aK))) = L + 1
I:
	N = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	B = N
H:
	if l2 != 0 {
		q = B
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL != 0 {
		q = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n + 46790
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n + 95378
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+94797, b+80)
	a = m.M
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto j
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto k
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	if C != 0 {
		q = C
		goto d
	}
	aP = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < S {
		goto M
	}
	aQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(aQ))) = S + 1
M:
	T = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	q = T
	goto d
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	C = p
	goto o
v:
	W = f + 7675
	goto w
x:
	X = 1
	goto y
z:
	Y = f + 95378
	goto A
p:
	h = 411
	i = t
	goto a
D:
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 7836
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, av+55760, b+48)
	a = m.M
	G = 410
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		h = G
		i = c
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		h = G
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = G
	i = c
	goto a
E:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if u == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 6932
		a0 = m.G16
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
		a2 = m.Env.PyErr_Format(m, a1, ai+55760, b+64)
		a = m.M
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		e = u
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = a3
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G21
	if a4 == a5 {
		goto P
	}
	g = 0
	j = e
	ao = b + 116
	ap = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	aq = Fn5470(m, j, ao, ap)
	a = m.M
	if g == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if aq == 0 {
		goto p
	}
	v = t
	k = aq
	goto l
P:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
S:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	g = F
	j = E
	ao = b + 112
	ap = 3
	goto Q
}
func Fn6092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, H, aD, q, I, z, J, A, K, aE, aF, B, L, C, N int32
	var r, aG, aH, aI, aJ, aK, O, D, E, P, aL, Q, R, F, h, i int32
	var aM, aN, aO, aP, S, aQ, T, aR, j, aS, U, aT, aU, c, aV, aW int32
	var aX, aY, V, W, g, X, aZ, Y, a0, Z, aa, ab, ac, ad, ae, af int32
	var ag, e, k, ah, l, ai, s, G, d, a1, a2, t, aj, ak, al, am int32
	var an, ao, ap, aq, n, ar, as, f, u, at, au, v, av, aw, o, w int32
	var a3, a4, a5, x, ax, ay, y, az, aA, aB, p int32
	var a6 int64
	_, _ = aI, a5
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	a6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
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
	I = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24961
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+94797, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aB = m.G1
	Fn5971(m, aB+53641, 168, aB+3376)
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
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, w+94797, b+32)
	a = m.M
	goto c
x:
	o = h + 2
	goto a
y:
	o = h + 3
	goto a
f:
	aQ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[73])))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if U == 0 {
		goto z
	}
	aT = m.T0[U].(func(*base.Module, int32, int32) int32)(m, j, T)
	a = m.M
	c = aT
A:
	if c == 0 {
		goto i
	}
	aV = m.G12
	if c == aV {
		goto m
	}
	aW = m.G11
	if c == aW {
		goto m
	}
	aX = m.G5
	if c != aX {
		goto B
	}
m:
	aY = m.G12
	W = base.B2i32(c == aY)
C:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 0 {
		goto D
	}
	if 1073741823 < g {
		goto n
	}
	X = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[74])))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if Z == 0 {
		goto E
	}
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, j, Y)
	a = m.M
	if aa == 0 {
		goto i
	}
	e = aa
F:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		d = e
		goto b
	}
	ah = k + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if k == 1073741823 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		s = e
		G = ah
		goto o
	}
	l = e
G:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		d = l
		goto b
	}
	s = l
	G = ai + 1
o:
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	d = s
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	t = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if t == 0 {
		goto H
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		n = an
		goto r
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	n = ap
r:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		f = n
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		f = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = n
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = f
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		p = f
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
s:
	O = (2 - l2) & 3
	if O == 0 {
		F = l2
		goto I
	}
	D = l2
	E = b + 72 + l2<<2
	P = O
J:
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if aL == 0 {
		o = D
		goto a
	}
	Q = D + 1
	R = P + -1
	if R != 0 {
		D = Q
		E = E + 4
		P = R
		goto J
	}
	F = Q
I:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = F
	i = b + 72 + F<<2
K:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if aM == 0 {
		o = h
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aN != 0 {
		goto L
	}
	o = h + 1
	goto a
u:
	aJ = m.G1
	aK = Fn6072(m, l3, I, b+56, b+72, l2, q, aJ+53651)
	a = m.M
	if aK < 0 {
		goto c
	}
	goto s
k:
	if l2 != 2 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aE = m.G1
	aF = Fn6072(m, l3, I, b+56, b+72, l2, q, aE+53651)
	a = m.M
	if aF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
L:
	aO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aO == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aP == 0 {
		goto y
	}
	S = h + 4
	if S != 2 {
		h = S
		i = i + 16
		goto K
	}
	goto f
z:
	aU = m.Env.PyObject_GetAttr(m, j, T)
	a = m.M
	c = aU
	goto A
i:
	ag = m.G1
	Fn5971(m, ag+53641, 170, ag+3376)
	a = m.M
	f = 0
	goto g
E:
	af = m.Env.PyObject_GetAttr(m, j, Y)
	a = m.M
	if af != 0 {
		e = af
		goto F
	}
	goto i
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ae = m.G1
	Fn5971(m, ae+53641, 170, ae+3376)
	a = m.M
	f = 0
	goto g
B:
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if V < 0 {
		goto Q
	}
	W = V
	goto C
D:
	if 1073741823 < g {
		d = c
		goto b
	}
	ab = g + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if g == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		s = c
		G = ab
		goto o
	}
	l = c
	goto G
H:
	aq = m.G1
	Fn5971(m, aq+53641, 171, aq+3376)
	a = m.M
	n = 0
	goto r
}
func Fn6094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aw, b, ax, t, u, A, ay, az, i, k, aA, aB, aC, l, B int32
	var c, aD, C, aE, D, aF, n, aG, aH, aI, E, F, aJ, e, aK, aL int32
	var aM, aN, G, H, I, J, aO, o, aP, K, aQ, aR, v, aS, L, aT int32
	var aU, f, N, O, P, aV, aW, d, Q, w, R, S, T, U, aX, V int32
	var aY, W, aZ, a0, g, X, Y, a1, a2, j, Z, x, aa, ab, ac, a3 int32
	var a4, p, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var a5, q, y, ar, r, as, h, at, au, av, s int32
	var a6 int64
	_, _ = aC, aI
	z = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ax = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == z {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 8458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 95378
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+94797, b)
	a = m.M
a:
	av = m.G1
	Fn5971(m, av+8448, 191, av+3376)
	a = m.M
	s = 0
e:
	m.G0 = b + 64
	return s
k:
	if e != 0 {
		goto v
	}
	r = 196
f:
	as = m.G1
	Fn5971(m, as+8448, r, as+3376)
	a = m.M
	h = 0
b:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		s = h
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = h
	goto e
w:
	aJ = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	e = aJ
	goto k
x:
	if i == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
c:
	aD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[73])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if D == 0 {
		goto w
	}
	aF = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	e = aF
	goto k
i:
	if l2 != 1 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	c = l
	goto c
j:
	ay = m.G1
	az = Fn6072(m, l3, l1+l2<<2, b+56, b+52, l2, t, ay+8458)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto x
	}
	if l2 != 0 {
		c = i
		goto c
	}
	if i != 0 {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 8458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+94797, b+32)
	a = m.M
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto j
v:
	aK = m.G12
	if e == aK {
		goto l
	}
	aL = m.G11
	if e == aL {
		goto l
	}
	aM = m.G5
	if e != aM {
		goto z
	}
l:
	aN = m.G12
	H = base.B2i32(e == aN)
A:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if H == 0 {
		goto B
	}
	aP = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[73])))
	if o == 0 {
		goto C
	}
	aQ = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	v = aQ
D:
	if v != 0 {
		h = v
		goto b
	}
	r = 197
	goto f
n:
	if 1073741823 < y {
		h = q
		goto b
	}
	ar = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = q
	goto b
d:
	aq = m.G1
	Fn5971(m, aq+8448, 200, aq+3376)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	y = a5
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	an = m.G1
	Fn5971(m, an+8448, 196, an+3376)
	a = m.M
	h = 0
	goto b
z:
	G = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if G < 0 {
		goto E
	}
	H = G
	goto A
B:
	aS = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[77])))
	if o == 0 {
		goto F
	}
	aT = m.T0[o].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	f = aT
G:
	N = 199
	if f == 0 {
		r = N
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
H:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	d = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto g
	}
	w = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		S = w
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto g
	}
	S = R
I:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if d == 0 {
		r = N
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
J:
	aX = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[74])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if W == 0 {
		goto K
	}
	aZ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	g = aZ
L:
	if g == 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
M:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto h
	}
	x = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		ab = x
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa
N:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if j == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, a4, b+56, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto q
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if p == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto O
	}
	h = d
	goto b
C:
	aR = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	v = aR
	goto D
F:
	aU = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	f = aU
	goto G
K:
	a0 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	g = a0
	goto L
O:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	q = d
	y = ak
	goto n
}
func Fn6517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, S, aJ, t, T, B, U, C, V, D, aK, aL, E, W, F int32
	var X, u, aM, aN, aO, G, aP, aQ, Y, H, I, Z, aR, aa, ab, J int32
	var k, l, aS, aT, aU, aV, ac, aW, ad, p, e, aX, ae, af, n, c int32
	var aY, ag, aZ, a0, a1, a2, a3, d, a4, a5, ah, a6, a7, a8, v, K int32
	var ai, aj, ak, al, am, q, an, ao, L, N, O, a9, ba, P, ap, bb int32
	var bc, Q, bd, be, R, g, aq, ar, as, at, au, bf, bg, o, bh, bi int32
	var w, av, aw, ax, h, i, j, ay, f, x, az, aA, aB, aC, r, y int32
	var bj, bk, bl, z, aD, aE, A, aF, aG, aH, s int32
	var bm int64
	_, _ = aO, bl
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto l
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 84917
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+94797, b)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aH = m.G1
	Fn6298(m, aH+84890, 1000, aH+1266)
	a = m.M
	s = 0
g:
	m.G0 = b + 80
	return s
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 84917
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+94797, b+32)
	a = m.M
	goto e
w:
	r = k + 2
	goto c
x:
	r = k + 3
	goto c
h:
	aW = m.G1
	ad = 0
	p = 1001
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[82])))
	ae = m.Env.PySequence_Contains(m, e, aX)
	a = m.M
	if ad <= ae {
		goto y
	}
	af = 0
	h = p
	i = af
	j = af
a:
	Fn6265(m, i)
	a = m.M
	Fn6265(m, j)
	a = m.M
	ay = m.G1
	Fn6298(m, ay+84890, h, ay+1266)
	a = m.M
	f = ad
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if e == 0 {
		s = f
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		s = f
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		s = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = f
	goto g
n:
	Y = (2 - l2) & 3
	if Y == 0 {
		J = l2
		goto z
	}
	H = l2
	I = b + 72 + l2<<2
	Z = Y
A:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if aR == 0 {
		r = H
		goto c
	}
	aa = H + 1
	ab = Z + -1
	if ab != 0 {
		H = aa
		I = I + 4
		Z = ab
		goto A
	}
	J = aa
z:
	if uint32(l2+1) < 3 {
		goto h
	}
	k = J
	l = b + 72 + J<<2
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS == 0 {
		r = k
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aT != 0 {
		goto C
	}
	r = k + 1
	goto c
t:
	G = 0
	aP = m.G1
	aQ = Fn6398(m, l3, T, b+56, G, b+72, l2, t, aP+84917, G)
	a = m.M
	if aQ < G {
		goto e
	}
	goto n
l:
	if l2 != 2 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aK = m.G1
	aL = Fn6398(m, l3, T, b+56, D, b+72, l2, t, aK+84917, D)
	a = m.M
	if aL < D {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aU == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aV == 0 {
		goto x
	}
	ac = k + 4
	if ac != 2 {
		k = ac
		l = l + 16
		goto B
	}
	goto h
y:
	if ae != 1 {
		goto o
	}
	n = 0
	c = Fn6512(m, e, n, n)
	a = m.M
	if c != 0 {
		goto H
	}
	h = p
	i = 0
	j = n
	goto a
o:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
	f = e
	goto d
H:
	aY = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[83])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aZ == 0 {
		a0 = m.G1
		a1 = m.G29
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		m.Env.PyErr_SetString(m, a2, a0+59561)
		a = m.M
		h = p
		i = c
		j = n
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	d = m.Env.PyLong_FromLong(m, a3)
	a = m.M
	if d == 0 {
		h = p
		i = c
		j = n
		goto a
	}
	a4 = m.G5
	if d != a4 {
		goto I
	}
	a5 = m.G5
	if c != a5 {
		goto p
	}
	g = 0
b:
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
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if g == 0 {
		goto o
	}
	au = 1002
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[83])))
	o = m.Env.PyNumber_Add(m, bg, e)
	a = m.M
	if o != 0 {
		goto J
	}
	h = au
	i = 0
	j = n
	goto a
k:
	g = base.B2i32(R != 0)
	goto b
K:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = bd - be
	goto k
s:
	if 0 <= Q {
		g = Q
		goto b
	}
	h = p
	i = c
	j = d
	goto a
p:
	bb = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	bc = Fn6417(m, bb)
	a = m.M
	Q = bc
	goto s
I:
	if c == d {
		g = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G33
	if ah == a6 {
		a7 = Fn6437(m, c, d)
		a = m.M
		Q = a7
		goto s
	}
	a8 = m.G34
	if ah != a8 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != K {
		goto L
	}
	q = int32(uint32(v) >> 3)
M:
	an = 0
	if q == an {
		g = an
		goto b
	}
	if q == 1 {
		goto K
	}
	ao = q<<2 + 8
	L = c + ao
	N = q
	O = d + ao
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		R = P
		goto k
	}
	ap = -4
	if P == 0 {
		L = L + ap
		N = N + -1
		O = O + ap
		goto N
	}
	R = P
	goto k
L:
	ai = 3
	aj = v & ai
	if aj != K&ai {
		g = 1
		goto b
	}
	ak = 1
	al = 3
	am = int32(uint32(v) >> (uint(al) % 32))
	if base.B2i32(am-int32(uint32(K)>>(uint(al)%32)) != 0)&base.B2i32(aj != ak) != 0 {
		g = ak
		goto b
	}
	q = am
	goto M
J:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[84])))
	w = m.Env.PyNumber_Add(m, o, bi)
	a = m.M
	if w == 0 {
		h = au
		i = 0
		j = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(av <= 1073741823) {
		f = w
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		f = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = w
	goto d
}
func Fn6668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aD, b, aE, z, A, I, aF, aG, h, r, aH, aI, aJ, s, J int32
	var c, aK, t, aL, aM, aN, K, L, N, aO, B, aP, n, O, P, aQ int32
	var aR, aS, Q, f, aT, aU, C, D, R, S, T, U, V, o, j, W int32
	var e, X, Y, Z, aa, aV, aW, aX, aY, ab, ac, ad, ae, af, ag, aZ int32
	var E, a0, p, ah, ai, a1, a2, a3, aj, k, a4, a5, l, ak, al, am int32
	var an, a6, a7, i, ao, ap, a8, a9, u, v, aq, ar, as, at, au, av int32
	var w, x, aw, ax, F, G, d, ay, az, aA, g, y, aB, aC, q int32
	var ba int64
	_, _ = aJ, aN
	H = 0
	aD = m.G0
	b = aD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aE = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == H {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52792
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+94797, b)
	a = m.M
b:
	az = m.G1
	Fn6578(m, az+52779, 184, az+2443)
	a = m.M
	q = 0
d:
	m.G0 = b + 64
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		q = g
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		q = g
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		q = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = g
	goto d
j:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
	g = c
	goto c
y:
	N = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[86])))
	B = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[87])))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aO, B, aP)
	a = m.M
	if n == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		f = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	f = n
k:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = m.G21
	if aT == aU {
		goto A
	}
	V = b + 60
	o = f
	j = 0
	W = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	e = Fn6570(m, o, V, W)
	a = m.M
	if j == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if e != 0 {
		goto C
	}
	d = 191
a:
	ay = m.G1
	Fn6578(m, ay+52779, d, ay+2443)
	a = m.M
	g = 0
	goto c
D:
	if h == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	aK = m.G5
	if c != aK {
		goto y
	}
	goto j
h:
	if l2 != 1 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	c = s
	goto f
i:
	aF = m.G1
	aG = Fn6669(m, l3, l1+l2<<2, b+56, b+52, l2, z, aF+52792)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aG < 0 {
		goto D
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 52792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 95378
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+94797, b+32)
	a = m.M
	goto b
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto i
z:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto m
	}
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, P, aR)
	a = m.M
	if aS != 0 {
		goto G
	}
	d = 191
	goto a
m:
	Q = Fn6571(m, B)
	a = m.M
	if Q != 0 {
		f = Q
		goto k
	}
	d = 191
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
A:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
H:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
I:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	V = b + 56
	o = C
	j = D
	W = 2
	goto B
C:
	aV = m.G12
	if e == aV {
		goto o
	}
	aW = m.G11
	if e == aW {
		goto o
	}
	aX = m.G5
	if e != aX {
		goto J
	}
o:
	aY = m.G12
	ac = base.B2i32(e == aY)
K:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if ac != 0 {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
L:
	ag = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[86])))
	E = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[88])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, E, a0)
	a = m.M
	if p == 0 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		k = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	k = p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l != 0 {
		goto N
	}
	d = 194
	goto a
g:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	d = F
	goto a
t:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		d = w
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		d = w
		goto a
	}
	F = w
	G = x
	goto g
J:
	ab = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto K
	}
	w = 191
	x = e
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at <= 1073741823 {
		goto O
	}
	d = 194
	goto a
M:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto P
	}
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ai, a2)
	a = m.M
	if a3 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aj = Fn6571(m, E)
	a = m.M
	if aj == 0 {
		goto u
	}
	k = aj
	goto q
N:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[90])))
	i = m.Env.PyNumber_Add(m, a7, l)
	a = m.M
	if i == 0 {
		w = 194
		x = l
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[90])))
	u = m.Env.PyNumber_Add(m, i, a9)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 0 {
		goto Q
	}
	if v <= 1073741823 {
		goto R
	}
	g = u
	goto c
Q:
	if v <= 1073741823 {
		goto S
	}
	d = 194
	goto a
R:
	aq = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		g = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = u
	goto c
S:
	ar = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 194
	if ar == 0 {
		F = as
		G = i
		goto g
	}
	d = as
	goto a
O:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	av = 194
	if au != 0 {
		d = av
		goto a
	}
	F = av
	G = c
	goto g
}
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aD, b, aE, x, y, F, z, aF, aG, h, s, aH, aI, aJ, t int32
	var G, n, H, aK, A, aL, o, I, u, aM, aN, aO, J, K, L, aP int32
	var aQ, aR, N, e, aS, O, aT, P, aU, aV, d, v, Q, aW, R, aX int32
	var S, aY, aZ, f, T, a0, U, a1, V, a2, a3, c, W, X, a4, a5 int32
	var a6, a7, Y, Z, aa, ab, i, ac, a8, B, ad, a9, ba, g, bb, bc int32
	var C, D, ae, af, ag, ah, ai, j, p, aj, bd, be, ak, al, am, an int32
	var ao, ap, aq, ar, k, l, as, at, au, av, aw, ax, ay, az, q, w int32
	var aA, aB, aC, r int32
	var bf int64
	_, _ = aJ, aO
	E = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aE = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == E {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 24417
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+94797, b)
	a = m.M
b:
	aC = m.G1
	Fn7008(m, aC+24387, 235, aC+4278)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		r = q
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		r = q
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		r = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto d
a:
	az = m.G1
	Fn7008(m, az+24387, 237, az+4278)
	a = m.M
	q = 0
	goto k
e:
	aS = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[94])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if P == 0 {
		goto x
	}
	aU = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	d = aU
y:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto z
	}
	if 1073741823 < v {
		goto l
	}
	Q = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aW = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[95])))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if S == 0 {
		goto A
	}
	aY = m.T0[S].(func(*base.Module, int32, int32) int32)(m, n, R)
	a = m.M
	f = aY
B:
	T = 0
	if f != 0 {
		goto C
	}
	k = 0
	l = T
m:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if k == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if l == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto a
	}
	ay = l
D:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
E:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto F
	}
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, L, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	N = Fn7015(m, A)
	a = m.M
	if N == 0 {
		goto a
	}
	e = N
	goto e
G:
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
g:
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[92])))
	A = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[93])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aK, A, aL)
	a = m.M
	if o == 0 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		e = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	e = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	n = t
	goto g
j:
	z = 0
	aF = m.G1
	aG = Fn7196(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, aF+24417, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG < z {
		goto G
	}
	if l2 != 0 {
		n = h
		goto g
	}
	if h != 0 {
		n = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24417
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+94797, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
x:
	aV = m.Env.PyObject_GetAttr(m, e, O)
	a = m.M
	d = aV
	goto y
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 0 {
		goto J
	}
	if 1073741823 < i {
		goto p
	}
	ac = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a8 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[96])))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		g = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[96])))
	g = ba
c:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = m.G21
	if bb == bc {
		goto K
	}
	ai = b + 68
	j = 0
	p = d
	aj = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	ak = 0
	al = Fn7000(m, p, ai, aj, ak)
	a = m.M
	if j == ak {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if al == 0 {
		goto a
	}
	q = al
	goto k
z:
	if 1073741823 < v {
		goto a
	}
	aa = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto a
	}
	ay = e
	goto D
A:
	aZ = m.Env.PyObject_GetAttr(m, n, R)
	a = m.M
	f = aZ
	goto B
C:
	a0 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[98])))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if V == 0 {
		goto M
	}
	a2 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	c = a2
N:
	if c == 0 {
		k = f
		l = T
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto s
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	a4 = m.G12
	if c == a4 {
		goto t
	}
	a5 = m.G11
	if c == a5 {
		goto t
	}
	a6 = m.G5
	if c != a6 {
		goto O
	}
t:
	a7 = m.G12
	ab = base.B2i32(c == a7)
	goto o
M:
	a3 = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	c = a3
	goto N
O:
	Y = 0
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if Y <= Z {
		ab = Z
		goto o
	}
	k = Y
	l = c
	goto m
J:
	if 1073741823 < i {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		g = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = c
	goto c
K:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
P:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ai = b + 64
	j = D
	p = C
	aj = 3
	goto L
}
func Fn7295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, bd, be, Z, I, bf, bg, bh, J, v, bi, bj, bk, bl, aa, ab int32
	var w, bm, bn, bo, bp, ac, x, y, bq, br, bs, bt, ad, p, A, bu int32
	var bv, ae, af, ag, B, K, bw, ah, C, ai, aj, ak, bx, L, i, k int32
	var by, al, bz, N, am, O, an, P, ao, Q, q, ap, R, aq, ar, bA int32
	var bB, bC, as, c, at, au, D, av, aw, bD, ax, S, bE, ay, bF, bG int32
	var l, az, aA, aB, aC, aD, aE, aF, aG, bH, bI, aH, aI, bJ, T, bK int32
	var aJ, aK, bL, bM, U, aL, aM, aN, E, aO, aP, bN, aQ, V, bO, aR int32
	var bP, bQ, n, z, F, aS, bR, j, aT, aU, bS, aV, W, bT, aW, bU int32
	var bV, o, bW, r, aX, aY, aZ, a0, a1, a2, a3, G, a4, a5, s, a6 int32
	var a7, a8, a9, ba, t, u, X, d, e, f, g, h, Y, bX, bb, H int32
	var bc int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bd {
	case 0:
		goto v
	case 1:
		goto w
	default:
		bc = 0
	}
x:
	return bc
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7019(m, l0)
	a = m.M
	bc = H
	goto x
a:
	Fn6965(m, g)
	a = m.M
	Fn6965(m, d)
	a = m.M
	Fn6965(m, e)
	a = m.M
	Fn6965(m, h)
	a = m.M
	Y = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bX == Y {
		H = Y
		goto c
	}
	bb = m.G1
	Fn7208(m)
	a = m.M
	Fn7008(m, bb+17451, f, bb+4278)
	a = m.M
	H = Y
	goto c
b:
	X = 0
	d = X
	e = t
	f = u
	g = X
	h = X
	goto a
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		H = a8
		goto c
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	H = ba
	goto c
y:
	m.Env.PyErr_Clear(m)
	a = m.M
	s = q
	goto d
z:
	aG = 0
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[107])))
	aH = m.Env.PySequence_Contains(m, l, bI)
	a = m.M
	if aH < aG {
		goto A
	}
	aI = base.B2i32(aH == 1)
	bJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[108])))
	bK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bK)+52))
	if aJ == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK == 0 {
		goto j
	}
	bL = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, T, aI)
	a = m.M
	U = bL
B:
	if U != 0 {
		goto C
	}
A:
	aL = m.G1
	Fn7008(m, aL+61029, 722, aL+4278)
	a = m.M
	d = l
	e = aG
	f = az
	g = c
	h = 0
	goto a
k:
	aF = 0
	d = aF
	e = aC
	f = aD
	g = aE
	h = aF
	goto a
l:
	aC = 0
	aD = aA
	aE = aB
	goto k
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	if D == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	bD = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[106])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ay == 0 {
		goto D
	}
	bF = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, S, ax)
	a = m.M
	l = bF
E:
	az = 725
	if l != 0 {
		goto z
	}
	aA = az
	aB = c
	goto l
n:
	aq = m.T0[R].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aq != 0 {
		as = aq
		c = q
		at = ap
		au = R
		goto m
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		s = q
		goto d
	}
	bA = m.G25
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = Fn7031(m, ar, bB)
	a = m.M
	if bC != 0 {
		goto y
	}
	aA = 724
	aB = q
	goto l
f:
	by = m.G30
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if L != by {
		goto F
	}
	if al <= k {
		s = i
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bz+k<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if am < 1073741824 {
		P = N
		ao = am
		goto o
	}
	Q = N
p:
	as = Q
	c = i
	at = k + 1
	au = 0
	goto m
w:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	if l2 != 0 {
		goto G
	}
	aC = ai
	aD = 726
	aE = C
	goto k
v:
	be = m.G5
	if l2 == be {
		goto H
	}
	Z = 693
	I = 0
	if l2 == I {
		t = I
		u = Z
		goto b
	}
	bf = m.G1
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.Env.PyErr_SetString(m, bh, bf+32934)
	a = m.M
	t = I
	u = Z
	goto b
H:
	J = 0
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[100])))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	aa = Fn6999(m, v+745920, J, bi, J, bj, bk, bl)
	a = m.M
	if aa == 0 {
		t = J
		u = 705
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = 0
	w = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[100])))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[103])))
	ac = Fn6999(m, w+745936, ab, bm, b, bn, bo, bp)
	a = m.M
	if ac == 0 {
		t = ab
		u = 708
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	x = 0
	y = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	br = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[92])))
	bt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[105])))
	ad = Fn6999(m, y+745952, x, bq, x, br, bs, bt)
	a = m.M
	if ad == 0 {
		t = x
		u = 716
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bu = m.G30
	if A == bu {
		goto I
	}
	bv = m.G31
	if A != bv {
		goto J
	}
I:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		L = A
		i = p
		k = ae
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	L = A
	i = p
	k = ae
	goto f
J:
	ag = 724
	B = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if B == 0 {
		t = x
		u = ag
		goto b
	}
	K = 0
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	if ah == K {
		d = K
		e = x
		f = ag
		g = B
		h = K
		goto a
	}
	q = B
	ap = -1
	R = ah
	goto n
G:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ak != 0 {
		q = C
		ap = aj
		R = ak
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	L = bx
	i = C
	k = aj
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
	Q = P
	goto p
F:
	if al <= k {
		s = i
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i+k<<2+16)))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		Q = O
		goto p
	}
	P = O
	ao = an
	goto o
D:
	bG = m.Env.PyObject_GetAttr(m, S, ax)
	a = m.M
	l = bG
	goto E
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	if E == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	bN = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[106])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aR == 0 {
		goto K
	}
	bP = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, V, aQ)
	a = m.M
	n = bP
L:
	z = 726
	F = 0
	if n != 0 {
		goto M
	}
	aS = 0
	d = aS
	e = aS
	f = z
	g = c
	h = F
	goto a
j:
	bM = Fn7296(m, T, aI)
	a = m.M
	U = bM
	goto B
K:
	bQ = m.Env.PyObject_GetAttr(m, V, aQ)
	a = m.M
	n = bQ
	goto L
M:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = Fn7297(m, n, bR)
	a = m.M
	if j == 0 {
		d = 0
		e = n
		f = z
		g = c
		h = F
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bS = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[109])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aW == 0 {
		goto N
	}
	bU = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, W, aV)
	a = m.M
	o = bU
O:
	if o != 0 {
		goto P
	}
	d = j
	e = 0
	f = z
	g = c
	h = F
	goto a
N:
	bV = m.Env.PyObject_GetAttr(m, W, aV)
	a = m.M
	o = bV
	goto O
P:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = Fn7298(m, bW, o)
	a = m.M
	if r == 0 {
		d = j
		e = o
		f = z
		g = c
		h = F
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	aZ = Fn7297(m, j, r)
	a = m.M
	if aZ == 0 {
		d = j
		e = 0
		f = z
		g = c
		h = r
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto t
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return aZ
}
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aM, b, aN, A, B, I, C, aO, aP, g, s, aQ, aR, aS, t int32
	var J, k, K, aT, D, aU, l, L, u, aV, aW, aX, N, O, P, aY int32
	var aZ, a0, Q, d, R, a1, E, a2, n, S, T, a3, a4, a5, U, e int32
	var a6, a7, a8, V, W, c, X, Y, Z, aa, a9, ab, ba, ac, bb, bc int32
	var f, bd, be, v, h, ad, ae, af, ag, bf, ah, F, bg, ai, o, i int32
	var p, aj, ak, al, w, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, G, aB, aC, aD, q, x, aE, aF, y, aG, aH, aI int32
	var j, z, aJ, aK, aL, r int32
	var bh int64
	_, _ = aS, aX
	H = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	aN = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == H {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 47706
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+94797, b)
	a = m.M
b:
	aL = m.G1
	Fn7008(m, aL+47687, 804, aL+4278)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = j
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		r = j
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		r = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = j
	goto c
a:
	aI = m.G1
	Fn7008(m, aI+47687, 815, aI+4278)
	a = m.M
	j = 0
	goto d
e:
	R = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	E = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[112])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a1, E, a2)
	a = m.M
	if n == 0 {
		goto A
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
	e = n
k:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[113])))
	a8 = m.Env.PyObject_GetOptionalAttr(m, d, a7, b+56)
	a = m.M
	if a8 != 0 {
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
C:
	c = e
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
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
	a9 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[114])))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ac == 0 {
		goto E
	}
	bb = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, k, ab)
	a = m.M
	f = bb
F:
	if f == 0 {
		y = c
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G21
	if bd != be {
		goto G
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ad + 1
H:
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ae + 1
I:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	bf = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[115])))
	if ah == 0 {
		goto J
	}
	o = v
	i = ah
	p = h
	aj = b + 56
	ak = 1
K:
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = al + 1
L:
	w = m.Env.PyObject_Vectorcall(m, o, aj, ak, i)
	a = m.M
	if p == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if w == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		j = aw
		goto d
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	j = ay
	goto d
M:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto N
	}
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, P, aZ)
	a = m.M
	if a0 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Q = Fn7015(m, D)
	a = m.M
	if Q == 0 {
		goto a
	}
	d = Q
	goto e
O:
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	K = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	D = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[111])))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aT, D, aU)
	a = m.M
	if l == 0 {
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		d = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	d = l
	goto e
i:
	if l2 != 1 {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	k = t
	goto g
j:
	C = 0
	aO = m.G1
	aP = Fn7196(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aO+47706, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP < C {
		goto O
	}
	if l2 != 0 {
		k = g
		goto g
	}
	if g != 0 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 47706
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+94797, b+32)
	a = m.M
	goto b
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
n:
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
h:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if x == 0 {
		goto a
	}
	y = x
	goto n
u:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aD = 0
	if G == aD {
		goto a
	}
	q = G
	x = aD
	goto h
w:
	G = 0
	goto u
A:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto R
	}
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, T, a4)
	a = m.M
	if a5 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	U = Fn7015(m, E)
	a = m.M
	if U == 0 {
		goto w
	}
	e = U
	goto k
B:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		G = e
		goto u
	}
	c = W
	goto D
E:
	bc = m.Env.PyObject_GetAttr(m, k, ab)
	a = m.M
	f = bc
	goto F
J:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	q = f
	x = v
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	bg = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[115])))
	if ai == F {
		q = f
		x = c
		goto h
	}
	o = c
	i = ai
	p = F
	aj = b + 60
	ak = -2147483648
	goto K
}
func Fn7312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, J, aH, o, K, w, L, x, N, y, aI, aJ, z, O, A int32
	var P, p, aK, aL, aM, B, aN, aO, Q, C, D, R, aP, S, T, E int32
	var e, f, aQ, aR, aS, aT, U, V, aU, F, aV, G, aW, i, W, X int32
	var aX, aY, aZ, Y, d, a0, Z, a1, aa, a2, a3, c, q, ab, a4, ac int32
	var a5, ad, a6, a7, g, a8, a9, H, I, ae, af, ag, ah, j, ai, h int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, k, r int32
	var ax, ay, s, az, aA, l, t, ba, bb, bc, u, aB, aC, v, aD, aE int32
	var aF, n int32
	var bd int64
	_, _ = aM, bc
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	K = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 48597
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24961
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+94797, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aF = m.G1
	Fn7008(m, aF+48524, 842, aF+4278)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 48597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+94797, b+32)
	a = m.M
	goto c
v:
	l = e + 2
	goto b
w:
	l = e + 3
	goto b
f:
	V = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[92])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[118])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
l:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[119])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto y
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	c = a2
z:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto A
	}
	if 1073741823 < q {
		goto m
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[120])))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto B
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, F, ac)
	a = m.M
	g = a6
C:
	if g == 0 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G21
	if a8 == a9 {
		goto E
	}
	j = c
	ai = b + 68
	h = 0
	aj = -2147483646
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ak = 0
	al = Fn7000(m, j, ai, aj, ak)
	a = m.M
	if h == ak {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if al == 0 {
		goto a
	}
	k = al
G:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = k
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		n = k
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = k
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto H
	}
	C = l2
	D = b + 56 + l2<<2
	R = Q
I:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		l = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto I
	}
	E = S
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		l = e
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto K
	}
	l = e + 1
	goto b
s:
	B = 0
	aN = m.G1
	aO = Fn7196(m, l3, K, b+64, B, b+56, l2, o, aN+48597, B)
	a = m.M
	if aO < B {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = 0
	aI = m.G1
	aJ = Fn7196(m, l3, K, b+64, y, b+56, l2, o, aI+48597, y)
	a = m.M
	if aJ < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto w
	}
	U = e + 4
	if U != 2 {
		e = U
		f = f + 16
		goto J
	}
	goto f
a:
	aw = m.G1
	Fn7008(m, aw+48524, 843, aw+4278)
	a = m.M
	k = 0
	goto G
x:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn7015(m, G)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto l
y:
	a3 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	c = a3
	goto z
q:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto a
D:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	av = c
	goto q
A:
	if 1073741823 < q {
		goto a
	}
	as = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as == 0 {
		av = d
		goto q
	}
	goto a
B:
	a7 = m.Env.PyObject_GetAttr(m, F, ac)
	a = m.M
	g = a7
	goto C
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	j = H
	ai = b + 64
	h = I
	aj = 3
	goto F
}
func Fn7326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, D, aC, n, E, u, F, v, G, w, aD, aE, x, H, y int32
	var I, o, aF, aG, aH, z, aI, aJ, J, A, B, K, aK, L, N, C int32
	var h, i, aL, aM, aN, aO, O, aP, P, d, c, aQ, Q, aR, aS, R int32
	var S, aT, T, U, V, W, aU, aV, f, X, Y, aW, Z, aX, aa, aY int32
	var aZ, ab, ac, ad, ae, a0, a1, g, af, ag, a2, ah, a3, ai, a4, a5 int32
	var aj, ak, al, am, an, ao, p, q, ap, aq, j, ar, e, as, at, au int32
	var av, k, r, a6, a7, a8, s, aw, ax, t, ay, az, aA, l int32
	var a9 int64
	_, _ = aH, a8
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a9 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+94797, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aA = m.G1
	Fn7008(m, aA+74299, 950, aA+4278)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, r+94797, b+32)
	a = m.M
	goto c
t:
	k = h + 2
	goto a
u:
	k = h + 3
	goto a
f:
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[109])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if Q == 0 {
		goto v
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, d)
	a = m.M
	R = aR
w:
	S = 0
	if S <= R {
		goto x
	}
	j = 951
b:
	ar = m.G1
	Fn7008(m, ar+74299, j, ar+4278)
	a = m.M
	e = S
g:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		l = e
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		l = e
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = e
	goto e
l:
	J = (2 - l2) & 3
	if J == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	K = J
z:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if aK == 0 {
		k = A
		goto a
	}
	L = A + 1
	N = K + -1
	if N != 0 {
		A = L
		B = B + 4
		K = N
		goto z
	}
	C = L
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = C
	i = b + 72 + C<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		k = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto B
	}
	k = h + 1
	goto a
q:
	z = 0
	aI = m.G1
	aJ = Fn7196(m, l3, E, b+56, z, b+72, l2, n, aI+74495, z)
	a = m.M
	if aJ < z {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	aD = m.G1
	aE = Fn7196(m, l3, E, b+56, w, b+72, l2, n, aD+74495, w)
	a = m.M
	if aE < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
B:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto u
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto A
	}
	goto f
v:
	aS = m.Env.PyObject_SetAttr(m, c, P, d)
	a = m.M
	R = aS
	goto w
x:
	aT = m.G5
	if d != aT {
		goto G
	}
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		e = T
		goto g
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	e = V
	goto g
G:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		j = 954
		goto b
	}
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[124])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if aa == 0 {
		goto I
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, f)
	a = m.M
	ab = aY
J:
	if 0 <= ab {
		goto K
	}
	p = f
	q = 954
L:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		j = q
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto b
I:
	aZ = m.Env.PyObject_SetAttr(m, c, Z, f)
	a = m.M
	ab = aZ
	goto J
K:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if g == 0 {
		j = 955
		goto b
	}
	a2 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[126])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if ai == 0 {
		goto N
	}
	a4 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, g)
	a = m.M
	aj = a4
O:
	if 0 <= aj {
		goto P
	}
	p = g
	q = 955
	goto L
N:
	a5 = m.Env.PyObject_SetAttr(m, c, ah, g)
	a = m.M
	aj = a5
	goto O
P:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		e = am
		goto g
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	e = ao
	goto g
}
func Fn7350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, ay, b, az, A, B, J, C, aA, aB, j, v, aC, aD, aE, w int32
	var K, f, o, aF, aG, g, L, aH, D, aI, r, N, x, aJ, aK, aL int32
	var O, P, Q, aM, aN, aO, R, h, aP, aQ, E, F, S, T, U, V int32
	var s, W, p, X, Y, c, Z, aa, ab, ac, aR, aS, aT, aU, ad, ae int32
	var k, af, ag, aV, aW, d, ah, ai, aX, aY, aZ, a0, aj, ak, l, al int32
	var a1, a2, am, an, G, a3, i, q, t, y, ao, ap, aq, ar, as, H int32
	var e, at, au, n, z, av, aw, ax, u int32
	var a4 int64
	_, _ = aE, aL
	I = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	az = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == I {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 57066
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 95378
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, x+94797, b)
	a = m.M
b:
	ax = m.G1
	Fn7008(m, ax+57047, 1176, ax+4278)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		u = n
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < av {
		u = n
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aw
	if aw != 0 {
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = n
	goto d
a:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		n = e
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = e
	goto e
l:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	e = H
	goto a
x:
	as = m.G1
	Fn7008(m, as+57047, 1195, as+4278)
	a = m.M
	n = o
	goto e
c:
	ar = m.G1
	Fn7008(m, ar+57047, 1197, ar+4278)
	a = m.M
	e = 0
	goto a
g:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = m.G21
	if aP == aQ {
		goto y
	}
	s = h
	W = b + 60
	p = 0
	X = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	Y = 0
	c = Fn7000(m, s, W, X, Y)
	a = m.M
	if p == Y {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if c == 0 {
		goto c
	}
	aR = m.G12
	if c == aR {
		goto n
	}
	aS = m.G11
	if c == aS {
		goto n
	}
	aT = m.G5
	if c != aT {
		goto A
	}
n:
	aU = m.G12
	ae = base.B2i32(c == aU)
B:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae != 0 {
		goto C
	}
	if 1073741823 < k {
		goto o
	}
	af = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, aW, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto c
	}
	aX = m.G12
	if d == aX {
		goto q
	}
	aY = m.G11
	if d == aY {
		goto q
	}
	aZ = m.G5
	if d != aZ {
		goto E
	}
q:
	a0 = m.G12
	ak = base.B2i32(d == a0)
F:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak != 0 {
		goto G
	}
	if 1073741823 < l {
		goto r
	}
	al = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = m.G20
	if a1 != a2 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		t = f
		goto f
	}
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	i = f
	q = an
I:
	if 1073741823 < q {
		t = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	if q == 1073741823 {
		t = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		t = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = i
f:
	e = t
	goto a
J:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto K
	}
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, Q, aN)
	a = m.M
	if aO == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	R = Fn7015(m, D)
	a = m.M
	if R == 0 {
		goto c
	}
	h = R
	goto g
L:
	if j == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	o = 0
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[128])))
	g = Fn6993(m, aG, o, o, o, o)
	a = m.M
	if g == o {
		goto x
	}
	L = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[92])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[129])))
	aI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aH, D, aI)
	a = m.M
	if r == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		h = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
	h = r
	goto g
j:
	if l2 != 1 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	f = w
	goto i
k:
	C = 0
	aA = m.G1
	aB = Fn7196(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aA+57066, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < C {
		goto L
	}
	if l2 != 0 {
		f = j
		goto i
	}
	if j != 0 {
		f = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 57066
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 95378
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, v+94797, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto k
y:
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
P:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	s = E
	W = b + 56
	p = F
	X = 2
	goto z
t:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	aq = m.G1
	Fn7008(m, aq+57047, 1197, aq+4278)
	a = m.M
	e = 0
	goto a
A:
	ad = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ad < 0 {
		y = c
		goto t
	}
	ae = ad
	goto B
E:
	aj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aj < 0 {
		y = d
		goto t
	}
	ak = aj
	goto F
C:
	if 1073741823 < k {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		e = c
		goto a
	}
	H = c
	goto l
H:
	G = m.Env.PyObject_Str(m, f)
	a = m.M
	if G == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	i = G
	q = a3
	goto I
G:
	if 1073741823 < l {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
	if l == 1073741823 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l == 0 {
		H = d
		goto l
	}
	e = d
	goto a
}
func Fn7430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, p, I, y, J, z, K, aC, L, aD, A, N, B int32
	var O, q, aE, aF, aG, aH, P, aI, Q, C, D, R, aJ, S, T, E int32
	var g, h, aK, aL, aM, aN, U, d, aO, aP, aQ, aR, V, W, X, Y int32
	var r, F, aS, aT, aU, Z, aa, aV, aW, c, ab, ac, ad, ae, aX, aY int32
	var af, i, ag, G, ah, ai, aj, aZ, ak, a0, a1, j, a2, s, al, a3 int32
	var am, a4, a5, e, f, an, ao, k, l, ap, aq, t, ar, as, u, at int32
	var au, n, v, a6, a7, a8, w, av, aw, x, ax, ay, az, o int32
	var a9 int64
	_, _ = aG, a8
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+94797, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	az = m.G1
	Fn7375(m, az+79841, 90, az+1612)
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
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 24961
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+94797, b+32)
	a = m.M
	goto c
s:
	n = g + 2
	goto b
t:
	n = g + 3
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto u
	}
	aO = m.G1
	aP = m.G6
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+45664)
	a = m.M
	e = 0
	f = 100
a:
	an = m.G1
	Fn7375(m, an+79841, f, an+1612)
	a = m.M
	k = e
	l = 0
v:
	if k == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		o = l
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		o = l
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = l
	goto e
m:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 56 + l2<<2
	R = Q
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		n = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto x
	}
	E = S
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 56 + E<<2
y:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if aK == 0 {
		n = g
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aL != 0 {
		goto z
	}
	n = g + 1
	goto b
p:
	aH = m.G1
	P = 0
	aI = Fn7421(m, l3, I, b+64, b+56, l2, p, aH+79931, P)
	a = m.M
	if aI < P {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aC = m.G1
	L = 0
	aD = Fn7421(m, l3, I, b+64, b+56, l2, p, aC+79931, L)
	a = m.M
	if aD < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto l
z:
	aM = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aM == 0 {
		goto s
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aN == 0 {
		goto t
	}
	U = g + 4
	if U != 2 {
		g = U
		h = h + 16
		goto y
	}
	goto f
E:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
F:
	k = i
	l = i
	goto v
u:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
G:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[133])))
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	if F != aS {
		goto H
	}
	Z = 24
I:
	aa = *(*int32)(unsafe.Add(a, uint32(r+Z)))
	if aa == 0 {
		goto n
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, X, -2147483646, 0)
	a = m.M
	c = aV
J:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ad = 100
	if c != 0 {
		goto K
	}
	e = 0
	f = ad
	goto a
n:
	aW = m.Env.PyObject_VectorcallDict(m, r, X, int32(-2147483646), int32(0))
	a = m.M
	c = aW
	goto J
H:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+85)))
	if aT&8 == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)+28))
	Z = aU
	goto I
K:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	af = 0
	i = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto j
	}
	G = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ai = G
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
M:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		e = af
		f = ad
		goto a
	}
	aZ = m.G5
	if i != aZ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	a0 = m.G46
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	j = Fn7372(m, a1, b+68, -2147483647)
	a = m.M
	a2 = m.G5
	s = 102
	if j == ak {
		e = a2
		f = s
		goto a
	}
	Fn7431(m, j)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	a3 = m.G5
	if 1073741823 < al {
		e = a3
		f = s
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	a4 = m.G5
	if am != 0 {
		e = a4
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a5 = m.G5
	e = a5
	f = s
	goto a
}
func Fn8386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, O, aN, t, P, C, Q, D, R, aO, aP, E, S, F, T int32
	var u, aQ, aR, aS, aT, aU, U, G, H, V, aV, W, X, I, l, n int32
	var aW, aX, aY, aZ, Y, a0, Z, d, c, a1, aa, a2, a3, g, ab, J int32
	var ac, ad, ae, K, af, a4, ag, a5, ah, a6, a7, h, ai, aj, ak, al int32
	var L, am, a8, an, a9, ao, ba, bb, i, ap, aq, ar, as, N, at, bc int32
	var au, bd, av, be, bf, j, aw, ax, ay, az, bg, bh, v, aA, w, o int32
	var x, p, q, aB, aC, e, f, aD, aE, k, y, aF, aG, r, z, bi int32
	var bj, bk, A, aH, aI, B, aJ, aK, aL, s int32
	var bl int64
	_, _ = aS, bk
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bl = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 17652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+94797, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	aL = m.G1
	Fn8063(m, aL+17629, 743, aL+1558)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 17652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 24961
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+94797, b+32)
	a = m.M
	goto d
v:
	r = l + 2
	goto a
w:
	r = l + 3
	goto a
g:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[138])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto x
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	g = a2
y:
	ab = 745
	J = 0
	if g == J {
		x = ab
		goto h
	}
	ac = m.Env.PySequence_Contains(m, d, g)
	a = m.M
	if ac < 0 {
		p = g
		q = ab
		goto b
	}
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
	if ac != 1 {
		goto z
	}
	K = m.G12
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af < 1073741824 {
		w = af
		o = K
		goto i
	}
	e = c
	f = K
c:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		k = f
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		k = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = f
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		s = k
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		s = k
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		s = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = k
	goto f
o:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto A
	}
	G = l2
	H = b + 72 + l2<<2
	V = U
B:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if aV == 0 {
		r = G
		goto a
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto B
	}
	I = W
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = I
	n = b + 72 + I<<2
C:
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if aW == 0 {
		r = l
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aX != 0 {
		goto D
	}
	r = l + 1
	goto a
s:
	aT = m.G1
	aU = Fn8248(m, l3, P, b+56, b+72, l2, t, aT+17652)
	a = m.M
	if aU < 0 {
		goto d
	}
	goto o
l:
	if l2 != 2 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aO = m.G1
	aP = Fn8248(m, l3, P, b+56, b+72, l2, t, aO+17652)
	a = m.M
	if aP < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
D:
	aY = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aY == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aZ == 0 {
		goto w
	}
	Y = l + 4
	if Y != 2 {
		l = Y
		n = n + 16
		goto C
	}
	goto g
x:
	a3 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	g = a3
	goto y
b:
	Fn8022(m, p)
	a = m.M
	aB = m.G1
	Fn8063(m, aB+17629, q, aB+1558)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		k = J
		goto k
	}
	e = aC
	f = J
	goto c
h:
	p = 0
	q = x
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	e = c
	f = o
	goto c
z:
	a4 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[139])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ah == 0 {
		goto I
	}
	a6 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	h = a6
J:
	ai = 746
	if h == 0 {
		x = ai
		goto h
	}
	aj = m.Env.PySequence_Contains(m, d, h)
	a = m.M
	if aj < 0 {
		p = h
		q = ai
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if aj != 1 {
		goto K
	}
	L = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am < 1073741824 {
		w = am
		o = L
		goto i
	}
	e = c
	f = L
	goto c
I:
	a7 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	h = a7
	goto J
K:
	a8 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[138])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ao == 0 {
		goto L
	}
	ba = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	i = ba
M:
	ap = 747
	if i == 0 {
		x = ap
		goto h
	}
	aq = m.Env.PySequence_Contains(m, c, i)
	a = m.M
	if aq < 0 {
		p = i
		q = ap
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if aq != 1 {
		goto N
	}
	N = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if at < 1073741824 {
		w = at
		o = N
		goto i
	}
	e = c
	f = N
	goto c
L:
	bb = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	i = bb
	goto M
N:
	bc = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[139])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if av == 0 {
		goto O
	}
	be = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	j = be
P:
	aw = 748
	if j == 0 {
		x = aw
		goto h
	}
	ax = m.Env.PySequence_Contains(m, c, j)
	a = m.M
	if ax < 0 {
		p = j
		q = aw
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bg = m.G11
	bh = m.G12
	if ax == 1 {
		goto Q
	}
	v = bg
R:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= aA {
		e = c
		f = v
		goto c
	}
	w = aA
	o = v
	goto i
O:
	bf = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	j = bf
	goto P
Q:
	v = bh
	goto R
}
func Fn8388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, au, b, av, t, u, x, aw, ax, j, o, ay, az, aA, p, y int32
	var e, z, aB, A, aC, B, aD, q, aE, aF, aG, C, D, aH, f, E int32
	var aI, aJ, F, G, H, aK, r, v, I, c, aL, J, aM, K, aN, aO int32
	var d, aP, L, aQ, N, aR, O, P, Q, aS, R, S, aT, aU, T, aV int32
	var U, V, aW, W, X, aX, Y, aY, Z, aZ, aa, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, g, k, ab, ac, ad, ae, bb, bc, af, ag int32
	var ah, ai, aj, h, i, ak, al, am, an, ao, ap, aq, l, s, ar, as int32
	var at, n int32
	var bd int64
	_, _, _ = aA, aG, a8
	w = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	av = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	if l3 == w {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 47400
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 95378
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+94797, b+16)
	a = m.M
b:
	at = m.G1
	Fn8063(m, at+47311, 755, at+1558)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
m:
	if f != 0 {
		goto x
	}
	E = 0
	h = E
	i = E
d:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if i == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if h == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	aq = m.G1
	Fn8063(m, aq+47311, 757, aq+1558)
	a = m.M
	l = 0
y:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		n = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		n = l
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = l
	goto c
z:
	aH = m.Env.PyObject_GetAttr(m, e, A)
	a = m.M
	f = aH
	goto m
A:
	if j == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
B:
	aB = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[141])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if B == 0 {
		goto z
	}
	aD = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, A)
	a = m.M
	f = aD
	goto m
k:
	if l2 != 1 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	e = p
	goto h
l:
	aw = m.G1
	ax = Fn8248(m, l3, l1+l2<<2, b+72, b+68, l2, t, aw+47400)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto h
	}
	if j != 0 {
		e = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 47400
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 95378
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+94797, b+48)
	a = m.M
	goto b
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto l
x:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G34
	if aI != aJ {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= 1073741823 {
		goto F
	}
	c = f
i:
	aL = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[142])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if K == 0 {
		goto G
	}
	aN = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	d = aN
H:
	if d != 0 {
		goto I
	}
	h = c
	i = 0
	goto d
o:
	if 1073741823 < v {
		c = r
		goto i
	}
	I = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		c = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = r
	goto i
E:
	H = m.Env.PyNumber_Long(m, f)
	a = m.M
	if H != 0 {
		goto J
	}
	h = 0
	i = f
	goto d
F:
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	r = f
	v = G
	goto o
J:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H
	v = aK
	goto o
G:
	aO = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	d = aO
	goto H
I:
	aP = m.G5
	if c == aP {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = m.G34
	if L != aQ {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aR * (1 - N&3)
	if O != 0 {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		k = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	k = d
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	af = m.Env.PyObject_VectorcallMethod(m, bc, b+72, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if af != 0 {
		l = af
		goto y
	}
	goto e
a:
	if g == 0 {
		h = c
		i = d
		goto d
	}
	k = g
	goto p
K:
	a9 = m.G5
	ba = m.Env.PyNumber_Xor(m, a9, d)
	a = m.M
	g = ba
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if W == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+56))
	if X == 0 {
		goto f
	}
	aX = m.G38
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if aX != Y {
		g = Y
		goto a
	}
	aY = m.G38
	Z = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Z {
		goto f
	}
	aZ = m.G38
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa
	if aa != 0 {
		goto f
	}
	a0 = m.G38
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 94
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+95158, b)
	a = m.M
	h = c
	i = d
	goto d
u:
	aV = m.G34
	U = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	if U == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if V == 0 {
		goto j
	}
	aW = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = aW
	goto a
L:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aU&1 == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	g = c
	goto a
M:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = aS * (1 - Q&3)
	if R != 0 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
	g = c
	goto a
N:
	aT = m.Env.PyLong_FromSsize_t(m, R^O)
	a = m.M
	g = aT
	goto a
}
func Fn8399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, aM, b, N, B, C, O, D, P, E, Q, aN, aO, R, aP, o int32
	var S, F, T, aQ, U, aR, V, G, aS, p, aT, aU, aV, q, W, X int32
	var r, Y, Z, s, aa, H, I, J, ab, aW, t, ac, K, aX, ad, aY int32
	var ae, f, g, af, u, L, ag, aZ, ah, ai, c, a0, h, a1, aj, ak int32
	var al, a2, a3, a4, v, am, an, w, ao, ap, aq, a5, ar, as, at, au int32
	var d, av, aw, ax, a6, j, a7, a8, a9, ba, bb, x, ay, az, k, aA int32
	var aB, aC, aD, aE, aF, e, y, aG, aH, z, aI, aJ, A, aK, aL, l int32
	var bc, bd, i int64
	_, _, _, _ = aV, a0, a1, a4
	n = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == n {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 15754
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	aj = h + 7248
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto x
	}
	ak = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto z
	}
	al = h + 24961
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+94797, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aq = m.G1
	Fn8063(m, aq+15731, 921, aq+1558)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		l = e
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		l = e
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = e
	goto c
o:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	e = aF
	goto a
j:
	aA = m.G1
	Fn8063(m, aA+15731, 921, aA+1558)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		e = 0
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	aD = 0
	if aC != 0 {
		e = aD
		goto a
	}
	aE = k
	aF = aD
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
D:
	a6 = m.G2
	j = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	x = Fn8267(m, a7, a6+4451, a8, d, a9, ba, bb)
	a = m.M
	if x == 0 {
		k = d
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		e = x
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az == 0 {
		aE = d
		aF = x
		goto o
	}
	e = x
	goto a
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ar = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ar != 0 {
		d = ar
		goto p
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		k = as
		goto j
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	k = au
	goto j
d:
	af = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[147])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[148])))
	if ag < 1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aZ != 52 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[148]))) = ai
	c = *(*int32)(unsafe.Add(a, uint32(ah+897540+ai<<2)+4036))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	a0 = m.Env.PyObject_Init(m, c, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		I = n
		goto r
	case 1:
		Z = n
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn8248(m, l3, l1+l2<<2, b+64, b+80, l2, B, aN+15754)
	a = m.M
	if aO < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R != 0 {
		F = R
		goto F
	}
	aP = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[146])))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	F = o
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		G = T
		goto H
	}
	aQ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < U {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = U + 1
I:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	G = V
H:
	if l2 != 0 {
		f = F
		g = G
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS != 0 {
		f = F
		g = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 15754
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+94797, b+32)
	a = m.M
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto m
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto n
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if H != 0 {
		K = H
		goto N
	}
	aW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[146])))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	K = t
N:
	if I != 0 {
		f = K
		g = I
		goto d
	}
	aX = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ad {
		goto P
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ad + 1
P:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = K
	g = ae
	goto d
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	H = s
	I = Z
	goto r
E:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	Z = r
	goto s
v:
	aj = h + 7675
	goto w
x:
	ak = 1
	goto y
z:
	al = h + 95378
	goto A
}
func Fn8698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aU, b, G, i, H, I, X, J, Y, K, Z, L, aa, N, ab int32
	var aV, aW, ac, aX, ad, aY, ae, j, af, k, ag, l, ah, n, ai, o int32
	var aZ, O, a0, P, p, aj, ak, q, al, am, an, r, ao, Q, R, S int32
	var T, ap, U, aq, a1, ar, a2, as, V, s, at, W, t, au, d, a3 int32
	var av, aw, a4, a5, a6, e, f, g, a7, a8, u, v, ax, ay, w, az int32
	var aA, x, aB, aC, y, aD, aE, z, aF, aG, aH, A, a9, ba, bb, B int32
	var aI, aJ, C, aK, aL, D, aM, aN, E, aO, aP, F, aQ, aR, aS, h int32
	var aT, bc, bd, be int64
	_, _, _ = a3, a6, bb
	c = 0
	aU = m.G0
	b = aU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	G = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == c {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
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
		goto r
	case 5:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 49853
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 24961
	a3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	av = d + 7248
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 2 {
		goto A
	}
	aw = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, d+94797, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aS = m.G1
	Fn8610(m, aS+49840, 70, aS+2627)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 49853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24961
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, A+94797, b+32)
	a = m.M
	goto d
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	u = Fn8699(m, a7, a8, g, e, f)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		h = u
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		h = u
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = u
	goto c
m:
	P = 0
	switch l2 + -2 {
	case 0:
		Q = P
		R = c
		S = P
		goto t
	case 1:
		am = P
		an = c
		goto u
	case 2:
		ak = c
		goto v
	case 3:
		goto C
	default:
		goto x
	}
n:
	aV = m.G1
	aW = Fn8688(m, l3, l1+l2<<2, b+64, b+96, l2, H, aV+49853)
	a = m.M
	if aW < 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		j = ac
		goto D
	}
	aX = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ad {
		goto E
	}
	aY = m.G12
	*(*int32)(unsafe.Add(a, uint32(aY))) = ad + 1
E:
	ae = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	j = ae
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		l = af
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	l = k
F:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah != 0 {
		o = ah
		goto H
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	o = n
H:
	if 1 < uint32(l2) {
		e = l
		f = o
		g = j
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aZ == 0 {
		aH = l2
		goto s
	}
	O = l2 + 1
	if O == 2 {
		e = l
		f = o
		g = j
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if a0 == 0 {
		aH = O
		goto s
	}
	e = l
	f = o
	g = j
	goto a
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto n
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto q
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto Q
	}
	a1 = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ar {
		goto R
	}
	a2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a2))) = ar + 1
R:
	as = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	V = as
Q:
	if Q != 0 {
		W = Q
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	W = s
S:
	if R != 0 {
		e = W
		f = R
		g = V
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	e = W
	f = t
	g = V
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	Q = am
	R = an
	S = r
	goto t
v:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	am = q
	an = ak
	goto u
C:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	ak = p
	goto v
y:
	av = d + 7675
	goto z
A:
	aw = 2
	goto B
}
func Fn8811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, D, ar, n, E, v, F, w, G, as, at, x, H, y, I int32
	var o, au, av, aw, ax, ay, J, z, A, K, az, L, N, B, f, g int32
	var aA, aB, aC, aD, O, h, i, C, P, Q, aE, aF, aG, p, c, R int32
	var aH, aI, aJ, S, T, aK, aL, q, U, V, W, X, j, d, Y, aM int32
	var aN, aO, Z, aa, aP, aQ, r, ab, ac, ad, ae, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, af, ag, e, ah, ai, aj, ak, k, s int32
	var a3, a4, a5, t, al, am, u, an, ao, ap, l int32
	var a6 int64
	_, _, _, _, _ = aw, aG, aJ, aO, a5
	aq = m.G0
	b = aq - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	D = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	a6 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 60712
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 24961
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+94797, b+48)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	ap = m.G1
	Fn8733(m, ap+60683, 66, ap+2579)
	a = m.M
	l = 0
d:
	m.G0 = b + 160
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 60712
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 24961
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+94797, b+80)
	a = m.M
	goto b
s:
	k = f + 2
	goto a
t:
	k = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	P = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if P != 0 {
		goto u
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 60672
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, Q+55760, b+16)
	a = m.M
v:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Fn8812(m, j, b+144, b+140, b+136)
	a = m.M
	Fn8734(m, j, b+156, b+152, b+148)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if d != 0 {
		goto w
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 40599
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, Y+55760, b)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8735(m, j, aX, aY, aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn8723(m, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn8723(m, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn8723(m, a2)
	a = m.M
k:
	af = 70
y:
	ag = m.G1
	Fn8733(m, ag+60683, af, ag+2579)
	a = m.M
	e = 0
g:
	if i == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		l = e
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		l = e
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = e
	goto d
l:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto z
	}
	z = l2
	A = b + 128 + l2<<2
	K = J
A:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if az == 0 {
		k = z
		goto a
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto A
	}
	B = L
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 128 + B<<2
B:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA == 0 {
		k = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aB != 0 {
		goto C
	}
	k = f + 1
	goto a
p:
	ax = m.G1
	ay = Fn8790(m, l3, E, b+112, b+128, l2, n, ax+60712)
	a = m.M
	if ay < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	as = m.G1
	at = Fn8790(m, l3, E, b+112, b+128, l2, n, as+60712)
	a = m.M
	if at < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	goto j
C:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aC == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aD == 0 {
		goto t
	}
	O = f + 4
	if O != 2 {
		f = O
		g = g + 16
		goto B
	}
	goto e
u:
	p = Fn8796(m, P, i, h)
	a = m.M
	if p == 0 {
		goto v
	}
	c = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if c == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 40599
		aH = m.G16
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, R+55760, b+32)
		a = m.M
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
H:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aL, b+112, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if q == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		e = p
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		e = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = p
	goto g
w:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
I:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	r = m.Env.PyObject_VectorcallMethod(m, aQ, b+112, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if r == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn8735(m, j, aR, aS, aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn8788(m, j, aU, aV, aW)
	a = m.M
	af = 68
	goto y
}
func Fn8955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a3, p, b, a4, a5, C, W, a6, a7, a8, a9, X, ba, bb, k, t int32
	var bc, bd, Y, Z, D, aa, u, be, ab, ac, ad, v, ae, af, ag, E int32
	var ah, bf, ai, F, aj, ak, bg, bh, bi, bj, h, G, g, bk, al, bl int32
	var H, am, I, an, ao, J, K, ap, l, L, aq, ar, bm, bn, bo, N int32
	var as, c, O, w, at, au, av, bp, P, bq, q, aw, ax, br, bs, bt int32
	var ay, i, bu, az, aA, aB, bv, aC, bw, aD, bx, aE, by, bz, bA, r int32
	var aF, aG, bB, bC, bD, aH, bE, aI, n, aJ, aK, aL, aM, aN, Q, aO int32
	var bF, R, bG, bH, x, bI, bJ, s, o, aP, aQ, aR, y, aS, aT, aU int32
	var bK, aV, z, aW, aX, S, aY, bL, aZ, A, a0, a1, T, U, d, e int32
	var f, V, bM, a2, j, B int32
	var bN float64
	a3 = m.G0
	p = a3 - 16
	m.G0 = p
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a4 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
		B = 0
	}
d:
	m.G0 = p + 16
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8864(m, l0)
	a = m.M
	B = j
	goto d
a:
	Fn8822(m, f)
	a = m.M
	Fn8822(m, d)
	a = m.M
	V = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bM == V {
		j = V
		goto b
	}
	a2 = m.G1
	Fn8957(m)
	a = m.M
	Fn8838(m, a2+19271, e, a2+3178)
	a = m.M
	j = V
	goto b
e:
	d = T
	e = U
	f = 0
	goto a
l:
	d = 0
	e = 125
	f = c
	goto a
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aY {
		aZ = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aY + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = bL
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	B = aZ
	goto d
m:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		aV = y
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aV = bK
A:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = aV
	goto d
n:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = m.G5
	if aO != bF {
		aR = N
		y = aO
		aS = c
		aT = O
		goto m
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bH
	x = 130
	bI = m.G24
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	s = Fn8842(m, bJ, p+12, -2147483647)
	a = m.M
	if s == R {
		d = R
		e = x
		f = c
		goto a
	}
	o = 0
	Fn8883(m, s, o, o, o)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aP {
		d = o
		e = x
		f = c
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aQ
	if aQ != 0 {
		d = o
		e = x
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = o
	e = x
	f = c
	goto a
h:
	if Q == 0 {
		goto y
	}
	goto n
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aL = m.G5
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		j = aL
		goto b
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	j = aN
	goto b
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	n = l
	goto c
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	if w == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	av = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[160])))
	P = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[161])))
	bq = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bp, P, bq)
	a = m.M
	if q == 0 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		i = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aw + 1
	i = q
q:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = Fn8956(m, bu, i)
	a = m.M
	if 0 <= az {
		goto D
	}
	d = i
	e = 125
	f = c
	goto a
r:
	aq = m.T0[L].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if aq != 0 {
		N = ap
		as = aq
		c = l
		O = L
		goto p
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		n = l
		goto c
	}
	bm = m.G25
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = Fn8859(m, ar, bn)
	a = m.M
	if bo != 0 {
		goto B
	}
	d = 0
	e = 123
	f = l
	goto a
j:
	bk = m.G30
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if G != bk {
		goto E
	}
	if al <= h {
		n = g
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bl+h<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	if am < 1073741824 {
		ao = am
		J = H
		goto s
	}
	K = H
t:
	N = h + 1
	as = K
	c = g
	O = 0
	goto p
k:
	if ag != 0 {
		ap = af
		l = v
		L = ag
		goto r
	}
	bj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = af
	G = bj
	g = v
	goto j
F:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = bh
	y = bg
	aS = ac
	aT = bi
	goto m
x:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	if l2 != 0 {
		goto G
	}
	d = ae
	e = 133
	f = v
	goto a
w:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	if l2 != 0 {
		goto F
	}
	d = ad
	e = 132
	f = ac
	goto a
v:
	a5 = m.G5
	if l2 == a5 {
		goto H
	}
	C = 0
	W = 121
	if l2 == C {
		T = C
		U = W
		goto e
	}
	a6 = m.G1
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.Env.PyErr_SetString(m, a8, a6+32934)
	a = m.M
	T = C
	U = W
	goto e
H:
	a9 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < X {
		goto I
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = X + 1
I:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = m.G30
	if t == bc {
		goto J
	}
	bd = m.G31
	if t != bd {
		goto K
	}
J:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		h = Y
		G = t
		g = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	h = Y
	G = t
	g = k
	goto j
K:
	D = 0
	aa = 123
	u = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if u == D {
		T = D
		U = aa
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(be)+112))
	if ab == 0 {
		d = D
		e = aa
		f = u
		goto a
	}
	ap = -1
	l = u
	L = ab
	goto r
G:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		ai = E
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = bf
L:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(J))) = ao + 1
	K = J
	goto t
E:
	if al <= h {
		n = g
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g+h<<2+16)))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		K = I
		goto t
	}
	ao = an
	J = I
	goto s
C:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto M
	}
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ax, bs)
	a = m.M
	if bt == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ay = Fn8858(m, P)
	a = m.M
	if ay == 0 {
		goto l
	}
	i = ay
	goto q
D:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if az == 0 {
		goto N
	}
	bv = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aC {
		goto O
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aC + 1
O:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = m.G5
	if 1073741823 < aD {
		j = bx
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	by = m.G5
	if aE != 0 {
		j = by
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bz = m.G5
	j = bz
	goto b
N:
	bA = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[163])))
	if r == aF {
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bB = m.G34
	if aG == bB {
		bC = *(*int32)(unsafe.Add(a, uint32(r)+8))
		Q = bC & 1
		goto h
	}
	bD = m.G33
	if aG == bD {
		bN = *(*float64)(unsafe.Add(a, uint32(r)+8))
		Q = base.F64_eq(bN, float64(0))
		goto h
	}
	aH = 0
	bE = m.Env.PyObject_RichCompare(m, r, aF, int32(2))
	a = m.M
	aI = Fn8951(m, bE)
	a = m.M
	if aH <= aI {
		Q = aI
		goto h
	}
	d = aH
	e = 128
	f = c
	goto a
}
func Fn8985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, H, aJ, I, w, x, J, y, K, aK, aL, L, o, N, z int32
	var aM, p, aN, aO, aP, q, O, P, r, Q, A, B, R, s, S, c int32
	var aQ, T, U, aR, C, aS, h, V, e, aT, W, X, Y, aU, aV, aW int32
	var t, Z, aa, ab, ac, aX, aY, aZ, ad, d, a0, a1, D, E, ae, af int32
	var ag, ah, f, i, ai, aj, j, ak, al, am, an, a2, a3, F, G, ao int32
	var ap, aq, ar, g, as, k, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, l, u, aE, aF, v, aG, aH, n int32
	var a4 int64
	_, _, _ = aP, aT, aW
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	a4 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 50888
	aT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	W = e + 7248
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto z
	}
	X = 2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto B
	}
	Y = e + 24961
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, e+94797, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ab = m.G1
	Fn8838(m, ab+50881, 326, ab+3178)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = l
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		n = l
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		n = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto b
c:
	aD = m.G1
	Fn8838(m, aD+50881, 328, aD+3178)
	a = m.M
	l = 0
	goto o
h:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G21
	if a0 == a1 {
		goto D
	}
	f = 0
	i = d
	ai = b + 60
	aj = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	j = Fn8842(m, i, ai, aj)
	a = m.M
	if f == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G21
	if a2 == a3 {
		goto F
	}
	g = 0
	as = b + 60
	k = c
	at = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	au = Fn8842(m, k, as, at)
	a = m.M
	if g == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if au == 0 {
		goto c
	}
	l = au
	goto o
H:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto I
	}
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, ac, aY)
	a = m.M
	if aZ == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ad = Fn8858(m, C)
	a = m.M
	if ad == 0 {
		goto h
	}
	d = ad
	goto i
d:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
J:
	U = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160])))
	C = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[166])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if h == 0 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	d = h
	goto i
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto s
	case 1:
		goto K
	default:
		goto w
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
m:
	aK = m.G1
	aL = Fn8934(m, l3, l1+l2<<2, b+56, b+72, l2, w, aK+50888)
	a = m.M
	if aL < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		z = L
		goto L
	}
	o = *(*int32)(unsafe.Add(a, uint32(I)+8))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
L:
	if l2 != 0 {
		c = z
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		c = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 50888
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+94797, b+32)
	a = m.M
	goto e
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto m
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		c = A
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(I)+8))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto d
K:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	A = r
	goto s
x:
	W = e + 7675
	goto y
z:
	X = 1
	goto A
B:
	Y = e + 95378
	goto C
D:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
S:
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = af + 1
T:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	f = E
	i = D
	ai = b + 56
	aj = 2
	goto E
F:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + 1
V:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	g = G
	as = b + 56
	k = F
	at = 2
	goto G
}
func Fn9541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, F, aH, w, x, G, y, H, aI, aJ, I, aK, J, aL, K int32
	var z, aM, o, aN, aO, aP, p, L, N, q, O, A, B, P, aQ, Q int32
	var aR, R, h, S, aS, aT, C, aU, i, T, g, aV, U, V, W, aW int32
	var aX, aY, r, X, Y, Z, aa, aZ, a0, a1, ab, c, a2, a3, s, e int32
	var ac, ad, ae, af, a4, ag, D, a5, ah, j, f, k, ai, aj, ak, d int32
	var al, am, an, ao, ap, aq, ar, a6, a7, as, at, E, au, av, aw, ax int32
	var ay, t, az, aA, aB, l, u, aC, aD, v, aE, aF, n int32
	var a8 int64
	_, _, _ = aP, aV, aY
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a8 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59732
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	U = g + 7248
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	if l2 < 1 {
		goto y
	}
	V = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	if l2 < 1 {
		goto A
	}
	W = g + 24961
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, g+94797, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Z = m.G1
	Fn9497(m, Z+59710, 35, Z+4169)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = l
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		n = l
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto c
a:
	aB = m.G1
	Fn9497(m, aB+59710, 47, aB+4169)
	a = m.M
	l = 0
	goto n
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G21
	if a2 != a3 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
D:
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
E:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	a4 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[171])))
	if ag == 0 {
		goto F
	}
	j = s
	f = ag
	k = e
	ai = b + 56
	aj = 1
G:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + 1
H:
	d = m.Env.PyObject_Vectorcall(m, j, ai, aj, f)
	a = m.M
	if k == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if d == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	as = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	E = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		av = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
J:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if as == 0 {
		goto a
	}
	l = as
	goto n
K:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto L
	}
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, aa, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ab = Fn9494(m, C)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto h
d:
	S = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[169])))
	C = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[170])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if i == 0 {
		goto K
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
	goto h
k:
	switch l2 + -1 {
	case 0:
		A = 0
		goto r
	case 1:
		goto M
	default:
		goto v
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	aI = m.G1
	aJ = Fn9536(m, l3, l1+l2<<2, b+56, b+72, l2, w, aI+59732)
	a = m.M
	if aJ < 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		z = I
		goto N
	}
	aK = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < J {
		goto O
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = J + 1
O:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	z = K
N:
	if l2 != 0 {
		h = z
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		h = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 59732
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, o+94797, b+32)
	a = m.M
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto l
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		h = A
		goto d
	}
	aQ = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Q {
		goto S
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = Q + 1
S:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	h = R
	goto d
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	A = q
	goto r
w:
	U = g + 7675
	goto x
y:
	V = 1
	goto z
A:
	W = g + 95378
	goto B
s:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
F:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	t = s
	goto s
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	a5 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[171])))
	if ah == D {
		t = c
		goto s
	}
	j = c
	f = ah
	k = D
	ai = b + 60
	aj = -2147483648
	goto G
}
func Fn10027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, u, aB, i, v, I, aC, aD, w, J, x, y, z, K, L int32
	var A, N, B, aE, O, P, aF, aG, C, Q, D, R, aH, S, aI, aJ int32
	var T, aK, U, aL, V, j, aM, aN, W, aO, aP, aQ, aR, X, aS, aT int32
	var Y, Z, E, F, aU, aa, ab, G, c, d, aV, aW, aX, aY, ac, H int32
	var ad, aZ, e, a0, ae, a1, af, a2, ag, f, a3, ah, a4, k, ai, aj int32
	var ak, al, l, am, an, a5, n, ao, a6, ap, a7, a8, o, a9, ba, bb int32
	var g, p, bc, bd, be, q, aq, ar, r, as, at, s, au, av, t, aw int32
	var ax, ay, h int32
	var az, bf, bg int64
	_, _ = bb, be
	aA = m.G0
	b = aA - 128
	m.G0 = b
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	u = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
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
	switch l2 {
	case 0:
		goto l
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 64728
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+94797, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ay = m.G1
	Fn9972(m, ay+64692, 200, ay+3962)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 64728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, p+94797, b+32)
	a = m.M
	goto b
s:
	g = d + 2
	goto a
t:
	g = d + 3
	goto a
e:
	a3 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ah {
		goto u
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah + 1
u:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	a5 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		h = a5
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = m.G5
	if 1073741823 < ao {
		h = a6
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	a7 = m.G5
	if ap != 0 {
		h = a7
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a8 = m.G5
	h = a8
	goto d
k:
	if l2 != 1 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	aZ = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if e < 1073741824 {
		goto w
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
n:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
o:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = ag
	goto e
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if aD&4 == 0 {
		goto x
	}
	w = l2 << 2
	J = l1 + w
	x = b + 64 + w
	y = 0
y:
	z = y << 2
	K = *(*int32)(unsafe.Add(a, uint32(l3+16+z)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L == 0 {
		goto z
	}
	A = b + 96 + w
	N = L
	B = x + 4
A:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if aE == K {
		goto B
	}
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if P != 0 {
		A = A + O
		N = P
		B = B + O
		goto A
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aF = m.G1
	aG = Fn10019(m, K, b+64, x, b+124, aF+64728)
	a = m.M
	switch aG + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto C
	}
p:
	S = y + 1
	if S != i {
		y = S
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T != 0 {
		j = T
		goto E
	}
	aK = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < U {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = U + 1
F:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	j = V
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < W {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = W + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ != 0 {
		goto I
	}
	aR = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < X {
		goto J
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = X + 1
J:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
I:
	if 0 < l2 {
		f = j
		goto e
	}
	Y = (1 - l2) & 3
	if Y == 0 {
		G = l2
		goto K
	}
	Z = Y
	E = b + 96 + l2<<2
	F = l2
L:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if aU == 0 {
		g = F
		goto a
	}
	aa = F + 1
	ab = Z + -1
	if ab != 0 {
		Z = ab
		E = E + 4
		F = aa
		goto L
	}
	G = aa
K:
	if uint32(l2+2) < 3 {
		f = j
		goto e
	}
	c = b + 96 + G<<2
	d = G
M:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV == 0 {
		g = d
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aW != 0 {
		goto N
	}
	g = d + 1
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto l
x:
	aI = m.G1
	aJ = Fn10020(m, l3, b+64, b+96, l2, i, aI+64728, 1)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto D
C:
	D = *(*int32)(unsafe.Add(a, uint32(J+z)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
P:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+aH<<2))) = D
	goto p
B:
	C = *(*int32)(unsafe.Add(a, uint32(J+z)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto p
N:
	aX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aX == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aY == 0 {
		goto t
	}
	ac = d + 4
	if ac != 1 {
		c = c + 16
		d = ac
		goto M
	}
	f = j
	goto e
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	if 1073741821 < e {
		goto o
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = e + 3
	goto o
w:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	if e != 1073741823 {
		goto R
	}
	goto n
	goto n
}
func Fn10031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, u, aB, i, v, I, aC, aD, w, J, x, y, z, K, L int32
	var A, N, B, aE, O, P, aF, aG, C, Q, D, R, aH, S, aI, aJ int32
	var T, aK, U, aL, V, j, aM, aN, W, aO, aP, aQ, aR, X, aS, aT int32
	var Y, Z, E, F, aU, aa, ab, G, c, d, aV, aW, aX, aY, ac, H int32
	var ad, aZ, e, a0, ae, a1, af, a2, ag, f, a3, ah, a4, k, ai, aj int32
	var ak, al, l, am, an, a5, n, ao, a6, ap, a7, a8, o, a9, ba, bb int32
	var g, p, bc, bd, be, q, aq, ar, r, as, at, s, au, av, t, aw int32
	var ax, ay, h int32
	var az, bf, bg int64
	_, _ = bb, be
	aA = m.G0
	b = aA - 128
	m.G0 = b
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	u = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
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
	switch l2 {
	case 0:
		goto l
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 64728
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, o+94797, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ay = m.G1
	Fn9972(m, ay+64644, 265, ay+3962)
	a = m.M
	h = 0
d:
	m.G0 = b + 128
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 64728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, p+94797, b+32)
	a = m.M
	goto b
s:
	g = d + 2
	goto a
t:
	g = d + 3
	goto a
e:
	a3 = m.G11
	ah = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ah {
		goto u
	}
	a4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a4))) = ah + 1
u:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	a5 = m.G11
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		h = a5
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = m.G11
	if 1073741823 < ao {
		h = a6
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	a7 = m.G11
	if ap != 0 {
		h = a7
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	a8 = m.G11
	h = a8
	goto d
k:
	if l2 != 1 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	aZ = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if e < 1073741824 {
		goto w
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
n:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
o:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = ag
	goto e
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if aD&4 == 0 {
		goto x
	}
	w = l2 << 2
	J = l1 + w
	x = b + 64 + w
	y = 0
y:
	z = y << 2
	K = *(*int32)(unsafe.Add(a, uint32(l3+16+z)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if L == 0 {
		goto z
	}
	A = b + 96 + w
	N = L
	B = x + 4
A:
	aE = *(*int32)(unsafe.Add(a, uint32(N)))
	if aE == K {
		goto B
	}
	O = 4
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if P != 0 {
		A = A + O
		N = P
		B = B + O
		goto A
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aF = m.G1
	aG = Fn10019(m, K, b+64, x, b+124, aF+64728)
	a = m.M
	switch aG + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto C
	}
p:
	S = y + 1
	if S != i {
		y = S
		goto y
	}
D:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T != 0 {
		j = T
		goto E
	}
	aK = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < U {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = U + 1
F:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	j = V
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aM != 0 {
		goto G
	}
	aN = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < W {
		goto H
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = W + 1
H:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aQ != 0 {
		goto I
	}
	aR = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < X {
		goto J
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = X + 1
J:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
I:
	if 0 < l2 {
		f = j
		goto e
	}
	Y = (1 - l2) & 3
	if Y == 0 {
		G = l2
		goto K
	}
	Z = Y
	E = b + 96 + l2<<2
	F = l2
L:
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if aU == 0 {
		g = F
		goto a
	}
	aa = F + 1
	ab = Z + -1
	if ab != 0 {
		Z = ab
		E = E + 4
		F = aa
		goto L
	}
	G = aa
K:
	if uint32(l2+2) < 3 {
		f = j
		goto e
	}
	c = b + 96 + G<<2
	d = G
M:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV == 0 {
		g = d
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aW != 0 {
		goto N
	}
	g = d + 1
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto l
x:
	aI = m.G1
	aJ = Fn10020(m, l3, b+64, b+96, l2, i, aI+64728, 1)
	a = m.M
	if aJ < 0 {
		goto b
	}
	goto D
C:
	D = *(*int32)(unsafe.Add(a, uint32(J+z)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
P:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+aH<<2))) = D
	goto p
B:
	C = *(*int32)(unsafe.Add(a, uint32(J+z)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	goto p
N:
	aX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aX == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aY == 0 {
		goto t
	}
	ac = d + 4
	if ac != 1 {
		c = c + 16
		d = ac
		goto M
	}
	f = j
	goto e
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	if 1073741821 < e {
		goto o
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = e + 3
	goto o
w:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	if e != 1073741823 {
		goto R
	}
	goto n
	goto n
}
func Fn10390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, w, aP, x, y, K, z, L, A, N, B, O, aQ, aR, P int32
	var aS, Q, aT, R, i, S, aU, T, aV, U, j, aW, C, aX, D, k int32
	var V, W, l, X, E, F, G, Y, H, Z, aY, aa, aZ, ab, I, a0 int32
	var ac, a1, ad, g, a2, ae, af, a3, a4, a5, d, e, a6, ag, ah, c int32
	var a7, ai, a8, a9, aj, ak, ba, al, bb, am, bc, bd, an, be, ao, bf int32
	var ap, bg, bh, aq, ar, as, at, J, au, f, n, av, aw, o, ax, ay int32
	var p, az, aA, q, aB, aC, aD, r, bi, bj, bk, s, aE, aF, t, aG int32
	var aH, u, aI, aJ, v, aK, aL, aM, h int32
	var aN, bl, bm int64
	_, _, _ = a2, a5, bk
	aO = m.G0
	b = aO - 112
	m.G0 = b
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aN
	w = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	bl = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto o
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	a2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	ae = g + 7248
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 2 {
		goto y
	}
	af = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, g+94797, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aM = m.G1
	Fn10351(m, aM+72512, 20, aM+2776)
	a = m.M
	h = 0
c:
	m.G0 = b + 112
	return h
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, r+94797, b+32)
	a = m.M
	goto d
a:
	a6 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[179])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ai == 0 {
		goto A
	}
	a8 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, ah)
	a = m.M
	aj = a8
B:
	ak = 0
	if ak <= aj {
		goto C
	}
	J = 26
q:
	au = m.G1
	Fn10351(m, au+72512, J, au+2776)
	a = m.M
	f = ak
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		h = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		h = f
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = f
	goto c
k:
	D = 0
	switch l2 + -2 {
	case 0:
		E = D
		F = D
		goto s
	case 1:
		W = D
		goto t
	case 2:
		goto D
	default:
		goto v
	}
l:
	aQ = m.G1
	aR = Fn10391(m, l3, l1+l2<<2, b+64, b+96, l2, x, aQ+74495)
	a = m.M
	if aR < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 0 {
		i = P
		goto E
	}
	aS = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Q {
		goto F
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	i = R
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if S != 0 {
		j = S
		goto G
	}
	aU = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < T {
		goto H
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = T + 1
H:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	j = U
G:
	if 1 < uint32(l2) {
		d = j
		e = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aW == 0 {
		aD = l2
		goto p
	}
	C = l2 + 1
	if C == 2 {
		d = j
		e = i
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aX == 0 {
		aD = C
		goto p
	}
	d = j
	e = i
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto m
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto n
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto o
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if F != 0 {
		I = F
		goto O
	}
	aY = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aa {
		goto P
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa + 1
P:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	I = ab
O:
	if E != 0 {
		d = E
		e = I
		goto a
	}
	a0 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ac {
		goto Q
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	e = I
	goto a
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	E = W
	F = l
	goto s
D:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	W = k
	goto t
w:
	ae = g + 7675
	goto x
y:
	af = 2
	goto z
A:
	a9 = m.Env.PyObject_SetAttr(m, c, ag, ah)
	a = m.M
	aj = a9
	goto B
C:
	ba = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[180])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+76))
	if am == 0 {
		goto T
	}
	bc = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, e)
	a = m.M
	an = bc
U:
	if 0 <= an {
		goto V
	}
	J = 27
	goto q
T:
	bd = m.Env.PyObject_SetAttr(m, c, al, e)
	a = m.M
	an = bd
	goto U
V:
	be = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[181])))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ap == 0 {
		goto W
	}
	bg = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, d)
	a = m.M
	aq = bg
X:
	if 0 <= aq {
		goto Y
	}
	J = 28
	goto q
W:
	bh = m.Env.PyObject_SetAttr(m, c, ao, d)
	a = m.M
	aq = bh
	goto X
Y:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = ar
		goto r
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = at
	goto r
}
func Fn10787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aH, b, I, x, y, J, z, K, A, L, B, aI, aJ, N, aK int32
	var O, aL, P, i, aM, C, aN, j, Q, D, E, R, F, S, aO, T int32
	var aP, U, g, aQ, V, W, aR, aS, aT, e, d, aU, aV, aW, k, X int32
	var aX, Y, Z, l, G, aY, aZ, a0, aa, ab, a1, a2, c, ac, ad, ae int32
	var af, a3, a4, n, ag, H, ah, ai, aj, ak, al, a5, am, a6, an, a7 int32
	var a8, ao, ap, aq, ar, o, as, f, p, at, au, q, av, aw, r, ax int32
	var ay, az, s, a9, ba, bb, t, aA, aB, u, aC, aD, v, aE, aF, aG int32
	var h int32
	var bc, bd int64
	_, _, _ = aQ, aT, bb
	w = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == w {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	aQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	V = g + 7248
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto y
	}
	W = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, g+94797, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	aG = m.G1
	Fn10677(m, aG+73070, 130, aG+4210)
	a = m.M
	h = 0
c:
	m.G0 = b + 96
	return h
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+94797, b+32)
	a = m.M
	goto d
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto A
	}
	aU = m.G1
	aV = m.G6
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	m.Env.PyErr_SetString(m, aW, aU+45664)
	a = m.M
	o = 135
g:
	as = m.G1
	Fn10677(m, as+73070, o, as+4210)
	a = m.M
	f = 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		h = f
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		h = f
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		h = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = f
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = w
		goto q
	case 1:
		goto B
	default:
		goto v
	}
l:
	B = 0
	aI = m.G1
	aJ = Fn10779(m, l3, l1+l2<<2, b+64, B, b+80, l2, x, aI+74495, B)
	a = m.M
	if aJ < B {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		i = N
		goto C
	}
	aK = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < O {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = O + 1
D:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	i = P
C:
	if 1 < uint32(l2) {
		e = i
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aM == 0 {
		az = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		e = i
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aN == 0 {
		az = C
		goto o
	}
	e = i
	goto a
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	goto l
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		e = D
		goto a
	}
	aO = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < T {
		goto J
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = T + 1
J:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	e = U
	goto a
B:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	D = j
	goto q
w:
	V = g + 7675
	goto x
y:
	W = 2
	goto z
A:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
L:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[184])))
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[185])))
	if G != aY {
		goto M
	}
	aa = 24
N:
	ab = *(*int32)(unsafe.Add(a, uint32(l+aa)))
	if ab == 0 {
		goto r
	}
	a1 = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, Y, -2147483646, 0)
	a = m.M
	c = a1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	ae = 135
	if c == 0 {
		o = ae
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto j
	}
	H = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ai = H
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
Q:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if n == 0 {
		o = ae
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	a5 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[187])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if an == 0 {
		goto R
	}
	a7 = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, k, am, e)
	a = m.M
	ao = a7
S:
	if 0 <= ao {
		goto T
	}
	o = 136
	goto g
r:
	a2 = m.Env.PyObject_VectorcallDict(m, l, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto O
M:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if aZ&8 == 0 {
		goto r
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aa = a0
	goto N
R:
	a8 = m.Env.PyObject_SetAttr(m, k, am, e)
	a = m.M
	ao = a8
	goto S
T:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		f = ap
		goto p
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	f = ar
	goto p
}
