//go:build !arm64 && !amd64

package p135

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p134"
	"unsafe"
)

func Fn304(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, E, j, F, r, G, s, H, t, I, u, ae, af, v int32
	var J, w, K, x, L, k, ag, ah, ai, y, aj, ak, N, O, z, A int32
	var al, B, C, c, d, am, an, ao, ap, P, e, f, g, l, Q, R int32
	var S, T, U, V, h, n, aq, ar, as, o, W, X, p, Y, Z, q int32
	var aa, ab, ac, i int32
	var at, au int64
	_, _ = ai, as
	D = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == D {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68367
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+106450, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn277(m, ac+68353, 482, ac+2009)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 68367
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29262
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+106450, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + A
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn464(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = l
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto t
	}
	z = b + 80 + l2<<2
	A = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		goto s
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto u
	}
	C = l2 + B
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + C<<2
	d = C
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		h = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	y = 0
	aj = m.G1
	ak = Fn411(m, l3, F, b+64, y, b+80, l2, j, aj+68367, y)
	a = m.M
	if ak < y {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ae = m.G1
	af = Fn411(m, l3, F, b+64, u, b+80, l2, j, ae+68367, u)
	a = m.M
	if af < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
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
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto v
	}
	goto b
	goto b
}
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
	aI = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 44831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+106450, b)
	a = m.M
a:
	P = m.G1
	Fn619(m, P+44810, 89, P+2155)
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
	Fn619(m, aa+44810, 90, aa+2155)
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
	Fn619(m, T+35437, 90, T+2155)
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
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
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
	m.Env.PyErr_SetString(m, aC, aA+57949)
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
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	if F < 1 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if am != 16 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = H
	j = *(*int32)(unsafe.Add(a, uint32(G+908964+H<<2)+736))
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
	ai = Fn705(m, l3, l1+l2<<2, b+64, b+76, l2, u, ah+44831)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 44831
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+106450, b+32)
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+106450, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+60856, 149, Q+2244)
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
	Fn780(m, ab+60856, 151, ab+2244)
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
	Fn780(m, U+35948, 151, U+2244)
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
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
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
	m.Env.PyErr_SetString(m, aD, aB+57949)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[13])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[13]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+909828+I<<2)+uint32(_consts[20])))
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
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+61349, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 61349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106450, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19])))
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+106450, b)
	a = m.M
a:
	Q = m.G1
	Fn780(m, Q+61169, 280, Q+2244)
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
	Fn780(m, ab+61169, 282, ab+2244)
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
	Fn780(m, U+35999, 282, U+2244)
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
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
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
	m.Env.PyErr_SetString(m, aD, aB+57949)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+909828+I<<2)+uint32(_consts[25])))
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
	aj = Fn927(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, ai+61349, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 61349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106450, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19])))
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[11])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, r+106450, b)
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
	Fn780(m, U+34015, 305, U+2244)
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
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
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
	m.Env.PyErr_SetString(m, aD, aB+57949)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26])))
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[27])))
	if G < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if an != 16 {
		goto l
	}
	H = m.G1
	I = G + -1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27]))) = I
	j = *(*int32)(unsafe.Add(a, uint32(H+909828+I<<2)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+106450, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[19])))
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
func Fn1311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 92333
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn1193(m, ab+92041, 561, ab+2429)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 92333
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106450, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[33])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn1234(m, l3, z, b+56, b+72, l2, l, aj+92333)
	a = m.M
	if ak < 0 {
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
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ae = m.G1
	af = Fn1234(m, l3, z, b+56, b+72, l2, l, ae+92333)
	a = m.M
	if af < 0 {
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn1179(m, c)
	a = m.M
	S = m.G1
	Fn1193(m, S+92041, 563, S+2429)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn1275(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn1276(m, c, d)
	a = m.M
	i = ax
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
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29262
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+106450, b)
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
	Fn1332(m, ac+63988, 247, ac+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 64059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29262
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+106450, b+32)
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
	Fn1332(m, P+63988, 252, P+2799)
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
	ak = Fn1408(m, l3, E, b+64, w, b+80, l2, f, aj+64059, w)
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
	af = Fn1408(m, l3, E, b+64, s, b+80, l2, f, ae+64059, s)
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
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 63925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29262
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+106450, b)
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
	Fn1332(m, ac+63854, 254, ac+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 63925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29262
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+106450, b+32)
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
	Fn1332(m, P+63854, 263, P+2799)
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
	ak = Fn1408(m, l3, E, b+64, w, b+80, l2, f, aj+63925, w)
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
	af = Fn1408(m, l3, E, b+64, s, b+80, l2, f, ae+63925, s)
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
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29262
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+106450, b)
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
	Fn1332(m, ac+75559, 265, ac+2799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 75733
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29262
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+106450, b+32)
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
	Fn1332(m, P+75559, 275, P+2799)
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
	ak = Fn1408(m, l3, E, b+64, w, b+80, l2, f, aj+75733, w)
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
	af = Fn1408(m, l3, E, b+64, s, b+80, l2, f, ae+75733, s)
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
	av = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29262
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, g+106450, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 29262
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+106450, b+32)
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
func Fn1755(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, T, U, z, V, W, X, Y, p, A, Z, aa, q, B, r, ab int32
	var c, ac, ad, ae, af, ag, j, C, D, ah, ai, aj, E, ak, al, k int32
	var s, F, G, H, I, J, g, l, t, am, an, ao, u, ap, v, aq int32
	var K, ar, w, L, x, as, d, at, au, av, aw, ax, n, N, O, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, P, aI, aJ, aK, aL, aM, aN int32
	var aO, Q, aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, o, R, S int32
	var b, aZ, a0, a1, y int32
	var a2, a3, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = m.G25
	if f != T {
		goto h
	}
	U = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = m.G25
	if z != V {
		goto i
	}
	W = m.G5
	a2 = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	a3 = *(*float64)(unsafe.Add(a, uint32(W)+8))
	if base.F64_eq(a2, a3) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(y != 0)
b:
	return 0
j:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	y = a0 - a1
	goto d
a:
	return b
c:
	aT = m.G5
	e = m.Env.PyObject_RichCompare(m, l0, aT, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	ah = m.G27
	if f != ah {
		goto l
	}
	ai = m.G5
	if l0 == ai {
		goto b
	}
	aj = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = m.G27
	if E != ak {
		goto m
	}
	al = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if k != s {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	X = m.G27
	if z != X {
		goto c
	}
	Y = m.G5
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if 15 < uint32(p) {
		goto q
	}
	A = 1
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(aa*(A-p&3))) != 0 {
		goto b
	}
	b = A
	goto a
q:
	q = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = q
		goto a
	}
	B = p & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	r = 1
	if uint32(r) < uint32(B) {
		b = r
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = r
		goto a
	}
s:
	ab = m.G5
	c = m.Env.PyObject_RichCompare(m, l0, ab, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if B == 0 {
		b = q
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = q
		goto a
	}
	goto s
t:
	ac = m.G26
	if c == ac {
		goto e
	}
	ad = m.G14
	if c == ad {
		goto e
	}
	ae = m.G5
	if c != ae {
		goto u
	}
e:
	af = m.G26
	j = base.B2i32(c == af)
v:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		b = j
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ag = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ag
	goto v
l:
	ay = m.G33
	if f != ay {
		goto w
	}
	az = m.G5
	if l0 == az {
		goto b
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aC = m.G33
	if aB != aC {
		goto c
	}
	aD = m.G5
	aE = m.Env.PyUnicode_Equal(m, l0, aD)
	a = m.M
	return base.B2i32(aE == 0)
m:
	ap = m.G25
	if E != ap {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aq = m.G5
	i = *(*float64)(unsafe.Add(a, uint32(aq)+8))
	if 15 < uint32(v) {
		goto x
	}
	K = 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ar*(K-v&3))) != 0 {
		b = K
		goto a
	}
	goto b
n:
	F = 3
	G = k & F
	if G != s&F {
		return 1
	}
	H = 1
	I = 3
	J = int32(uint32(k) >> (uint(I) % 32))
	if base.B2i32(J-int32(uint32(s)>>(uint(I)%32)) != 0)&base.B2i32(G != H) != 0 {
		b = H
		goto a
	}
	g = J
	goto o
p:
	if g == 1 {
		goto j
	}
	l = g<<2 + 8
	t = g
y:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	ao = *(*int32)(unsafe.Add(a, uint32(am+l)))
	u = an - ao
	if uint32(t) < 2 {
		y = u
		goto d
	}
	if u == 0 {
		l = l + -4
		t = t + -1
		goto y
	}
	y = u
	goto d
x:
	w = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = w
		goto a
	}
	L = v & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	x = 1
	if uint32(x) < uint32(L) {
		b = x
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = x
		goto a
	}
A:
	as = m.G5
	d = m.Env.PyObject_RichCompare(m, l0, as, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if L == 0 {
		b = w
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = w
		goto a
	}
	goto A
B:
	at = m.G26
	if d == at {
		goto f
	}
	au = m.G14
	if d == au {
		goto f
	}
	av = m.G5
	if d != av {
		goto C
	}
f:
	aw = m.G26
	n = base.B2i32(d == aw)
D:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		b = n
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return n
C:
	ax = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = ax
	goto D
w:
	aF = m.G42
	if f != aF {
		goto E
	}
	aG = m.G5
	if l0 == aG {
		goto b
	}
	aH = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = m.G42
	if P != aI {
		goto F
	}
	aJ = Fn1756(m, l0)
	a = m.M
	return aJ
E:
	aM = m.G38
	if f != aM {
		goto c
	}
	aN = m.G5
	if l0 == aN {
		goto b
	}
	aO = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = m.G38
	if Q != aP {
		goto G
	}
	aQ = Fn1758(m, l0)
	a = m.M
	return aQ
F:
	aK = m.G38
	if P != aK {
		goto c
	}
	aL = Fn1757(m, l0)
	a = m.M
	return aL
G:
	aR = m.G42
	if Q != aR {
		goto c
	}
	aS = Fn1759(m, l0)
	a = m.M
	return aS
k:
	aU = m.G26
	if e == aU {
		goto g
	}
	aV = m.G14
	if e == aV {
		goto g
	}
	aW = m.G5
	if e != aW {
		goto H
	}
g:
	aX = m.G26
	o = base.B2i32(e == aX)
I:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		b = o
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = o
	goto a
H:
	aY = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aY
	goto I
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
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 98260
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
	Fn2925(m, ay+37198, 220, ay+873)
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
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ai + 50631
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, ai+67446, h+16)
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
func Fn3216(m *base.Module) int32 {
	a := m.M
	var I, b, r, c, j, J, K, L, N, O, s, e, P, Q, R, S int32
	var T, U, V, W, t, d, X, Y, Z, aa, ab, u, ac, ad, ae, af int32
	var ag, ah, ai, v, k, aj, ak, al, am, an, w, l, ao, ap, aq, ar int32
	var as, x, n, at, au, av, aw, y, f, ax, ay, az, aA, aB, aC, aD int32
	var z, h, aE, aF, aG, aH, aI, aJ, A, i, aK, aL, aM, aN, aO, aP int32
	var B, g, aQ, aR, aS, aT, aU, aV, aW, C, D, E, p, F, q, G int32
	var H, o int32
	var aX, aY int64
	I = m.G0
	b = I - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	j = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	s = Fn3231(m, b+44, b+48, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	aX = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(aX, int64(32))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	t = Fn3231(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	v = Fn3231(m, b+36, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[59])))
	w = Fn3231(m, b+32, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60]))) = w
	if w == 0 {
		goto a
	}
	l = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	x = Fn3231(m, b+28, b+48, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65]))) = x
	if x == 0 {
		goto a
	}
	n = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	aY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(aY, int64(32))
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	y = Fn3231(m, b+24, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	z = Fn3231(m, b+20, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	A = Fn3231(m, b+16, b+48, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	B = Fn3231(m, b+12, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	C = Fn3231(m, b+8, b+48, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88]))) = C
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		o = 0
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	p = 0
	if E == p {
		H = p
		goto c
	}
	o = p
b:
	m.G0 = b + 96
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = H
	goto b
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		o = r
		goto b
	}
	q = -1
	G = F + q
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		o = q
		goto b
	}
	H = q
	goto c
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
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 107070
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+106450, b+64)
	a = m.M
a:
	V = m.G1
	Fn3811(m, V+37960, 1582, V+1634)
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
	Fn3811(m, T+37960, i, T+1634)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 56828
	aj = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, C+67446, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59187
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, x+67446, b)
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
	Z = Fn3972(m, l3, l1+l2<<2, b+128, s, b+124, l2, q, Y+38350, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 107070
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+106450, b+96)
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 69944
		am = m.G17
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, E+67446, b+32)
		a = m.M
		g = 1586
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 27130
		ap = m.G17
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		ar = m.Env.PyErr_Format(m, aq, G+67446, b+48)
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
	f = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[91])))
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
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ab, b, ac, q, r, y, s, ad, ae, e, k, af, ag, ah, l int32
	var z, d, ai, c, A, aj, ak, al, n, am, an, ao, B, C, D, E int32
	var ap, t, aq, i, F, G, ar, as, at, H, f, au, g, I, av, aw int32
	var o, J, K, L, N, O, P, Q, R, S, T, j, U, V, W, X int32
	var Y, u, ax, v, w, p, Z, aa, h int32
	var ay int64
	_, _, _ = ah, al, ao
	x = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	ac = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	if l3 == x {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+106450, b+16)
	a = m.M
a:
	aa = m.G1
	Fn3811(m, aa+38310, 5109, aa+1634)
	a = m.M
	h = 0
c:
	m.G0 = b + 96
	return h
g:
	if 1073741823 < w {
		h = p
		goto c
	}
	Z = w + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = Z
	if Z != 0 {
		h = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = p
	goto c
b:
	Y = m.G1
	Fn3811(m, Y+38310, 5110, Y+1634)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u != 0 {
		goto r
	}
	h = 0
	goto c
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
t:
	E = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[93])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ap, t, aq)
	a = m.M
	if i == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		f = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	f = i
h:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	au = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[94])))
	if g == 0 {
		j = f
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
v:
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[95])))
	o = m.Env.PyObject_VectorcallMethod(m, aw, b+80, int32(-2147483646), g)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if o == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		h = d
		goto c
	}
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	v = d
	w = T
	p = d
	goto g
w:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if c != 0 {
		goto s
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 59187
	aj = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, A+67446, b)
	a = m.M
	goto b
e:
	if l2 != 1 {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	d = l
	goto d
f:
	s = 0
	ad = m.G1
	ae = Fn3972(m, l3, l1+l2<<2, b+80, s, b+76, l2, q, ad+38350, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < s {
		goto w
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k + 107070
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+106450, b+48)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto f
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
o:
	j = 0
	goto i
u:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto z
	}
	ar = m.G20
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_GivenExceptionMatches(m, G, as)
	a = m.M
	if at == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	H = Fn3814(m, t)
	a = m.M
	if H == 0 {
		goto o
	}
	f = H
	goto h
r:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	v = u
	w = ax
	p = 0
	goto g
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
	av = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106450, b)
	a = m.M
a:
	O = m.G1
	Fn4052(m, O+93801, 64, O+2928)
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
	Fn4052(m, X+93801, 64, X+2928)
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
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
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
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[97])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[98])))
	if E < 1 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if an != 44 {
		goto n
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[98]))) = G
	d = *(*int32)(unsafe.Add(a, uint32(F+939540+G<<2)+408))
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
	aj = Fn4139(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ai+94558, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 94558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107070
	ak = m.G16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+106450, b+32)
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
func Fn4326(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, g, K, L, N, O, P, Q, t, h, R, S, T int32
	var U, V, W, u, i, X, Y, Z, aa, ab, ac, v, l, ad, ae, af int32
	var ag, ah, w, e, ai, aj, ak, al, am, an, ao, x, f, ap, aq, ar int32
	var as, at, au, av, y, d, aw, ax, ay, az, aA, aB, aC, aD, z, j int32
	var aE, aF, aG, aH, aI, aJ, A, n, aK, aL, aM, aN, aO, B, k, aP int32
	var aQ, aR, aS, aT, aU, C, o, aV, aW, aX, aY, aZ, D, E, F, q int32
	var G, r, H, I, p int32
	J = m.G0
	b = J - 64
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	g = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	t = Fn4344(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	u = Fn4344(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	v = Fn4344(m, b+36, b+48, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	w = Fn4344(m, b+32, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	x = Fn4344(m, b+28, b+48, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	y = Fn4344(m, b+24, b+48, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	z = Fn4344(m, b+20, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))) = z
	if z == 0 {
		goto a
	}
	j = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	A = Fn4344(m, b+16, b+48, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	B = Fn4344(m, b+12, b+48, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	C = Fn4344(m, b+8, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	D = Fn4344(m, b+4, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 64
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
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
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165]))) = s
	if s == 0 {
		goto a
	}
	n = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[168]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170]))) = v
	if v == 0 {
		goto a
	}
	c = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	w = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	x = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188]))) = A
	if A == 0 {
		goto a
	}
	p = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[191]))) = D
	if D == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	E = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[195]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	H = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	I = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199]))) = I
	if I == 0 {
		goto a
	}
	d = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200]))) = J
	if J == 0 {
		goto a
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[202]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[204]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	P = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[208]))) = R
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = m.Env.PyDict_SetItem(m, b, k, n)
	a = m.M
	if o < 0 {
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.Env.PyDict_SetItem(m, b, q, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = m.Env.PyDict_SetItem(m, b, v, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[212])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[213])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[214])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[215])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+32))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[216])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[217])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[218])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[219])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[220])))
	am = m.G5
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[221])))
	aq = m.G5
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[222])))
	au = m.G5
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[223])))
	ay = m.G5
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[224])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[225])))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	aJ = m.Env.PyDict_SetItem(m, b, aG, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[226])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[227])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[228])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[229])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[230])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[231])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[232])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[233])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[234])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[235])))
	bv = m.G5
	bw = m.Env.PyDict_SetItem(m, b, bu, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[236])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+80))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[237])))
	bE = m.G26
	bF = m.Env.PyDict_SetItem(m, b, bD, bE)
	a = m.M
	if bF < 0 {
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[238])))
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
	d = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[239])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[239])))
	f = bN
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	return c
b:
	i = m.G1
	Fn5882(m, i+87467, 14, i+1538)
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
func Fn5892(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var v, aj, ak, as, at int32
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
	if aq != ao+3217 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto v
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
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[at].(func(*base.Module, int32))(m, l0)
	a = m.M
v:
	return
}
func Fn6001(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var v, aj, ak, as, at int32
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
	if aq != ao+3280 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto v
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
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[at].(func(*base.Module, int32))(m, l0)
	a = m.M
v:
	return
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
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[240])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[241])))
	H = m.Env.PyObject_GetOptionalAttr(m, G, o, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242]))) = p
		P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
		q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243])))
		Q = m.Env.PyObject_GetOptionalAttr(m, P, q, b+124)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(b)+124))
		if r != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244]))) = r
			X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
			s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
			Y = m.Env.PyObject_GetOptionalAttr(m, X, s, b+124)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(b)+124))
			if t != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246]))) = t
				af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
				u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
				ag = m.Env.PyObject_GetOptionalAttr(m, af, u, b+124)
				a = m.M
				v = *(*int32)(unsafe.Add(a, uint32(b)+124))
				if v != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248]))) = v
					an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
					w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
					ao = m.Env.PyObject_GetOptionalAttr(m, an, w, b+124)
					a = m.M
					x = *(*int32)(unsafe.Add(a, uint32(b)+124))
					if x != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250]))) = x
						av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240])))
						y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
						aw = m.Env.PyObject_GetOptionalAttr(m, av, y, b+124)
						a = m.M
						z = *(*int32)(unsafe.Add(a, uint32(b)+124))
						if z != 0 {
							k = m.G1
							*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[252]))) = z
							aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[240])))
							A = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
							aE = m.Env.PyObject_GetOptionalAttr(m, aD, A, b+124)
							a = m.M
							B = *(*int32)(unsafe.Add(a, uint32(b)+124))
							if B != 0 {
								l = m.G1
								*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[254]))) = B
								aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[240])))
								D = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
								aL = m.Env.PyObject_GetOptionalAttr(m, aK, D, b+124)
								a = m.M
								E = *(*int32)(unsafe.Add(a, uint32(b)+124))
								if E != 0 {
									c = m.G1
									e = m.G9
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260]))) = e
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261]))) = E
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262]))) = c + 964800
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263]))) = c + 964836
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264]))) = c + 964156
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265]))) = c + 963852
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266]))) = c + 963808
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
										aQ = m.Env.PyErr_Format(m, aP, aN+77451, b+112)
										a = m.M
									}
									aR = m.G1
									*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[261]))) = 0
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
									aJ = m.Env.PyErr_Format(m, aI, aG+77451, b+96)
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
								aB = m.Env.PyErr_Format(m, aA, ay+77451, b+80)
								a = m.M
							}
							aC = m.G1
							*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[252]))) = 0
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
							at = m.Env.PyErr_Format(m, as, aq+77451, b+64)
							a = m.M
						}
						au = m.G1
						*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[250]))) = 0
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
						al = m.Env.PyErr_Format(m, ak, ai+77451, b+48)
						a = m.M
					}
					am = m.G1
					*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[248]))) = 0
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
					ad = m.Env.PyErr_Format(m, ac, aa+77451, b+32)
					a = m.M
				}
				ae = m.G1
				*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[246]))) = 0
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
				V = m.Env.PyErr_Format(m, U, S+77451, b+16)
				a = m.M
			}
			W = m.G1
			*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[244]))) = 0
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
			N = m.Env.PyErr_Format(m, L, J+77451, b)
			a = m.M
		}
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[242]))) = 0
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
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[267])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 88 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[267]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+958836+v<<2)+uint32(_consts[268]))) = l0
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
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[269])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 49475
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 107070
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, u+106450, b)
	a = m.M
a:
	P = m.G1
	Fn6255(m, P+49459, 208, P+2714)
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
	Fn6255(m, X+49459, j, X+2714)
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
	ap = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[272])))
	aq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[273])))
	ar = m.Env.PyDict_SetItem(m, c, ap, aq)
	a = m.M
	if ar < 0 {
		goto d
	}
	S = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[274])))
	at = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[275])))
	au = m.Env.PyDict_SetItem(m, c, as, at)
	a = m.M
	if au < 0 {
		goto d
	}
	T = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[276])))
	aw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[277])))
	ax = m.Env.PyDict_SetItem(m, c, av, aw)
	a = m.M
	if ax < 0 {
		goto d
	}
	U = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[278])))
	az = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[279])))
	aA = m.Env.PyDict_SetItem(m, c, ay, az)
	a = m.M
	if aA < 0 {
		goto d
	}
	n = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[280])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[281])))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[282])))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[283])))
	e = Fn6233(m, n+816280, 8, aB, d, aC, aD, aE)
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
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[270])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	if E < 1 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aj != 12 {
		goto l
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[271]))) = G
	l = *(*int32)(unsafe.Add(a, uint32(F+958836+G<<2)+uint32(_consts[284])))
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
	af = Fn6687(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ae+49475, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 49475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107070
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, r+106450, b+32)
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
func Fn6844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, A, ac, l, B, r, C, s, D, t, ad, ae, u, E, v int32
	var F, n, af, ag, ah, w, ai, aj, G, x, y, H, ak, I, J, z int32
	var f, g, al, am, an, ao, K, ap, L, d, h, aq, N, ar, as, c int32
	var at, au, av, O, aw, ax, i, P, Q, R, e, S, T, U, V, j int32
	var o, ay, az, aA, p, W, X, q, Y, Z, aa, k int32
	var aB int64
	_, _ = ah, aA
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aB = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 88792
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29262
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aa = m.G1
	Fn6255(m, aa+88676, 1786, aa+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 88792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106450, b+32)
	a = m.M
	goto b
q:
	j = f + 2
	goto a
r:
	j = f + 3
	goto a
e:
	ap = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[287])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if N == 0 {
		goto s
	}
	ar = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = ar
t:
	if c == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&16 == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if O == 0 {
		goto k
	}
	aw = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aw
u:
	if i == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		e = i
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if d == 0 {
		k = e
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		k = e
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
w:
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if ak == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto w
	}
	z = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
x:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al == 0 {
		j = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if am != 0 {
		goto y
	}
	j = f + 1
	goto a
n:
	w = 0
	ai = m.G1
	aj = Fn6687(m, l3, B, b+56, w, b+72, l2, l, ai+88792, w)
	a = m.M
	if aj < w {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ad = m.G1
	ae = Fn6687(m, l3, B, b+56, t, b+72, l2, l, ad+88792, t)
	a = m.M
	if ae < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ao == 0 {
		goto r
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto x
	}
	goto e
s:
	as = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = as
	goto t
j:
	Fn6160(m, c)
	a = m.M
	R = m.G1
	Fn6255(m, R+88676, 1787, R+2714)
	a = m.M
	e = 0
	goto g
k:
	ax = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	i = ax
	goto u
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
func Fn6917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ai, b, f, aj, ak, v, al, am, an, ao, w, o, ap, x, aq int32
	var ar, c, p, y, as, at, au, i, z, q, A, B, C, D, E, F int32
	var av, l, G, H, I, g, J, aw, e, ax, ay, r, s, K, L, N int32
	var O, j, h, P, Q, az, aA, aB, R, k, S, T, U, V, W, X int32
	var Y, Z, t, aa, ab, n, ac, ad, d, aC, ae, af, ag, aD, aE, ah int32
	u = 0
	ai = m.G0
	b = ai - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aj {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
		ah = u
	}
q:
	m.G0 = b + 32
	return ah
d:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ah = aE
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto d
c:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		goto b
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = ag + 1
	goto b
a:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aC == 0 {
		goto b
	}
	Fn6696(m, 0)
	a = m.M
	ae = m.G1
	Fn6255(m, ae+70973, d, ae+2714)
	a = m.M
	goto b
p:
	if l2 != 0 {
		goto c
	}
	d = 2473
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		e = g
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = aw
r:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = m.G32
	if ax == ay {
		goto s
	}
	j = e
	h = 0
	P = b | 4
	Q = -2147483645
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	R = 0
	k = Fn6235(m, j, P, Q, R)
	a = m.M
	if h == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	W = 2473
	if k == 0 {
		d = W
		goto a
	}
	X = Fn6701(m, l0, k, b+28)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if X == 1 {
		goto u
	}
	if X != 0 {
		d = W
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
o:
	if l2 != 0 {
		goto v
	}
	d = 2472
	goto a
n:
	ak = m.G5
	if l2 == ak {
		goto w
	}
	v = 2471
	if l2 == 0 {
		d = v
		goto a
	}
	al = m.G1
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	m.Env.PyErr_SetString(m, an, al+68036)
	a = m.M
	d = v
	goto a
w:
	ao = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[288])))
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if x == 0 {
		goto x
	}
	aq = m.T0[x].(func(*base.Module, int32, int32) int32)(m, o, w)
	a = m.M
	c = aq
y:
	p = 2472
	if c == 0 {
		d = p
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
z:
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	i = m.Env.PyObject_VectorcallMethod(m, au, b, int32(-2147483646), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto g
	}
	q = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		B = q
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto g
	}
	B = A
A:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if i == 0 {
		d = p
		goto a
	}
	D = Fn6701(m, l0, i, b+28)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto l
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if D == 1 {
		goto B
	}
	if D != 0 {
		d = p
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	g = av
	goto e
x:
	ar = m.Env.PyObject_GetAttr(m, o, w)
	a = m.M
	c = ar
	goto y
B:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
v:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		g = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
	g = l2
	goto e
s:
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
C:
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	j = r
	h = s
	P = b
	Q = 4
	goto t
u:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
}
func Fn6918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, c, x, p, q, y, r, z, A, al, am, an, s, B, i int32
	var C, D, E, ao, t, ap, f, F, j, aq, ar, as, k, G, H, l int32
	var I, J, K, L, at, au, av, N, d, aw, ax, u, v, O, P, Q int32
	var R, e, g, S, T, U, h, V, W, X, Y, w, Z, aa, ab, n int32
	var ac, ad, o, ae, af, ag, ah, ai, aj int32
	_ = as
	ak = m.G0
	b = ak - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto c
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	if l3 == x {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p <= -1 {
		goto a
	}
	if p == 0 {
		goto i
	}
	if l2 != 2 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	A = 0
	al = m.G1
	am = Fn6687(m, l3, l1+l2<<2, b+36, c, b+24, A, p, al+39880, 1)
	a = m.M
	if am < A {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = an
q:
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[282])))
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[290])))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ao, t, ap)
	a = m.M
	if f == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		d = f
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	d = f
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G32
	if aw == ax {
		goto s
	}
	e = 0
	g = d
	S = b + 40
	T = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	U = 0
	h = Fn6235(m, g, S, T, U)
	a = m.M
	if e == U {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto b
	}
	w = 0
	Fn6291(m, h, w, w, w)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	ab = m.G1
	Fn6255(m, ab+39849, 2476, ab+2714)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	m.G0 = b + 48
	return 0
g:
	aj = m.G1
	Fn6255(m, aj+39849, 2475, aj+2714)
	a = m.M
	goto c
u:
	ai = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
r:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto v
	}
	at = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, L, au)
	a = m.M
	if av == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	N = Fn6258(m, t)
	a = m.M
	if N == 0 {
		goto b
	}
	d = N
	goto k
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K < 1073741824 {
		goto u
	}
	goto g
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 39880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29262
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, j+106450, b)
	a = m.M
	goto a
i:
	if l2 != 2 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	D = i
	goto q
s:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
y:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	e = v
	g = u
	S = b + 36
	T = 3
	goto t
}
func Fn6927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, c, x, p, q, y, r, z, A, al, am, an, s, B, i int32
	var C, D, E, ao, t, ap, f, F, j, aq, ar, as, k, G, H, l int32
	var I, J, K, L, at, au, av, N, d, aw, ax, u, v, O, P, Q int32
	var R, e, g, S, T, U, h, V, W, X, Y, w, Z, aa, ab, n int32
	var ac, ad, o, ae, af, ag, ah, ai, aj int32
	_ = as
	ak = m.G0
	b = ak - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto c
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	if l3 == x {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p <= -1 {
		goto a
	}
	if p == 0 {
		goto i
	}
	if l2 != 2 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	A = 0
	al = m.G1
	am = Fn6687(m, l3, l1+l2<<2, b+36, c, b+24, A, p, al+39880, 1)
	a = m.M
	if am < A {
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = an
q:
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[282])))
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[290])))
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, ao, t, ap)
	a = m.M
	if f == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		d = f
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	d = f
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G32
	if aw == ax {
		goto s
	}
	e = 0
	g = d
	S = b + 40
	T = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	U = 0
	h = Fn6235(m, g, S, T, U)
	a = m.M
	if e == U {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto b
	}
	w = 0
	Fn6291(m, h, w, w, w)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	ab = m.G1
	Fn6255(m, ab+39800, 2590, ab+2714)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	m.G0 = b + 48
	return 0
g:
	aj = m.G1
	Fn6255(m, aj+39800, 2589, aj+2714)
	a = m.M
	goto c
u:
	ai = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
r:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto v
	}
	at = m.G20
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, L, au)
	a = m.M
	if av == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	N = Fn6258(m, t)
	a = m.M
	if N == 0 {
		goto b
	}
	d = N
	goto k
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K < 1073741824 {
		goto u
	}
	goto g
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 39880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 29262
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, j+106450, b)
	a = m.M
	goto a
i:
	if l2 != 2 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	D = i
	goto q
s:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
y:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	e = v
	g = u
	S = b + 36
	T = 3
	goto t
}
func Fn6935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, ab, b, ac, q, r, v, s, ad, ae, f, k, af, ag, ah, l int32
	var w, e, ai, x, aj, y, ak, n, al, am, an, z, A, ao, c, B int32
	var ap, aq, g, t, C, D, E, ar, as, at, au, av, aw, ax, ay, F int32
	var G, az, h, d, H, I, aA, J, aB, K, aC, aD, L, o, N, O int32
	var P, Q, R, S, T, U, V, i, p, W, X, Y, j int32
	var aE, aF, aG, Z, aa int64
	var aH float64
	_, _ = ah, an
	u = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	ac = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 78502
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 107070
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+106450, b)
	a = m.M
a:
	Y = m.G1
	Fn6255(m, Y+78476, 3013, Y+2714)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
h:
	if c == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = m.G27
	aq = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[293])))
	if B != ap {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&1 == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		d = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	d = g
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aA = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[292])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	if K == 0 {
		goto r
	}
	aC = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, e, J, d)
	a = m.M
	L = aC
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if L < 0 {
		goto t
	}
	if 1073741823 < o {
		goto k
	}
	N = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		i = O
		goto l
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	i = Q
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		j = i
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		j = i
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto d
u:
	ao = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	c = ao
	goto h
v:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	ai = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[292])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if y == 0 {
		goto u
	}
	ak = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	c = ak
	goto h
f:
	if l2 != 1 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto e
g:
	s = 0
	ad = m.G1
	ae = Fn6687(m, l3, l1+l2<<2, b+64, s, b+76, l2, q, ad+78502, s)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < s {
		goto v
	}
	if l2 != 0 {
		e = f
		goto e
	}
	if f != 0 {
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 78502
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107070
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+106450, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
b:
	V = m.G1
	Fn6255(m, V+78476, 3014, V+2714)
	a = m.M
	i = 0
	goto l
m:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto b
t:
	if 1073741823 < o {
		goto b
	}
	T = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto b
	}
	U = d
	goto m
y:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S == 0 {
		U = c
		goto m
	}
	goto b
c:
	if h == 0 {
		goto y
	}
	d = h
	goto i
z:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != 0 {
		goto A
	}
	G = F
B:
	az = m.Env.PyLong_FromLong(m, G+1)
	a = m.M
	h = az
	goto c
p:
	aw = m.G25
	if B != aw {
		goto C
	}
	aH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ax = m.Env.PyFloat_FromDouble(m, base.F64_add(aH, float64(1)))
	a = m.M
	h = ax
	goto c
q:
	D = t & 2
	E = int32(uint32(t) >> 3)
	if E == 1 {
		goto z
	}
	if E != 2 {
		goto D
	}
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	Z = aF<<30 | aG
	if D != 0 {
		goto E
	}
	aa = Z
F:
	ar = m.Env.PyLong_FromLongLong(m, aa+1)
	a = m.M
	h = ar
	goto c
D:
	as = m.G27
	at = *(*int32)(unsafe.Add(a, uint32(as)+48))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	h = av
	goto c
E:
	aa = 0 - Z
	goto F
C:
	ay = m.Env.PyNumber_InPlaceAdd(m, c, g)
	a = m.M
	h = ay
	goto c
A:
	G = 0 - F
	goto B
r:
	aD = m.Env.PyObject_SetAttr(m, e, J, d)
	a = m.M
	L = aD
	goto s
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
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[269])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 107070
	ag = m.G16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+106450, b+64)
	a = m.M
a:
	V = m.G1
	Fn6255(m, V+37914, 3684, V+2714)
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
	Fn6255(m, T+37914, i, T+2714)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 56828
	aj = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, C+67446, b+16)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59187
	ad = m.G17
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, x+67446, b)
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
	Z = Fn6687(m, l3, l1+l2<<2, b+128, s, b+124, l2, q, Y+38350, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j + 38350
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 107070
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+106450, b+96)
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 69944
		am = m.G17
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		ao = m.Env.PyErr_Format(m, an, E+67446, b+32)
		a = m.M
		g = 3686
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 27130
		ap = m.G17
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		ar = m.Env.PyErr_Format(m, aq, G+67446, b+48)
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
	f = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[294])))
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[295])))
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
func Fn7691(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, d, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, s, h, V, W, X, Y, Z, aa, t, i, ab, ac, ad, ae, af int32
	var ag, u, f, ah, ai, aj, ak, al, am, an, v, j, ao, ap, aq, ar int32
	var as, at, w, n, au, av, aw, ax, ay, x, g, az, aA, aB, aC, aD int32
	var aE, aF, y, k, aG, aH, aI, aJ, aK, aL, z, e, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, A, l, aU, aV, aW, aX, aY, aZ, B, C, D, p int32
	var E, q, F, G, o int32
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
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[304])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[305])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[306])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	s = Fn7704(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[308]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[304])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	t = Fn7704(m, b+40, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[304])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	u = Fn7704(m, b+36, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320])))
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[321])))
	v = Fn7704(m, b+32, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[304])))
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[325])))
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	w = Fn7704(m, b+28, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[327]))) = w
	if w == 0 {
		goto a
	}
	n = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[304])))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[329])))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[330])))
	x = Fn7704(m, b+24, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[331]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[333])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[334])))
	y = Fn7704(m, b+20, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[335]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[338])))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[339])))
	z = Fn7704(m, b+16, b+48, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[340]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[346])))
	A = Fn7704(m, b+12, b+48, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[304])))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[350])))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[351])))
	B = Fn7704(m, b+8, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[352]))) = B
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
func Fn8817(m *base.Module) int32 {
	a := m.M
	var F, b, n, G, o, H, p, I, J, K, L, N, O, e, P, q int32
	var Q, r, R, S, T, U, V, W, f, X, s, Y, t, Z, aa, ab int32
	var ac, ad, ae, g, af, u, ag, v, ah, ai, aj, ak, al, am, h, an int32
	var w, ao, x, y, ap, aq, ar, as, at, i, au, z, av, A, aw, ax int32
	var ay, az, aA, aB, j, aC, B, aD, C, aE, aF, aG, aH, aI, aJ, k int32
	var aK, D, aL, E, aM, aN, aO, aP, aQ, aR, c, l, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, N, Q, V, Y, ad, ag, al, ao, at, av, aA, aD, aI, aL, aQ
	F = m.G0
	b = F - 128
	m.G0 = b
	n = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[353])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[354])))
	H = m.Env.PyObject_GetOptionalAttr(m, G, o, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355]))) = p
		P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[353])))
		q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[356])))
		Q = m.Env.PyObject_GetOptionalAttr(m, P, q, b+124)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(b)+124))
		if r != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[357]))) = r
			X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[353])))
			s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[358])))
			Y = m.Env.PyObject_GetOptionalAttr(m, X, s, b+124)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(b)+124))
			if t != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[359]))) = t
				af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[353])))
				u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[360])))
				ag = m.Env.PyObject_GetOptionalAttr(m, af, u, b+124)
				a = m.M
				v = *(*int32)(unsafe.Add(a, uint32(b)+124))
				if v != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361]))) = v
					an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[353])))
					w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[362])))
					ao = m.Env.PyObject_GetOptionalAttr(m, an, w, b+124)
					a = m.M
					x = *(*int32)(unsafe.Add(a, uint32(b)+124))
					if x != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[363]))) = x
						au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[353])))
						z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[364])))
						av = m.Env.PyObject_GetOptionalAttr(m, au, z, b+124)
						a = m.M
						A = *(*int32)(unsafe.Add(a, uint32(b)+124))
						if A != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[365]))) = A
							aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[353])))
							B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[366])))
							aD = m.Env.PyObject_GetOptionalAttr(m, aC, B, b+124)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(b)+124))
							if C != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[367]))) = C
								aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[353])))
								D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[368])))
								aL = m.Env.PyObject_GetOptionalAttr(m, aK, D, b+124)
								a = m.M
								E = *(*int32)(unsafe.Add(a, uint32(b)+124))
								if E != 0 {
									c = m.G1
									l = m.G9
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[369]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[370]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[371]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[372]))) = E
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373]))) = c + 985092
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374]))) = c + 984820
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375]))) = c + 984548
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
										aQ = m.Env.PyErr_Format(m, aP, aN+77451, b+112)
										a = m.M
									}
									aR = m.G1
									*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[372]))) = 0
									d = -1
								}
							} else {
								aE = m.Env.PyErr_Occurred(m)
								a = m.M
								if aE != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
									aF = m.G1
									aG = m.G17
									aH = *(*int32)(unsafe.Add(a, uint32(aG)))
									aI = m.Env.PyErr_Format(m, aH, aF+77451, b+96)
									a = m.M
								}
								aJ = m.G1
								*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[367]))) = 0
								d = -1
							}
						} else {
							aw = m.Env.PyErr_Occurred(m)
							a = m.M
							if aw != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
								ax = m.G1
								ay = m.G17
								az = *(*int32)(unsafe.Add(a, uint32(ay)))
								aA = m.Env.PyErr_Format(m, az, ax+77451, b+80)
								a = m.M
							}
							aB = m.G1
							*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[365]))) = 0
							d = -1
						}
					} else {
						y = -1
						ap = m.Env.PyErr_Occurred(m)
						a = m.M
						if ap != 0 {
							d = y
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
							aq = m.G1
							ar = m.G17
							as = *(*int32)(unsafe.Add(a, uint32(ar)))
							at = m.Env.PyErr_Format(m, as, aq+77451, b+64)
							a = m.M
							d = y
						}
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
						al = m.Env.PyErr_Format(m, ak, ai+77451, b+48)
						a = m.M
					}
					am = m.G1
					*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[361]))) = 0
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
					ad = m.Env.PyErr_Format(m, ac, aa+77451, b+32)
					a = m.M
				}
				ae = m.G1
				*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[359]))) = 0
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
				V = m.Env.PyErr_Format(m, U, S+77451, b+16)
				a = m.M
			}
			W = m.G1
			*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[357]))) = 0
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
			N = m.Env.PyErr_Format(m, L, J+77451, b)
			a = m.M
		}
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[355]))) = 0
		d = -1
	}
	m.G0 = b + 128
	return d
}
func Fn9260(m *base.Module, l0 int32) {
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
	if aq != ao+5245 {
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
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[376])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 92 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[376]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+985924+v<<2+1628))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn9654(m *base.Module, l0 int32, l1 int32) int32 {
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
	av = Fn9655(m, l0, l1)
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
	aA = Fn9657(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G38
	if T != aw {
		goto c
	}
	ax = Fn9656(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G42
	if U != aB {
		goto c
	}
	aC = Fn9658(m, l0, l1)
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
func Fn10232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 98260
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
	Fn10236(m)
	a = m.M
	Fn10023(m, al+37198, 972, al+1036)
	a = m.M
	g = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10040(m, l0)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[377])))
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
	k = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[378])))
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
	aA = Fn10051(m, L, az)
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
func Fn10435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, z, ac, j, A, r, B, s, C, ad, ae, t, D, u, E int32
	var k, af, ag, ah, ai, aj, F, v, w, G, ak, H, I, x, e, f int32
	var al, am, an, ao, J, g, c, K, ap, aq, l, L, N, O, P, Q int32
	var R, S, ar, y, n, T, d, U, V, h, o, as, at, au, p, W int32
	var X, q, Y, Z, aa, i int32
	var av int64
	_, _ = ah, au
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 90463
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+106450, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aa = m.G1
	Fn10304(m, aa+90443, 347, aa+2132)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 90463
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29262
	as = m.G16
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+106450, b+32)
	a = m.M
	goto b
q:
	h = e + 2
	goto a
r:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 1073741823 {
		goto u
	}
	d = c
g:
	if g == 0 {
		i = d
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = d
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
l:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
w:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == 0 {
		h = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto w
	}
	x = H
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 72 + x<<2
x:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == 0 {
		h = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if am != 0 {
		goto y
	}
	h = e + 1
	goto a
n:
	ai = m.G1
	aj = Fn10396(m, l3, A, b+56, b+72, l2, j, ai+90463)
	a = m.M
	if aj < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ad = m.G1
	ae = Fn10396(m, l3, A, b+56, b+72, l2, j, ad+90463)
	a = m.M
	if ae < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ao == 0 {
		goto r
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto x
	}
	goto e
m:
	if 1073741823 < y {
		d = n
		goto g
	}
	T = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
t:
	S = m.G1
	Fn10304(m, S+90443, 348, S+2132)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ar
	n = 0
	goto m
u:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	y = R
	n = c
	goto m
}
func Fn10447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[383])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 72983
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29262
	af = m.G16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+106450, b)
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
	Fn10304(m, aa+72920, 504, aa+2132)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 72983
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 29262
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+106450, b+32)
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
	aj = Fn10396(m, l3, z, b+56, b+72, l2, j, ai+72983)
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
	ae = Fn10396(m, l3, z, b+56, b+72, l2, j, ad+72983)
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
	Fn10304(m, L+72920, 510, L+2132)
	a = m.M
	h = 0
	goto g
s:
	P = m.G1
	Fn10304(m, P+72920, 511, P+2132)
	a = m.M
	goto v
}
func Fn10448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[385])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 86927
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
	O = e + 29262
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, e+106450, b)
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
	Fn10304(m, R+86384, 513, R+2132)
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
	Fn10304(m, Y+86384, X, Y+2132)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[386])))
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
	al = Fn10396(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+86927)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 86927
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+106450, b+32)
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
	O = e + 107070
	goto w
}
func Fn10522(m *base.Module, l0 int32, l1 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[387])))
	C = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[388])))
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
	N = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[389])))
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
	Fn10474(m, ax+27659, r, ax+3392)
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
	L = Fn10481(m, C)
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[390])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[390])))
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
	aU = Fn10521(m, ad, aT)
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
func Fn11033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[391])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 96869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	am = m.G16
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+106450, b)
	a = m.M
b:
	ac = m.G1
	Fn10735(m, ac+96826, 738, ac+3421)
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
	Fn10692(m, h)
	a = m.M
	Fn10692(m, g)
	a = m.M
	Z = m.G1
	Fn10735(m, Z+96826, 738, Z+3421)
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
	F = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[394])))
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
	E = Fn10742(m, v)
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
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[392])))
	v = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[393])))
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
	ag = Fn10924(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, af+96869, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 96869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, o+106450, b+32)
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
	V = aw + 67162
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
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[395])))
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
	V = aG + 53042
	W = d
	X = aH
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	aB = m.G9
	L = Fn10727(m, aB, b+60, -2147483647, K)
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
func Fn11035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[396])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107070
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+106450, b)
	a = m.M
a:
	ac = m.G1
	Fn10735(m, ac+56801, 782, ac+3421)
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
	Fn10735(m, Z+56801, 791, Z+3421)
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
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[399])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[400])))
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
	F = Fn10742(m, u)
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
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[397])))
	c = Fn10727(m, al, b+68, -2147483647, t)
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
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[392])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[398])))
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
	ag = Fn10924(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, af+56828, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 56828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 107070
	ah = m.G16
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+106450, b+32)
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
func Fn11641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[402])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29262
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+106450, b)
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
	Fn11592(m, aa+13509, 29, aa+3087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29262
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+106450, b+32)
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
	ai = Fn11632(m, l3, C, b+64, b+80, l2, g, ah+13583)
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
	ad = Fn11632(m, l3, C, b+64, b+80, l2, g, ac+13583)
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
func Fn11643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[401])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[402])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53034
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 29262
	ae = m.G16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+106450, b)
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
	Fn11592(m, aa+52993, 38, aa+3087)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 53034
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 29262
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+106450, b+32)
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
	ai = Fn11632(m, l3, C, b+64, b+80, l2, g, ah+53034)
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
	ad = Fn11632(m, l3, C, b+64, b+80, l2, g, ac+53034)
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
func Fn12120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[403])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 54808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106450, b)
	a = m.M
a:
	ae = m.G1
	Fn11792(m, ae+54711, 763, ae+1278)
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[405])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = m.G33
	if av == aw {
		c = r
		goto p
	}
	E = Fn11979(m, r, au)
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
	H = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[406])))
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
	Fn11751(m, l)
	a = m.M
	Fn11751(m, k)
	a = m.M
	Fn11751(m, j)
	a = m.M
	aa = m.G1
	Fn11792(m, aa+54711, 765, aa+1278)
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
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[404])))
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
	ai = Fn11978(m, l3, l1+l2<<2, b+64, b+60, l2, v, ah+54808)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 54808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+106450, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[405])))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = m.G33
	if aD == aE {
		f = s
		goto l
	}
	J = Fn11979(m, s, aC)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[407])))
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
	T = Fn12022(m, b+64, 3, aH+aI+1, O<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(O)>>(uint(R)%32))&S|(N<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(N)>>(uint(R)%32))&S))
	a = m.M
	if T != 0 {
		goto z
	}
	U = f
	goto t
}
func Fn12121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[403])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 54565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107070
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+106450, b)
	a = m.M
a:
	ae = m.G1
	Fn11792(m, ae+54466, 767, ae+1278)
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
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[405])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = m.G33
	if av == aw {
		c = r
		goto p
	}
	E = Fn11979(m, r, au)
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
	H = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[408])))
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
	Fn11751(m, l)
	a = m.M
	Fn11751(m, k)
	a = m.M
	Fn11751(m, j)
	a = m.M
	aa = m.G1
	Fn11792(m, aa+54466, 769, aa+1278)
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
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[404])))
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
	ai = Fn11978(m, l3, l1+l2<<2, b+64, b+60, l2, v, ah+54565)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 54565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107070
	aj = m.G16
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+106450, b+32)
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
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[405])))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = m.G33
	if aD == aE {
		f = s
		goto l
	}
	J = Fn11979(m, s, aC)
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
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[407])))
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
	T = Fn12022(m, b+64, 3, aH+aI+1, O<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(O)>>(uint(R)%32))&S|(N<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(N)>>(uint(R)%32))&S))
	a = m.M
	if T != 0 {
		goto z
	}
	U = f
	goto t
}
func Fn12146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn12000(m)
	a = m.M
	Fn11792(m, ar+37198, j, ar+1278)
	a = m.M
	k = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11803(m, l0)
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
		*(*int32)(unsafe.Add(a, uint32(l))) = A + 98260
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
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = al + 59187
	aY = m.G17
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, al+67446, l+16)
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
	aG = Fn11815(m, L, aF)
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
	V = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[404])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[409])))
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
func Fn12147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11751(m, d)
	a = m.M
	Fn11751(m, e)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == 0 {
		l = z
		goto b
	}
	ao = m.G1
	Fn12000(m)
	a = m.M
	Fn11792(m, ao+37198, c, ao+1278)
	a = m.M
	l = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11803(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y + 59187
	aF = m.G17
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, Y+67446, f+16)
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
		*(*int32)(unsafe.Add(a, uint32(f))) = A + 98260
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
	aD = Fn11815(m, O, aC)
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
	Z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[404])))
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
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae + 59187
	aO = m.G17
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, ae+67446, f+32)
	a = m.M
	c = 1083
	d = b
	e = y
	goto a
f:
	goto x
D:
	aR = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[409])))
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
func Fn12161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[403])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 41057
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 107070
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+106450, b+16)
	a = m.M
a:
	L = m.G1
	Fn11792(m, L+41039, 1254, L+1278)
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
	Fn11751(m, C)
	a = m.M
	Fn11751(m, B)
	a = m.M
	af = m.G1
	Fn11792(m, af+41039, D, af+1278)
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
	x = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[411])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[410])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[410])))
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
	aC = m.Env.PyErr_Format(m, aB, Q+29027, b)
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
	an = Fn11978(m, l3, l1+l2<<2, b+80, b+92, l2, s, am+41057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 41057
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 107070
	ao = m.G16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+106450, b+48)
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
		aG = Fn12153(m, c, x)
		a = m.M
		e = aG
		goto k
	}
z:
	aH = Fn12154(m, c, x)
	a = m.M
	e = aH
	goto k
t:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[412])))
	ac = Fn11980(m, b+80, aL)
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
func Fn12482(m *base.Module, l0 int32) int32 {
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
