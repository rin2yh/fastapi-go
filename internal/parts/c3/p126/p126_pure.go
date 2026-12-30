//go:build !arm64 && !amd64

package p126

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p125"
	"unsafe"
)

func Fn538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 92307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+102398, b)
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
	Fn359(m, ap+92275, 321, ap+2146)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 92307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+102398, b+32)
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
	m.Env.PyErr_SetString(m, aJ, aH+42410)
	a = m.M
h:
	ag = m.G1
	Fn359(m, ag+92275, 327, ag+2146)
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
	ay = Fn490(m, l3, G, b+64, z, b+56, l2, o, ax+92307, z)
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
	at = Fn490(m, l3, G, b+64, w, b+56, l2, o, as+92307, w)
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
	R = m.G24
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		d = R
		goto a
	}
	T = m.G24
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
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 14127
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+102398, b)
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
	Fn359(m, au+14100, 744, au+2146)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 14127
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+102398, b+32)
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
	aD = Fn490(m, l3, J, b+56, B, b+72, l2, o, aC+14127, B)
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
	ay = Fn490(m, l3, J, b+56, y, b+72, l2, o, ax+14127, y)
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
	Fn359(m, al+14100, g, al+2146)
	a = m.M
	r = 0
	goto n
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto p
	}
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, W, aM)
	a = m.M
	if aN != 0 {
		goto H
	}
	g = 746
	goto a
p:
	X = Fn362(m, F)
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
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5799
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 102944
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, v+102398, b)
	a = m.M
a:
	aC = m.G1
	Fn632(m, aC+5771, 314, aC+1605)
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
	aU = m.G25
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
	f = Fn619(m, a5)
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
	Fn602(m, R)
	a = m.M
	Fn602(m, Q)
	a = m.M
	aB = m.G1
	Fn632(m, aB+5771, P, aB+1605)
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
	aL = Fn760(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, aK+5799, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 5799
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 102944
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+102398, b+32)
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
	Fn667(m, r, j, j, j)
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
	ai = Fn782(m, a1)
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
	bb = m.G28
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
	r = Fn628(m, q, au, av, aw)
	a = m.M
	Fn602(m, N)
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
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, I, ax, n, J, w, K, x, L, y, ay, az, z, N, A int32
	var O, o, aA, aB, aC, B, aD, aE, P, C, D, Q, aF, R, S, E int32
	var f, g, aG, aH, aI, aJ, T, U, aK, aL, F, aM, i, V, W, aN int32
	var aO, aP, X, c, aQ, aR, G, H, Y, Z, aa, ab, h, ac, j, ad int32
	var ae, d, af, ag, ah, ai, aj, p, q, ak, al, am, e, r, an, ao int32
	var s, ap, aq, k, t, aS, aT, aU, u, ar, as, v, at, au, av, l int32
	var aV int64
	_, _ = aC, aU
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aV = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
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
	J = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+102398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	av = m.G1
	Fn632(m, av+50992, 596, av+1605)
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
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 51538
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 21592
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+102398, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto b
u:
	k = f + 3
	goto b
f:
	U = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	aM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, F, aM)
	a = m.M
	if i == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		c = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	c = i
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = m.G28
	if aQ == aR {
		goto w
	}
	h = 0
	ac = b + 60
	j = c
	ad = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ae = 0
	d = Fn628(m, j, ac, ad, ae)
	a = m.M
	if h == ae {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	aj = 0
	p = Fn749(m, d, 1, aj)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == aj {
		goto y
	}
	if 1073741823 < q {
		e = p
		goto i
	}
	ak = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		e = p
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = e
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		l = e
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		l = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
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
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF == 0 {
		k = C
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
	f = E
	g = b + 72 + E<<2
B:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG == 0 {
		k = f
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aH != 0 {
		goto C
	}
	k = f + 1
	goto b
q:
	B = 0
	aD = m.G1
	aE = Fn760(m, l3, J, b+56, B, b+72, l2, n, aD+51538, B)
	a = m.M
	if aE < B {
		goto c
	}
	goto o
k:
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
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	ay = m.G1
	az = Fn760(m, l3, J, b+56, y, b+72, l2, n, ay+51538, y)
	a = m.M
	if az < y {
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
	goto l
C:
	aI = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aI == 0 {
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aJ == 0 {
		goto u
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto B
	}
	goto f
a:
	am = m.G1
	Fn632(m, am+50992, 598, am+1605)
	a = m.M
	e = 0
	goto i
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto H
	}
	aN = m.G17
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, W, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	X = Fn635(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto m
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
I:
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	h = H
	ac = b + 56
	j = G
	ad = 2
	goto x
y:
	if 1073741823 < q {
		goto a
	}
	al = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a6 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 55101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 102944
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+102398, b)
	a = m.M
b:
	T = m.G1
	Fn1708(m, T+55082, 436, T+2326)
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
	Fn1708(m, aw+55082, 437, aw+2326)
	a = m.M
	e = 0
	goto c
e:
	U = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	B = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[23])))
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
	d = Fn1714(m, l, ac, ad)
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
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	E = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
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
	a4 = m.G24
	a5 = m.G23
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
	Q = m.G24
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		e = Q
		goto c
	}
	S = m.G24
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
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, O, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	z = Fn1720(m, y)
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
	aG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[22])))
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
	aC = Fn1806(m, l3, l1+l2<<2, b+56, b+52, l2, v, aB+55101)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 55101
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+102398, b+32)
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
	aU = m.G17
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, W, aV)
	a = m.M
	if aW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	X = Fn1720(m, B)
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
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ak, a2)
	a = m.M
	if a3 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	al = Fn1720(m, E)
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
func Fn1851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, al, b, am, x, y, C, an, ao, j, s, ap, aq, ar, t, D int32
	var e, E, as, at, g, au, av, d, n, F, G, H, aw, ax, u, ay int32
	var az, aA, I, J, o, p, K, L, z, A, N, O, v, h, k, w int32
	var aB, c, P, Q, R, S, aC, aD, aE, aF, T, U, l, V, aG, aH int32
	var W, aI, aJ, q, X, Y, Z, aa, ab, ac, ad, ae, af, f, ag, ah int32
	var i, ai, aj, ak, r int32
	var aK int64
	_, _ = ar, aA
	B = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	am = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == B {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 57954
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 102944
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+102398, b)
	a = m.M
b:
	ak = m.G1
	Fn1708(m, ak+57935, 457, ak+2326)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if e == 0 {
		r = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		r = i
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto d
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto a
l:
	af = m.G1
	Fn1708(m, af+57935, 464, af+2326)
	a = m.M
	goto k
u:
	ae = m.G1
	Fn1708(m, ae+57935, 462, ae+2326)
	a = m.M
	i = 0
	goto c
v:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ad = m.G1
	Fn1708(m, ad+57935, 464, ad+2326)
	a = m.M
	goto k
w:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aa = m.G1
	Fn1708(m, aa+57935, 462, aa+2326)
	a = m.M
	i = 0
	goto c
e:
	aB = m.G29
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn1714(m, k, v, w)
	a = m.M
	if h == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	aC = m.G23
	if c == aC {
		goto p
	}
	aD = m.G24
	if c == aD {
		goto p
	}
	aE = m.G5
	if c != aE {
		goto x
	}
p:
	aF = m.G23
	U = base.B2i32(c == aF)
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 0 {
		goto z
	}
	if 1073741823 < l {
		goto q
	}
	V = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[27])))
	W = m.Env.PyObject_HasAttrWithError(m, e, aH)
	a = m.M
	if W == -1 {
		goto l
	}
	aI = m.G24
	aJ = m.G23
	if W != 0 {
		goto A
	}
	q = aI
B:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	f = q
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
E:
	z = 3
	A = b + 64
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = A
	h = p
	k = o
	w = z
	goto e
F:
	if j == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	g = Fn1704(m, at, b+64, 1)
	a = m.M
	if g == 0 {
		goto u
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	d = Fn1705(m, g, av)
	a = m.M
	if d == 0 {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto r
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
G:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G28
	if aw == ax {
		goto C
	}
	v = b + 68
	h = 0
	k = d
	w = -2147483646
	goto e
i:
	if l2 != 1 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		e = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	e = t
	goto f
j:
	an = m.G1
	ao = Fn1806(m, l3, l1+l2<<2, b+64, b+60, l2, x, an+57954)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto F
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 57954
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 102944
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, s+102398, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
x:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto v
	}
	U = T
	goto y
z:
	if 1073741823 < l {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
A:
	q = aJ
	goto B
}
func Fn1852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, al, b, am, x, y, C, an, ao, j, s, ap, aq, ar, t, D int32
	var e, E, as, at, g, au, av, d, n, F, G, H, aw, ax, u, ay int32
	var az, aA, I, J, o, p, K, L, z, A, N, O, v, h, k, w int32
	var aB, c, P, Q, R, S, aC, aD, aE, aF, T, U, l, V, aG, aH int32
	var W, aI, aJ, q, X, Y, Z, aa, ab, ac, ad, ae, af, f, ag, ah int32
	var i, ai, aj, ak, r int32
	var aK int64
	_, _ = ar, aA
	B = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	am = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == B {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 9963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 102944
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+102398, b)
	a = m.M
b:
	ak = m.G1
	Fn1708(m, ak+9944, 467, ak+2326)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if e == 0 {
		r = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		r = i
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto d
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto a
l:
	af = m.G1
	Fn1708(m, af+9944, 474, af+2326)
	a = m.M
	goto k
u:
	ae = m.G1
	Fn1708(m, ae+9944, 472, ae+2326)
	a = m.M
	i = 0
	goto c
v:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ad = m.G1
	Fn1708(m, ad+9944, 474, ad+2326)
	a = m.M
	goto k
w:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aa = m.G1
	Fn1708(m, aa+9944, 472, aa+2326)
	a = m.M
	i = 0
	goto c
e:
	aB = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn1714(m, k, v, w)
	a = m.M
	if h == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	aC = m.G23
	if c == aC {
		goto p
	}
	aD = m.G24
	if c == aD {
		goto p
	}
	aE = m.G5
	if c != aE {
		goto x
	}
p:
	aF = m.G23
	U = base.B2i32(c == aF)
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 0 {
		goto z
	}
	if 1073741823 < l {
		goto q
	}
	V = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[28])))
	W = m.Env.PyObject_HasAttrWithError(m, e, aH)
	a = m.M
	if W == -1 {
		goto l
	}
	aI = m.G24
	aJ = m.G23
	if W != 0 {
		goto A
	}
	q = aI
B:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	f = q
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
E:
	z = 3
	A = b + 64
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = A
	h = p
	k = o
	w = z
	goto e
F:
	if j == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	g = Fn1704(m, at, b+64, 1)
	a = m.M
	if g == 0 {
		goto u
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[25])))
	d = Fn1705(m, g, av)
	a = m.M
	if d == 0 {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto r
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
G:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G28
	if aw == ax {
		goto C
	}
	v = b + 68
	h = 0
	k = d
	w = -2147483646
	goto e
i:
	if l2 != 1 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		e = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	e = t
	goto f
j:
	an = m.G1
	ao = Fn1806(m, l3, l1+l2<<2, b+64, b+60, l2, x, an+9963)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto F
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 102944
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, s+102398, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
x:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto v
	}
	U = T
	goto y
z:
	if 1073741823 < l {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
A:
	q = aJ
	goto B
}
func Fn2398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[30])))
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
	aG = Fn2300(m, l3, l1+l2<<2, b+64, b+80, K, v, aF+78734)
	a = m.M
	if aG < 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L != 0 {
		k = L
		goto x
	}
	aH = m.G24
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < N {
		goto y
	}
	aI = m.G24
	*(*int32)(unsafe.Add(a, uint32(aI))) = N + 1
y:
	O = m.G24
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, q+102398, b+32)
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
	Fn2173(m, aD+76301, 639, aD+1168)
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
	Fn2173(m, am+76301, D, am+1168)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, l+102398, b)
	a = m.M
	goto d
b:
	aQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[31])))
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
	aO = m.G24
	W = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < W {
		goto K
	}
	aP = m.G24
	*(*int32)(unsafe.Add(a, uint32(aP))) = W + 1
K:
	X = m.G24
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
	ad = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[32])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[33])))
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
func Fn2870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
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
	aD = Fn2834(m, l3, l1+l2<<2, b+48, l, b+32, l, u, aC+68242, l)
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
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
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
	aX = m.G28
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
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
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
	Fn2729(m, W+68216, 558, W+2572)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68242
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+102398, b)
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
	Fn2729(m, au+68216, 577, au+2572)
	a = m.M
	j = 0
	goto C
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aT = m.G17
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn2745(m, A)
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
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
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
	aD = Fn2834(m, l3, l1+l2<<2, b+48, l, b+32, l, u, aC+70929, l)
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
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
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
	aX = m.G28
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
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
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
	Fn2729(m, W+70903, 587, W+2572)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+102398, b)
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
	Fn2729(m, au+70903, 606, au+2572)
	a = m.M
	j = 0
	goto C
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aT = m.G17
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn2745(m, A)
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
func Fn2892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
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
	aD = Fn2834(m, l3, l1+l2<<2, b+48, l, b+32, l, u, aC+71173, l)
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
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	A = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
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
	aX = m.G28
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
	aY = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	f = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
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
	Fn2729(m, W+71147, 1649, W+2572)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71173
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+102398, b)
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
	Fn2729(m, au+71147, 1668, au+2572)
	a = m.M
	j = 0
	goto C
x:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto G
	}
	aT = m.G17
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	aa = Fn2745(m, A)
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
func Fn3157(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, e, n, o, p, f, q, r, s, d, g, t, u, h, c int32
	var v, i, w, x, j, k int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	l = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e {
		goto b
	}
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(n))) = e + 1
b:
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f {
		goto c
	}
	q = m.G24
	*(*int32)(unsafe.Add(a, uint32(q))) = f + 1
c:
	r = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(s)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h = u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	v = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i {
		goto e
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = i + 1
e:
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	return c
a:
	Fn3129(m, b)
	a = m.M
	j = 0
	Fn3129(m, j)
	a = m.M
	k = m.G1
	Fn3161(m, k+78993, 824, k+811)
	a = m.M
	return j
}
func Fn3416(m *base.Module, l0 int32, l1 int32) int32 {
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
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[42])))
	if as == 0 {
		goto e
	}
	if e != 0 {
		goto n
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v + 58998
	at = m.G18
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+55644, b+96)
	a = m.M
	c = 1900
a:
	ap = m.G1
	Fn3161(m, ap+64065, c, ap+811)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 58998
	az = m.G18
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, x+55644, b)
	a = m.M
	c = 1902
	goto a
n:
	aw = m.G5
	if e != aw {
		goto e
	}
	ax = m.G44
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	w = 0
	Fn3198(m, ay, w, w)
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
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[43])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 58604
		aE = m.G18
		aF = *(*int32)(unsafe.Add(a, uint32(aE)))
		aG = m.Env.PyErr_Format(m, aF, E+55644, b+16)
		a = m.M
		c = 1905
		goto a
	}
	aH = m.G23
	if h == aH {
		goto i
	}
	aI = m.G24
	if h == aI {
		goto i
	}
	aJ = m.G5
	if h != aJ {
		goto q
	}
i:
	aK = m.G23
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H + 58604
	aL = m.G18
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, H+55644, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am + 58998
	a6 = m.G18
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, am+55644, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 46674
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, X+55644, b+32)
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
	o = Fn3151(m, k, O, P, Q)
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
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 46674
	a1 = m.G18
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, ac+55644, b+48)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[44])))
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
func Fn3847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aZ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21592
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, r+102398, b)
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
	Fn3701(m, aw+61945, 347, aw+2189)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 61959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21592
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, u+102398, b+32)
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[47])))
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
	aF = Fn3786(m, l3, G, b+56, b+72, l2, q, aE+61959, N)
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
	aA = Fn3786(m, l3, G, b+56, b+72, l2, q, az+61959, J)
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
	Fn3701(m, W+61945, l, W+2189)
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	s = 353
	aO = m.G34
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = Fn3687(m, aP, b+60, -2147483647)
	a = m.M
	if k == T {
		l = s
		goto c
	}
	E = 0
	Fn3734(m, k, E, E, E)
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
	Fn3701(m, an+61945, 354, an+2189)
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
		aU = Fn3848(m, d, e)
		a = m.M
		j = aU
		goto q
	}
J:
	aV = Fn3849(m, d, e)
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
func Fn4035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ao, b, E, l, F, s, G, t, H, u, I, ap, aq, v, J int32
	var w, K, x, L, n, ar, as, at, au, av, N, O, y, z, aw, A int32
	var B, d, e, ax, ay, az, aA, P, c, Q, g, h, aB, R, aC, S int32
	var aD, aE, f, C, aF, aG, T, U, V, W, X, Y, Z, aa, i, ab int32
	var ac, ad, ae, af, ag, j, o, aH, aI, aJ, p, ah, ai, q, aj, ak int32
	var r, al, am, an, k int32
	var aK, aL, aM int64
	_, _ = at, aJ
	D = 0
	ao = m.G0
	b = ao - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	E = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aL
	if l3 == D {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57981
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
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
	an = m.G1
	Fn3936(m, an+57968, 128, an+2554)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 57981
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+102398, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + z
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
w:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[51])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if S == 0 {
		goto x
	}
	aD = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	f = aD
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	C = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aM
	aF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aG, b+80, int32(-2147483641), int32(0))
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
	if T == 0 {
		goto f
	}
	i = T
A:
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
	if h == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	N = 3
	O = l2 & N
	if O == N {
		B = l2
		goto B
	}
	y = b + 64 + l2<<2
	z = 0
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		goto v
	}
	A = z + 1
	if O^A != 3 {
		y = y + 4
		z = A
		goto C
	}
	B = l2 + A
B:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + B<<2
	e = B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == 0 {
		j = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto E
	}
	j = e + 1
	goto a
q:
	au = m.G1
	av = Fn3991(m, l3, F, b+80, b+64, l2, l, au+57981)
	a = m.M
	if av < 0 {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.G1
	aq = Fn3991(m, l3, F, b+80, b+64, l2, l, ap+57981)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
E:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aA == 0 {
		goto u
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto D
	}
	goto e
x:
	aE = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	f = aE
	goto y
f:
	aa = m.G1
	Fn3936(m, aa+57968, 129, aa+2554)
	a = m.M
	i = 0
	goto A
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn4040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ao, b, E, l, F, s, G, t, H, u, I, ap, aq, v, J int32
	var w, K, x, L, n, ar, as, at, au, av, N, O, y, z, aw, A int32
	var B, d, e, ax, ay, az, aA, P, c, Q, g, h, aB, R, aC, S int32
	var aD, aE, f, C, aF, aG, aH, T, U, V, W, X, Y, Z, aa, i int32
	var ab, ac, ad, ae, af, ag, j, o, aI, aJ, aK, p, ah, ai, q, aj int32
	var ak, r, al, am, an, k int32
	var aL, aM int64
	_, _ = at, aK
	D = 0
	ao = m.G0
	b = ao - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	E = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	if l3 == D {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+102398, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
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
	an = m.G1
	Fn3936(m, an+48188, 153, an+2554)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 48201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+102398, b+32)
	a = m.M
	goto b
t:
	j = e + 2
	goto a
u:
	j = e + 3
	goto a
v:
	j = l2 + z
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
w:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aB = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[55])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if S == 0 {
		goto x
	}
	aD = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	f = aD
y:
	if f == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	C = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	T = m.Env.PyObject_VectorcallMethod(m, aH, b+80, int32(-2147483642), int32(0))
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
	if T == 0 {
		goto f
	}
	i = T
A:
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
	if h == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		k = i
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
p:
	N = 3
	O = l2 & N
	if O == N {
		B = l2
		goto B
	}
	y = b + 64 + l2<<2
	z = 0
C:
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if aw == 0 {
		goto v
	}
	A = z + 1
	if O^A != 3 {
		y = y + 4
		z = A
		goto C
	}
	B = l2 + A
B:
	if uint32(l2) < 3 {
		goto e
	}
	d = b + 64 + B<<2
	e = B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax == 0 {
		j = e
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ay != 0 {
		goto E
	}
	j = e + 1
	goto a
q:
	au = m.G1
	av = Fn3991(m, l3, F, b+80, b+64, l2, l, au+48201)
	a = m.M
	if av < 0 {
		goto b
	}
	goto p
j:
	if l2 != 3 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	goto e
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	ap = m.G1
	aq = Fn3991(m, l3, F, b+80, b+64, l2, l, ap+48201)
	a = m.M
	if aq < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	goto k
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto l
E:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aA == 0 {
		goto u
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto D
	}
	goto e
x:
	aE = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	f = aE
	goto y
f:
	aa = m.G1
	Fn3936(m, aa+48188, 154, aa+2554)
	a = m.M
	i = 0
	goto A
z:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, as, b, at, v, w, E, au, F, av, i, n, aw, ax, ay, o int32
	var G, c, H, az, x, aA, j, I, p, aB, aC, aD, J, K, L, aE int32
	var aF, aG, N, f, aH, O, aI, P, aJ, aK, h, q, Q, R, r, S int32
	var T, U, aL, aM, V, W, X, Y, aN, y, aO, k, Z, aa, aP, aQ int32
	var aR, ab, g, aS, ac, aT, ad, aU, aV, e, s, ae, af, aW, aX, ag int32
	var ah, z, ai, aj, ak, al, am, an, A, aY, d, ao, B, C, t, u int32
	var ap, aq, ar, l int32
	var aZ int64
	_, _ = ay, aD
	D = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	at = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
	if l3 == D {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+102398, b)
	a = m.M
b:
	ar = m.G1
	Fn4423(m, ar+43645, 280, ar+2220)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		l = t
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	l = t
	goto c
k:
	if C == 0 {
		l = B
		goto c
	}
	t = B
	u = C
	goto j
a:
	ao = m.G1
	Fn4423(m, ao+43645, 281, ao+2220)
	a = m.M
	B = 0
	C = d
	goto k
d:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[61])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto s
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	h = aJ
t:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto u
	}
	if 1073741823 < q {
		goto l
	}
	Q = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	R = m.Env.PyObject_IsInstance(m, c, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if R == -1 {
		goto v
	}
	if 1073741823 < r {
		goto m
	}
	S = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if R == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
x:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), U)
	a = m.M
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
	if V == 0 {
		d = c
		goto a
	}
	t = V
	u = c
	goto j
y:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto z
	}
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, L, aF)
	a = m.M
	if aG == 0 {
		d = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	N = Fn4447(m, x)
	a = m.M
	if N == 0 {
		d = c
		goto a
	}
	f = N
	goto d
A:
	if i == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	x = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, az, x, aA)
	a = m.M
	if j == 0 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		f = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	f = j
	goto d
h:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto e
i:
	au = m.G1
	F = 0
	av = Fn4566(m, l3, l1+l2<<2, b+56, b+52, l2, v, au+43652, F)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < F {
		goto A
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b+32)
	a = m.M
	goto b
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
s:
	aK = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	h = aK
	goto t
f:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = aY
	goto a
D:
	if 1073741823 < s {
		d = c
		goto a
	}
	an = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		d = c
		goto a
	}
	A = g
	goto f
v:
	if 1073741823 < r {
		d = c
		goto a
	}
	am = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am == 0 {
		A = h
		goto f
	}
	d = c
	goto a
u:
	if 1073741823 < q {
		d = c
		goto a
	}
	al = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al == 0 {
		A = f
		goto f
	}
	d = c
	goto a
w:
	Y = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[59])))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[60])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if k == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		g = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	g = k
o:
	aS = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[63])))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ad == 0 {
		goto F
	}
	aU = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	e = aU
G:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto D
	}
	if 1073741823 < s {
		goto p
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ag = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto g
	}
	z = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		aj = z
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai
I:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if ag == 0 {
		d = c
		goto a
	}
	B = ag
	C = c
	goto k
E:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto J
	}
	aP = m.G17
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, aa, aQ)
	a = m.M
	if aR == 0 {
		d = c
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	ab = Fn4447(m, y)
	a = m.M
	if ab == 0 {
		d = c
		goto a
	}
	g = ab
	goto o
F:
	aV = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	e = aV
	goto G
}
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aR = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 71775
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 102944
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+102398, b)
	a = m.M
c:
	al = m.G1
	Fn4721(m, al+71768, 9, al+2237)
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
	ag = m.G23
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		h = ag
		goto a
	}
	ai = m.G23
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	h = ai
	goto a
b:
	af = m.G1
	Fn4721(m, af+71768, j, af+2237)
	a = m.M
	h = 0
	goto a
x:
	ay = m.G23
	if d == ay {
		goto i
	}
	az = m.G24
	if d == az {
		goto i
	}
	aA = m.G5
	if d != aA {
		goto y
	}
i:
	aB = m.G23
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
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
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
	aE = m.G23
	if e == aE {
		goto m
	}
	aF = m.G24
	if e == aF {
		goto m
	}
	aG = m.G5
	if e != aG {
		goto B
	}
m:
	aH = m.G23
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
	aI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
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
	aK = m.G23
	if f == aK {
		goto p
	}
	aL = m.G24
	if f == aL {
		goto p
	}
	aM = m.G5
	if f != aM {
		goto E
	}
p:
	aN = m.G23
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
	aP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[66])))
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
	ap = Fn4805(m, l3, l1+l2<<2, b+56, b+52, l2, t, ao+71775)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 71775
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, o+102398, b+32)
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
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 6313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+102398, b)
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
	Fn5690(m, at+6164, 72, at+1117)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 6313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+102398, b+32)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[73])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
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
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[75])))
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
	ae = Fn5683(m, i, ac, ad)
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
	aC = Fn5735(m, l3, G, b+56, b+72, l2, n, aB+6313)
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
	ax = Fn5735(m, l3, G, b+56, b+72, l2, n, aw+6313)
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
	Fn5690(m, ak+6164, 73, ak+1117)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, T, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn5692(m, C)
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
func Fn5959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, ar, b, as, y, z, J, A, at, au, g, o, av, aw, ax, p int32
	var K, i, L, ay, N, az, O, aA, q, aB, aC, aD, P, Q, aE, e int32
	var R, S, T, aF, U, aG, V, aH, aI, c, W, X, B, aJ, Y, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, j, d, aV, f, r, Z int32
	var s, aa, aW, aX, aY, aZ, a0, a1, a2, a3, C, a4, a5, ab, ac, ad int32
	var ae, a6, D, a7, a8, E, af, ag, a9, F, ah, G, k, ai, aj, H int32
	var ak, t, l, u, ba, al, v, w, am, an, h, x, ao, ap, aq, n int32
	var bb int64
	_, _ = ax, aD
	I = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	as = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == I {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 102944
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+102398, b)
	a = m.M
b:
	aq = m.G1
	Fn5790(m, aq+84512, 238, aq+1713)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
j:
	R = 239
	S = 0
	if e != 0 {
		goto t
	}
	T = 0
	t = T
	l = T
	u = R
d:
	Fn5765(m, t)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn5765(m, ba)
	a = m.M
	al = m.G1
	Fn5790(m, al+84512, u, al+1713)
	a = m.M
	if l == 0 {
		h = S
		goto e
	}
	v = l
	w = S
u:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		h = w
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		h = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = w
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		n = h
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		n = h
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = h
	goto c
v:
	aE = m.Env.PyObject_GetAttr(m, i, N)
	a = m.M
	e = aE
	goto j
w:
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
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	ay = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[77])))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if O == L {
		goto v
	}
	aA = m.T0[O].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	e = aA
	goto j
h:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto f
i:
	A = 0
	at = m.G1
	au = Fn5908(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, at+86199, A)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au < A {
		goto w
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+102398, b+32)
	a = m.M
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto i
t:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[78])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto z
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	c = aH
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	if c != 0 {
		goto B
	}
	t = e
	l = 0
	u = R
	goto d
z:
	aI = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	c = aI
	goto A
B:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G11
	if B != aJ {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = c
E:
	aV = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[80])))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r != 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
G:
	G = f
	k = d
l:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	H = G
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	v = c
	w = H
	goto u
o:
	t = 0
	l = c
	u = ak
	goto d
g:
	ak = 240
	goto o
C:
	aK = m.G25
	if B != aK {
		goto H
	}
	aL = m.G25
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = aN
p:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	if j == 0 {
		goto g
	}
	d = j
	goto E
H:
	aO = m.G22
	if B == aO {
		aP = m.G22
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		j = aR
		goto p
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[79])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	j = aU
	goto p
F:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s != 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa <= 1073741823 {
		goto J
	}
	H = d
	goto n
I:
	if r <= s^2147483647 {
		goto K
	}
	aX = m.G1
	aY = m.G32
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.Env.PyErr_SetString(m, aZ, aX+11322)
	a = m.M
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = d
	k = aW
	goto l
K:
	if d == f {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 != 1 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a1 != -1 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G11
	if a2 != a3 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C&3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a5 = m.G11
	if a4 != a5 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ac = 2
	ad = 7
	if uint32(int32(uint32(C)>>(uint(ac)%32))&ad) < uint32(int32(uint32(ab)>>(uint(ac)%32))&ad) {
		goto a
	}
	if C&64 == 0 {
		goto L
	}
	if ab&64 == 0 {
		goto a
	}
L:
	ae = 240
	a6 = m.Env.PyUnicode_Resize(m, b+64, s+r)
	a = m.M
	if a6 != 0 {
		ak = ae
		goto o
	}
	D = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a8 = m.Env.PyUnicode_CopyCharacters(m, a7, r, f, D, s)
	a = m.M
	if a8 < D {
		t = D
		l = c
		u = ae
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af <= 1073741823 {
		goto M
	}
	H = E
	goto n
q:
	if F == 0 {
		goto g
	}
	G = F
	k = ah
	goto l
a:
	a9 = m.Env.PyUnicode_Concat(m, d, f)
	a = m.M
	F = a9
	ah = d
	goto q
M:
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	F = ag
	ah = ag
	goto q
}
func Fn6039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 102944
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+102398, b+16)
	a = m.M
b:
	ay = m.G1
	Fn5790(m, ay+573, 565, ay+1713)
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
	Fn5790(m, av+573, 566, av+1713)
	a = m.M
	q = 0
	goto k
d:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[83])))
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
	aL = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, K, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	L = Fn5793(m, A)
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
	aG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[81])))
	A = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[82])))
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
	aC = Fn5908(m, l3, l1+l2<<2, b+72, z, b+68, l2, x, aB+606, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 606
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+102398, b+48)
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
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, aT+60018, b)
	a = m.M
	k = c
	i = d
	j = B
	goto e
E:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[84])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[85])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[85])))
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
func Fn6683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, az, b, g, aA, aB, A, aC, aD, aE, B, aF, s, aG, o, C int32
	var D, aH, aI, aJ, E, h, aK, F, aL, G, aM, aN, d, H, I, aO int32
	var J, t, aP, K, aQ, aR, e, aS, aT, u, v, L, N, O, P, i int32
	var f, Q, R, aU, aV, aW, j, S, T, U, V, W, X, Y, Z, aa int32
	var ab, w, ac, ad, l, ae, aX, aY, aZ, a0, a1, p, af, ag, ah, ai int32
	var aj, ak, x, al, am, an, ao, a2, q, ap, aq, ar, as, n, k, at int32
	var au, r, y, av, aw, c, a3, ax, a4, ay int32
	z = 0
	az = m.G0
	b = az - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aA {
	case 0:
		goto t
	case 1:
		goto u
	default:
		ay = z
	}
v:
	m.G0 = b + 32
	return ay
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = a4
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6573(m, l0)
	a = m.M
	goto h
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a3 == 0 {
		goto c
	}
	ax = m.G1
	Fn6676(m)
	a = m.M
	Fn6563(m, ax+53886, c, ax+1239)
	a = m.M
	goto c
i:
	y = 148
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		c = y
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		c = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = y
	goto a
b:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if n != 0 {
		r = n
		goto i
	}
	c = 148
	goto a
w:
	if f == 0 {
		n = i
		k = e
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		n = i
		k = e
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		n = i
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = i
	k = e
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
d:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		goto c
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = ao + 1
	goto c
f:
	aK = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[88])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if G == 0 {
		goto y
	}
	aM = m.T0[G].(func(*base.Module, int32, int32) int32)(m, h, F)
	a = m.M
	d = aM
z:
	if d != 0 {
		goto A
	}
	n = 0
	k = h
	goto b
u:
	if l2 != 0 {
		goto d
	}
	c = 149
	goto a
t:
	aB = m.G5
	if l2 == aB {
		goto B
	}
	A = 147
	if l2 == 0 {
		c = A
		goto a
	}
	aC = m.G1
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.Env.PyErr_SetString(m, aE, aC+56199)
	a = m.M
	c = A
	goto a
B:
	B = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[86])))
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	aG = *(*int32)(unsafe.Add(a, uint32(s)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aF, s, aG)
	a = m.M
	if o == 0 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		h = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
	h = o
	goto f
C:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto k
	}
	aH = m.G17
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, D, aI)
	a = m.M
	if aJ != 0 {
		goto D
	}
	c = 148
	goto a
k:
	E = Fn6604(m, s)
	a = m.M
	if E != 0 {
		h = E
		goto f
	}
	c = 148
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
y:
	aN = m.Env.PyObject_GetAttr(m, h, F)
	a = m.M
	d = aN
	goto z
A:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aO = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[89])))
	t = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if K == 0 {
		goto E
	}
	aQ = m.T0[K].(func(*base.Module, int32, int32) int32)(m, t, J)
	a = m.M
	e = aQ
F:
	if e == 0 {
		r = d
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G28
	if aS == aT {
		goto G
	}
	i = d
	f = 0
	Q = b | 4
	R = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	aW = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[90])))
	if j == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
I:
	T = m.Env.PyObject_Vectorcall(m, i, Q, R, j)
	a = m.M
	if f == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if T != 0 {
		goto J
	}
	c = 148
	goto a
E:
	aR = m.Env.PyObject_GetAttr(m, t, J)
	a = m.M
	e = aR
	goto F
G:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
K:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
L:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto p
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	i = u
	f = v
	Q = b
	R = 2
	goto H
J:
	w = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	l = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	p = m.Env.PyObject_VectorcallMethod(m, a1, b, int32(-2147483644), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ah = 149
	if p == 0 {
		c = ah
		goto a
	}
	ai = Fn6674(m, l0, p, b+28)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if ai == 1 {
		goto x
	}
	if ai != 0 {
		c = ah
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
}
func Fn7975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aZ = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 63190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21592
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, t+102398, b)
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
	Fn7741(m, au+63161, 159, au+1683)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 63190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21592
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, y+102398, b+32)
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
	u = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[94])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[95])))
	if W < 1 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aJ != 12 {
		goto n
	}
	X = m.G1
	Y = W + -1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95]))) = Y
	l = *(*int32)(unsafe.Add(a, uint32(X+927092+Y<<2)+2296))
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
	aM = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[96])))
	aN = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[97])))
	aO = m.Env.PyDict_SetItem(m, d, aM, aN)
	a = m.M
	if aO < 0 {
		goto i
	}
	ag = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[98])))
	aQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
	aR = m.Env.PyDict_SetItem(m, d, aP, aQ)
	a = m.M
	if aR < 0 {
		goto i
	}
	n = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	e = Fn7731(m, n+794420, 8, aS, c, aT, aU, aV)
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
	aD = Fn7951(m, l3, K, b+56, b+72, l2, s, aC+63190)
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
	ay = Fn7951(m, l3, K, b+56, b+72, l2, s, ax+63190)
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
	Fn7741(m, aj+63161, j, aj+1683)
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
func Fn8447(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, g, I, J, K, L, N, O, P, Q, R, S, T int32
	var s, d, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, t, n int32
	var ag, ah, ai, aj, ak, al, u, k, am, an, ao, ap, aq, ar, as, at int32
	var v, h, au, av, aw, ax, ay, az, aA, aB, aC, aD, w, e, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, x, l, aQ, aR, aS, aT int32
	var aU, aV, aW, y, j, aX, aY, aZ, a0, a1, a2, a3, a4, a5, z, i int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, A, f, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, B, C, D, p, E, q, F, G, o int32
	var br int64
	H = m.G0
	b = H - 80
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	g = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	s = Fn8463(m, b+44, b+48, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = af
	t = Fn8463(m, b+40, b+48, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124]))) = t
	if t == 0 {
		goto a
	}
	n = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127])))
	u = Fn8463(m, b+36, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	v = Fn8463(m, b+32, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	w = Fn8463(m, b+28, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	x = Fn8463(m, b+24, b+48, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	y = Fn8463(m, b+20, b+48, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157]))) = y
	if y == 0 {
		goto a
	}
	j = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	z = Fn8463(m, b+16, b+48, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	br = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = br
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	A = Fn8463(m, b+12, b+48, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	B = Fn8463(m, b+8, b+48, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))) = B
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
	m.G0 = b + 80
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
func Fn9101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	aZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[180])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 51939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21592
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+102398, b)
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
	Fn8996(m, av+51798, 296, av+2734)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 51939
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, s+102398, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[181])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[182])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[183])))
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
	ag = Fn8991(m, i, ae, af)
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
	aE = Fn9058(m, l3, I, b+56, A, b+72, l2, n, aD+51939, A)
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
	az = Fn9058(m, l3, I, b+56, x, b+72, l2, n, ay+51939, x)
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
	Fn8996(m, am+51798, 305, am+2734)
	a = m.M
	j = 0
	goto B
v:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	aN = m.G17
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn8999(m, E)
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
func Fn9841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, j+102398, b)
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
	Fn9710(m, az+73037, 236, az+2355)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+102398, b+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[187])))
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
	aJ = Fn9802(m, l3, I, b+64, E, b+96, l2, i, aI+73147, E)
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
	aE = Fn9802(m, l3, I, b+64, z, b+96, l2, i, aD+73147, z)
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
	Fn9710(m, ai+73037, 237, ai+2355)
	a = m.M
	f = 0
	goto q
}
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aU = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[186])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, j+102398, b)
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
	Fn9710(m, az+73063, 537, az+2355)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, p+102398, b+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[187])))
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
	aJ = Fn9802(m, l3, I, b+64, E, b+96, l2, i, aI+73147, E)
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
	aE = Fn9802(m, l3, I, b+64, z, b+96, l2, i, aD+73147, z)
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
	Fn9710(m, ai+73063, 538, ai+2355)
	a = m.M
	f = 0
	goto q
}
func Fn9880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[189])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 78734
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto s
	}
	P = f + 4913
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
	R = f + 21592
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, f+102398, b)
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
	Fn9710(m, U+77020, 558, U+2355)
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
	Fn9710(m, aq+77020, s, aq+2355)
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
	q = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[191])))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[192])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[193])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[194])))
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
	m.Env.PyErr_SetString(m, aH, aF+42410)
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
	ay = Fn9802(m, l3, l1+l2<<2, b+64, y, b+56, l2, v, ax+78734, y)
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
	i = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[190])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 102944
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, j+102398, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[190])))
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
	P = f + 5666
	goto t
u:
	Q = 1
	goto v
w:
	R = f + 102944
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
func Fn9953(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[195])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[196])))
	if U < 1 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aK != 28 {
		goto e
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[196]))) = W
	j = *(*int32)(unsafe.Add(a, uint32(V+945556+W<<2)+3224))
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
	aN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[197])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[198])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[197])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[199])))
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
	ak = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[198])))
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
	Fn9694(m, o)
	a = m.M
	Fn9694(m, n)
	a = m.M
	aG = m.G1
	Fn9710(m, aG+43478, p, aG+2355)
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
	aP = m.G17
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, ae, aQ)
	a = m.M
	if aR == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	af = Fn9729(m, H)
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
	aU = m.G17
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	aj = Fn9729(m, J)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4
	C = 1453
	a5 = m.G6
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	s = Fn9722(m, a6, f+12, -2147483647)
	a = m.M
	if s == K {
		g = b
		h = K
		i = C
		goto a
	}
	D = 0
	Fn9836(m, s, D)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a9
	E = 1455
	ba = m.G6
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	t = Fn9722(m, bb, f+12, -2147483647)
	a = m.M
	if t == L {
		g = b
		h = L
		i = E
		goto a
	}
	F = 0
	Fn9836(m, t, F)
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
	bc = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[197])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[199])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[202])))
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
	be = m.G17
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, au, bf)
	a = m.M
	if bg == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	av = Fn9729(m, N)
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
	P = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[203])))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	aB = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[197])))
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[199])))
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
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[205])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[197])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[206])))
	e = Fn9716(m, w+825672, br, b, bs, bt, bu)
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
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aD, bp)
	a = m.M
	if bq == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	aE = Fn9729(m, Q)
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
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aw, b, ax, t, u, A, v, ay, az, i, p, aA, aB, aC, q int32
	var B, c, aD, C, aE, D, aF, r, aG, aH, aI, E, F, aJ, d, l int32
	var G, H, aK, aL, f, I, w, J, K, L, aM, aN, aO, aP, N, O int32
	var P, Q, aQ, R, aR, S, aS, aT, e, T, U, aU, aV, g, V, x int32
	var W, X, Y, aW, aX, aY, aZ, Z, aa, ab, ac, ad, ae, af, ag, a0 int32
	var a1, ah, a2, a3, n, ai, aj, ak, s, al, am, an, h, ao, ap, aq int32
	var ar, as, y, j, k, at, au, av, o int32
	var a4 int64
	_, _ = aC, aI
	z = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ax = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == z {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 47708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+102398, b)
	a = m.M
b:
	av = m.G1
	Fn9710(m, av+47659, 1589, av+2355)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
j:
	l = 1590
	if d == 0 {
		h = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
t:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aL, b+56, int32(-2147483647), H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	w = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		K = w
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto d
	}
	K = J
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if f == 0 {
		h = l
		goto a
	}
	aM = m.G23
	if f == aM {
		goto k
	}
	aN = m.G24
	if f == aN {
		goto k
	}
	aO = m.G5
	if f != aO {
		goto v
	}
k:
	aP = m.G23
	O = base.B2i32(f == aP)
w:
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
	if O != 0 {
		goto m
	}
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[210])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto x
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aS
y:
	if e == 0 {
		h = l
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
z:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto e
	}
	x = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		X = x
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto e
	}
	X = W
A:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if g == 0 {
		h = l
		goto a
	}
	aW = m.G23
	if g == aW {
		goto n
	}
	aX = m.G24
	if g == aX {
		goto n
	}
	aY = m.G5
	if g != aY {
		goto B
	}
n:
	aZ = m.G23
	aa = base.B2i32(g == aZ)
C:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if aa == 0 {
		goto m
	}
	ad = m.G23
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = c
		k = ad
		goto f
	}
	af = m.G23
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = c
	k = af
f:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		o = k
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		o = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = k
	goto c
D:
	aJ = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = aJ
	goto j
E:
	if i == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	aD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[208])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if D == 0 {
		goto D
	}
	aF = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = aF
	goto j
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto g
i:
	v = 0
	ay = m.G1
	az = Fn9802(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ay+47708, v)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < v {
		goto E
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 47708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 102944
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, p+102398, b+32)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9710(m, ar+47659, aq, ar+2355)
	a = m.M
	y = 0
	if as == y {
		o = y
		goto c
	}
	j = as
	k = y
	goto f
a:
	ao = m.G1
	Fn9710(m, ao+47659, h, ao+2355)
	a = m.M
	j = c
	k = 0
	goto f
q:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		h = l
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	an = 1590
	if am == 0 {
		ap = s
		aq = an
		goto p
	}
	h = an
	goto a
v:
	N = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if N < 0 {
		s = f
		goto q
	}
	O = N
	goto w
m:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ah = 1592
	a2 = m.G6
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	n = Fn9722(m, a3, b+60, -2147483647)
	a = m.M
	if n == ag {
		h = ah
		goto a
	}
	Fn9836(m, n, 0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		h = ah
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	ak = 1592
	if aj != 0 {
		h = ak
		goto a
	}
	ap = n
	aq = ak
	goto p
x:
	aT = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aT
	goto y
B:
	Z = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if Z < 0 {
		s = g
		goto q
	}
	aa = Z
	goto C
}
func Fn10200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10091(m, l0)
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
	Fn10196(m)
	a = m.M
	Fn10078(m, aU+26275, 227, aU+1982)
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
	a7 = m.G29
	if T == a7 {
		goto A
	}
	a8 = m.G12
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
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.Env.PyErr_SetString(m, a0, aY+26685)
	a = m.M
	goto a
F:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = P + 95682
		a1 = m.G43
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		a3 = m.Env.PyErr_Format(m, a2, P+7274, c)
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
	bl = Fn10202(m)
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
	aI = 21592
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aH + aI
	bm = m.G35
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, aH+44210, c+48)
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
	bb = m.G35
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, ba+102482, c+16)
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
	ab = 21592
N:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aa + ab
	be = m.G35
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, aa+44210, c+32)
	a = m.M
	h = b
	i = H
	goto b
M:
	ab = 102944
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
	bj = Fn10201(m, bi)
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
	aI = 102944
	goto H
}
func Fn10821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[213])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 60193
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 102944
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+102398, b+16)
	a = m.M
a:
	az = m.G1
	Fn10645(m, az+60183, 339, az+2510)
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
	y = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[215])))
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
	Fn10620(m, E)
	a = m.M
	Fn10620(m, F)
	a = m.M
	Fn10620(m, G)
	a = m.M
	au = m.G1
	Fn10645(m, au+60183, H, au+2510)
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
	L = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[214])))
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
	aD = Fn10745(m, l3, l1+l2<<2, b+80, b+92, l2, w, aC+60193)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p + 60193
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p + 102944
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+102398, b+48)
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
	Fn10645(m, at+60183, 341, at+2510)
	a = m.M
	j = 0
	goto d
i:
	if R == 0 {
		goto F
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aQ != 0 {
		aR = Fn10750(m, c, y)
		a = m.M
		d = aR
		goto j
	}
F:
	aS = Fn10751(m, c, y)
	a = m.M
	d = aS
	goto j
z:
	aT = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[216])))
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
	i = Fn10752(m, d, e)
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
	A = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[217])))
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
		aW = Fn10750(m, c, z)
		a = m.M
		e = aW
		goto n
	}
H:
	aX = Fn10751(m, c, z)
	a = m.M
	e = aX
	goto n
q:
	if ad == 0 {
		goto I
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if a0 != 0 {
		a1 = Fn10750(m, c, A)
		a = m.M
		f = a1
		goto r
	}
I:
	a2 = Fn10751(m, c, A)
	a = m.M
	f = a2
	goto r
G:
	g = Fn10752(m, i, f)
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
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, a4+60018, b)
	a = m.M
	s = g
	t = 343
	goto c
K:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[218])))
	l = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	if l == 0 {
		s = g
		t = 343
		goto c
	}
	ao = Fn10752(m, g, l)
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
func Fn10849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aI, c, aJ, x, C, aK, aL, j, aM, d, D, E, F, k, y, g int32
	var e, G, H, aN, aO, I, aP, aQ, aR, aS, J, K, L, aT, z, aU int32
	var n, N, O, aV, aW, aX, P, f, Q, R, o, aY, aZ, a0, a1, p int32
	var a2, a3, A, B, S, T, U, V, q, l, W, X, a4, a5, b, Y int32
	var Z, aa, ab, ac, ad, ae, af, a6, a7, a8, a9, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, t, as, at, h, u, v, w, i, au int32
	var av, aw, ax, ay, az, aA, aB, r, s, aC, aD, aE, aF, aG, aH int32
	_ = aS
	aI = m.G0
	c = aI - 48
	m.G0 = c
	aJ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[219])))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		j = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[219])))
	j = aL
w:
	aM = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[220])))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
x:
	E = 16
	F = 0
	k = F
	y = E
	g = F
y:
	e = *(*int32)(unsafe.Add(a, uint32(d+y)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = m.G11
	if H == aN {
		goto k
	}
	aO = m.G5
	if e == aO {
		goto k
	}
	I = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 21735
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, I+21363, c)
	a = m.M
	h = 0
	u = k
	v = g
	w = 579
	i = e
b:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if i == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	if h == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	aA = m.G1
	Fn10645(m, aA+61262, w, aA+2510)
	a = m.M
	aB = 0
	r = u
	s = v
A:
	if j == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	if r == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if s == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	m.G0 = c + 48
	return aB
m:
	at = 0
	h = at
	u = e
	v = g
	w = as
	i = at
	goto b
n:
	as = 580
	goto m
a:
	aB = t
	r = e
	s = b
	goto A
o:
	t = b
	goto a
B:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		t = ap
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	t = ar
	goto a
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = b
	goto a
k:
	if k == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	L = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[221])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[222])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aT, z, aU)
	a = m.M
	if n == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		f = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = N + 1
	f = n
r:
	Q = 580
	R = 0
	o = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[223])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	p = Fn10639(m, o+838096, R, aY, aZ, a0, a1)
	a = m.M
	if p != 0 {
		goto E
	}
	h = f
	u = e
	v = g
	w = Q
	i = R
	goto b
D:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, O, aW)
	a = m.M
	if aX == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn10651(m, z)
	a = m.M
	if P == 0 {
		goto n
	}
	f = P
	goto r
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = m.G28
	if a2 == a3 {
		goto G
	}
	q = f
	l = 0
	W = -2147483644
	X = c + E | 4
H:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a5
	b = Fn10635(m, q, X, W)
	a = m.M
	if l == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if b == 0 {
		as = Q
		goto m
	}
	if g == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	a6 = m.G23
	if b == a6 {
		goto u
	}
	a7 = m.G24
	if b == a7 {
		goto u
	}
	a8 = m.G5
	if b != a8 {
		goto I
	}
u:
	a9 = m.G23
	ai = base.B2i32(b == a9)
J:
	if ai != 0 {
		goto q
	}
	aj = y + 4
	if aj == 28 {
		goto B
	}
	k = e
	y = aj
	g = b
	goto y
G:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
K:
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
L:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto v
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	q = A
	l = B
	W = 5
	X = c + 16
	goto H
I:
	ag = 0
	ah = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if ag <= ah {
		ai = ah
		goto J
	}
	h = ag
	u = e
	v = b
	w = 581
	i = 0
	goto b
	goto q
}
func Fn11200(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11002(m, l0)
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
	Fn11167(m)
	a = m.M
	Fn10991(m, aR+11753, j, aR+2375)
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
	bb = m.G12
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
	w = Fn10989(m, r, aE, aD, N)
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
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+26685)
	a = m.M
	j = Q
	goto a
E:
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[227])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[228])))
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
	a4 = m.G12
	if aa == a4 {
		goto J
	}
	a5 = m.G29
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
	bd = m.G30
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn11014(m, ap, be)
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
func Fn11404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[230])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 72361
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21592
	aE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto v
	}
	R = f + 4913
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto x
	}
	S = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, f+102398, b)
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
	Fn11252(m, au+72346, 202, au+2891)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 72361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+102398, b+32)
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
	m.Env.PyErr_SetString(m, aL, aJ+42410)
	a = m.M
p:
	ag = m.G1
	Fn11252(m, ag+72346, 203, ag+2891)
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
	ax = Fn11405(m, l3, l1+l2<<2, b+64, b+80, l2, v, aw+72361)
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
	R = f + 5666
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
	n = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[231])))
	C = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[232])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[233])))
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
func Fn11579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[236])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21592
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+102398, b)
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
	Fn11252(m, ax+73131, 1547, ax+2891)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 73147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+102398, b+32)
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[237])))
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
	aH = Fn11405(m, l3, G, b+64, b+96, l2, i, aG+73147)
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
	aC = Fn11405(m, l3, G, b+64, b+96, l2, i, aB+73147)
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
	Fn11252(m, ag+73131, 1548, ag+2891)
	a = m.M
	f = 0
	goto q
}
func Fn11760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, u, v, C, w, aq, ar, f, n, as, at, au, o int32
	var D, e, g, av, aw, ax, p, ay, az, aA, E, F, G, H, I, q int32
	var x, aB, aC, aD, J, K, aE, aF, d, L, N, O, P, aG, aH, j int32
	var Q, y, R, S, T, U, aI, aJ, c, V, W, aK, aL, aM, X, Y int32
	var Z, z, aa, A, ab, h, r, s, ac, ad, ae, af, ag, ah, k, ai int32
	var aj, ak, al, i, t, am, an, l int32
	var aN int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == B {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 5550
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 102944
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+102398, b)
	a = m.M
a:
	ak = m.G1
	Fn11657(m, ak+5464, 118, ak+2701)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		l = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		l = i
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = i
	goto c
e:
	al = m.G1
	Fn11657(m, al+5464, 119, al+2701)
	a = m.M
	i = 0
	goto d
t:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	H = b + 68
	I = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[239])))
	x = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[240])))
	if x != aB {
		goto v
	}
	J = 24
w:
	K = *(*int32)(unsafe.Add(a, uint32(q+J)))
	if K == 0 {
		goto k
	}
	aE = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, H, -2147483646, 0)
	a = m.M
	d = aE
x:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if d == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
y:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+64, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	y = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		S = y
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto f
	}
	S = R
z:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if c == 0 {
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G12
	if aK != aL {
		goto n
	}
	aM = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, c)
	a = m.M
	if aM == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		h = c
		goto C
	}
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aa = c
	A = Y
D:
	if 1073741823 < A {
		goto o
	}
	ab = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	h = aa
C:
	r = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto E
	}
	if 1073741823 < s {
		k = r
		goto g
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		k = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = r
g:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		i = k
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		i = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = k
	goto d
F:
	if f == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto t
	}
	av = m.G1
	aw = m.G6
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+42410)
	a = m.M
	goto e
i:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	e = o
	goto h
j:
	w = 0
	aq = m.G1
	ar = Fn11740(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, aq+5550, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < w {
		goto F
	}
	if l2 != 0 {
		e = f
		goto h
	}
	if f != 0 {
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 5550
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, n+102398, b+32)
	a = m.M
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
k:
	aF = m.Env.PyObject_VectorcallDict(m, q, H, int32(-2147483646), int32(0))
	a = m.M
	d = aF
	goto x
v:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aC&8 == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)+28))
	J = aD
	goto w
p:
	k = 0
	goto g
B:
	ah = m.G1
	Fn11657(m, ah+5464, 120, ah+2701)
	a = m.M
	goto p
b:
	ag = m.G1
	Fn11657(m, ag+5464, 120, ag+2701)
	a = m.M
	goto p
q:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto b
E:
	if 1073741823 < s {
		goto b
	}
	ae = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto b
	}
	af = h
	goto q
I:
	if 1073741823 < z {
		goto b
	}
	ad = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		af = c
		goto q
	}
	goto b
n:
	Z = m.Env.PySequence_List(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z == 0 {
		goto I
	}
	aa = Z
	A = z
	goto D
}
func Fn11779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a4 = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[238])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 54241
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 102944
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+102398, b)
	a = m.M
b:
	au = m.G1
	Fn11657(m, au+54222, 357, au+2701)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
j:
	if c == 0 {
		goto a
	}
	aJ = m.G23
	if c == aJ {
		goto k
	}
	aK = m.G24
	if c == aK {
		goto k
	}
	aL = m.G5
	if c != aL {
		goto t
	}
k:
	aM = m.G23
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
	aN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[245])))
	w = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[246])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[247])))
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
	T = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[243])))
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
	ab = Fn11651(m, l, Z, aa)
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
	D = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[243])))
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
	ay = Fn11740(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, ax+54241, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 54241
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+102398, b+32)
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
	Fn11657(m, ar+54222, 358, ar+2701)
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
	ai = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[244])))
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
	aP = m.G17
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_GivenExceptionMatches(m, O, aQ)
	a = m.M
	if aR == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	P = Fn11664(m, w)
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
func Fn11974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[249])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 78734
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	P = f + 4913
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
	R = f + 21592
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, f+102398, b)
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
	Fn11890(m, U+74226, 22, U+2525)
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
	Fn11890(m, as+74226, e, as+2525)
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
	ag = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[251])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[253])))
	g = Fn11885(m, aQ)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[250])))
	if aG == 0 {
		goto o
	}
	aH = m.G23
	if c == aH {
		goto r
	}
	aI = m.G24
	if c == aI {
		goto r
	}
	aJ = m.G5
	if c != aJ {
		goto I
	}
r:
	aK = m.G23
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
	aA = Fn11975(m, l3, l1+l2<<2, b+56, b+72, l2, w, az+78734)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 102944
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+102398, b+32)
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
	P = f + 5666
	goto z
A:
	Q = 1
	goto B
C:
	R = f + 102944
	goto D
q:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[252])))
	aU = m.G44
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	Fn11924(m, aV, aT, 0)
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
	ab = Fn11976(m, aR)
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
func Fn11981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, A, am, o, B, t, C, u, D, an, ao, v, E, w, F int32
	var p, ap, aq, ar, as, at, G, x, y, H, au, I, J, z, d, e int32
	var av, aw, ax, ay, K, g, c, f, az, aA, h, L, N, aB, aC, i int32
	var O, P, Q, R, j, S, T, U, V, aD, aE, W, X, Y, Z, aa int32
	var ab, k, ac, ad, ae, af, l, q, aF, aG, aH, r, ag, ah, s, ai int32
	var aj, ak, n int32
	var aI int64
	_, _ = ar, aH
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aI = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto i
	}
	B = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 50360
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+102398, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	Fn11890(m, ak+50330, 26, ak+2525)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 50360
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+102398, b+32)
	a = m.M
	goto c
v:
	l = d + 2
	goto a
w:
	l = d + 3
	goto a
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 2
	if 1073741821 < f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 3
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if h == 0 {
		j = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i != 0 {
		goto y
	}
	j = 0
x:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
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
b:
	ab = m.G1
	Fn11890(m, ab+50330, 30, ab+2525)
	a = m.M
	k = 0
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if g == 0 {
		n = k
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		n = k
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = k
	goto e
p:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto A
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
B:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		l = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto B
	}
	z = I
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = z
	e = b + 72 + z<<2
C:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av == 0 {
		l = d
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aw != 0 {
		goto D
	}
	l = d + 1
	goto a
s:
	as = m.G1
	at = Fn11975(m, l3, B, b+56, b+72, l2, o, as+50360)
	a = m.M
	if at < 0 {
		goto c
	}
	goto p
i:
	if l2 != 2 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	an = m.G1
	ao = Fn11975(m, l3, B, b+56, b+72, l2, o, an+50360)
	a = m.M
	if ao < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
D:
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ax == 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ay == 0 {
		goto w
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto C
	}
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if W != 0 {
		k = W
		goto z
	}
	goto b
	goto b
}
