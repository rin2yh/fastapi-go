//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p101"
	"unsafe"
)

func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, au, b, C, D, u, v, E, w, F, x, av, aw, G, ax, H int32
	var ay, I, y, J, g, K, z, az, h, aA, aB, aC, i, L, N, j int32
	var O, A, B, P, aD, Q, aE, R, S, k, T, l, n, aF, U, c int32
	var aG, V, aH, d, aI, W, X, Y, aJ, aK, aL, o, Z, aa, p, ab int32
	var ac, ad, aM, ae, af, aN, ag, aO, ah, aP, aQ, ai, aj, ak, al, am int32
	var an, e, q, ao, ap, r, aq, ar, s, as, at, f int32
	var aR, aS int64
	_, _, _ = aC, aI, aL
	t = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 74495
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	W = d + 7248
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto s
	}
	X = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto u
	}
	Y = d + 24961
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+94797, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	ad = m.G1
	Fn262(m, ad+71524, 17, ad+2556)
	a = m.M
	f = 0
b:
	m.G0 = b + 96
	return f
l:
	af = 0
	if af <= ae {
		goto w
	}
	am = 38
x:
	an = m.G1
	Fn262(m, an+71524, am, an+2556)
	a = m.M
	e = af
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		f = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		f = e
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = e
	goto b
y:
	aM = m.Env.PyObject_SetAttr(m, c, U, n)
	a = m.M
	ae = aM
	goto l
h:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[2])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if V == 0 {
		goto y
	}
	aH = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, n)
	a = m.M
	ae = aH
	goto l
i:
	switch l2 + -1 {
	case 0:
		A = t
		goto n
	case 1:
		goto z
	default:
		goto p
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	x = 0
	av = m.G1
	aw = Fn309(m, l3, l1+l2<<2, b+64, x, b+80, l2, u, av+74495, x)
	a = m.M
	if aw < x {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G != 0 {
		y = G
		goto A
	}
	ax = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < H {
		goto B
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	y = I
A:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J != 0 {
		z = J
		goto C
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	z = g
C:
	if l2 != 0 {
		l = z
		n = y
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az != 0 {
		l = z
		n = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, h+94797, b+32)
	a = m.M
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto j
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto k
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if A != 0 {
		S = A
		goto H
	}
	aD = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Q {
		goto I
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q + 1
I:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = R
H:
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	l = k
	n = S
	goto h
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	A = j
	goto n
q:
	W = d + 7675
	goto r
s:
	X = 1
	goto t
u:
	Y = d + 95378
	goto v
w:
	aN = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[3])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ah == 0 {
		goto L
	}
	aP = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, l)
	a = m.M
	ai = aP
M:
	if 0 <= ai {
		goto N
	}
	am = 39
	goto x
L:
	aQ = m.Env.PyObject_SetAttr(m, c, ag, l)
	a = m.M
	ai = aQ
	goto M
N:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		e = aj
		goto m
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	e = al
	goto m
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, e, aE, p, i, E, aF, aG, aH, F, aI, aJ, G, H, q, aK int32
	var I, b, t, J, f, aL, aM, K, aN, u, L, v, N, w, O, x int32
	var P, Q, aO, aP, aQ, R, S, T, U, V, W, X, r, Y, Z, aa int32
	var aR, y, aS, k, ab, ac, aT, aU, aV, ad, d, aW, aX, z, A, ae int32
	var af, ag, ah, l, ai, j, aj, aY, c, ak, al, am, an, ao, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, a3, at, a4, au, a5, av, a6, a7, aw, B int32
	var C, n, o, s, ax, ay, az, aA, g, D, a8, aB, h, aC int32
	_ = aH
	aD = m.G0
	e = aD - 16
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto s
	}
	if l2 != 0 {
		goto t
	}
	g = 129
a:
	D = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == D {
		h = D
		goto b
	}
	aB = m.G1
	Fn912(m)
	a = m.M
	Fn814(m, aB+31976, g, aB+3294)
	a = m.M
	h = D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn827(m, l0)
	a = m.M
	aC = h
s:
	m.G0 = e + 16
	return aC
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if i == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = E + 85806
		aF = m.G37
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, E+9457, e)
		a = m.M
		g = 130
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = m.G30
	if F == aI {
		goto u
	}
	aJ = m.G31
	if F != aJ {
		goto v
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		H = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	H = 0
w:
	b = i
	t = H
	J = 0
x:
	f = J
y:
	if t != 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G30
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto A
	}
	if K <= f {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		w = u
		O = L
		goto g
	}
	x = u
h:
	W = x
	X = f + 1
B:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	if r == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	aa = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[5])))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, y, aS)
	a = m.M
	if k == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
i:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto D
	}
	l = d
	ai = -2147483647
	j = 0
	aj = e + 12
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	c = Fn811(m, l, aj, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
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
	ao = 129
	if c == 0 {
		B = ao
		C = b
		goto f
	}
	aZ = m.G12
	if c == aZ {
		goto k
	}
	a0 = m.G11
	if c == a0 {
		goto k
	}
	a1 = m.G5
	if c != a1 {
		goto F
	}
k:
	a2 = m.G12
	aq = base.B2i32(c == a2)
G:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if aq != 0 {
		f = X
		goto y
	}
	a3 = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < at {
		goto H
	}
	a4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a4))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = m.G11
	if 1073741823 < au {
		h = a5
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	a6 = m.G11
	if av != 0 {
		h = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a7 = m.G11
	h = a7
	goto b
m:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if n == 0 {
		g = o
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		g = o
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
	goto a
f:
	n = 0
	o = B
	s = C
	goto m
o:
	B = 130
	C = aw
	goto f
v:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		g = 130
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	if I == 0 {
		aw = q
		goto o
	}
	b = q
	t = I
	J = -1
	goto x
p:
	B = 129
	C = b
	goto f
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		h = T
		goto b
	}
	V = m.G12
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	h = V
	goto b
z:
	P = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = P
		X = f
		goto B
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aO = m.G25
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn838(m, Q, aP)
	a = m.M
	if aQ == 0 {
		aw = b
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	x = w
	goto h
A:
	if K <= f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		x = v
		goto h
	}
	w = v
	O = N
	goto g
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto I
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ac, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ad = Fn817(m, y)
	a = m.M
	if ad == 0 {
		goto p
	}
	d = ad
	goto i
D:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
J:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = z
	ai = 2
	j = A
	aj = e + 8
	goto E
F:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ap < 0 {
		n = c
		o = ao
		s = b
		goto m
	}
	aq = ap
	goto G
}
func Fn938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, e, aE, p, i, E, aF, aG, aH, F, aI, aJ, G, H, q, aK int32
	var I, b, t, J, f, aL, aM, K, aN, u, L, v, N, w, O, x int32
	var P, Q, aO, aP, aQ, R, S, T, U, V, W, X, r, Y, Z, aa int32
	var aR, y, aS, k, ab, ac, aT, aU, aV, ad, d, aW, aX, z, A, ae int32
	var af, ag, ah, l, ai, j, aj, aY, c, ak, al, am, an, ao, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, a3, at, a4, au, a5, av, a6, a7, aw, B int32
	var C, n, o, s, ax, ay, az, aA, g, D, a8, aB, h, aC int32
	_ = aH
	aD = m.G0
	e = aD - 16
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto s
	}
	if l2 != 0 {
		goto t
	}
	g = 166
a:
	D = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == D {
		h = D
		goto b
	}
	aB = m.G1
	Fn912(m)
	a = m.M
	Fn814(m, aB+31976, g, aB+3294)
	a = m.M
	h = D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn827(m, l0)
	a = m.M
	aC = h
s:
	m.G0 = e + 16
	return aC
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if i == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = E + 85806
		aF = m.G37
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, E+9457, e)
		a = m.M
		g = 167
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = m.G30
	if F == aI {
		goto u
	}
	aJ = m.G31
	if F != aJ {
		goto v
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		H = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	H = 0
w:
	b = i
	t = H
	J = 0
x:
	f = J
y:
	if t != 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G30
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto A
	}
	if K <= f {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		w = u
		O = L
		goto g
	}
	x = u
h:
	W = x
	X = f + 1
B:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	if r == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	aa = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6])))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, y, aS)
	a = m.M
	if k == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
i:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto D
	}
	l = d
	ai = -2147483647
	j = 0
	aj = e + 12
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	c = Fn811(m, l, aj, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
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
	ao = 166
	if c == 0 {
		B = ao
		C = b
		goto f
	}
	aZ = m.G12
	if c == aZ {
		goto k
	}
	a0 = m.G11
	if c == a0 {
		goto k
	}
	a1 = m.G5
	if c != a1 {
		goto F
	}
k:
	a2 = m.G12
	aq = base.B2i32(c == a2)
G:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if aq != 0 {
		f = X
		goto y
	}
	a3 = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < at {
		goto H
	}
	a4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a4))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = m.G11
	if 1073741823 < au {
		h = a5
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	a6 = m.G11
	if av != 0 {
		h = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a7 = m.G11
	h = a7
	goto b
m:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if n == 0 {
		g = o
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		g = o
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
	goto a
f:
	n = 0
	o = B
	s = C
	goto m
o:
	B = 167
	C = aw
	goto f
v:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		g = 167
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	if I == 0 {
		aw = q
		goto o
	}
	b = q
	t = I
	J = -1
	goto x
p:
	B = 166
	C = b
	goto f
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		h = T
		goto b
	}
	V = m.G12
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	h = V
	goto b
z:
	P = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = P
		X = f
		goto B
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aO = m.G25
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn838(m, Q, aP)
	a = m.M
	if aQ == 0 {
		aw = b
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	x = w
	goto h
A:
	if K <= f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		x = v
		goto h
	}
	w = v
	O = N
	goto g
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto I
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ac, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ad = Fn817(m, y)
	a = m.M
	if ad == 0 {
		goto p
	}
	d = ad
	goto i
D:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
J:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = z
	ai = 2
	j = A
	aj = e + 8
	goto E
F:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ap < 0 {
		n = c
		o = ao
		s = b
		goto m
	}
	aq = ap
	goto G
}
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, e, aE, p, i, E, aF, aG, aH, F, aI, aJ, G, H, q, aK int32
	var I, b, t, J, f, aL, aM, K, aN, u, L, v, N, w, O, x int32
	var P, Q, aO, aP, aQ, R, S, T, U, V, W, X, r, Y, Z, aa int32
	var aR, y, aS, k, ab, ac, aT, aU, aV, ad, d, aW, aX, z, A, ae int32
	var af, ag, ah, l, ai, j, aj, aY, c, ak, al, am, an, ao, aZ, a0 int32
	var a1, a2, ap, aq, ar, as, a3, at, a4, au, a5, av, a6, a7, aw, B int32
	var C, n, o, s, ax, ay, az, aA, g, D, a8, aB, h, aC int32
	_ = aH
	aD = m.G0
	e = aD - 16
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto s
	}
	if l2 != 0 {
		goto t
	}
	g = 181
a:
	D = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == D {
		h = D
		goto b
	}
	aB = m.G1
	Fn912(m)
	a = m.M
	Fn814(m, aB+31976, g, aB+3294)
	a = m.M
	h = D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn827(m, l0)
	a = m.M
	aC = h
s:
	m.G0 = e + 16
	return aC
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if i == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(e))) = E + 85806
		aF = m.G37
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, E+9457, e)
		a = m.M
		g = 182
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = m.G30
	if F == aI {
		goto u
	}
	aJ = m.G31
	if F != aJ {
		goto v
	}
u:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		H = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = G + 1
	H = 0
w:
	b = i
	t = H
	J = 0
x:
	f = J
y:
	if t != 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G30
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto A
	}
	if K <= f {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		w = u
		O = L
		goto g
	}
	x = u
h:
	W = x
	X = f + 1
B:
	r = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = W
	if r == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d:
	aa = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[4])))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	aS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, y, aS)
	a = m.M
	if k == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		d = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
	d = k
i:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto D
	}
	l = d
	ai = -2147483647
	j = 0
	aj = e + 12
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	c = Fn811(m, l, aj, ai)
	a = m.M
	if j == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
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
	ao = 181
	if c == 0 {
		B = ao
		C = b
		goto f
	}
	aZ = m.G12
	if c == aZ {
		goto k
	}
	a0 = m.G11
	if c == a0 {
		goto k
	}
	a1 = m.G5
	if c != a1 {
		goto F
	}
k:
	a2 = m.G12
	aq = base.B2i32(c == a2)
G:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto l
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if aq != 0 {
		f = X
		goto y
	}
	a3 = m.G11
	at = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < at {
		goto H
	}
	a4 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a4))) = at + 1
H:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = m.G11
	if 1073741823 < au {
		h = a5
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	a6 = m.G11
	if av != 0 {
		h = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a7 = m.G11
	h = a7
	goto b
m:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if n == 0 {
		g = o
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		g = o
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = o
	goto a
f:
	n = 0
	o = B
	s = C
	goto m
o:
	B = 182
	C = aw
	goto f
v:
	q = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if q == 0 {
		g = 182
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aK)+112))
	if I == 0 {
		aw = q
		goto o
	}
	b = q
	t = I
	J = -1
	goto x
p:
	B = 181
	C = b
	goto f
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto q
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	T = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		h = T
		goto b
	}
	V = m.G12
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	h = V
	goto b
z:
	P = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		W = P
		X = f
		goto B
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto c
	}
	aO = m.G25
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn838(m, Q, aP)
	a = m.M
	if aQ == 0 {
		aw = b
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	x = w
	goto h
A:
	if K <= f {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		x = v
		goto h
	}
	w = v
	O = N
	goto g
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto I
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, ac, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ad = Fn817(m, y)
	a = m.M
	if ad == 0 {
		goto p
	}
	d = ad
	goto i
D:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
J:
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = z
	ai = 2
	j = A
	aj = e + 8
	goto E
F:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ap < 0 {
		n = c
		o = ao
		s = b
		goto m
	}
	aq = ap
	goto G
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, E, ar, v, w, F, x, G, as, at, H, au, k, I, y int32
	var av, l, aw, ax, ay, n, J, K, o, L, z, A, N, az, p, O int32
	var e, P, q, B, Q, aA, R, S, g, aB, f, aC, T, U, V, aD int32
	var aE, aF, r, W, X, Y, aG, Z, aa, ab, ac, c, ad, ae, aH, h int32
	var aI, aJ, aK, aL, aM, s, af, ag, C, ah, i, ai, D, aj, ak, d int32
	var t, al, am, u, an, ao, j int32
	var aN, ap int64
	_, _, _, _ = ay, aB, aC, aF
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	aN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 66375
	aC = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = f + 7248
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = f + 24961
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, f+94797, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	Y = m.G1
	Fn1492(m, Y+66307, 86, Y+2307)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		j = d
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		j = d
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		j = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = d
	goto c
h:
	ai = m.G1
	Fn1492(m, ai+66307, 86, ai+2307)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		d = D
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		d = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = D
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
y:
	aH = m.G2
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	s = Fn1599(m, aI, aH+706, aJ, c, aK, aL, aM)
	a = m.M
	if s == 0 {
		i = c
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = C
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		d = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	d = s
	goto a
n:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+152))
	Z = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto l
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[11])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	if Q < 1 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aA != 16 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12]))) = S
	g = *(*int32)(unsafe.Add(a, uint32(R+824148+S<<2)+764))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	aB = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto l
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	as = m.G1
	at = Fn1597(m, l3, l1+l2<<2, b+56, b+72, l2, v, as+66375)
	a = m.M
	if at < 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		y = H
		goto A
	}
	au = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[10])))
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = k
A:
	if l2 != 0 {
		e = y
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av != 0 {
		e = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 66375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+94797, b+32)
	a = m.M
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto j
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		e = z
		goto d
	}
	az = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[10])))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	T = f + 7675
	goto s
t:
	U = 1
	goto u
v:
	V = f + 95378
	goto w
}
func Fn1615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ai, b, D, i, E, s, F, t, G, u, H, aj, ak, v, I int32
	var w, J, x, K, j, al, am, an, ao, ap, L, N, y, z, aq, A int32
	var B, d, e, ar, as, at, au, O, c, P, av, aw, ax, Q, ay, az int32
	var aA, R, aB, aC, aD, S, T, U, f, k, V, W, l, X, Y, n int32
	var Z, aa, g, o, aE, aF, aG, p, ab, ac, q, ad, ae, r, af, ag int32
	var ah, h int32
	var aH, aI int64
	_, _ = an, aG
	C = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == C {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto k
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 84334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24961
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+94797, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ah = m.G1
	Fn1492(m, ah+84300, 138, ah+2307)
	a = m.M
	h = 0
e:
	m.G0 = b + 96
	return h
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+94797, b+32)
	a = m.M
	goto c
s:
	g = e + 2
	goto a
t:
	g = e + 3
	goto a
u:
	g = l2 + z
	goto a
b:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto h
	}
	P = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[20])))
	aw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	ax = m.Env.PyDict_SetItem(m, c, av, aw)
	a = m.M
	if ax < 0 {
		goto n
	}
	Q = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
	az = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
	aA = m.Env.PyDict_SetItem(m, c, ay, az)
	a = m.M
	if aA < 0 {
		goto n
	}
	R = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[24])))
	aC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	aD = m.Env.PyDict_SetItem(m, c, aB, aC)
	a = m.M
	if -1 < aD {
		f = c
		goto v
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	U = m.G1
	Fn1492(m, U+84300, 143, U+2307)
	a = m.M
	f = 0
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto i
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto j
	}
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		h = f
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		h = f
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = f
	goto e
o:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto w
	}
	y = b + 80 + l2<<2
	z = 0
x:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if aq == 0 {
		goto u
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto x
	}
	B = l2 + A
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + B<<2
	e = B
y:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar == 0 {
		g = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if as != 0 {
		goto z
	}
	g = e + 1
	goto a
p:
	ao = m.G1
	ap = Fn1597(m, l3, E, b+64, b+80, l2, i, ao+84334)
	a = m.M
	if ap < 0 {
		goto c
	}
	goto o
k:
	if l2 != 3 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	aj = m.G1
	ak = Fn1597(m, l3, E, b+64, b+80, l2, i, aj+84334)
	a = m.M
	if ak < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto o
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto l
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto m
z:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if au == 0 {
		goto t
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto y
	}
	goto b
	goto b
}
func Fn2195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, e, aA, o, h, A, aB, aC, aD, B, aE, aF, C, D, p, aG int32
	var E, b, s, F, f, aH, aI, G, aJ, t, H, u, I, v, J, w int32
	var K, L, aK, aL, aM, N, O, P, Q, R, S, T, q, U, V, W int32
	var aN, x, aO, j, X, Y, aP, aQ, aR, Z, d, aS, aT, y, z, aa int32
	var ab, ac, ad, k, ae, i, af, aU, ag, c, ah, ai, aj, ak, aV, aW int32
	var aX, aY, al, am, an, ao, aZ, ap, a0, aq, a1, ar, a2, a3, l, n int32
	var r, as, at, au, av, a4, aw, ax, g, ay int32
	_ = aD
	az = m.G0
	e = az - 16
	m.G0 = e
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aA != 0 {
		ay = 0
		goto q
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h != 0 {
		goto r
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 85806
	aB = m.G37
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, A+9457, e)
	a = m.M
a:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a4 != 0 {
		goto s
	}
	g = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	ay = g
q:
	m.G0 = e + 16
	return ay
r:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = m.G30
	if B == aE {
		goto t
	}
	aF = m.G31
	if B != aF {
		goto u
	}
t:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		D = 0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	D = 0
v:
	b = h
	s = D
	F = 0
w:
	f = F
x:
	if s != 0 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = m.G30
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aH != aI {
		goto z
	}
	if G <= f {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aJ+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		v = t
		J = H
		goto g
	}
	w = t
h:
	S = w
	T = f + 1
A:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	if q == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[26])))
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[27])))
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aN, x, aO)
	a = m.M
	if j == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		d = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	d = j
i:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G21
	if aS == aT {
		goto C
	}
	k = d
	ae = -2147483647
	i = 0
	af = e + 12
D:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	ag = 0
	c = Fn1802(m, k, af, ae, ag)
	a = m.M
	if i == ag {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if c == 0 {
		l = b
		goto c
	}
	aV = m.G12
	if c == aV {
		goto k
	}
	aW = m.G11
	if c == aW {
		goto k
	}
	aX = m.G5
	if c != aX {
		goto E
	}
k:
	aY = m.G12
	am = base.B2i32(c == aY)
F:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if am == 0 {
		f = T
		goto x
	}
	aZ = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ap {
		goto G
	}
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a0))) = ap + 1
G:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = m.G12
	if 1073741823 < aq {
		g = a1
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	a2 = m.G12
	if ar != 0 {
		g = a2
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a3 = m.G12
	g = a3
	goto b
m:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto n
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if n == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
c:
	n = 0
	r = l
	goto m
u:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aG)+112))
	if E == 0 {
		l = p
		goto c
	}
	b = p
	s = E
	F = -1
	goto w
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	P = m.G11
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto b
	}
	R = m.G11
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto b
y:
	K = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		S = K
		T = f
		goto A
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto d
	}
	aK = m.G25
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = Fn1841(m, L, aL)
	a = m.M
	if aM == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	w = v
	goto h
z:
	if G <= f {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		w = u
		goto h
	}
	v = u
	J = I
	goto g
B:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto H
	}
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, Y, aQ)
	a = m.M
	if aR == 0 {
		l = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	Z = Fn1813(m, x)
	a = m.M
	if Z == 0 {
		l = b
		goto c
	}
	d = Z
	goto i
C:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
I:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
J:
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
	k = y
	ae = 2
	i = z
	af = e + 8
	goto D
E:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		n = c
		r = b
		goto m
	}
	am = al
	goto F
s:
	aw = 0
	Fn2095(m, aw)
	a = m.M
	ax = m.G1
	Fn1806(m, ax+31976, 1505, ax+2056)
	a = m.M
	g = aw
	goto b
}
func Fn2837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ah, b, D, i, E, s, F, t, G, u, H, ai, aj, v, I int32
	var w, J, x, K, j, ak, al, am, an, ao, L, N, y, z, ap, A int32
	var B, d, e, aq, ar, as, at, O, c, P, au, av, aw, Q, ax, ay int32
	var az, R, S, T, f, k, U, V, l, W, X, n, Y, Z, g, o int32
	var aA, aB, aC, p, aa, ab, q, ac, ad, r, ae, af, ag, h int32
	var aD, aE int64
	_, _ = am, aC
	C = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == C {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto k
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 84334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 24961
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, j+94797, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ag = m.G1
	Fn2738(m, ag+84239, 42, ag+2209)
	a = m.M
	h = 0
e:
	m.G0 = b + 96
	return h
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+94797, b+32)
	a = m.M
	goto c
r:
	g = e + 2
	goto a
s:
	g = e + 3
	goto a
t:
	g = l2 + z
	goto a
b:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto h
	}
	P = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[30])))
	av = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	aw = m.Env.PyDict_SetItem(m, c, au, av)
	a = m.M
	if aw < 0 {
		goto u
	}
	Q = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
	az = m.Env.PyDict_SetItem(m, c, ax, ay)
	a = m.M
	if -1 < az {
		f = c
		goto v
	}
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	T = m.G1
	Fn2738(m, T+84239, 46, T+2209)
	a = m.M
	f = 0
v:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		h = f
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		h = f
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = f
	goto e
n:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto w
	}
	y = b + 80 + l2<<2
	z = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap == 0 {
		goto t
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto x
	}
	B = l2 + A
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + B<<2
	e = B
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		g = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ar != 0 {
		goto z
	}
	g = e + 1
	goto a
o:
	an = m.G1
	ao = Fn2828(m, l3, E, b+64, b+80, l2, i, an+84334)
	a = m.M
	if ao < 0 {
		goto c
	}
	goto n
k:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	ai = m.G1
	aj = Fn2828(m, l3, E, b+64, b+80, l2, i, ai+84334)
	a = m.M
	if aj < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto l
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto m
z:
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at == 0 {
		goto s
	}
	O = e + 4
	if O != 3 {
		d = d + 16
		e = O
		goto y
	}
	goto b
	goto b
}
func Fn3021(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, h, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, i, j, k int32
	var l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[41])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[42])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[44])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[45])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[46])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[47])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[48])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[49])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[50])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[51])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[52])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[53])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[54])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[55])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[56])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[57])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[58])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[59])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[60])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[61])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[62])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[63])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[64])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[65])))
	bS = m.G12
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[66])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn3024(m, n+75263, 1386, n+1802)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3115(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, h, i, j int32
	var k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.Env.PyDict_SetItem(m, b, r, t)
	a = m.M
	if u < 0 {
		goto a
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[68])))
	x = m.G5
	y = m.Env.PyDict_SetItem(m, b, w, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[72])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[73])))
	W = m.G12
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[74])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[75])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[76])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[77])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[78])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[79])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[80])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[81])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[82])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[83])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[84])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[85])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[86])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[87])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[88])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[89])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[90])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[91])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[92])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[93])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[94])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[95])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[96])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[97])))
	bS = m.G12
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	l = m.G1
	Fn3123(m, l+75323, 324, l+1898)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3117(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, h, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var d, i, j, k, l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(33))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[99])))
	C = m.G5
	D = m.Env.PyDict_SetItem(m, b, B, C)
	a = m.M
	if D < 0 {
		goto a
	}
	h = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[70])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[71])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[72])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[75])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[76])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[77])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[78])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[79])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[80])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[81])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[82])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[83])))
	aQ = m.G5
	aR = m.Env.PyDict_SetItem(m, b, aP, aQ)
	a = m.M
	if aR < 0 {
		goto a
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[84])))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+40))
	aW = m.Env.PyDict_SetItem(m, b, aT, aV)
	a = m.M
	if aW < 0 {
		goto a
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[85])))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	a1 = m.Env.PyDict_SetItem(m, b, aY, a0)
	a = m.M
	if a1 < 0 {
		goto a
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[86])))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	a6 = m.Env.PyDict_SetItem(m, b, a3, a5)
	a = m.M
	if a6 < 0 {
		goto a
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[87])))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+52))
	bb = m.Env.PyDict_SetItem(m, b, a8, ba)
	a = m.M
	if bb < 0 {
		goto a
	}
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[88])))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+56))
	bg = m.Env.PyDict_SetItem(m, b, bd, bf)
	a = m.M
	if bg < 0 {
		goto a
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[89])))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+60))
	bl = m.Env.PyDict_SetItem(m, b, bi, bk)
	a = m.M
	if bl < 0 {
		goto a
	}
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[90])))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	bq = m.Env.PyDict_SetItem(m, b, bn, bp)
	a = m.M
	if bq < 0 {
		goto a
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[91])))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bv = m.Env.PyDict_SetItem(m, b, bs, bu)
	a = m.M
	if bv < 0 {
		goto a
	}
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[92])))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+72))
	bA = m.Env.PyDict_SetItem(m, b, bx, bz)
	a = m.M
	if bA < 0 {
		goto a
	}
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[93])))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+76))
	bF = m.Env.PyDict_SetItem(m, b, bC, bE)
	a = m.M
	if bF < 0 {
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[94])))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+80))
	bK = m.Env.PyDict_SetItem(m, b, bH, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[95])))
	bN = m.G5
	bO = m.Env.PyDict_SetItem(m, b, bM, bN)
	a = m.M
	if bO < 0 {
		goto a
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[96])))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+84))
	bT = m.Env.PyDict_SetItem(m, b, bQ, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[97])))
	bW = m.G12
	bX = m.Env.PyDict_SetItem(m, b, bV, bW)
	a = m.M
	if bX < 0 {
		goto a
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[98])))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	b2 = m.Env.PyDict_SetItem(m, b, bZ, b1)
	a = m.M
	if b2 < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn3123(m, n+75323, 500, n+1898)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3118(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, h, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, i, j, k int32
	var l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[72])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[74])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[75])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[76])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[77])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[78])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[79])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[80])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[81])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[82])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[83])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[84])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[85])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[86])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[87])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[88])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[89])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[90])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[91])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[92])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[93])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[94])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[95])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[96])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[97])))
	bS = m.G12
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn3123(m, n+75323, 616, n+1898)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3119(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, e, f, p, q, g, b, r, s, t, u, v, w, x, y int32
	var z, h, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, d, i, j, k int32
	var l, n int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.X_PyDict_NewPresized(m, int32(32))
	a = m.M
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.Env.PyDict_SetItem(m, b, s, u)
	a = m.M
	if v < 0 {
		goto a
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[68])))
	y = m.G5
	z = m.Env.PyDict_SetItem(m, b, x, y)
	a = m.M
	if z < 0 {
		goto a
	}
	h = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.Env.PyDict_SetItem(m, b, E, G)
	a = m.M
	if H < 0 {
		goto a
	}
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)+20))
	N = m.Env.PyDict_SetItem(m, b, J, L)
	a = m.M
	if N < 0 {
		goto a
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	S = m.Env.PyDict_SetItem(m, b, P, R)
	a = m.M
	if S < 0 {
		goto a
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[72])))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.Env.PyDict_SetItem(m, b, U, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[74])))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	ac = m.Env.PyDict_SetItem(m, b, Z, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[75])))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ah = m.Env.PyDict_SetItem(m, b, ae, ag)
	a = m.M
	if ah < 0 {
		goto a
	}
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[76])))
	ak = m.G5
	al = m.Env.PyDict_SetItem(m, b, aj, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[77])))
	ao = m.G5
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < 0 {
		goto a
	}
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[78])))
	as = m.G5
	at = m.Env.PyDict_SetItem(m, b, ar, as)
	a = m.M
	if at < 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[79])))
	aw = m.G5
	ax = m.Env.PyDict_SetItem(m, b, av, aw)
	a = m.M
	if ax < 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[80])))
	aA = m.G5
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < 0 {
		goto a
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[81])))
	aE = m.G5
	aF = m.Env.PyDict_SetItem(m, b, aD, aE)
	a = m.M
	if aF < 0 {
		goto a
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[82])))
	aI = m.G5
	aJ = m.Env.PyDict_SetItem(m, b, aH, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[83])))
	aM = m.G5
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < 0 {
		goto a
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[84])))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	aS = m.Env.PyDict_SetItem(m, b, aP, aR)
	a = m.M
	if aS < 0 {
		goto a
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[85])))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.Env.PyDict_SetItem(m, b, aU, aW)
	a = m.M
	if aX < 0 {
		goto a
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[86])))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	a2 = m.Env.PyDict_SetItem(m, b, aZ, a1)
	a = m.M
	if a2 < 0 {
		goto a
	}
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[87])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = m.Env.PyDict_SetItem(m, b, a4, a6)
	a = m.M
	if a7 < 0 {
		goto a
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[88])))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	bc = m.Env.PyDict_SetItem(m, b, a9, bb)
	a = m.M
	if bc < 0 {
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[89])))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+60))
	bh = m.Env.PyDict_SetItem(m, b, be, bg)
	a = m.M
	if bh < 0 {
		goto a
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[90])))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	bm = m.Env.PyDict_SetItem(m, b, bj, bl)
	a = m.M
	if bm < 0 {
		goto a
	}
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[91])))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	br = m.Env.PyDict_SetItem(m, b, bo, bq)
	a = m.M
	if br < 0 {
		goto a
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[92])))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	bw = m.Env.PyDict_SetItem(m, b, bt, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[93])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[94])))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+80))
	bG = m.Env.PyDict_SetItem(m, b, bD, bF)
	a = m.M
	if bG < 0 {
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[95])))
	bJ = m.G5
	bK = m.Env.PyDict_SetItem(m, b, bI, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[96])))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+84))
	bP = m.Env.PyDict_SetItem(m, b, bM, bO)
	a = m.M
	if bP < 0 {
		goto a
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[97])))
	bS = m.G12
	bT = m.Env.PyDict_SetItem(m, b, bR, bS)
	a = m.M
	if bT < 0 {
		goto a
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98])))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	bY = m.Env.PyDict_SetItem(m, b, bV, bX)
	a = m.M
	if bY < 0 {
		goto a
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
b:
	n = m.G1
	Fn3123(m, n+75323, 704, n+1898)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, al, b, am, r, s, w, an, ao, h, k, ap, aq, ar, l, x int32
	var i, as, y, at, z, au, n, av, aw, ax, A, B, ay, c, az, C int32
	var aA, D, aB, aC, E, aD, F, G, f, H, I, aE, J, aF, K, aG int32
	var aH, d, o, L, aI, N, aJ, O, aK, aL, P, aM, Q, R, e, S int32
	var T, U, V, aN, aO, W, X, t, Y, Z, aa, ab, ac, aP, aQ, aR int32
	var g, ad, ae, af, ag, u, ah, p, q, ai, aj, ak, j int32
	var aS int64
	_, _ = ar, ax
	v = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	am = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == v {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 22082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 95378
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+94797, b)
	a = m.M
a:
	ak = m.G1
	Fn3940(m, ak+22070, 159, ak+3124)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
i:
	if c == 0 {
		goto b
	}
	az = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[106])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if D == 0 {
		goto q
	}
	aB = m.G1
	aC = m.Env.Py_EnterRecursiveCall(m, aB+12646)
	a = m.M
	if aC != 0 {
		g = c
		goto c
	}
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, C, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if E != 0 {
		f = E
		goto j
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD != 0 {
		g = c
		goto c
	}
	ac = c
r:
	aP = m.G1
	aQ = m.G14
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+45831)
	a = m.M
	g = ac
c:
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto b
	}
	af = g
s:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b:
	ag = m.G1
	Fn3940(m, ag+22070, 162, ag+3124)
	a = m.M
	u = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah == u {
		j = u
		goto d
	}
	p = ah
	q = u
t:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		j = q
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		j = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto d
u:
	ay = m.Env.PyObject_GetAttr(m, i, y)
	a = m.M
	c = ay
	goto i
v:
	if h == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	as = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[105])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if z == 0 {
		goto u
	}
	au = m.T0[z].(func(*base.Module, int32, int32) int32)(m, i, y)
	a = m.M
	c = au
	goto i
g:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	i = l
	goto e
h:
	an = m.G1
	ao = Fn3980(m, l3, l1+l2<<2, b+56, b+52, l2, r, an+22082)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < 0 {
		goto v
	}
	if l2 != 0 {
		i = h
		goto e
	}
	if h != 0 {
		i = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 22082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+94797, b+32)
	a = m.M
	goto a
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aE = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[105])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if K == 0 {
		goto y
	}
	aG = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	d = aG
z:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto A
	}
	if 1073741823 < o {
		goto l
	}
	L = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aI = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[107])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if O == 0 {
		goto B
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+12646)
	a = m.M
	if aL != 0 {
		g = d
		goto c
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, d, N, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		e = P
		goto m
	}
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		ac = d
		goto r
	}
	g = d
	goto c
q:
	F = 0
	G = m.Env.PyObject_Call(m, c, C, F)
	a = m.M
	if G == F {
		g = c
		goto c
	}
	f = G
	goto j
y:
	aH = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	d = aH
	goto z
A:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto b
	}
	af = f
	goto s
m:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
C:
	V = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	W = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto f
	}
	t = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		Z = t
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y
D:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if W == 0 {
		goto b
	}
	p = i
	q = W
	goto t
B:
	Q = 0
	R = m.Env.PyObject_Call(m, d, N, Q)
	a = m.M
	if R == Q {
		g = d
		goto c
	}
	e = R
	goto m
}
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, ar, b, d, as, at, D, au, av, aw, E, F, ax, ay, az, o int32
	var aA, G, H, I, aB, c, w, k, J, aC, aD, aE, K, aF, aG, aH int32
	var aI, x, p, L, N, aJ, aK, O, aL, aM, aN, e, P, aO, aP, h int32
	var y, Q, R, S, aQ, aR, aS, aT, aU, aV, aW, aX, T, U, aY, g int32
	var V, W, X, Y, Z, l, aZ, aa, ab, z, a0, ac, a1, a2, n, a3 int32
	var ad, ae, af, ag, ah, q, ai, aj, a4, a5, a6, a7, a8, r, i, j int32
	var s, t, ak, al, f, u, am, an, A, a9, ao, v, B int32
	var ba, bb, ap, aq int64
	var bc float64
	_, _, _ = az, aN, a8
	C = 0
	ar = m.G0
	b = ar - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto s
	case 1:
		goto t
	default:
		B = C
	}
j:
	m.G0 = b + 48
	return B
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4870(m, l0)
	a = m.M
	B = v
	goto j
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	A = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == A {
		v = A
		goto d
	}
	ao = m.G1
	Fn5036(m)
	a = m.M
	Fn4859(m, ao+31976, f, ao+1878)
	a = m.M
	v = A
	goto d
k:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		f = s
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = s
	goto a
b:
	if j == 0 {
		f = i
		goto a
	}
	s = i
	t = j
	goto k
e:
	i = 564
	j = r
	goto b
l:
	k = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k != 0 {
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto m
	}
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn4866(m, J, aD)
	a = m.M
	if aE != 0 {
		goto v
	}
	i = 565
	j = c
	goto b
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	if l2 == I {
		r = H
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = H
	w = aB
	goto l
s:
	at = m.G5
	if l2 == at {
		goto w
	}
	D = 564
	if l2 == 0 {
		f = D
		goto a
	}
	au = m.G1
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+32934)
	a = m.M
	f = D
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = F + 85806
		ax = m.G37
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+9457, b)
		a = m.M
		f = 565
		goto a
	}
	o = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if o == 0 {
		f = 565
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if G != 0 {
		c = o
		w = G
		goto l
	}
	s = 565
	t = o
	goto k
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if z == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a0 == 0 {
		goto o
	}
	ac = 564
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = m.G5
	n = m.Env.PySlice_New(m, a1, l, a2)
	a = m.M
	if n == 0 {
		i = ac
		j = c
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, aa, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if ad == 0 {
		i = ac
		j = c
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = ad
	goto j
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		v = X
		goto d
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	v = Z
	goto d
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
u:
	K = m.G5
	if k == K {
		x = K
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = m.G34
	if aF == aG {
		x = k
		goto h
	}
	aH = Fn5026(m, b+44)
	a = m.M
	if 0 <= aH {
		goto x
	}
	i = 565
	j = c
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	if p == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK != 0 {
		goto y
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 7831
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, O+55760, b+16)
	a = m.M
	r = c
	goto e
x:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = aI
	goto h
y:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G34
	aP = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[110])))
	if P != aO {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&1 == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	l = h
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g != 0 {
		l = g
		goto n
	}
	r = c
	goto e
C:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != 0 {
		goto D
	}
	U = T
E:
	aY = m.Env.PyLong_FromLong(m, U+3)
	a = m.M
	g = aY
	goto c
z:
	aV = m.G33
	if P != aV {
		goto F
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_add(bc, float64(3)))
	a = m.M
	g = aW
	goto c
A:
	R = y & 2
	S = int32(uint32(y) >> 3)
	if S == 1 {
		goto C
	}
	if S != 2 {
		goto G
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ap = ba<<30 | bb
	if R != 0 {
		goto H
	}
	aq = ap
I:
	aQ = m.Env.PyLong_FromLongLong(m, aq+3)
	a = m.M
	g = aQ
	goto c
G:
	aR = m.G34
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	g = aU
	goto c
H:
	aq = 0 - ap
	goto I
F:
	aX = m.Env.PyNumber_Add(m, e, h)
	a = m.M
	g = aX
	goto c
D:
	U = 0 - T
	goto E
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = m.G1
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+58379, b+32)
	a = m.M
	r = c
	goto e
}
func Fn5070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ah, b, ai, r, s, x, aj, ak, f, n, al, am, an, o, y int32
	var e, z, ao, t, ap, i, A, p, aq, ar, as, B, C, D, at, au int32
	var av, E, c, aw, F, ax, G, ay, az, d, aA, H, aB, I, aC, aD int32
	var g, aE, aF, u, v, J, K, L, N, j, h, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, k, q, ae, af, ag int32
	var l int32
	var aG int64
	_, _ = an, as
	w = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ai = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == w {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 82810
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+94797, b)
	a = m.M
b:
	ag = m.G1
	Fn4859(m, ag+82609, 996, ag+1878)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		l = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = k
	goto c
a:
	ad = m.G1
	Fn4859(m, ad+82609, 998, ad+1878)
	a = m.M
	k = 0
	goto i
d:
	aw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[114])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if G == 0 {
		goto r
	}
	ay = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	d = ay
s:
	if d == 0 {
		goto j
	}
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[115])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	g = aC
u:
	if g == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G21
	if aE == aF {
		goto v
	}
	j = c
	h = 0
	O = b + 68
	P = -2147483646
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	Q = Fn4845(m, j, O, P)
	a = m.M
	if h == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if Q == 0 {
		goto a
	}
	k = Q
	goto i
x:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto y
	}
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, D, au)
	a = m.M
	if av == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	E = Fn4855(m, t)
	a = m.M
	if E == 0 {
		goto a
	}
	c = E
	goto d
z:
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	z = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[113])))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, t, ap)
	a = m.M
	if i == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	c = i
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto f
h:
	aj = m.G1
	ak = Fn4959(m, l3, l1+l2<<2, b+64, b+60, l2, r, aj+82810)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak < 0 {
		goto z
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 82810
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+94797, b+32)
	a = m.M
	goto b
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	goto h
r:
	az = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	d = az
	goto s
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
t:
	aD = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	g = aD
	goto u
v:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto o
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = u
	h = v
	O = b + 64
	P = 3
	goto w
}
func Fn5219(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, r, av, s, t, c, u, v, aw, w, x, d, y, z, ax int32
	var A, B, e, C, D, ay, E, F, f, G, H, az, I, J, g, K int32
	var L, aA, N, O, h, P, Q, aB, R, S, i, T, U, aC, V, W int32
	var j, X, Y, aD, Z, aa, k, ab, ac, aE, ad, ae, l, af, ag, aF int32
	var ah, ai, n, aj, ak, aG, al, am, o, an, ao, aH, ap, aq, p, ar int32
	var as, aI, at, au int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
	} else {
		av = m.G5
		*(*int32)(unsafe.Add(a, uint32(av))) = r + 1
	}
	if b == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
	} else {
		aw = m.G5
		*(*int32)(unsafe.Add(a, uint32(aw))) = v + 1
	}
	if c == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
	} else {
		ax = m.G5
		*(*int32)(unsafe.Add(a, uint32(ax))) = z + 1
	}
	if d == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		ay = m.G5
		*(*int32)(unsafe.Add(a, uint32(ay))) = D + 1
	}
	if e == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
	} else {
		az = m.G5
		*(*int32)(unsafe.Add(a, uint32(az))) = H + 1
	}
	if f == 0 {
	} else {
		I = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
	} else {
		aA = m.G5
		*(*int32)(unsafe.Add(a, uint32(aA))) = L + 1
	}
	if g == 0 {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < N {
		} else {
			O = N + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = O
			if O != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
	} else {
		aB = m.G5
		*(*int32)(unsafe.Add(a, uint32(aB))) = Q + 1
	}
	if h == 0 {
	} else {
		R = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = S
			if S != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = T
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
	} else {
		aC = m.G5
		*(*int32)(unsafe.Add(a, uint32(aC))) = U + 1
	}
	if i == 0 {
	} else {
		V = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = W
			if W != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
	} else {
		aD = m.G5
		*(*int32)(unsafe.Add(a, uint32(aD))) = Y + 1
	}
	if j == 0 {
	} else {
		Z = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = aa
			if aa != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
	} else {
		aE = m.G5
		*(*int32)(unsafe.Add(a, uint32(aE))) = ac + 1
	}
	if k == 0 {
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ae
			if ae != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
	} else {
		aF = m.G5
		*(*int32)(unsafe.Add(a, uint32(aF))) = ag + 1
	}
	if l == 0 {
	} else {
		ah = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ai
			if ai != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
	} else {
		aG = m.G5
		*(*int32)(unsafe.Add(a, uint32(aG))) = ak + 1
	}
	if n == 0 {
	} else {
		al = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < al {
		} else {
			am = al + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = am
			if am != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
	} else {
		aH = m.G5
		*(*int32)(unsafe.Add(a, uint32(aH))) = ao + 1
	}
	if o == 0 {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ap {
		} else {
			aq = ap + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = aq
			if aq != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
	} else {
		aI = m.G5
		*(*int32)(unsafe.Add(a, uint32(aI))) = as + 1
	}
	if p == 0 {
	} else {
		at = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < at {
		} else {
			au = at + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = au
			if au != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, p)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ao, b, ap, w, x, E, y, aq, ar, g, o, as, at, au, p int32
	var F, i, G, q, H, av, I, J, j, aw, r, ax, ay, az, K, L int32
	var aA, N, O, P, Q, R, S, d, T, k, aB, aC, aD, aE, c, z int32
	var A, U, aF, V, B, aG, W, aH, aI, e, s, aJ, X, aK, Y, aL int32
	var aM, Z, t, aa, aN, ab, ac, aO, ad, aP, aQ, ae, af, ag, ah, l int32
	var ai, aR, u, C, aj, f, h, ak, al, v, am, an, n int32
	var aS int64
	_, _, _ = au, aw, az
	D = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ap = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == D {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, r+94797, b)
	a = m.M
a:
	S = m.G1
	Fn5134(m, S+61923, 453, S+2003)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
b:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		n = f
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		n = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = f
	goto c
o:
	aF = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[123])))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if W == 0 {
		goto p
	}
	aH = m.T0[W].(func(*base.Module, int32, int32) int32)(m, B, V)
	a = m.M
	e = aH
q:
	s = 468
	if e == 0 {
		l = s
		goto d
	}
	aJ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[123])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if Y == 0 {
		goto r
	}
	aL = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, e)
	a = m.M
	Z = aL
s:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z < 0 {
		goto t
	}
	if 1073741823 < t {
		goto j
	}
	aa = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aN = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[124])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ad == 0 {
		goto u
	}
	aP = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, ac)
	a = m.M
	ae = aP
v:
	if 0 <= ae {
		goto w
	}
	l = 469
d:
	ai = m.G1
	Fn5134(m, ai+61923, l, ai+2003)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 0
	C = aR
x:
	if 1073741823 < C {
		f = u
		h = d
		goto b
	}
	aj = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		f = u
		h = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = u
	h = d
	goto b
e:
	U = m.G1
	Fn5134(m, U+61923, z, U+2003)
	a = m.M
	f = 0
	h = A
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
y:
	k = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	c = Fn5118(m, k+716316, 0, aB, d, aC, aD, aE)
	a = m.M
	if c != 0 {
		goto o
	}
	z = 454
	A = d
	goto e
l:
	aA = *(*int32)(unsafe.Add(a, uint32(q)+152))
	N = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if N != 0 {
		d = N
		goto k
	}
	O = 453
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		z = O
		A = P
		goto e
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	z = O
	A = R
	goto e
z:
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[118])))
	if H < 1 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if av != 12 {
		goto l
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[118]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+855796+J<<2)+2652))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	aw = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	d = j
	goto k
g:
	if l2 != 1 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto f
h:
	y = 0
	aq = m.G1
	ar = Fn5294(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, aq+61947, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar < y {
		goto z
	}
	if l2 != 0 {
		i = g
		goto f
	}
	if g != 0 {
		i = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 61947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+94797, b+32)
	a = m.M
	goto a
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
p:
	aI = m.Env.PyObject_GetAttr(m, B, V)
	a = m.M
	e = aI
	goto q
r:
	aM = m.Env.PyObject_SetAttr(m, c, X, e)
	a = m.M
	Z = aM
	goto s
t:
	if 1073741823 < t {
		l = s
		goto d
	}
	ah = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		l = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = s
	goto d
u:
	aQ = m.Env.PyObject_SetAttr(m, c, ab, ac)
	a = m.M
	ae = aQ
	goto v
w:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(af <= 1073741823) {
		f = c
		h = d
		goto b
	}
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	u = c
	C = ag
	goto x
}
func Fn5801(m *base.Module) int32 {
	a := m.M
	var J, b, o, K, p, L, q, N, O, P, Q, R, S, e, T, r int32
	var U, s, V, W, X, Y, Z, aa, f, ab, t, ac, u, v, ad, ae int32
	var af, ag, ah, g, ai, w, aj, x, ak, al, am, an, ao, ap, h, aq int32
	var y, ar, z, as, at, au, av, aw, ax, i, ay, A, az, B, aA, aB int32
	var aC, aD, aE, aF, j, aG, C, aH, D, aI, aJ, aK, aL, aM, aN, k int32
	var aO, E, aP, F, aQ, aR, aS, aT, aU, aV, l, aW, G, aX, H, aY int32
	var aZ, a0, a1, a2, a3, c, a4, n, I, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, R, U, Z, ac, ah, aj, ao, ar, aw, az, aE, aH, aM, aP, aU
	_, _ = aX, a2
	J = m.G0
	b = J - 144
	m.G0 = b
	o = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	L = m.Env.PyObject_GetOptionalAttr(m, K, p, b+140)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if q != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = q
		T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
		r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
		U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+140)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+140))
		if s != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))) = s
			ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
			t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
			ac = m.Env.PyObject_GetOptionalAttr(m, ab, t, b+140)
			a = m.M
			u = *(*int32)(unsafe.Add(a, uint32(b)+140))
			if u != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131]))) = u
				ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
				w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
				aj = m.Env.PyObject_GetOptionalAttr(m, ai, w, b+140)
				a = m.M
				x = *(*int32)(unsafe.Add(a, uint32(b)+140))
				if x != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133]))) = x
					aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
					y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
					ar = m.Env.PyObject_GetOptionalAttr(m, aq, y, b+140)
					a = m.M
					z = *(*int32)(unsafe.Add(a, uint32(b)+140))
					if z != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135]))) = z
						ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
						A = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
						az = m.Env.PyObject_GetOptionalAttr(m, ay, A, b+140)
						a = m.M
						B = *(*int32)(unsafe.Add(a, uint32(b)+140))
						if B != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))) = B
							aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
							C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
							aH = m.Env.PyObject_GetOptionalAttr(m, aG, C, b+140)
							a = m.M
							D = *(*int32)(unsafe.Add(a, uint32(b)+140))
							if D != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139]))) = D
								aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
								E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
								aP = m.Env.PyObject_GetOptionalAttr(m, aO, E, b+140)
								a = m.M
								F = *(*int32)(unsafe.Add(a, uint32(b)+140))
								if F != 0 {
									l = m.G1
									*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141]))) = F
									aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
									G = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
									aX = m.Env.PyObject_GetOptionalAttr(m, aW, G, b+140)
									a = m.M
									H = *(*int32)(unsafe.Add(a, uint32(b)+140))
									if H != 0 {
										c = m.G1
										a4 = m.G30
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = a4
										n = m.G9
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = n
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = n
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = n
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = H
										I = c + 862132
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = I
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = c + 862212
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = I
										*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = c + 862048
										d = 0
									} else {
										aY = m.Env.PyErr_Occurred(m)
										a = m.M
										if aY != 0 {
										} else {
											*(*int32)(unsafe.Add(a, uint32(b)+128)) = G
											aZ = m.G1
											a0 = m.G16
											a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
											a2 = m.Env.PyErr_Format(m, a1, aZ+64208, b+128)
											a = m.M
										}
										a3 = m.G1
										*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[147]))) = 0
										d = -1
									}
								} else {
									aQ = m.Env.PyErr_Occurred(m)
									a = m.M
									if aQ != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
										aR = m.G1
										aS = m.G16
										aT = *(*int32)(unsafe.Add(a, uint32(aS)))
										aU = m.Env.PyErr_Format(m, aT, aR+64208, b+112)
										a = m.M
									}
									aV = m.G1
									*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[141]))) = 0
									d = -1
								}
							} else {
								aI = m.Env.PyErr_Occurred(m)
								a = m.M
								if aI != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
									aJ = m.G1
									aK = m.G16
									aL = *(*int32)(unsafe.Add(a, uint32(aK)))
									aM = m.Env.PyErr_Format(m, aL, aJ+64208, b+96)
									a = m.M
								}
								aN = m.G1
								*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[139]))) = 0
								d = -1
							}
						} else {
							aA = m.Env.PyErr_Occurred(m)
							a = m.M
							if aA != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
								aB = m.G1
								aC = m.G16
								aD = *(*int32)(unsafe.Add(a, uint32(aC)))
								aE = m.Env.PyErr_Format(m, aD, aB+64208, b+80)
								a = m.M
							}
							aF = m.G1
							*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[137]))) = 0
							d = -1
						}
					} else {
						as = m.Env.PyErr_Occurred(m)
						a = m.M
						if as != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
							at = m.G1
							au = m.G16
							av = *(*int32)(unsafe.Add(a, uint32(au)))
							aw = m.Env.PyErr_Format(m, av, at+64208, b+64)
							a = m.M
						}
						ax = m.G1
						*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[135]))) = 0
						d = -1
					}
				} else {
					ak = m.Env.PyErr_Occurred(m)
					a = m.M
					if ak != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
						al = m.G1
						am = m.G16
						an = *(*int32)(unsafe.Add(a, uint32(am)))
						ao = m.Env.PyErr_Format(m, an, al+64208, b+48)
						a = m.M
					}
					ap = m.G1
					*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[133]))) = 0
					d = -1
				}
			} else {
				v = -1
				ad = m.Env.PyErr_Occurred(m)
				a = m.M
				if ad != 0 {
					d = v
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
					ae = m.G1
					af = m.G16
					ag = *(*int32)(unsafe.Add(a, uint32(af)))
					ah = m.Env.PyErr_Format(m, ag, ae+64208, b+32)
					a = m.M
					d = v
				}
			}
		} else {
			V = m.Env.PyErr_Occurred(m)
			a = m.M
			if V != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
				W = m.G1
				X = m.G16
				Y = *(*int32)(unsafe.Add(a, uint32(X)))
				Z = m.Env.PyErr_Format(m, Y, W+64208, b+16)
				a = m.M
			}
			aa = m.G1
			*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[129]))) = 0
			d = -1
		}
	} else {
		N = m.Env.PyErr_Occurred(m)
		a = m.M
		if N != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			O = m.G1
			P = m.G16
			Q = *(*int32)(unsafe.Add(a, uint32(P)))
			R = m.Env.PyErr_Format(m, Q, O+64208, b)
			a = m.M
		}
		S = m.G1
		*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[127]))) = 0
		d = -1
	}
	m.G0 = b + 144
	return d
}
func Fn6077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, ap, b, aq, A, B, I, ar, as, g, q, at, au, av, r, J int32
	var h, K, s, L, aw, N, O, k, ax, t, ay, az, aA, P, Q, aB int32
	var R, S, T, U, V, W, c, X, i, l, Y, aC, aD, aE, aF, C int32
	var Z, aG, j, n, aH, aI, aJ, D, u, E, aa, ab, ac, ad, aK, v int32
	var aL, F, ae, af, aM, w, aN, G, ag, ah, ai, aj, d, o, x, y int32
	var ak, e, f, al, am, z, an, ao, p int32
	var aO int64
	_, _, _ = av, ax, aA
	H = 0
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	aq = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == H {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 32131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 95378
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, t+94797, b)
	a = m.M
b:
	W = m.G1
	Fn5971(m, W+32126, 39, W+3376)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
a:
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		p = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		p = e
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ao
	if ao != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = e
	goto c
d:
	ak = m.G1
	Fn5971(m, ak+32126, x, ak+3376)
	a = m.M
	e = 0
	f = y
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		Y = h
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l < 1073741824 {
		goto s
	}
	Y = i
r:
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+64))
	if aD != 0 {
		goto l
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n < 1073741824 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	u = aI
e:
	E = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[155])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[156])))
	ac = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[157])))
	if u&268435456 == 0 {
		goto v
	}
	ad = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[160])))
	v = Fn5978(m, ad+726952, ac, c, ab, aa, aK)
	a = m.M
	if v != 0 {
		goto w
	}
	x = 43
	y = c
	goto d
m:
	aB = *(*int32)(unsafe.Add(a, uint32(s)+152))
	R = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if R != 0 {
		c = R
		goto k
	}
	S = 39
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		x = S
		y = T
		goto d
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	x = S
	y = V
	goto d
x:
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	K = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[153])))
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[154])))
	if L < 1 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aw != 12 {
		goto m
	}
	N = m.G1
	O = L + -1
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154]))) = O
	k = *(*int32)(unsafe.Add(a, uint32(N+862436+O<<2)+884))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	ax = m.Env.PyObject_Init(m, k, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	c = k
	goto k
h:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	h = r
	goto f
i:
	ar = m.G1
	as = Fn6072(m, l3, l1+l2<<2, b+64, b+76, l2, A, ar+32131)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if as < 0 {
		goto x
	}
	if l2 != 0 {
		h = g
		goto f
	}
	if g != 0 {
		h = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 32131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+94797, b+32)
	a = m.M
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
l:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		e = C
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aG
	f = c
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+64))
	if l == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	if l != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if aF == 0 {
		goto t
	}
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = n + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if n == 1073741823 {
		u = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	if n != 0 {
		u = D
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = D
	goto e
g:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= o {
		e = d
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		e = d
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		e = d
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	f = c
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj + 1
	d = ah
	goto g
v:
	af = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[158])))
	w = Fn5978(m, af+726968, ac, c, ab, aa, aM)
	a = m.M
	if w != 0 {
		goto A
	}
	x = 47
	y = c
	goto d
w:
	aL = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = F
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if ae < 1073741824 {
		ah = v
		ai = F
		aj = ae
		goto o
	}
	d = v
	goto g
A:
	aN = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		d = w
		goto g
	}
	ah = w
	ai = G
	aj = ag
	goto o
}
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, t, b, u, j, k, o, l, v, w, d, g, x, y, z, h int32
	var p, c, e, i, A, B, C, q, r, s, f int32
	var D int64
	_, _ = z, C
	n = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	u = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 78756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 95378
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, i+94797, b)
	a = m.M
a:
	s = m.G1
	Fn6298(m, s+78635, 808, s+1266)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
h:
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	if e == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto b
d:
	if l2 != 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
e:
	l = 0
	v = m.G1
	w = Fn6398(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, v+78756, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < l {
		goto h
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 78756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 95378
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, g+94797, b+32)
	a = m.M
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, am, b, an, s, t, A, u, ao, ap, e, o, aq, ar, as, p int32
	var B, d, at, C, au, D, av, q, aw, ax, ay, E, F, az, h, G int32
	var H, aA, I, aB, v, aC, k, J, K, aD, aE, aF, L, N, O, P int32
	var c, aG, Q, aH, R, aI, aJ, i, aK, aL, w, x, S, T, U, V int32
	var l, W, j, X, Y, Z, aa, ab, ac, ad, ae, af, y, ag, ah, f int32
	var ai, g, r, aj, ak, al, n int32
	var aM int64
	_, _ = as, ay
	z = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	an = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == z {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 17085
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+94797, b)
	a = m.M
a:
	al = m.G1
	Fn6298(m, al+17058, 1046, al+1266)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
i:
	if h != 0 {
		goto r
	}
	f = 1056
b:
	ai = m.G1
	Fn6298(m, ai+17058, f, ai+1266)
	a = m.M
	g = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		n = g
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		n = g
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		n = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = g
	goto c
s:
	az = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	h = az
	goto i
t:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	at = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[162])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if D == 0 {
		goto s
	}
	av = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	h = av
	goto i
g:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto e
h:
	u = 0
	ao = m.G1
	ap = Fn6398(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ao+17085, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < u {
		goto t
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 17085
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+94797, b+32)
	a = m.M
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
r:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aA = m.G5
	if h == aA {
		goto w
	}
	I = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[163])))
	v = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[164])))
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aB, v, aC)
	a = m.M
	if k == 0 {
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		c = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	c = k
k:
	aG = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[162])))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if R == 0 {
		goto y
	}
	aI = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	i = aI
z:
	if i == 0 {
		goto A
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G21
	if aK == aL {
		goto B
	}
	l = c
	W = b + 60
	j = 0
	X = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Y = 0
	Z = Fn6282(m, l, W, X, Y)
	a = m.M
	if j == Y {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if Z != 0 {
		g = Z
		goto d
	}
	f = 1055
	goto b
w:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		g = N
		goto d
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	g = P
	goto d
x:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, K, aE)
	a = m.M
	if aF != 0 {
		goto D
	}
	f = 1055
	goto b
n:
	L = Fn6301(m, v)
	a = m.M
	if L != 0 {
		c = L
		goto k
	}
	f = 1055
	goto b
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
y:
	aJ = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	i = aJ
	goto z
A:
	y = 1055
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		f = y
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		f = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = y
	goto b
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
E:
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
F:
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
	l = w
	W = b + 56
	j = x
	X = 2
	goto C
}
func Fn6868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, E, ak, g, o, F, p, G, al, am, q, H, r, s, t int32
	var u, I, v, J, w, an, K, L, N, x, O, ao, y, P, Q, ap int32
	var R, z, A, S, aq, T, U, B, c, d, ar, as, at, au, V, C int32
	var W, D, X, h, av, aw, ax, ay, Y, az, i, Z, aa, aA, j, ab int32
	var aB, ac, aC, aD, e, k, aE, aF, aG, ad, aH, aI, aJ, l, ae, af int32
	var n, ag, ah, ai, f int32
	var aK int64
	_, _, _ = ax, aG, aJ
	aj = m.G0
	b = aj - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	E = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	aK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aK
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57657
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, h+94797, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ai = m.G1
	Fn6829(m, ai+57635, 10, ai+3327)
	a = m.M
	f = 0
e:
	m.G0 = b + 112
	return f
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 57657
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, ad+95334, b+64)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24961
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, k+94797, b+32)
	a = m.M
	goto a
n:
	e = c + 2
	goto b
o:
	e = c + 3
	goto b
c:
	ay = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Y {
		goto p
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = Y + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aA = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		f = aA
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = m.G5
	if 1073741823 < ab {
		f = aB
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	aC = m.G5
	if ac != 0 {
		f = aC
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aD = m.G5
	f = aD
	goto e
q:
	if N != -1 {
		goto m
	}
	goto a
h:
	if l2 != 2 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto c
i:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+87)))
	if am&4 == 0 {
		goto t
	}
	q = l2 << 2
	H = l1 + q
	r = b + 80 + q
	s = 0
u:
	t = s << 2
	u = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if I == 0 {
		goto v
	}
	v = r + 4
	J = I
	w = b + 96 + q
w:
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	if an == u {
		goto x
	}
	K = 4
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 0 {
		v = v + K
		J = L
		w = w + K
		goto w
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	N = Fn6869(m, u, b+80, r, b+108)
	a = m.M
	if N != 1 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(H+t)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
y:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b+96+ao<<2))) = x
z:
	Q = s + 1
	if Q != g {
		s = Q
		goto u
	}
A:
	if 1 < l2 {
		goto c
	}
	R = (2 - l2) & 3
	if R == 0 {
		B = l2
		goto B
	}
	z = l2
	A = b + 96 + l2<<2
	S = R
C:
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if aq == 0 {
		e = z
		goto b
	}
	T = z + 1
	U = S + -1
	if U != 0 {
		z = T
		A = A + 4
		S = U
		goto C
	}
	B = T
B:
	if uint32(l2+1) < 3 {
		goto c
	}
	c = B
	d = b + 96 + B<<2
D:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar == 0 {
		e = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if as != 0 {
		goto E
	}
	e = c + 1
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = p
	goto i
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	goto j
t:
	ap = Fn6870(m, l3, b+80, b+96, l2, g)
	a = m.M
	if ap < 0 {
		goto a
	}
	goto A
x:
	y = *(*int32)(unsafe.Add(a, uint32(H+t)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(w))) = y
	goto z
E:
	at = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if at == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if au == 0 {
		goto o
	}
	V = c + 4
	if V != 2 {
		c = V
		d = d + 16
		goto D
	}
	goto c
	goto c
}
func Fn7210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, C, as, u, v, D, w, E, x, at, au, F, av, G, aw int32
	var H, y, ax, l, ay, az, aA, n, I, J, o, K, z, A, L, aB int32
	var N, aC, O, f, P, p, B, Q, aD, R, S, c, aE, g, aF, T int32
	var U, V, aG, aH, aI, q, W, X, Y, aJ, Z, aa, ab, ac, d, ad int32
	var ae, aK, h, aL, aM, aN, aO, aP, r, af, ag, i, ah, ai, aj, ak int32
	var al, am, e, s, an, ao, t, ap, aq, j int32
	var aQ, k int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 66375
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = g + 7248
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = g + 24961
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+94797, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Y = m.G1
	Fn7008(m, Y+66346, 124, Y+4278)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		j = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		j = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		j = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn7008(m, ah+66346, 124, ah+4278)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = i
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = B
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
y:
	aK = m.G2
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	r = Fn7207(m, aL, aK+3794, aM, d, aN, aO, aP)
	a = m.M
	if r == 0 {
		i = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = r
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = r
		goto l
	}
	e = r
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+152))
	Z = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if Z != 0 {
		d = Z
		goto m
	}
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		i = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	i = ac
	goto h
d:
	P = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	if Q < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aD != 44 {
		goto n
	}
	R = m.G1
	S = Q + -1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[170]))) = S
	c = *(*int32)(unsafe.Add(a, uint32(R+889188+S<<2)+3436))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	aE = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
j:
	x = 0
	at = m.G1
	au = Fn7196(m, l3, l1+l2<<2, b+56, x, b+72, l2, u, at+66375, x)
	a = m.M
	if au < x {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F != 0 {
		y = F
		goto A
	}
	av = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = G + 1
B:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	y = H
A:
	if l2 != 0 {
		f = y
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 66375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+94797, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if z != 0 {
		f = z
		goto d
	}
	aB = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < N {
		goto F
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = N + 1
F:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	f = O
	goto d
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
	goto o
r:
	T = g + 7675
	goto s
t:
	U = 1
	goto u
v:
	V = g + 95378
	goto w
}
func Fn7237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ah, b, F, g, G, q, H, r, I, s, J, t, ai, aj, u int32
	var K, v, L, w, N, h, ak, al, am, x, an, ao, O, P, y, z int32
	var ap, A, B, c, d, aq, ar, as, at, Q, C, au, av, aw, ax, e int32
	var D, R, S, T, i, U, V, j, W, X, k, Y, Z, f, l, ay int32
	var az, aA, n, aa, ab, o, ac, ad, p, ae, af, ag int32
	var aB, aC int64
	_, _ = am, aA
	E = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	F = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	if l3 == E {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 76683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, h+94797, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	ag = m.G1
	Fn7008(m, ag+76653, 304, ag+4278)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, l+94797, b+32)
	a = m.M
	goto c
r:
	f = d + 2
	goto a
s:
	f = d + 3
	goto a
t:
	f = l2 + z
	goto a
b:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	aw = m.G4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	e = Fn7000(m, ax, b+68, -2147483647, C)
	a = m.M
	if e == C {
		goto h
	}
	D = 0
	Fn7042(m, e, D, D, D)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	T = m.G1
	Fn7008(m, T+76653, 305, T+4278)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto e
n:
	O = 3
	P = l2 & O
	if P == O {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap == 0 {
		goto t
	}
	A = z + 1
	if P^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		f = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ar != 0 {
		goto x
	}
	f = d + 1
	goto a
o:
	x = 0
	an = m.G1
	ao = Fn7196(m, l3, G, b+64, x, b+80, l2, g, an+76683, x)
	a = m.M
	if ao < x {
		goto c
	}
	goto n
k:
	if l2 != 3 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ai = m.G1
	aj = Fn7196(m, l3, G, b+64, t, b+80, l2, g, ai+76683, t)
	a = m.M
	if aj < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto l
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto m
x:
	as = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if at == 0 {
		goto s
	}
	Q = d + 4
	if Q != 3 {
		c = c + 16
		d = Q
		goto w
	}
	goto b
	goto b
}
func Fn7246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, am, b, an, w, x, B, y, ao, ap, g, q, aq, ar, as, r int32
	var C, c, at, D, au, E, av, s, aw, ax, ay, F, G, az, d, j int32
	var aA, H, aB, I, aC, aD, h, J, K, L, aE, t, aF, aG, aH, N int32
	var e, O, P, aI, aJ, Q, R, i, aK, u, aL, aM, aN, S, f, T int32
	var U, V, aO, aP, W, aQ, aR, z, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, k, l, n, ai, o, v, aj, ak, al, p int32
	var aS int64
	_, _ = as, ay
	A = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	an = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	if l3 == A {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, s+94797, b)
	a = m.M
a:
	al = m.G1
	Fn7008(m, al+77268, 333, al+4278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[181])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto r
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	h = aC
s:
	if h != 0 {
		goto t
	}
	J = 0
	k = J
	l = d
	n = J
c:
	Fn6965(m, l)
	a = m.M
	Fn6965(m, n)
	a = m.M
	Fn6965(m, k)
	a = m.M
	ai = m.G1
	Fn7008(m, ai+77268, 338, ai+4278)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		p = o
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	az = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = az
	goto g
w:
	if g == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	at = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[180])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if E == 0 {
		goto v
	}
	av = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = av
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	y = 0
	ao = m.G1
	ap = Fn7196(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, ao+77959, y)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < y {
		goto w
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, q+94797, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aD = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	h = aD
	goto s
t:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aE = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[182])))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = m.G20
	if aG == aH {
		e = t
		goto z
	}
	N = Fn7239(m, t, aF)
	a = m.M
	if N == 0 {
		goto i
	}
	e = N
z:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto j
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G31
	if aI != aJ {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
	i = c
k:
	aK = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[182])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aN = m.G20
	if aM == aN {
		f = u
		goto B
	}
	S = Fn7239(m, u, aL)
	a = m.M
	if S == 0 {
		goto l
	}
	f = S
B:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	V = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	z = 2
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = 25
	Z = 31
	aa = 7
	ab = Fn7240(m, b+64, 4, aQ+aR+z, X<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(z)%32))&aa|(W<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(W)>>(uint(z)%32))&aa))
	a = m.M
	if ab != 0 {
		goto C
	}
	ac = f
D:
	k = ac
	l = e
	n = 0
	goto c
i:
	ah = 0
	k = ah
	l = ah
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = ab
	goto u
A:
	R = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if R != 0 {
		i = R
		goto k
	}
	ac = 0
	goto D
}
func Fn7280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, al, b, am, s, t, z, u, an, ao, f, n, ap, aq, ar, o int32
	var A, e, B, as, v, at, h, C, p, au, av, aw, D, E, F, ax int32
	var ay, az, G, d, aA, H, aB, I, aC, aD, c, q, J, K, L, aE int32
	var aF, i, N, O, aG, aH, w, x, P, Q, R, S, j, g, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, k, r, ai int32
	var aj, ak, l int32
	var aI int64
	_, _ = ar, aw
	y = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	am = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == y {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+94797, b)
	a = m.M
b:
	ak = m.G1
	Fn7008(m, ak+14180, 573, ak+4278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = k
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		l = k
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	ah = m.G1
	Fn7008(m, ah+14180, 581, ah+4278)
	a = m.M
	k = 0
	goto i
d:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[187])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto r
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	c = aC
s:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto t
	}
	if 1073741823 < q {
		goto j
	}
	J = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
u:
	L = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aF, b+64, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if i == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G21
	if aG == aH {
		goto w
	}
	j = c
	g = 0
	T = b + 68
	U = -2147483646
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	V = 0
	W = Fn7000(m, j, T, U, V)
	a = m.M
	if g == V {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if W == 0 {
		goto a
	}
	k = W
	goto i
y:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto z
	}
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, F, ay)
	a = m.M
	if az == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn7015(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	d = G
	goto d
A:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
f:
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[185])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[186])))
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, v, at)
	a = m.M
	if h == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	d = h
	goto d
g:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto f
h:
	u = 0
	an = m.G1
	ao = Fn7196(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, an+14244, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < u {
		goto A
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 14244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+94797, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
r:
	aD = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	c = aD
	goto s
n:
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto a
v:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto a
	}
	ag = c
	goto n
t:
	if 1073741823 < q {
		goto a
	}
	ad = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ag = d
		goto n
	}
	goto a
w:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	j = w
	g = x
	T = b + 64
	U = 3
	goto x
}
func Fn7336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, F, am, k, G, u, H, v, I, w, an, ao, x, J, y int32
	var K, l, ap, aq, ar, z, as, at, L, A, B, N, au, O, P, C int32
	var f, g, av, aw, ax, ay, Q, az, R, aA, n, aB, S, aC, aD, c int32
	var h, aE, T, aF, U, aG, aH, d, V, W, X, D, E, Y, Z, aa int32
	var ab, o, p, ac, ad, e, q, ae, af, i, r, aI, aJ, aK, s, ag int32
	var ah, t, ai, aj, ak, j int32
	var aL int64
	_, _ = ar, aK
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aL = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 57850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+94797, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ak = m.G1
	Fn7008(m, ak+57770, 1034, ak+4278)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 57850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24961
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+94797, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	az = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[192])))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if S == 0 {
		goto t
	}
	aC = m.T0[S].(func(*base.Module, int32, int32) int32)(m, n, R)
	a = m.M
	c = aC
u:
	h = 0
	if c == h {
		D = h
		E = h
		goto j
	}
	aE = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[193])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if U == 0 {
		goto v
	}
	aG = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	d = aG
w:
	if d != 0 {
		goto x
	}
	D = 0
	E = c
j:
	Fn6965(m, E)
	a = m.M
	Fn6965(m, D)
	a = m.M
	Y = m.G1
	Fn7008(m, Y+57770, 1035, Y+4278)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		o = h
		p = Z
		goto k
	}
	e = h
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		j = e
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		j = e
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = e
	goto d
l:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
z:
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	if au == 0 {
		i = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto z
	}
	C = O
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
A:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av == 0 {
		i = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aw != 0 {
		goto B
	}
	i = f + 1
	goto a
o:
	z = 0
	as = m.G1
	at = Fn7196(m, l3, G, b+56, z, b+72, l2, k, as+57850, z)
	a = m.M
	if at < z {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	an = m.G1
	ao = Fn7196(m, l3, G, b+56, w, b+72, l2, k, an+57850, w)
	a = m.M
	if ao < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto i
B:
	ax = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ax == 0 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ay == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto A
	}
	goto e
t:
	aD = m.Env.PyObject_GetAttr(m, n, R)
	a = m.M
	c = aD
	goto u
k:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		e = o
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		e = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = o
	goto g
G:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	o = X
	p = n
	goto k
v:
	aH = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	d = aH
	goto w
x:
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
	X = m.Env.PyNumber_TrueDivide(m, d, aA)
	a = m.M
	if X != 0 {
		goto G
	}
	D = d
	E = 0
	goto j
}
func Fn7428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, au, y, z, e, h, p, A, B, q, av, aw, C, D, E int32
	var r, s, t, F, G, u, H, v, ax, I, J, ay, az, w, K, x int32
	var L, N, aA, aB, f, O, P, Q, R, S, T, U, V, i, W, c int32
	var X, Y, aC, aD, d, Z, aa, aE, ab, aF, ac, aG, j, aH, aI, aJ int32
	var aK, ad, k, ae, af, ag, ah, ai, aj, g, ak, al, am, an, l, aL int32
	var aM, aN, n, ao, ap, aq, ar, as, o int32
	var aO int64
	_, _ = aJ, aN
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	au = m.G1
	y = 1
	if y < l2 {
		goto n
	}
	z = y
o:
	e = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	aO = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aO
	if l3 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto f
	}
	if l2 == 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
p:
	B = 1
	if l2 < B {
		goto r
	}
	q = B
s:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+87)))
	if aw&4 == 0 {
		goto t
	}
	C = 2
	D = l1 + l2<<(uint(C)%32)
	E = q << (uint(C) % 32)
	r = b + 72 + E
	s = 0
u:
	t = s << 2
	F = *(*int32)(unsafe.Add(a, uint32(l3+16+t)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G == 0 {
		goto v
	}
	u = r + 4
	H = G
	v = b + 64 + E
w:
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if ax == F {
		goto x
	}
	I = 4
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J != 0 {
		u = u + I
		H = J
		v = v + I
		goto w
	}
v:
	ay = m.G1
	az = Fn7422(m, F, b+72, r, b+68, ay+74495)
	a = m.M
	switch az + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto y
	}
g:
	N = s + 1
	if N != h {
		s = N
		goto u
	}
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < l2 {
		c = f
		goto c
	}
	O = (1 - l2) & 7
	if O == 0 {
		T = l2
		goto A
	}
	P = l2
	Q = O
B:
	if f == 0 {
		goto h
	}
	R = P + 1
	S = Q + -1
	if S != 0 {
		P = R
		Q = S
		goto B
	}
	T = R
A:
	if uint32(l2+6) < 7 {
		c = f
		goto c
	}
	U = T + -1
C:
	if f == 0 {
		goto h
	}
	V = U + 8
	if V != 0 {
		U = V
		goto C
	}
	c = f
c:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
D:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aD, b+72, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		goto d
	}
	aE = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[196])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if ac == 0 {
		goto E
	}
	aG = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, d)
	a = m.M
	ad = aG
F:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad < 0 {
		goto G
	}
	if 1073741823 < k {
		goto j
	}
	ae = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		g = af
		goto k
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	g = ah
k:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		o = g
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = g
e:
	m.G0 = b + 80
	return o
n:
	z = l2
	goto o
a:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	as = m.G1
	Fn7375(m, as+74020, 83, as+1612)
	a = m.M
	o = 0
	goto e
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if n == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, l+94797, b+32)
	a = m.M
	goto b
d:
	aj = m.G1
	Fn7375(m, aj+74020, 84, aj+1612)
	a = m.M
	g = 0
	goto k
E:
	aK = m.Env.PyObject_SetAttr(m, c, ab, d)
	a = m.M
	ad = aK
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, j+94797, b)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	c = i
	goto c
r:
	q = l2
	goto s
t:
	aA = m.G1
	aB = Fn7423(m, l3, b+72, b+64, q, h, aA+74495, 1)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto z
y:
	x = *(*int32)(unsafe.Add(a, uint32(D+t)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto g
x:
	w = *(*int32)(unsafe.Add(a, uint32(D+t)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	goto g
G:
	if 1073741823 < k {
		goto d
	}
	ai = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
}
func Fn7816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, B, as, u, v, C, w, D, at, au, E, av, F, aw, G int32
	var x, ax, k, ay, az, aA, l, H, I, n, J, y, z, K, aB, L int32
	var aC, N, f, O, o, A, P, aD, Q, R, c, aE, g, aF, S, T int32
	var U, aG, aH, aI, p, V, W, X, aJ, Y, Z, aa, ab, d, ac, ad int32
	var aK, q, aL, aM, ae, aN, r, af, ag, h, ah, ai, aj, ak, al, am int32
	var e, s, an, ao, t, ap, aq, i int32
	var aO, j int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 43927
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 7248
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = g + 24961
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+94797, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	X = m.G1
	Fn7722(m, X+43897, 5, X+1923)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		i = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		i = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn7722(m, ah+43897, 5, ah+1923)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = h
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
y:
	aK = m.G2
	q = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[201])))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[202])))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[204])))
	r = Fn7819(m, aL, aK+4241, aM, d, ae, ae, aN)
	a = m.M
	if r == 0 {
		h = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = r
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = r
		goto l
	}
	e = r
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	Y = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if Y != 0 {
		d = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto h
d:
	O = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[199])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[200])))
	if P < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aD != 44 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[200]))) = R
	c = *(*int32)(unsafe.Add(a, uint32(Q+895716+R<<2)+500))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	aE = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	at = m.G1
	au = Fn7817(m, l3, l1+l2<<2, b+56, b+72, l2, u, at+43927)
	a = m.M
	if au < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto A
	}
	av = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < F {
		goto B
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = F + 1
B:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 43927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, k+94797, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aB = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < L {
		goto F
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = L + 1
F:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	f = N
	goto d
z:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = n
	goto o
r:
	S = g + 7675
	goto s
t:
	T = 1
	goto u
v:
	U = g + 95378
	goto w
}
func Fn8327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ak, b, al, v, w, A, am, an, e, n, ao, ap, aq, o, B int32
	var c, C, ar, x, as, h, D, p, at, au, av, E, F, G, aw, ax int32
	var ay, H, I, f, J, K, L, N, O, az, aA, P, Q, R, S, aB int32
	var y, aC, i, T, U, aD, aE, aF, V, g, W, X, Y, Z, aa, aG int32
	var aH, ab, ac, ad, aI, q, ae, r, s, af, ag, d, ah, aJ, t, u int32
	var j, k, ai, aj, l int32
	var aK int64
	_, _ = aq, av
	z = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == z {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 4667
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+94797, b)
	a = m.M
b:
	I = m.G1
	Fn8063(m, I+4657, 355, I+1558)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		l = j
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
e:
	if u == 0 {
		l = t
		goto c
	}
	j = t
	k = u
	goto d
a:
	ah = m.G1
	Fn8063(m, ah+4657, d, ah+1558)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = 0
	u = aJ
	goto e
f:
	J = m.Env.PyObject_IsInstance(m, c, f)
	a = m.M
	if J != -1 {
		goto s
	}
	r = f
	s = 373
t:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		d = s
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		d = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	d = s
	goto a
u:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto j
	}
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, G, ax)
	a = m.M
	if ay != 0 {
		goto v
	}
	d = 373
	goto a
w:
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[206])))
	x = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ar, x, as)
	a = m.M
	if h == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		f = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	f = h
	goto f
h:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto g
i:
	am = m.G1
	an = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, v, am+4667)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an < 0 {
		goto w
	}
	if l2 != 0 {
		c = e
		goto g
	}
	if e != 0 {
		c = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 4667
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+94797, b+32)
	a = m.M
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
j:
	H = Fn8070(m, x)
	a = m.M
	if H != 0 {
		f = H
		goto f
	}
	d = 373
	goto a
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if J == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
A:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), O)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if P != 0 {
		j = P
		k = c
		goto d
	}
	d = 374
	goto a
z:
	S = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[206])))
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[208])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
	a = m.M
	if i == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		g = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	g = i
m:
	W = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	if W != -1 {
		goto C
	}
	r = g
	s = 375
	goto t
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto n
	}
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, U, aE)
	a = m.M
	if aF != 0 {
		goto D
	}
	d = 375
	goto a
n:
	V = Fn8070(m, y)
	a = m.M
	if V != 0 {
		g = V
		goto m
	}
	d = 375
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
C:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if W == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
F:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aH, b+56, int32(-2147483647), aa)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ab != 0 {
		j = ab
		k = c
		goto d
	}
	d = 376
	goto a
E:
	aI = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[209])))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		t = q
		u = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	t = q
	u = c
	goto e
}
func Fn8335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, G, ap, n, H, x, I, y, J, aq, ar, z, K, A, L int32
	var o, as, at, au, av, aw, N, B, C, O, ax, P, Q, D, g, h int32
	var ay, az, aA, aB, R, aC, S, aD, c, aE, T, aF, aG, d, j, aH int32
	var U, aI, V, aJ, aK, e, E, i, W, X, F, Y, Z, aa, ab, ac int32
	var p, q, ad, ae, r, s, af, ag, f, t, ah, ai, k, u, aL, aM int32
	var aN, v, aj, ak, w, al, am, an, l int32
	var aO int64
	_, _ = au, aN
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	aO = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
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
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 5414
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+94797, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	an = m.G1
	Fn8063(m, an+5389, 423, an+1558)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 5414
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+94797, b+32)
	a = m.M
	goto b
r:
	k = g + 2
	goto a
s:
	k = g + 3
	goto a
e:
	aC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[214])))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto t
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	d = aF
u:
	j = 0
	if d == j {
		p = j
		q = j
		goto g
	}
	aH = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[214])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if V == 0 {
		goto v
	}
	aJ = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	e = aJ
w:
	E = 0
	if e == E {
		p = E
		q = E
		goto g
	}
	i = m.Env.PyNumber_Rshift(m, e, aD)
	a = m.M
	if i != 0 {
		goto x
	}
	p = 0
	q = e
g:
	Fn8022(m, d)
	a = m.M
	Fn8022(m, q)
	a = m.M
	Fn8022(m, p)
	a = m.M
	ad = m.G1
	Fn8063(m, ad+5389, 434, ad+1558)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		f = j
		goto h
	}
	r = ae
	s = j
y:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		f = s
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		f = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = s
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		l = f
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ah {
		l = f
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ai
	if ai != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = f
	goto d
k:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto z
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
A:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		k = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto A
	}
	D = P
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = D
	h = b + 72 + D<<2
B:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay == 0 {
		k = g
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if az != 0 {
		goto C
	}
	k = g + 1
	goto a
o:
	av = m.G1
	aw = Fn8248(m, l3, H, b+56, b+72, l2, n, av+5414)
	a = m.M
	if aw < 0 {
		goto b
	}
	goto k
i:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aq = m.G1
	ar = Fn8248(m, l3, H, b+56, b+72, l2, n, aq+5414)
	a = m.M
	if ar < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto j
C:
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aA == 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aB == 0 {
		goto s
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto B
	}
	goto e
t:
	aG = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	d = aG
	goto u
v:
	aK = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	e = aK
	goto w
x:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	F = 0
	Y = Fn8336(m, d, i, F)
	a = m.M
	if Y == F {
		p = i
		q = F
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	r = c
	s = Y
	goto y
}
func Fn8365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, w, x, A, an, ao, g, q, ap, aq, ar, r, B int32
	var c, as, C, at, D, au, s, av, aw, ax, E, F, ay, d, j, az int32
	var G, aA, H, aB, aC, h, I, J, K, aD, t, aE, aF, aG, L, e int32
	var N, O, aH, aI, P, Q, i, aJ, u, aK, aL, aM, R, f, S, T int32
	var U, aN, aO, V, aP, aQ, y, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, k, l, n, ah, o, v, ai, aj, ak, p int32
	var aR int64
	_, _ = ar, ax
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+94797, b)
	a = m.M
a:
	ak = m.G1
	Fn8063(m, ak+77308, 598, ak+1558)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[217])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto r
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	I = 0
	k = I
	l = d
	n = I
c:
	Fn8022(m, l)
	a = m.M
	Fn8022(m, n)
	a = m.M
	Fn8022(m, k)
	a = m.M
	ah = m.G1
	Fn8063(m, ah+77308, 599, ah+1558)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		p = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	ay = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ay
	goto g
w:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[216])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if D == 0 {
		goto v
	}
	au = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = au
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	an = m.G1
	ao = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+77959)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto w
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+94797, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aC = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	h = aC
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aD = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[218])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = m.G20
	if aF == aG {
		e = t
		goto z
	}
	L = Fn8249(m, t, aE)
	a = m.M
	if L == 0 {
		goto i
	}
	e = L
z:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G20
	if aH != aI {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	i = c
k:
	aJ = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[218])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = m.G20
	if aL == aM {
		f = u
		goto B
	}
	R = Fn8249(m, u, aK)
	a = m.M
	if R == 0 {
		goto l
	}
	f = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn8292(m, b+64, 4, aP+aQ+y, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(y)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
D:
	k = ab
	l = e
	n = 0
	goto c
i:
	ag = 0
	k = ag
	l = ag
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = aa
	goto u
A:
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	ab = 0
	goto D
}
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, w, x, A, an, ao, g, q, ap, aq, ar, r, B int32
	var c, as, C, at, D, au, s, av, aw, ax, E, F, ay, d, j, az int32
	var G, aA, H, aB, aC, h, I, J, K, aD, t, aE, aF, aG, L, e int32
	var N, O, aH, aI, P, Q, i, aJ, u, aK, aL, aM, R, f, S, T int32
	var U, aN, aO, V, aP, aQ, y, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, k, l, n, ah, o, v, ai, aj, ak, p int32
	var aR int64
	_, _ = ar, ax
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, s+94797, b)
	a = m.M
a:
	ak = m.G1
	Fn8063(m, ak+77684, 671, ak+1558)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	j = 0
	if d == j {
		k = j
		l = j
		n = j
		goto c
	}
	az = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[217])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if H == 0 {
		goto r
	}
	aB = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	I = 0
	k = I
	l = d
	n = I
c:
	Fn8022(m, l)
	a = m.M
	Fn8022(m, n)
	a = m.M
	Fn8022(m, k)
	a = m.M
	ah = m.G1
	Fn8063(m, ah+77684, 672, ah+1558)
	a = m.M
	o = j
u:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = o
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		p = o
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		p = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = o
	goto b
v:
	ay = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ay
	goto g
w:
	if g == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	as = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[216])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if D == 0 {
		goto v
	}
	au = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = au
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	c = r
	goto d
f:
	an = m.G1
	ao = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, w, an+77959)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto w
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 77959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+94797, b+32)
	a = m.M
	goto a
p:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
r:
	aC = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	h = aC
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aD = m.G1
	t = m.Env.PyObject_Str(m, h)
	a = m.M
	if t == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[218])))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = m.G20
	if aF == aG {
		e = t
		goto z
	}
	L = Fn8249(m, t, aE)
	a = m.M
	if L == 0 {
		goto i
	}
	e = L
z:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G20
	if aH != aI {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		i = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	i = c
k:
	aJ = m.G1
	u = m.Env.PyObject_Repr(m, i)
	a = m.M
	if u == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[218])))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aM = m.G20
	if aL == aM {
		f = u
		goto B
	}
	R = Fn8249(m, u, aK)
	a = m.M
	if R == 0 {
		goto l
	}
	f = R
B:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	U = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	y = 2
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = 25
	Y = 31
	Z = 7
	aa = Fn8292(m, b+64, 4, aP+aQ+y, W<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(W)>>(uint(y)%32))&Z|(V<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(V)>>(uint(y)%32))&Z))
	a = m.M
	if aa != 0 {
		goto C
	}
	ab = f
D:
	k = ab
	l = e
	n = 0
	goto c
i:
	ag = 0
	k = ag
	l = ag
	n = h
	goto c
l:
	k = 0
	l = e
	n = i
	goto c
C:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	o = aa
	goto u
A:
	Q = m.Env.PyObject_Str(m, c)
	a = m.M
	if Q != 0 {
		i = Q
		goto k
	}
	ab = 0
	goto D
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, aj, t, u, A, ak, al, e, o, am, an, ao, p, B int32
	var d, C, ap, v, aq, h, D, q, ar, as, at, E, F, G, au, av int32
	var aw, H, c, w, ax, I, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, r, J, f, aJ, aK, i, j, K, L, N, O, P, Q, aL, aM int32
	var x, y, R, S, T, U, V, k, g, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, l, s, af, ag, ah, n int32
	var aN int64
	_, _ = ao, at
	z = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aj = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	if l3 == z {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 64162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, q+94797, b)
	a = m.M
b:
	ah = m.G1
	Fn8063(m, ah+64140, 1402, ah+1558)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		n = l
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		n = l
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = l
	goto c
a:
	ae = m.G1
	Fn8063(m, ae+64140, 1410, ae+1558)
	a = m.M
	l = 0
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G20
	if w != ax {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		f = d
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	f = d
j:
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[222])))
	i = m.Env.PyUnicode_Concat(m, aK, f)
	a = m.M
	if i != 0 {
		goto t
	}
	j = f
u:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
v:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto w
	}
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_GivenExceptionMatches(m, G, av)
	a = m.M
	if aw == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	H = Fn8070(m, v)
	a = m.M
	if H == 0 {
		goto a
	}
	c = H
	goto d
x:
	if e == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
e:
	C = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[206])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[221])))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ap, v, aq)
	a = m.M
	if h == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	d = p
	goto e
h:
	ak = m.G1
	al = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, t, ak+64162)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto x
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 64162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+94797, b+32)
	a = m.M
	goto b
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
t:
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
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G21
	if aL == aM {
		goto A
	}
	V = b + 60
	k = c
	g = 0
	W = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	X = Fn8056(m, k, V, W)
	a = m.M
	if g == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if X != 0 {
		l = X
		goto i
	}
	goto a
s:
	ay = m.G34
	if w != ay {
		goto C
	}
	az = m.G34
	aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aB
o:
	J = 0
	if r == J {
		j = J
		goto u
	}
	f = r
	goto j
C:
	aC = m.G33
	if w == aC {
		aD = m.G33
		aE = *(*int32)(unsafe.Add(a, uint32(aD)+44))
		aF = m.T0[aE].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aF
		goto o
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[218])))
	aI = m.Env.PyObject_Format(m, d, aH)
	a = m.M
	r = aI
	goto o
A:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
D:
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = S + 1
E:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	V = b + 56
	k = x
	g = y
	W = 2
	goto B
}
func Fn8454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ad, b, ae, v, w, z, af, ag, h, q, ah, ai, aj, r, A int32
	var e, ak, B, al, C, am, s, an, ao, ap, D, E, aq, d, k, ar int32
	var F, as, G, at, au, av, aw, H, ax, ay, az, I, J, c, K, L int32
	var aA, aB, aC, aD, N, O, P, i, Q, aE, R, aF, S, aG, aH, f int32
	var T, aI, U, aJ, V, aK, aL, g, W, X, l, x, j, n, o, Y int32
	var Z, t, u, aa, ab, ac, p int32
	var aM int64
	var aN float64
	_, _ = aj, ap
	y = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ae = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 65294
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, s+94797, b)
	a = m.M
b:
	ac = m.G1
	Fn8063(m, ac+65270, 1479, ac+1558)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	k = 0
	if d == k {
		n = k
		o = k
		goto d
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[224])))
	as = m.G12
	if d == F {
		c = as
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G34
	if G != at {
		goto q
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	av = m.G11
	aw = m.G12
	if au&1 != 0 {
		goto r
	}
	H = av
s:
	c = H
e:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G12
	if c == aA {
		goto k
	}
	aB = m.G11
	if c == aB {
		goto k
	}
	aC = m.G5
	if c != aC {
		goto t
	}
k:
	aD = m.G12
	P = base.B2i32(c == aD)
u:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if P == 0 {
		goto v
	}
	if 1073741823 < i {
		goto l
	}
	Q = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aE = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[225])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if S == 0 {
		goto w
	}
	aG = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	f = aG
x:
	T = 0
	if f != 0 {
		goto y
	}
	n = T
	o = T
d:
	Fn8022(m, o)
	a = m.M
	Fn8022(m, n)
	a = m.M
	Y = m.G1
	Fn8063(m, Y+65270, 1481, Y+1558)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		p = k
		goto c
	}
	t = Z
	u = k
z:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		p = u
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		p = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = u
	goto c
A:
	aq = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	d = aq
	goto i
B:
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[223])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto A
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	e = r
	goto f
h:
	af = m.G1
	ag = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, v, af+65294)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto B
	}
	if l2 != 0 {
		e = h
		goto f
	}
	if h != 0 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 65294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+94797, b+32)
	a = m.M
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
q:
	ax = m.G33
	if G != ax {
		goto E
	}
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ay = m.G11
	az = m.G12
	if base.F64_eq(aN, float64(0)) != 0 {
		goto F
	}
	I = ay
G:
	c = I
	goto e
r:
	H = aw
	goto s
E:
	J = m.Env.PyObject_RichCompare(m, d, F, int32(2))
	a = m.M
	if J != 0 {
		c = J
		goto e
	}
	n = 0
	o = d
	goto d
F:
	I = az
	goto G
t:
	N = 0
	O = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if O < N {
		n = c
		o = N
		goto d
	}
	P = O
	goto u
a:
	t = e
	u = j
	goto z
m:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = x
	goto a
y:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[226])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto H
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	g = aK
I:
	if g != 0 {
		goto J
	}
	n = f
	o = 0
	goto d
v:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		x = c
		goto m
	}
	j = c
	goto a
w:
	aH = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	f = aH
	goto x
H:
	aL = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	g = aL
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		j = g
		goto a
	}
	x = g
	goto m
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ad, b, ae, v, w, z, af, ag, h, q, ah, ai, aj, r, A int32
	var e, ak, B, al, C, am, s, an, ao, ap, D, E, aq, d, k, ar int32
	var F, as, G, at, au, av, aw, H, ax, ay, az, I, J, c, K, L int32
	var aA, aB, aC, aD, N, O, P, i, Q, aE, R, aF, S, aG, aH, f int32
	var T, aI, U, aJ, V, aK, aL, g, W, X, l, x, j, n, o, Y int32
	var Z, t, u, aa, ab, ac, p int32
	var aM int64
	var aN float64
	_, _ = aj, ap
	y = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ae = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 65294
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 95378
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, s+94797, b)
	a = m.M
b:
	ac = m.G1
	Fn8063(m, ac+65231, 2273, ac+1558)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
i:
	k = 0
	if d == k {
		n = k
		o = k
		goto d
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[224])))
	as = m.G12
	if d == F {
		c = as
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G34
	if G != at {
		goto q
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	av = m.G11
	aw = m.G12
	if au&1 != 0 {
		goto r
	}
	H = av
s:
	c = H
e:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G12
	if c == aA {
		goto k
	}
	aB = m.G11
	if c == aB {
		goto k
	}
	aC = m.G5
	if c != aC {
		goto t
	}
k:
	aD = m.G12
	P = base.B2i32(c == aD)
u:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if P == 0 {
		goto v
	}
	if 1073741823 < i {
		goto l
	}
	Q = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aE = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[225])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if S == 0 {
		goto w
	}
	aG = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	f = aG
x:
	T = 0
	if f != 0 {
		goto y
	}
	n = T
	o = T
d:
	Fn8022(m, o)
	a = m.M
	Fn8022(m, n)
	a = m.M
	Y = m.G1
	Fn8063(m, Y+65231, 2275, Y+1558)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		p = k
		goto c
	}
	t = Z
	u = k
z:
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		p = u
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		p = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = u
	goto c
A:
	aq = m.Env.PyObject_GetAttr(m, e, B)
	a = m.M
	d = aq
	goto i
B:
	if h == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[223])))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto A
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, e, B)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	e = r
	goto f
h:
	af = m.G1
	ag = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, v, af+65294)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto B
	}
	if l2 != 0 {
		e = h
		goto f
	}
	if h != 0 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 65294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, q+94797, b+32)
	a = m.M
	goto b
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
q:
	ax = m.G33
	if G != ax {
		goto E
	}
	aN = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ay = m.G11
	az = m.G12
	if base.F64_eq(aN, float64(0)) != 0 {
		goto F
	}
	I = ay
G:
	c = I
	goto e
r:
	H = aw
	goto s
E:
	J = m.Env.PyObject_RichCompare(m, d, F, int32(2))
	a = m.M
	if J != 0 {
		c = J
		goto e
	}
	n = 0
	o = d
	goto d
F:
	I = az
	goto G
t:
	N = 0
	O = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if O < N {
		n = c
		o = N
		goto d
	}
	P = O
	goto u
a:
	t = e
	u = j
	goto z
m:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = x
	goto a
y:
	aI = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[226])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if V == 0 {
		goto H
	}
	aK = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	g = aK
I:
	if g != 0 {
		goto J
	}
	n = f
	o = 0
	goto d
v:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		x = c
		goto m
	}
	j = c
	goto a
w:
	aH = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	f = aH
	goto x
H:
	aL = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	g = aL
	goto I
J:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if l != 0 {
		j = g
		goto a
	}
	x = g
	goto m
}
func Fn8572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, av, b, H, aw, ax, ay, I, J, K, L, q, g, N, az, aA int32
	var u, O, P, aB, k, Q, c, l, v, aC, aD, aE, n, R, aF, o int32
	var S, T, w, U, V, j, aG, aH, aI, aJ, aK, x, W, aL, y, z int32
	var X, aM, Y, Z, aN, A, aO, B, aa, aP, C, aQ, aR, D, ab, ac int32
	var E, ad, aS, r, p, F, ae, af, e, aT, aU, ag, s, ah, G, ai int32
	var aj, ak, aV, aW, d, h, al, am, an, ao, ap, aq, aX, aY, aZ, ar int32
	var as, at, au, f, i int32
	_ = aZ
	t = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G32
	ax = m.G9
	ay = m.G1
	I = base.B2i32(H != ax) & base.B2i32(H != aw)
	if I != 0 {
		goto q
	}
	J = m.Env.PyDict_Size(m, l1)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K <= 1073741823 {
		goto r
	}
	c = l1
	l = J
c:
	j = 0
f:
	if I != 0 {
		goto s
	}
	aG = m.Env.PyDict_Size(m, c)
	a = m.M
	if l == aG {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+42663)
	a = m.M
	r = j
	p = -1
g:
	if p < 0 {
		f = c
		goto a
	}
	if p != 0 {
		d = r
		goto h
	}
i:
	F = 0
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		i = F
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		i = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = F
b:
	m.G0 = b + 48
	return i
a:
	Fn8518(m, f)
	a = m.M
	i = -1
	goto b
j:
	v = 0
	aC = m.G4
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_ExceptionMatches(m, aD)
	a = m.M
	if aE == v {
		f = v
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.Env.PyTuple_Pack(m, int32(1), b)
	a = m.M
	if n == 0 {
		f = v
		goto a
	}
	R = 0
	aF = m.G9
	o = m.Env.PyObject_Call(m, aF, n, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if o == 0 {
		f = R
		goto a
	}
	w = Fn8571(m, l0, o)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		i = w
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		i = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = w
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[227])))
	if L == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	q = 0
	g = m.Env.PyObject_VectorcallMethod(m, L, b+44, int32(-2147483647), q)
	a = m.M
	if g == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = m.G31
	if N != az {
		goto v
	}
	c = g
	l = q
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
	c = l1
	l = J
	goto c
d:
	Q = 0
	if k == Q {
		goto j
	}
	c = k
	l = Q
	goto c
u:
	aB = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	k = aB
	goto d
v:
	aA = m.G30
	if N == aA {
		c = g
		l = q
		goto c
	}
	u = m.Env.PyObject_GetIter(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		k = u
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		k = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = u
	goto d
l:
	if al != 1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq + 42142
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, aq+95283, b+16)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		f = c
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = c
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = m.Env.PyDict_SetDefaultRef(m, l0, d, h, int32(0))
	a = m.M
	if al != 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		j = d
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		j = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto f
e:
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&4 == 0 {
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ag != 2 {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
A:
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	d = s
	goto h
s:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G31
	if Z != aN {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aO <= A {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(c+16+A<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa < 1073741824 {
		ac = aa
		E = B
		goto p
	}
	e = B
	goto e
t:
	aK = m.Env.PyDict_Next(m, c, b+28, b+44, b+40)
	a = m.M
	if aK == 0 {
		r = j
		p = 0
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		y = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aL
C:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		Y = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = aM
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	r = y
	p = 1
	goto g
E:
	ad = m.Env.PyIter_Next(m, c)
	a = m.M
	if ad != 0 {
		e = ad
		goto e
	}
	aS = Fn8582(m)
	a = m.M
	r = j
	p = aS
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
	e = E
	goto e
B:
	aP = m.G30
	if Z != aP {
		goto E
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= C {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aR+C<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741824 <= ab {
		e = D
		goto e
	}
	ac = ab
	E = D
	goto p
x:
	aV = Fn8584(m, e, b+36, b+32)
	a = m.M
	if aV != 0 {
		f = c
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = aW
	goto h
y:
	if ag < 0 {
		f = c
		goto a
	}
	Fn8583(m, e)
	a = m.M
	f = c
	goto a
	goto l
}
func Fn9562(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, g, I, J, K, L, N, O, P, Q, s, e, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, t, h, ad, ae, af int32
	var ag, ah, ai, aj, ak, u, j, al, am, an, ao, ap, aq, ar, v, l int32
	var as, at, au, av, aw, ax, w, k, ay, az, aA, aB, aC, aD, aE, x int32
	var i, aF, aG, aH, aI, aJ, aK, aL, aM, y, d, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, z, f, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, A, n, a8, a9, ba, bb, bc, B, C, D, p, E, q, F int32
	var G, o int32
	var bd int64
	H = m.G0
	b = H - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	g = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	s = Fn9583(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	t = Fn9583(m, b+40, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	u = Fn9583(m, b+36, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252]))) = u
	if u == 0 {
		goto a
	}
	j = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[257])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	v = Fn9583(m, b+32, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[259]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[262])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[263])))
	w = Fn9583(m, b+28, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[264]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[233])))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	x = Fn9583(m, b+24, b+48, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[269]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[233])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	y = Fn9583(m, b+20, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	z = Fn9583(m, b+16, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	bd = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288])))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[289])))
	A = Fn9583(m, b+12, b+48, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292])))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293])))
	B = Fn9583(m, b+8, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[294]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn9938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[296])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 49719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+94797, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ag = m.G1
	Fn9890(m, ag+49598, 34, ag+981)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 49719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+94797, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[297])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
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
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	ao = m.G1
	ap = Fn9931(m, l3, A, b+56, b+72, l2, k, ao+49719)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn9931(m, l3, A, b+56, b+72, l2, k, aj+49719)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn9890(m, X+49598, 40, X+981)
	a = m.M
	g = 0
	goto l
}
func Fn10305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, y, ag, k, z, r, A, s, B, ah, ai, t, C, u, D int32
	var l, aj, ak, al, am, an, E, v, w, F, ao, G, H, x, e, f int32
	var ap, aq, ar, as, I, h, c, J, at, au, d, K, L, av, N, aw int32
	var O, ax, ay, P, n, Q, R, S, T, U, V, g, W, X, Y, Z int32
	var i, o, az, aA, aB, p, aa, ab, q, ac, ad, ae, j int32
	var aC int64
	_, _ = al, aB
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aC = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 11240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+94797, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ae = m.G1
	Fn10200(m, ae+11180, 180, ae+1213)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 11240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+94797, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto f
	}
	av = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[302])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if O == 0 {
		goto u
	}
	ax = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, d)
	a = m.M
	P = ax
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if P < 0 {
		goto w
	}
	if 1073741823 < n {
		goto k
	}
	Q = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		g = R
		goto l
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	g = T
l:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		j = g
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
y:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto y
	}
	x = G
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 72 + x<<2
z:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if ap == 0 {
		i = e
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aq != 0 {
		goto A
	}
	i = e + 1
	goto a
o:
	am = m.G1
	an = Fn10285(m, l3, z, b+56, b+72, l2, k, am+11240)
	a = m.M
	if an < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ah = m.G1
	ai = Fn10285(m, l3, z, b+56, b+72, l2, k, ah+11240)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	ar = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ar == 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if as == 0 {
		goto s
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto z
	}
	goto e
f:
	V = m.G1
	Fn10200(m, V+11180, 186, V+1213)
	a = m.M
	g = 0
	goto l
u:
	ay = m.Env.PyObject_SetAttr(m, c, N, d)
	a = m.M
	P = ay
	goto v
w:
	if 1073741823 < n {
		goto f
	}
	U = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
}
func Fn10800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, as, b, d, x, y, f, z, A, at, v, w, B, C, D, au int32
	var av, g, E, F, G, H, I, J, K, L, N, O, q, P, r, aw int32
	var ax, ay, j, az, Q, aA, R, aB, aC, h, p, aD, S, aE, T, aF int32
	var aG, c, U, V, e, aH, W, aI, aJ, X, aK, aL, aM, aN, Y, Z int32
	var aa, ab, ac, ad, k, l, ae, af, s, t, ag, ah, o, ai, aj, ak int32
	var al, am, u, aO, aP, aQ, an, ao, ap, aq, ar, n int32
	var aR int64
	_, _ = ay, aQ
	i = 0
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		n = i
		goto b
	}
	x = 1
	if x < l2 {
		goto p
	}
	y = x
q:
	f = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if f != 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		n = i
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		am = i
		goto f
	}
	n = i
b:
	m.G0 = b + 80
	return n
a:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	ar = m.G1
	Fn10677(m, ar+44036, 460, ar+4210)
	a = m.M
	n = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 44148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+94797, b+32)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = am
	goto b
r:
	at = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto j
	}
	if l2 == 0 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
s:
	C = 1
	if l2 < C {
		goto u
	}
	D = C
v:
	au = m.G1
	av = Fn10779(m, l3, l1+l2<<2, b+64, d, b+76, D, v, au+44148, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av < 0 {
		goto w
	}
	if 0 < l2 {
		j = g
		goto d
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto x
	}
	F = l2
	G = E
y:
	if g == 0 {
		goto i
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto y
	}
	J = H
x:
	if uint32(l2+6) < 7 {
		j = g
		goto d
	}
	K = J + -1
z:
	if g == 0 {
		goto i
	}
	L = K + 8
	if L != 0 {
		K = L
		goto z
	}
	j = g
d:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[304])))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if R == 0 {
		goto A
	}
	aB = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	h = aB
B:
	p = 0
	if h == p {
		k = p
		l = p
		goto c
	}
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[305])))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto C
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, h, S)
	a = m.M
	c = aF
D:
	if c != 0 {
		goto E
	}
	k = 0
	l = h
c:
	Fn10648(m, l)
	a = m.M
	Fn10648(m, k)
	a = m.M
	ae = m.G1
	Fn10677(m, ae+44036, 461, ae+4210)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af == 0 {
		o = p
		goto e
	}
	s = af
	t = p
F:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		o = t
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
		o = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = t
e:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		n = o
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		n = o
		goto b
	}
	am = o
	goto f
p:
	y = l2
	goto q
j:
	if l2 < 1 {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	j = q
	goto d
u:
	D = l2
	goto v
w:
	if g == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 44148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, r+94797, b)
	a = m.M
	goto a
A:
	aC = m.Env.PyObject_GetAttr(m, j, Q)
	a = m.M
	h = aC
	goto B
C:
	aG = m.Env.PyObject_GetAttr(m, h, S)
	a = m.M
	c = aG
	goto D
E:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		k = c
		l = 0
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	if W == 0 {
		goto I
	}
	aI = m.G1
	aJ = m.Env.Py_EnterRecursiveCall(m, aI+12646)
	a = m.M
	if aJ != 0 {
		k = c
		l = e
		goto c
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		Z = X
		goto m
	}
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK != 0 {
		k = c
		l = e
		goto c
	}
	aL = m.G1
	aM = m.G14
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+45831)
	a = m.M
	k = c
	l = e
	goto c
m:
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
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	s = j
	t = Z
	goto F
I:
	Y = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if Y == 0 {
		k = c
		l = e
		goto c
	}
	Z = Y
	goto m
}
func Fn10801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, av, b, c, x, y, d, z, A, aw, v, w, B, C, D, ax int32
	var ay, e, E, F, G, H, I, J, K, L, p, N, k, O, q, P int32
	var az, Q, R, g, aA, r, aB, aC, aD, S, T, aE, U, V, W, X int32
	var f, Y, Z, aa, aF, l, aG, aH, aI, aJ, aK, s, ab, ac, n, ad int32
	var ae, af, ag, ah, ai, i, t, aj, ak, al, am, an, ao, ap, u, aL int32
	var aM, aN, aq, ar, as, at, au, j int32
	var aO, o int64
	_, _, _ = aA, aD, aN
	h = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == h {
		j = h
		goto b
	}
	x = 1
	if x < l2 {
		goto o
	}
	y = x
p:
	d = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if d != 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		j = h
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A == 0 {
		ap = h
		goto g
	}
	j = h
b:
	m.G0 = b + 80
	return j
a:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	au = m.G1
	Fn10677(m, au+44333, 463, au+4210)
	a = m.M
	j = h
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 44467
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+94797, b+32)
	a = m.M
	goto a
g:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = ap
	goto b
q:
	aw = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto k
	}
	if l2 == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
r:
	C = 1
	if l2 < C {
		goto t
	}
	D = C
u:
	ax = m.G1
	ay = Fn10779(m, l3, l1+l2<<2, b+64, c, b+76, D, v, ax+44467, 1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < 0 {
		goto v
	}
	if 0 < l2 {
		k = e
		goto d
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto w
	}
	F = l2
	G = E
x:
	if e == 0 {
		goto j
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto x
	}
	J = H
w:
	if uint32(l2+6) < 7 {
		k = e
		goto d
	}
	K = J + -1
y:
	if e == 0 {
		goto j
	}
	L = K + 8
	if L != 0 {
		K = L
		goto y
	}
	k = e
d:
	O = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[306])))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[307])))
	if P < 1 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if az != 40 {
		goto l
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[307]))) = R
	g = *(*int32)(unsafe.Add(a, uint32(Q+928212+R<<2)+1228))
	o = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(g))) = o
	aA = m.Env.PyObject_Init(m, g, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	f = g
z:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
C:
	aF = m.G2
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[308])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[309])))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[310])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	s = Fn10803(m, aG, aF+5887, aH, f, aI, aJ, aK)
	a = m.M
	if s == 0 {
		n = f
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		i = s
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac == 0 {
		ah = f
		ai = s
		goto m
	}
	i = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		j = i
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		j = i
		goto b
	}
	ap = i
	goto g
o:
	y = l2
	goto p
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	i = ai
	goto c
e:
	ad = m.G1
	Fn10677(m, ad+44333, 463, ad+4210)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		i = 0
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	ag = 0
	if af != 0 {
		i = ag
		goto c
	}
	ah = n
	ai = ag
	goto m
l:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+152))
	U = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if U != 0 {
		f = U
		goto z
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		n = V
		goto e
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	n = X
	goto e
v:
	if e == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 44467
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+94797, b)
	a = m.M
	goto a
k:
	if l2 < 1 {
		goto D
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	k = p
	goto d
t:
	D = l2
	goto u
}
func Fn10813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, al, b, am, u, v, A, w, an, ao, d, l, ap, aq, ar, n int32
	var B, o, C, as, x, at, h, D, p, au, av, aw, E, F, G, ax int32
	var ay, az, H, c, aA, aB, q, e, I, J, K, L, aC, aD, N, aE int32
	var y, aF, O, i, f, j, P, Q, R, r, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah, g, t, ai, aj, ak int32
	var k int32
	var aG int64
	_, _ = ar, aw
	z = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	am = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == z {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 38729
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+94797, b)
	a = m.M
a:
	ak = m.G1
	Fn10677(m, ak+38709, 587, ak+4210)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		k = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = g
	goto c
b:
	ah = m.G1
	Fn10677(m, ah+38709, 593, ah+4210)
	a = m.M
	g = 0
	goto d
e:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G21
	if aA != aB {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = J + 1
t:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aC = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[316])))
	if N == 0 {
		goto u
	}
	i = q
	f = N
	j = e
	P = b + 64
	Q = 2
v:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
w:
	r = m.Env.PyObject_Vectorcall(m, i, P, Q, f)
	a = m.M
	if j == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if r == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto d
x:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto y
	}
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, G, ay)
	a = m.M
	if az == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	H = Fn10680(m, x)
	a = m.M
	if H == 0 {
		goto b
	}
	c = H
	goto e
z:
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
g:
	C = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[314])))
	x = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[315])))
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, as, x, at)
	a = m.M
	if h == 0 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	o = n
	goto g
i:
	w = 0
	an = m.G1
	ao = Fn10779(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, an+38729, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < w {
		goto z
	}
	if l2 != 0 {
		o = d
		goto g
	}
	if d != 0 {
		o = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 38729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, l+94797, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
n:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
u:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	s = q
	goto n
r:
	aE = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[316])))
	if O == y {
		s = c
		goto n
	}
	i = c
	f = O
	j = y
	P = b + 68
	Q = -2147483647
	goto v
}
func Fn11279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, af, b, ag, v, w, z, ah, ai, i, s, aj, ak, al, t, A int32
	var d, am, B, an, C, ao, u, ap, aq, ar, D, E, as, c, l, at int32
	var au, av, aw, F, G, H, j, I, ax, J, ay, K, az, aA, h, L int32
	var N, aB, x, aC, n, O, P, aD, aE, aF, Q, e, aG, R, aH, S int32
	var aI, aJ, k, T, U, V, W, X, Y, aK, aL, o, Z, p, q, aa int32
	var ab, f, g, ac, ad, ae, r int32
	var aM int64
	_, _ = al, ar
	y = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ag = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
	if l3 == y {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 47799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, u+94797, b)
	a = m.M
a:
	ae = m.G1
	Fn11226(m, ae+47765, 60, ae+1398)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
h:
	l = 0
	if c == l {
		p = l
		q = l
		goto d
	}
	at = m.G12
	if c == at {
		goto i
	}
	au = m.G11
	if c == au {
		goto i
	}
	av = m.G5
	if c != av {
		goto r
	}
i:
	aw = m.G12
	H = base.B2i32(c == aw)
s:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto t
	}
	if 1073741823 < j {
		goto j
	}
	I = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ax = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[319])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if K == 0 {
		goto u
	}
	az = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	h = az
v:
	L = 0
	if h != 0 {
		goto w
	}
	p = L
	q = L
d:
	Fn11210(m, q)
	a = m.M
	Fn11210(m, p)
	a = m.M
	aa = m.G1
	Fn11226(m, aa+47765, 63, aa+1398)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		r = l
		goto c
	}
	f = ab
	g = l
b:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto c
x:
	as = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	c = as
	goto h
y:
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
e:
	am = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[318])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if C == 0 {
		goto x
	}
	ao = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	c = ao
	goto h
f:
	if l2 != 1 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto e
g:
	ah = m.G1
	ai = Fn11272(m, l3, l1+l2<<2, b+64, b+76, l2, v, ah+47799)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto y
	}
	if l2 != 0 {
		d = i
		goto e
	}
	if i != 0 {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 47799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 95378
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+94797, b+32)
	a = m.M
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto g
r:
	F = 0
	G = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if F <= G {
		H = G
		goto s
	}
	p = F
	q = c
	goto d
w:
	N = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[320])))
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[321])))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aB, x, aC)
	a = m.M
	if n == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	e = n
k:
	aG = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[322])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if S == 0 {
		goto C
	}
	aI = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	k = aI
D:
	if k != 0 {
		goto E
	}
	p = e
	q = h
	goto d
t:
	if j <= 1073741823 {
		goto F
	}
	f = d
	g = c
	goto b
u:
	aA = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	h = aA
	goto v
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = d
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = d
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = d
	g = c
	goto b
l:
	p = 0
	q = h
	goto d
B:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto G
	}
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, P, aE)
	a = m.M
	if aF == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Q = Fn11228(m, x)
	a = m.M
	if Q == 0 {
		goto l
	}
	e = Q
	goto k
C:
	aJ = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	k = aJ
	goto D
E:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aK = m.G11
	aL = m.G12
	if h == k {
		goto H
	}
	o = aK
I:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		f = d
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	f = d
	g = o
	goto b
H:
	o = aL
	goto I
}
func Fn11401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, av, b, o, aw, u, d, E, ax, ay, az, aA, F, aB, aC, aD int32
	var G, aE, aF, H, aG, I, J, K, v, h, L, aH, aI, w, x, N int32
	var O, aJ, p, q, r, y, z, c, P, Q, l, aK, s, aL, R, S int32
	var aM, T, A, aN, U, aO, aP, i, V, aQ, B, aR, n, W, X, aS int32
	var aT, aU, Y, e, aV, Z, aW, aa, aX, aY, k, j, ab, ac, ad, ae int32
	var af, ag, ah, ai, aZ, aj, a0, ak, a1, al, a2, a3, a4, am, a5, an int32
	var a6, ao, a7, a8, f, t, ap, aq, ar, as, C, a9, at, g, au int32
	_, _ = az, aD
	D = 0
	av = m.G0
	b = av - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aw != 0 {
		au = D
		goto n
	}
	u = 0
	if l2 == u {
		f = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if d != 0 {
		goto o
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 85806
	ax = m.G37
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, E+9457, b)
	a = m.M
	f = u
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	if f == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	C = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == C {
		g = C
		goto a
	}
	at = m.G1
	Fn11412(m)
	a = m.M
	Fn11305(m, at+31976, 40, at+1361)
	a = m.M
	g = C
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11316(m, l0)
	a = m.M
	au = g
n:
	m.G0 = b + 32
	return au
o:
	aA = m.G5
	if d == aA {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 20412
		aB = m.G4
		aC = *(*int32)(unsafe.Add(a, uint32(aB)))
		aD = m.Env.PyErr_Format(m, aC, F+95018, b+16)
		a = m.M
		f = 0
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = m.G9
	aF = m.G1
	if G == aE {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[323])))
	aG = m.G32
	if G != aG {
		goto q
	}
p:
	I = m.Env.PyDict_Size(m, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		r = d
		y = I
		z = 1
		goto h
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = J + K
	r = d
	y = I
	z = K
h:
	if r == 0 {
		goto c
	}
	c = r
	P = y
	Q = z
r:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
s:
	aK = Fn11403(m, c, P, b+24, 0, b+20, Q)
	a = m.M
	switch aK + 1 {
	case 0:
		j = l
		goto d
	case 1:
		goto t
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aL
	if s == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	aM = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[324])))
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if U == 0 {
		goto u
	}
	aO = m.T0[U].(func(*base.Module, int32, int32) int32)(m, A, T)
	a = m.M
	i = aO
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i == 0 {
		j = l
		goto d
	}
	V = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[325])))
	B = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[326])))
	aR = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, B, aR)
	a = m.M
	if n == 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		e = n
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
	e = n
i:
	aV = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[327])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if aa == 0 {
		goto x
	}
	aX = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, e, Z)
	a = m.M
	k = aX
y:
	if k != 0 {
		goto z
	}
	j = e
d:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		f = j
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		f = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = j
	goto b
j:
	c = h
	P = 0
	Q = v
	goto r
q:
	if H == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	v = 0
	h = m.Env.PyObject_VectorcallMethod(m, H, b+28, int32(-2147483647), v)
	a = m.M
	if h == v {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = m.G31
	if L == aH {
		goto j
	}
	aI = m.G30
	if L == aI {
		goto j
	}
	w = m.Env.PyObject_GetIter(m, h)
	a = m.M
	x = 0
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		p = w
		q = x
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		p = w
		q = x
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = w
	q = x
g:
	r = p
	y = q
	z = 0
	goto h
A:
	aJ = m.Env.PyObject_GetIter(m, d)
	a = m.M
	p = aJ
	q = 0
	goto g
t:
	a4 = m.G11
	am = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < am {
		goto B
	}
	a5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a5))) = am + 1
B:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = m.G11
	if 1073741823 < an {
		g = a6
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	a7 = m.G11
	if ao != 0 {
		g = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a8 = m.G11
	g = a8
	goto a
C:
	aZ = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < aj {
		goto D
	}
	a0 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a0))) = aj + 1
D:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = m.G12
	if 1073741823 < ak {
		g = a1
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	a2 = m.G12
	if al != 0 {
		g = a2
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a3 = m.G12
	g = a3
	goto a
z:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if i != k {
		goto s
	}
	goto C
u:
	aP = m.Env.PyObject_GetAttr(m, A, T)
	a = m.M
	i = aP
	goto v
w:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto E
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, X, aT)
	a = m.M
	if aU == 0 {
		j = l
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	Y = Fn11308(m, B)
	a = m.M
	if Y == 0 {
		j = l
		goto d
	}
	e = Y
	goto i
x:
	aY = m.Env.PyObject_GetAttr(m, e, Z)
	a = m.M
	k = aY
	goto y
}
