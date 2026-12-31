//go:build !arm64 && !amd64

package p136

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p135"
	"unsafe"
)

func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, af, b, ag, u, v, C, ah, ai, e, o, aj, ak, al, p, D int32
	var d, E, q, F, am, G, H, j, an, r, ao, ap, aq, I, J, ar int32
	var K, L, N, O, P, f, Q, as, k, at, au, av, aw, ax, c, R int32
	var S, ay, az, w, aA, aB, aC, l, T, x, U, V, aD, aE, aF, g int32
	var W, X, aG, aH, s, Y, Z, t, y, z, aa, A, ab, h, i, ac int32
	var ad, n int32
	var aI, ae int64
	_, _, _, _ = al, an, aq, aE
	B = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ag = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == B {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 45170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+107279, b)
	a = m.M
a:
	P = m.G1
	Fn619(m, P+45149, 89, P+2155)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		n = i
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn598(m, y)
	a = m.M
	Fn598(m, z)
	a = m.M
	aa = m.G1
	Fn619(m, aa+45149, 90, aa+2155)
	a = m.M
	A = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == A {
		n = A
		goto b
	}
	h = ab
	i = A
	goto c
d:
	y = 0
	z = t
	goto e
p:
	aD = m.G5
	aE = Fn636(m, c, aD, b+64)
	a = m.M
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aF)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	y = c
	z = 0
	goto e
f:
	T = m.G1
	Fn619(m, T+35503, 90, T+2155)
	a = m.M
	x = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		t = x
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		t = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = x
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
r:
	as = m.G2
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	c = Fn721(m, at, as+217, au, f, av, aw, ax)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(az)
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	if ay == w {
		goto p
	}
	aA = m.G1
	aB = m.G34
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+58699)
	a = m.M
	y = c
	z = w
	goto e
l:
	ar = *(*int32)(unsafe.Add(a, uint32(q)+152))
	K = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if K != 0 {
		f = K
		goto j
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		l = L
		goto f
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	l = O
	goto f
s:
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	E = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[2])))
	if F < 1 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if am != 16 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[2]))) = H
	j = *(*int32)(unsafe.Add(a, uint32(G+916052+H<<2)+736))
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	an = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	ah = m.G1
	ai = Fn705(m, l3, l1+l2<<2, b+64, b+76, l2, u, ah+45170)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 45170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+107279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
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
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[8])))
	s = m.Env.PyUnicode_Join(m, aH, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		h = d
		i = s
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == C {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+107279, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+89633, 142, Q+2244)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn746(m, z)
	a = m.M
	Fn746(m, A)
	a = m.M
	ab = m.G1
	Fn780(m, ab+89633, 143, ab+2244)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn796(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn780(m, U+37050, 143, U+2244)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	c = Fn939(m, au, at+311, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+58699)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+916916+I<<2)+uint32(_consts[18])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+90445, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 90445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+107279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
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
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == C {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 62099
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+107279, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+61606, 149, Q+2244)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn746(m, z)
	a = m.M
	Fn746(m, A)
	a = m.M
	ab = m.G1
	Fn780(m, ab+61606, 151, ab+2244)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn796(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn780(m, U+36014, 151, U+2244)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	c = Fn939(m, au, at+312, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+58699)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[20])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+916916+I<<2)+uint32(_consts[23])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+62099, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 62099
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+107279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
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
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == C {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 62099
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+107279, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+61919, 280, Q+2244)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn746(m, z)
	a = m.M
	Fn746(m, A)
	a = m.M
	ab = m.G1
	Fn780(m, ab+61919, 282, ab+2244)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn796(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn780(m, U+36065, 282, U+2244)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	c = Fn939(m, au, at+316, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+58699)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[25]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+916916+I<<2)+uint32(_consts[28])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+62099, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 62099
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+107279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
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
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ag, b, ah, u, v, D, w, ai, aj, e, o, ak, al, am, p int32
	var E, d, F, q, G, an, H, I, j, ao, r, ap, aq, ar, J, K int32
	var as, L, N, O, P, Q, f, R, at, k, au, av, aw, ax, ay, c int32
	var S, T, az, aA, x, aB, aC, aD, l, U, y, V, W, aE, aF, aG int32
	var g, X, Y, aH, aI, s, Z, aa, t, z, A, ab, B, ac, h, i int32
	var ad, ae, n int32
	var aJ, af int64
	_, _, _, _ = am, ao, ar, aF
	C = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	ah = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == C {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 10435
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+107279, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+10352, 303, Q+2244)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		n = i
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
e:
	Fn746(m, z)
	a = m.M
	Fn746(m, A)
	a = m.M
	ab = m.G1
	Fn780(m, ab+10352, 305, ab+2244)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == B {
		n = B
		goto b
	}
	h = ac
	i = B
	goto c
d:
	z = 0
	A = t
	goto e
p:
	aE = m.G5
	aF = Fn796(m, c, aE, b+64)
	a = m.M
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto q
	}
	z = c
	A = 0
	goto e
f:
	U = m.G1
	Fn780(m, U+34081, 305, U+2244)
	a = m.M
	y = 0
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		t = y
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		t = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	t = y
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
r:
	at = m.G2
	k = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	c = Fn939(m, au, at+317, av, f, aw, ax, ay)
	a = m.M
	if c == 0 {
		l = f
		goto f
	}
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aA)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	if az == x {
		goto p
	}
	aB = m.G1
	aC = m.G34
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+58699)
	a = m.M
	z = c
	A = x
	goto e
l:
	as = *(*int32)(unsafe.Add(a, uint32(q)+152))
	L = m.T0[as].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if L != 0 {
		f = L
		goto j
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		l = N
		goto f
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	l = P
	goto f
s:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[29])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[30]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+916916+I<<2)+uint32(_consts[33])))
	af = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(j))) = af
	ao = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	f = j
	goto j
h:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	d = p
	goto g
i:
	w = 0
	ai = m.G1
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+10435, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < w {
		goto s
	}
	if l2 != 0 {
		d = e
		goto g
	}
	if e != 0 {
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 10435
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+107279, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto i
q:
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
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	s = m.Env.PyUnicode_Join(m, aI, g)
	a = m.M
	if s == 0 {
		t = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		h = d
		i = s
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		h = d
		i = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = d
	i = s
	goto c
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, ae, w, x, E, y, af, ag, j, s, ah, ai, aj, t int32
	var F, e, z, u, f, v, ak, al, am, G, H, an, I, ao, J, ap int32
	var aq, c, K, L, ar, o, as, at, A, au, av, aw, d, ax, ay, az int32
	var aA, aB, B, N, O, P, aC, p, Q, R, S, T, C, U, g, aD int32
	var V, aE, W, aF, aG, q, X, Y, k, l, n, Z, aH, h, i, aa int32
	var ab, ac, r int32
	var aI int64
	_, _ = aj, am
	D = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ae = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107899
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+107279, b)
	a = m.M
b:
	ac = m.G1
	Fn780(m, ac+24017, 390, ac+2244)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if h == 0 {
		r = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		r = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = i
	goto d
a:
	Fn746(m, l)
	a = m.M
	Fn746(m, k)
	a = m.M
	Z = m.G1
	Fn780(m, Z+24017, n, Z+2244)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aH
	i = 0
	goto c
p:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[34])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if J == 0 {
		goto q
	}
	ap = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	c = ap
r:
	if c != 0 {
		goto s
	}
	k = 0
	l = f
	n = u
	goto a
t:
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	z = 0
	u = 392
	f = Fn948(m, e, 2, z)
	a = m.M
	if f != 0 {
		goto p
	}
	k = 0
	l = z
	n = u
	goto a
h:
	if l2 != 1 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	e = t
	goto g
i:
	y = 0
	af = m.G1
	ag = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, af+24050, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < y {
		goto t
	}
	if l2 != 0 {
		e = j
		goto g
	}
	if j != 0 {
		e = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 24050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107899
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, s+107279, b+32)
	a = m.M
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
q:
	aq = m.Env.PyObject_GetAttr(m, f, I)
	a = m.M
	c = aq
	goto r
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ar = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[35])))
	as = m.G5
	if o != as {
		goto w
	}
	at = m.G5
	if c != at {
		goto e
	}
	p = 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	S = 0
	T = m.Env.PyList_New(m, S)
	a = m.M
	if T != 0 {
		h = e
		i = T
		goto c
	}
	k = S
	l = 0
	n = 393
	goto a
y:
	aC = m.Env.PyUnicode_Equal(m, c, o)
	a = m.M
	p = base.B2i32(aC == 0)
	goto f
e:
	d = m.Env.PyObject_RichCompare(m, c, o, int32(3))
	a = m.M
	if d == 0 {
		k = c
		l = z
		n = u
		goto a
	}
	ax = m.G26
	if d == ax {
		goto l
	}
	ay = m.G14
	if d == ay {
		goto l
	}
	az = m.G5
	if d != az {
		goto z
	}
l:
	aA = m.G26
	B = base.B2i32(d == aA)
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	P = 0
	if P <= B {
		p = B
		goto f
	}
	k = c
	l = P
	n = u
	goto a
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G25
	if A == au {
		goto e
	}
	av = m.G27
	if A != av {
		goto B
	}
	if c != o {
		goto e
	}
	p = 0
	goto f
B:
	aw = m.G33
	if A != aw {
		goto e
	}
	if c != o {
		goto y
	}
	p = 0
	goto f
z:
	aB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	B = aB
	goto A
x:
	C = 0
	U = 394
	g = Fn948(m, e, 2, C)
	a = m.M
	if g == 0 {
		k = 0
		l = C
		n = U
		goto a
	}
	aD = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[36])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if W == 0 {
		goto C
	}
	aF = m.T0[W].(func(*base.Module, int32, int32) int32)(m, g, V)
	a = m.M
	q = aF
D:
	if q == 0 {
		k = g
		l = C
		n = U
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		h = e
		i = q
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		h = e
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = e
	i = q
	goto c
C:
	aG = m.Env.PyObject_GetAttr(m, g, V)
	a = m.M
	q = aG
	goto D
}
func Fn989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, ae, w, x, E, y, af, ag, j, s, ah, ai, aj, t int32
	var F, e, z, u, f, v, ak, al, am, G, H, an, I, ao, J, ap int32
	var aq, c, K, L, ar, o, as, at, A, au, av, aw, d, ax, ay, az int32
	var aA, aB, B, N, O, P, aC, p, Q, R, S, T, C, U, g, aD int32
	var V, aE, W, aF, aG, q, X, Y, k, l, n, Z, aH, h, i, aa int32
	var ab, ac, r int32
	var aI int64
	_, _ = aj, am
	D = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ae = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107899
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+107279, b)
	a = m.M
b:
	ac = m.G1
	Fn780(m, ac+23780, 396, ac+2244)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if h == 0 {
		r = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		r = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = i
	goto d
a:
	Fn746(m, l)
	a = m.M
	Fn746(m, k)
	a = m.M
	Z = m.G1
	Fn780(m, Z+23780, n, Z+2244)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = aH
	i = 0
	goto c
p:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[34])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if J == 0 {
		goto q
	}
	ap = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, I)
	a = m.M
	c = ap
r:
	if c != 0 {
		goto s
	}
	k = 0
	l = f
	n = u
	goto a
t:
	if j == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	z = 0
	u = 398
	f = Fn948(m, e, 2, z)
	a = m.M
	if f != 0 {
		goto p
	}
	k = 0
	l = z
	n = u
	goto a
h:
	if l2 != 1 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	e = t
	goto g
i:
	y = 0
	af = m.G1
	ag = Fn927(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, af+23813, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < y {
		goto t
	}
	if l2 != 0 {
		e = j
		goto g
	}
	if j != 0 {
		e = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 23813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 107899
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, s+107279, b+32)
	a = m.M
	goto b
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
q:
	aq = m.Env.PyObject_GetAttr(m, f, I)
	a = m.M
	c = aq
	goto r
s:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ar = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[35])))
	as = m.G5
	if o != as {
		goto w
	}
	at = m.G5
	if c != at {
		goto e
	}
	p = 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if p == 0 {
		goto x
	}
	S = 0
	T = m.Env.PyList_New(m, S)
	a = m.M
	if T != 0 {
		h = e
		i = T
		goto c
	}
	k = S
	l = 0
	n = 399
	goto a
y:
	aC = m.Env.PyUnicode_Equal(m, c, o)
	a = m.M
	p = base.B2i32(aC == 0)
	goto f
e:
	d = m.Env.PyObject_RichCompare(m, c, o, int32(3))
	a = m.M
	if d == 0 {
		k = c
		l = z
		n = u
		goto a
	}
	ax = m.G26
	if d == ax {
		goto l
	}
	ay = m.G14
	if d == ay {
		goto l
	}
	az = m.G5
	if d != az {
		goto z
	}
l:
	aA = m.G26
	B = base.B2i32(d == aA)
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	P = 0
	if P <= B {
		p = B
		goto f
	}
	k = c
	l = P
	n = u
	goto a
w:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G25
	if A == au {
		goto e
	}
	av = m.G27
	if A != av {
		goto B
	}
	if c != o {
		goto e
	}
	p = 0
	goto f
B:
	aw = m.G33
	if A != aw {
		goto e
	}
	if c != o {
		goto y
	}
	p = 0
	goto f
z:
	aB = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	B = aB
	goto A
x:
	C = 0
	U = 400
	g = Fn948(m, e, 2, C)
	a = m.M
	if g == 0 {
		k = 0
		l = C
		n = U
		goto a
	}
	aD = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[37])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if W == 0 {
		goto C
	}
	aF = m.T0[W].(func(*base.Module, int32, int32) int32)(m, g, V)
	a = m.M
	q = aF
D:
	if q == 0 {
		k = g
		l = C
		n = U
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		h = e
		i = q
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		h = e
		i = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = e
	i = q
	goto c
C:
	aG = m.Env.PyObject_GetAttr(m, g, V)
	a = m.M
	q = aG
	goto D
}
func Fn992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, C, b, D, l, n, q, o, E, F, e, i, G, H, I, j int32
	var r, c, d, k, J, K, L, s, t, N, u, O, v, P, Q, g int32
	var w, x, y, z, f, A, B, h int32
	var R int64
	_, _ = I, L
	p = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	D = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == p {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 9130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 107899
	J = m.G16
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, k+107279, b)
	a = m.M
a:
	y = m.G1
	Fn780(m, y+8999, 417, y+2244)
	a = m.M
	h = 0
b:
	m.G0 = b + 80
	return h
c:
	if c == 0 {
		h = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		h = f
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = f
	goto b
g:
	Fn746(m, d)
	a = m.M
	z = m.G1
	Fn780(m, z+8999, 419, z+2244)
	a = m.M
	f = 0
	goto c
j:
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if v == 0 {
		goto k
	}
	P = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, u)
	a = m.M
	g = P
l:
	if g == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		f = g
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		f = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
	goto c
m:
	if e == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	d = Fn948(m, c, -1, 1)
	a = m.M
	if d != 0 {
		goto j
	}
	goto g
e:
	if l2 != 1 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	c = j
	goto d
f:
	o = 0
	E = m.G1
	F = Fn927(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, E+9130, o)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F < o {
		goto m
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 9130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 107899
	G = m.G16
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, i+107279, b+32)
	a = m.M
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
k:
	Q = m.Env.PyObject_GetAttr(m, d, u)
	a = m.M
	g = Q
	goto l
}
func Fn1437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, f, E, p, F, q, G, r, H, s, ae, af, t int32
	var I, u, J, v, K, g, ag, ah, ai, w, aj, ak, L, N, x, y int32
	var al, z, A, c, d, am, an, ao, ap, O, aq, ar, B, P, h, Q int32
	var R, i, S, T, j, U, V, e, k, as, at, au, l, W, X, n int32
	var Y, Z, o, aa, ab, ac int32
	var av, aw int64
	_, _ = ai, au
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == C {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64809
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	ac = m.G1
	Fn1332(m, ac+64738, 247, ac+2799)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 64809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+107279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + y
	goto a
b:
	aq = m.G55
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	Fn1364(m, ar, B, B)
	a = m.M
	P = m.G1
	Fn1332(m, P+64738, 252, P+2799)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == B {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		goto s
	}
	z = y + 1
	if N^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn1408(m, l3, E, b+64, w, b+80, l2, f, aj+64809, w)
	a = m.M
	if ak < w {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = 0
	ae = m.G1
	af = Fn1408(m, l3, E, b+64, s, b+80, l2, f, ae+64809, s)
	a = m.M
	if af < s {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto v
	}
	goto b
	goto b
}
func Fn1438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, f, E, p, F, q, G, r, H, s, ae, af, t int32
	var I, u, J, v, K, g, ag, ah, ai, w, aj, ak, L, N, x, y int32
	var al, z, A, c, d, am, an, ao, ap, O, aq, ar, B, P, h, Q int32
	var R, i, S, T, j, U, V, e, k, as, at, au, l, W, X, n int32
	var Y, Z, o, aa, ab, ac int32
	var av, aw int64
	_, _ = ai, au
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == C {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64675
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	ac = m.G1
	Fn1332(m, ac+64604, 254, ac+2799)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 64675
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+107279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + y
	goto a
b:
	aq = m.G55
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	Fn1364(m, ar, B, B)
	a = m.M
	P = m.G1
	Fn1332(m, P+64604, 263, P+2799)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == B {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		goto s
	}
	z = y + 1
	if N^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn1408(m, l3, E, b+64, w, b+80, l2, f, aj+64675, w)
	a = m.M
	if ak < w {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = 0
	ae = m.G1
	af = Fn1408(m, l3, E, b+64, s, b+80, l2, f, ae+64675, s)
	a = m.M
	if af < s {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto v
	}
	goto b
	goto b
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, f, E, p, F, q, G, r, H, s, ae, af, t int32
	var I, u, J, v, K, g, ag, ah, ai, w, aj, ak, L, N, x, y int32
	var al, z, A, c, d, am, an, ao, ap, O, aq, ar, B, P, h, Q int32
	var R, i, S, T, j, U, V, e, k, as, at, au, l, W, X, n int32
	var Y, Z, o, aa, ab, ac int32
	var av, aw int64
	_, _ = ai, au
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == C {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 76562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	ac = m.G1
	Fn1332(m, ac+76388, 265, ac+2799)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 76562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+107279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + y
	goto a
b:
	aq = m.G55
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	Fn1364(m, ar, B, B)
	a = m.M
	P = m.G1
	Fn1332(m, P+76388, 275, P+2799)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == B {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		goto s
	}
	z = y + 1
	if N^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn1408(m, l3, E, b+64, w, b+80, l2, f, aj+76562, w)
	a = m.M
	if ak < w {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = 0
	ae = m.G1
	af = Fn1408(m, l3, E, b+64, s, b+80, l2, f, ae+76562, s)
	a = m.M
	if af < s {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto v
	}
	goto b
	goto b
}
func Fn1440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, f, E, p, F, q, G, r, H, s, ae, af, t int32
	var I, u, J, v, K, g, ag, ah, ai, w, aj, ak, L, N, x, y int32
	var al, z, A, c, d, am, an, ao, ap, O, aq, ar, B, P, h, Q int32
	var R, i, S, T, j, U, V, e, k, as, at, au, l, W, X, n int32
	var Y, Z, o, aa, ab, ac int32
	var av, aw int64
	_, _ = ai, au
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == C {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29282
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+107279, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	ac = m.G1
	Fn1332(m, ac+499, 277, ac+2799)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29282
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+107279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + y
	goto a
b:
	aq = m.G55
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	B = 0
	Fn1364(m, ar, B, B)
	a = m.M
	P = m.G1
	Fn1332(m, P+499, 285, P+2799)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == B {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		goto s
	}
	z = y + 1
	if N^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn1408(m, l3, E, b+64, w, b+80, l2, f, aj+563, w)
	a = m.M
	if ak < w {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = 0
	ae = m.G1
	af = Fn1408(m, l3, E, b+64, s, b+80, l2, f, ae+563, s)
	a = m.M
	if af < s {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto v
	}
	goto b
	goto b
}
func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, h, aB, i, j, e, K, aC, aD, aE, L, N, aF, aG, O, P int32
	var v, r, Q, aH, R, b, s, w, f, aI, aJ, S, aK, x, T, y int32
	var U, V, z, A, W, X, aL, aM, aN, Y, Z, aa, ab, ac, ad, ae int32
	var t, af, ag, aO, ah, c, aP, d, ai, aQ, aR, aS, aT, B, aj, aU int32
	var k, C, ak, D, al, am, an, ao, l, ap, aq, E, F, G, aV, aW int32
	var H, ar, aX, aY, aZ, a0, I, a1, a2, n, as, u, o, at, au, a3 int32
	var av, a4, aw, a5, ax, a6, a7, J, p, q, a8, ay, g, az int32
	_, _ = aE, aS
	aA = m.G0
	h = aA - 32
	m.G0 = h
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aB != 0 {
		az = 0
		goto q
	}
	i = 0
	if l2 == i {
		p = i
		q = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e != 0 {
		goto r
	}
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 99089
	aC = m.G43
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, K+10711, h)
	a = m.M
	L = 0
	p = L
	q = L
b:
	Fn2905(m, q)
	a = m.M
	Fn2905(m, p)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == 0 {
		g = i
		goto a
	}
	ay = m.G1
	Fn3041(m)
	a = m.M
	Fn2925(m, ay+37302, 220, ay+873)
	a = m.M
	g = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2936(m, l0)
	a = m.M
	az = g
q:
	m.G0 = h + 32
	return az
r:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = m.G11
	if N == aF {
		goto s
	}
	aG = m.G13
	if N != aG {
		goto t
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O <= 1073741823 {
		goto u
	}
	b = e
	s = 0
	w = 0
h:
	f = w
v:
	if s != 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aI != aJ {
		goto x
	}
	if S <= f {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aK+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T < 1073741824 {
		V = T
		z = x
		goto i
	}
	A = x
j:
	ad = A
	ae = f + 1
y:
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ad
	if t == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ah = m.Env.PyObject_Size(m, aO)
	a = m.M
	if ah == -1 {
		goto f
	}
	c = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if c == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if d != 0 {
		goto z
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ai + 51121
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, ai+68239, h+16)
	a = m.M
	J = c
k:
	p = J
	q = b
	goto b
t:
	v = 0
	r = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if r == v {
		p = v
		q = v
		goto b
	}
	Q = 0
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if R == Q {
		p = Q
		q = r
		goto b
	}
	b = r
	s = R
	w = -1
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	P = 0
	b = e
	s = P
	w = P
	goto h
A:
	a3 = m.G26
	av = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < av {
		goto B
	}
	a4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a4))) = av + 1
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = m.G26
	if 1073741823 < aw {
		g = a5
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	a6 = m.G26
	if ax != 0 {
		g = a6
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a7 = m.G26
	g = a7
	goto a
z:
	aT = m.G5
	if c == aT {
		goto l
	}
	B = 0
	if c == d {
		o = B
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G27
	if aj != aU {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != C {
		goto D
	}
	l = int32(uint32(k) >> 3)
E:
	if l == 0 {
		o = B
		goto d
	}
	if l == 1 {
		goto F
	}
	ap = l << 2
	aq = 8
	E = l
	F = c + ap + aq
	G = d + ap + aq
G:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aV - aW
	if uint32(E) < 2 {
		n = H
		goto m
	}
	ar = -4
	if H == 0 {
		E = E + -1
		F = F + ar
		G = G + ar
		goto G
	}
	n = H
m:
	if n == 0 {
		o = B
		goto d
	}
	if k&2 != 0 {
		goto H
	}
	as = n
I:
	u = as
g:
	o = base.B2i32(0 < u)
d:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		f = ae
		goto v
	}
	goto A
f:
	J = 0
	goto k
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	aa = m.G14
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto a
	}
	ac = m.G14
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto a
w:
	W = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		ae = f
		goto y
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto c
	}
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn2947(m, X, aM)
	a = m.M
	if aN == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
	A = z
	goto j
x:
	if S <= f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		A = y
		goto j
	}
	V = U
	z = y
	goto i
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = a1 - a2
	goto m
p:
	if I < 0 {
		J = c
		goto k
	}
	o = I
	goto d
l:
	aZ = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	a0 = Fn3032(m, aZ)
	a = m.M
	I = a0
	goto p
C:
	aX = m.G25
	if aj != aX {
		goto l
	}
	aY = Fn3040(m, c, d)
	a = m.M
	I = aY
	goto p
D:
	ak = 3
	D = k & ak
	al = C & ak
	if !(uint32(D) <= uint32(al)) {
		u = -1
		goto g
	}
	if !(uint32(al) <= uint32(D)) {
		u = 1
		goto g
	}
	am = 3
	an = int32(uint32(k) >> (uint(am) % 32))
	ao = (an - int32(uint32(C)>>(uint(am)%32))) * (1 - D)
	if ao != 0 {
		u = ao
		goto g
	}
	l = an
	goto E
H:
	as = 0 - n
	goto I
}
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, au, b, av, u, v, B, aw, ax, g, o, ay, az, aA, p, C int32
	var l, aB, D, aC, E, aD, q, aE, aF, aG, F, G, aH, c, H, I int32
	var aI, J, aJ, K, aK, aL, L, N, w, O, P, Q, aM, R, S, e int32
	var T, U, aN, V, aO, W, aP, aQ, d, x, X, aR, Y, aS, Z, aT int32
	var aU, y, aa, ab, aV, z, ac, ad, ae, af, ag, ah, ai, aj, aW, aX int32
	var aY, ak, al, am, an, h, i, f, j, ao, r, s, ap, aq, k, t int32
	var ar, as, at, n int32
	var aZ int64
	_, _ = aA, aG
	A = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	av = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == A {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 60015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+107279, b)
	a = m.M
a:
	at = m.G1
	Fn3061(m, at+60003, 60, at+1860)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	H = 65
	I = 0
	if c != 0 {
		goto q
	}
	L = 0
r:
	N = 0
	h = N
	i = L
	f = N
	j = H
b:
	Fn3045(m, i)
	a = m.M
	Fn3045(m, h)
	a = m.M
	ao = m.G1
	Fn3061(m, ao+60003, j, ao+1860)
	a = m.M
	if f == 0 {
		k = I
		goto d
	}
	r = I
	s = f
s:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		k = r
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		k = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = r
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = k
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		n = k
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = k
	goto c
t:
	aH = m.Env.PyObject_GetAttr(m, l, D)
	a = m.M
	c = aH
	goto h
u:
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
e:
	aB = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[42])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if E == 0 {
		goto t
	}
	aD = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l, D)
	a = m.M
	c = aD
	goto h
f:
	if l2 != 1 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	l = p
	goto e
g:
	aw = m.G1
	ax = Fn3150(m, l3, l1+l2<<2, b+64, b+76, l2, u, aw+60015)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < 0 {
		goto u
	}
	if l2 != 0 {
		l = g
		goto e
	}
	if g != 0 {
		l = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 60015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+107279, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
i:
	h = al
	i = am
	f = ak
	j = an
	goto b
j:
	aW = m.G1
	aX = m.G24
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+53532)
	a = m.M
	ak = ag
	al = ah
	am = ai
	an = aj
	goto i
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[44])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if W == 0 {
		goto x
	}
	aP = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	d = aP
y:
	x = 66
	if d != 0 {
		goto z
	}
	X = 0
	h = X
	i = X
	f = e
	j = x
	goto b
A:
	R = 0
	S = m.Env.PyObject_Call(m, c, J, R)
	a = m.M
	if S != 0 {
		e = S
		goto k
	}
	h = R
	i = c
	f = 0
	j = H
	goto b
B:
	w = 0
	O = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, J, w)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if O != 0 {
		e = O
		goto k
	}
	P = 65
	Q = 0
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM != 0 {
		h = w
		i = c
		f = Q
		j = P
		goto b
	}
	ag = Q
	ah = w
	ai = c
	aj = P
	goto j
q:
	aI = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[43])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aJ)+64))
	if K == 0 {
		goto A
	}
	aK = m.G1
	aL = m.Env.Py_EnterRecursiveCall(m, aK+14230)
	a = m.M
	if aL == 0 {
		goto B
	}
	L = c
	goto r
x:
	aQ = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	d = aQ
	goto y
z:
	aR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[45])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if Z == 0 {
		goto C
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+14230)
	a = m.M
	if aU == 0 {
		goto D
	}
	h = d
	i = 0
	f = e
	j = x
	goto b
m:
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
	r = ad
	s = e
	goto s
C:
	z = 0
	ac = m.Env.PyObject_Call(m, d, Y, z)
	a = m.M
	if ac == z {
		ak = e
		al = d
		am = z
		an = x
		goto i
	}
	ad = ac
	goto m
D:
	y = 0
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, Y, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aa != 0 {
		ad = aa
		goto m
	}
	ab = 66
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		ag = e
		ah = d
		ai = y
		aj = ab
		goto j
	}
	h = d
	i = y
	f = e
	j = ab
	goto b
}
func Fn3515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ae, b, af, r, s, x, ag, ah, f, l, ai, aj, ak, n, y int32
	var o, al, am, z, A, B, p, an, ao, ap, C, D, E, aq, t, ar int32
	var h, F, G, as, at, au, H, d, av, aw, u, v, I, J, K, L int32
	var g, i, N, O, c, P, Q, R, S, ax, ay, az, aA, T, U, V int32
	var W, aB, aC, j, X, Y, Z, aa, e, q, ab, ac, ad, k int32
	var aD int64
	_, _ = ak, ap
	w = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	af = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == w {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 45010
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+107279, b)
	a = m.M
a:
	ad = m.G1
	Fn3396(m, ad+44987, 108, ad+2957)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = e
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		k = e
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = e
	goto d
p:
	E = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aq, t, ar)
	a = m.M
	if h == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		d = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	d = h
i:
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = m.G32
	if av == aw {
		goto r
	}
	g = 0
	i = d
	N = b + 60
	O = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = Fn3393(m, i, N, O)
	a = m.M
	if g == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if c == 0 {
		goto b
	}
	ax = m.G26
	if c == ax {
		goto k
	}
	ay = m.G14
	if c == ay {
		goto k
	}
	az = m.G5
	if c != az {
		goto t
	}
k:
	aA = m.G26
	U = base.B2i32(c == aA)
u:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aB = m.G26
	aC = m.G14
	if U != 0 {
		goto v
	}
	j = aB
w:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		e = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	e = j
	goto c
x:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[47])))
	if o != am {
		goto p
	}
	z = m.G26
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		e = z
		goto c
	}
	B = m.G26
	*(*int32)(unsafe.Add(a, uint32(B))) = A + 1
	e = B
	goto c
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	o = n
	goto f
h:
	ag = m.G1
	ah = Fn3498(m, l3, l1+l2<<2, b+56, b+52, l2, r, ag+45010)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < 0 {
		goto x
	}
	if l2 != 0 {
		o = f
		goto f
	}
	if f != 0 {
		o = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 45010
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	ai = m.G16
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+107279, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto h
b:
	aa = m.G1
	Fn3396(m, aa+44987, 110, aa+2957)
	a = m.M
	e = 0
	goto c
q:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto A
	}
	as = m.G20
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, G, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	H = Fn3399(m, t)
	a = m.M
	if H == 0 {
		goto b
	}
	d = H
	goto i
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
C:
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
	g = v
	i = u
	N = b + 56
	O = 2
	goto s
D:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
t:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto D
	}
	U = T
	goto u
v:
	j = aC
	goto w
}
func Fn4015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, q, r, v, s, Y, Z, e, j, aa, ab, ac, k int32
	var w, c, l, d, x, ad, ae, af, n, ag, ah, ai, y, z, A, B int32
	var C, aj, ak, al, D, E, am, an, ao, F, G, ap, aq, ar, as, f int32
	var H, at, au, o, I, J, K, L, N, O, P, Q, g, R, S, i int32
	var T, av, t, p, U, V, h int32
	var aw int64
	_, _, _, _, _, _ = ac, af, ai, al, ao, ar
	u = 0
	W = m.G0
	b = W - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	X = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	if l3 == u {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 107899
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+107279, b+64)
	a = m.M
a:
	V = m.G1
	Fn3811(m, V+38064, 1582, V+1634)
	a = m.M
	h = 0
b:
	m.G0 = b + 160
	return h
h:
	if 1073741823 < t {
		h = p
		goto b
	}
	U = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = p
	goto b
c:
	T = m.G1
	Fn3811(m, T+38064, i, T+1634)
	a = m.M
	if c != 0 {
		goto n
	}
	h = 0
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if B != 0 {
		goto q
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 57578
	aj = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, C+68239, b+16)
	a = m.M
	g = 1584
e:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		i = g
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto c
r:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if d != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59937
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, x+68239, b)
	a = m.M
	i = 1583
	goto c
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	c = k
	goto d
g:
	s = 0
	Y = m.G1
	Z = Fn3972(m, l3, l1+l2<<2, b+128, s, b+124, l2, q, Y+38454, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z < s {
		goto r
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 107899
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+107279, b+96)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 70737
		am = m.G17
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, E+68239, b+32)
		a = m.M
		g = 1586
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 27150
		ap = m.G17
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		ar = m.Env.PyErr_Format(m, aq, G+68239, b+48)
		a = m.M
		g = 1587
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	as = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[51])))
	if f == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
u:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[52])))
	o = m.Env.PyObject_VectorcallMethod(m, au, b+128, int32(-2147483645), f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if o != 0 {
		goto v
	}
	i = 1583
	goto c
t:
	g = 1583
	goto e
v:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(P <= 1073741823) {
		h = c
		goto b
	}
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	t = Q
	p = c
	goto h
n:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	t = av
	p = 0
	goto h
}
func Fn4145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ag, b, ah, x, y, B, z, ai, aj, g, n, ak, al, am, o int32
	var C, h, D, p, E, an, F, G, d, ao, q, ap, aq, ar, H, I int32
	var as, J, K, L, N, O, e, P, i, r, s, t, u, at, c, au int32
	var Q, v, R, S, T, U, V, W, j, X, Y, Z, aa, ab, ac, f int32
	var w, ad, ae, k int32
	var av, l, af int64
	_, _, _ = am, ao, ar
	A = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ah = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == A {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+107279, b)
	a = m.M
a:
	O = m.G1
	Fn4052(m, O+94630, 64, O+2928)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		k = f
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		k = f
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	if ae != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = f
	goto c
h:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	f = ac
	goto b
d:
	X = m.G1
	Fn4052(m, X+94630, 64, X+2928)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		f = 0
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	aa = 0
	if Z != 0 {
		f = aa
		goto b
	}
	ab = j
	ac = aa
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
q:
	i = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	c = m.Env.X_PyObject_GC_New(m, at)
	a = m.M
	if c == 0 {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	au = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 2157
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
r:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	af = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = T + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		f = c
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W == 0 {
		ab = e
		ac = c
		goto h
	}
	f = c
	goto b
n:
	as = *(*int32)(unsafe.Add(a, uint32(p)+152))
	J = m.T0[as].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if J != 0 {
		e = J
		goto i
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		j = K
		goto d
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	j = N
	goto d
s:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	D = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	if E < 1 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if an != 44 {
		goto n
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[55]))) = G
	d = *(*int32)(unsafe.Add(a, uint32(F+946628+G<<2)+408))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	ao = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
	goto i
f:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	z = 0
	ai = m.G1
	aj = Fn4139(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ai+95387, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < z {
		goto s
	}
	if l2 != 0 {
		h = g
		goto e
	}
	if g != 0 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 95387
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+107279, b+32)
	a = m.M
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto g
}
func Fn5705(m *base.Module) int32 {
	a := m.M
	var T, b, l, U, V, q, r, W, s, n, X, Y, t, u, Z, v int32
	var c, aa, ab, ac, ad, ae, w, e, af, ag, ah, ai, x, h, aj, ak int32
	var al, y, i, am, an, ao, z, o, ap, aq, A, p, ar, as, B, C int32
	var at, D, j, au, av, aw, E, F, ax, G, f, ay, az, aA, aB, H int32
	var g, aC, aD, aE, aF, I, d, aG, aH, aI, aJ, aK, J, aL, K, aM int32
	var L, N, aN, O, k, aO, aP, aQ, P, Q, aR, R, S int32
	T = m.G0
	b = T - 32
	m.G0 = b
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[64]))) = s
	if s == 0 {
		goto a
	}
	n = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[69]))) = v
	if v == 0 {
		goto a
	}
	c = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	w = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	x = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87]))) = A
	if A == 0 {
		goto a
	}
	p = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[89]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[90]))) = D
	if D == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	E = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[94]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	H = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	I = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98]))) = I
	if I == 0 {
		goto a
	}
	d = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))) = J
	if J == 0 {
		goto a
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[101]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[103]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	P = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[107]))) = R
	if R != 0 {
		S = 0
		goto b
	}
a:
	S = -1
b:
	m.G0 = b + 32
	return S
}
func Fn5875(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, c, bL, d int32
	var e, bM, bN, f, g, h, i int32
	b = m.Env.X_PyDict_NewPresized(m, int32(30))
	a = m.M
	if b == 0 {
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = m.Env.PyDict_SetItem(m, b, k, n)
	a = m.M
	if o < 0 {
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.Env.PyDict_SetItem(m, b, q, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = m.Env.PyDict_SetItem(m, b, v, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[113])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[114])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+32))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[115])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[117])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[118])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[119])))
	am = m.G5
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[120])))
	aq = m.G5
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[121])))
	au = m.G5
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[122])))
	ay = m.G5
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[123])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[124])))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	aJ = m.Env.PyDict_SetItem(m, b, aG, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[125])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[126])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[127])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[128])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[129])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[130])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[131])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[132])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[133])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[134])))
	bv = m.G5
	bw = m.Env.PyDict_SetItem(m, b, bu, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[135])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+80))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[136])))
	bE = m.G26
	bF = m.Env.PyDict_SetItem(m, b, bD, bE)
	a = m.M
	if bF < 0 {
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[137])))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+84))
	bK = m.Env.PyDict_SetItem(m, b, bH, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	bL = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[138])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[138])))
	f = bN
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	return c
b:
	i = m.G1
	Fn5882(m, i+88296, 14, i+1538)
	a = m.M
	return 0
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6163(m *base.Module) int32 {
	a := m.M
	var F, b, n, G, o, H, p, I, J, K, L, N, O, f, P, q int32
	var Q, r, R, S, T, U, V, W, g, X, s, Y, t, Z, aa, ab int32
	var ac, ad, ae, h, af, u, ag, v, ah, ai, aj, ak, al, am, i, an int32
	var w, ao, x, ap, aq, ar, as, at, au, j, av, y, aw, z, ax, ay int32
	var az, aA, aB, aC, k, aD, A, aE, B, C, aF, aG, aH, aI, aJ, l int32
	var aK, D, aL, E, aM, aN, aO, aP, aQ, aR, c, e, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, N, Q, V, Y, ad, ag, al, ao, at, aw, aB, aE, aJ, aL, aQ
	F = m.G0
	b = F - 128
	m.G0 = b
	n = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	H = m.Env.PyObject_GetOptionalAttr(m, G, o, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))) = p
		P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
		q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
		Q = m.Env.PyObject_GetOptionalAttr(m, P, q, b+124)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(b)+124))
		if r != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))) = r
			X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
			s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
			Y = m.Env.PyObject_GetOptionalAttr(m, X, s, b+124)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(b)+124))
			if t != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145]))) = t
				af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
				u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
				ag = m.Env.PyObject_GetOptionalAttr(m, af, u, b+124)
				a = m.M
				v = *(*int32)(unsafe.Add(a, uint32(b)+124))
				if v != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147]))) = v
					an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
					w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
					ao = m.Env.PyObject_GetOptionalAttr(m, an, w, b+124)
					a = m.M
					x = *(*int32)(unsafe.Add(a, uint32(b)+124))
					if x != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149]))) = x
						av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
						y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
						aw = m.Env.PyObject_GetOptionalAttr(m, av, y, b+124)
						a = m.M
						z = *(*int32)(unsafe.Add(a, uint32(b)+124))
						if z != 0 {
							k = m.G1
							*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151]))) = z
							aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
							A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
							aE = m.Env.PyObject_GetOptionalAttr(m, aD, A, b+124)
							a = m.M
							B = *(*int32)(unsafe.Add(a, uint32(b)+124))
							if B != 0 {
								l = m.G1
								*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153]))) = B
								aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
								D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
								aL = m.Env.PyObject_GetOptionalAttr(m, aK, D, b+124)
								a = m.M
								E = *(*int32)(unsafe.Add(a, uint32(b)+124))
								if E != 0 {
									c = m.G1
									e = m.G9
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))) = E
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))) = c + 971888
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))) = c + 971924
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))) = c + 971244
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164]))) = c + 970940
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = c + 970896
									d = 0
								} else {
									aM = m.Env.PyErr_Occurred(m)
									a = m.M
									if aM != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
										aN = m.G1
										aO = m.G17
										aP = *(*int32)(unsafe.Add(a, uint32(aO)))
										aQ = m.Env.PyErr_Format(m, aP, aN+78280, b+112)
										a = m.M
									}
									aR = m.G1
									*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[160]))) = 0
									d = -1
								}
							} else {
								C = -1
								aF = m.Env.PyErr_Occurred(m)
								a = m.M
								if aF != 0 {
									d = C
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
									aG = m.G1
									aH = m.G17
									aI = *(*int32)(unsafe.Add(a, uint32(aH)))
									aJ = m.Env.PyErr_Format(m, aI, aG+78280, b+96)
									a = m.M
									d = C
								}
							}
						} else {
							ax = m.Env.PyErr_Occurred(m)
							a = m.M
							if ax != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
								ay = m.G1
								az = m.G17
								aA = *(*int32)(unsafe.Add(a, uint32(az)))
								aB = m.Env.PyErr_Format(m, aA, ay+78280, b+80)
								a = m.M
							}
							aC = m.G1
							*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[151]))) = 0
							d = -1
						}
					} else {
						ap = m.Env.PyErr_Occurred(m)
						a = m.M
						if ap != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
							aq = m.G1
							ar = m.G17
							as = *(*int32)(unsafe.Add(a, uint32(ar)))
							at = m.Env.PyErr_Format(m, as, aq+78280, b+64)
							a = m.M
						}
						au = m.G1
						*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[149]))) = 0
						d = -1
					}
				} else {
					ah = m.Env.PyErr_Occurred(m)
					a = m.M
					if ah != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
						ai = m.G1
						aj = m.G17
						ak = *(*int32)(unsafe.Add(a, uint32(aj)))
						al = m.Env.PyErr_Format(m, ak, ai+78280, b+48)
						a = m.M
					}
					am = m.G1
					*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[147]))) = 0
					d = -1
				}
			} else {
				Z = m.Env.PyErr_Occurred(m)
				a = m.M
				if Z != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
					aa = m.G1
					ab = m.G17
					ac = *(*int32)(unsafe.Add(a, uint32(ab)))
					ad = m.Env.PyErr_Format(m, ac, aa+78280, b+32)
					a = m.M
				}
				ae = m.G1
				*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[145]))) = 0
				d = -1
			}
		} else {
			R = m.Env.PyErr_Occurred(m)
			a = m.M
			if R != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
				S = m.G1
				T = m.G17
				U = *(*int32)(unsafe.Add(a, uint32(T)))
				V = m.Env.PyErr_Format(m, U, S+78280, b+16)
				a = m.M
			}
			W = m.G1
			*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[143]))) = 0
			d = -1
		}
	} else {
		I = m.Env.PyErr_Occurred(m)
		a = m.M
		if I != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			J = m.G1
			K = m.G17
			L = *(*int32)(unsafe.Add(a, uint32(K)))
			N = m.Env.PyErr_Format(m, L, J+78280, b)
			a = m.M
		}
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141]))) = 0
		d = -1
	}
	m.G0 = b + 128
	return d
}
func Fn6376(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var as, aj, v, at, ak, au int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+3400 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto u
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	as = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[166])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 88 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[166]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+965924+v<<2)+uint32(_consts[167]))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ac, b, ad, x, y, B, z, ae, af, g, r, ag, ah, ai, s int32
	var C, k, D, t, E, aj, F, G, l, ak, u, al, am, an, H, I int32
	var ao, J, K, L, N, O, P, d, Q, v, c, R, ap, aq, ar, S int32
	var as, at, au, T, av, aw, ax, U, ay, az, aA, n, aB, aC, aD, aE int32
	var e, o, p, V, W, i, j, X, f, h, Y, Z, w, aa, ab, q int32
	var aF int64
	_, _, _ = ai, ak, an
	A = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ad = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == A {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 49934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107899
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, u+107279, b)
	a = m.M
a:
	P = m.G1
	Fn6255(m, P+49918, 208, P+2714)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		q = f
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if ab != 0 {
		q = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = f
	goto e
b:
	X = m.G1
	Fn6255(m, X+49918, j, X+2714)
	a = m.M
	f = 0
	h = i
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
o:
	v = 216
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = d
		j = v
		goto b
	}
	R = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[171])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[172])))
	ar = m.Env.PyDict_SetItem(m, c, ap, aq)
	a = m.M
	if ar < 0 {
		goto d
	}
	S = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[173])))
	at = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[174])))
	au = m.Env.PyDict_SetItem(m, c, as, at)
	a = m.M
	if au < 0 {
		goto d
	}
	T = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[175])))
	aw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[176])))
	ax = m.Env.PyDict_SetItem(m, c, av, aw)
	a = m.M
	if ax < 0 {
		goto d
	}
	U = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[177])))
	az = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[178])))
	aA = m.Env.PyDict_SetItem(m, c, ay, az)
	a = m.M
	if aA < 0 {
		goto d
	}
	n = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181])))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	e = Fn6233(m, n+820376, 8, aB, d, aC, aD, aE)
	a = m.M
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= p {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	if p == 1073741823 {
		f = e
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		f = e
		h = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	h = d
	goto c
l:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+152))
	J = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if J != 0 {
		d = J
		goto k
	}
	K = 208
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		i = L
		j = K
		goto b
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	i = O
	j = K
	goto b
p:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	D = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[169])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	if E < 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aj != 12 {
		goto l
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[170]))) = G
	l = *(*int32)(unsafe.Add(a, uint32(F+965924+G<<2)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	ak = m.Env.PyObject_Init(m, l, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	d = l
	goto k
h:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	k = s
	goto g
i:
	z = 0
	ae = m.G1
	af = Fn6687(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ae+49934, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < z {
		goto p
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 49934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107899
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, r+107279, b+32)
	a = m.M
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto i
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		i = d
		j = v
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		i = d
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = d
	j = v
	goto b
}
func Fn6871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G25
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G25
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return base.B2i32(0 < o)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto m
	}
	X = k
n:
	o = X
	goto d
b:
	return 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	ae = m.G27
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G27
	if D != af {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G27
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
x:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
q:
	ap = m.G33
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G33
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto z
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
z:
	return base.B2i32(0 < S)
r:
	ai = m.G25
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto A
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
s:
	E = 3
	s = i & E
	F = r & E
	if !(uint32(s) <= uint32(F)) {
		o = -1
		goto d
	}
	if !(uint32(F) <= uint32(s)) {
		o = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(r)>>(uint(G)%32))) * (1 - s)
	if I != 0 {
		o = I
		goto d
	}
	j = H
	goto t
A:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto B
	}
	if base.F64_lt(g, float64(0)) == 0 {
		goto b
	}
	return 1
B:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
D:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto E
	}
	return -1
C:
	if N == 0 {
		return 1
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto D
E:
	ak = m.G26
	if c == ak {
		goto g
	}
	al = m.G14
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G26
	l = base.B2i32(c == an)
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
F:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ao
	goto G
y:
	at = m.G42
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G42
	if T != au {
		goto I
	}
	av = Fn6872(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G38
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U != az {
		goto J
	}
	aA = Fn6874(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn6873(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G42
	if U != aB {
		goto c
	}
	aC = Fn6875(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G26
	if d == aD {
		goto h
	}
	aE = m.G14
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G26
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
m:
	X = 0 - k
	goto n
l:
	aK = m.G26
	if e == aK {
		goto i
	}
	aL = m.G14
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G26
	p = base.B2i32(e == aN)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return p
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aO
	goto N
}
func Fn6962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, q, r, v, s, Y, Z, e, j, aa, ab, ac, k int32
	var w, c, l, d, x, ad, ae, af, n, ag, ah, ai, y, z, A, B int32
	var C, aj, ak, al, D, E, am, an, ao, F, G, ap, aq, ar, as, f int32
	var H, at, au, o, I, J, K, L, N, O, P, Q, g, R, S, i int32
	var T, av, t, p, U, V, h int32
	var aw int64
	_, _, _, _, _, _ = ac, af, ai, al, ao, ar
	u = 0
	W = m.G0
	b = W - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	X = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aw
	if l3 == u {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 107899
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+107279, b+64)
	a = m.M
a:
	V = m.G1
	Fn6255(m, V+38018, 3684, V+2714)
	a = m.M
	h = 0
b:
	m.G0 = b + 160
	return h
h:
	if 1073741823 < t {
		h = p
		goto b
	}
	U = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		h = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = p
	goto b
c:
	T = m.G1
	Fn6255(m, T+38018, i, T+2714)
	a = m.M
	if c != 0 {
		goto n
	}
	h = 0
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
p:
	B = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if B != 0 {
		goto q
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 57578
	aj = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, C+68239, b+16)
	a = m.M
	g = 3686
e:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		i = g
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto c
r:
	if e == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if d != 0 {
		goto o
	}
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59937
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, x+68239, b)
	a = m.M
	i = 3685
	goto c
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	c = k
	goto d
g:
	s = 0
	Y = m.G1
	Z = Fn6687(m, l3, l1+l2<<2, b+128, s, b+124, l2, q, Y+38454, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z < s {
		goto r
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j + 38454
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 107899
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+107279, b+96)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if D == 0 {
		E = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 70737
		am = m.G17
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, E+68239, b+32)
		a = m.M
		g = 3686
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 27150
		ap = m.G17
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		ar = m.Env.PyErr_Format(m, aq, G+68239, b+48)
		a = m.M
		g = 3686
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	as = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[184])))
	if f == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
u:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[185])))
	o = m.Env.PyObject_VectorcallMethod(m, au, b+128, int32(-2147483645), f)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if o != 0 {
		goto v
	}
	i = 3685
	goto c
t:
	g = 3685
	goto e
v:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(P <= 1073741823) {
		h = c
		goto b
	}
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	t = Q
	p = c
	goto h
n:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	t = av
	p = 0
	goto h
}
func Fn8817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, t, ai, e, u, f, v, g, w, x, aj, p, ak, j, y int32
	var k, al, am, an, z, A, ao, ap, aq, B, i, C, D, l, q, ar int32
	var as, at, E, F, au, av, d, G, H, I, aw, ax, c, J, r, K int32
	var L, N, ay, O, az, P, aA, aB, Q, R, aC, S, aD, T, aE, aF int32
	var U, V, W, X, Y, Z, aG, n, s, aa, h, ab, ac, ad, ae, af int32
	var ag, o int32
	_ = an
	ah = m.G0
	b = ah - 32
	m.G0 = b
	if l3 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto g
	}
	if t == 0 {
		goto f
	}
	ai = m.G1
	Fn8818(m, ai+16526, l3)
	a = m.M
g:
	z = m.G1
	Fn8677(m, z+16507, 361, z+1614)
	a = m.M
	o = 0
c:
	m.G0 = b + 32
	return o
a:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		o = h
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		o = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = h
	goto c
j:
	if 1073741823 < s {
		h = n
		goto a
	}
	aa = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = n
	goto a
k:
	Z = m.G1
	Fn8677(m, Z+16507, Y, Z+1614)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	n = R
	s = aG
	goto j
b:
	X = m.G1
	Fn8677(m, X+16507, 368, X+1614)
	a = m.M
	h = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	C = b + 24
	D = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[188])))
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[189])))
	if q != ar {
		goto n
	}
	E = 24
o:
	F = *(*int32)(unsafe.Add(a, uint32(l+E)))
	if F == 0 {
		goto l
	}
	au = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, C, -2147483646, 0)
	a = m.M
	d = au
p:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto m
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	c = m.Env.PyObject_VectorcallMethod(m, ax, b+20, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto e
	}
	r = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		L = r
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto e
	}
	L = K
r:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if c == 0 {
		goto b
	}
	ay = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[191])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(az)+76))
	if P == 0 {
		goto s
	}
	aA = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, f)
	a = m.M
	Q = aA
t:
	R = 0
	if R <= Q {
		goto u
	}
	Y = 369
	goto k
v:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto w
	}
	ao = m.G20
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, A, ap)
	a = m.M
	if aq == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	B = Fn8673(m, p)
	a = m.M
	if B == 0 {
		goto b
	}
	i = B
	goto d
f:
	if l2 != 3 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
y:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
z:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
A:
	x = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[186])))
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187])))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aj, p, ak)
	a = m.M
	if j == 0 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		i = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
	i = j
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16526
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29282
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+107279, b)
	a = m.M
	goto g
l:
	av = m.Env.PyObject_VectorcallDict(m, l, C, int32(-2147483646), int32(0))
	a = m.M
	d = av
	goto p
n:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q)+85)))
	if as&8 == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+28))
	E = at
	goto o
s:
	aB = m.Env.PyObject_SetAttr(m, c, O, f)
	a = m.M
	Q = aB
	goto t
u:
	aC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[192])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if T == 0 {
		goto B
	}
	aE = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, g)
	a = m.M
	U = aE
C:
	if 0 <= U {
		goto D
	}
	Y = 370
	goto k
B:
	aF = m.Env.PyObject_SetAttr(m, c, S, g)
	a = m.M
	U = aF
	goto C
D:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(V <= 1073741823) {
		h = c
		goto a
	}
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	n = c
	s = W
	goto j
}
func Fn8822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, n, F, ak, i, s, G, t, H, I, J, K, j int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, d, ap int32
	var aq, ar, as, at, o, R, S, au, av, aw, T, U, ax, ay, V, az int32
	var aA, aB, aC, aD, W, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, p int32
	var X, Y, b, aN, aO, k, Z, q int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G25
	if h != aa {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G25
	if z != ab {
		goto j
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aP, aQ) == 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(q < 1)
e:
	if k != 0 {
		goto k
	}
	return 1
b:
	return 0
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aN - aO
	goto e
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if e != 0 {
		goto m
	}
	return -1
i:
	aj = m.G27
	if h != aj {
		goto n
	}
	n = 1
	if l0 == l1 {
		b = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G27
	if F != ak {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto p
	}
	j = int32(uint32(i) >> 3)
q:
	if j == 0 {
		b = n
		goto a
	}
	if j == 1 {
		goto l
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
r:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	x = al - am
	if uint32(w) < 2 {
		k = x
		goto e
	}
	N = -4
	if x == 0 {
		u = u + N
		v = v + N
		w = w + -1
		goto r
	}
	k = x
	goto e
j:
	ac = m.G27
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto s
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
s:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto t
	}
	if base.F64_le(f, float64(0)) == 0 {
		goto b
	}
	return 1
t:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
v:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto w
	}
	return -1
u:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
w:
	ae = m.G26
	if c == ae {
		goto f
	}
	af = m.G14
	if c == af {
		goto f
	}
	ag = m.G5
	if c != ag {
		goto x
	}
f:
	ah = m.G26
	l = base.B2i32(c == ah)
y:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = l
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
x:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto y
n:
	au = m.G33
	if h != au {
		goto z
	}
	if l0 != l1 {
		goto A
	}
	return 1
o:
	an = m.G25
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto B
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ge(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
p:
	G = 3
	t = i & G
	H = s & G
	if !(uint32(t) <= uint32(H)) {
		q = -1
		goto d
	}
	if !(uint32(H) <= uint32(t)) {
		q = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(s)>>(uint(I)%32))) * (1 - t)
	if K != 0 {
		q = K
		goto d
	}
	j = J
	goto q
B:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto C
	}
	if base.F64_ge(g, float64(0)) == 0 {
		goto b
	}
	b = n
	goto a
C:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto D
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
E:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto F
	}
	return -1
D:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = n
		goto a
	}
	goto E
F:
	ap = m.G26
	if d == ap {
		goto g
	}
	aq = m.G14
	if d == aq {
		goto g
	}
	ar = m.G5
	if d != ar {
		goto G
	}
g:
	as = m.G26
	o = base.B2i32(d == as)
H:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		b = o
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return o
G:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = at
	goto H
z:
	ay = m.G42
	if h != ay {
		goto I
	}
	if l0 != l1 {
		goto J
	}
	return 1
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G33
	if av != aw {
		goto c
	}
	T = -1
	U = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if U != T {
		goto K
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		b = T
		goto a
	}
K:
	return base.B2i32(U < 1)
I:
	aD = m.G38
	if h != aD {
		goto c
	}
	if l0 != l1 {
		goto L
	}
	return 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G42
	if V == az {
		aA = Fn8824(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G38
	if V != aB {
		goto c
	}
	aC = Fn8825(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G38
	if W == aE {
		aF = Fn8826(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G42
	if W != aG {
		goto c
	}
	aH = Fn8827(m, l0, l1)
	a = m.M
	return aH
m:
	aI = m.G26
	if e == aI {
		goto h
	}
	aJ = m.G14
	if e == aJ {
		goto h
	}
	aK = m.G5
	if e != aK {
		goto M
	}
h:
	aL = m.G26
	p = base.B2i32(e == aL)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = p
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = p
	goto a
M:
	aM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aM
	goto N
k:
	if i&2 != 0 {
		goto O
	}
	Z = k
P:
	q = Z
	goto d
O:
	Z = 0 - k
	goto P
}
func Fn9358(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var as, aj, v, at, ak, au int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+5325 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto u
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	as = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[193])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 92 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[193]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+994404+v<<2+1628))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn9752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G25
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G25
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return base.B2i32(0 < o)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto m
	}
	X = k
n:
	o = X
	goto d
b:
	return 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	ae = m.G27
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G27
	if D != af {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G27
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
x:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
q:
	ap = m.G33
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G33
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto z
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
z:
	return base.B2i32(0 < S)
r:
	ai = m.G25
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto A
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
s:
	E = 3
	s = i & E
	F = r & E
	if !(uint32(s) <= uint32(F)) {
		o = -1
		goto d
	}
	if !(uint32(F) <= uint32(s)) {
		o = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(r)>>(uint(G)%32))) * (1 - s)
	if I != 0 {
		o = I
		goto d
	}
	j = H
	goto t
A:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto B
	}
	if base.F64_lt(g, float64(0)) == 0 {
		goto b
	}
	return 1
B:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
D:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto E
	}
	return -1
C:
	if N == 0 {
		return 1
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto D
E:
	ak = m.G26
	if c == ak {
		goto g
	}
	al = m.G14
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G26
	l = base.B2i32(c == an)
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
F:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ao
	goto G
y:
	at = m.G42
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G42
	if T != au {
		goto I
	}
	av = Fn9753(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G38
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G38
	if U != az {
		goto J
	}
	aA = Fn9755(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn9754(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G42
	if U != aB {
		goto c
	}
	aC = Fn9756(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G26
	if d == aD {
		goto h
	}
	aE = m.G14
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G26
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
m:
	X = 0 - k
	goto n
l:
	aK = m.G26
	if e == aK {
		goto i
	}
	aL = m.G14
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G26
	p = base.B2i32(e == aN)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return p
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aO
	goto N
}
func Fn10330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, e, ao, o, h, A, ap, aq, ar, B, as, at, C, D, p, au int32
	var E, b, r, F, f, av, aw, G, ax, s, H, t, I, u, J, v int32
	var K, L, ay, az, aA, N, O, P, Q, R, S, T, q, U, V, i int32
	var W, X, aB, aC, c, Y, Z, aD, k, aE, aF, w, aG, aH, aI, d int32
	var aJ, aK, aL, aM, aN, x, aa, ab, aO, l, ac, ad, aP, ae, aQ, af int32
	var aR, ag, aS, aT, y, j, n, ah, ai, aj, ak, z, aU, al, g, am int32
	_ = ar
	an = m.G0
	e = an - 16
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ao != 0 {
		am = 0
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
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 99089
	ap = m.G43
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, A+10711, e)
	a = m.M
a:
	z = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == z {
		g = z
		goto b
	}
	al = m.G1
	Fn10334(m)
	a = m.M
	Fn10121(m, al+37302, 972, al+1036)
	a = m.M
	g = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10138(m, l0)
	a = m.M
	am = g
q:
	m.G0 = e + 16
	return am
r:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = m.G11
	if B == as {
		goto s
	}
	at = m.G13
	if B != at {
		goto t
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		D = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	D = 0
u:
	b = h
	r = D
	F = 0
v:
	f = F
w:
	if r != 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av != aw {
		goto y
	}
	if G <= f {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ax+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H < 1073741824 {
		u = s
		J = H
		goto i
	}
	v = s
j:
	S = v
	T = f + 1
z:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	if q == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
A:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	c = m.Env.PyObject_VectorcallMethod(m, aC, e+8, int32(-2147483647), X)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if c == 0 {
		y = b
		goto g
	}
	aD = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[195])))
	aE = m.G5
	if k != aE {
		goto B
	}
	aF = m.G5
	if c != aF {
		goto d
	}
	l = 1
e:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		f = T
		goto w
	}
	aP = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ae {
		goto C
	}
	aQ = m.G26
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae + 1
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = m.G26
	if 1073741823 < af {
		g = aR
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	aS = m.G26
	if ag != 0 {
		g = aS
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aT = m.G26
	g = aT
	goto b
h:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if j == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
g:
	j = 0
	n = y
	goto h
t:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if E == 0 {
		y = p
		goto g
	}
	b = p
	r = E
	F = -1
	goto v
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	P = m.G14
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto b
	}
	R = m.G14
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto b
x:
	K = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		S = K
		T = f
		goto z
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto c
	}
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = Fn10149(m, L, az)
	a = m.M
	if aA == 0 {
		y = b
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	v = u
	goto j
y:
	if G <= f {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		v = t
		goto j
	}
	u = t
	J = I
	goto i
D:
	aO = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aO != 0)
	goto e
d:
	d = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if d == 0 {
		j = c
		n = b
		goto h
	}
	aJ = m.G26
	if d == aJ {
		goto o
	}
	aK = m.G14
	if d == aK {
		goto o
	}
	aL = m.G5
	if d != aL {
		goto E
	}
o:
	aM = m.G26
	x = base.B2i32(d == aM)
F:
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
	if x < 0 {
		j = c
		n = b
		goto h
	}
	l = x
	goto e
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G25
	if w == aG {
		goto d
	}
	aH = m.G27
	if w != aH {
		goto G
	}
	if c != k {
		goto d
	}
	l = 1
	goto e
G:
	aI = m.G33
	if w != aI {
		goto d
	}
	if c != k {
		goto D
	}
	l = 1
	goto e
E:
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	x = aN
	goto F
}
func Fn10516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aa, b, ab, n, o, s, ac, ad, d, h, ae, af, ag, i, t int32
	var c, ah, u, ai, v, aj, ak, j, al, am, an, w, x, ao, ap, y int32
	var z, p, aq, A, ar, B, as, at, au, av, C, aw, D, ax, E, ay int32
	var az, aA, aB, F, aC, G, aD, aE, H, aF, I, aG, aH, f, aI, aJ int32
	var J, k, K, aK, L, aL, N, O, P, Q, R, S, T, q, aM, U int32
	var aN, V, aO, e, W, g, X, Y, Z, l int32
	var aP int64
	_, _ = ag, an
	r = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	ab = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == r {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 107899
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+107279, b)
	a = m.M
a:
	Z = m.G1
	Fn10402(m, Z+86290, 284, Z+2132)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
g:
	z = 0
	p = 286
	if y < z {
		e = p
		goto b
	}
	aq = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[198])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ar)+76))
	if B == 0 {
		goto n
	}
	as = m.G5
	at = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, c, A, as)
	a = m.M
	C = at
o:
	if C < 0 {
		e = p
		goto b
	}
	aw = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[199])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ax)+76))
	if E == 0 {
		goto p
	}
	ay = m.G5
	az = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, c, D, ay)
	a = m.M
	F = az
q:
	if F < 0 {
		e = p
		goto b
	}
	aC = m.G9
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < G {
		goto r
	}
	aD = m.G9
	*(*int32)(unsafe.Add(a, uint32(aD))) = G + 1
r:
	aE = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[200])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if I == 0 {
		goto s
	}
	aG = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	f = aG
t:
	if f == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[201])))
	J = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	k = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		goto h
	}
	aK = m.G9
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = L
	if L != 0 {
		goto h
	}
	aL = m.G9
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if k != 0 {
		goto v
	}
	e = 289
b:
	W = m.G1
	Fn10402(m, W+86290, e, W+2132)
	a = m.M
	g = z
j:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		l = g
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		l = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = g
	goto d
w:
	ao = m.G5
	ap = m.Env.PyObject_SetAttr(m, c, u, ao)
	a = m.M
	y = ap
	goto g
x:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	ah = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[197])))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if v == 0 {
		goto w
	}
	aj = m.G5
	ak = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, u, aj)
	a = m.M
	y = ak
	goto g
e:
	if l2 != 1 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	c = i
	goto c
f:
	ac = m.G1
	ad = Fn10494(m, l3, l1+l2<<2, b+64, b+60, l2, n, ac+87756)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < 0 {
		goto x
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 107899
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+107279, b+32)
	a = m.M
	goto a
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	goto f
n:
	au = m.G5
	av = m.Env.PyObject_SetAttr(m, c, A, au)
	a = m.M
	C = av
	goto o
p:
	aA = m.G5
	aB = m.Env.PyObject_SetAttr(m, c, D, aA)
	a = m.M
	F = aB
	goto q
s:
	aH = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	f = aH
	goto t
u:
	q = 289
	aM = m.G9
	U = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < U {
		e = q
		goto b
	}
	aN = m.G9
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = V
	if V != 0 {
		e = q
		goto b
	}
	aO = m.G9
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	e = q
	goto b
v:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		g = R
		goto j
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	g = T
	goto j
}
func Fn10545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, y, ac, j, z, r, A, s, B, ad, ae, t, C, u, D int32
	var k, af, ag, ah, ai, aj, E, v, w, F, ak, G, H, x, e, f int32
	var al, am, an, ao, I, d, ap, aq, J, K, L, c, g, N, O, P int32
	var Q, R, h, l, S, T, U, V, i, n, ar, as, at, o, W, X int32
	var p, Y, Z, aa, q int32
	var au int64
	_, _ = ah, at
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto i
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto j
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 73803
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29282
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+107279, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aa = m.G1
	Fn10402(m, aa+73740, 504, aa+2132)
	a = m.M
	q = 0
f:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 73803
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29282
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+107279, b+32)
	a = m.M
	goto b
p:
	i = e + 2
	goto a
q:
	i = e + 3
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = m.G33
	if ap != aq {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		c = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
	c = d
k:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
t:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
u:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		h = g
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		h = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		q = h
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		q = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = h
	goto f
l:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
y:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == 0 {
		i = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if am != 0 {
		goto z
	}
	i = e + 1
	goto a
m:
	ai = m.G1
	aj = Fn10494(m, l3, z, b+56, b+72, l2, j, ai+73803)
	a = m.M
	if aj < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ad = m.G1
	ae = Fn10494(m, l3, z, b+56, b+72, l2, j, ad+73803)
	a = m.M
	if ae < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
z:
	an = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if an == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ao == 0 {
		goto q
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto y
	}
	goto d
r:
	K = m.Env.PyObject_Str(m, d)
	a = m.M
	if K != 0 {
		c = K
		goto k
	}
	L = m.G1
	Fn10402(m, L+73740, 510, L+2132)
	a = m.M
	h = 0
	goto g
s:
	P = m.G1
	Fn10402(m, P+73740, 511, P+2132)
	a = m.M
	goto v
}
func Fn10546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, z, aj, s, t, A, u, B, ak, al, C, am, D, an, E int32
	var v, ao, j, ap, aq, ar, k, F, G, l, H, w, x, I, as, J int32
	var at, K, au, e, av, L, N, O, aw, ax, ay, n, P, Q, R, c int32
	var S, o, y, az, aA, T, g, d, h, U, aB, aC, p, V, W, X int32
	var Y, Z, aa, ab, ac, ad, f, q, ae, af, r, ag, ah, i int32
	var aD int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 87756
	av = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	L = e + 7868
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 1 {
		goto t
	}
	N = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	if l2 < 1 {
		goto v
	}
	O = e + 29282
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, e+107279, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	R = m.G1
	Fn10402(m, R+87213, 513, R+2132)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = f
	goto c
d:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		f = ab
		goto g
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	f = ad
	goto g
x:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
m:
	Y = m.G1
	Fn10402(m, Y+87213, X, Y+2132)
	a = m.M
	f = 0
	goto g
a:
	if g == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if p != 0 {
		goto x
	}
	X = 515
	goto m
i:
	S = m.G26
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = base.B2i32(c == S)
	if c == S {
		g = y
		d = o
		h = c
		goto a
	}
	az = m.G14
	if c == az {
		g = y
		d = o
		h = c
		goto a
	}
	aA = m.G5
	if c == aA {
		g = y
		d = o
		h = c
		goto a
	}
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= T {
		g = T
		d = o
		h = c
		goto a
	}
	X = 514
	goto m
j:
	switch l2 + -1 {
	case 0:
		w = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
k:
	ak = m.G1
	al = Fn10494(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+87756)
	a = m.M
	if al < 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C != 0 {
		v = C
		goto A
	}
	am = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < D {
		goto B
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = D + 1
B:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	v = E
A:
	if l2 != 0 {
		c = v
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		c = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 87756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+107279, b+32)
	a = m.M
	goto e
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto k
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		c = w
		goto i
	}
	as = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < J {
		goto F
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = J + 1
F:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = 0
	d = au
	h = K
	goto a
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = l
	goto o
r:
	L = e + 8549
	goto s
t:
	N = 1
	goto u
v:
	O = e + 107899
	goto w
}
func Fn10620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, l, I, aC, C, aD, n, J, K, aE, aF, aG, L, g, aH, N int32
	var aI, O, aJ, aK, d, P, Q, R, S, aL, aM, T, U, V, t, aN int32
	var W, aO, D, u, v, w, X, b, x, o, e, f, aP, aQ, Y, aR int32
	var E, Z, F, aa, G, ab, H, ac, ad, aS, aT, aU, ae, af, ag, ah int32
	var ai, aj, c, p, ak, al, am, aV, aW, aX, an, ao, aY, aZ, y, ap int32
	var aq, ar, as, i, h, j, k, at, au, z, A, B, av, aw, q, r int32
	var ax, s, ay, az, aA int32
	aB = m.G0
	l = aB - 16
	m.G0 = l
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	C = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[208])))
	aD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aC, C, aD)
	a = m.M
	if n == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		g = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	g = n
h:
	aH = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[209])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if O == 0 {
		goto r
	}
	aJ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	d = aJ
s:
	if d != 0 {
		goto t
	}
	P = 0
	i = P
	h = g
	j = P
	k = 66
a:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if j == 0 {
		q = i
		r = k
		goto b
	}
	z = i
	A = j
	B = k
u:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		q = z
		r = B
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	if aw != 0 {
		q = z
		r = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = z
	r = B
b:
	ax = m.G1
	Fn10572(m, ax+27679, r, ax+3392)
	a = m.M
	s = q
	ay = 0
v:
	if s == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	m.G0 = l + 16
	return ay
j:
	q = 0
	r = 66
	goto b
q:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto w
	}
	aE = m.G20
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, K, aF)
	a = m.M
	if aG == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	L = Fn10579(m, C)
	a = m.M
	if L == 0 {
		goto j
	}
	g = L
	goto h
r:
	aK = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	d = aK
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = m.G11
	if S == aL {
		goto x
	}
	aM = m.G13
	if S != aM {
		goto y
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T <= 1073741823 {
		goto z
	}
	b = d
	x = 0
	o = 0
f:
	e = x
	f = 0
c:
	if o != 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = m.G11
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP != aQ {
		goto B
	}
	if Y <= e {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(aR+e<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z < 1073741824 {
		G = E
		ab = Z
		goto l
	}
	H = E
m:
	c = H
	p = e + 1
C:
	if f == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	am = 0
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[210])))
	aX = m.Env.PyObject_HasAttrWithError(m, c, aW)
	a = m.M
	switch aX + 1 {
	case 0:
		i = c
		h = b
		j = am
		k = 67
		goto a
	case 1:
		e = p
		f = c
		goto c
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
D:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ao
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	y = m.Env.PyObject_VectorcallMethod(m, aZ, l+8, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if y != 0 {
		goto E
	}
	i = c
	h = b
	j = am
	k = 68
	goto a
o:
	if 1073741823 < D {
		b = u
		x = v
		o = w
		goto f
	}
	X = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		b = u
		x = v
		o = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = u
	x = v
	o = w
	goto f
y:
	t = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if t != 0 {
		goto F
	}
	z = 0
	A = d
	B = 66
	goto u
z:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	V = 0
	D = U
	u = d
	v = V
	w = V
	goto o
F:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	if W == 0 {
		i = 0
		h = t
		j = d
		k = 66
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	D = aO
	u = t
	v = -1
	w = W
	goto o
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		aj = ag
		goto G
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	aj = ai
G:
	s = f
	ay = aj
	goto v
A:
	ac = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ac != 0 {
		c = ac
		p = e
		goto C
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto d
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn10619(m, ad, aT)
	a = m.M
	if aU != 0 {
		goto H
	}
	i = f
	h = b
	j = 0
	k = 66
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
	H = G
	goto m
B:
	if Y <= e {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		H = F
		goto m
	}
	G = F
	ab = aa
	goto l
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
E:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		e = p
		f = c
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		e = p
		f = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = p
	f = c
	goto c
}
func Fn10787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81436
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+107279, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn10711(m, aa+81409, 241, aa+3015)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 81436
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+107279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn10767(m, l3, C, b+64, b+80, l2, g, ah+81436)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn10767(m, l3, C, b+64, b+80, l2, g, ac+81436)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn11131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, s, t, x, u, af, ag, i, o, ah, ai, aj, p int32
	var y, e, z, ak, v, al, l, A, q, am, an, ao, B, C, D, ap int32
	var aq, ar, E, f, as, F, at, G, au, av, c, H, I, aw, ax, ay int32
	var az, aA, J, K, aB, L, d, aC, N, aD, O, aE, aF, P, aG, aH int32
	var aI, Q, r, R, S, T, U, V, W, X, aJ, Y, g, h, Z, aK int32
	var j, k, aa, ab, ac, n int32
	var aL int64
	_, _ = aj, ao
	w = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ae = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == w {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 97698
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+107279, b)
	a = m.M
b:
	ac = m.G1
	Fn10833(m, ac+97655, 738, ac+3421)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	if j == 0 {
		n = k
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		n = k
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = k
	goto c
a:
	Fn10790(m, h)
	a = m.M
	Fn10790(m, g)
	a = m.M
	Z = m.G1
	Fn10833(m, Z+97655, 738, Z+3421)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = aK
	k = 0
	goto d
i:
	Y = 0
	g = Y
	h = Y
	goto a
e:
	as = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[216])))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if G == 0 {
		goto p
	}
	au = m.T0[G].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	c = au
q:
	if c != 0 {
		goto r
	}
	g = 0
	h = f
	goto a
s:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto t
	}
	ap = m.G20
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, D, aq)
	a = m.M
	if ar == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	E = Fn10840(m, v)
	a = m.M
	if E == 0 {
		goto i
	}
	f = E
	goto e
u:
	if i == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[214])))
	v = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, ak, v, al)
	a = m.M
	if l == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		f = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
	f = l
	goto e
g:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	e = p
	goto f
h:
	u = 0
	af = m.G1
	ag = Fn11022(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, af+97698, u)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < u {
		goto u
	}
	if l2 != 0 {
		e = i
		goto f
	}
	if i != 0 {
		e = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 97698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, o+107279, b+32)
	a = m.M
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
p:
	av = m.Env.PyObject_GetAttr(m, f, F)
	a = m.M
	c = av
	goto q
r:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aw = m.G1
	ax = m.G5
	ay = m.G16
	if e != ax {
		goto x
	}
	V = aw + 67955
	W = 0
	X = ay
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, aJ, V)
	a = m.M
	g = c
	h = W
	goto a
x:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G9
	if az != aA {
		goto z
	}
	J = m.Env.PyDict_Copy(m, e)
	a = m.M
	if J != 0 {
		d = J
		goto k
	}
	g = c
	h = 0
	goto a
k:
	aC = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[217])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	if O == 0 {
		goto A
	}
	aE = m.G1
	aF = m.Env.Py_EnterRecursiveCall(m, aE+14230)
	a = m.M
	if aF != 0 {
		g = c
		h = d
		goto a
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		r = P
		goto l
	}
	aG = m.G1
	aH = m.G24
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI != 0 {
		g = c
		h = d
		goto a
	}
	V = aG + 53532
	W = d
	X = aH
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	aB = m.G9
	L = Fn10825(m, aB, b+60, -2147483647, K)
	a = m.M
	if L != 0 {
		d = L
		goto k
	}
	g = c
	h = 0
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		j = e
		k = r
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		j = e
		k = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
	k = r
	goto d
A:
	Q = m.Env.PyObject_Call(m, c, N, d)
	a = m.M
	if Q == 0 {
		g = c
		h = d
		goto a
	}
	r = Q
	goto l
}
func Fn11133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, q, r, x, s, af, ag, e, l, ah, ai, aj, n int32
	var y, o, t, ak, al, c, z, A, am, u, an, g, B, p, ao, ap int32
	var aq, C, D, E, ar, as, at, F, d, au, G, av, H, aw, ax, f int32
	var I, J, K, ay, az, L, N, O, P, Q, R, S, h, T, v, U int32
	var V, W, X, Y, Z, aA, i, j, aa, ab, ac, k int32
	var aB int64
	_, _ = aj, aq
	w = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ae = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == w {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 57578
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+107279, b)
	a = m.M
a:
	ac = m.G1
	Fn10833(m, ac+57551, 782, ac+3421)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
i:
	if j == 0 {
		k = i
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		k = i
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
	goto c
b:
	Z = m.G1
	Fn10833(m, Z+57551, 791, Z+3421)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = 0
	j = aA
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto d
	}
	v = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		V = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto d
	}
	V = U
r:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if h == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	h = 0
	goto j
e:
	au = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[221])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if H == 0 {
		goto s
	}
	aw = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	f = aw
t:
	if f == 0 {
		h = d
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	K = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483645), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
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
	if L != 0 {
		i = L
		j = o
		goto i
	}
	goto b
u:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto v
	}
	ar = m.G20
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_GivenExceptionMatches(m, E, as)
	a = m.M
	if at == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	F = Fn10840(m, u)
	a = m.M
	if F == 0 {
		goto k
	}
	d = F
	goto e
w:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[219])))
	c = Fn10825(m, al, b+68, -2147483647, t)
	a = m.M
	if c == t {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
x:
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[220])))
	an = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, am, u, an)
	a = m.M
	if g == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	o = n
	goto f
h:
	s = 0
	af = m.G1
	ag = Fn11022(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, af+57578, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag < s {
		goto w
	}
	if l2 != 0 {
		o = e
		goto f
	}
	if e != 0 {
		o = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 57578
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107899
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+107279, b+32)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto h
s:
	ax = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	f = ax
	goto t
}
func Fn11739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+107279, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn11690(m, aa+13509, 29, aa+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 13583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+107279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn11730(m, l3, C, b+64, b+80, l2, g, ah+13583)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn11730(m, l3, C, b+64, b+80, l2, g, ac+13583)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn11741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53524
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29282
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+107279, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn11690(m, aa+53483, 38, aa+3087)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 53524
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29282
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+107279, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn11730(m, l3, C, b+64, b+80, l2, g, ah+53524)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn11730(m, l3, C, b+64, b+80, l2, g, ac+53524)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn12218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, af, b, ag, v, w, y, ah, ai, g, o, aj, ak, al, p, z int32
	var d, am, A, an, B, ao, q, ap, aq, ar, C, D, as, h, i, at int32
	var r, au, av, aw, E, c, F, G, ax, H, ay, I, az, aA, e, aB int32
	var s, aC, aD, aE, J, f, K, L, aF, aG, N, aH, aI, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, j, k, l, aa, ab, t, u int32
	var ac, ad, ae, n int32
	var aJ int64
	_, _ = al, ar
	x = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == x {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 55298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+107279, b)
	a = m.M
a:
	ae = m.G1
	Fn11890(m, ae+55201, 763, ae+1278)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
g:
	i = 0
	if h == i {
		j = i
		k = i
		l = i
		goto c
	}
	at = m.G1
	r = m.Env.PyObject_Str(m, h)
	a = m.M
	if r == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[227])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = m.G33
	if av == aw {
		c = r
		goto p
	}
	E = Fn12077(m, r, au)
	a = m.M
	if E == 0 {
		goto h
	}
	c = E
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ax = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[228])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if I == 0 {
		goto q
	}
	az = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	e = az
r:
	if e != 0 {
		goto s
	}
	U = 0
t:
	j = U
	k = c
	l = 0
c:
	Fn11849(m, l)
	a = m.M
	Fn11849(m, k)
	a = m.M
	Fn11849(m, j)
	a = m.M
	aa = m.G1
	Fn11890(m, aa+55201, 765, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		n = i
		goto b
	}
	t = ab
	u = i
u:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		n = u
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		n = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = u
	goto b
v:
	as = m.Env.PyObject_GetAttr(m, d, A)
	a = m.M
	h = as
	goto g
w:
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto v
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	h = ao
	goto g
e:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	d = p
	goto d
f:
	ah = m.G1
	ai = Fn12076(m, l3, l1+l2<<2, b+64, b+60, l2, v, ah+55298)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 55298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+107279, b+32)
	a = m.M
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto f
h:
	Z = 0
	j = Z
	k = Z
	l = h
	goto c
q:
	aA = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	e = aA
	goto r
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	t = d
	u = T
	goto u
s:
	aB = m.G1
	s = m.Env.PyObject_Str(m, e)
	a = m.M
	if s == 0 {
		j = 0
		k = c
		l = e
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[227])))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = m.G33
	if aD == aE {
		f = s
		goto l
	}
	J = Fn12077(m, s, aC)
	a = m.M
	if J != 0 {
		f = J
		goto l
	}
	j = 0
	k = c
	l = e
	goto c
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = 25
	Q = 31
	R = 2
	S = 7
	T = Fn12120(m, b+64, 3, aH+aI+1, O<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(O)>>(uint(R)%32))&S|(N<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(N)>>(uint(R)%32))&S))
	a = m.M
	if T != 0 {
		goto z
	}
	U = f
	goto t
}
func Fn12219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, af, b, ag, v, w, y, ah, ai, g, o, aj, ak, al, p, z int32
	var d, am, A, an, B, ao, q, ap, aq, ar, C, D, as, h, i, at int32
	var r, au, av, aw, E, c, F, G, ax, H, ay, I, az, aA, e, aB int32
	var s, aC, aD, aE, J, f, K, L, aF, aG, N, aH, aI, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, j, k, l, aa, ab, t, u int32
	var ac, ad, ae, n int32
	var aJ int64
	_, _ = al, ar
	x = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == x {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 55055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+107279, b)
	a = m.M
a:
	ae = m.G1
	Fn11890(m, ae+54956, 767, ae+1278)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
g:
	i = 0
	if h == i {
		j = i
		k = i
		l = i
		goto c
	}
	at = m.G1
	r = m.Env.PyObject_Str(m, h)
	a = m.M
	if r == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[227])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = m.G33
	if av == aw {
		c = r
		goto p
	}
	E = Fn12077(m, r, au)
	a = m.M
	if E == 0 {
		goto h
	}
	c = E
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ax = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[230])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if I == 0 {
		goto q
	}
	az = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	e = az
r:
	if e != 0 {
		goto s
	}
	U = 0
t:
	j = U
	k = c
	l = 0
c:
	Fn11849(m, l)
	a = m.M
	Fn11849(m, k)
	a = m.M
	Fn11849(m, j)
	a = m.M
	aa = m.G1
	Fn11890(m, aa+54956, 769, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		n = i
		goto b
	}
	t = ab
	u = i
u:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		n = u
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		n = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = u
	goto b
v:
	as = m.Env.PyObject_GetAttr(m, d, A)
	a = m.M
	h = as
	goto g
w:
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto v
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	h = ao
	goto g
e:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	d = p
	goto d
f:
	ah = m.G1
	ai = Fn12076(m, l3, l1+l2<<2, b+64, b+60, l2, v, ah+55055)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 55055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+107279, b+32)
	a = m.M
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto f
h:
	Z = 0
	j = Z
	k = Z
	l = h
	goto c
q:
	aA = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	e = aA
	goto r
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	t = d
	u = T
	goto u
s:
	aB = m.G1
	s = m.Env.PyObject_Str(m, e)
	a = m.M
	if s == 0 {
		j = 0
		k = c
		l = e
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[227])))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = m.G33
	if aD == aE {
		f = s
		goto l
	}
	J = Fn12077(m, s, aC)
	a = m.M
	if J != 0 {
		f = J
		goto l
	}
	j = 0
	k = c
	l = e
	goto c
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = 25
	Q = 31
	R = 2
	S = 7
	T = Fn12120(m, b+64, 3, aH+aI+1, O<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(O)>>(uint(R)%32))&S|(N<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(N)>>(uint(R)%32))&S))
	a = m.M
	if T != 0 {
		goto z
	}
	U = f
	goto t
}
func Fn12230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 8651
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+107279, b)
	a = m.M
b:
	ae = m.G1
	Fn11890(m, ae+8628, 1015, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 1024
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[231])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11849(m, x)
	a = m.M
	Fn11849(m, y)
	a = m.M
	aa = m.G1
	Fn11890(m, aa+8628, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+8651)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 8651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+107279, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[232])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 1025
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[231])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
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
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 77520
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+107279, b)
	a = m.M
b:
	ae = m.G1
	Fn11890(m, ae+77497, 1047, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 1056
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[233])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11849(m, x)
	a = m.M
	Fn11849(m, y)
	a = m.M
	aa = m.G1
	Fn11890(m, aa+77497, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+77520)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 77520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+107279, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[232])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 1057
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[233])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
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
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 54697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+107279, b)
	a = m.M
b:
	ae = m.G1
	Fn11890(m, ae+54674, 1059, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 1067
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[234])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11849(m, x)
	a = m.M
	Fn11849(m, y)
	a = m.M
	aa = m.G1
	Fn11890(m, aa+54674, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+54697)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+107279, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[232])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 1068
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[234])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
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
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, l, au, g, n, A, av, aw, ax, B, ay, az, C, D, o, aA int32
	var E, b, s, F, e, aB, aC, G, aD, t, H, u, I, J, v, w int32
	var K, L, aE, aF, aG, N, O, P, Q, R, x, S, p, T, U, aH int32
	var q, aI, V, aJ, W, aK, aL, h, X, y, aM, Y, Z, aa, aN, r int32
	var aO, ab, aP, ac, aQ, aR, i, ad, aS, ae, af, ag, aT, ah, aU, ai int32
	var aV, aj, aW, aX, ak, al, aY, aZ, a0, am, c, f, d, an, ao, ap int32
	var aq, j, z, a1, ar, k, as int32
	_, _ = ax, a0
	at = m.G0
	l = at - 32
	m.G0 = l
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if au != 0 {
		as = 0
		goto o
	}
	if l2 != 0 {
		goto p
	}
	j = 1079
a:
	z = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == z {
		k = z
		goto b
	}
	ar = m.G1
	Fn12098(m)
	a = m.M
	Fn11890(m, ar+37302, j, ar+1278)
	a = m.M
	k = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11901(m, l0)
	a = m.M
	as = k
o:
	m.G0 = l + 32
	return as
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if n == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = A + 99089
		av = m.G43
		aw = *(*int32)(unsafe.Add(a, uint32(av)))
		ax = m.Env.PyErr_Format(m, aw, A+10711, l)
		a = m.M
		j = 1081
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = m.G11
	if B == ay {
		goto q
	}
	az = m.G13
	if B != az {
		goto r
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		D = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	D = 0
s:
	b = n
	s = D
	F = 0
t:
	e = F
f:
	if s != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aB != aC {
		goto v
	}
	if G <= e {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aD+e<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		J = H
		v = t
		goto g
	}
	w = t
h:
	x = e + 1
	S = w
w:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	if p == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if q != 0 {
		goto x
	}
	ak = 1079
y:
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = al + 59937
	aY = m.G17
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, al+68239, l+16)
	a = m.M
	c = ak
	f = b
	d = 0
c:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if d == 0 {
		j = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		j = c
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		j = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = c
	goto a
j:
	c = 1081
	f = am
	d = 0
	goto c
r:
	o = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if o == 0 {
		j = 1081
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if E == 0 {
		am = o
		goto j
	}
	b = o
	s = E
	F = -1
	goto t
k:
	aT = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ah {
		goto z
	}
	aU = m.G26
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah + 1
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = m.G26
	if 1073741823 < ai {
		k = aV
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	aW = m.G26
	if aj != 0 {
		k = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aX = m.G26
	k = aX
	goto b
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	P = m.G14
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		k = P
		goto b
	}
	R = m.G14
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	k = R
	goto b
u:
	K = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		x = e
		S = K
		goto w
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto d
	}
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = Fn11913(m, L, aF)
	a = m.M
	if aG == 0 {
		am = b
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	w = v
	goto h
v:
	if G <= e {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		w = u
		goto h
	}
	J = I
	v = u
	goto g
x:
	aI = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[226])))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if W == 0 {
		goto A
	}
	aK = m.T0[W].(func(*base.Module, int32, int32) int32)(m, q, V)
	a = m.M
	h = aK
B:
	X = 1079
	y = 0
	if h == y {
		c = X
		f = b
		d = y
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = m.Env.PySequence_Contains(m, aM, h)
	a = m.M
	if 0 <= Y {
		goto C
	}
	c = X
	f = b
	d = h
	goto c
A:
	aL = m.Env.PyObject_GetAttr(m, q, V)
	a = m.M
	h = aL
	goto B
C:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if Y != 1 {
		e = x
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if r == 0 {
		ak = 1080
		goto y
	}
	aO = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[232])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ac == 0 {
		goto D
	}
	aQ = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, r, ab)
	a = m.M
	i = aQ
E:
	ad = 1080
	if i == 0 {
		c = ad
		f = b
		d = y
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = m.Env.PySequence_Contains(m, aS, i)
	a = m.M
	if 0 <= ae {
		goto F
	}
	c = ad
	f = b
	d = i
	goto c
D:
	aR = m.Env.PyObject_GetAttr(m, r, ab)
	a = m.M
	i = aR
	goto E
F:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae != 1 {
		e = x
		goto f
	}
	goto k
	goto k
}
func Fn12245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, f, ar, z, g, h, A, as, at, au, B, av, aw, C, D, E int32
	var n, s, F, G, ax, H, b, o, t, i, ay, az, I, aA, u, J int32
	var v, K, L, w, x, N, O, aB, aC, aD, P, Q, R, S, T, U int32
	var V, p, W, X, aE, q, Y, aF, aG, aH, aI, Z, aJ, aa, aK, aL int32
	var j, y, aM, ab, ac, ad, aN, r, ae, aO, aP, aQ, aR, af, aS, ag int32
	var aT, aU, k, ah, aV, ai, aj, ak, aW, al, aX, am, aY, an, aZ, a0 int32
	var c, d, e, a1, ao, l, ap int32
	_, _, _ = au, aH, aQ
	aq = m.G0
	f = aq - 48
	m.G0 = f
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ar != 0 {
		ap = 0
		goto m
	}
	z = 0
	if l2 != 0 {
		goto n
	}
	s = 1082
g:
	F = 0
	c = s
	d = F
	e = F
a:
	Fn11849(m, d)
	a = m.M
	Fn11849(m, e)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == 0 {
		l = z
		goto b
	}
	ao = m.G1
	Fn12098(m)
	a = m.M
	Fn11890(m, ao+37302, c, ao+1278)
	a = m.M
	l = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11901(m, l0)
	a = m.M
	ap = l
m:
	m.G0 = f + 48
	return ap
d:
	i = t
o:
	if o != 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = m.G11
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay != az {
		goto q
	}
	if I <= i {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aA+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J < 1073741824 {
		L = J
		w = u
		goto h
	}
	x = u
i:
	U = i + 1
	V = x
r:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = V
	if p == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if q != 0 {
		goto s
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y + 59937
	aF = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, Y+68239, f+16)
	a = m.M
	c = 1082
	d = b
	e = 0
	goto a
t:
	G = 0
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if H == G {
		c = E
		d = n
		e = G
		goto a
	}
	b = n
	o = H
	t = -1
	goto d
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(f))) = A + 99089
		as = m.G43
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		au = m.Env.PyErr_Format(m, at, A+10711, f)
		a = m.M
		s = 1084
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = m.G11
	if B == av {
		goto u
	}
	aw = m.G13
	if B != aw {
		goto v
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C <= 1073741823 {
		goto w
	}
	b = h
	o = 0
	t = 0
	goto d
v:
	E = 1084
	n = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if n != 0 {
		goto t
	}
	s = E
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	D = 0
	b = h
	o = D
	t = D
	goto d
x:
	aW = m.G14
	al = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < al {
		goto y
	}
	aX = m.G14
	*(*int32)(unsafe.Add(a, uint32(aX))) = al + 1
y:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = m.G14
	if 1073741823 < am {
		l = aY
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	aZ = m.G14
	if an != 0 {
		l = aZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a0 = m.G14
	l = a0
	goto b
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	R = m.G26
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		l = R
		goto b
	}
	T = m.G26
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	l = T
	goto b
p:
	N = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if N != 0 {
		U = i
		V = N
		goto r
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto c
	}
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = Fn11913(m, O, aC)
	a = m.M
	if aD != 0 {
		goto z
	}
	c = 1084
	d = b
	e = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
	x = w
	goto i
q:
	if I <= i {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		x = v
		goto i
	}
	L = K
	w = v
	goto h
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
s:
	aI = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[226])))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if aa == 0 {
		goto A
	}
	aK = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, q, Z)
	a = m.M
	j = aK
B:
	y = 0
	if j != 0 {
		goto C
	}
	c = 1082
	d = b
	e = y
	goto a
A:
	aL = m.Env.PyObject_GetAttr(m, q, Z)
	a = m.M
	j = aL
	goto B
C:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = m.Env.PySequence_Contains(m, aM, j)
	a = m.M
	if !(0 <= ab) {
		c = 1082
		d = b
		e = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if ab != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if r != 0 {
		goto D
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae + 59937
	aO = m.G17
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, ae+68239, f+32)
	a = m.M
	c = 1083
	d = b
	e = y
	goto a
f:
	goto x
D:
	aR = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[232])))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ag == 0 {
		goto E
	}
	aT = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, r, af)
	a = m.M
	k = aT
F:
	ah = 1083
	if k == 0 {
		c = ah
		d = b
		e = y
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = m.Env.PySequence_Contains(m, aV, k)
	a = m.M
	if 0 <= ai {
		goto G
	}
	c = ah
	d = b
	e = k
	goto a
E:
	aU = m.Env.PyObject_GetAttr(m, r, af)
	a = m.M
	k = aU
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if ai == 0 {
		i = U
		goto o
	}
	goto f
	goto f
}
func Fn12247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 79122
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+107279, b)
	a = m.M
b:
	ae = m.G1
	Fn11890(m, ae+79021, 1098, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 1107
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[235])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11849(m, x)
	a = m.M
	Fn11849(m, y)
	a = m.M
	aa = m.G1
	Fn11890(m, aa+79021, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+79122)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 79122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+107279, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[232])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 1108
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[235])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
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
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+107279, b)
	a = m.M
b:
	ae = m.G1
	Fn11890(m, ae+56209, 1110, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 1119
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[236])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11849(m, x)
	a = m.M
	Fn11849(m, y)
	a = m.M
	aa = m.G1
	Fn11890(m, aa+56209, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+56268)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 56268
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+107279, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[232])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 1120
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[236])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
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
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ak, b, al, s, t, G, am, an, f, j, ao, ap, aq, k, H int32
	var d, ar, as, I, l, at, au, av, J, K, u, L, h, v, aw, ax int32
	var c, N, O, w, P, ay, Q, az, aA, aB, aC, R, S, aD, x, T int32
	var U, V, W, aE, aF, aG, aH, e, X, Y, aI, aJ, Z, aa, ab, aK int32
	var aL, ac, n, ad, ae, y, z, A, B, o, C, D, af, E, p, q int32
	var ag, ah, g, r, ai, aj, i int32
	var aM int64
	_, _, _ = aq, av, aC
	F = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	al = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	if l3 == F {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 41169
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 107899
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+107279, b+16)
	a = m.M
a:
	L = m.G1
	Fn11890(m, L+41151, 1254, L+1278)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		i = g
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		i = g
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = g
	goto b
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		g = q
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		g = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = q
	goto c
d:
	Fn11849(m, C)
	a = m.M
	Fn11849(m, B)
	a = m.M
	af = m.G1
	Fn11890(m, af+41151, D, af+1278)
	a = m.M
	E = 0
	if o == E {
		g = E
		goto c
	}
	p = o
	q = E
	goto i
e:
	B = y
	o = 0
	C = z
	D = A
	goto d
s:
	aD = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[238])))
	T = m.G11
	U = *(*int32)(unsafe.Add(a, uint32(T)+52))
	V = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if V == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if W == 0 {
		goto j
	}
	aE = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = aE
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	if e == 0 {
		y = c
		z = w
		A = v
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[237])))
	Z = m.Env.PyUnicode_Join(m, aJ, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = 1261
	ab = 0
	if Z != 0 {
		goto t
	}
	B = ab
	o = e
	C = 0
	D = aa
	goto d
m:
	y = 0
	z = R
	A = S
	goto e
n:
	v = 1260
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[237])))
	c = m.Env.PyUnicode_Split(m, h, ax, int32(-1))
	a = m.M
	if c == 0 {
		R = h
		S = v
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G11
	if P == ay {
		goto s
	}
	Q = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 8167
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = m.G16
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, Q+29047, b)
	a = m.M
	y = c
	z = w
	A = v
	goto e
u:
	u = m.Env.PyObject_Str(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	if u != 0 {
		h = u
		goto n
	}
	R = 0
	S = 1260
	goto m
v:
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = m.G33
	if ar != as {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = d
	goto n
g:
	if l2 != 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	d = k
	goto f
h:
	am = m.G1
	an = Fn12076(m, l3, l1+l2<<2, b+80, b+92, l2, s, am+41169)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an < 0 {
		goto v
	}
	if l2 != 0 {
		d = f
		goto f
	}
	if f != 0 {
		d = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 41169
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 107899
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+107279, b+48)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	goto h
j:
	if U == 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aF != 0 {
		aG = Fn12251(m, c, x)
		a = m.M
		e = aG
		goto k
	}
z:
	aH = Fn12252(m, c, x)
	a = m.M
	e = aH
	goto k
t:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[239])))
	ac = Fn12078(m, b+80, aL)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		B = ab
		o = e
		C = n
		D = aa
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	p = e
	q = ac
	goto i
}
func Fn12342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 54769
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107899
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+107279, b)
	a = m.M
b:
	ae = m.G1
	Fn11890(m, ae+54747, 2358, ae+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 2370
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[240])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn11849(m, x)
	a = m.M
	Fn11849(m, y)
	a = m.M
	aa = m.G1
	Fn11890(m, aa+54747, z, aa+1278)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn12076(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+54769)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54769
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107899
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+107279, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G26
	if c == ax {
		goto l
	}
	ay = m.G14
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G26
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[232])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 2371
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[240])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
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
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn12580(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, p, q, aq, r, s, c, t, u, ar, v, w, d, x, y, as int32
	var z, A, e, B, C, at, D, E, f, F, G, au, H, I, g, J int32
	var K, av, L, N, h, O, P, aw, Q, R, i, S, T, ax, U, V int32
	var j, W, X, ay, Y, Z, k, aa, ab, az, ac, ad, l, ae, af, aA int32
	var ag, ah, n, ai, aj, aB, ak, al, o, am, an, aC, ao, ap int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
	} else {
		aq = m.G5
		*(*int32)(unsafe.Add(a, uint32(aq))) = q + 1
	}
	if b == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
	} else {
		ar = m.G5
		*(*int32)(unsafe.Add(a, uint32(ar))) = u + 1
	}
	if c == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
	} else {
		as = m.G5
		*(*int32)(unsafe.Add(a, uint32(as))) = y + 1
	}
	if d == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
	} else {
		at = m.G5
		*(*int32)(unsafe.Add(a, uint32(at))) = C + 1
	}
	if e == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
	} else {
		au = m.G5
		*(*int32)(unsafe.Add(a, uint32(au))) = G + 1
	}
	if f == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = I
			if I != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		av = m.G5
		*(*int32)(unsafe.Add(a, uint32(av))) = K + 1
	}
	if g == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		aw = m.G5
		*(*int32)(unsafe.Add(a, uint32(aw))) = P + 1
	}
	if h == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		ax = m.G5
		*(*int32)(unsafe.Add(a, uint32(ax))) = T + 1
	}
	if i == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		ay = m.G5
		*(*int32)(unsafe.Add(a, uint32(ay))) = X + 1
	}
	if j == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		az = m.G5
		*(*int32)(unsafe.Add(a, uint32(az))) = ab + 1
	}
	if k == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		aA = m.G5
		*(*int32)(unsafe.Add(a, uint32(aA))) = af + 1
	}
	if l == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		aB = m.G5
		*(*int32)(unsafe.Add(a, uint32(aB))) = aj + 1
	}
	if n == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		aC = m.G5
		*(*int32)(unsafe.Add(a, uint32(aC))) = an + 1
	}
	if o == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	return 0
}
