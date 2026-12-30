//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p103"
	"unsafe"
)

func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, o, J, w, K, x, L, aM, aN, y, N, z, O int32
	var p, aO, aP, aQ, aR, aS, P, A, B, Q, aT, R, S, C, e, f int32
	var aU, aV, aW, aX, T, aY, U, aZ, D, a0, V, a1, a2, c, W, X int32
	var a3, E, a4, i, Y, Z, a5, a6, a7, aa, d, a8, a9, F, G, ab int32
	var ac, ad, ae, j, g, af, ag, k, ah, ai, aj, ak, ba, bb, q, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, H, ax, ay, az, aA int32
	var h, r, aB, aC, s, aD, aE, l, t, bc, bd, be, u, aF, aG, v int32
	var aH, aI, aJ, n int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 67474
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+122397, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aJ = m.G1
	Fn936(m, aJ+67454, 64, aJ+740)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 67474
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+122397, b+32)
	a = m.M
	goto c
y:
	l = e + 2
	goto b
z:
	l = e + 3
	goto b
f:
	aY = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[2])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto A
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, D, U)
	a = m.M
	c = a1
B:
	if c == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
C:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, E, a4)
	a = m.M
	if i == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto E
	}
	j = d
	g = 0
	af = b + 60
	ag = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	k = Fn961(m, j, af, ag)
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
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		h = at
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	h = av
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		n = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto e
t:
	P = (2 - l2) & 3
	if P == 0 {
		C = l2
		goto G
	}
	A = l2
	B = b + 72 + l2<<2
	Q = P
H:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT == 0 {
		l = A
		goto b
	}
	R = A + 1
	S = Q + -1
	if S != 0 {
		A = R
		B = B + 4
		Q = S
		goto H
	}
	C = R
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
I:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		l = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto J
	}
	l = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn1068(m, l3, J, b+56, b+72, l2, o, aR+67474)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto t
k:
	if l2 != 2 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aM = m.G1
	aN = Fn1068(m, l3, J, b+56, b+72, l2, o, aM+67474)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
J:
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
		goto I
	}
	goto f
A:
	a2 = m.Env.PyObject_GetAttr(m, D, U)
	a = m.M
	c = a2
	goto B
a:
	aA = m.G1
	Fn936(m, aA+67454, 65, aA+740)
	a = m.M
	h = 0
	goto s
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto a
	}
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ay = H
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax
O:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, Z, a6)
	a = m.M
	if a7 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn943(m, E)
	a = m.M
	if aa == 0 {
		goto i
	}
	d = aa
	goto m
E:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	j = F
	g = G
	af = b + 56
	ag = 2
	goto F
}
func Fn1096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, b, I, aL, o, J, w, K, x, L, aM, aN, y, N, z, O int32
	var p, aO, aP, aQ, aR, aS, P, A, B, Q, aT, R, S, C, e, f int32
	var aU, aV, aW, aX, T, aY, U, aZ, D, a0, V, a1, a2, c, W, X int32
	var a3, E, a4, i, Y, Z, a5, a6, a7, aa, d, a8, a9, F, G, ab int32
	var ac, ad, ae, j, g, af, ag, k, ah, ai, aj, ak, ba, bb, q, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, H, ax, ay, az, aA int32
	var h, r, aB, aC, s, aD, aE, l, t, bc, bd, be, u, aF, aG, v int32
	var aH, aI, aJ, n int32
	var bf int64
	_, _ = aQ, be
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	bf = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 83973
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, p+122397, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aJ = m.G1
	Fn936(m, aJ+83953, 67, aJ+740)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 83973
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, t+122397, b+32)
	a = m.M
	goto c
y:
	l = e + 2
	goto b
z:
	l = e + 3
	goto b
f:
	aY = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[2])))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if V == 0 {
		goto A
	}
	a1 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, D, U)
	a = m.M
	c = a1
B:
	if c == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
C:
	X = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[4])))
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, a3, E, a4)
	a = m.M
	if i == 0 {
		goto D
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto E
	}
	j = d
	g = 0
	af = b + 60
	ag = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	k = Fn961(m, j, af, ag)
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
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	q = m.Env.PyObject_VectorcallMethod(m, bb, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if q == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		h = at
		goto s
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	h = av
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = h
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		n = h
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto e
t:
	P = (2 - l2) & 3
	if P == 0 {
		C = l2
		goto G
	}
	A = l2
	B = b + 72 + l2<<2
	Q = P
H:
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if aT == 0 {
		l = A
		goto b
	}
	R = A + 1
	S = Q + -1
	if S != 0 {
		A = R
		B = B + 4
		Q = S
		goto H
	}
	C = R
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 72 + C<<2
I:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if aU == 0 {
		l = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aV != 0 {
		goto J
	}
	l = e + 1
	goto b
v:
	aR = m.G1
	aS = Fn1068(m, l3, J, b+56, b+72, l2, o, aR+83973)
	a = m.M
	if aS < 0 {
		goto c
	}
	goto t
k:
	if l2 != 2 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aM = m.G1
	aN = Fn1068(m, l3, J, b+56, b+72, l2, o, aM+83973)
	a = m.M
	if aN < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto l
J:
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
		goto I
	}
	goto f
A:
	a2 = m.Env.PyObject_GetAttr(m, D, U)
	a = m.M
	c = a2
	goto B
a:
	aA = m.G1
	Fn936(m, aA+83953, 68, aA+740)
	a = m.M
	h = 0
	goto s
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto a
	}
	H = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ay = H
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax
O:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
D:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	a5 = m.G11
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, Z, a6)
	a = m.M
	if a7 == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn943(m, E)
	a = m.M
	if aa == 0 {
		goto i
	}
	d = aa
	goto m
E:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto u
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	j = F
	g = G
	af = b + 56
	ag = 2
	goto F
}
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, L, aM, p, N, y, O, z, P, aN, aO, A, Q, B, R int32
	var q, aP, aQ, aR, aS, aT, S, C, D, T, aU, U, V, E, h, i int32
	var aV, aW, aX, aY, W, aZ, X, F, d, a0, Y, a1, a2, c, Z, aa int32
	var r, ab, a3, ac, ad, f, a4, a5, ae, af, ag, ah, g, ai, a6, j int32
	var a7, a8, a9, ba, bb, k, aj, ak, bc, bd, s, al, am, an, ao, ap int32
	var aq, ar, as, at, au, l, av, aw, ax, ay, G, az, aA, aB, aC, H int32
	var be, I, J, t, aD, e, u, aE, aF, n, v, bf, bg, bh, w, aG int32
	var aH, x, aI, aJ, aK, o int32
	var bi, K int64
	_, _, _ = aR, a4, bh
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	bi = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bi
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
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 113206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+122397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aK = m.G1
	Fn936(m, aK+113186, 99, aK+740)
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
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 113206
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, v+122397, b+32)
	a = m.M
	goto c
w:
	n = h + 2
	goto b
x:
	n = h + 3
	goto b
f:
	aZ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[2])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if Y == 0 {
		goto y
	}
	a1 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a1
z:
	if c == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
A:
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	if ab < 1 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a3 != 28 {
		goto l
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[10]))) = ad
	f = *(*int32)(unsafe.Add(a, uint32(ac+895588+ad<<2)+1144))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(f))) = K
	a4 = m.Env.PyObject_Init(m, f, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
B:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
C:
	a6 = m.G2
	j = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	k = Fn1077(m, a7, a6+428, a8, g, a9, ba, bb)
	a = m.M
	if k == 0 {
		l = g
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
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
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		e = d
		goto g
	}
	au = at + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	I = d
	J = au
	t = d
D:
	if 1073741823 < J {
		e = t
		goto g
	}
	aD = J + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aD
	if aD != 0 {
		e = t
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	e = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = e
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		o = e
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		o = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = e
	goto e
r:
	S = (2 - l2) & 3
	if S == 0 {
		E = l2
		goto E
	}
	C = l2
	D = b + 72 + l2<<2
	T = S
F:
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if aU == 0 {
		n = C
		goto b
	}
	U = C + 1
	V = T + -1
	if V != 0 {
		C = U
		D = D + 4
		T = V
		goto F
	}
	E = U
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = E
	i = b + 72 + E<<2
G:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if aV == 0 {
		n = h
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aW != 0 {
		goto H
	}
	n = h + 1
	goto b
t:
	aS = m.G1
	aT = Fn1068(m, l3, N, b+56, b+72, l2, p, aS+113206)
	a = m.M
	if aT < 0 {
		goto c
	}
	goto r
j:
	if l2 != 2 {
		goto v
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aN = m.G1
	aO = Fn1068(m, l3, N, b+56, b+72, l2, p, aN+113206)
	a = m.M
	if aO < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
H:
	aX = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aX == 0 {
		goto w
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aY == 0 {
		goto x
	}
	W = h + 4
	if W != 2 {
		h = W
		i = i + 16
		goto G
	}
	goto f
y:
	a2 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a2
	goto z
a:
	aC = m.G1
	Fn936(m, aC+113186, 100, aC+740)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H != 0 {
		goto M
	}
	e = 0
	goto g
i:
	av = m.G1
	Fn936(m, av+33164, 100, av+740)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto a
	}
	G = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		aA = G
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto a
	}
	aA = az
N:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ae = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ae != 0 {
		g = ae
		goto B
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		l = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	l = ah
	goto i
M:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	I = H
	J = be
	t = 0
	goto D
}
func Fn1343(m *base.Module) int32 {
	a := m.M
	var am, b, u, an, v, n, ao, ap, w, e, aq, ar, as, at, x, o int32
	var au, av, y, p, aw, ax, z, f, ay, az, aA, aB, A, B, aC, C int32
	var D, aD, E, F, aE, G, i, aF, aG, aH, H, q, aI, aJ, I, j int32
	var aK, aL, aM, J, r, aN, aO, K, k, aP, aQ, aR, L, g, aS, aT int32
	var aU, aV, N, O, aW, P, h, aX, aY, aZ, a0, Q, s, a1, a2, R int32
	var S, a3, T, U, a4, V, l, a5, a6, a7, W, X, Y, Z, a8, aa int32
	var d, a9, ba, bb, bc, bd, ab, be, ac, bf, ad, ae, bg, af, c, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, ag, ah, bs, ai, t, aj int32
	var bt, bu, ak, al int32
	var bv, bw, bx, by int64
	am = m.G0
	b = am - 64
	m.G0 = b
	u = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[18]))) = v
	if v == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	x = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = x
	if x == 0 {
		goto a
	}
	o = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28]))) = y
	if y == 0 {
		goto a
	}
	p = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	A = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[47]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51]))) = J
	if J == 0 {
		goto a
	}
	r = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[54]))) = K
	if K == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	L = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56]))) = L
	if L == 0 {
		goto a
	}
	g = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	N = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[62]))) = P
	if P == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	Q = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63]))) = Q
	if Q == 0 {
		goto a
	}
	s = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	V = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[68]))) = V
	if V == 0 {
		goto a
	}
	l = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	W = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72]))) = W
	if W == 0 {
		goto a
	}
	X = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	aa = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[76]))) = aa
	if aa == 0 {
		goto a
	}
	d = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	ab = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = ab
	if ab == 0 {
		goto a
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	ac = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	ad = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[80]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[81]))) = af
	if af == 0 {
		goto a
	}
	c = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bw
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	ag = m.Env.PyTuple_FromArray(m, b, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bs
	ai = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[96]))) = ai
	if ai == 0 {
		goto a
	}
	t = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	aj = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99]))) = aj
	if aj == 0 {
		goto a
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = m.G1
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[100]))) = ak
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
func Fn1766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1721(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 108 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+901460+f<<2)+1176))
		base.MemoryFill(m, b, int32(0), int32(108))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aO, b, d, aP, aQ, H, aR, aS, aT, I, aU, x, aV, q, J int32
	var K, aW, aX, aY, L, N, f, aZ, O, a0, P, a1, a2, g, Q, R int32
	var a3, a4, y, z, S, T, U, V, h, W, X, e, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, Y, bd, be, j, Z, r, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, bf, t, ak, al, A, am, bg, B, bh, s, an, ao int32
	var bi, bj, bk, ap, u, aq, ar, i, bl, bm, C, D, as, at, au, av int32
	var k, p, aw, ax, bn, l, ay, az, aA, aB, aC, aD, aE, aF, v, aG int32
	var aH, E, w, F, aI, aJ, n, o, aK, aL, c, bo, aM, bp, aN int32
	var bq int64
	G = 0
	aO = m.G0
	b = aO - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aP {
	case 0:
		goto w
	case 1:
		goto x
	default:
		aN = G
	}
y:
	m.G0 = b + 48
	return aN
j:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aN = bp
	goto y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2386(m, l0)
	a = m.M
	goto j
a:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bo == 0 {
		goto b
	}
	Fn2880(m, 0)
	a = m.M
	aM = m.G1
	Fn2373(m, aM+80052, c, aM+2228)
	a = m.M
	goto b
c:
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aK {
		c = o
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aL
	if aL != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
k:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	if E == 0 {
		c = F
		goto a
	}
	n = E
	o = F
	goto c
d:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = m.G43
	if bl == bm {
		goto z
	}
	k = 0
	p = i
	aw = b + 4
	ax = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	bq = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bq
	bn = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[107])))
	if l == 0 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ay + 1
C:
	az = m.Env.PyObject_Vectorcall(m, p, aw, ax, l)
	a = m.M
	if k == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if az != 0 {
		goto D
	}
	c = 243
	goto a
E:
	u = 231
	if e == 0 {
		n = h
		o = u
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		n = h
		o = u
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		n = h
		o = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = h
	o = u
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	am = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[108])))
	bh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bg, B, bh)
	a = m.M
	if s == 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		i = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	i = s
	goto d
g:
	aZ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[105])))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if P == 0 {
		goto G
	}
	a1 = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	g = a1
H:
	if g != 0 {
		goto I
	}
	E = 0
	w = f
	F = 231
	goto k
x:
	if l2 != 0 {
		goto J
	}
	c = 231
	goto a
w:
	aQ = m.G5
	if l2 == aQ {
		goto K
	}
	H = 206
	if l2 == 0 {
		c = H
		goto a
	}
	aR = m.G1
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+77816)
	a = m.M
	c = H
	goto a
K:
	I = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	x = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aU, x, aV)
	a = m.M
	if q == 0 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		f = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
	f = q
	goto g
L:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto o
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, K, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	c = 231
	goto a
o:
	L = Fn2376(m, x)
	a = m.M
	if L != 0 {
		f = L
		goto g
	}
	c = 231
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
J:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		A = l2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	A = l2
	goto f
G:
	a2 = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	g = a2
	goto H
I:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto p
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a4 = m.G43
	if a3 == a4 {
		goto N
	}
	h = g
	W = -2147483639
	X = b | 4
	e = 0
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Y = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	j = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[107])))
	if j == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
P:
	r = m.Env.PyObject_Vectorcall(m, h, X, W, j)
	a = m.M
	if e == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ag = 231
	if r == 0 {
		c = ag
		goto a
	}
	ah = Fn2879(m, l0, r, b+44)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if ah == 1 {
		goto Q
	}
	if ah != 0 {
		c = ag
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	A = bf
	goto f
N:
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
R:
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
S:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto t
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	h = y
	W = 10
	X = b
	e = z
	goto O
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
F:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto u
	}
	bi = m.G11
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ao, bj)
	a = m.M
	if bk != 0 {
		goto T
	}
	c = 243
	goto a
u:
	ap = Fn2376(m, B)
	a = m.M
	if ap != 0 {
		i = ap
		goto d
	}
	c = 243
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
z:
	C = *(*int32)(unsafe.Add(a, uint32(i)+8))
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = as + 1
U:
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = at + 1
V:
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
	k = D
	p = C
	aw = b
	ax = 2
	goto A
B:
	E = k
	w = p
	F = 243
	goto k
D:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = az
	if v == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
}
func Fn2932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aP, b, aQ, E, F, Q, aR, aS, i, w, aT, aU, aV, x, R int32
	var h, aW, S, aX, T, aY, y, aZ, a0, a1, U, V, a2, f, n, a3 int32
	var W, a4, X, a5, a6, c, Y, Z, aa, G, a7, ab, ac, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, z, ad, bj, H, A, ae, d, bk int32
	var af, bl, ag, bm, bn, j, k, ah, ai, bo, B, bp, bq, br, aj, e int32
	var ak, al, I, bs, bt, am, bu, bv, J, an, ao, ap, aq, ar, as, at int32
	var K, bw, g, C, au, av, bx, aw, ax, ay, l, L, o, p, N, az int32
	var by, aA, aB, aC, bz, aD, aE, aF, aG, aH, aI, bA, bB, bC, aJ, aK int32
	var q, O, r, s, t, aL, u, D, aM, aN, aO, v int32
	var bD int64
	_, _ = aV, a1
	P = 0
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aQ = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == P {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 122975
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, y+122397, b)
	a = m.M
a:
	aO = m.G1
	Fn2373(m, aO+105679, 388, aO+2228)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
j:
	n = 0
	if f == n {
		r = n
		s = n
		t = n
		goto d
	}
	a3 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[110])))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if X == 0 {
		goto w
	}
	a5 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	c = a5
x:
	if c != 0 {
		goto y
	}
	Y = 0
	r = Y
	s = Y
	t = f
d:
	Fn2278(m, t)
	a = m.M
	Fn2278(m, s)
	a = m.M
	Fn2278(m, r)
	a = m.M
	aL = m.G1
	Fn2373(m, aL+105679, 389, aL+2228)
	a = m.M
	u = n
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		v = u
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		v = u
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		v = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	v = u
	goto c
A:
	a2 = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	f = a2
	goto j
B:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
e:
	aW = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if T == 0 {
		goto A
	}
	aY = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	f = aY
	goto j
h:
	if l2 != 1 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = R + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	h = x
	goto e
i:
	aR = m.G1
	aS = Fn2868(m, l3, l1+l2<<2, b+64, b+60, l2, E, aR+106022)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < 0 {
		goto B
	}
	if l2 != 0 {
		h = i
		goto e
	}
	if i != 0 {
		h = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122975
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+122397, b+32)
	a = m.M
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto i
w:
	a6 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	c = a6
	goto x
y:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G17
	if G != a7 {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab <= 1073741823 {
		goto F
	}
	d = c
f:
	bk = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[112])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ag == 0 {
		goto G
	}
	bm = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, h, af)
	a = m.M
	j = bm
H:
	if j != 0 {
		goto I
	}
	O = 0
l:
	r = O
	s = 0
	t = d
	goto d
m:
	if 1073741823 < H {
		d = A
		goto f
	}
	ae = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		d = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = A
	goto f
E:
	a8 = m.G36
	if G != a8 {
		goto J
	}
	a9 = m.G36
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = bb
n:
	if z != 0 {
		goto K
	}
	ad = 0
	r = ad
	s = c
	t = ad
	goto d
F:
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	H = ac
	A = c
	goto m
J:
	bc = m.G35
	if G == bc {
		bd = m.G35
		be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
		bf = m.T0[be].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		z = bf
		goto n
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[113])))
	bi = m.Env.PyObject_Format(m, c, bh)
	a = m.M
	z = bi
	goto n
K:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	H = bj
	A = z
	goto m
G:
	bn = m.Env.PyObject_GetAttr(m, h, af)
	a = m.M
	j = bn
	goto H
I:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	k = Fn2369(m, j, b+64|4, -2147483648)
	a = m.M
	if k == 0 {
		q = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	bo = m.G1
	B = m.Env.PyObject_Repr(m, k)
	a = m.M
	if B == 0 {
		O = k
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[113])))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = m.G17
	if bq == br {
		e = B
		goto L
	}
	aj = Fn2933(m, B, bp)
	a = m.M
	if aj == 0 {
		O = k
		goto l
	}
	e = aj
L:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	I = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	bu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = 2
	an = bu + bv + J
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = 25
	aq = 31
	ar = 7
	as = ao<<(uint(ap)%32)>>(uint(aq)%32) + int32(uint32(ao)>>(uint(J)%32))&ar | (am<<(uint(ap)%32)>>(uint(aq)%32) + int32(uint32(am)>>(uint(J)%32))&ar)
	at = 4
	if as < at {
		goto M
	}
	K = at
N:
	bw = *(*int32)(unsafe.Add(a, uint32(I+298192+K<<2)))
	g = m.Env.PyUnicode_New(m, an, bw)
	a = m.M
	if g == 0 {
		q = e
		goto b
	}
	C = K >> 1
	au = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au&32 == 0 {
		goto O
	}
	if au&64 != 0 {
		goto P
	}
	av = 28
Q:
	aw = g + av
R:
	ax = int32(base.Ui32(int32(2147483647)) >> (uint(C) % 32))
	if ax < an {
		goto q
	}
	ay = 0
	l = ay
	L = ay
S:
	o = *(*int32)(unsafe.Add(a, uint32(b+64+L)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		aD = l
		goto T
	}
	if ax-p < l {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if N&32 == 0 {
		goto U
	}
	if N&64 != 0 {
		goto V
	}
	az = 28
W:
	aA = o + az
X:
	if int32(uint32(N)>>2)&7 != int32(1)<<(uint(C)%32) {
		goto Y
	}
	aB = p << (uint(C) % 32)
	if aB == 0 {
		goto g
	}
	base.MemoryCopy(m, int32(int64(aw)+int64(l<<(uint(C)%32))), aA, aB)
g:
	aD = p + l
T:
	aE = L + 4
	if aE != 16 {
		l = aD
		L = aE
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto r
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	u = g
	goto z
b:
	r = 0
	s = q
	t = d
	goto d
M:
	K = as
	goto N
O:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aw = bx
	goto R
P:
	av = 20
	goto Q
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		q = e
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		q = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = e
	goto b
q:
	bA = m.G1
	bB = m.G44
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	m.Env.PyErr_SetString(m, bC, bA+62629)
	a = m.M
	goto t
U:
	by = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aA = by
	goto X
V:
	az = 20
	goto W
Y:
	aC = 0
	bz = m.Env.PyUnicode_CopyCharacters(m, g, l, o, aC, p)
	a = m.M
	if bz < aC {
		goto t
	}
	goto g
	goto g
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a0, b, H, P, I, Q, a1, a2, e, a3, R, a4, S, J, T int32
	var a5, n, U, K, V, o, W, L, X, a6, p, Y, N, Z, a7, aa int32
	var a8, ab, a9, ac, ba, bb, bc, q, ad, r, ae, bd, s, af, be, ag int32
	var bf, ah, bg, t, bh, bi, bj, ai, aj, u, ak, al, v, am, an, w int32
	var ao, ap, x, aq, ar, as, f, g, h, i, j, at, y, au, bk, av int32
	var aw, z, bl, bm, ax, ay, az, aA, c, aB, aC, aD, aE, aF, bn, A int32
	var bo, bp, aG, bq, B, aH, aI, k, aJ, aK, aL, aM, aN, aO, d, C int32
	var aP, aQ, D, aR, aS, E, aT, aU, F, aV, aW, G, aX, aY, l int32
	var aZ, br, bs, bt int64
	_, _ = bj, bl
	O = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	H = m.G1
	br = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bt
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == O {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I <= -1 {
		goto a
	}
	if I == 0 {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	Q = 0
	a1 = m.G1
	a2 = Fn3632(m, l3, l1+l2<<2, b+32, b+64, Q, I, a1+39251)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a2 < Q {
		goto r
	}
	if e != 0 {
		J = e
		goto s
	}
	a3 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < R {
		goto t
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = R + 1
t:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	J = S
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T != 0 {
		K = T
		goto u
	}
	a5 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[119])))
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = U + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	K = n
u:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V != 0 {
		L = V
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(P)+8))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	L = o
w:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X != 0 {
		N = X
		goto y
	}
	a6 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[120])))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	N = p
y:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if Z != 0 {
		f = N
		g = J
		h = L
		i = K
		j = Z
		goto o
	}
	a7 = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < aa {
		goto A
	}
	a8 = m.G30
	*(*int32)(unsafe.Add(a, uint32(a8))) = aa + 1
A:
	ab = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	f = N
	g = J
	h = L
	i = K
	j = ab
o:
	at = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[121])))
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[122])))
	if au < 1 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bk != 124 {
		goto p
	}
	av = m.G1
	aw = au + -1
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[122]))) = aw
	z = *(*int32)(unsafe.Add(a, uint32(av+914116+aw<<2)+2168))
	base.MemoryFill(m, z, int32(0), int32(124))
	bl = m.Env.PyObject_Init(m, z, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	c = z
B:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aF + 1
G:
	bn = m.G2
	A = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123])))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[124])))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	bq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	B = Fn3643(m, bo, bn+2103, bp, c, aG, aG, bq)
	a = m.M
	if B == 0 {
		k = c
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		d = B
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI == 0 {
		aN = B
		aO = c
		goto q
	}
	d = B
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		l = d
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		l = d
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	l = d
c:
	m.G0 = b + 96
	return l
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	as = m.G1
	Fn3437(m, as+39176, 311, as+976)
	a = m.M
	l = 0
	goto c
r:
	if e == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 39251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, t+122397, b)
	a = m.M
	goto a
m:
	if l2 != 0 {
		goto n
	}
	a9 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ac {
		goto H
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = ac + 1
H:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[119])))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ae + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	bd = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[120])))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	be = m.G30
	ag = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ag {
		goto L
	}
	bf = m.G30
	*(*int32)(unsafe.Add(a, uint32(bf))) = ag + 1
L:
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	bg = m.G5
	f = s
	g = bg
	h = r
	i = q
	j = ah
	goto o
q:
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	d = aN
	goto b
d:
	aJ = m.G1
	Fn3437(m, aJ+39176, 311, aJ+976)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		d = 0
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	aM = 0
	if aL != 0 {
		d = aM
		goto b
	}
	aN = aM
	aO = k
	goto q
p:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+152))
	ax = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if ax != 0 {
		c = ax
		goto B
	}
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		k = ay
		goto d
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	k = aA
	goto d
}
func Fn3940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aK, b, f, aL, aM, H, aN, aO, aP, I, aQ, A, aR, r, J int32
	var K, aS, aT, aU, L, i, s, N, t, aV, O, aW, aX, aY, aZ, a0 int32
	var P, h, a1, a2, B, C, Q, R, S, T, u, U, n, V, D, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, a3, a4, a5, a6, a7, af, ag, c int32
	var ah, E, ai, aj, ak, a8, a9, ba, bb, bc, o, v, al, am, an, bd int32
	var x, ao, ap, be, p, aq, bf, bg, bh, y, ar, as, at, w, bi, au int32
	var bj, bk, bl, bm, bn, av, aw, k, l, q, ax, ay, z, az, aA, bo int32
	var bp, j, bq, F, aB, br, bs, bt, bu, bv, bw, bx, by, bz, aC, aD int32
	var aE, aF, bA, d, e, aG, aH, g, bB, aI, bC, aJ int32
	_, _, _ = a7, bc, bt
	G = 0
	aK = m.G0
	b = aK - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aJ = G
	}
v:
	m.G0 = b + 48
	return aJ
i:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aJ = bC
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3821(m, l0)
	a = m.M
	goto i
a:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bB == 0 {
		goto d
	}
	aI = m.G1
	Fn3937(m)
	a = m.M
	Fn3808(m, aI+52582, g, aI+1758)
	a = m.M
	goto d
b:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		g = d
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		g = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = d
	goto a
e:
	m.Env.PyErr_Clear(m)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = az + 1
w:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[127])))
	j = m.Env.PyObject_VectorcallMethod(m, bp, b+36, int32(-2147483647), aA)
	a = m.M
	Fn3789(m, z)
	a = m.M
	if j != 0 {
		goto x
	}
	g = 80
	goto a
c:
	if l == 0 {
		g = k
		goto a
	}
	d = k
	e = l
	goto b
k:
	ah = l2
	E = ag
l:
	switch E {
	case 0:
		goto y
	default:
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	Fn3789(m, be)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
z:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bf
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	y = m.Env.PyObject_VectorcallMethod(m, bh, b+36, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
m:
	if y != 0 {
		goto A
	}
	k = 78
	l = c
	goto c
f:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = m.G43
	if a1 == a2 {
		goto B
	}
	u = h
	U = b + 40
	n = 0
	V = -2147483648
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	W = Fn3838(m, u, U, V, D)
	a = m.M
	if n == D {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if W != 0 {
		goto D
	}
	g = 76
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	if l2 != 0 {
		goto E
	}
	s = 77
	N = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if N == 0 {
		k = s
		l = i
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if t == 0 {
		k = s
		l = i
		goto c
	}
	aV = m.G63
	O = *(*int32)(unsafe.Add(a, uint32(aV)))
	if t == O {
		q = i
		goto e
	}
	aW = m.G22
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.G29
	if t == aX {
		k = s
		l = i
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if t == aZ {
		k = s
		l = i
		goto c
	}
	a0 = Fn3845(m, t, O)
	a = m.M
	if a0 == 0 {
		k = s
		l = i
		goto c
	}
	q = i
	goto e
t:
	aM = m.G5
	if l2 == aM {
		goto F
	}
	H = 75
	if l2 == 0 {
		g = H
		goto a
	}
	aN = m.G1
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+77816)
	a = m.M
	g = H
	goto a
F:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	A = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[130])))
	aR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, A, aR)
	a = m.M
	if r == 0 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		h = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	h = r
	goto f
G:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto o
	}
	aS = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto H
	}
	g = 76
	goto a
o:
	L = Fn3811(m, A)
	a = m.M
	if L != 0 {
		h = L
		goto f
	}
	g = 76
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
E:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = P + 1
I:
	ag = 1
	c = i
	goto k
B:
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
K:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto p
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	u = B
	U = b + 36
	n = C
	V = 1
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	ab = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	if ad == 0 {
		goto L
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae != 0 {
		goto M
	}
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a4 = m.G1
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+30007, b)
	a = m.M
	g = 77
	goto a
M:
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	if af == 0 {
		g = 77
		goto a
	}
	ag = 0
	c = af
	goto k
N:
	ah = bd
	E = 1
	goto l
A:
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	E = 0
	goto l
O:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if at == 0 {
		d = o
		e = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if w == 0 {
		d = o
		e = c
		goto b
	}
	bi = m.G63
	au = *(*int32)(unsafe.Add(a, uint32(bi)))
	if w == au {
		q = c
		goto e
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.G29
	if w == bk {
		d = o
		e = c
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if w == bm {
		d = o
		e = c
		goto b
	}
	bn = Fn3845(m, w, au)
	a = m.M
	if bn != 0 {
		q = c
		goto e
	}
	d = o
	e = c
	goto b
y:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	if aj == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak != 0 {
		goto Q
	}
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = m.G1
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, a9+29942, b+16)
	a = m.M
	d = 77
	e = c
	goto b
Q:
	o = 77
	v = m.T0[ak].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if v == 0 {
		d = o
		e = c
		goto b
	}
	al = Fn3934(m, l0, v, b+44)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	if al == 1 {
		goto R
	}
	if al != 0 {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto N
R:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
x:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(bq)+80))
	if F == 0 {
		aB = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 20647
		br = m.G15
		bs = *(*int32)(unsafe.Add(a, uint32(br)))
		bt = m.Env.PyErr_Format(m, bs, aB+76502, b+32)
		a = m.M
		d = 80
		e = j
		goto b
	}
	bu = m.G5
	if F == bu {
		bv = m.G1
		bw = m.G10
		bx = *(*int32)(unsafe.Add(a, uint32(bw)))
		m.Env.PyErr_SetString(m, bx, bv+80518)
		a = m.M
		d = 80
		e = j
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = m.Env.PyObject_SetItem(m, F, by, j)
	a = m.M
	if !(0 <= bz) {
		d = 80
		e = j
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		goto d
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = aF + 1
	goto d
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aP, c, j, aQ, aR, L, aS, aT, aU, N, aV, x, aW, k, O int32
	var P, aX, aY, aZ, Q, R, e, a0, S, a1, T, a2, a3, d, s, U int32
	var y, l, a4, a5, a6, a7, n, a8, a9, z, A, V, W, X, Y, o int32
	var h, Z, aa, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, ba, t int32
	var al, am, B, an, bb, C, bc, q, ao, ap, bd, be, bf, aq, D, ar int32
	var E, as, at, f, bg, bh, F, G, au, av, aw, ax, i, r, ay, az int32
	var bi, g, aA, aB, aC, aD, u, bj, aE, H, bk, aF, bl, bm, aG, v int32
	var aH, bn, aI, I, bo, aJ, bp, bq, J, w, aK, aL, aM, b, br, aN int32
	var bs, aO int32
	K = 0
	aP = m.G0
	c = aP - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aO = K
	}
v:
	m.G0 = c + 16
	return aO
i:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = bs
	goto v
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto i
a:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if br == 0 {
		goto b
	}
	aN = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, aN+108381, b, aN+2539)
	a = m.M
	goto b
c:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G43
	if bg == bh {
		goto w
	}
	i = 0
	r = f
	ay = c + 8
	az = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	g = Fn4403(m, r, ay, az)
	a = m.M
	if i == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	u = 109
	if g == 0 {
		b = u
		goto a
	}
	bj = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[137])))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aF == 0 {
		goto y
	}
	bl = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, H, aE, g)
	a = m.M
	aG = bl
z:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG < 0 {
		goto A
	}
	if 1073741823 < v {
		goto k
	}
	aH = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	bn = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[137])))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aJ == 0 {
		goto B
	}
	bp = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, I, aI)
	a = m.M
	J = bp
C:
	if J != 0 {
		goto D
	}
	b = 110
	goto a
E:
	E = 98
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		b = E
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		b = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = E
	goto a
F:
	D = 97
	if 1073741823 < s {
		b = D
		goto a
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		b = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = D
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	an = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[131])))
	C = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[138])))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, C, bc)
	a = m.M
	if q == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
	goto c
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[133])))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto H
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	d = a2
I:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto F
	}
	if 1073741823 < s {
		goto l
	}
	U = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = 0
	l = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	n = Fn4402(m, l+721512, y, a4, j, a5, a6, a7)
	a = m.M
	if n == y {
		goto E
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto J
	}
	o = d
	h = y
	Z = -2147483647
	aa = c + 8
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	p = Fn4403(m, o, aa, Z)
	a = m.M
	if h == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	ah = 97
	if p == 0 {
		b = ah
		goto a
	}
	ai = Fn4677(m, l0, p, c+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if ai == 1 {
		goto L
	}
	if ai != 0 {
		b = ah
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = ba
	goto e
u:
	if l2 != 0 {
		goto M
	}
	b = 97
	goto a
t:
	aR = m.G5
	if l2 == aR {
		goto N
	}
	L = 96
	if l2 == 0 {
		b = L
		goto a
	}
	aS = m.G1
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+77816)
	a = m.M
	b = L
	goto a
N:
	N = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[132])))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aV, x, aW)
	a = m.M
	if k == 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		e = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	e = k
	goto f
O:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto p
	}
	aX = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, P, aY)
	a = m.M
	if aZ != 0 {
		goto P
	}
	b = 97
	goto a
p:
	Q = Fn4410(m, x)
	a = m.M
	if Q != 0 {
		e = Q
		goto f
	}
	b = 97
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R {
		B = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 1
	B = l2
	goto e
H:
	a3 = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	d = a3
	goto I
J:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
Q:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
R:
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
	o = z
	h = A
	Z = 2
	aa = c + 4
	goto K
L:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
G:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto r
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ap, be)
	a = m.M
	if bf != 0 {
		goto S
	}
	b = 109
	goto a
r:
	aq = Fn4410(m, C)
	a = m.M
	if aq != 0 {
		f = aq
		goto c
	}
	b = 109
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
w:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
T:
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	i = G
	r = F
	ay = c + 4
	az = 2
	goto x
y:
	bm = m.Env.PyObject_SetAttr(m, H, aE, g)
	a = m.M
	aG = bm
	goto z
A:
	if 1073741823 < v {
		b = u
		goto a
	}
	aM = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = u
	goto a
B:
	bq = m.Env.PyObject_GetAttr(m, I, aI)
	a = m.M
	J = bq
	goto C
D:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if w == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
}
func Fn4689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aP, c, j, aQ, aR, L, aS, aT, aU, N, aV, x, aW, k, O int32
	var P, aX, aY, aZ, Q, R, e, a0, S, a1, T, a2, a3, d, s, U int32
	var y, l, a4, a5, a6, a7, n, a8, a9, z, A, V, W, X, Y, o int32
	var h, Z, aa, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, ba, t int32
	var al, am, B, an, bb, C, bc, q, ao, ap, bd, be, bf, aq, D, ar int32
	var E, as, at, f, bg, bh, F, G, au, av, aw, ax, i, r, ay, az int32
	var bi, g, aA, aB, aC, aD, u, bj, aE, H, bk, aF, bl, bm, aG, v int32
	var aH, bn, aI, I, bo, aJ, bp, bq, J, w, aK, aL, aM, b, br, aN int32
	var bs, aO int32
	K = 0
	aP = m.G0
	c = aP - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aQ {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aO = K
	}
v:
	m.G0 = c + 16
	return aO
i:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = bs
	goto v
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4420(m, l0)
	a = m.M
	goto i
a:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if br == 0 {
		goto b
	}
	aN = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, aN+108381, b, aN+2539)
	a = m.M
	goto b
c:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G43
	if bg == bh {
		goto w
	}
	i = 0
	r = f
	ay = c + 8
	az = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	bi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	g = Fn4403(m, r, ay, az)
	a = m.M
	if i == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	u = 209
	if g == 0 {
		b = u
		goto a
	}
	bj = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[137])))
	H = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bk)+76))
	if aF == 0 {
		goto y
	}
	bl = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, H, aE, g)
	a = m.M
	aG = bl
z:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG < 0 {
		goto A
	}
	if 1073741823 < v {
		goto k
	}
	aH = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	bn = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[137])))
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aJ == 0 {
		goto B
	}
	bp = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, I, aI)
	a = m.M
	J = bp
C:
	if J != 0 {
		goto D
	}
	b = 210
	goto a
E:
	E = 207
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		b = E
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		b = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = E
	goto a
F:
	D = 206
	if 1073741823 < s {
		b = D
		goto a
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		b = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = D
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	an = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[131])))
	C = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[138])))
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bb, C, bc)
	a = m.M
	if q == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		f = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	f = q
	goto c
f:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[133])))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto H
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	d = a2
I:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto F
	}
	if 1073741823 < s {
		goto l
	}
	U = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	y = 0
	l = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	n = Fn4402(m, l+721584, y, a4, j, a5, a6, a7)
	a = m.M
	if n == y {
		goto E
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G43
	if a8 == a9 {
		goto J
	}
	o = d
	h = y
	Z = -2147483647
	aa = c + 8
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	p = Fn4403(m, o, aa, Z)
	a = m.M
	if h == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	ah = 206
	if p == 0 {
		b = ah
		goto a
	}
	ai = Fn4677(m, l0, p, c+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if ai == 1 {
		goto L
	}
	if ai != 0 {
		b = ah
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	B = ba
	goto e
u:
	if l2 != 0 {
		goto M
	}
	b = 206
	goto a
t:
	aR = m.G5
	if l2 == aR {
		goto N
	}
	L = 205
	if l2 == 0 {
		b = L
		goto a
	}
	aS = m.G1
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+77816)
	a = m.M
	b = L
	goto a
N:
	N = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[132])))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aV, x, aW)
	a = m.M
	if k == 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		e = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	e = k
	goto f
O:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto p
	}
	aX = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, P, aY)
	a = m.M
	if aZ != 0 {
		goto P
	}
	b = 206
	goto a
p:
	Q = Fn4410(m, x)
	a = m.M
	if Q != 0 {
		e = Q
		goto f
	}
	b = 206
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < R {
		B = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = R + 1
	B = l2
	goto e
H:
	a3 = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	d = a3
	goto I
J:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
Q:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
R:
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
	o = z
	h = A
	Z = 2
	aa = c + 4
	goto K
L:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
G:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto r
	}
	bd = m.G11
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, ap, be)
	a = m.M
	if bf != 0 {
		goto S
	}
	b = 209
	goto a
r:
	aq = Fn4410(m, C)
	a = m.M
	if aq != 0 {
		f = aq
		goto c
	}
	b = 209
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
w:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
T:
	av = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	i = G
	r = F
	ay = c + 4
	az = 2
	goto x
y:
	bm = m.Env.PyObject_SetAttr(m, H, aE, g)
	a = m.M
	aG = bm
	goto z
A:
	if 1073741823 < v {
		b = u
		goto a
	}
	aM = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		b = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = u
	goto a
B:
	bq = m.Env.PyObject_GetAttr(m, I, aI)
	a = m.M
	J = bq
	goto C
D:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if w == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
}
func Fn5282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, y, aT, z, A, Q, B, R, C, S, D, T, aU, U, aV int32
	var V, aW, W, aX, X, g, aY, E, aZ, F, a0, l, Y, G, H, Z int32
	var I, aa, J, ab, a1, ac, a2, ad, h, a3, ae, af, a4, a5, a6, d int32
	var ag, n, K, L, N, ah, a7, ai, aj, f, a8, a9, ak, al, am, an int32
	var c, ao, ap, aq, ar, ba, i, bb, bc, bd, be, bf, o, as, at, j int32
	var au, av, aw, ax, ay, az, e, p, aA, aB, q, aC, aD, r, aE, aF int32
	var s, aG, aH, O, t, bg, bh, bi, u, aI, aJ, v, aK, aL, w, aM int32
	var aN, x, aO, aP, aQ, k int32
	var aR, bj, bk, P int64
	_, _, _, _ = a3, a6, a8, bi
	aS = m.G0
	b = aS - 112
	m.G0 = b
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aR
	y = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aT
	bj = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 30144
	a3 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ae = h + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if l2 < 3 {
		goto z
	}
	af = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, h+122397, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aQ = m.G1
	Fn5024(m, aQ+44469, 276, aQ+2153)
	a = m.M
	k = 0
c:
	m.G0 = b + 112
	return k
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 44503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, t+122397, b+32)
	a = m.M
	goto e
a:
	ag = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[144])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	if ah < 1 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a7 != 24 {
		goto s
	}
	ai = m.G1
	aj = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[145]))) = aj
	f = *(*int32)(unsafe.Add(a, uint32(ai+924980+aj<<2)+2044))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	a8 = m.Env.PyObject_Init(m, f, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
F:
	ba = m.G2
	i = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	o = Fn5250(m, bb, ba+3169, bc, c, bd, be, bf)
	a = m.M
	if o == 0 {
		j = c
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		e = o
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at == 0 {
		ay = c
		az = o
		goto t
	}
	e = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		k = e
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		k = e
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto c
n:
	switch l2 + -3 {
	case 0:
		G = 0
		goto u
	case 1:
		goto G
	default:
		goto w
	}
o:
	aU = m.G1
	U = 0
	aV = Fn5240(m, l3, l1+l2<<2, b+64, b+96, l2, z, aU+44503, U)
	a = m.M
	if aV < U {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		g = V
		goto H
	}
	aW = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < W {
		goto I
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = W + 1
I:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	g = X
H:
	if 2 < uint32(l2) {
		d = g
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aY != 0 {
		goto J
	}
	O = l2
	goto i
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto q
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto r
J:
	E = l2 + 1
	if E == 3 {
		d = g
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if aZ == 0 {
		O = E
		goto i
	}
	F = l2 + 2
	if F == 3 {
		d = g
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a0 == 0 {
		O = F
		goto i
	}
	d = g
	goto a
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		d = G
		goto a
	}
	a1 = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ac {
		goto R
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	d = ad
	goto a
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	G = l
	goto u
x:
	ae = h + 7131
	goto y
z:
	af = 3
	goto A
t:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	e = az
	goto d
j:
	au = m.G1
	Fn5024(m, au+44469, 276, au+2153)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		e = 0
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	ax = 0
	if aw != 0 {
		e = ax
		goto d
	}
	ay = j
	az = ax
	goto t
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ak = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto B
	}
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		j = al
		goto j
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	j = an
	goto j
}
func Fn6740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aK, b, aL, z, A, H, B, aM, aN, h, u, aO, aP, aQ, v int32
	var I, c, J, aR, C, aS, p, K, w, aT, aU, aV, L, N, O, aW int32
	var aX, aY, P, d, aZ, Q, a0, R, a1, a2, e, D, a3, S, a4, T int32
	var a5, a6, f, a7, U, a8, V, a9, ba, g, bb, W, bc, X, bd, be int32
	var i, bf, Y, bg, Z, bh, bi, j, bj, bk, E, F, aa, ab, ac, ad int32
	var q, ae, k, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, l, n, o, aw, ax, ay, az, aA, aB, aC, aD, x int32
	var aE, aF, r, aG, s, y, aH, aI, aJ, t int32
	var bl int64
	_, _ = aQ, aV
	G = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aL = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == G {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 47797
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122975
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+122397, b)
	a = m.M
a:
	aJ = m.G1
	Fn6585(m, aJ+47715, 119, aJ+1461)
	a = m.M
	t = 0
c:
	m.G0 = b + 96
	return t
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = s
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		t = s
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = s
	goto c
b:
	aG = m.G1
	Fn6585(m, aG+47715, r, aG+1461)
	a = m.M
	s = 0
	goto n
d:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if e == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if l == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	if n == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	x = 121
	if o == 0 {
		r = x
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		r = x
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		r = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = x
	goto b
p:
	l = av
	n = 0
	o = D
	goto d
q:
	av = 0
	goto p
h:
	r = 120
	goto b
i:
	aZ = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if R == 0 {
		goto A
	}
	a1 = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	e = a1
B:
	D = 0
	if e == D {
		goto q
	}
	a3 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[155])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if T == 0 {
		goto C
	}
	a5 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	f = a5
D:
	if f == 0 {
		goto q
	}
	a7 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[156])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if V == 0 {
		goto E
	}
	a9 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	g = a9
F:
	if g == 0 {
		av = f
		goto p
	}
	bb = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[157])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if X == 0 {
		goto G
	}
	bd = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	i = bd
H:
	if i == 0 {
		l = f
		n = g
		o = D
		goto d
	}
	bf = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[158])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if Z == 0 {
		goto I
	}
	bh = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	j = bh
J:
	if j != 0 {
		goto K
	}
	l = f
	n = g
	o = i
	goto d
L:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto M
	}
	aW = m.G11
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, O, aX)
	a = m.M
	if aY == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	P = Fn6588(m, C)
	a = m.M
	if P == 0 {
		goto h
	}
	d = P
	goto i
N:
	if h == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	J = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[152])))
	C = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[153])))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aR, C, aS)
	a = m.M
	if p == 0 {
		goto L
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		d = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
	d = p
	goto i
l:
	if l2 != 1 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	c = v
	goto j
m:
	B = 0
	aM = m.G1
	aN = Fn6721(m, l3, l1+l2<<2, b+64, B, b+60, l2, z, aM+47797, B)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN < B {
		goto N
	}
	if l2 != 0 {
		c = h
		goto j
	}
	if h != 0 {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 47797
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122975
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+122397, b+32)
	a = m.M
	goto a
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto m
A:
	a2 = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	e = a2
	goto B
C:
	a6 = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	f = a6
	goto D
E:
	ba = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	g = ba
	goto F
G:
	be = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	i = be
	goto H
I:
	bi = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	j = bi
	goto J
K:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = m.G43
	if bj == bk {
		goto Q
	}
	q = d
	ae = b + 64 | 4
	k = 0
	af = -2147483643
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ag = Fn6577(m, q, ae, af)
	a = m.M
	if k == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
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
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if ag != 0 {
		s = ag
		goto n
	}
	goto h
Q:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto x
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	q = E
	ae = b + 64
	k = F
	af = 6
	goto R
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, aJ, b, aK, H, I, W, aL, aM, l, w, aN, aO, aP, x, X int32
	var h, aQ, aR, aS, aT, Y, aU, aV, y, aW, aX, aY, Z, aa, ab, z int32
	var ac, g, aZ, ad, a0, ae, a1, a2, i, s, af, ag, a3, ah, a4, ai int32
	var a5, a6, c, aj, ak, al, J, a7, am, an, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, A, bj, B, K, ao, e, bk, ap, bl, aq, bm int32
	var bn, d, L, bo, ar, as, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, C, bA, D, N, at, f, bB, E, bC, bD, bE, au, j, O, bF int32
	var bG, bH, av, bI, bJ, bK, aw, P, Q, R, S, ax, F, ay, az, aA int32
	var aB, aC, aD, T, n, o, k, p, q, aE, U, t, u, aF, aG, r int32
	var G, aH, aI, v int32
	var bL int64
	_, _ = aP, aY
	V = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	aK = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == V {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 122975
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, y+122397, b)
	a = m.M
b:
	ac = m.G1
	Fn7555(m, ac+105045, 48, ac+695)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		v = r
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aH {
		v = r
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aI
	if aI != 0 {
		v = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = r
	goto c
e:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		r = u
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		r = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	r = u
	goto d
a:
	Fn7534(m, p)
	a = m.M
	Fn7534(m, o)
	a = m.M
	Fn7534(m, n)
	a = m.M
	aE = m.G1
	Fn7555(m, aE+105045, q, aE+695)
	a = m.M
	U = 0
	if k == U {
		r = U
		goto d
	}
	t = k
	u = U
	goto e
k:
	aZ = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[161])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ae == 0 {
		goto v
	}
	a1 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, h, ad)
	a = m.M
	i = a1
w:
	s = 52
	af = 0
	if i != 0 {
		goto x
	}
	ag = 0
	n = ag
	o = ag
	k = g
	p = af
	q = s
	goto a
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ab != 0 {
		g = ab
		goto k
	}
	z = 0
	n = z
	o = z
	k = z
	p = z
	q = 51
	goto a
z:
	if l == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
f:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[160])))
	aS = m.Env.PyObject_GetOptionalAttr(m, h, aR, b+64)
	a = m.M
	if aS != 0 {
		goto y
	}
	aT = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Y {
		goto A
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y + 1
A:
	aV = m.G5
	g = aV
	goto k
i:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	h = x
	goto f
j:
	aL = m.G1
	aM = Fn7665(m, l3, l1+l2<<2, b+64, b+60, l2, H, aL+106022)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aM < 0 {
		goto z
	}
	if l2 != 0 {
		h = l
		goto f
	}
	if l != 0 {
		h = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122975
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+122397, b+32)
	a = m.M
	goto b
t:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto j
v:
	a2 = m.Env.PyObject_GetAttr(m, h, ad)
	a = m.M
	i = a2
	goto w
x:
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[162])))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ai == 0 {
		goto D
	}
	a5 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, i, ah)
	a = m.M
	c = a5
E:
	if c != 0 {
		goto F
	}
	aj = 0
	n = aj
	o = aj
	k = g
	p = i
	q = s
	goto a
D:
	a6 = m.Env.PyObject_GetAttr(m, i, ah)
	a = m.M
	c = a6
	goto E
F:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G17
	if J != a7 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am <= 1073741823 {
		goto H
	}
	e = c
g:
	bk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[164])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aq == 0 {
		goto I
	}
	bm = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, h, ap)
	a = m.M
	d = bm
J:
	if d != 0 {
		goto K
	}
	T = 0
m:
	n = T
	o = 0
	k = g
	p = e
	q = s
	goto a
n:
	if 1073741823 < K {
		e = B
		goto g
	}
	ao = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		e = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = B
	goto g
G:
	a8 = m.G36
	if J != a8 {
		goto L
	}
	a9 = m.G36
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	A = bb
o:
	if A != 0 {
		goto M
	}
	n = 0
	o = c
	k = g
	p = af
	q = s
	goto a
H:
	an = am + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	B = c
	K = an
	goto n
L:
	bc = m.G35
	if J == bc {
		bd = m.G35
		be = *(*int32)(unsafe.Add(a, uint32(bd)+44))
		bf = m.T0[be].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		A = bf
		goto o
	}
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[163])))
	bi = m.Env.PyObject_Format(m, c, bh)
	a = m.M
	A = bi
	goto o
M:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	B = A
	K = bj
	goto n
I:
	bn = m.Env.PyObject_GetAttr(m, h, ap)
	a = m.M
	d = bn
	goto J
K:
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G17
	if L != bo {
		goto N
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar <= 1073741823 {
		goto O
	}
	f = d
h:
	bB = m.G1
	E = m.Env.PyObject_Repr(m, g)
	a = m.M
	if E == 0 {
		T = f
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[163])))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bE = m.G17
	if bD == bE {
		j = E
		goto P
	}
	au = Fn7666(m, E, bC)
	a = m.M
	if au == 0 {
		T = f
		goto m
	}
	j = au
P:
	O = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = 25
	Q = 31
	R = 2
	S = 7
	ax = *(*int32)(unsafe.Add(a, uint32(j)+16))
	F = Fn7667(m, b+64, 6, bI+bJ+bK+19, aw<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(aw)>>(uint(R)%32))&S|(av<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(av)>>(uint(R)%32))&S)|(ax<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(ax)>>(uint(R)%32))&S))
	a = m.M
	if F != 0 {
		goto Q
	}
	n = f
	o = j
	k = g
	p = e
	q = s
	goto a
p:
	if 1073741823 < N {
		f = D
		goto h
	}
	at = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		f = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = D
	goto h
N:
	bp = m.G36
	if L != bp {
		goto R
	}
	bq = m.G36
	br = *(*int32)(unsafe.Add(a, uint32(bq)+44))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = bs
q:
	if C != 0 {
		goto S
	}
	n = 0
	o = d
	k = g
	p = e
	q = s
	goto a
O:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	D = d
	N = as
	goto p
R:
	bt = m.G35
	if L == bt {
		bu = m.G35
		bv = *(*int32)(unsafe.Add(a, uint32(bu)+44))
		bw = m.T0[bv].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = bw
		goto q
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[163])))
	bz = m.Env.PyObject_Format(m, d, by)
	a = m.M
	C = bz
	goto q
S:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	D = C
	N = bA
	goto p
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		t = g
		u = F
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		t = g
		u = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = g
	u = F
	goto e
}
func Fn9119(m *base.Module, l0 int32) {
	a := m.M
	var aS, aT, aU, aV, aW, aX, aY, b, H, I, c, J, K, d, L, N int32
	var e, O, P, f, Q, R, g, S, T, h, U, V, i, W, X, j int32
	var Y, Z, k, aa, ab, l, ac, ad, n, ae, af, o, ag, ah, p, ai int32
	var aj, q, ak, al, r, am, an, s, ao, ap, t, aq, ar, u, as, at int32
	var v, au, av, w, aw, ax, x, ay, az, y, aA, aB, z, aC, aD, A int32
	var aE, aF, B, aG, aH, C, aI, aJ, D, aK, aL, E, aM, aN, F, aO int32
	var aP, aZ, aQ, G, a0, aR, a1 int32
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+196))
	if aT == 0 {
		goto a
	}
	aU = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aU != 0 {
		goto a
	}
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if aX != aV+5565 {
		goto a
	}
	aY = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aY != 0 {
		goto F
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	aZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[168])))
	if 7 < G {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if a0 != 136 {
		goto G
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[168]))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(aR+952004+G<<2)+uint32(_consts[169]))) = l0
	return
F:
	return
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(aQ)+160))
	m.T0[a1].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto F
}
func Fn9184(m *base.Module, l0 int32) {
	a := m.M
	var aS, aT, aU, aV, aW, aX, aY, b, H, I, c, J, K, d, L, N int32
	var e, O, P, f, Q, R, g, S, T, h, U, V, i, W, X, j int32
	var Y, Z, k, aa, ab, l, ac, ad, n, ae, af, o, ag, ah, p, ai int32
	var aj, q, ak, al, r, am, an, s, ao, ap, t, aq, ar, u, as, at int32
	var v, au, av, w, aw, ax, x, ay, az, y, aA, aB, z, aC, aD, A int32
	var aE, aF, B, aG, aH, C, aI, aJ, D, aK, aL, E, aM, aN, F, aO int32
	var aP, aZ, aQ, G, a0, aR, a1 int32
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+196))
	if aT == 0 {
		goto a
	}
	aU = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aU != 0 {
		goto a
	}
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+24))
	if aX != aV+5591 {
		goto a
	}
	aY = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aY != 0 {
		goto F
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aK {
		goto C
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aL
	if aL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	aZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[170])))
	if 7 < G {
		goto G
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if a0 != 132 {
		goto G
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[170]))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(aR+952004+G<<2)+uint32(_consts[171]))) = l0
	return
F:
	return
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(aQ)+160))
	m.T0[a1].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto F
}
func Fn9373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aH, b, aI, A, B, K, C, aJ, aK, h, s, aL, aM, aN, t int32
	var L, f, aO, N, aP, O, aQ, u, aR, aS, aT, P, Q, aU, i, R int32
	var S, aV, T, U, V, W, aW, D, aX, l, X, Y, aY, aZ, a0, Z int32
	var c, a1, aa, a2, ab, a3, a4, d, v, ac, a5, a6, E, F, ad, ae int32
	var af, ag, n, j, ah, ai, G, o, aj, ak, al, am, a7, an, a8, ao int32
	var a9, ba, g, ap, w, aq, H, bb, bc, x, bd, be, p, I, ar, as int32
	var q, at, au, av, aw, ax, ay, az, aA, k, aB, aC, y, aD, e, z int32
	var aE, aF, aG, r int32
	var bf int64
	_, _ = aN, aT
	J = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aI = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == J {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 90640
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, u+122397, b)
	a = m.M
a:
	aG = m.G1
	Fn8947(m, aG+90606, 858, aG+918)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	if i != 0 {
		goto w
	}
	y = 867
f:
	aD = m.G1
	Fn8947(m, aD+90606, y, aD+918)
	a = m.M
x:
	e = 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = e
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		r = e
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		r = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = e
	goto c
y:
	aU = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	i = aU
	goto k
z:
	if h == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
g:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[173])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto y
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	i = aQ
	goto k
i:
	if l2 != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	f = t
	goto g
j:
	C = 0
	aJ = m.G1
	aK = Fn9245(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aJ+90640, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < C {
		goto z
	}
	if l2 != 0 {
		f = h
		goto g
	}
	if h != 0 {
		f = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 90640
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+122397, b+32)
	a = m.M
	goto a
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
w:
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
	aV = m.G5
	if i != aV {
		goto C
	}
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		e = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	e = V
	goto b
C:
	W = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	D = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[175])))
	aX = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aW, D, aX)
	a = m.M
	if l == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		c = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	c = l
m:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[176])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ab == 0 {
		goto E
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a3
F:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto G
	}
	if 1073741823 < v {
		goto n
	}
	ac = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = m.G43
	if a5 == a6 {
		goto H
	}
	n = d
	j = 0
	ah = b + 60
	ai = -2147483648
I:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	o = Fn8957(m, n, ah, ai, G)
	a = m.M
	if j == G {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if o != 0 {
		goto J
	}
	y = 869
	goto f
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto p
	}
	aY = m.G11
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_GivenExceptionMatches(m, Y, aZ)
	a = m.M
	if a0 != 0 {
		goto K
	}
	y = 869
	goto f
p:
	Z = Fn8967(m, D)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	y = 869
	goto f
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
E:
	a4 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a4
	goto F
d:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		e = k
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = k
	goto b
G:
	if 1073741823 < v {
		goto q
	}
	az = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aA = m.G1
	Fn8947(m, aA+90606, 869, aA+918)
	a = m.M
	goto x
H:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
L:
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
M:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	n = E
	j = F
	ah = b + 56
	ai = 1
	goto I
J:
	a7 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[173])))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ao == 0 {
		goto N
	}
	a9 = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	g = a9
O:
	if g != 0 {
		goto P
	}
	q = 870
e:
	at = m.G1
	Fn8947(m, at+90606, q, at+918)
	a = m.M
	k = 0
	goto d
N:
	ba = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	g = ba
	goto O
Q:
	if 1073741823 < w {
		goto s
	}
	ax = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ay = m.G1
	Fn8947(m, ay+90606, 870, ay+918)
	a = m.M
	k = 0
	goto d
R:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		k = au
		goto d
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	k = aw
	goto d
P:
	ap = Fn9261(m, o, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap < 0 {
		goto Q
	}
	if 1073741823 < w {
		goto t
	}
	aq = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if ap == 0 {
		goto R
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	x = 871
	bd = m.G6
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	p = Fn8957(m, be, b+60, -2147483647, H)
	a = m.M
	if p == H {
		q = x
		goto e
	}
	I = 0
	Fn8996(m, p, I, I, I)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		q = x
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		q = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = x
	goto e
}
func Fn9406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, y, aS, z, A, Q, B, R, C, S, D, T, E, aT, aU int32
	var U, aV, V, aW, W, f, aX, F, aY, G, aZ, k, X, H, I, Y int32
	var J, Z, K, aa, a0, ab, a1, ac, g, a2, ad, ae, a3, a4, a5, d int32
	var af, l, L, N, O, ag, a6, ah, ai, n, a7, a8, aj, ak, al, am int32
	var c, an, ao, ap, aq, a9, h, ba, bb, bc, bd, be, o, ar, as, i int32
	var at, au, av, aw, ax, ay, e, p, az, aA, q, aB, aC, r, aD, aE int32
	var s, aF, aG, P, t, bf, bg, bh, u, aH, aI, v, aJ, aK, w, aL int32
	var aM, x, aN, aO, aP, j int32
	var aQ, bi, bj int64
	_, _, _, _ = a2, a5, a7, bh
	aR = m.G0
	b = aR - 112
	m.G0 = b
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	y = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	bi = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58623
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30144
	a2 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ad = g + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 3 {
		goto z
	}
	ae = 4
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, g+122397, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aP = m.G1
	Fn8947(m, aP+58589, 1017, aP+918)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 58623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, t+122397, b+32)
	a = m.M
	goto e
a:
	af = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[181])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[182])))
	if ag < 1 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if a6 != 92 {
		goto s
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[182]))) = ai
	n = *(*int32)(unsafe.Add(a, uint32(ah+952004+ai<<2)+uint32(_consts[188])))
	base.MemoryFill(m, n, int32(0), int32(92))
	a7 = m.Env.PyObject_Init(m, n, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
B:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = O
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
F:
	a9 = m.G2
	h = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	be = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	o = Fn9271(m, ba, a9+5619, bb, c, bc, bd, be)
	a = m.M
	if o == 0 {
		i = c
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		e = o
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as == 0 {
		ax = c
		ay = o
		goto t
	}
	e = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto m
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		j = e
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		j = e
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = e
	goto c
n:
	switch l2 + -3 {
	case 0:
		H = 0
		goto u
	case 1:
		goto G
	default:
		goto w
	}
o:
	E = 0
	aT = m.G1
	aU = Fn9245(m, l3, l1+l2<<2, b+64, E, b+96, l2, z, aT+58623, E)
	a = m.M
	if aU < E {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		f = U
		goto H
	}
	aV = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < V {
		goto I
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	f = W
H:
	if 2 < uint32(l2) {
		d = f
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aX != 0 {
		goto J
	}
	P = l2
	goto i
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto q
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto r
J:
	F = l2 + 1
	if F == 3 {
		d = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if aY == 0 {
		P = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		d = f
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if aZ == 0 {
		P = G
		goto i
	}
	d = f
	goto a
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		d = H
		goto a
	}
	a0 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ab {
		goto R
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ab + 1
R:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	d = ac
	goto a
G:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	H = k
	goto u
x:
	ad = g + 7131
	goto y
z:
	ae = 3
	goto A
t:
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	e = ay
	goto d
j:
	at = m.G1
	Fn8947(m, at+58589, 1017, at+918)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		e = 0
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	aw = 0
	if av != 0 {
		e = aw
		goto d
	}
	ax = i
	ay = aw
	goto t
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+152))
	aj = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if aj != 0 {
		c = aj
		goto B
	}
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		i = ak
		goto j
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	i = am
	goto j
}
func Fn9464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, K, aN, p, L, z, N, A, O, B, aO, aP, C, P, D int32
	var Q, q, aQ, aR, aS, E, aT, aU, R, F, G, S, aV, T, U, H int32
	var g, h, aW, aX, aY, aZ, V, a0, W, i, I, a1, X, a2, a3, d int32
	var a4, a5, a6, a7, Y, Z, aa, ab, a8, ac, a9, ad, ba, bb, c, ae int32
	var af, bc, bd, j, J, ag, ah, ai, be, bf, bg, bh, bi, bj, bk, bl int32
	var aj, ak, bm, k, e, al, am, bn, an, bo, ao, bp, bq, ap, r, aq int32
	var ar, as, at, au, av, s, t, aw, ax, ay, az, f, aA, l, u, aB int32
	var aC, v, aD, aE, n, w, br, bs, bt, x, aF, aG, y, aH, aI, aJ int32
	var o int32
	var bu, bv, bw, aK, aL int64
	var bx float64
	_, _ = aS, bt
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 88976
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+122397, b)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aJ = m.G1
	Fn8947(m, aJ+88942, 1985, aJ+918)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 88976
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30144
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+122397, b+32)
	a = m.M
	goto d
x:
	n = g + 2
	goto b
y:
	n = g + 3
	goto b
g:
	a0 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[191])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if X == 0 {
		goto z
	}
	a2 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, I, W)
	a = m.M
	d = a2
A:
	if d != 0 {
		goto B
	}
	f = 1987
a:
	aA = m.G1
	Fn8947(m, aA+88942, f, aA+918)
	a = m.M
	l = 0
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		o = l
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		o = l
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		o = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = l
	goto f
n:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto C
	}
	F = l2
	G = b + 72 + l2<<2
	S = R
D:
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if aV == 0 {
		n = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto D
	}
	H = T
C:
	if uint32(l2+1) < 3 {
		goto g
	}
	g = H
	h = b + 72 + H<<2
E:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if aW == 0 {
		n = g
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aX != 0 {
		goto F
	}
	n = g + 1
	goto b
u:
	E = 0
	aT = m.G1
	aU = Fn9245(m, l3, L, b+56, E, b+72, l2, p, aT+88976, E)
	a = m.M
	if aU < E {
		goto d
	}
	goto n
k:
	if l2 != 2 {
		goto w
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto g
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aO = m.G1
	aP = Fn9245(m, l3, L, b+56, B, b+72, l2, p, aO+88976, B)
	a = m.M
	if aP < B {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto n
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
F:
	aY = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aY == 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aZ == 0 {
		goto y
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto E
	}
	goto g
z:
	a3 = m.Env.PyObject_GetAttr(m, I, W)
	a = m.M
	d = a3
	goto A
B:
	a4 = m.G31
	if d == a4 {
		goto o
	}
	a5 = m.G30
	if d == a5 {
		goto o
	}
	a6 = m.G5
	if d != a6 {
		goto K
	}
o:
	a7 = m.G31
	Z = base.B2i32(d == a7)
L:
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
	if Z == 0 {
		goto j
	}
	a8 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[192])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ad == 0 {
		goto M
	}
	ba = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, i, ac)
	a = m.M
	c = ba
N:
	ae = 1988
	if c == 0 {
		f = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G36
	bd = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[193])))
	if af != bc {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J&1 == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	e = j
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bn = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[192])))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ao == 0 {
		goto Q
	}
	bp = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, i, an, e)
	a = m.M
	ap = bp
R:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap < 0 {
		goto S
	}
	if 1073741823 < r {
		goto j
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		l = ar
		goto m
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	l = at
	goto m
s:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	f = az
	goto a
t:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		f = t
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		f = t
		goto a
	}
	ay = s
	az = t
	goto s
K:
	Y = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= Y {
		Z = Y
		goto L
	}
	s = d
	t = 1987
	goto t
S:
	if 1073741823 < r {
		f = ae
		goto a
	}
	au = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	av = 1988
	if au != 0 {
		f = av
		goto a
	}
	ay = e
	az = av
	goto s
M:
	bb = m.Env.PyObject_GetAttr(m, i, ac)
	a = m.M
	c = bb
	goto N
c:
	if k != 0 {
		e = k
		goto q
	}
	s = c
	t = 1988
	goto t
T:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah != 0 {
		goto U
	}
	ak = aj
V:
	bm = m.Env.PyLong_FromLong(m, ak+1)
	a = m.M
	k = bm
	goto c
O:
	bj = m.G35
	if af != bj {
		goto W
	}
	bx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bk = m.Env.PyFloat_FromDouble(m, base.F64_add(bx, float64(1)))
	a = m.M
	k = bk
	goto c
P:
	ah = J & 2
	ai = int32(uint32(J) >> 3)
	if ai == 1 {
		goto T
	}
	if ai != 2 {
		goto X
	}
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aK = bv<<30 | bw
	if ah != 0 {
		goto Y
	}
	aL = aK
Z:
	be = m.Env.PyLong_FromLongLong(m, aL+1)
	a = m.M
	k = be
	goto c
X:
	bf = m.G36
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+48))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, c, j)
	a = m.M
	k = bi
	goto c
Y:
	aL = 0 - aK
	goto Z
W:
	bl = m.Env.PyNumber_InPlaceAdd(m, c, j)
	a = m.M
	k = bl
	goto c
U:
	ak = 0 - aj
	goto V
Q:
	bq = m.Env.PyObject_SetAttr(m, i, an, e)
	a = m.M
	ap = bq
	goto R
}
func Fn9895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, r, G, aN, z, aO, s, H, I, aP, aQ, aR, J, j, aS, K int32
	var aT, L, aU, aV, k, w, N, O, aW, P, aX, Q, aY, aZ, b, R int32
	var S, a0, a1, a2, a3, T, U, o, V, W, a4, A, a5, t, X, Y int32
	var a6, a7, a8, Z, l, a9, aa, ba, ab, bb, bc, n, ac, ad, bd, ae int32
	var be, af, bf, bg, e, ag, ah, bh, bi, bj, bk, ai, aj, ak, al, am int32
	var an, ao, ap, bl, B, bm, u, aq, ar, bn, bo, bp, as, x, C, at int32
	var au, h, bq, av, br, aw, bs, bt, f, y, ax, ay, az, bu, bv, i int32
	var aA, D, aB, aC, aD, bw, bx, by, bz, aE, p, q, aF, aG, E, aH int32
	var c, aI, aJ, aK, aL, bA, bB, g, v, F, d int32
	aM = m.G0
	r = aM - 16
	m.G0 = r
	G = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[194])))
	z = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[195])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if s == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		j = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	j = s
f:
	aS = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[196])))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if L == 0 {
		goto y
	}
	aU = m.T0[L].(func(*base.Module, int32, int32) int32)(m, j, K)
	a = m.M
	k = aU
z:
	w = 12
	if k == 0 {
		p = j
		q = w
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aW = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[197])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Q == 0 {
		goto A
	}
	aY = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, k, P)
	a = m.M
	b = aY
B:
	if b == 0 {
		x = k
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	a0 = m.G31
	if b == a0 {
		goto j
	}
	a1 = m.G30
	if b == a1 {
		goto j
	}
	a2 = m.G5
	if b != a2 {
		goto C
	}
j:
	a3 = m.G31
	U = base.B2i32(b == a3)
D:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 0 {
		goto E
	}
	if 1073741823 < o {
		goto k
	}
	V = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	W = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[194])))
	A = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[195])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, a4, A, a5)
	a = m.M
	if t == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		l = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
	l = t
l:
	a9 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[196])))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ab == 0 {
		goto G
	}
	bb = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l, aa)
	a = m.M
	n = bb
H:
	if n == 0 {
		p = l
		q = w
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	bd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[198])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+4))
	af = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if af == 0 {
		goto I
	}
	bf = m.T0[af].(func(*base.Module, int32, int32) int32)(m, n, ae)
	a = m.M
	e = bf
J:
	if e == 0 {
		x = n
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	bh = m.G31
	if e == bh {
		goto o
	}
	bi = m.G30
	if e == bi {
		goto o
	}
	bj = m.G5
	if e != bj {
		goto K
	}
o:
	bk = m.G31
	aj = base.B2i32(e == bk)
L:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if aj == 0 {
		goto M
	}
	am = m.G30
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		d = am
		goto b
	}
	ao = m.G30
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	d = ao
b:
	m.G0 = r + 16
	return d
q:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bA = m.G30
	bB = m.G31
	if aJ != 0 {
		goto N
	}
	g = bA
O:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		d = g
		goto b
	}
	F = v + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if v == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 2
	if 1073741821 < v {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
	goto b
a:
	aI = m.G1
	Fn9856(m, aI+81931, c, aI+1890)
	a = m.M
	d = 0
	goto b
x:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto s
	}
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, I, aQ)
	a = m.M
	if aR != 0 {
		goto P
	}
	c = 12
	goto a
s:
	J = Fn9862(m, z)
	a = m.M
	if J != 0 {
		j = J
		goto f
	}
	c = 12
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
y:
	aV = m.Env.PyObject_GetAttr(m, j, K)
	a = m.M
	k = aV
	goto z
Q:
	E = 13
	if 1073741823 < y {
		c = E
		goto a
	}
	aH = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = E
	goto a
c:
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		c = q
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = q
	goto a
A:
	aZ = m.Env.PyObject_GetAttr(m, k, P)
	a = m.M
	b = aZ
	goto B
d:
	bq = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[199])))
	br = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aw == 0 {
		goto R
	}
	bs = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, h, av)
	a = m.M
	f = bs
S:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto Q
	}
	if 1073741823 < y {
		goto t
	}
	ax = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ay + 1
T:
	az = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = f
	i = m.Env.PyObject_VectorcallMethod(m, bv, r+8, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto e
	}
	D = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		aC = D
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB
U:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if i != 0 {
		goto V
	}
	c = 13
	goto a
h:
	C = 12
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		c = C
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = C
	goto a
C:
	T = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if T < 0 {
		p = b
		q = w
		goto c
	}
	U = T
	goto D
E:
	if 1073741823 < o {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
	if o == 1073741823 {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		d = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = b
	goto b
F:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto u
	}
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, Y, a7)
	a = m.M
	if a8 != 0 {
		goto W
	}
	c = 12
	goto a
u:
	Z = Fn9862(m, A)
	a = m.M
	if Z != 0 {
		l = Z
		goto l
	}
	c = 12
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
G:
	bc = m.Env.PyObject_GetAttr(m, l, aa)
	a = m.M
	n = bc
	goto H
I:
	bg = m.Env.PyObject_GetAttr(m, n, ae)
	a = m.M
	e = bg
	goto J
K:
	ai = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ai < 0 {
		p = e
		q = w
		goto c
	}
	aj = ai
	goto L
M:
	ap = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[194])))
	B = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[202])))
	bm = *(*int32)(unsafe.Add(a, uint32(B)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bl, B, bm)
	a = m.M
	if u == 0 {
		goto X
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		h = u
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
	h = u
	goto d
X:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ar, bo)
	a = m.M
	if bp != 0 {
		goto Y
	}
	c = 13
	goto a
v:
	as = Fn9862(m, B)
	a = m.M
	if as != 0 {
		h = as
		goto d
	}
	c = 13
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
R:
	bt = m.Env.PyObject_GetAttr(m, h, av)
	a = m.M
	f = bt
	goto S
V:
	bw = m.G31
	if i == bw {
		goto w
	}
	bx = m.G30
	if i == bx {
		goto w
	}
	by = m.G5
	if i != by {
		goto Z
	}
w:
	bz = m.G31
	aJ = base.B2i32(i == bz)
	goto q
Z:
	aE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aE {
		aJ = aE
		goto q
	}
	p = i
	q = 13
	goto c
N:
	g = bB
	goto O
}
func Fn9982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aF, b, K, o, L, w, N, x, O, y, P, aG, aH, z, Q int32
	var A, R, B, S, p, aI, aJ, aK, aL, aM, T, U, C, D, aN, E int32
	var F, g, h, aO, aP, aQ, aR, V, i, k, d, e, aS, aT, aU, W int32
	var X, Y, q, G, aV, aW, aX, Z, aa, aY, aZ, c, ab, ac, ad, a0 int32
	var a1, r, ae, H, af, ag, ah, ai, aj, a2, ak, a3, al, a4, a5, am int32
	var an, ao, ap, aq, ar, I, j, as, at, f, au, av, aw, ax, l, s int32
	var a6, a7, a8, t, ay, az, u, aA, aB, v, aC, aD, aE, n int32
	var a9, ba int64
	_, _ = aK, a8
	J = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	if l3 == J {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, p+122397, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aE = m.G1
	Fn9935(m, aE+99365, 53, aE+1254)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30144
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+122397, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
y:
	l = l2 + D
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	aS = m.G1
	aT = m.G6
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.Env.PyErr_SetString(m, aU, aS+54429)
	a = m.M
o:
	ar = m.G1
	Fn9935(m, ar+99365, 54, ar+1254)
	a = m.M
	I = 0
	if d == I {
		f = I
		goto h
	}
	j = I
i:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		f = j
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		f = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
h:
	if k == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if i == 0 {
		n = f
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		n = f
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = f
	goto d
p:
	T = 3
	U = l2 & T
	if U == T {
		F = l2
		goto A
	}
	C = b + 80 + l2<<2
	D = 0
B:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		goto y
	}
	E = D + 1
	if U^E != 3 {
		C = C + 4
		D = E
		goto B
	}
	F = l2 + E
A:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + F<<2
	h = F
C:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if aO == 0 {
		l = h
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aP != 0 {
		goto D
	}
	l = h + 1
	goto a
t:
	aL = m.G1
	aM = Fn9976(m, l3, L, b+64, b+80, l2, o, aL+102489)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto p
l:
	if l2 != 3 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	aG = m.G1
	aH = Fn9976(m, l3, L, b+64, b+80, l2, o, aG+102489)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aR == 0 {
		goto x
	}
	V = h + 4
	if V != 3 {
		g = g + 16
		h = V
		goto C
	}
	goto e
z:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	X = b + 68
	Y = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[205])))
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[206])))
	if G != aV {
		goto L
	}
	Z = 24
M:
	aa = *(*int32)(unsafe.Add(a, uint32(q+Z)))
	if aa == 0 {
		goto q
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, X, -2147483646, 0)
	a = m.M
	c = aY
N:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a1, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto k
	}
	H = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ag = H
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto k
	}
	ag = af
P:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if r == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	a2 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[208])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if al == 0 {
		goto Q
	}
	a4 = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, d, ak, i)
	a = m.M
	am = a4
R:
	if -1 < am {
		goto S
	}
	an = m.G1
	Fn9935(m, an+99365, 55, an+1254)
	a = m.M
	j = 0
	goto i
q:
	aZ = m.Env.PyObject_VectorcallDict(m, q, X, int32(-2147483646), int32(0))
	a = m.M
	c = aZ
	goto N
L:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if aW&8 == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)+28))
	Z = aX
	goto M
Q:
	a5 = m.Env.PyObject_SetAttr(m, d, ak, i)
	a = m.M
	am = a5
	goto R
S:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		j = ao
		goto i
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	j = aq
	goto i
}
func Fn10243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aJ, b, aK, B, C, L, aL, aM, j, v, aN, aO, aP, w, N int32
	var f, aQ, O, aR, P, aS, x, aT, aU, aV, Q, R, aW, d, D, E int32
	var aX, S, aY, T, aZ, a0, a1, a2, U, a3, a4, a5, V, W, c, X int32
	var Y, a6, a7, a8, a9, Z, aa, ab, k, ac, ba, ad, bb, ae, bc, bd int32
	var g, F, G, H, y, af, be, ag, ah, n, bf, bg, ai, aj, ak, al int32
	var h, am, an, bh, r, bi, bj, bk, bl, bm, e, ao, ap, aq, ar, bn int32
	var bo, I, as, bp, bq, br, bs, at, s, au, av, aw, ax, bt, ay, bu int32
	var i, az, aA, t, J, l, aB, aC, o, p, q, aD, aE, z, A, aF int32
	var aG, aH, u int32
	var bv, aI int64
	var bw float64
	_, _, _, _ = aP, aV, bf, bu
	K = 0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	aK = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == K {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 89721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, x+122397, b)
	a = m.M
b:
	aH = m.G1
	Fn10022(m, aH+89697, 380, aH+1667)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
j:
	D = 383
	E = 0
	if d == E {
		aB = D
		goto k
	}
	aX = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[211])))
	aY = m.G31
	if d == S {
		c = aY
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G36
	if T != aZ {
		goto w
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	a1 = m.G30
	a2 = m.G31
	if a0&1 != 0 {
		goto x
	}
	U = a1
y:
	c = U
e:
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
	a6 = m.G31
	if c == a6 {
		goto m
	}
	a7 = m.G30
	if c == a7 {
		goto m
	}
	a8 = m.G5
	if c != a8 {
		goto z
	}
m:
	a9 = m.G31
	ab = base.B2i32(c == a9)
A:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 0 {
		goto B
	}
	if 1073741823 < k {
		goto n
	}
	ac = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ba = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[212])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ae == 0 {
		goto C
	}
	bc = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	g = bc
D:
	F = 384
	if g == 0 {
		aB = F
		goto k
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[213])))
	y = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[214])))
	af = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[215])))
	if af < 1 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if be != 20 {
		goto o
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[215]))) = ah
	n = *(*int32)(unsafe.Add(a, uint32(ag+961508+ah<<2)+1608))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(n))) = aI
	bf = m.Env.PyObject_Init(m, n, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	h = n
E:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
F:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
G:
	bh = m.G2
	r = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[218])))
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[219])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[220])))
	e = Fn10196(m, bi, bh+6236, bj, h, bk, bl, bm)
	a = m.M
	if e == 0 {
		s = h
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+60)))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bo)
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if bn == I {
		goto H
	}
	as = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[221])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G25
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if bq == bp {
		goto I
	}
	at = 61410
J:
	m.Env.PyErr_SetString(m, bs, as+at)
	a = m.M
	o = e
	p = I
	q = F
c:
	Fn9988(m, o)
	a = m.M
	Fn9988(m, p)
	a = m.M
	aD = m.G1
	Fn10022(m, aD+89697, q, aD+1667)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aE == 0 {
		u = E
		goto d
	}
	z = aE
	A = E
K:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		u = A
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		u = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = A
	goto d
L:
	aW = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	d = aW
	goto j
M:
	if j == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	aQ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[210])))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if P == 0 {
		goto L
	}
	aS = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	d = aS
	goto j
h:
	if l2 != 1 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	f = w
	goto g
i:
	aL = m.G1
	aM = Fn10194(m, l3, l1+l2<<2, b+64, b+76, l2, B, aL+89721)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM < 0 {
		goto M
	}
	if l2 != 0 {
		f = j
		goto g
	}
	if j != 0 {
		f = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 89721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+122397, b+32)
	a = m.M
	goto b
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto i
k:
	aC = 0
	o = aC
	p = aC
	q = aB
	goto c
w:
	a3 = m.G35
	if T != a3 {
		goto P
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a4 = m.G30
	a5 = m.G31
	if base.F64_eq(bw, float64(0)) != 0 {
		goto Q
	}
	V = a4
R:
	c = V
	goto e
x:
	U = a2
	goto y
P:
	W = m.Env.PyObject_RichCompare(m, d, S, int32(2))
	a = m.M
	if W != 0 {
		c = W
		goto e
	}
	o = d
	p = 0
	q = D
	goto c
Q:
	V = a5
	goto R
z:
	Z = 0
	aa = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa < Z {
		o = Z
		p = c
		q = D
		goto c
	}
	ab = aa
	goto A
a:
	z = f
	A = l
	goto K
r:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = J
	goto a
H:
	bt = m.G5
	ay = 0
	bu = Fn10041(m, e, bt, b+64, ay)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(ay)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i != 0 {
		goto S
	}
	o = e
	p = 0
	q = F
	goto c
f:
	au = 384
	av = m.G1
	Fn10022(m, av+32998, au, av+1667)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	o = 0
	p = g
	q = au
	goto c
o:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+152))
	ai = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if ai != 0 {
		h = ai
		goto E
	}
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		s = aj
		goto f
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	s = al
	goto f
B:
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		l = c
		goto a
	}
	J = c
	goto r
C:
	bd = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	g = bd
	goto D
I:
	at = 61438
	goto J
S:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		l = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	if t == 1073741823 {
		l = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		l = i
		goto a
	}
	J = i
	goto r
}
func Fn10573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, H, aH, p, I, y, J, z, K, aI, aJ, A, L, B, N int32
	var q, aK, aL, aM, aN, aO, O, C, D, P, aP, Q, R, E, g, h int32
	var aQ, aR, aS, aT, S, aU, e, aV, aW, T, f, U, V, W, X, aX int32
	var aY, c, Y, Z, aa, ab, ac, ad, aZ, a0, d, ae, af, r, a1, a2 int32
	var a3, a4, ag, ah, ai, aj, ak, a5, a6, a7, s, al, am, an, ao, k int32
	var ap, aq, ar, as, at, l, F, G, au, i, j, av, aw, t, ax, ay int32
	var u, az, aA, n, v, a8, a9, ba, w, aB, aC, x, aD, aE, aF, o int32
	var bb int64
	_, _ = aM, ba
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	I = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 5557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 30144
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+122397, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn10459(m, aF+5536, 71, aF+1733)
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 5557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 30144
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, v+122397, b+32)
	a = m.M
	goto c
z:
	n = g + 2
	goto a
A:
	n = g + 3
	goto a
f:
	aU = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aV = m.G30
	aW = m.G31
	T = base.B2i32(e == aW)
	f = 0
B:
	if T|(base.B2i32(e == aV)|base.B2i32(e == aU)) != 0 {
		V = T
		goto n
	}
	U = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= U {
		V = U
		goto n
	}
	F = f
	G = 73
o:
	au = m.G1
	Fn10459(m, au+5536, G, au+1733)
	a = m.M
	i = F
	j = 0
p:
	if i == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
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
q:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto C
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
D:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		n = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto D
	}
	E = Q
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 72 + E<<2
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		n = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto F
	}
	n = g + 1
	goto a
w:
	aN = m.G1
	aO = Fn10565(m, l3, I, b+56, b+72, l2, p, aN+5557)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto q
l:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aI = m.G1
	aJ = Fn10565(m, l3, I, b+56, b+72, l2, p, aI+5557)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto m
F:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto A
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto E
	}
	goto f
b:
	F = c
	G = l
	goto o
K:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		l = r
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		l = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = r
	goto b
g:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq <= 1073741823 {
		goto L
	}
	i = k
	j = ap
	goto p
M:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
N:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if s != 0 {
		goto O
	}
	l = 76
	goto b
n:
	if V == 0 {
		k = f
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
P:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aY, b+56, int32(-2147483647), X)
	a = m.M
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
		F = f
		G = 74
		goto o
	}
	if f == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
Q:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	r = 75
	if d == 0 {
		l = r
		goto b
	}
	a1 = m.G31
	if d == a1 {
		goto u
	}
	a2 = m.G30
	if d == a2 {
		goto u
	}
	a3 = m.G5
	if d != a3 {
		goto R
	}
u:
	a4 = m.G31
	ah = base.B2i32(d == a4)
S:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto v
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if ah != 0 {
		f = c
		goto B
	}
	goto M
R:
	ag = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ag < 0 {
		goto K
	}
	ah = ag
	goto S
O:
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		k = c
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		k = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = c
	goto g
L:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	i = k
	j = ar
	goto p
}
func Fn11203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aQ, b, I, w, x, J, y, K, z, L, aR, aS, N, aT, O int32
	var aU, P, A, Q, aV, R, aW, S, B, aX, k, aY, aZ, a0, l, T int32
	var U, n, V, W, o, X, C, D, E, Y, a1, Z, a2, aa, F, a3 int32
	var ab, a4, ac, f, p, a5, ad, e, a6, ae, a7, g, a8, af, ag, ah int32
	var a9, ba, bb, q, ai, aj, r, ak, al, am, bc, c, an, ao, bd, be int32
	var s, ap, G, aq, ar, as, at, au, bf, av, bg, aw, bh, bi, d, ax int32
	var ay, az, bj, bk, t, aA, H, aB, aC, aD, aE, aF, aG, aH, aI, u int32
	var aJ, h, aK, aL, aM, aN, v, aO, aP, i int32
	var bl, bm int64
	_, _, _ = a0, a8, bb
	j = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == j {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 22211
	a8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	af = g + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto z
	}
	ag = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto B
	}
	ah = g + 30144
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, g+122397, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	am = m.G1
	Fn11106(m, am+22053, 146, am+2201)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
n:
	an = 165
	if c == 0 {
		u = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto h
	}
	G = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ar = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq
E:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if s == 0 {
		u = an
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bf = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[229])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aw == 0 {
		goto F
	}
	bh = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	d = bh
G:
	ax = 166
	if d == 0 {
		u = ax
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
H:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto i
	}
	H = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		aC = H
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB
I:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if t == 0 {
		u = ax
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		h = aG
		goto q
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	h = aI
q:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		i = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		i = h
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = h
	goto b
J:
	bc = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = bc
	goto n
d:
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[229])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ae == 0 {
		goto J
	}
	a7 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a7
	goto n
j:
	switch l2 + -1 {
	case 0:
		C = 0
		D = j
		goto t
	case 1:
		W = j
		goto u
	case 2:
		goto K
	default:
		goto w
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	aR = m.G1
	aS = Fn11177(m, l3, l1+l2<<2, b+64, b+80, l2, w, aR+22211)
	a = m.M
	if aS < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		A = N
		goto L
	}
	aT = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < O {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = O + 1
M:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	A = P
L:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		B = Q
		goto N
	}
	aV = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < R {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	B = S
N:
	if l2 != 0 {
		f = A
		p = B
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		f = A
		p = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 22211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, k+122397, b+32)
	a = m.M
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		F = C
		goto T
	}
	a1 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Z {
		goto U
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = Z + 1
U:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	F = aa
T:
	if D != 0 {
		f = F
		p = D
		goto d
	}
	a3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ab {
		goto V
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ab + 1
V:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	f = F
	p = ac
	goto d
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	C = o
	D = W
	goto t
K:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	W = n
	goto u
x:
	af = g + 7131
	goto y
z:
	ag = 1
	goto A
B:
	ah = g + 122975
	goto C
c:
	aJ = m.G1
	Fn11106(m, aJ+22053, u, aJ+2201)
	a = m.M
	h = 0
	goto q
F:
	bi = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	d = bi
	goto G
}
func Fn11206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aQ, b, I, w, x, J, y, K, z, L, aR, aS, N, aT, O int32
	var aU, P, A, Q, aV, R, aW, S, B, aX, k, aY, aZ, a0, l, T int32
	var U, n, V, W, o, X, C, D, E, Y, a1, Z, a2, aa, F, a3 int32
	var ab, a4, ac, f, p, a5, ad, e, a6, ae, a7, g, a8, af, ag, ah int32
	var a9, ba, bb, q, ai, aj, r, ak, al, am, bc, c, an, ao, bd, be int32
	var s, ap, G, aq, ar, as, at, au, bf, av, bg, aw, bh, bi, d, ax int32
	var ay, az, bj, bk, t, aA, H, aB, aC, aD, aE, aF, aG, aH, aI, u int32
	var aJ, h, aK, aL, aM, aN, v, aO, aP, i int32
	var bl, bm int64
	_, _, _ = a0, a8, bb
	j = 0
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bm
	if l3 == j {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto e
	}
	if w == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 22509
	a8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto x
	}
	af = g + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto z
	}
	ag = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto B
	}
	ah = g + 30144
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, g+122397, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	am = m.G1
	Fn11106(m, am+22470, 176, am+2201)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
n:
	an = 195
	if c == 0 {
		u = an
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483645), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto h
	}
	G = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ar = G
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq
E:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if s == 0 {
		u = an
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bf = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[229])))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aw == 0 {
		goto F
	}
	bh = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	d = bh
G:
	ax = 196
	if d == 0 {
		u = ax
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + 1
H:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto i
	}
	H = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		aC = H
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB
I:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if t == 0 {
		u = ax
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		h = aG
		goto q
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	h = aI
q:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		i = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		i = h
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	i = h
	goto b
J:
	bc = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = bc
	goto n
d:
	a5 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[229])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ae == 0 {
		goto J
	}
	a7 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a7
	goto n
j:
	switch l2 + -1 {
	case 0:
		C = 0
		D = j
		goto t
	case 1:
		W = j
		goto u
	case 2:
		goto K
	default:
		goto w
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	aR = m.G1
	aS = Fn11177(m, l3, l1+l2<<2, b+64, b+80, l2, w, aR+22509)
	a = m.M
	if aS < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		A = N
		goto L
	}
	aT = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < O {
		goto M
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = O + 1
M:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	A = P
L:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		B = Q
		goto N
	}
	aV = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < R {
		goto O
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	B = S
N:
	if l2 != 0 {
		f = A
		p = B
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aX != 0 {
		f = A
		p = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 22509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122975
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, k+122397, b+32)
	a = m.M
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	if C != 0 {
		F = C
		goto T
	}
	a1 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Z {
		goto U
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = Z + 1
U:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	F = aa
T:
	if D != 0 {
		f = F
		p = D
		goto d
	}
	a3 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ab {
		goto V
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ab + 1
V:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	f = F
	p = ac
	goto d
u:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	C = o
	D = W
	goto t
K:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = V + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	W = n
	goto u
x:
	af = g + 7131
	goto y
z:
	ag = 1
	goto A
B:
	ah = g + 122975
	goto C
c:
	aJ = m.G1
	Fn11106(m, aJ+22470, u, aJ+2201)
	a = m.M
	h = 0
	goto q
F:
	bi = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	d = bi
	goto G
}
func Fn11656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aW, b, aX, J, K, T, L, aY, aZ, j, w, a0, a1, a2, x int32
	var U, i, a3, V, a4, W, a5, a6, y, a7, a8, a9, X, Y, ba, bb int32
	var Z, aa, bc, ab, bd, ac, be, bf, e, ad, bg, bh, ae, af, ag, ah int32
	var ai, z, bi, aj, bj, A, N, B, C, ak, D, d, s, g, f, bk int32
	var bl, al, bm, O, am, P, an, ao, Q, R, ap, aq, bn, bo, bp, ar int32
	var as, at, au, av, t, c, aw, ax, ay, az, bq, br, h, aA, aB, bs int32
	var bt, bu, bv, aC, aD, aE, aF, aG, aH, bw, bx, E, aI, aJ, aK, aL int32
	var F, u, G, H, aM, aN, k, l, n, aO, aP, o, p, aQ, q, r int32
	var aR, aS, I, aT, aU, aV, v int32
	var by int64
	_, _ = a2, a9
	S = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	aX = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == S {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 8820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 122975
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, y+122397, b)
	a = m.M
a:
	aV = m.G1
	Fn11527(m, aV+8755, 248, aV+1191)
	a = m.M
	v = 0
c:
	m.G0 = b + 64
	return v
n:
	aa = 0
	if aa <= Z {
		goto A
	}
	o = 249
	p = 0
b:
	aQ = m.G1
	Fn11527(m, aQ+8755, o, aQ+1191)
	a = m.M
	q = p
	r = aa
o:
	if q == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		v = r
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		v = r
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aU
	if aU != 0 {
		v = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	v = r
	goto c
B:
	ba = m.G31
	bb = m.Env.PyObject_SetAttr(m, i, V, ba)
	a = m.M
	Z = bb
	goto n
C:
	if j == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
g:
	a3 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[235])))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if W == 0 {
		goto B
	}
	a5 = m.G31
	a6 = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, i, V, a5)
	a = m.M
	Z = a6
	goto n
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	i = x
	goto g
m:
	L = 0
	aY = m.G1
	aZ = Fn11628(m, l3, l1+l2<<2, b+56, L, b+52, l2, J, aY+8820, L)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < L {
		goto C
	}
	if l2 != 0 {
		i = j
		goto g
	}
	if j != 0 {
		i = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122975
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+122397, b+32)
	a = m.M
	goto a
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = T + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto m
A:
	bc = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[236])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ac == 0 {
		goto F
	}
	be = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, i, ab)
	a = m.M
	e = be
G:
	if e != 0 {
		goto H
	}
	o = 251
	p = 0
	goto b
F:
	bf = m.Env.PyObject_GetAttr(m, i, ab)
	a = m.M
	e = bf
	goto G
H:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G20
	if ad == bg {
		goto I
	}
	bh = m.G21
	if ad != bh {
		goto J
	}
I:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae <= 1073741823 {
		goto K
	}
	D = 0
	d = e
	s = 0
h:
	g = D
	f = 0
d:
	if s != 0 {
		goto L
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = m.G20
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bk != bl {
		goto M
	}
	if al <= g {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bm+g<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if am < 1073741824 {
		ao = am
		Q = O
		goto p
	}
	R = O
q:
	t = g + 1
	c = R
N:
	if f == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
O:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, br, b+56, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if h != 0 {
		goto P
	}
	k = 252
	l = c
	n = d
j:
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		o = k
		p = l
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aP
	if aP != 0 {
		o = k
		p = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = k
	p = l
	goto b
k:
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if H == 0 {
		o = F
		p = G
		goto b
	}
	k = F
	l = G
	n = H
	goto j
t:
	if 1073741823 < N {
		D = A
		d = B
		s = C
		goto h
	}
	ak = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		D = A
		d = B
		s = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	D = A
	d = B
	s = C
	goto h
J:
	ah = 251
	ai = 0
	z = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if z != 0 {
		goto Q
	}
	F = ah
	u = e
	G = ai
	H = 0
	goto k
K:
	af = ae + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ag = 0
	A = ag
	N = af
	B = e
	C = ag
	goto t
Q:
	bi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+112))
	if aj == 0 {
		F = ah
		u = e
		G = ai
		H = z
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	A = -1
	N = bj
	B = z
	C = aj
	goto t
e:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		q = f
		r = at
		goto o
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	q = f
	r = av
	goto o
L:
	ap = m.T0[s].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ap != 0 {
		t = g
		c = ap
		goto N
	}
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto e
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = Fn11560(m, aq, bo)
	a = m.M
	if bp != 0 {
		goto R
	}
	k = 251
	l = f
	n = d
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
	R = Q
	goto q
M:
	if al <= g {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		R = P
		goto q
	}
	ao = an
	Q = P
	goto p
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
P:
	bs = m.G31
	if h == bs {
		goto v
	}
	bt = m.G30
	if h == bt {
		goto v
	}
	bu = m.G5
	if h != bu {
		goto S
	}
v:
	bv = m.G31
	aD = base.B2i32(h == bv)
T:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if aD != 0 {
		g = t
		f = c
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
U:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = m.Env.PyObject_VectorcallMethod(m, bx, b+56, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if E != 0 {
		goto V
	}
	k = 253
	l = c
	n = d
	goto j
S:
	aC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aC {
		aD = aC
		goto T
	}
	F = 252
	u = h
	G = c
	H = d
	goto k
V:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		g = t
		f = c
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		g = t
		f = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	g = t
	f = c
	goto d
}
func Fn11935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aB, b, aC, u, v, F, w, aD, aE, h, o, aF, aG, aH, p int32
	var G, c, aI, H, aJ, I, aK, q, aL, aM, aN, J, K, aO, g, aP int32
	var aQ, aR, aS, L, N, O, P, aT, aU, x, aV, aW, aX, Q, aY, R int32
	var aZ, a0, i, a1, a2, S, T, U, a3, a4, y, a5, V, a6, W, a7 int32
	var a8, d, X, a9, ba, Y, z, bb, Z, aa, bc, bd, be, bf, bg, bh int32
	var bi, bj, ab, ac, bk, e, ad, ae, bl, af, bm, ag, bn, bo, ah, r int32
	var ai, aj, bp, bq, j, ak, br, bs, al, am, an, ao, ap, aq, A, B int32
	var k, l, ar, as, C, at, f, au, D, av, s, t, aw, ax, ay, n int32
	var bt, bu, bv, az, aA int64
	var bw float64
	_, _ = aH, aN
	E = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aC = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bt
	if l3 == E {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 94932
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122975
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+122397, b)
	a = m.M
b:
	ay = m.G1
	Fn11698(m, ay+94897, 604, ay+1643)
	a = m.M
	n = 0
d:
	m.G0 = b + 64
	return n
i:
	if g != 0 {
		goto u
	}
	f = 605
a:
	au = m.G1
	Fn11698(m, au+94897, f, au+1643)
	a = m.M
	D = 0
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av == D {
		n = D
		goto d
	}
	s = av
	t = D
v:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		n = t
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		n = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = t
	goto d
w:
	aO = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	g = aO
	goto i
x:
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
e:
	aI = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[240])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if I == 0 {
		goto w
	}
	aK = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	g = aK
	goto i
g:
	if l2 != 1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto e
h:
	w = 0
	aD = m.G1
	aE = Fn11866(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, aD+94932, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < w {
		goto x
	}
	if l2 != 0 {
		c = h
		goto e
	}
	if h != 0 {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 94932
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+122397, b+32)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto h
u:
	aP = m.G31
	if g == aP {
		goto j
	}
	aQ = m.G30
	if g == aQ {
		goto j
	}
	aR = m.G5
	if g != aR {
		goto A
	}
j:
	aS = m.G31
	N = base.B2i32(g == aS)
B:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if N != 0 {
		goto C
	}
	aT = m.G22
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	x = 0
	Fn11732(m, aU, x, x, x)
	a = m.M
	f = 606
	goto a
D:
	C = 608
	if 1073741823 < r {
		f = C
		goto a
	}
	at = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		f = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = C
	goto a
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		f = k
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	f = k
	goto a
l:
	if B == 0 {
		f = A
		goto a
	}
	k = A
	l = B
	goto f
A:
	L = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= L {
		N = L
		goto B
	}
	A = 605
	B = g
	goto l
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[241])))
	if aW == 0 {
		goto m
	}
	aX = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[240])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if R == 0 {
		goto E
	}
	aZ = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	i = aZ
F:
	if i != 0 {
		goto G
	}
	f = 607
	goto a
m:
	a5 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[240])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if W == 0 {
		goto H
	}
	a7 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = a7
I:
	if d != 0 {
		goto J
	}
	f = 608
	goto a
E:
	a0 = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	i = a0
	goto F
G:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[245])))
	S = Fn11898(m, i, a2)
	a = m.M
	if !(0 <= S) {
		k = 607
		l = i
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if S != 0 {
		goto m
	}
	a3 = m.G23
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	y = 0
	Fn11732(m, a4, y, y, y)
	a = m.M
	f = 607
	goto a
H:
	a8 = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = a8
	goto I
J:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G36
	ba = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[242])))
	if X != a9 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z&1 == 0 {
		goto L
	}
	bb = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	e = bb
c:
	if e != 0 {
		goto M
	}
	k = 608
	l = d
	goto f
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		goto O
	}
	ac = ab
P:
	bk = m.Env.PyLong_FromLong(m, ac+-1)
	a = m.M
	e = bk
	goto c
K:
	bh = m.G35
	if X != bh {
		goto Q
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bi = m.Env.PyFloat_FromDouble(m, base.F64_add(bw, float64(-1)))
	a = m.M
	e = bi
	goto c
L:
	Z = z & 2
	aa = int32(uint32(z) >> 3)
	if aa == 1 {
		goto N
	}
	if aa != 2 {
		goto R
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	az = bu<<30 | bv
	if Z != 0 {
		goto S
	}
	aA = az
T:
	bc = m.Env.PyLong_FromLongLong(m, aA+-1)
	a = m.M
	e = bc
	goto c
R:
	bd = m.G36
	be = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, d, Y)
	a = m.M
	e = bg
	goto c
S:
	aA = 0 - az
	goto T
Q:
	bj = m.Env.PyNumber_InPlaceSubtract(m, d, Y)
	a = m.M
	e = bj
	goto c
O:
	ac = 0 - ab
	goto P
M:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bl = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[240])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ag == 0 {
		goto U
	}
	bn = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, e)
	a = m.M
	ah = bn
V:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if ah < 0 {
		goto D
	}
	if 1073741823 < r {
		goto p
	}
	ai = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
W:
	bp = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bq = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[243])))
	if j != 0 {
		goto X
	}
	aq = c
Y:
	A = 609
	B = aq
	goto l
U:
	bo = m.Env.PyObject_SetAttr(m, c, af, e)
	a = m.M
	ah = bo
	goto V
X:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
Z:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[244])))
	al = m.Env.PyObject_VectorcallMethod(m, bs, b+56, int32(-2147483647), j)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if al != 0 {
		s = c
		t = al
		goto v
	}
	aq = 0
	goto Y
}
func Fn12216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aJ, b, aK, x, y, F, aL, aM, j, q, aN, aO, aP, r, G int32
	var c, aQ, aR, aS, H, aT, I, aU, s, aV, aW, aX, J, K, aY, g int32
	var L, aZ, a0, h, a1, N, a2, O, a3, a4, k, P, Q, R, S, T int32
	var U, a5, a6, z, a7, V, a8, W, a9, ba, e, X, Y, Z, bb, bc int32
	var t, aa, A, ab, ac, ad, ae, af, ag, bd, B, be, l, ah, ai, bf int32
	var bg, bh, aj, ak, al, am, f, bi, an, bj, ao, bk, bl, i, u, ap int32
	var bm, aq, bn, ar, bo, bp, as, at, au, bq, av, br, aw, bs, bt, bu int32
	var bv, ax, ay, az, aA, v, w, aB, aC, C, aD, d, aE, D, aF, n int32
	var o, aG, aH, aI, p int32
	var bw int64
	_, _ = aP, aX
	E = 0
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aK = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == E {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 5966
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122975
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122397, b)
	a = m.M
b:
	aI = m.G1
	Fn12095(m, aI+5941, 126, aI+798)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		p = n
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		p = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	p = n
	goto c
a:
	aE = m.G1
	Fn12095(m, aE+5941, d, aE+798)
	a = m.M
	D = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aF == D {
		p = D
		goto c
	}
	n = D
	o = aF
	goto d
x:
	C = 129
	if 1073741823 < u {
		d = C
		goto a
	}
	aD = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		d = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = C
	goto a
j:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		d = w
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = w
	goto a
e:
	bi = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[250])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ao == 0 {
		goto y
	}
	bk = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	i = bk
z:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto x
	}
	if 1073741823 < u {
		goto k
	}
	ap = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	bm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[251])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if ar == 0 {
		goto A
	}
	bo = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, aq, i)
	a = m.M
	as = bo
B:
	if 0 <= as {
		goto C
	}
	v = i
	w = 129
	goto j
l:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	am = 127
	if h == 0 {
		d = am
		goto a
	}
	v = h
	w = am
	goto j
n:
	a7 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[248])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if W == 0 {
		goto D
	}
	a9 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	e = a9
E:
	X = 128
	if e == 0 {
		d = X
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Y + 1
F:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	t = m.Env.PyObject_VectorcallMethod(m, bc, b+56, int32(-2147483647), Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto f
	}
	A = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		ac = A
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab
G:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if t == 0 {
		d = X
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	ag = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[252])))
	B = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[253])))
	be = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bd, B, be)
	a = m.M
	if l == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		f = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	f = l
	goto e
p:
	L = 127
	if g == 0 {
		d = L
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[253])))
	h = Fn12088(m, a0)
	a = m.M
	if h == 0 {
		goto l
	}
	a1 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[254])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if O == 0 {
		goto I
	}
	a3 = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	k = a3
J:
	if k == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto q
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto r
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto s
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if g == k {
		goto n
	}
	a5 = m.G23
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	z = 0
	Fn12126(m, a6, z, z, z)
	a = m.M
	d = L
	goto a
K:
	aY = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	g = aY
	goto p
L:
	if j == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[247])))
	if aR == 0 {
		goto n
	}
	aS = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[251])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if I == 0 {
		goto K
	}
	aU = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	g = aU
	goto p
h:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto g
i:
	aL = m.G1
	aM = Fn12189(m, l3, l1+l2<<2, b+56, b+52, l2, x, aL+5966)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto L
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 5966
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122975
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+122397, b+32)
	a = m.M
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto i
I:
	a4 = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	k = a4
	goto J
D:
	ba = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	e = ba
	goto E
H:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto t
	}
	bf = m.G11
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ai, bg)
	a = m.M
	if bh != 0 {
		goto O
	}
	d = 129
	goto a
t:
	aj = Fn12098(m, B)
	a = m.M
	if aj != 0 {
		f = aj
		goto e
	}
	d = 129
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
y:
	bl = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	i = bl
	goto z
A:
	bp = m.Env.PyObject_SetAttr(m, c, aq, i)
	a = m.M
	as = bp
	goto B
C:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bq = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[255])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if aw == 0 {
		goto P
	}
	bs = m.G5
	bt = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, bs)
	a = m.M
	ax = bt
Q:
	if 0 <= ax {
		goto R
	}
	d = 131
	goto a
P:
	bu = m.G5
	bv = m.Env.PyObject_SetAttr(m, c, av, bu)
	a = m.M
	ax = bv
	goto Q
R:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		n = ay
		o = c
		goto d
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	n = aA
	o = c
	goto d
}
func Fn12579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, T, aS, t, U, E, V, F, W, G, aT, aU, H, X, I int32
	var Y, u, aV, aW, aX, J, aY, aZ, Z, K, L, aa, a0, ab, ac, N int32
	var g, h, a1, a2, a3, a4, ad, i, p, ae, a5, a6, af, ag, v, a7 int32
	var ah, d, ai, O, e, f, a8, a9, aj, ba, P, ak, Q, al, R, am int32
	var S, an, ao, bb, bc, bd, ap, aq, ar, as, at, c, q, au, av, be int32
	var bf, bg, bh, aw, ax, ay, bi, bj, w, az, aA, aB, aC, j, k, l int32
	var aD, aE, x, y, aF, n, o, aG, aH, z, aI, aJ, A, aK, aL, r int32
	var B, bk, bl, bm, C, aM, aN, D, aO, aP, aQ, s int32
	var bn int64
	_, _ = aX, bm
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bn = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bn
	if l3 == 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto n
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 92729
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30144
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+122397, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aQ = m.G1
	Fn12445(m, aQ+92621, 84, aQ+854)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 92729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30144
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, B+122397, b+32)
	a = m.M
	goto b
z:
	r = g + 2
	goto a
A:
	r = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a5 = m.G20
	if ae == a5 {
		goto B
	}
	a6 = m.G21
	if ae != a6 {
		goto C
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		ag = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	ag = 0
D:
	d = p
	ai = 0
	O = ag
E:
	e = 0
	f = ai
f:
	if O != 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G20
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != a9 {
		goto G
	}
	if aj <= f {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(ba+f<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if ak < 1073741824 {
		R = P
		am = ak
		goto p
	}
	S = P
q:
	c = S
	q = f + 1
H:
	if e == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	be = m.G31
	if c == be {
		goto r
	}
	bf = m.G30
	if c == bf {
		goto r
	}
	bg = m.G5
	if c != bg {
		goto I
	}
r:
	bh = m.G31
	ax = base.B2i32(c == bh)
J:
	if ax == 0 {
		e = c
		f = q
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ay + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	w = m.Env.PyObject_VectorcallMethod(m, bj, b+56, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if w != 0 {
		goto L
	}
	j = c
	k = d
	l = 89
j:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		x = j
		y = l
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		x = j
		y = l
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	x = j
	y = l
k:
	aF = m.G1
	Fn12445(m, aF+92621, y, aF+854)
	a = m.M
	n = x
	o = 0
t:
	if n == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = o
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		s = o
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		s = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = o
	goto d
u:
	Z = (2 - l2) & 3
	if Z == 0 {
		N = l2
		goto M
	}
	K = l2
	L = b + 72 + l2<<2
	aa = Z
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a0 == 0 {
		r = K
		goto a
	}
	ab = K + 1
	ac = aa + -1
	if ac != 0 {
		K = ab
		L = L + 4
		aa = ac
		goto N
	}
	N = ab
M:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = N
	h = b + 72 + N<<2
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a1 == 0 {
		r = g
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a2 != 0 {
		goto P
	}
	r = g + 1
	goto a
w:
	J = 0
	aY = m.G1
	aZ = Fn12564(m, l3, U, b+56, J, b+72, l2, t, aY+92729, J)
	a = m.M
	if aZ < J {
		goto b
	}
	goto u
n:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto e
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = 0
	aT = m.G1
	aU = Fn12564(m, l3, U, b+56, G, b+72, l2, t, aT+92729, G)
	a = m.M
	if aU < G {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto u
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto o
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a4 == 0 {
		goto A
	}
	ad = g + 4
	if ad != 2 {
		g = ad
		h = h + 16
		goto O
	}
	goto e
C:
	v = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if v == 0 {
		x = 0
		y = 85
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	if ah != 0 {
		d = v
		ai = -1
		O = ah
		goto E
	}
	j = 0
	k = v
	l = 85
	goto j
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		n = e
		o = ar
		goto t
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	n = e
	o = at
	goto t
F:
	an = m.T0[O].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if an != 0 {
		c = an
		q = f
		goto H
	}
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto g
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn12478(m, ao, bc)
	a = m.M
	if bd != 0 {
		goto U
	}
	j = e
	k = d
	l = 85
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
	S = R
	goto q
G:
	if aj <= f {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		S = Q
		goto q
	}
	R = Q
	am = al
	goto p
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
I:
	aw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto J
	}
	j = c
	k = d
	l = 86
	goto j
L:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		e = c
		f = q
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		e = c
		f = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = c
	f = q
	goto f
}
func Fn12643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aK, b, K, o, L, w, N, x, O, y, P, z, aL, aM, A int32
	var Q, B, R, C, S, p, aN, aO, aP, D, aQ, aR, T, U, E, F int32
	var aS, G, H, g, h, aT, aU, aV, aW, V, c, W, j, k, X, aX int32
	var aY, d, Y, Z, q, aZ, a0, a1, a2, aa, ab, ac, ad, ae, af, ag int32
	var a3, ah, a4, ai, a5, a6, e, aj, ak, a7, a8, r, al, I, am, an int32
	var ao, ap, aq, ar, as, at, au, av, i, aw, f, ax, ay, az, aA, aB int32
	var aC, l, s, a9, ba, bb, t, aD, aE, u, aF, aG, v, aH, aI, aJ int32
	var n int32
	var bc, bd int64
	_, _ = aP, bb
	J = 0
	aK = m.G0
	b = aK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == J {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	L = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, p+122397, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aJ = m.G1
	Fn12445(m, aJ+41216, 519, aJ+854)
	a = m.M
	n = 0
e:
	m.G0 = b + 96
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 41317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 30144
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, s+122397, b+32)
	a = m.M
	goto c
x:
	l = h + 2
	goto b
y:
	l = h + 3
	goto b
z:
	l = l2 + F
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
A:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	q = 520
	if d == 0 {
		i = q
		goto a
	}
	aZ = m.G31
	if d == aZ {
		goto p
	}
	a0 = m.G30
	if d == a0 {
		goto p
	}
	a1 = m.G5
	if d != a1 {
		goto B
	}
p:
	a2 = m.G31
	ab = base.B2i32(d == a2)
C:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if ab != 0 {
		goto D
	}
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		f = ae
		goto g
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	f = ag
g:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		n = f
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		n = f
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		n = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = f
	goto e
s:
	T = 3
	U = l2 & T
	if U == T {
		H = l2
		goto E
	}
	E = b + 80 + l2<<2
	F = 0
F:
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aS == 0 {
		goto z
	}
	G = F + 1
	if U^G != 3 {
		E = E + 4
		F = G
		goto F
	}
	H = l2 + G
E:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + H<<2
	h = H
G:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		l = h
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto H
	}
	l = h + 1
	goto b
u:
	D = 0
	aQ = m.G1
	aR = Fn12564(m, l3, L, b+64, D, b+80, l2, o, aQ+41317, D)
	a = m.M
	if aR < D {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = 0
	aL = m.G1
	aM = Fn12564(m, l3, L, b+64, z, b+80, l2, o, aL+41317, z)
	a = m.M
	if aM < z {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
H:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto y
	}
	V = h + 4
	if V != 3 {
		g = g + 16
		h = V
		goto G
	}
	goto f
a:
	aw = m.G1
	Fn12445(m, aw+41216, i, aw+854)
	a = m.M
	f = 0
	goto g
O:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		i = q
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = q
	goto a
B:
	aa = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aa < 0 {
		goto O
	}
	ab = aa
	goto C
D:
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[262])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ai == 0 {
		goto P
	}
	a5 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	e = a5
Q:
	aj = 522
	if e == 0 {
		i = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	r = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto k
	}
	I = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		an = I
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto k
	}
	an = am
S:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if r == 0 {
		i = aj
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		f = ar
		goto g
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	f = at
	goto g
P:
	a6 = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	e = a6
	goto Q
}
func Fn13338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, o, I, w, J, x, K, aJ, L, aK, y, N, z int32
	var O, p, aL, aM, aN, aO, P, aP, Q, A, B, R, aQ, S, T, C int32
	var h, i, aR, aS, aT, aU, U, k, e, f, aV, aW, aX, V, W, X int32
	var q, D, aY, aZ, a0, Y, Z, a1, a2, c, aa, ab, ac, a3, a4, r int32
	var ad, E, ae, af, ag, ah, ai, a5, aj, a6, ak, a7, a8, d, al, am int32
	var a9, ba, s, an, F, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var j, ay, az, g, aA, aB, l, t, bb, bc, bd, u, aC, aD, v, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11608
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn13203(m, aG+11406, 93, aG+2479)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11608
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+122397, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+54429)
	a = m.M
m:
	ax = m.G1
	Fn13203(m, ax+11406, 94, ax+2479)
	a = m.M
	G = 0
	if e == G {
		g = G
		goto g
	}
	j = G
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		g = j
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
g:
	if k == 0 {
		n = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		n = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == 0 {
		l = A
		goto a
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto A
	}
	C = S
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		l = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto C
	}
	l = h + 1
	goto a
t:
	aO = m.G1
	P = 0
	aP = Fn13324(m, l3, I, b+64, b+56, l2, o, aO+11608, P)
	a = m.M
	if aP < P {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aJ = m.G1
	L = 0
	aK = Fn13324(m, l3, I, b+64, b+56, l2, o, aJ+11608, L)
	a = m.M
	if aK < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto B
	}
	goto e
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[266])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[267])))
	if D != aY {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto o
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = a1
K:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if c == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	E = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		af = E
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
M:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[269])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto N
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	d = a7
O:
	if d == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ap = F
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto h
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto h
o:
	a2 = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto K
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aZ&8 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = a0
	goto J
N:
	a8 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	d = a8
	goto O
r:
	aw = m.G1
	Fn13203(m, aw+11406, 95, aw+2479)
	a = m.M
	j = 0
	goto h
}
func Fn13339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, o, I, w, J, x, K, aJ, L, aK, y, N, z int32
	var O, p, aL, aM, aN, aO, P, aP, Q, A, B, R, aQ, S, T, C int32
	var h, i, aR, aS, aT, aU, U, k, e, f, aV, aW, aX, V, W, X int32
	var q, D, aY, aZ, a0, Y, Z, a1, a2, c, aa, ab, ac, a3, a4, r int32
	var ad, E, ae, af, ag, ah, ai, a5, aj, a6, ak, a7, a8, d, al, am int32
	var a9, ba, s, an, F, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var j, ay, az, g, aA, aB, l, t, bb, bc, bd, u, aC, aD, v, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 49248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn13203(m, aG+49037, 97, aG+2479)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 49248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+122397, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+54429)
	a = m.M
m:
	ax = m.G1
	Fn13203(m, ax+49037, 98, ax+2479)
	a = m.M
	G = 0
	if e == G {
		g = G
		goto g
	}
	j = G
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		g = j
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
g:
	if k == 0 {
		n = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		n = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == 0 {
		l = A
		goto a
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto A
	}
	C = S
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		l = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto C
	}
	l = h + 1
	goto a
t:
	aO = m.G1
	P = 0
	aP = Fn13324(m, l3, I, b+64, b+56, l2, o, aO+49248, P)
	a = m.M
	if aP < P {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aJ = m.G1
	L = 0
	aK = Fn13324(m, l3, I, b+64, b+56, l2, o, aJ+49248, L)
	a = m.M
	if aK < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto B
	}
	goto e
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[266])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[267])))
	if D != aY {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto o
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = a1
K:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if c == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	E = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		af = E
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
M:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[269])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto N
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	d = a7
O:
	if d == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ap = F
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto h
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto h
o:
	a2 = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto K
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aZ&8 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = a0
	goto J
N:
	a8 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	d = a8
	goto O
r:
	aw = m.G1
	Fn13203(m, aw+49037, 99, aw+2479)
	a = m.M
	j = 0
	goto h
}
func Fn13340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, H, aI, o, I, w, J, x, K, aJ, L, aK, y, N, z int32
	var O, p, aL, aM, aN, aO, P, aP, Q, A, B, R, aQ, S, T, C int32
	var h, i, aR, aS, aT, aU, U, k, e, f, aV, aW, aX, V, W, X int32
	var q, D, aY, aZ, a0, Y, Z, a1, a2, c, aa, ab, ac, a3, a4, r int32
	var ad, E, ae, af, ag, ah, ai, a5, aj, a6, ak, a7, a8, d, al, am int32
	var a9, ba, s, an, F, ao, ap, aq, ar, as, at, au, av, aw, ax, G int32
	var j, ay, az, g, aA, aB, l, t, bb, bc, bd, u, aC, aD, v, aE int32
	var aF, aG, n int32
	var be int64
	_, _ = aN, bd
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 89211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 30144
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn13203(m, aG+89000, 101, aG+2479)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 89211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+122397, b+32)
	a = m.M
	goto b
w:
	l = h + 2
	goto a
x:
	l = h + 3
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto y
	}
	aV = m.G1
	aW = m.G6
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+54429)
	a = m.M
m:
	ax = m.G1
	Fn13203(m, ax+89000, 102, ax+2479)
	a = m.M
	G = 0
	if e == G {
		g = G
		goto g
	}
	j = G
h:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		g = j
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = j
g:
	if k == 0 {
		n = g
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		n = g
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto d
n:
	Q = (2 - l2) & 3
	if Q == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 56 + l2<<2
	R = Q
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aQ == 0 {
		l = A
		goto a
	}
	S = A + 1
	T = R + -1
	if T != 0 {
		A = S
		B = B + 4
		R = T
		goto A
	}
	C = S
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = C
	i = b + 56 + C<<2
B:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if aR == 0 {
		l = h
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aS != 0 {
		goto C
	}
	l = h + 1
	goto a
t:
	aO = m.G1
	P = 0
	aP = Fn13324(m, l3, I, b+64, b+56, l2, o, aO+89211, P)
	a = m.M
	if aP < P {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aJ = m.G1
	L = 0
	aK = Fn13324(m, l3, I, b+64, b+56, l2, o, aJ+89211, L)
	a = m.M
	if aK < L {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
C:
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aT == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aU == 0 {
		goto x
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto B
	}
	goto e
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[266])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[267])))
	if D != aY {
		goto I
	}
	Y = 24
J:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto o
	}
	a1 = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = a1
K:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if c == 0 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	E = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		af = E
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	af = ae
M:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[269])))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto N
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	d = a7
O:
	if d == 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
P:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto j
	}
	F = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		ap = F
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao
Q:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		j = at
		goto h
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	j = av
	goto h
o:
	a2 = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = a2
	goto K
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aZ&8 == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	Y = a0
	goto J
N:
	a8 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	d = a8
	goto O
r:
	aw = m.G1
	Fn13203(m, aw+89000, 103, aw+2479)
	a = m.M
	j = 0
	goto h
}
func Fn14146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aM, b, aN, z, A, K, B, aO, aP, i, s, aQ, aR, aS, t int32
	var L, d, C, N, aT, f, aU, aV, u, aW, aX, aY, O, P, D, E int32
	var Q, R, S, T, U, o, l, V, W, c, X, Y, Z, aa, aZ, ab int32
	var a0, ac, a1, a2, g, a3, ad, a4, ae, a5, a6, af, ag, ah, ai, a7 int32
	var F, a8, p, aj, ak, a9, ba, bb, al, am, e, bc, bd, G, H, an int32
	var ao, ap, aq, ar, q, n, as, at, j, au, av, aw, ax, be, ay, bf int32
	var az, bg, bh, aA, aB, aC, aD, aE, v, w, aF, aG, k, aH, bi, I int32
	var x, aI, h, y, aJ, aK, aL, r int32
	var bj int64
	_, _ = aS, aY
	J = 0
	aM = m.G0
	b = aM - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aN = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == J {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 55219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+122397, b)
	a = m.M
a:
	aL = m.G1
	Fn13806(m, aL+55193, 560, aL+2690)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	c = Fn13804(m, o, U, V)
	a = m.M
	if l == W {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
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
	if c == 0 {
		goto v
	}
	aZ = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[274])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ac == 0 {
		goto w
	}
	a1 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, d, ab)
	a = m.M
	g = a1
x:
	if g != 0 {
		goto y
	}
	k = 563
b:
	aH = m.G1
	Fn13806(m, aH+55193, k, aH+2690)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bi
	x = 0
z:
	if 1073741823 < I {
		h = x
		goto d
	}
	aI = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		h = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		r = h
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		r = h
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		r = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = h
	goto c
A:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
B:
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
C:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	U = b + 56
	o = D
	l = E
	V = 1
	goto k
D:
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
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		f = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aT
E:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = m.G43
	if aU == aV {
		goto A
	}
	U = b + 60
	o = f
	l = 0
	V = -2147483648
	goto k
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	d = t
	goto f
j:
	B = 0
	aO = m.G1
	aP = Fn14062(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aO+55219, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aP < B {
		goto D
	}
	if l2 != 0 {
		d = i
		goto f
	}
	if i != 0 {
		d = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, s+122397, b+32)
	a = m.M
	goto a
t:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto j
n:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		k = w
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		k = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = w
	goto b
g:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G43
	if bc == bd {
		goto H
	}
	ar = b + 60
	q = e
	n = 0
	as = -2147483648
I:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	j = Fn13804(m, q, ar, as)
	a = m.M
	if n == at {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if j != 0 {
		goto J
	}
	k = 564
	goto b
v:
	am = m.G1
	Fn13806(m, am+55193, 562, am+2690)
	a = m.M
	h = 0
	goto d
w:
	a2 = m.Env.PyObject_GetAttr(m, d, ab)
	a = m.M
	g = a2
	goto x
y:
	a3 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[274])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if ae == 0 {
		goto K
	}
	a5 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, g)
	a = m.M
	af = a5
L:
	if 0 <= af {
		goto M
	}
	v = g
	w = 563
	goto n
K:
	a6 = m.Env.PyObject_SetAttr(m, c, ad, g)
	a = m.M
	af = a6
	goto L
M:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	ai = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[275])))
	F = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[276])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if p == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		e = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
	e = p
	goto g
N:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto q
	}
	a9 = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ak, ba)
	a = m.M
	if bb != 0 {
		goto O
	}
	k = 564
	goto b
q:
	al = Fn13809(m, F)
	a = m.M
	if al != 0 {
		e = al
		goto g
	}
	k = 564
	goto b
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
H:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	an = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ao + 1
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ar = b + 56
	q = G
	n = H
	as = 1
	goto I
J:
	be = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[274])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if az == 0 {
		goto R
	}
	bg = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, d, ay, j)
	a = m.M
	aA = bg
S:
	if 0 <= aA {
		goto T
	}
	v = j
	w = 564
	goto n
R:
	bh = m.Env.PyObject_SetAttr(m, d, ay, j)
	a = m.M
	aA = bh
	goto S
T:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aD <= 1073741823) {
		h = c
		goto d
	}
	aE = aD + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	I = aE
	x = c
	goto z
}
