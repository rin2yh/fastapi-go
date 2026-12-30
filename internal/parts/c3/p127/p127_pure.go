//go:build !arm64 && !amd64

package p127

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p126"
	"unsafe"
)

func Fn449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, F, ar, o, G, u, H, v, I, w, as, at, x, J, y int32
	var K, p, au, av, aw, z, ax, ay, L, A, B, N, az, O, P, C int32
	var g, h, aA, aB, aC, aD, Q, aE, j, i, aF, aG, R, S, T, f int32
	var aH, aI, aJ, U, V, W, q, D, aK, aL, aM, X, Y, aN, aO, c int32
	var Z, aa, ab, aP, aQ, e, ac, E, ad, ae, af, k, ag, d, ah, ai int32
	var aj, ak, l, r, aR, aS, aT, s, al, am, t, an, ao, ap, n int32
	var aU int64
	_, _ = aw, aT
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	aU = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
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
	G = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	au = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+104287, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ap = m.G1
	Fn269(m, ap+94112, 321, ap+2151)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21920
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+104287, b+32)
	a = m.M
	goto c
s:
	l = g + 2
	goto b
t:
	l = g + 3
	goto b
f:
	aE = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[2])))
	aG = m.Env.PyObject_HasAttrWithError(m, i, aF)
	a = m.M
	switch aG + 1 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto v
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+43478)
	a = m.M
h:
	ag = m.G1
	Fn269(m, ag+94112, 327, ag+2151)
	a = m.M
	d = 0
a:
	if j == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		n = d
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		n = d
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = d
	goto e
m:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 56 + l2<<2
	N = L
x:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if az == 0 {
		l = A
		goto b
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 56 + C<<2
y:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if aA == 0 {
		l = g
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aB != 0 {
		goto z
	}
	l = g + 1
	goto b
p:
	z = 0
	ax = m.G1
	ay = Fn401(m, l3, G, b+64, z, b+56, l2, o, ax+94144, z)
	a = m.M
	if ay < z {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	as = m.G1
	at = Fn401(m, l3, G, b+64, w, b+56, l2, o, as+94144, w)
	a = m.M
	if at < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto l
z:
	aC = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aC == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aD == 0 {
		goto t
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto y
	}
	goto f
u:
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		d = R
		goto a
	}
	T = m.G10
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	d = T
	goto a
v:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	V = b + 68
	W = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	if D != aK {
		goto F
	}
	X = 24
G:
	Y = *(*int32)(unsafe.Add(a, uint32(q+X)))
	if Y == 0 {
		goto n
	}
	aN = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, V, -2147483646, 0)
	a = m.M
	c = aN
H:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if c == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto j
	}
	E = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		ae = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad
J:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if e == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = e
	goto a
n:
	aO = m.Env.PyObject_VectorcallDict(m, q, V, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto H
F:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aL&8 == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)+28))
	X = aM
	goto G
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, I, aw, o, J, w, K, x, L, y, ax, ay, z, N, A int32
	var O, p, az, aA, aB, B, aC, aD, P, C, D, Q, aE, R, S, E int32
	var i, j, aF, aG, aH, aI, T, U, d, f, aJ, F, aK, k, V, W int32
	var aL, aM, aN, X, e, Y, q, Z, aa, aO, ab, aP, ac, aQ, aR, c int32
	var ad, ae, aS, aT, af, ag, G, ah, ai, aj, H, ak, g, al, r, s int32
	var am, an, h, ao, ap, l, t, aU, aV, aW, u, aq, ar, v, as, at int32
	var au, n int32
	var aX int64
	_, _ = aB, aW
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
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
	J = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14449
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+104287, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	au = m.G1
	Fn269(m, au+14422, 744, au+2151)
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
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 14449
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+104287, b+32)
	a = m.M
	goto c
t:
	l = i + 2
	goto b
u:
	l = i + 3
	goto b
f:
	U = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[8])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[9])))
	aK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, F, aK)
	a = m.M
	if k == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		e = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	e = k
l:
	Y = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == -1 {
		goto w
	}
	if 1073741823 < q {
		goto m
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if Y == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		r = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	r = d
n:
	if f == 0 {
		h = r
		goto h
	}
	s = r
y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		h = s
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		h = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = s
h:
	if d == 0 {
		n = h
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		n = h
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = h
	goto e
o:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto z
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
A:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if aE == 0 {
		l = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto A
	}
	E = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
B:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if aF == 0 {
		l = i
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aG != 0 {
		goto C
	}
	l = i + 1
	goto b
q:
	B = 0
	aC = m.G1
	aD = Fn401(m, l3, J, b+56, B, b+72, l2, o, aC+14449, B)
	a = m.M
	if aD < B {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	ax = m.G1
	ay = Fn401(m, l3, J, b+56, y, b+72, l2, o, ax+14449, y)
	a = m.M
	if ay < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
C:
	aH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aI == 0 {
		goto u
	}
	T = i + 4
	if T != 2 {
		i = T
		j = j + 16
		goto B
	}
	goto f
a:
	al = m.G1
	Fn269(m, al+14422, g, al+2151)
	a = m.M
	r = 0
	goto n
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto p
	}
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, W, aM)
	a = m.M
	if aN != 0 {
		goto H
	}
	g = 746
	goto a
p:
	X = Fn272(m, F)
	a = m.M
	if X != 0 {
		e = X
		goto l
	}
	g = 746
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
w:
	H = 746
	if 1073741823 < q {
		g = H
		goto a
	}
	ak = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		g = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = H
	goto a
x:
	aO = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[10])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ac == 0 {
		goto I
	}
	aQ = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	c = aQ
J:
	ad = 748
	if c == 0 {
		g = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto i
	}
	G = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ai = G
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
L:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if af == 0 {
		g = ad
		goto a
	}
	s = af
	goto y
I:
	aR = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	c = aR
	goto J
}
func Fn712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aI, b, aJ, A, B, T, C, aK, aL, g, t, aM, aN, aO, u int32
	var U, d, aP, v, aQ, aR, aS, V, W, aT, aU, X, aV, c, Y, Z int32
	var aW, aX, h, aY, D, l, E, aa, F, ab, ac, ad, ae, n, af, G int32
	var H, I, aZ, a0, J, ag, ah, a1, ai, a2, a3, o, aj, w, p, ak int32
	var al, i, a4, a5, f, a6, am, a7, an, a8, a9, e, ao, ap, ba, bb int32
	var K, L, aq, ar, as, at, au, q, N, av, aw, r, ax, ay, O, j int32
	var az, aA, x, y, P, Q, R, aB, aC, aD, aE, aF, k, z, aG, aH int32
	var s int32
	var bc int64
	_, _ = aO, aS
	S = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	aJ = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == S {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 6016
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	aQ = m.G12
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, v+104287, b)
	a = m.M
a:
	aC = m.G1
	Fn543(m, aC+5988, 314, aC+1637)
	a = m.M
	s = 0
b:
	m.G0 = b + 64
	return s
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		s = k
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		s = k
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		s = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = k
	goto b
k:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		k = aD
		goto e
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	k = aF
	goto e
v:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G28
	if aT != aU {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		c = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	c = d
l:
	Y = 316
	Z = 0
	if c == Z {
		O = Y
		goto f
	}
	aW = m.G5
	aX = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[13])))
	if c == aW {
		goto m
	}
	aY = m.G5
	if h == aY {
		goto m
	}
	D = 0
	if c == h {
		p = D
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l != E {
		goto x
	}
	n = int32(uint32(l) >> 3)
y:
	if n == 0 {
		p = D
		goto c
	}
	if n == 1 {
		goto z
	}
	af = n<<2 + 8
	G = c + af
	H = n
	I = h + af
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aZ - a0
	if uint32(H) < 2 {
		o = J
		goto n
	}
	ag = -4
	if J == 0 {
		G = G + ag
		H = H + -1
		I = I + ag
		goto A
	}
	o = J
n:
	if o == 0 {
		p = D
		goto c
	}
	if l&2 != 0 {
		goto B
	}
	aj = o
C:
	w = aj
g:
	p = base.B2i32(0 < w)
c:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p == 0 {
		goto k
	}
	i = 317
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[14])))
	f = Fn530(m, a5)
	a = m.M
	if f == 0 {
		O = i
		goto f
	}
	a6 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[15])))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if an == 0 {
		goto D
	}
	a8 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	e = a8
E:
	if e != 0 {
		goto F
	}
	P = i
	Q = f
	R = 0
p:
	Fn513(m, R)
	a = m.M
	Fn513(m, Q)
	a = m.M
	aB = m.G1
	Fn543(m, aB+5988, P, aB+1637)
	a = m.M
	k = Z
	goto e
G:
	if g == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
h:
	aP = m.G5
	if d != aP {
		goto v
	}
	goto k
i:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto h
j:
	C = 0
	aK = m.G1
	aL = Fn672(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aK+6016, C)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < C {
		goto G
	}
	if l2 != 0 {
		d = g
		goto h
	}
	if g != 0 {
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 6016
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+104287, b+32)
	a = m.M
	goto a
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
w:
	aV = m.Env.PyNumber_Long(m, d)
	a = m.M
	c = aV
	goto l
d:
	P = x
	Q = 0
	R = y
	goto p
J:
	j = 0
	Fn578(m, r, j, j, j)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		x = i
		y = j
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		x = i
		y = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	x = i
	y = j
	goto d
f:
	x = O
	y = 0
	goto d
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = a2 - a3
	goto n
m:
	ah = 0
	a1 = m.Env.PyObject_RichCompare(m, c, h, int32(4))
	a = m.M
	ai = Fn694(m, a1)
	a = m.M
	if ai < ah {
		P = Y
		Q = ah
		R = c
		goto p
	}
	p = ai
	goto c
x:
	aa = 3
	F = l & aa
	ab = E & aa
	if !(uint32(F) <= uint32(ab)) {
		w = -1
		goto g
	}
	if !(uint32(ab) <= uint32(F)) {
		w = 1
		goto g
	}
	ac = 3
	ad = int32(uint32(l) >> (uint(ac) % 32))
	ae = (ad - int32(uint32(E)>>(uint(ac)%32))) * (1 - F)
	if ae != 0 {
		w = ae
		goto g
	}
	n = ad
	goto y
B:
	aj = 0 - o
	goto C
D:
	a9 = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	e = a9
	goto E
F:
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
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G21
	if ba == bb {
		goto K
	}
	au = b + 60
	q = e
	N = 0
	av = -2147483648
L:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	r = Fn539(m, q, au, av, aw)
	a = m.M
	Fn513(m, N)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if r != 0 {
		goto J
	}
	O = i
	goto f
K:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
M:
	ar = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ar + 1
N:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	au = b + 56
	q = K
	N = L
	av = 1
	goto L
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, D, av, n, E, w, F, x, G, aw, ax, y, H, z, I int32
	var o, ay, az, aA, aB, aC, J, A, B, K, aD, L, N, C, g, h int32
	var aE, aF, aG, aH, O, c, P, Q, aI, aJ, d, R, S, aK, aL, aM int32
	var aN, T, U, V, W, aO, aP, e, aQ, X, aR, Y, aS, aT, i, Z int32
	var aa, ab, ac, ad, ae, af, p, q, ag, ah, ai, aj, f, ak, j, r int32
	var al, am, s, an, ao, k, t, aU, aV, aW, u, ap, aq, v, ar, as int32
	var at, l int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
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
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 13965
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+104287, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	at = m.G1
	Fn1222(m, at+13929, 1018, at+1806)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 13965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21920
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+104287, b+32)
	a = m.M
	goto c
v:
	k = g + 2
	goto b
w:
	k = g + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aJ, b+56, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d != 0 {
		goto y
	}
	f = 1020
a:
	ak = m.G1
	Fn1222(m, ak+13929, f, ak+1806)
	a = m.M
	j = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = j
	goto e
m:
	J = (2 - l2) & 3
	if J == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	K = J
A:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD == 0 {
		k = A
		goto b
	}
	L = A + 1
	N = K + -1
	if N != 0 {
		A = L
		B = B + 4
		K = N
		goto A
	}
	C = L
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 72 + C<<2
B:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if aE == 0 {
		k = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aF != 0 {
		goto C
	}
	k = g + 1
	goto b
s:
	aB = m.G1
	aC = Fn1434(m, l3, E, b+56, b+72, l2, n, aB+13965)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aw = m.G1
	ax = Fn1434(m, l3, E, b+56, b+72, l2, n, aw+13965)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
C:
	aG = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aH == 0 {
		goto w
	}
	O = g + 4
	if O != 2 {
		g = O
		h = h + 16
		goto B
	}
	goto f
y:
	aK = m.G9
	if d == aK {
		goto n
	}
	aL = m.G10
	if d == aL {
		goto n
	}
	aM = m.G5
	if d != aM {
		goto H
	}
n:
	aN = m.G9
	U = base.B2i32(d == aN)
I:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if U != 0 {
		goto J
	}
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[19])))
	e = Fn1209(m, aP)
	a = m.M
	if e != 0 {
		goto K
	}
	f = 1021
	goto a
p:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = aj
	goto a
q:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		f = q
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		f = q
		goto a
	}
	ai = p
	aj = q
	goto p
H:
	T = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= T {
		U = T
		goto I
	}
	p = d
	q = 1020
	goto q
J:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		j = c
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
	j = c
	goto l
K:
	aQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if Y == 0 {
		goto L
	}
	aS = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, e, X)
	a = m.M
	i = aS
M:
	if i != 0 {
		goto N
	}
	p = e
	q = 1021
	goto q
L:
	aT = m.Env.PyObject_GetAttr(m, e, X)
	a = m.M
	i = aT
	goto M
N:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ab = 0
	Fn1263(m, i, ab, ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(ac <= 1073741823) {
		f = 1021
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	ae = 1021
	if ad != 0 {
		f = ae
		goto a
	}
	ai = i
	aj = ae
	goto p
}
func Fn1762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 56576
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 104833
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+104287, b)
	a = m.M
b:
	T = m.G1
	Fn1622(m, T+56557, 436, T+2331)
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
	Fn1622(m, aw+56557, 437, aw+2331)
	a = m.M
	e = 0
	goto c
e:
	U = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[22])))
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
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
	aY = m.G21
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
	d = Fn1628(m, l, ac, ad)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[22])))
	E = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[25])))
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
	a4 = m.G10
	a5 = m.G9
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
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		e = Q
		goto c
	}
	S = m.G10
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
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, O, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	z = Fn1634(m, y)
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
	aG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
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
	aC = Fn1721(m, l3, l1+l2<<2, b+56, b+52, l2, v, aB+56576)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 56576
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 104833
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+104287, b+32)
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
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, W, aV)
	a = m.M
	if aW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	X = Fn1634(m, B)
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
	a1 = m.G16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ak, a2)
	a = m.M
	if a3 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	al = Fn1634(m, E)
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
func Fn2315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[27])))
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
	aG = Fn2217(m, l3, l1+l2<<2, b+64, b+80, K, v, aF+80351)
	a = m.M
	if aG < 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		k = L
		goto x
	}
	aH = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < N {
		goto y
	}
	aI = m.G10
	*(*int32)(unsafe.Add(a, uint32(aI))) = N + 1
y:
	O = m.G10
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	a5 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, q+104287, b+32)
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
	Fn2089(m, aD+77810, 639, aD+1200)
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
	Fn2089(m, am+77810, D, am+1200)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, l+104287, b)
	a = m.M
	goto d
b:
	aQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[28])))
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
	aO = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto K
	}
	aP = m.G10
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
K:
	X = m.G10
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
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[29])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[30])))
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
func Fn2790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, E, u, l, aC, aD, g, aE, F, aF, G, v, H, aG int32
	var I, aH, J, w, K, aI, L, aJ, N, aK, h, aL, O, aM, P, aN int32
	var n, o, aO, aP, aQ, Q, R, p, S, T, q, U, V, W, x, y int32
	var z, X, aR, A, aS, i, Y, Z, aT, aU, aV, aa, d, aW, aX, B int32
	var C, ab, ac, ad, ae, e, c, af, ag, ah, aY, f, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, j, r, av, aw, s, ax, ay int32
	var t, az, aA, k int32
	var aZ, a0 int64
	_ = aQ
	D = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	E = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	if l3 == D {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	l = 0
	aC = m.G1
	aD = Fn2754(m, l3, l1+l2<<2, b+48, l, b+32, l, u, aC+69725, l)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD < l {
		goto r
	}
	if g != 0 {
		v = g
		goto s
	}
	aE = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < F {
		goto t
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = F + 1
t:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	v = G
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		w = H
		goto u
	}
	aG = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < I {
		goto v
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	w = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 0 {
		x = v
		y = K
		z = w
		goto l
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto w
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	x = v
	y = N
	z = w
l:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[33])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if i == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto y
	}
	e = d
	c = 0
	af = b + 48 | 4
	ag = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	ah = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	if f == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
B:
	aj = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	j = aj
C:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		k = j
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		k = j
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = j
c:
	m.G0 = b + 80
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	W = m.G1
	Fn2648(m, W+69699, 558, W+2613)
	a = m.M
	k = 0
	goto c
r:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+104287, b)
	a = m.M
	goto a
j:
	if l2 != 0 {
		goto k
	}
	aK = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	if h < 1073741824 {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
E:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
p:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	x = n
	y = n
	z = n
	goto l
F:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if 1073741821 < h {
		goto p
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = h + 3
	goto p
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if h != 1073741823 {
		goto F
	}
	goto E
b:
	au = m.G1
	Fn2648(m, au+69699, 577, au+2613)
	a = m.M
	j = 0
	goto C
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn2664(m, A)
	a = m.M
	if aa == 0 {
		goto b
	}
	d = aa
	goto m
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
I:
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
	e = B
	c = C
	af = b + 48
	ag = 1
	goto z
A:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn2791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, E, u, l, aC, aD, g, aE, F, aF, G, v, H, aG int32
	var I, aH, J, w, K, aI, L, aJ, N, aK, h, aL, O, aM, P, aN int32
	var n, o, aO, aP, aQ, Q, R, p, S, T, q, U, V, W, x, y int32
	var z, X, aR, A, aS, i, Y, Z, aT, aU, aV, aa, d, aW, aX, B int32
	var C, ab, ac, ad, ae, e, c, af, ag, ah, aY, f, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, j, r, av, aw, s, ax, ay int32
	var t, az, aA, k int32
	var aZ, a0 int64
	_ = aQ
	D = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	E = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	if l3 == D {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	l = 0
	aC = m.G1
	aD = Fn2754(m, l3, l1+l2<<2, b+48, l, b+32, l, u, aC+72412, l)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD < l {
		goto r
	}
	if g != 0 {
		v = g
		goto s
	}
	aE = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < F {
		goto t
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = F + 1
t:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	v = G
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		w = H
		goto u
	}
	aG = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < I {
		goto v
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	w = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 0 {
		x = v
		y = K
		z = w
		goto l
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto w
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	x = v
	y = N
	z = w
l:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[33])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if i == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto y
	}
	e = d
	c = 0
	af = b + 48 | 4
	ag = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	ah = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	if f == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
B:
	aj = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	j = aj
C:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		k = j
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		k = j
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = j
c:
	m.G0 = b + 80
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	W = m.G1
	Fn2648(m, W+72386, 587, W+2613)
	a = m.M
	k = 0
	goto c
r:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72412
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+104287, b)
	a = m.M
	goto a
j:
	if l2 != 0 {
		goto k
	}
	aK = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	if h < 1073741824 {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
E:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
p:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	x = n
	y = n
	z = n
	goto l
F:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if 1073741821 < h {
		goto p
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = h + 3
	goto p
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if h != 1073741823 {
		goto F
	}
	goto E
b:
	au = m.G1
	Fn2648(m, au+72386, 606, au+2613)
	a = m.M
	j = 0
	goto C
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn2664(m, A)
	a = m.M
	if aa == 0 {
		goto b
	}
	d = aa
	goto m
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
I:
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
	e = B
	c = C
	af = b + 48
	ag = 1
	goto z
A:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn2812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, E, u, l, aC, aD, g, aE, F, aF, G, v, H, aG int32
	var I, aH, J, w, K, aI, L, aJ, N, aK, h, aL, O, aM, P, aN int32
	var n, o, aO, aP, aQ, Q, R, p, S, T, q, U, V, W, x, y int32
	var z, X, aR, A, aS, i, Y, Z, aT, aU, aV, aa, d, aW, aX, B int32
	var C, ab, ac, ad, ae, e, c, af, ag, ah, aY, f, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, j, r, av, aw, s, ax, ay int32
	var t, az, aA, k int32
	var aZ, a0 int64
	_ = aQ
	D = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	E = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	if l3 == D {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u <= -1 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 != 0 {
		goto k
	}
	l = 0
	aC = m.G1
	aD = Fn2754(m, l3, l1+l2<<2, b+48, l, b+32, l, u, aC+72656, l)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aD < l {
		goto r
	}
	if g != 0 {
		v = g
		goto s
	}
	aE = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < F {
		goto t
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = F + 1
t:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	v = G
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H != 0 {
		w = H
		goto u
	}
	aG = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < I {
		goto v
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = I + 1
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	w = J
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if K != 0 {
		x = v
		y = K
		z = w
		goto l
	}
	aI = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < L {
		goto w
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = L + 1
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	x = v
	y = N
	z = w
l:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[33])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aR, A, aS)
	a = m.M
	if i == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y + 1
	d = i
m:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G21
	if aW == aX {
		goto y
	}
	e = d
	c = 0
	af = b + 48 | 4
	ag = -2147483648
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	ah = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	if f == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
B:
	aj = m.Env.PyObject_Vectorcall(m, e, af, ag, f)
	a = m.M
	if c == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if aj == 0 {
		goto b
	}
	j = aj
C:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		k = j
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		k = j
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = j
c:
	m.G0 = b + 80
	return k
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	W = m.G1
	Fn2648(m, W+72630, 1649, W+2613)
	a = m.M
	k = 0
	goto c
r:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aO = m.G12
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+104287, b)
	a = m.M
	goto a
j:
	if l2 != 0 {
		goto k
	}
	aK = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	if h < 1073741824 {
		goto D
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
E:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aM
p:
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	x = n
	y = n
	z = n
	goto l
F:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	if 1073741821 < h {
		goto p
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = h + 3
	goto p
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if h != 1073741823 {
		goto F
	}
	goto E
b:
	au = m.G1
	Fn2648(m, au+72630, 1668, au+2613)
	a = m.M
	j = 0
	goto C
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn2664(m, A)
	a = m.M
	if aa == 0 {
		goto b
	}
	d = aa
	goto m
y:
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
H:
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
I:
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
	e = B
	c = C
	af = b + 48
	ag = 1
	goto z
A:
	if c == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn3337(m *base.Module, l0 int32, l1 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	if as == 0 {
		goto e
	}
	if e != 0 {
		goto n
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v + 60473
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+57119, b+96)
	a = m.M
	c = 1900
a:
	ap = m.G1
	Fn3081(m, ap+65540, c, ap+843)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 60473
	az = m.G13
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, x+57119, b)
	a = m.M
	c = 1902
	goto a
n:
	aw = m.G5
	if e != aw {
		goto e
	}
	ax = m.G40
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = 0
	Fn3118(m, ay, w, w)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[40])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 60079
		aE = m.G13
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, E+57119, b+16)
		a = m.M
		c = 1905
		goto a
	}
	aH = m.G9
	if h == aH {
		goto i
	}
	aI = m.G10
	if h == aI {
		goto i
	}
	aJ = m.G5
	if h != aJ {
		goto q
	}
i:
	aK = m.G9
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H + 60079
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, H+57119, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am + 60473
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, am+57119, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 47858
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, X+57119, b+32)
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
	aR = m.G21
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
	o = Fn3071(m, k, O, P, Q)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 47858
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, ac+57119, b+48)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[41])))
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
func Fn3457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 8592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+104287, b)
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
	Fn3370(m, ay+8580, 263, ay+2398)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 8592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, s+104287, b+32)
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
	aN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[45])))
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
	aT = m.G21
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
	d = Fn3384(m, j, aa, ab)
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
	ah = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[46])))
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
	aH = Fn3425(m, l3, H, b+56, b+72, l2, n, aG+8592)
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
	aC = Fn3425(m, l3, H, b+56, b+72, l2, n, aB+8592)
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
	Fn3370(m, ap+8580, 264, ap+2398)
	a = m.M
	h = 0
	goto o
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, U, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn3389(m, D)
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
func Fn3769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aZ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 63434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+104287, b)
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
	Fn3622(m, aw+63420, 347, aw+2194)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 63434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+104287, b+32)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[49])))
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
	aF = Fn3708(m, l3, G, b+56, b+72, l2, q, aE+63434, N)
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
	aA = Fn3708(m, l3, G, b+56, b+72, l2, q, az+63434, J)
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
	Fn3622(m, W+63420, l, W+2194)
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	s = 353
	aO = m.G41
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = Fn3608(m, aP, b+60, -2147483647)
	a = m.M
	if k == T {
		l = s
		goto c
	}
	E = 0
	Fn3655(m, k, E, E, E)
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
	Fn3622(m, an+63420, 354, an+2194)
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
		aU = Fn3770(m, d, e)
		a = m.M
		j = aU
		goto q
	}
J:
	aV = Fn3771(m, d, e)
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
func Fn4729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 73234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104833
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+104287, b)
	a = m.M
c:
	al = m.G1
	Fn4645(m, al+73227, 9, al+2242)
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
	ag = m.G9
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		h = ag
		goto a
	}
	ai = m.G9
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	h = ai
	goto a
b:
	af = m.G1
	Fn4645(m, af+73227, j, af+2242)
	a = m.M
	h = 0
	goto a
x:
	ay = m.G9
	if d == ay {
		goto i
	}
	az = m.G10
	if d == az {
		goto i
	}
	aA = m.G5
	if d != aA {
		goto y
	}
i:
	aB = m.G9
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
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54])))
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
	aE = m.G9
	if e == aE {
		goto m
	}
	aF = m.G10
	if e == aF {
		goto m
	}
	aG = m.G5
	if e != aG {
		goto B
	}
m:
	aH = m.G9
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
	aI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[54])))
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
	aK = m.G9
	if f == aK {
		goto p
	}
	aL = m.G10
	if f == aL {
		goto p
	}
	aM = m.G5
	if f != aM {
		goto E
	}
p:
	aN = m.G9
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
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[54])))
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[52])))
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
	ap = Fn4730(m, l3, l1+l2<<2, b+56, b+52, l2, t, ao+73234)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 73234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	aq = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+104287, b+32)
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
func Fn5852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, w, V, h, x, p, y, q, z, W, X, r, A, s, B int32
	var i, Y, Z, aa, ab, ac, C, t, u, D, ad, E, F, v, d, e int32
	var ae, af, ag, ah, G, c, ai, aj, H, I, J, f, j, K, L, N int32
	var O, g, k, ak, al, am, l, P, Q, n, R, S, T, o int32
	var an int64
	_, _ = aa, am
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	if l3 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto i
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21920
	Y = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+104287, b)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	T = m.G1
	Fn5798(m, T+6293, 36, T+1149)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 21920
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+104287, b+32)
	a = m.M
	goto b
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G27
	if ai != aj {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		f = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	f = c
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		o = f
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		o = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto f
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto r
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
s:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ad == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto s
	}
	v = E
r:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = v
	e = b + 72 + v<<2
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == 0 {
		g = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if af != 0 {
		goto u
	}
	g = d + 1
	goto a
l:
	ab = m.G1
	ac = Fn5843(m, l3, x, b+56, b+72, l2, h, ab+6530)
	a = m.M
	if ac < 0 {
		goto b
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	X = Fn5843(m, l3, x, b+56, b+72, l2, h, W+6530)
	a = m.M
	if X < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ag == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ah == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto t
	}
	goto d
q:
	I = m.Env.PyObject_Str(m, c)
	a = m.M
	if I != 0 {
		f = I
		goto g
	}
	J = m.G1
	Fn5798(m, J+6293, 37, J+1149)
	a = m.M
	f = 0
	goto g
}
func Fn5868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	ay = m.G12
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+104287, b)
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
	Fn5798(m, at+6381, 72, at+1149)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 6530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aU = m.G12
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+104287, b+32)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[60])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[61])))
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
	aT = m.G21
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
	ae = Fn5791(m, i, ac, ad)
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
	aC = Fn5843(m, l3, G, b+56, b+72, l2, n, aB+6530)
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
	ax = Fn5843(m, l3, G, b+56, b+72, l2, n, aw+6530)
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
	Fn5798(m, ak+6381, 73, ak+1149)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, T, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn5800(m, C)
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
func Fn6101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, at, b, G, l, H, t, I, u, J, v, K, w, au, av, x int32
	var L, y, N, z, O, n, aw, ax, ay, A, az, aA, P, Q, B, C int32
	var aB, D, E, e, f, aC, aD, aE, aF, R, c, S, d, i, g, T int32
	var aG, aH, aI, o, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var h, ag, ah, ai, aj, ak, al, j, p, aJ, aK, aL, q, am, an, r int32
	var ao, ap, s, aq, ar, as, k int32
	var aM, aN int64
	_, _ = ay, aL
	F = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == F {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 90708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	aw = m.G12
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+104287, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	as = m.G1
	Fn5898(m, as+90578, 347, as+1745)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 90708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21920
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+104287, b+32)
	a = m.M
	goto b
v:
	j = f + 2
	goto a
w:
	j = f + 3
	goto a
x:
	j = l2 + C
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = m.Env.PyList_New(m, int32(1))
	a = m.M
	if g == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aG))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483645), int32(0))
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
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto p
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
p:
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
	if i == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if d == 0 {
		k = h
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		k = h
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = h
	goto d
r:
	P = 3
	Q = l2 & P
	if Q == P {
		E = l2
		goto B
	}
	B = b + 80 + l2<<2
	C = 0
C:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto x
	}
	D = C + 1
	if Q^D != 3 {
		B = B + 4
		C = D
		goto C
	}
	E = l2 + D
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + E<<2
	f = E
D:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aD != 0 {
		goto E
	}
	j = f + 1
	goto a
s:
	A = 0
	az = m.G1
	aA = Fn6017(m, l3, H, b+64, A, b+80, l2, l, az+90708, A)
	a = m.M
	if aA < A {
		goto b
	}
	goto r
j:
	if l2 != 3 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = 0
	au = m.G1
	av = Fn6017(m, l3, H, b+64, w, b+80, l2, l, au+90708, w)
	a = m.M
	if av < w {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
E:
	aE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aF == 0 {
		goto w
	}
	R = f + 4
	if R != 3 {
		e = e + 16
		f = R
		goto D
	}
	goto e
f:
	af = m.G1
	Fn5898(m, af+90578, 348, af+1745)
	a = m.M
	h = 0
	goto p
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn6133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5911(m, l0)
	a = m.M
	goto g
a:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bd == 0 {
		goto b
	}
	aA = m.G1
	Fn6081(m)
	a = m.M
	Fn5898(m, aA+68338, b, aA+1745)
	a = m.M
	goto b
c:
	a2 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[68])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[69])))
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
	bb = m.G21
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
	n = Fn5893(m, l, ah, ai, aj)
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
	ar = Fn6130(m, l0, n, c+12)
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
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+57674)
	a = m.M
	b = z
	goto a
D:
	aI = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[65])))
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
	aM = m.G9
	if d == aM {
		goto m
	}
	aN = m.G10
	if d == aN {
		goto m
	}
	aO = m.G5
	if d != aO {
		goto G
	}
m:
	aP = m.G9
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
	G = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[68])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[69])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	u = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[67])))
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
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, S, a0)
	a = m.M
	if a1 != 0 {
		goto O
	}
	b = 488
	goto a
o:
	T = Fn5901(m, u)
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
func Fn8023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aw, b, ax, u, v, E, w, ay, az, h, p, aA, aB, aC, q int32
	var F, c, aD, aE, aF, r, aG, aH, aI, G, H, I, aJ, x, aK, k int32
	var J, K, aL, aM, aN, L, d, aO, N, aP, O, aQ, aR, e, P, aS int32
	var aT, Q, aU, aV, aW, i, R, S, aX, aY, y, z, T, U, V, W int32
	var l, X, j, Y, Z, g, aa, ab, ac, ad, ae, af, A, aZ, ag, a0 int32
	var ah, a1, a2, ai, s, aj, a3, ak, a4, al, a5, a6, B, am, an, ao int32
	var C, ap, aq, ar, f, as, n, t, at, au, av, o int32
	var a7 int64
	_, _ = aC, aI
	D = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ax = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == D {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 16690
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104833
	aG = m.G12
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+104287, b)
	a = m.M
b:
	av = m.G1
	Fn7816(m, av+16656, 139, av+1028)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		o = n
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		o = n
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		o = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = n
	goto c
a:
	as = m.G1
	Fn7816(m, as+16656, f, as+1028)
	a = m.M
	n = 0
	goto j
e:
	f = 142
	goto a
k:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	goto e
l:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	C = 142
	if e == 0 {
		f = C
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		f = C
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		f = C
		goto a
	}
	ar = e
	goto k
u:
	if 1073741823 < s {
		f = A
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am == 0 {
		ar = g
		goto k
	}
	f = A
	goto a
d:
	a3 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[71])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if al == 0 {
		goto v
	}
	a5 = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	B = a5
w:
	if B != 0 {
		n = B
		goto j
	}
	f = 143
	goto a
x:
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	x = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, x, aK)
	a = m.M
	if k == 0 {
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	d = k
n:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[74])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto z
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	e = aQ
A:
	if e == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = m.G11
	aT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
	if P == aS {
		goto B
	}
	aU = m.G33
	if P != aU {
		goto C
	}
B:
	aV = Fn8014(m, e, Q)
	a = m.M
	i = aV
D:
	if i == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = m.G21
	if aX == aY {
		goto E
	}
	l = d
	X = b + 60
	j = 0
	Y = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Z = 0
	g = Fn7827(m, l, X, Y, Z)
	a = m.M
	if j == Z {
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
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	A = 142
	if g == 0 {
		f = A
		goto a
	}
	aZ = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[71])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if ah == 0 {
		goto G
	}
	a1 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, g)
	a = m.M
	ai = a1
H:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai < 0 {
		goto u
	}
	if 1073741823 < s {
		goto d
	}
	aj = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
I:
	if h == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
g:
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[71])))
	aF = m.Env.PyObject_HasAttrWithError(m, c, aE)
	a = m.M
	switch aF + 1 {
	case 0:
		f = 141
		goto a
	case 1:
		goto x
	default:
		goto d
	}
h:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
i:
	w = 0
	ay = m.G1
	az = Fn8002(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, ay+16690, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < w {
		goto I
	}
	if l2 != 0 {
		c = h
		goto g
	}
	if h != 0 {
		c = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 16690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+104287, b+32)
	a = m.M
	goto b
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto i
y:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto L
	}
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, K, aM)
	a = m.M
	if aN == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	L = Fn7832(m, x)
	a = m.M
	if L == 0 {
		goto e
	}
	d = L
	goto n
z:
	aR = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	e = aR
	goto A
C:
	aW = m.Env.PyObject_GetItem(m, e, Q)
	a = m.M
	i = aW
	goto D
E:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
M:
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
N:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	l = y
	X = b + 56
	j = z
	Y = 2
	goto F
G:
	a2 = m.Env.PyObject_SetAttr(m, c, ag, g)
	a = m.M
	ai = a2
	goto H
v:
	a6 = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	B = a6
	goto w
}
func Fn8340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, J, aw, s, K, B, L, C, N, ax, ay, D, O, E, P int32
	var t, az, aA, aB, aC, aD, Q, F, G, R, aE, S, T, H, h, i int32
	var aF, aG, aH, aI, U, V, u, I, W, aJ, X, Y, l, aK, aL, Z int32
	var aa, ab, ac, ad, c, ae, v, d, af, aM, aN, aO, ag, aP, aQ, aR int32
	var n, aS, aT, aU, aV, e, o, p, ah, ai, j, k, aj, g, f, ak int32
	var al, w, am, an, x, ao, ap, q, y, aW, aX, aY, z, aq, ar, A int32
	var as, at, au, r int32
	var aZ int64
	_, _, _ = aB, aK, aY
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	K = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 64665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21920
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, t+104287, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	au = m.G1
	Fn8105(m, au+64636, 159, au+1715)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 64665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, y+104287, b+32)
	a = m.M
	goto c
t:
	q = h + 2
	goto b
u:
	q = h + 3
	goto b
f:
	V = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[78])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[79])))
	if W < 1 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aJ != 12 {
		goto n
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[79]))) = Y
	l = *(*int32)(unsafe.Add(a, uint32(X+941972+Y<<2)+2296))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aK = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	c = l
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
w:
	v = 160
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		j = v
		k = c
		goto a
	}
	af = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[80])))
	aN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[81])))
	aO = m.Env.PyDict_SetItem(m, d, aM, aN)
	a = m.M
	if aO < 0 {
		goto i
	}
	ag = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[82])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[83])))
	aR = m.Env.PyDict_SetItem(m, d, aP, aQ)
	a = m.M
	if aR < 0 {
		goto i
	}
	n = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	e = Fn8095(m, n+806244, 8, aS, c, aT, aU, aV)
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		g = c
		f = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		g = c
		f = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = c
	f = e
g:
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = f
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		r = f
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		r = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = f
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		H = l2
		goto x
	}
	F = l2
	G = b + 72 + l2<<2
	R = Q
y:
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if aE == 0 {
		q = F
		goto b
	}
	S = F + 1
	T = R + -1
	if T != 0 {
		F = S
		G = G + 4
		R = T
		goto y
	}
	H = S
x:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 72 + H<<2
z:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		q = h
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto A
	}
	q = h + 1
	goto b
q:
	aC = m.G1
	aD = Fn8316(m, l3, K, b+56, b+72, l2, s, aC+64665)
	a = m.M
	if aD < 0 {
		goto c
	}
	goto p
l:
	if l2 != 2 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	ax = m.G1
	ay = Fn8316(m, l3, K, b+56, b+72, l2, s, ax+64665)
	a = m.M
	if ay < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
A:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto u
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto z
	}
	goto f
a:
	aj = m.G1
	Fn8105(m, aj+64636, j, aj+1715)
	a = m.M
	g = k
	f = 0
	goto g
n:
	aL = *(*int32)(unsafe.Add(a, uint32(u)+152))
	Z = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto v
	}
	aa = 159
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		j = aa
		k = ab
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	j = aa
	k = ad
	goto a
i:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		j = v
		k = c
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		j = v
		k = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = v
	k = c
	goto a
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	a7 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21920
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+104287, b)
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
	Fn8478(m, aC+89678, 751, aC+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21920
	a4 = m.G12
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+104287, b+32)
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
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[90])))
	J = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[91])))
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
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		K = af
		goto z
	}
	ah = m.G10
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
	aL = Fn8676(m, l3, O, b+56, F, b+72, l2, r, aK+90028, F)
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
	aG = Fn8676(m, l3, O, b+56, C, b+72, l2, r, aF+90028, C)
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
	Fn8439(m, u)
	a = m.M
	Fn8439(m, v)
	a = m.M
	as = m.G1
	Fn8478(m, as+89678, 752, as+2303)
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
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, aa, aU)
	a = m.M
	if aV == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	ab = Fn8485(m, J)
	a = m.M
	if ab == 0 {
		goto p
	}
	i = ab
	goto l
y:
	aW = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[92])))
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
	al = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[92])))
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
	d = Fn8739(m, e, j)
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
func Fn9331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37365
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21920
	aL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 5130
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+104287, b)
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
	Fn9085(m, aD+37334, 177, aD+1075)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 37365
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21920
	aY = m.G12
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+104287, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[96])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[97])))
	if Y < 1 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aP != 24 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[97]))) = aa
	f = *(*int32)(unsafe.Add(a, uint32(Z+951316+aa<<2)+1444))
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
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	q = Fn9290(m, aT, aS+5102, aU, c, aV, aW, aX)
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
	aG = Fn9277(m, l3, l1+l2<<2, b+64, b+80, l2, z, aF+37365)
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
	k = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[95])))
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
	o = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[95])))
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
	V = g + 5883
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
	Fn9085(m, ak+37334, 177, ak+1075)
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
func Fn9469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+104287, b)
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
	Fn9364(m, av+53242, 296, av+2775)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 53383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+104287, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[105])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[107])))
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
	aV = m.G21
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
	ag = Fn9359(m, i, ae, af)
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
	aE = Fn9426(m, l3, I, b+56, A, b+72, l2, n, aD+53383, A)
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
	az = Fn9426(m, l3, I, b+56, x, b+72, l2, n, ay+53383, x)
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
	Fn9364(m, am+53242, 305, am+2775)
	a = m.M
	j = 0
	goto B
v:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn9367(m, E)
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
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, A, ao, n, B, t, C, u, D, ap, aq, v, E, w, F int32
	var o, ar, as, at, au, av, G, x, y, H, aw, I, J, z, g, h int32
	var ax, ay, az, aA, K, aB, L, j, c, aC, N, aD, aE, d, O, aF int32
	var aG, e, P, Q, R, aH, aI, p, S, T, U, V, W, X, Y, Z int32
	var i, aa, ab, ac, ad, f, ae, af, ag, ah, k, q, aJ, aK, aL, r int32
	var ai, aj, s, ak, al, am, l int32
	var aM int64
	_, _ = at, aL
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aM = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto i
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	ar = m.G12
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+104287, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	am = m.G1
	Fn9652(m, am+51158, 919, am+2501)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 51423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+104287, b+32)
	a = m.M
	goto b
t:
	k = g + 2
	goto a
u:
	k = g + 3
	goto a
e:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[110])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if N == 0 {
		goto v
	}
	aD = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	d = aD
w:
	if d == 0 {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if e != 0 {
		goto z
	}
	Y = 921
A:
	Z = m.G1
	Fn9652(m, Z+51158, Y, Z+2501)
	a = m.M
	i = 0
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if e == 0 {
		f = i
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		f = i
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		f = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = i
f:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		l = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		l = f
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto B
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		k = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto C
	}
	z = I
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = z
	h = b + 72 + z<<2
D:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		k = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto E
	}
	k = g + 1
	goto a
q:
	au = m.G1
	av = Fn9778(m, l3, B, b+56, b+72, l2, n, au+51423)
	a = m.M
	if av < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ap = m.G1
	aq = Fn9778(m, l3, B, b+56, b+72, l2, n, ap+51423)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
E:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto u
	}
	K = g + 4
	if K != 2 {
		g = K
		h = h + 16
		goto D
	}
	goto e
v:
	aE = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	d = aE
	goto w
x:
	X = m.G1
	Fn9652(m, X+51158, 920, X+2501)
	a = m.M
	f = 0
	goto f
z:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if p == 0 {
		Y = 922
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		i = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
	i = e
	goto k
}
func Fn10211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, j+104287, b)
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
	Fn10080(m, az+74496, 236, az+2360)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21920
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+104287, b+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[116])))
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
	aJ = Fn10172(m, l3, I, b+64, E, b+96, l2, i, aI+74606, E)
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
	aE = Fn10172(m, l3, I, b+64, z, b+96, l2, i, aD+74606, z)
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
	Fn10080(m, ai+74496, 237, ai+2360)
	a = m.M
	f = 0
	goto q
}
func Fn10228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[117])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104833
	aS = m.G12
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, s+104287, b)
	a = m.M
a:
	aH = m.G1
	Fn10080(m, aH+87134, 313, aH+2360)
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
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[119])))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aZ = m.G27
	if aY == aZ {
		c = t
		goto r
	}
	Z = Fn10188(m, t, aX)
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
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[120])))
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
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+549040+v<<1))))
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
	bf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = Fn10190(m, b+64, 5, bi+bj+15, ax<<25>>31+int32(uint32(ax)>>2)&7)
	a = m.M
	if ay != 0 {
		goto K
	}
	k = f
	l = c
b:
	Fn10064(m, k)
	a = m.M
	Fn10064(m, l)
	a = m.M
	aD = m.G1
	Fn10080(m, aD+87134, 314, aD+2360)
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
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[118])))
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
	aL = Fn10172(m, l3, l1+l2<<2, b+64, H, b+60, l2, F, aK+87816, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104833
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, q+104287, b+32)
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
func Fn10249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, j+104287, b)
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
	Fn10080(m, az+74522, 537, az+2360)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21920
	aR = m.G12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+104287, b+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[116])))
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
	aJ = Fn10172(m, l3, I, b+64, E, b+96, l2, i, aI+74606, E)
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
	aE = Fn10172(m, l3, I, b+64, z, b+96, l2, i, aD+74606, z)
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
	Fn10080(m, ai+74522, 538, ai+2360)
	a = m.M
	f = 0
	goto q
}
func Fn10250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, E, aw, v, w, F, x, G, y, ax, ay, H, az, i, I int32
	var z, aA, j, aB, aC, aD, k, J, K, l, L, A, B, N, aE, n int32
	var O, e, d, aF, aG, aH, f, aI, P, Q, R, aJ, aK, aL, o, S int32
	var T, U, p, V, W, X, q, C, aM, aN, aO, Y, Z, aP, aQ, c int32
	var aa, ab, ac, ad, aR, aS, r, ae, D, af, ag, ah, ai, aj, aT, ak int32
	var aU, al, aV, aW, am, an, ao, ap, s, aq, g, t, ar, as, u, at int32
	var au, h int32
	var aX int64
	_, _, _ = aD, aI, aL
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 80351
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	P = f + 5130
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	if l2 < 1 {
		goto u
	}
	Q = 2
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	if l2 < 1 {
		goto w
	}
	R = f + 21920
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aJ = m.G12
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, f+104287, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	U = m.G1
	Fn10080(m, U+78583, 558, U+2360)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		h = g
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		h = g
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = g
	goto b
c:
	aq = m.G1
	Fn10080(m, aq+78583, s, aq+2360)
	a = m.M
	g = 0
	goto g
y:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = b + 68
	X = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[127])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[128])))
	if C != aM {
		goto A
	}
	Y = 24
B:
	Z = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	if Z == 0 {
		goto m
	}
	aP = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, W, -2147483646, 0)
	a = m.M
	c = aP
C:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	ac = 559
	if c == 0 {
		s = ac
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto i
	}
	D = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		ag = D
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto i
	}
	ag = af
E:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if r == 0 {
		s = ac
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aT = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[130])))
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aU)+76))
	if al == 0 {
		goto F
	}
	aV = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, p, ak, e)
	a = m.M
	am = aV
G:
	if 0 <= am {
		goto H
	}
	s = 560
	goto c
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto y
	}
	aF = m.G1
	aG = m.G6
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+43478)
	a = m.M
	s = 559
	goto c
j:
	switch l2 + -1 {
	case 0:
		A = 0
		goto p
	case 1:
		goto I
	default:
		goto r
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
k:
	y = 0
	ax = m.G1
	ay = Fn10172(m, l3, l1+l2<<2, b+64, y, b+56, l2, v, ax+80351, y)
	a = m.M
	if ay < y {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H != 0 {
		z = H
		goto J
	}
	az = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[126])))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	z = i
J:
	if l2 != 0 {
		e = z
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA != 0 {
		e = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 104833
	aB = m.G12
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, j+104287, b+32)
	a = m.M
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	goto k
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto l
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	if A != 0 {
		e = A
		goto d
	}
	aE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[126])))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	e = n
	goto d
I:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	A = l
	goto p
s:
	P = f + 5883
	goto t
u:
	Q = 1
	goto v
w:
	R = f + 104833
	goto x
m:
	aQ = m.Env.PyObject_VectorcallDict(m, q, W, int32(-2147483646), int32(0))
	a = m.M
	c = aQ
	goto C
A:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(C)+85)))
	if aN&8 == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)+28))
	Y = aO
	goto B
F:
	aW = m.Env.PyObject_SetAttr(m, p, ak, e)
	a = m.M
	am = aW
	goto G
H:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		g = an
		goto g
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	g = ap
	goto g
}
func Fn10318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[132])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 37586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+104287, b)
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
	Fn10080(m, av+37569, 1361, av+2360)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 37586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+104287, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	c = Fn10076(m, aL, C, C)
	a = m.M
	if c != 0 {
		goto v
	}
	S = m.G1
	Fn10080(m, S+37569, 1367, S+2360)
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
	aE = Fn10172(m, l3, H, b+64, y, b+56, l2, n, aD+37586, y)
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
	az = Fn10172(m, l3, H, b+64, v, b+56, l2, n, ay+37586, v)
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
	aM = m.G42
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	F = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	e = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[137])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[138])))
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
	Fn10080(m, ak+37569, 1370, ak+2360)
	a = m.M
	j = ae
	goto j
f:
	aj = m.G1
	Fn10080(m, aj+37569, 1368, aj+2360)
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
func Fn10320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	aZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59330
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+104287, b)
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
	Fn10080(m, av+59313, 1383, av+2360)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59330
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21920
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+104287, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	c = Fn10076(m, aL, C, C)
	a = m.M
	if c != 0 {
		goto v
	}
	S = m.G1
	Fn10080(m, S+59313, 1389, S+2360)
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
	aE = Fn10172(m, l3, H, b+64, y, b+56, l2, n, aD+59330, y)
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
	az = Fn10172(m, l3, H, b+64, v, b+56, l2, n, ay+59330, v)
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
	aM = m.G42
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	F = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	e = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[137])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[142])))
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
	Fn10080(m, ak+59313, 1392, ak+2360)
	a = m.M
	j = ae
	goto j
f:
	aj = m.G1
	Fn10080(m, aj+59313, 1390, aj+2360)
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
func Fn10323(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[143])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144])))
	if U < 1 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aK != 28 {
		goto e
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[144]))) = W
	j = *(*int32)(unsafe.Add(a, uint32(V+960436+W<<2)+3224))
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
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[145])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[146])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[147])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[146])))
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
	Fn10064(m, o)
	a = m.M
	Fn10064(m, n)
	a = m.M
	aG = m.G1
	Fn10080(m, aG+44546, p, aG+2360)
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
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, ae, aQ)
	a = m.M
	if aR == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	af = Fn10099(m, H)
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
	aU = m.G16
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	aj = Fn10099(m, J)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4
	C = 1453
	a5 = m.G6
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	s = Fn10092(m, a6, f+12, -2147483647)
	a = m.M
	if s == K {
		g = b
		h = K
		i = C
		goto a
	}
	D = 0
	Fn10206(m, s, D)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a9
	E = 1455
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	t = Fn10092(m, bb, f+12, -2147483647)
	a = m.M
	if t == L {
		g = b
		h = L
		i = E
		goto a
	}
	F = 0
	Fn10206(m, t, F)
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
	bc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[145])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[147])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[150])))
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
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, au, bf)
	a = m.M
	if bg == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	av = Fn10099(m, N)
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
	P = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[151])))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	aB = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[145])))
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[147])))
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
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[152])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[154])))
	e = Fn10086(m, w+837592, br, b, bs, bt, bu)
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
	bo = m.G16
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aD, bp)
	a = m.M
	if bq == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aE = Fn10099(m, Q)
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
func Fn10571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10461(m, l0)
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
	Fn10567(m)
	a = m.M
	Fn10448(m, aU+26603, 227, aU+1987)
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
	a7 = m.G31
	if T == a7 {
		goto A
	}
	a8 = m.G32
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
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.Env.PyErr_SetString(m, a0, aY+27013)
	a = m.M
	goto a
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = P + 97487
		a1 = m.G38
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, P+7505, c)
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
	bl = Fn10573(m)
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
	aI = 21920
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH + aI
	bm = m.G22
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, aH+45284, c+48)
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
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, ba+104371, c+16)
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
	ab = 21920
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa + ab
	be = m.G22
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, aa+45284, c+32)
	a = m.M
	h = b
	i = H
	goto b
M:
	ab = 104833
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
	bj = Fn10572(m, bi)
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
	aI = 104833
	goto H
}
func Fn11194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[155])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 61668
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 104833
	aK = m.G12
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+104287, b+16)
	a = m.M
a:
	az = m.G1
	Fn11017(m, az+61658, 339, az+2551)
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
	y = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[157])))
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
	Fn10992(m, E)
	a = m.M
	Fn10992(m, F)
	a = m.M
	Fn10992(m, G)
	a = m.M
	au = m.G1
	Fn11017(m, au+61658, H, au+2551)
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
	L = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[156])))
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
	aD = Fn11118(m, l3, l1+l2<<2, b+80, b+92, l2, w, aC+61668)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 61668
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 104833
	aE = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+104287, b+48)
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
	Fn11017(m, at+61658, 341, at+2551)
	a = m.M
	j = 0
	goto d
i:
	if R == 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aQ != 0 {
		aR = Fn11123(m, c, y)
		a = m.M
		d = aR
		goto j
	}
F:
	aS = Fn11124(m, c, y)
	a = m.M
	d = aS
	goto j
z:
	aT = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[158])))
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
	i = Fn11125(m, d, e)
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
	A = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[159])))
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
		aW = Fn11123(m, c, z)
		a = m.M
		e = aW
		goto n
	}
H:
	aX = Fn11124(m, c, z)
	a = m.M
	e = aX
	goto n
q:
	if ad == 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if a0 != 0 {
		a1 = Fn11123(m, c, A)
		a = m.M
		f = a1
		goto r
	}
I:
	a2 = Fn11124(m, c, A)
	a = m.M
	f = a2
	goto r
G:
	g = Fn11125(m, i, f)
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
	a5 = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+61493, b)
	a = m.M
	s = g
	t = 343
	goto c
K:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[160])))
	l = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	if l == 0 {
		s = g
		t = 343
		goto c
	}
	ao = Fn11125(m, g, l)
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
func Fn11574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11375(m, l0)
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
	Fn11541(m)
	a = m.M
	Fn11364(m, aR+12075, j, aR+2380)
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
	bb = m.G32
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
	bi = m.G21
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
	w = Fn11362(m, r, aE, aD, N)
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
	aW = m.G12
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+27013)
	a = m.M
	j = Q
	goto a
E:
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[161])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[162])))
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
	a4 = m.G32
	if aa == a4 {
		goto J
	}
	a5 = m.G31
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
	bd = m.G23
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn11387(m, ap, be)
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
func Fn11779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21920
	aE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	R = f + 5130
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto x
	}
	S = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+104287, b)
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
	Fn11626(m, au+73805, 202, au+2932)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 73820
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21920
	aT = m.G12
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+104287, b+32)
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
	m.Env.PyErr_SetString(m, aL, aJ+43478)
	a = m.M
p:
	ag = m.G1
	Fn11626(m, ag+73805, 203, ag+2932)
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
	ax = Fn11780(m, l3, l1+l2<<2, b+64, b+80, l2, v, aw+73820)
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
	R = f + 5883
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
	n = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[165])))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[166])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[167])))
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
func Fn11954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[170])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21920
	aD = m.G12
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+104287, b)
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
	Fn11626(m, ax+74590, 1547, ax+2932)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 74606
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21920
	aP = m.G12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+104287, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[171])))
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
	aH = Fn11780(m, l3, G, b+64, b+96, l2, i, aG+74606)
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
	aC = Fn11780(m, l3, G, b+64, b+96, l2, i, aB+74606)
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
	Fn11626(m, ag+74590, 1548, ag+2932)
	a = m.M
	f = 0
	goto q
}
func Fn11960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a8 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104833
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+104287, b)
	a = m.M
a:
	aC = m.G1
	Fn11626(m, aC+5751, 1642, aC+2932)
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
	Fn11626(m, az+5751, 1644, az+2932)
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
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[173])))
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
	aG = Fn11780(m, l3, l1+l2<<2, b+64, b+76, l2, C, aF+5767)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 5767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104833
	aH = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, t+104287, b+32)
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
	aR = m.G32
	if V == aR {
		goto D
	}
	aS = m.G31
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
	aW = m.G32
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
	an = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[174])))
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
	aY = m.G23
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = Fn11666(m, ag, aZ)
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
func Fn12138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[176])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 31007
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21920
	aA = m.G12
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+104287, b)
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
	Fn12032(m, av+30980, 125, av+2742)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 31007
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21920
	aX = m.G12
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+104287, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[177])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[178])))
	e = m.Env.PyNumber_Add(m, d, aN)
	a = m.M
	if e != 0 {
		goto y
	}
	E = 131
m:
	af = m.G1
	Fn12032(m, af+30980, E, af+2742)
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
	aE = Fn12116(m, l3, H, b+56, z, b+72, l2, o, aD+31007, z)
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
	az = Fn12116(m, l3, H, b+56, w, b+72, l2, o, ay+31007, w)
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
	aV = m.G10
	if 1073741823 < ad {
		ae = aV
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
	aW = m.G10
	ae = aW
H:
	j = d
	k = ae
	F = 0
	goto n
x:
	ac = m.G1
	Fn12032(m, ac+30980, 130, ac+2742)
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
	aO = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Y {
		goto g
	}
	aP = m.G10
	*(*int32)(unsafe.Add(a, uint32(aP))) = Y + 1
	goto g
I:
	q = m.Env.PySequence_Contains(m, i, e)
	a = m.M
	if q < 0 {
		E = W
		goto m
	}
	aQ = m.G10
	aR = m.G9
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
	aT = m.G9
	if 1073741823 < aa {
		ab = aT
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
	aU = m.G9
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
func Fn12155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[179])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 55685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104833
	aF = m.G12
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+104287, b)
	a = m.M
b:
	au = m.G1
	Fn12032(m, au+55666, 357, au+2742)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
j:
	if c == 0 {
		goto a
	}
	aJ = m.G9
	if c == aJ {
		goto k
	}
	aK = m.G10
	if c == aK {
		goto k
	}
	aL = m.G5
	if c != aL {
		goto t
	}
k:
	aM = m.G9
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
	aN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[182])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[183])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[184])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[180])))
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
	a1 = m.G21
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
	ab = Fn12026(m, l, Z, aa)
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
	D = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[180])))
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
	ay = Fn12116(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ax+55685, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 55685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104833
	az = m.G12
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+104287, b+32)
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
	Fn12032(m, ar+55666, 358, ar+2742)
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
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[181])))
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
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, O, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	P = Fn12039(m, w)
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
func Fn12351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, D, ay, E, w, x, F, y, G, az, aA, H, o, I, z int32
	var aB, p, aC, aD, aE, q, J, K, r, L, A, B, N, s, O, c int32
	var aF, C, aG, aH, aI, aJ, aK, f, aL, P, Q, R, aM, aN, aO, t int32
	var S, T, U, V, W, l, d, X, aP, aQ, g, h, Y, Z, aa, aR int32
	var ab, ac, ad, ae, af, aS, aT, aU, aV, aW, ag, aX, ah, aY, aZ, ai int32
	var aj, ak, al, i, j, am, an, ao, ap, aq, ar, e, as, k, u, at int32
	var au, v, av, aw, n int32
	var a0 int64
	_, _, _ = aE, aL, aO
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 80351
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	P = f + 5130
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	if l2 < 1 {
		goto A
	}
	Q = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	if l2 < 1 {
		goto C
	}
	R = f + 21920
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, f+104287, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	U = m.G1
	Fn12266(m, U+75735, 22, U+2566)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = k
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		n = k
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = k
	goto c
a:
	as = m.G1
	Fn12266(m, as+75735, e, as+2566)
	a = m.M
	k = 0
	goto g
i:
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
	if i == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if j == 0 {
		e = l
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		e = l
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = l
	goto a
o:
	aW = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[188])))
	aX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if ah == 0 {
		goto E
	}
	aY = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, C, ag, c)
	a = m.M
	ai = aY
F:
	if 0 <= ai {
		goto G
	}
	e = 24
	goto a
p:
	if W == 0 {
		goto q
	}
	l = 23
	d = m.Env.PySet_New(m, c)
	a = m.M
	if d == 0 {
		e = l
		goto a
	}
	X = 0
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[190])))
	g = Fn12261(m, aQ)
	a = m.M
	if g != 0 {
		goto H
	}
	i = 0
	j = X
	goto i
I:
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= V {
		W = V
		goto p
	}
	e = 23
	goto a
d:
	aF = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[187])))
	if aG == 0 {
		goto o
	}
	aH = m.G9
	if c == aH {
		goto r
	}
	aI = m.G10
	if c == aI {
		goto r
	}
	aJ = m.G5
	if c != aJ {
		goto I
	}
r:
	aK = m.G9
	W = base.B2i32(c == aK)
	goto p
k:
	switch l2 + -1 {
	case 0:
		A = 0
		goto s
	case 1:
		goto J
	default:
		goto x
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	az = m.G1
	aA = Fn12352(m, l3, l1+l2<<2, b+56, b+72, l2, w, az+80351)
	a = m.M
	if aA < 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		z = H
		goto K
	}
	o = *(*int32)(unsafe.Add(a, uint32(E)+8))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = o
K:
	if l2 != 0 {
		c = z
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB != 0 {
		c = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104833
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+104287, b+32)
	a = m.M
	goto e
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto l
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto m
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		c = A
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(E)+8))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	c = s
	goto d
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	A = r
	goto s
y:
	P = f + 5883
	goto z
A:
	Q = 1
	goto B
C:
	R = f + 104833
	goto D
q:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[189])))
	aU = m.G40
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn12300(m, aV, aT, 0)
	a = m.M
	e = 23
	goto a
H:
	h = m.Env.PySet_New(m, g)
	a = m.M
	if h == 0 {
		i = g
		j = X
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	aa = 0
	aR = m.Env.PyObject_RichCompare(m, d, h, int32(1))
	a = m.M
	ab = Fn12353(m, aR)
	a = m.M
	if !(aa <= ab) {
		i = aa
		j = h
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if ab != 0 {
		goto o
	}
	goto q
E:
	aZ = m.Env.PyObject_SetAttr(m, C, ag, c)
	a = m.M
	ai = aZ
	goto F
G:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		k = aj
		goto g
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	k = al
	goto g
}
